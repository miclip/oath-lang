package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// The solver-stamp guard (`fixtures.go`).
//
// THE CLAIM: `prove/outcomes.json`'s `solver` field cannot change to a solver
// that did not settle the verdicts beneath it unless someone names the solver
// being moved to.
//
// The decision is a PURE FUNCTION, so these tests assert every outcome by name
// rather than arranging a PATH and a filesystem to reach one branch at a time —
// and the two REAL configurations are asserted as controls, because a predicate
// that refuses everything passes a table of refusals.

// The live situation at the time this guard was written: the committed ledger
// pins 4.16.0 and this machine's PATH carries 5.3.1. Both directions are
// controls — the second is the one a table of refusals cannot distinguish from
// a guard that is simply broken.
const (
	ledgerPin  = "Z3 version 4.16.0 - 64 bit"
	pathSolver = "Z3 version 5.3.1 - 64 bit"
)

func TestVetSolverStampOutcomes(t *testing.T) {
	for _, tc := range []struct {
		name            string
		pinned, found   string
		repin           string
		wantStamp       string
		wantErrContains string
		why             string
	}{{
		name: "CONTROL: the pinned solver is on PATH",
		// If this refuses, the guard refuses the ONLY configuration that is
		// supposed to work, and every refusal below means nothing.
		pinned: ledgerPin, found: ledgerPin, wantStamp: ledgerPin,
		why: "regenerating under the solver the ledger already pins is the ordinary case",
	}, {
		name:   "a different solver is refused",
		pinned: ledgerPin, found: pathSolver,
		wantErrContains: "claim a derivation that never happened",
		why:             "the verdicts are READ from metadata, so the stamp would label them with a solver that never saw them",
	}, {
		name:   "a fresh tree records whatever derived it",
		pinned: "", found: pathSolver, wantStamp: pathSolver,
		why: "there is no pin to protect, and this is how the first pin is ever written",
	}, {
		name:   "a fresh tree with no solver records unknown",
		pinned: "", found: "", wantStamp: "unknown",
		why: "preserves the pre-guard behaviour where there is nothing to erase",
	}, {
		name:   "an absent solver may NOT erase an existing pin",
		pinned: ledgerPin, found: "",
		wantErrContains: "not runnable",
		why: "stamping \"unknown\" destroys the authority conformance reads, which is worse " +
			"than a wrong version because nothing can then disagree with anything",
	}, {
		name:   "a repin naming the new banner in full is authorized",
		pinned: ledgerPin, found: pathSolver, repin: pathSolver, wantStamp: pathSolver,
		why: "a deliberate re-pin after re-deriving the corpus must be possible",
	}, {
		name:   "a repin naming the new version number is authorized",
		pinned: ledgerPin, found: pathSolver, repin: "5.3.1", wantStamp: pathSolver,
		why: "the number is what a person types; the banner is what gets compared",
	}, {
		name:   "surrounding whitespace in the repin value is tolerated",
		pinned: ledgerPin, found: pathSolver, repin: "  5.3.1\n", wantStamp: pathSolver,
		why: "a value pasted from a terminal must not fail for an invisible reason",
	}, {
		name: "a STALE repin value does not wave a later upgrade through",
		// The whole reason the variable names a version instead of being a
		// boolean: exported once, a boolean disables the guard forever.
		pinned: ledgerPin, found: "Z3 version 5.4.1 - 64 bit", repin: "5.3.1",
		wantErrContains: "must name the solver it is moving the pin TO",
		why:             "an authorization for one upgrade must not authorize the next one",
	}, {
		name:   "a repin equal to the OLD pin does not authorize anything",
		pinned: ledgerPin, found: pathSolver, repin: "4.16.0",
		wantErrContains: "must name the solver it is moving the pin TO",
		why:             "naming where the pin already is says nothing about moving it",
	}, {
		name:   "a repin cannot conjure a solver that is not there",
		pinned: ledgerPin, found: "", repin: "5.3.1",
		wantErrContains: "not runnable",
		why:             "authorization is not a measurement; there is no banner to stamp",
	}, {
		name:   "an empty repin is not an authorization",
		pinned: ledgerPin, found: pathSolver, repin: "   ",
		wantErrContains: "claim a derivation that never happened",
		why:             "whitespace must not read as consent, and must not read as a stale value either",
	}} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := vetSolverStamp(tc.pinned, tc.found, tc.repin)
			if tc.wantErrContains != "" {
				if err == nil {
					t.Fatalf("accepted %q (stamp %q) — %s", tc.found, got, tc.why)
				}
				if !strings.Contains(err.Error(), tc.wantErrContains) {
					t.Errorf("refused for the wrong reason: %v\nwant text containing %q — %s",
						err, tc.wantErrContains, tc.why)
				}
				if got != "" {
					t.Errorf("a refusal returned the stamp %q; a caller ignoring the error would "+
						"write it anyway", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("refused: %v — %s", err, tc.why)
			}
			if got != tc.wantStamp {
				t.Errorf("stamped %q, want %q — %s", got, tc.wantStamp, tc.why)
			}
		})
	}
}

// TestSolverVersionNumberDoesNotReadTheProductName pins the reason the pattern
// requires two dots: `Z3` carries a digit, so a bare digit scan reports `3` and
// every repin value would then be compared against the product name.
func TestSolverVersionNumberDoesNotReadTheProductName(t *testing.T) {
	for _, tc := range []struct{ banner, want string }{
		{"Z3 version 4.16.0 - 64 bit", "4.16.0"},
		{"Z3 version 5.3.1 - 64 bit", "5.3.1"},
		{"Z3 version 4.16.0", "4.16.0"},
		{"Z3", ""},
		{"", ""},
		{"some solver with no version", ""},
	} {
		if got := solverVersionNumber(tc.banner); got != tc.want {
			t.Errorf("solverVersionNumber(%q) = %q, want %q", tc.banner, got, tc.want)
		}
	}
}

func TestFixtureSolverPinReadsTheLedger(t *testing.T) {
	writeLedger := func(t *testing.T, dir, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(dir, "prove"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "prove", "outcomes.json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("no ledger yet is no pin", func(t *testing.T) {
		got, err := fixtureSolverPin(t.TempDir())
		if err != nil || got != "" {
			t.Fatalf("got (%q, %v), want (\"\", nil) — a tree with no ledger has nothing to protect", got, err)
		}
	})

	t.Run("the recorded solver is the pin", func(t *testing.T) {
		d := t.TempDir()
		writeLedger(t, d, `{"kernel":"oath-kernel/0.7","solver":"`+ledgerPin+`","definitions":[]}`)
		got, err := fixtureSolverPin(d)
		if err != nil {
			t.Fatal(err)
		}
		if got != ledgerPin {
			t.Fatalf("got %q, want %q", got, ledgerPin)
		}
	})

	// CONTROL: an unreadable ledger must ERROR rather than report "no pin".
	// Reporting "" there would disable the guard on exactly the corrupted tree
	// that most needs it, and the result would be indistinguishable from a
	// first-ever generation.
	t.Run("an unparseable ledger is an error, not an absent pin", func(t *testing.T) {
		d := t.TempDir()
		writeLedger(t, d, `{"solver": "truncated`)
		got, err := fixtureSolverPin(d)
		if err == nil {
			t.Fatalf("read %q out of a malformed ledger instead of refusing", got)
		}
		if !strings.Contains(err.Error(), "unreadable") {
			t.Errorf("error does not say what went wrong: %v", err)
		}
	})

	// A ledger with the field absent is a MISSING pin, which is distinct from a
	// malformed file: the document parsed and said nothing about a solver.
	t.Run("a ledger with no solver field has no pin", func(t *testing.T) {
		d := t.TempDir()
		writeLedger(t, d, `{"kernel":"oath-kernel/0.7","definitions":[]}`)
		got, err := fixtureSolverPin(d)
		if err != nil || got != "" {
			t.Fatalf("got (%q, %v), want (\"\", nil)", got, err)
		}
	})
}

// TestApiFixturesRefusesBeforeWritingAnything is the ORDERING claim, and it is
// the half a pure-function table cannot reach. `write` lands files as it goes,
// so a guard placed where the stamp is finally emitted — two thirds of the way
// down apiFixtures — would already have rewritten hashes.txt, canonical/ and
// every analysis before refusing, and `make fixtures` copies the ledger onward.
//
// THE MUTATION THAT MAKES THIS FAIL: move the `fixtureSolverStamp` call below
// the first `write`. The seeded tree then gains hashes.txt.
func TestApiFixturesRefusesBeforeWritingAnything(t *testing.T) {
	// A solver this machine cannot possibly have, so the test does not depend on
	// which z3 is installed — any real banner disagrees with it, and an absent z3
	// is refused by the same guard for its own stated reason.
	const impossible = "Z3 version 0.0.1 - 64 bit"

	out := t.TempDir()
	if err := os.MkdirAll(filepath.Join(out, "prove"), 0o755); err != nil {
		t.Fatal(err)
	}
	ledger := filepath.Join(out, "prove", "outcomes.json")
	body := []byte(`{"kernel":"oath-kernel/0.7","solver":"` + impossible + `","definitions":[]}`)
	if err := os.WriteFile(ledger, body, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv(fixtureSolverRepinEnv, "")

	st, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := apiFixtures(st, out); err == nil {
		t.Fatal("apiFixtures regenerated the tree over a disagreeing solver pin")
	}

	// Nothing may have been written: the ledger is byte-identical and the tree
	// gained no file. Checked by WALKING the tree rather than by naming the files
	// a half-run would leave, because that list is a guess about where the guard
	// was moved to.
	got, err := os.ReadFile(ledger)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(body) {
		t.Errorf("the refused run rewrote the ledger it refused to stamp:\n%s", got)
	}
	var extra []string
	root := out
	if err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || p == ledger {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		extra = append(extra, rel)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(extra) > 0 {
		t.Errorf("the refused run left %d file(s) behind, so the guard runs after writes "+
			"have begun: %v", len(extra), extra)
	}
}

// TestCommittedLedgerCarriesACheckablePin asserts the guard has something to
// guard. A ledger whose solver field were absent or unparseable would make every
// regeneration take the unprotected "fresh tree" branch while looking guarded.
func TestCommittedLedgerCarriesACheckablePin(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "fixtures", "prove", "outcomes.json"))
	if err != nil {
		t.Fatalf("cannot read the committed ledger: %v", err)
	}
	var doc struct {
		Solver string `json:"solver"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("committed ledger does not parse: %v", err)
	}
	if doc.Solver == "" {
		t.Fatal("the committed ledger records no solver, so every regeneration would take the " +
			"unprotected fresh-tree branch")
	}
	if solverVersionNumber(doc.Solver) == "" {
		t.Errorf("the committed pin %q carries no recognisable version, so the short repin "+
			"spelling cannot name it", doc.Solver)
	}
}

// TestFixturesDoesNotMutateTheStore pins the OTHER half of what this file's
// guard rests on: `oath fixtures` DERIVES the tree from store metadata and
// writes nothing back.
//
// It exists because the opposite was asserted in always-loaded session guidance
// as a "KEY OPERATIONAL FACT" — that fixture generation writes proof verdicts
// into `codebase/` so counts climb run over run — and a reader had no way to
// check it short of running the thing and digesting the store by hand. Proving
// MORE is `apiProve`'s job; `apiFixtures` reads `Meta.ProvenProps` and freezes
// it. The two were one command once and the prose outlived the split.
//
// The universe is the REAL CORPUS, against a COPY, because that is what the
// claim was about — a synthetic two-definition store would exercise the same
// code and say nothing about the corpus the guidance named. The copy is what
// keeps a regression from damaging the committed store.
//
// THE MUTATION THAT MAKES THIS FAIL: have apiFixtures call SetMeta, or pass the
// real store to the gate self-validation instead of the per-case temp stores.
func TestFixturesDoesNotMutateTheStore(t *testing.T) {
	src := filepath.Join("..", "codebase")
	if _, err := os.Stat(src); err != nil {
		t.Skipf("no committed store here (%v); this check measures nothing", err)
	}
	work := filepath.Join(t.TempDir(), "codebase")
	if out, err := exec.Command("cp", "-R", src, work).CombinedOutput(); err != nil {
		t.Fatalf("copy the store: %v\n%s", err, out)
	}

	// digest WALKS the tree, so a file added or removed counts as a change and
	// not only a file edited in place. A per-file map rather than one rolled-up
	// hash, so a failure names what moved instead of only that something did.
	//
	// CONTENT IS NOT ENOUGH, AND A CONTENT-ONLY VERSION OF THIS TEST PASSED ITS
	// OWN CONTROL. The injected control appended to `ProvenProps`, so it changed
	// bytes and was caught — but `SetMeta(h, m)` with metadata just READ rewrites
	// the file with IDENTICAL bytes, and a content hash cannot see it. That is
	// precisely the regression the claim is about: a generator that calls a
	// mutator at all is one edit away from calling it with different data. ModTime
	// moves on any rewrite, so the record carries it; a control that re-stores
	// unchanged metadata is asserted below.
	digest := func() map[string]string {
		t.Helper()
		d := map[string]string{}
		if err := filepath.Walk(work, func(p string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() {
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(work, p)
			d[rel] = fmt.Sprintf("%x@%d", sha256.Sum256(b), info.ModTime().UnixNano())
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		return d
	}

	before := digest()
	if len(before) == 0 {
		t.Fatal("the copied store is empty, so this check is measuring nothing")
	}

	st, err := OpenStore(work)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := apiFixtures(st, t.TempDir()); err != nil {
		t.Fatalf("apiFixtures: %v", err)
	}

	after := digest()
	var changed, added, removed []string
	for k, v := range before {
		w, ok := after[k]
		switch {
		case !ok:
			removed = append(removed, k)
		case w != v:
			changed = append(changed, k)
		}
	}
	for k := range after {
		if _, ok := before[k]; !ok {
			added = append(added, k)
		}
	}
	sort.Strings(changed)
	sort.Strings(added)
	sort.Strings(removed)
	if len(changed)+len(added)+len(removed) > 0 {
		t.Errorf("fixture generation wrote to the store it reads — content or mtime "+
			"(%d changed, %d added, %d removed)\n"+
			"  changed: %v\n  added:   %v\n  removed: %v\n"+
			"Fixture generation must DERIVE from recorded metadata; writing verdicts back is "+
			"`apiProve`'s job, and a generator that also proves makes every regeneration move "+
			"the thing being measured.", len(changed), len(added), len(removed), changed, added, removed)
	}
}
