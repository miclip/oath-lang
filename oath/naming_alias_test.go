package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"regexp"
	"strings"
	"testing"
)

// SPEC §7.1's NAMING ALIAS: every name-derived SMT symbol comes from the
// lexicographically least name bound to the object's hash, and all components
// of one declaration come from THAT alias's record.
//
// What makes these witnesses rather than smoke tests: each asserts that two
// PUBLICATION ORDERS of the same definitions produce the same bytes. Before the
// repair each failed — the function half emitted fn_cd_a vs fn_cd_b, and the
// data half named one object Run or Interval depending on file order, moving 33
// committed script hashes.

func scriptSHA(t *testing.T, st *Store, name string, pi int) string {
	t.Helper()
	h, ok := st.Resolve(name)
	if !ok {
		t.Fatalf("resolve %s failed", name)
	}
	sc, err := directAttemptScript(st, h, pi)
	if err != nil {
		t.Fatalf("directAttemptScript(%s,%d): %v", name, pi, err)
	}
	sum := sha256.Sum256([]byte(sc))
	return hex.EncodeToString(sum[:])
}

// A recursive function bound under two names is ONE object, so its declared
// symbol must not depend on which name was published last.
func TestNamingAliasFunctionSymbolIsNotPublicationOrder(t *testing.T) {
	const a = `(defn cd-a [] [(n Int)] Int (if (<= n 0) 0 (cd-a (- n 1)))
		(prop cda-zero [] (== (cd-a 0) 0)))`
	const b = `(defn cd-b [] [(n Int)] Int (if (<= n 0) 0 (cd-b (- n 1)))
		(prop cdb-zero [] (== (cd-b 0) 0)))`
	re := regexp.MustCompile(`declare-fun (fn_[A-Za-z0-9_]+)`)

	run := func(first, second string) (string, string) {
		st := newStore(t)
		put(t, st, first)
		put(t, st, second)
		h, _ := st.Resolve("cd-a")
		sc, err := directAttemptScript(st, h, 0)
		if err != nil {
			t.Fatalf("directAttemptScript: %v", err)
		}
		m := re.FindStringSubmatch(sc)
		if m == nil {
			t.Fatalf("no declared function symbol in:\n%s", sc)
		}
		sum := sha256.Sum256([]byte(sc))
		return m[1], hex.EncodeToString(sum[:])
	}

	symAB, shaAB := run(a, b)
	symBA, shaBA := run(b, a)
	if symAB != "fn_cd_a" || symBA != "fn_cd_a" {
		t.Errorf("symbol must be the least bound name in both orders: got %s and %s", symAB, symBA)
	}
	if shaAB != shaBA {
		t.Errorf("script bytes depend on publication order: %s vs %s", shaAB[:16], shaBA[:16])
	}
}

// Two structurally identical data declarations are one object whose aliases
// carry DIFFERENT constructor names. The sort name and the constructor names
// must both come from the naming alias's record: mixing them would emit
// `Run_Interval`, a declaration neither alias describes.
func TestNamingAliasDataSortAndConstructorsShareOneRecord(t *testing.T) {
	const runDecl = `(data Run [] (Run Int Int))
		(defn r-lo [] [(r Run)] Int (match r ((Run a b) a))
			(prop rlo-def [(a Int) (b Int)] (== (r-lo (Run a b)) a)))`
	const ivalDecl = `(data Interval [] (Ival Int Int))
		(defn i-lo [] [(i Interval)] Int (match i ((Ival a b) a))
			(prop ilo-def [(a Int) (b Int)] (== (i-lo (Ival a b)) a)))`

	script := func(first, second, name string) string {
		st := newStore(t)
		put(t, st, first)
		put(t, st, second)
		h, ok := st.Resolve(name)
		if !ok {
			t.Fatalf("resolve %s failed", name)
		}
		sc, err := directAttemptScript(st, h, 0)
		if err != nil {
			t.Fatalf("directAttemptScript: %v", err)
		}
		return sc
	}

	for _, tc := range []struct{ tag, first, second, name string }{
		{"run-first", runDecl, ivalDecl, "r-lo"},
		{"ival-first", ivalDecl, runDecl, "r-lo"},
	} {
		sc := script(tc.first, tc.second, tc.name)
		// `Interval` is the least of {Interval, Run}, so it names the sort in
		// BOTH orders, and its own constructor `Ival` names the constructor.
		if !strings.Contains(sc, "(declare-datatypes ((Interval 0))") {
			t.Errorf("%s: sort is not the least bound name:\n%s", tc.tag, strings.Join(strings.SplitN(sc, "\n", 6)[:5], "\n"))
		}
		if !strings.Contains(sc, "Ival_Interval") {
			t.Errorf("%s: constructor does not come from the naming alias's record", tc.tag)
		}
		if strings.Contains(sc, "Run_Interval") {
			t.Errorf("%s: MIXED BASIS — sort from one alias, constructor from another", tc.tag)
		}
	}
}

// The repaired corpus path: the two orders of the two files that alias one data
// object must produce identical bytes for definitions in BOTH modules.
func TestNamingAliasCorpusOrderDoesNotMoveScriptBytes(t *testing.T) {
	read := func(p string) string {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Skipf("corpus file unavailable: %v", err)
		}
		return string(b)
	}
	list, sortm := read("../examples/list.oath"), read("../examples/sort.oath")
	iv, rle := read("../examples/interval.oath"), read("../examples/rle.oath")

	shas := func(order []string) map[string]string {
		st := newStore(t)
		for _, src := range order {
			put(t, st, src)
		}
		out := map[string]string{}
		for _, n := range []string{"i-contains", "i-hull", "rle-expand", "rle-decode"} {
			out[n] = scriptSHA(t, st, n, 0)
		}
		return out
	}
	a := shas([]string{list, sortm, iv, rle})
	b := shas([]string{list, sortm, rle, iv})
	for n, av := range a {
		if bv := b[n]; av != bv {
			t.Errorf("%s: script bytes depend on corpus order: %s vs %s", n, av[:16], bv[:16])
		}
	}
}
