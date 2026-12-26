# Blind round — SPEC §6.2 confinement

Run 2026-12-25 against commit `90d8f67`, which had added normative text to §6.2:
a value-typed field projected WITHOUT application is allowed. The previous blind
kernel derived the opposite from the pre-repair text and implemented `escapes`,
which is the live cross-kernel divergence on `gh-webhook`.

**Question.** Does the repaired text DETERMINE `confined` for a bare
value-typed-field projection? Not whether §6.2 is sufficient overall — whether
the one rule the repair added is derivable by a reader who has only the
specification.

**This is not a §13 claim and is deliberately not in the implementability
ledger.** §13 requires a round's `session_isolated` marker to be pre-registered
in a committed `DISPATCHED` revision so the isolation determination cannot be
relabelled once results are known. That was not done here: the round was
dispatched first. `check-implementability` refuses the entry for exactly that
reason, and backdating a pre-registration would defeat the check. Recorded here
as a development round under CLAUDE.md's definition of done.

## Surface

Prose only — `docs/SPEC.md`, surface digest
`52b679fa82e0a0efb26494478903c14b02bcaed36535c20a2be3b8e4f8ceaa1f`, preflight
PASS. `blind-export.py` gained a `6.2` section forbidding BOTH kernels (the Go
walker is the reference for the rule under test; `oathrs/src/analyze.rs` carries
the pre-repair reading), the fixtures, and the corpus.

**Why no corpus shipped, which was forced rather than chosen.**
`examples/leaky.oath` states in prose that the kernel "brands them ESCAPES" and
`examples/netcli.oath` that "the confinement checker says escapes" — the
verdicts for the corpus's only escape witnesses, written inside the corpus. A
round shipped the corpus would have READ two of its three escape controls
instead of deriving them. The exporter's content denylist also gained the
walker's own identifiers.

**Controls re-run before dispatch**, per that file's requirement: a nested
`CLAUDE.md`, a walker identifier, a planted `fixtures/analyses/` answer key and
a `.git` each fire; the clean tree reports nothing.

## Instrument

16 definitions, opaquely named `k01`–`k16`, covering every bullet of §6.2.
Ground truth was MEASURED from the reference in a throwaway store, not read off
it. 10 confined / 6 escapes, so an all-one-way answer is detectable. Task inputs
were supplied in the dispatch message rather than in the surface; they carry no
verdicts.

## Result: the added rule is derivable

The subject derived `confined` for a bare projection of an `Int`-typed field and
of a TYPE-VARIABLE-typed field, citing the added clauses — including the
sentence added in the second pass that answers the polymorphic-field objection.
It derived `escapes` for a bare projection of a FUNCTION-typed field, the
boundary the repair had to preserve. Target and all controls agree with the
reference, so the measurement discriminates.

That direction is weak evidence on its own: it agrees with the repair's author.
The weight is in the disagreements, about rules nobody asked it to examine.

## What had to be inferred, and the repairs

Each was confirmed against the artefact before repair, not accepted on the
subject's say-so — these are decidable claims, which the text settles whatever a
reader inherits.

1. **A `lam` shifts the target de Bruijn index.** §6.2's index bullet named only
   `let` and `match`. Taken literally the target does not follow the variable
   into a closure, no occurrence inside one matches, and every body whose
   capability use sits under an inner lambda is VACUOUSLY `confined` — the flag
   would have nothing to be true of. The subject supplied the shift from the
   blessed-closure bullet, the only sentence stating it, and stated only for the
   blessed case. *Repaired: the bullet now names `lam`, says entering one SETS
   the flag, and spells out the vacuity consequence.*

2. **Whether projection-and-application inherits the inner-lambda
   precondition.** "allowed under the same result rule" names only the result
   conjunct. The subject gave both readings, leaned restrictive on teleological
   grounds — the blessed-closure rule would do no work otherwise — and reported
   it as a gap rather than a derivation. BOTH kernels implement the restrictive
   reading, so the text was undetermined exactly where the implementations
   already agreed. *Repaired: both conjuncts stated explicitly.*

3. **That confinement composes bottom-up over the reference graph.** §6.1 states
   the missing-metadata case for termination; §6.2 had no counterpart.
   *Repaired, in §6.1's conservative direction.*

4. **The spelling of the empty verdict.** §6.2 said first-order parameters
   "receive an empty verdict" and gave no token, while §10 requires verdicts to
   match across kernels. *Repaired: normatively the empty string, with vector
   length tied to the declared parameter count.*

5. **That the enumerated catch-all is not exhaustive** — passing the parameter
   to a non-`confined` callee appears in none of its five forms.

6. **Over-application in the callee-argument rule** is not discussed.

### A defect the round found in the repair under test

90d8f67 added the value-typed-field case to the §6 summary's permitted list,
which carries NO inner-lambda qualifier, while §6.2 restricts it. So the repair
that fixed one summary/§6.2 mismatch had itself widened another — the
locally-repaired-globally-contradictory mode, arriving inside the repair that
fixed the previous instance of it. *Repaired: the qualifier is now on the list.*

## The arity question, and why the first reading of it was wrong

The round's instrument exposed a cross-kernel disagreement: `oath/confinement.go`
strips EVERY leading `lam` to collect parameters, while `oathrs` strips exactly
`param_names.len()`. They differ whenever a body is itself a closure, because a
tail-position `fn` is indistinguishable from a further parameter in the term.

**The first reading — that Go was wrong and should use the declared arity — was
refuted by measurement, and `codex` initially pressed for it too.** Put a
one-parameter definition whose body is a closure beside the two-parameter
definition with the same body:

    (defn k11       [] [(c {g (-> Int Int) n Int})] (-> Int Int)
      (fn [(y Int)] ((. c g) y)))
    (defn k11-as-two [] [(c {g (-> Int Int) n Int}) (y Int)] Int
      ((. c g) y))

Both store as ONE object, hash `41dbe899d561…`, with the declared parameter list
living in the per-NAME alias record (`param_names`). A confinement verdict is a
fact about the HASH (§8.1). So a verdict keyed on the declared list is not a
function of the hash at all: two aliases of one object would demand different
vectors for the same bytes. **The lambda spine is the only hash-derived basis
available, so the reference's reading is the correct one** and §6.2 now says so
explicitly, with that reasoning. The sentence this round first added — tying
vector length to the declared parameter count — was wrong and was retracted
before the change shipped; `oathrs` is the kernel that diverges here, and it
must be brought over by a blind round, not by copying.

## The real defect: `confined` read as permission to RETAIN

Dropping the arity framing leaves a defect that does not depend on it at all.
The pass-through rules ask only whether the callee's argument position is
`confined`; none of them asks whether the call is COMPLETE. An incomplete call
never invokes the callee — it builds a closure retaining the arguments already
supplied — so a `confined` position says nothing about it.

Two witnesses, both reported `confined` by BOTH kernels, both with spine equal
to declared arity so no arity disagreement is in play:

    (defn k17 [] [(f (-> Int Int))] (-> Int Int)
      (k01 f))                              ; k01 needs 2; f is retained
    (defn k19 [] [(f (-> Int Int))] (-> Int Int)
      (k01 (fn [(x Int)] (f x))))           ; retained via a BLESSED closure

`((k17 probe) 5)` and `((k19 probe) 5)` both evaluate to `105`: the authority is
invoked after the call that was supposed to confine it has returned. k19 is the
sharper of the two, because the blessed-closure rule's justification — the
callee only invokes the closure during the call and never keeps it — is false
exactly when the call is incomplete, since then the callee is not invoked at all.

A partial SELF-call cannot be returned: its type would have to satisfy
`C = (-> B C)`. Measured, not assumed — the first attempt at that witness was
rejected as ill-typed.

**Repaired in §6.2 as one COMPLETENESS rule covering all three pass-through
forms**, rather than as a condition on the form each witness happened to use.
Fixing only the referenced-callee bullet — the first repair attempted — closed
one door and left the blessed closure open, which is the regression-witness
trap: a witness proves the repaired door, and closing the class needs the full
set of doors derived from the claim.

## Why nothing caught any of it

- Partial application is deliberate language design, not an accident:
  `examples/exclusion.oath` exists to witness it, and §7.1 excludes it from
  PROVING rather than from the language. `apply2`'s parameters are `Int`, so no
  corpus definition passes a CAPABILITY partially.
- A parse of all 260 stored bodies — arity taken from each definition's own
  `fn` parameter list, type-argument lists excluded, with `map`=2, `sum`=1 and
  `apply2`=2 as hand-derived controls — finds exactly ONE under-applied call in
  the committed corpus: `spin-partial → apply2`, whose caller has no
  higher-order parameter. (The first version of that scan counted nested type
  parens as parameters and reported 157 under-applied calls — a recogniser
  written in the subject's own notation inheriting its ambiguity, caught by the
  controls.)

  **THAT SCAN DOES NOT SETTLE THE COMPLETENESS RULE'S CORPUS IMPACT, AND THIS
  WRITE-UP ORIGINALLY SAID IT DID.** Its arity came from each definition's
  DECLARED `fn` parameter list, and the rule is stated against the ANALYSED
  arity — the two differ whenever a body is itself a closure, which is the
  distinction the §6.2 repair above exists to make. A call supplying one
  argument to a callee declaring one parameter and analysing two is COMPLETE by
  that scan and INCOMPLETE by the rule, so the shape that matters most is
  exactly the shape the scan cannot see. Its population was the implementation's
  decomposition, not the claim's.

  What settles it is recomputing the verdict and comparing it against the one
  the store holds, over every object in `codebase/meta/` rather than every live
  name — a verdict is a fact about the HASH, and a `ref` can name a superseded
  object. 382 stored func objects, 72 carrying a higher-order verdict, 0
  drifted. Note what does NOT settle it: regenerating `fixtures/analyses/` and
  finding it byte-identical, which was the first measurement taken here.
  `oath fixtures` COPIES `Meta.Confinement`; it never recomputes it, so that
  comparison cannot move whatever the rule change was.
- The corpus's only function-returning definition is `spin-partial`, whose
  single parameter is first-order, so the arity disagreement is unexercised too
  and the two kernels agree on every committed definition.

A FUNCTION-TYPED field projected without application — the control CLAUDE.md
names as one that must not be deleted — is likewise unwitnessed by the corpus:
both kernels report `escapes`, and nothing would fail if it regressed.

## What landed after the round

The reference kernel now implements the completeness gate
(`oath/confinement.go`): `callComplete` is consulted before any of the three
pass-through forms is allowed, and the spine basis is one `analysedParams`
shared by the verdict vector and the completeness threshold rather than two
hand-written walks. `oathrs` still reads declared arity and still has no
completeness check; that repair is a blind round's, never a copy from `oath/`.

The gate moved one verdict in this round's OWN case set, which the round had
not predicted: `k15 = (k11 c)` passes its capability to a callee whose declared
arity is 1 and whose analysed spine is 2, so the call is incomplete and `c`
escapes. It is the `hold-tail` shape named above — the round listed k15 as a
Go/Rust divergence caused by the arity basis, and it is really a second witness
of the completeness defect. The committed corpus contains no instance.

## Residual risk

The dispatch ROOT is verified isolated; the SESSION is not. The subject
disclosed, unprompted, that it held the primary working directory path and the
tool names of two `oath` MCP servers, reported calling neither, and named the
two places it wanted an implementation as gaps instead. It also shares this
session's model and priors, so it cannot witness an assumption only a Claude
session would make. Task-input selection was made by the repair's author: the
16 cases cover every bullet, but the selection is a judgment and the round
cannot certify it as complete coverage.
