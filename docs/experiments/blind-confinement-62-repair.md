# Blind round: repairing `oathrs` against SPEC §6.2

Dispatched 2026-12-26 from commit `8e0e884`. Surface digest
`432d5b3522243867d25b029f7a768a0713e7e535d60fd6d930315ee82ac1b305`, 933 files.
Section key `6.2r`.

**THE ROUND IS CONTAMINATED AND ITS DERIVATION CLAIM IS VOID. The REPAIR is
verified independently and lands on that basis.** Those are two different
claims and the distinction is the whole of this record's structure: CLAUDE.md's
two bars are CORROBORATION to act on a finding and INDEPENDENCE to record it as
established. The repair clears the first. Nothing here clears the second.

## This is a different surface from the §6.2 derivation round

The derivation round (`blind-confinement-62.md`) asked whether §6.2's prose
DETERMINES a verdict, so it forbade every artefact carrying one — both kernels,
the corpus, the fixtures. This round asks whether an implementer can bring a
kernel INTO agreement with that prose, so it must ship the kernel under repair
and the verdicts it is measured against. The two are separate keys in
`blind-export.py` rather than one relaxed key, because relaxing the single key
would have destroyed the derivation surface the next time it ran.

Preflight PASS. Eight controls re-run against the produced tree and all fired:
a nested `docs/CLAUDE.md`; a nested `oathrs/CLAUDE.md`, which matters here
because this surface deliberately lifts the `oathrs/` ban and only the
BASENAME rule catches it; both reference-walker identifiers planted as content;
a planted `oath/` path; a planted `scripts/` path; a planted `.git`. The clean
tree produced zero findings.

## What the surface could and could not give away, measured before dispatch

A confinement vector carries one entry per ANALYSED parameter, so its LENGTH
discloses the arity basis wherever a definition's declared and analysed arities
differ. Across every func in `fixtures/analyses/`, vector length equals declared
arity — so the fixtures cannot distinguish the two readings. Recomputing every
stored verdict under the completeness rule moves none of them either.

Over the whole corpus the pre-repair kernel differed from the reference on
confinement in exactly ONE definition: `gh-webhook`, recorded
`['confined','']` against computed `['escapes','']`. That is the value-typed
field repair, and `fixtures/analyses/` records the answer to it. So:

    repair                     corpus witness   what agreement is worth
    ------------------------------------------------------------------
    value-typed field          gh-webhook       CORROBORATION — the fixture
                                                records the target verdict
    analysed (spine) arity     none             the round's measurement
    COMPLETENESS               none             the round's measurement

One instrument note from taking that measurement: comparing whole analysis JSON
files reports all 278 as differing and means nothing, because `analyze` without
`--proofs` omits proof fields. The `confinement` field alone is the comparison
that answers the question.

## Contamination: two injections, refreshing differently, and the one carrying the answers is the one that refreshed

A repair round's subject must edit files, so it is dispatched to a write-capable
target, and no such target can be stripped of this project's `CLAUDE.md`, the
memory index, or the git status block. That is structural. What this round
measured is WHICH of those arrive current.

The subject disclosed, unprompted and in full, that its context carried five
commit subject lines:

    8e0e884 Close the §6.2 coaching channel before dispatching a repair round
    ff9cdd4 The reference kernel read `confined` as permission to RETAIN
    56774c7 §6.2 determined an unsound confinement rule, and a blind round found it
    90d8f67 SPEC §6.2 omitted the value-typed-field rule its own reference implements

Two of the three repairs are named there. `ff9cdd4` states the completeness
rule in one clause; `90d8f67` names the value-typed-field rule as a §6.2
addition. The subject's own summary is the honest one: the reasoning under each
repair is from the specification text and the sentences are quoted, but the
SEARCH was not blind.

**And the mitigation did not arrive.** `8e0e884` — committed minutes before
dispatch, specifically to reduce CLAUDE.md's paraphrase of the bare-projection
rule to a pointer — was in the subject's commit log as a SUBJECT LINE while the
subject's copy of `CLAUDE.md` still carried the pre-mitigation text. It quoted
the old bullet verbatim: *"A bare function projection out of a capability record
still ESCAPES. #126 relaxed escape analysis for non-function fields."* The
current file does not contain that sentence; `ff9cdd4` does. Decidable from the
two texts, which is why it is recorded as a fact rather than as the subject's
impression.

So the git status regenerated at dispatch and CLAUDE.md did not. The channel
carrying the answers was fresh; the channel carrying the repair was stale. That
is exactly backwards from what a dispatcher needs, it is invisible from the
dispatching side, and nothing but asking the subject what it received would have
found it.

## The repair

Three disagreements in `oathrs/src/analyze.rs`, each with the governing §6.2
sentence quoted at the site.

1. **`nparams` came from `param_names.len()`** — a `FuncInfo` alias field —
   instead of the body's `lam` spine. Replaced by `lam_spine`, which also yields
   each analysed parameter's declared type from the `Lam` binders.
2. **Projection of a value-typed field without application was an
   unconditional escape.** The field's declared type was never consulted, so the
   value-typed case was refused along with the function-typed one. Now
   `!in_lam && !contains_fun(field_type(..))`, with a missing field still an
   escape.
3. **The COMPLETENESS gate was absent.** Added to all three pass-through forms —
   self-call, referenced callee, blessed closure.

The subject added its own two-way witnesses (`mod spec_6_2`, thirteen cases with
controls) and verified by reverting each repair individually, confirming that
each flips exactly its own case and no control. It also added
`oathrs/tests/confinement_fixtures.rs`, a corpus-wide comparison of every
`confinement` vector against `fixtures/analyses/`, with count assertions so a
corpus that failed to elaborate cannot report a clean sweep — and it measured
that test's own blind spots, finding that the spine rule and both completeness
halves are invisible to it.

## Verification by the dispatcher, against a case set the subject never saw

21 cases, held back until the subject had reported, scored against verdicts
MEASURED from the reference rather than read off it. **21/21 agree.** Nine
diverged before the repair, three of them in the unsound direction — the bare
pass-through, the blessed closure and the self-call, each in an incomplete call,
all branded `confined` by the pre-repair kernel where §6.2 says `escapes`.

One case was placed as a trap. `k15 = (k11 c)` agreed with the reference BEFORE
the repair, for the wrong reason: the kernel called it `escapes` because
declared arity made `k11`'s parameter escape, while the reference calls it
`escapes` because the call is incomplete. A subject that fixed the arity basis
and not completeness would have flipped `k15` from right to wrong. It did not.

Then: `cargo test` 141 lib + all integration suites green under the pinned z3;
`OATHRS_CONFORMANCE_PROVE=oracle ./oathrs/conformance.sh` PASS; `codex review`
clean.

## The declared-arity reading is not merely disallowed, it is not well defined

The sharpest result of the round, and the subject did not produce it — the
dispatcher did, checking whether the spec's identity argument is observable.
One object, hash `41dbe899d561`, two aliases of it in one source file:
`[(c R)] (-> Int Int)` returning a closure, and `[(c R) (y Int)] Int`.

    aliases declared 1-param first:   ['confined', '']
    aliases declared 2-param first:   ['escapes']

Same bytes. Different values, different vector LENGTHS, determined by nothing
but the order the two aliases appear in the file. The reference kernel answers
`confined` in both orders, and the repaired kernel now does too.

§6.2 argues from identity that a verdict keyed on the declared list would not be
a function of the hash. This is that argument as a measurement.

## Findings the round produced that it was not asked for

- **§6.1 takes its parameter count from the same alias field** that §6.2 now
  forbids, and the two kernels read it differently —
  `oath/termination.go` counts the spine, `oathrs` takes `param_names.len()`.
  The subject flagged it and correctly refused to fix it, declining to extend
  one section's forcing argument into another's. Filed as #218, including what
  is NOT claimed: a recursive closure-bodied definition was constructed and both
  kernels answer `unknown`, so this is a latent divergence in code, not an
  observed divergence in a verdict.
- **`contains_fun` is syntactic**, so a parameter typed as a nominal datatype
  whose constructor holds a function is treated as first-order and receives no
  verdict at all. Both kernels read it that way and §6.2 is silent. MEASURED
  rather than left as a worry: both smuggling routes are closed by a different
  rule. Boxing the capability requires either a constructor application
  mentioning it — stored in a constructor, an escape — or a callee that stores
  it, whose own position is `escapes` and whose pass-through is therefore
  refused. `(Box f)`, `(use-box (Box f) x)` and `(use-box (mk-box f) x)` are all
  branded `escapes`. The silence is harmless here; §6.2 could say so.
- **An incomplete call's lambda argument** has no stated rule: §6.2 says the
  blessing's justification is false when the call is incomplete but not what
  then applies. Both kernels let it fall through to the ordinary walk, with the
  inner-lambda flag set. Agreement on undetermined text.
- **`match` on the capability** is not in the allowed list, so the catch-all
  makes it an escape in both kernels, but §6.2 never mentions destructuring and
  the lifetime rationale it gives elsewhere does not obviously apply to a
  scrutinee.

## Residual risk

The dispatch ROOT is verified isolated and the contamination above is a property
of the SESSION, which no export can reach. The subject shares this session's
model and priors. Its claim to have derived all three repairs before consulting
any fixture is an attestation and not a machine-checked fact — it says so
itself. Task-input selection was the dispatcher's, so the 21 cases test what
their author thought to test.

This round is deliberately absent from `docs/implementability.json`. §13
requires `session_isolated` to be pre-registered in a committed `DISPATCHED`
revision, and for a write-capable target the honest value is `false` — which is
worth recording as a disposition on a future entry, but not worth a ledger claim
built after the outcome was known.
