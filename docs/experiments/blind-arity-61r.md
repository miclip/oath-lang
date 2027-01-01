# Repairing the arity basis in `oathrs` (§6.1, §6.1.1, §7.2)

**THE ROUND IS CONTAMINATED AND ITS DERIVATION CLAIM IS VOID. The REPAIR is
verified independently and lands on that basis.** Details in "Contamination"
below; the verification it rests on is in "Scoring".

## What prompted it

The §6.2 repair round (`docs/experiments/blind-confinement-62-repair.md`) left an
out-of-scope observation: §6.1 took its parameter count from the same per-alias
field §6.2 had just forbidden. It was filed as #218 with an explicit "what is NOT
claimed" — a latent divergence in code, no verdict known to diverge, one
constructed definition on which both kernels answered `unknown`.

Both halves of that turned out to be false, and one definition was enough.

## Measurement, before any text was written

**Termination.** One object `b42e5c67c50b`, bound under `[(x L)] (-> L L)` with a
closure body and under `[(x L) (y L)] L`, recursing with descent at surface
position 1:

    source order          reference       oathrs
    2-param alias first   structural      structural
    1-param alias first   structural      unknown

The reference kernel's own stored metadata for that single hash differs between
the two runs — top-level `param_names` is `['x']` in one and `['x','y']` in the
other — which is §8.1 working as specified. Its VERDICT does not move, because
`terminationOf` counts the spine. `oathrs` read `param_names.len()`, so its
verdict moved with the field.

**Then the universe, derived from the claim rather than from the first site
found.** The claim is that every analysis producing a verdict field takes arity
from the hashed bytes. Ten sites in `oathrs` read the alias field — one in
`analyze.rs`, NINE in `prove.rs`. The reference takes the spine in all ten of its
own sites and reads `ParamNames` twice, both `if i < len(...)` display-name bounds
checks, never as an arity. The §6.2 round had repaired confinement and nothing
else.

**A proof outcome.** `register_fun` built the SMT `declare-fun` SIGNATURE from
that arity and `build_axiom` stripped lams by it, so a wrong arity emitted a
different script rather than mis-indexing one. Object `8883a31d9a0f`, one true
property:

    curried alias first   PROVEN 1/1      1/1 +
    plain alias first     PROVEN 1/1      0/1 -

No error, no timeout, `converged after round 0`. §10.5 requires proof outcomes to
match.

**Why no gate saw any of it.** Of 366 stored function objects carrying both a
confinement vector and a declared list, ZERO differ in length; 248
live-name-reachable, also zero. No corpus definition's body is a closure. So the
fixtures are green against a kernel using either basis, `fixtures/analyses/`
cannot disclose which is right, and conformance check 5 is green over the
divergence by construction. That measurement is what made a held-back case set
necessary rather than optional, and it is recorded at the `6.1r` key in
`scripts/blind-export.py` so the surface is a claim and not a hope.

## The reading question, settled by measurement

#218 kept a live path to "no change required": if §6.1's sentence already
determined the spine, only the Rust was wrong. A blind read of the then-current
`docs/SPEC.md` tested it. The export shipped that ONE file; the reader confirmed
it had received no repository instructions, no memory, no commit log and no
digest, so the history channel was closed for that run.

It answered "the spine" — and that agreement is weak evidence by the standing
calibration, since it is the answer the author already held. What the round rests
on is the DISAGREEMENT, and the thing it produced that nobody had written down:

- "§6.1 never says `n` is the spine length." A §6.1-only reader "could take 'the
  top-level lambda spine' to mean 'the spine of the declared parameters' and strip
  exactly `dParams` lambdas."
- The rule was stated normatively only in §6.2, "under a heading about a different
  analysis."
- "**§7.2 actively encourages that misreading** by using 'the function's arity' as
  a primitive notion (`dParams`) without saying it is the spine length."

The last was confirmed decidably at the line. So the path to "no change required"
closed, and not because a reader disagreed with the reference kernel.

## The specification repair is a consolidation

The definition was hoisted to the top of §6 as the one basis §6.1, §6.1.1, §6.2
and §7.2 all derive from — a definition living inside one of its four consumers is
how the other three drifted. §6.2 keeps a pointer plus what is actually about
confinement; §6.1 binds `n` to the analysed arity by name; §7.2 binds `dParams`.
The de Bruijn mapping `nparams-1-i` moved up with it, because the same read found
§6.1 needs it and only §6.2 stated it.

The hoisted text also states its own REACH — "where a rule below or in §7.2 needs
'the parameters', 'the parameter count' or 'the arity' of a definition, it means
these and never the declared list" — so the site set is derivable from the spec
instead of from a list someone wrote down.

## The repair the round produced

It went past the brief, correctly. Rather than correcting ten call sites it made
the basis EXCLUSIVE: `FuncInfo::param_names` is DELETED, and arity comes from a
single `Store::analysed_arity(hash)` derived from the hashed body. A later site
cannot take the wrong basis, because the field it would have to read no longer
exists. The dispatcher's framing — "fix ten sites" — was the enumerated-call-sites
approach this project's own rules warn against; the subject found the structural
owner instead.

It also added the §6.1 half of §10 obligation 4 to the fixture suite, which was
missing: only confinement had a corpus check, and the file is renamed
`analysis_fixtures.rs` accordingly. It reports gating that on the `prove` feature
because §6.1.1 says a solverless kernel takes the conservative branch, so recorded
`measure` verdicts are not that build's obligation — found by running
`--no-default-features` and watching it fail.

Worth keeping: its first termination witness PASSED against the defect, because it
descended at surface position 0. Under-stripping by one leaves the missing binder
treated as an ordinary inner `lam`, which pushes a slot of its own, so a position-0
descent still resolves. What the declared basis actually loses is the relation
WIDTH and the position set `0..n`, so the witness has to descend at a position the
declared list does not reach.

## Scoring — the dispatcher's instrument, not the subject's

A 14-name case set over 7 distinct objects, in both source orders, with reference
verdicts measured from the Go kernel BEFORE dispatch and withheld from the
subject:

    held-back termination cases   pre-repair   6 names / 3 objects diverged,
                                               every one order-dependent
                                  post-repair  14/14 agree in BOTH orders
    the proof witness             pre-repair   1/1 vs 0/1
                                  post-repair  1/1 in both orders

Re-run by the dispatcher, not taken from the subject's report: `cargo test
--features prove` 178 passed / 0 failed; 278/278 corpus analyses agree with the
committed fixtures on termination AND confinement (count-asserted, `>200`);
conformance checks 1, 2, 3, 4 and 9 PASS against a binary the harness rebuilt from
the patched source, with `618 direct-attempt scripts byte-identical`.

**Revert control, run by the dispatcher.** Mutating the single arity authority to
under-count by one fails both new test modules, §6.2's own completeness test and
eight further prove tests, and drops the held-back set from 14/14 to 4/14.
Restoring returns every one, byte-identically (`2ee72d048c91c488` both sides).

**One thing the local run could NOT establish.** `CONFORMANCE: FAIL` locally, on
`FAIL: solver mismatch` alone — this machine's z3 has moved to 5.5.0 while the
ledger pins 4.16.0. Every other check passed and CI passed the same gate at the
pinned version. So the absolute `measure` and `PROVEN` values above were taken
under 5.5.0 and are not ledger-certified; the ORDER-DEPENDENCE findings are
differentials within one solver and are unaffected. This is not a pin evaluation
and nothing here argues for a flip.

## Contamination

The subject's context answer, disclosed unprompted and in full: it received
`CLAUDE.md`, the user memory index, AND the recent commit subject lines —
including **`§6.1 and §7.2 left "the arity" undefined, and a proof outcome
moved`**, which names the answer before it opened the specification.

This was the dispatcher's doing and was foreseen. The export pins a COMMIT, so the
specification repair had to be committed before the root could be built, and the
HISTORY channel regenerates at dispatch. The §6.2 round had already recorded that
a guidance repair is in effect when the subject RECEIVES it, not when it is
committed; this is the same asymmetry met from the other side, where the thing the
log gives away is the finding rather than the mitigation.

For a REPAIR round that is tolerable by design — the subject is told which section
to bring the kernel into agreement with, so the answer is shipped deliberately —
and the repair stands on the held-back scoring above, which the subject never saw.
What it does void is any claim that the REPAIRED specification text is now
sufficient on its own. In particular the one question deliberately left open —
whether §7.2's "quantified axiom over the top-level parameters", the sentence
governing the very SMT signature that broke, is findable unaided — is NOT answered
by this round, and the sentence was deliberately left unedited so that a later,
uncontaminated round can still ask.

The subject was also dispatched to the write-capable target, which the startup
sequence names as void by construction for derivation claims. That was deliberate
and is the second independent reason the derivation claim does not stand.

## Findings the round produced that it was not asked for

- **§7.1 keys an SMT symbol on the per-alias metadata name**, and the by-hash index
  keeps whichever alias registered last, so for one object under two names the
  script BYTES depend on publication order even though no verdict now does. The
  same family as #218, one layer up, and NOT a kernel misreading — §7.1 says the
  symbol is the metadata name. Filed as #219 with what is and is not claimed: no
  byte diff has been witnessed and no outcome is known to move.
- `FuncInfo::prop_names` is per-alias and by-hash-overwritten in the same way; one
  read of it is a dead `let _ = &info.prop_names[pi];` kept for its panic
  side-effect, which will panic if two aliases declare different property counts.
  Untouched.
- §6 does not say what a kernel should do when the spine is SHORTER than the
  declared list. The gate should make it unreachable and the reference normalises
  to the spine on the object path, but nothing normative states the invariant.
- `n = 0` — a body that is not a `lam` — is discussed nowhere, reported by the
  blind READ rather than the repair.
- The export's BRIEF lists `oathrs/` under "do NOT read rules out of them" while
  `oathrs/` is the tree under repair. A real tension in the brief for repair
  rounds, reported by the subject; it resolved it by treating existing comments as
  evidence about a previous round rather than as a source of rules.

## An instrument defect this round found in its own preflight

`FORBIDDEN_CONTENT` pins the confinement walker's identifiers so a stray copy of
the reference rule is caught in the produced tree. It did not pin the arity
basis's: a planted `func analysedParams(...)` passed preflight SILENTLY, and
`lambdaBinders` was equally unpinned. Both are now pinned.

It was found by RUNNING the controls, and only after the control harness itself
was fixed — the first version called `preflight()` without the per-section state
`main()` builds, so the untouched root reported 928 findings and every planted
leak "fired" by inheriting that baseline. A probe that cannot tell a working guard
from a misconfigured one is the failure mode this repo has in writing, and it
appeared here in the guard for this very round.
