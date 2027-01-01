# Repairing the naming basis in `oathrs` (§7.1) — round record

**THE ROUND IS CONTAMINATED AND ITS DERIVATION CLAIM IS VOID. The REPAIR is
verified independently and lands on that basis.**

Two claims must be kept apart here, because the evidence for them is not the
same evidence:

- **DERIVATION** — *does §7.1 as amended DETERMINE the rule for a reader who is
  told nothing else?* **NOT ESTABLISHED, and not establishable by this round.**
  Two separate reasons, either sufficient. The subject's context carried the
  commit subject line `§7.1 did not determine which of an object's names an SMT
  symbol comes from`, which states the defect class in prose before the subject
  opened the specification; the commit below it announced that an analogous
  repair had just shipped one layer out, and the subject reports leaning on that
  precedent for the shape of this one. Independently of that, the WITNESS
  SURFACE carries the answer: `fixtures/prove/scripts/rle-encode-0.smt2` reads
  `(declare-datatypes ((Interval 0)) (((Ival_Interval …` in plain text.
- **REPAIR** — *can an implementer bring `oathrs` into agreement with §7.1 and
  the fixtures, without being told where the defect is?* **ESTABLISHED**, and
  verified below against the real gates rather than against the round's own
  harness.

A repair round is REQUIRED to ship the answer-bearing fixtures — they are what
it converges on, and withholding them leaves nothing to converge on. So the void
derivation claim is a property of the round's KIND, not a defect in its setup.
`scripts/blind-export.py` records this at the `7.1r` key so a later reader meets
it before reusing the surface.

## What was dispatched

Export from `ec8b55c`, 934 files, surface digest
`64ae843aac4fefe6360d6fe255c2f3975f5da9c6f2e8681c63985c3931ebd183`,
`PREFLIGHT: PASS`. Absent: `oath/`, `codebase/`, `scripts/`, `website/`,
`docs/experiments/`, `.git`, every `CLAUDE.md`. The root's `docs/SPEC.md` digest
matched the commit exactly. The prompt named §7.1 and the task, and did not name
the sites, their count, or the mechanism.

**The export guard was exercised, not read.** `FORBIDDEN_CONTENT` gained
`NamingAlias`, pinned on the bare identifier rather than a signature. Controls:
pristine SILENT; a planted declaration, a planted call site, a planted test
usage and a planted `oath/` file each FIRED; SILENT again after removal. Pinning
the bare identifier is what catches the call site and the test — a signature
would have matched only the declaration, which is the shape of leak that has
already passed this guard once (`func analysedParams`, #218).

## Two errors in the dispatch, both mine

- **The prompt told the subject to run `OATHRS_CONFORMANCE_PROVE=oracle
  ./conformance.sh`, a gate the export deliberately withholds.**
  `EXCLUDE_WITHIN` removes `oathrs/conformance.sh` because it is a harness that
  implements §10.0a, and an earlier round read it and found its confidence
  corroborated rather than independent. The subject reported the absence as a
  brief error; it is not. It substituted hand-built equivalents and disclosed
  the substitution, which is the correct response to an instruction it could
  not follow.
- **The substitute then produced a false failure, and the reason generalises.**
  It reported 97 of 278 `fixtures/analyses/*.json` differing. Every differing
  field was a mutation field and no other. The real check 5 "compares mutation
  only where the fixture has it" — already recorded as DIVERGENCES entry 31 and
  its check-5 note. A check rebuilt from the obligation rather than from the
  harness compared the fields its author thought to compare, which is this
  repository's most familiar defect arriving inside the instrument built to
  replace a missing one.

## The defect

`Store::register` inserts by hash with last-writer-wins, so for an object bound
under several names the by-hash index holds whichever alias elaborated LAST.
Every §7.1 symbol read its name from that index, so script bytes were a function
of publication order. Eleven lookups in `prove.rs` were repointed onto two new
accessors on `Store`.

**Why deleting the field was NOT available**, unlike the §6.1 repair which
deleted `FuncInfo::param_names` outright: §7.1's fallback clause REQUIRES the
by-hash record to stay reachable with its own stored name, for an object no name
currently binds. The strongest enforcement here is therefore a returned RECORD,
not an absent field — the accessor hands back the whole record so a caller
cannot take a sort name from one alias and its constructor names from another.

## What the corpus does and does not exercise

Two objects are bound under two names. They behave completely differently, and
the difference is why the gate was green over this:

| object | aliases | reaches a symbol? |
|---|---|---|
| `f103d27e…` | `Interval` (ctor `Ival`) / `Run` (ctor `Run`) | YES — 33 of 618 scripts |
| `e715328a…` | `rot` / `rot-f` | NO — `rot` is non-recursive, so §7.2 inlines it and no `fn_` symbol is ever emitted |

So **no committed definition is a recursive object bound under two names**, and
the `fn_` half of §7.1 has no corpus witness at all. That is the accident §10's
byte oracle was resting on: the two kernels used DIFFERENT bases for function
symbols and agreed only because the one object that would have discriminated is
inlined. A unit probe supplies the missing witness.

## Verification

Against the real instruments, after applying the repair to the repository:

| check | before | after |
|---|---|---|
| `scripts` vs `fixtures/prove/scripts.txt`, `ls` order | 33 of 618 rows differed | **618/618 byte-identical** |
| same, reversed corpus order | — | **618/618 byte-identical** |
| `cargo test --features prove` | — | **184 passed, 0 failed** (153 lib + 2 + 9 + 8 + 4 + 8) |
| conformance, oracle mode | — | checks 1-4 and 9 PASS; **618 scripts byte-identical**; 249 transcripts byte-identical |

The only conformance FAIL is the solver pin: this machine carries z3 5.5.0 and
the ledger is settled under 4.16.0. Not this change, and not evaluable here —
the upgrade ladder's rung 2 is a cold re-derivation.

**The cross-kernel divergence, closed.** One recursive object bound under two
names, identical definitions, both kernels, both publication orders:

| feed order | Go before | `oathrs` before | both, after |
|---|---|---|---|
| alphabetical | `44755a68` | `33b8cbbd` | `44755a68` |
| reversed | `44755a68` | `44755a68` | `44755a68` |

Four cells, one value. The diverging order was the ALPHABETICAL one, which is
what `ls examples/*.oath` feeds conformance.

**Outcome invariance, measured rather than derived.** A consistent renaming is
alpha-equivalent, so the logical content cannot move — but z3's heuristics are
not formally invariant under renaming, which makes this a question about the
TOOL and not about the world. Evidence: regenerating the entire fixture tree
changed ZERO of 249 verdict entries, and direct z3 runs on both variants of two
proven affected properties both returned `unsat`.

**An invalidated instrument, recorded because the number would have looked
fine.** A background job proving the affected module under both orders was
running when the release binary was rebuilt with the repair. Each order is a
separate invocation of the binary path, so order B may have run the REPAIRED
kernel and agreed for the wrong reason. The run was discarded rather than
reported. This is #218's stale-binary error inverted: there a measurement ran
against a patched binary after the source was restored, here against a repaired
binary after the measurement began.

## Found and deliberately not changed

- **`value.rs` `ctor_name` reads the by-hash record**, so a PRINTED constructor
  name is publication-order dependent in the way §7.1 forbids for symbols. §3.2
  defines no naming alias and the `verify/` transcripts pass byte-for-byte as
  they stand; no committed transcript prints an `Ival`/`Run` value, so nothing
  currently distinguishes the two readings. Changing it would be a §3 behaviour
  change with no normative warrant.
- **Four `name_of` diagnostic closures** (`prove.rs`, `main.rs`) still read the
  by-hash record. They produce text for a human, not a script symbol.
- **§7.5's campaign identity may now be short an input.** It requires binding
  "the FULL determinism context" of a proof outcome; §7.1 has just added the
  live name set to what script bytes are a function of, and the enumeration does
  not carry it. `oathrs` mirrors the list faithfully, so this is a
  SPECIFICATION gap rather than a kernel divergence — in a section whose own
  text says the list "silently went incomplete once before". Filed separately.
