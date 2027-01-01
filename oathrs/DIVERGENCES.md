# DIVERGENCES — independent Rust kernel, Stage 1

Every place SPEC.md was ambiguous, silent, contradictory, or surprising while
implementing identity + the gate blind (no access to the Go reference). Each
entry: the spec section, the question, the choice I made, and whether a fixture
settled it. Entries marked **UNTESTED** are choices no fixture exercises — the
highest-risk spots for a hidden cross-kernel disagreement.

## Encoding / identity

1. **§1.2 — the two `var`s.** A `Ty` variable and a `Term` variable both have
   `k:"var"`, but a `Ty` carries its index in the field `var` while a `Term`
   carries it in `idx`. The struct field-order tables say so, but it is a trap:
   emitting a term variable's index under `"var"` (or vice versa) hashes
   everything downstream differently. Choice: `Ty::Var` → `"var"`, `Term::Var`
   → `"idx"`, both omitted when 0. *Disambiguated:* `map.json` shows
   `{"k":"var","var":1}` (type) alongside `{"k":"var","idx":1}` (term).

2. **§1.2 — record encodes `args` before `names`.** The Ty field order is
   `…hash, args, names`, so a record type/term emits its parallel value array
   *before* its (sorted) name array. Alphabetical intuition would flip them.
   Choice: follow field order literally. *Disambiguated:* `full-name.json`
   (`{"k":"record","args":[…],"names":["first","last"]}`).

3. **§1.1/§1.3 — operator names are HTML-escaped too.** The string-escape rule
   is stated for string *literals*, but `op` is also a JSON string, so the
   comparison operators `<` and `<=` serialize as `<` / `<=`. Easy to
   forget that the escape rule reaches operator names. Choice: run every emitted
   string (op, hash, field name, str literal) through the same escaper.
   *Disambiguated:* `length.json` (`"op":"<="`).

4. **§1.2 — `ctors` is always emitted for a `data` Def.** `ctors` is not in the
   "always present" list, yet the omit-when-empty rule would never fire (a data
   always has ≥1 constructor) and a zero-field constructor must still appear as
   `[]`. Choice: emit `ctors` whenever the Def is `data`; emit each empty
   constructor as `[]`. *Disambiguated:* `List.json` (`"ctors":[[],[…]]}` — the
   `Nil` arm is `[]`).

5. **Canonical bytes carry no trailing newline.** Never stated, but hash =
   `SHA-256(canonical bytes)` and each `canonical/<name>.json` must be
   byte-identical to what we emit. A trailing `\n` would break both. Choice:
   emit exactly the compact object, no newline. *Disambiguated:* the fixture
   files' own SHA-256 equals their `hashes.txt` value (verified: no trailing
   byte).

## Surface elaboration

6. **§1.4 — a 0-parameter `defn` gets no lambda.** "The body is wrapped in one
   `lam` per parameter" leaves the 0-parameter case implicit: then `Def.ty` is
   just the return type and `Def.body` is the bare term. Choice: 0 params → no
   `lam`, `ty = ret`, body checked directly against `ret`. *Disambiguated:*
   reject fixture `body_type_mismatch.oath` = `(defn bad [] [] Int true)` — only
   rejects correctly if the bare `true` body is synthesized as `Bool ≠ Int`.

7. **§1.4 — how to recognize the `[tyargs]` bracket in an application.** Grammar
   is `(name [tyargs] arg ...)` but nothing says how tyargs are told apart from a
   value argument. Choice: a leading square-bracket form immediately after the
   head is the type-argument list; there are no bracket-valued *terms* in the
   language, so this is unambiguous, and a 0-tyvar callee simply has no bracket.
   *Disambiguated:* corpus — `(length [Int] xs)` vs `(count x xs)`.

8. **§1.4 — primitives are recognized before name resolution.** The name-
   resolution order (local, self, constructor, stored fn) omits primitives
   entirely. Choice: if the application head is one of the literal primitive
   strings (`+ - * / % neg == < <= and or not ++ str-len`), elaborate a `prim`
   before attempting variable/ctor/fn resolution. **NOW TESTED** (was untested
   in stages 1-3): the `gate/accept` corpus added `def_named_like_primitive`
   (a def literally named `+`, whose callers' `(+ x x)` heads still resolve to
   the primitive) and `primitive_head_wins` (`(not not)` — head is the `not`
   primitive, the argument is a local variable `not` shadowing the name). My
   kernel accepts both, confirming the head-primitive-wins rule and that the
   *argument* position still resolves the shadowing local variable.

9. **§1.4 — constructor saturation vs. curried application.** "A constructor
   term is saturated by all remaining arguments; other applications elaborate to
   left-associated `app` chains." So a `ctor` collects its arguments into one
   flat `args` array, while a `self`/`ref`/local-var call nests `app`. Choice:
   exactly that. *Disambiguated:* `append.json` (`Cons` args are a flat array;
   `self`/`ref` calls are nested `app`).

10. **§1.2/§1.4 — "first field outermost" in a match arm.** Constructor fields
    become consecutive binders with the first field *outermost*, i.e. the
    highest de Bruijn index, and the last field is `var 0`. "Outermost" could be
    misread as index 0. Choice: push fields left-to-right so the last-declared
    field is innermost (`var 0`). *Disambiguated:* `append.json` `Cons h t`
    arm → `h` is `{"k":"var","idx":1}`, `t` is `{"k":"var"}`.

11. **§1.4/§9 — resolving a constructor to its ADT by name, when two ADTs share
    a hash.** `Interval` and `Run` are both `(data _ [] (_ Int Int))` and
    content-address to the *same* hash; only names distinguish them. Ctor
    resolution "scans the current name index in ascending name order and chooses
    the first ADT whose metadata contains the constructor name." Choice:
    implement that ascending-name scan over resolved data definitions. Works
    because constructor names are unique across the corpus. **UNTESTED edge:**
    no fixture has the same constructor name in two different ADTs, so the
    tie-break (ascending name wins) is unverified.

12. **§1.4 — cross-file, definition-before-use resolution.** Files reference
    each other (e.g. `sort.oath` uses `length`/`append`/`reverse` from
    `list.oath`). The task allowed either dependency ordering or lazy whole-
    corpus resolution; a referenced def's hash is the hash *I* computed. Choice:
    parse all files, then elaborate to a fixpoint, deferring any form that hits
    an unresolved name and retrying until no progress. *Disambiguated:* all 56
    hashes reproduce.

## The gate (static semantics)

13. **§2 — `rec` must be applied to exactly the ADT's parameters.** For a
    1-parameter ADT (`List`) the self-reference carries `args:[var0]`; for a
    0-parameter ADT (`Tree`) it carries no args. Choice: require `rec.args ==
    [Var0 … Var(n-1)]`, arity = ADT tyvars. *Disambiguated:* `List.json`
    (`{"k":"rec","args":[{"k":"var"}]}`) and `Tree.json` (`{"k":"rec"}`).

14. **§2 — instantiating constructor fields resolves `rec` to a concrete
    `data`.** When typechecking a `ctor`/`match`, each field type is instantiated
    by substituting the ADT's type arguments for `var` *and* rewriting `rec{args}`
    to `data{selfHash, args}`. Choice: a single `inst_field` pass does both.
    *Disambiguated indirectly:* the whole corpus type-checks (accept side of
    check 3) and every recursive-list/tree body relies on it.

15. **§2 — `==` "must not contain a function type."** I read this as: the shared
    operand type must contain no `fun` *anywhere* (including nested inside a
    data/record), not merely at the top level. Choice: recursive `contains_fun`.
    *Disambiguated (top level):* `eq_on_function.oath`. **NOW ALSO TESTED nested**
    (was untested): the `gate/reject` corpus added `eq_on_record_with_function`
    (`==` on a record type whose field is a function); my kernel rejects it,
    confirming the recursive `contains_fun` reading matches the reference.

16. **§2 — strict positivity through containers.** The polarity rule ("a `rec`
    argument to an arrow-free datatype keeps polarity, otherwise negative; the
    check conservatively over-rejects the covariant-through-an-arrow container").
    Choice: implemented polarity flipping plus a transitive `arrow-free` test on
    referenced datatypes; a `rec` in the type-arguments of an arrow-free
    container keeps polarity, otherwise it is treated as negative. **NOW TESTED**
    (was untested beyond the one direct-arrow reject): the new fixtures put both
    signs on trial — `gate/accept/positive_through_container` (`(data W [a]
    (Wrap a))` then a rose-tree `(data Rose [] (Node Int (W Rose)))` — `rec`
    nested in an arrow-free container in *positive* position) and
    `gate/reject/negative_through_container` (`(data D [] (C (-> (W D) Int)))` —
    the same nesting to the *left* of an arrow). My blind logic accepts the
    first and rejects the second, agreeing with the reference on first contact —
    the arrow-free-container polarity path that nothing had ever exercised.

17. **§2 — prop binders are concrete; the function's type variables are not in
    scope for props.** "Prop binders must be concrete (no `var`/`rec`)." I
    checked binders contain no `Var`/`Rec` and well-formed them with zero type
    variables in scope, and elaborate/check prop bodies with `nvars = 0` (only
    `self`'s tyarg count is tied to the def's tyvars). Choice as stated.
    **UNTESTED:** no prop in the corpus mentions a type variable, so "are the
    def's tyvars visible inside a prop?" is answered only by my reading of
    "concrete" + "a separate term scope containing only their binders."

## Suspected spec/fixture bugs (not just ambiguity)

- **§1.5 — the `zero_ctor_idx_omitted` golden does not contain a constructor.**
  Its note says "constructor index 0 omitted; bool false omitted", but the
  actual Def is `{"k":"func","tyvars":0,"ty":{"k":"bool"},"body":{"k":"bool"}}`
  — there is no `ctor` node at all; it only exercises `bool false` omission. The
  constructor-index-0 omission *is* exercised elsewhere (e.g. `Nil` in
  `length.json`), so identity is fine, but the dedicated golden is mislabeled and
  does not test what its name/note claim. Low severity; worth fixing the fixture
  so §1.5's "constructor index 0" clause has a real witness.

- **§1.5 vs §1.2 — "empty function `props`" is listed as a zero-value-omission
  case, which is correct, but "always-present" `Prop.binders`/`Prop.body` and
  the omitted-when-empty `props` array live at different levels (a `Prop`'s
  fields vs. the `Def`'s `props` list).** Not a contradiction once you separate
  the levels, but the bullet list in §1.5 reads as if they are peers. Minor
  wording hazard; both goldens (`empty_props_omitted`, `prop_body_always_present`)
  reproduce with my reading (omit the `props` array when empty; always emit a
  present `Prop`'s `binders` even when `[]`).

# DIVERGENCES — Stage 2 (dynamic conformance: eval, generation, analyses)

Checks 4-5. The evaluator, deterministic generation, the value printer, and the
§6 analyses had never been implemented independently, so the harvest is richer
than stage 1. **UNTESTED** marks a choice that no fixture actually exercises —
these are the real cross-kernel risk, because a passing conformance run does not
constrain them.

## Value printer / report format (§3.2, §5)

18. **The per-property line format is `{mark} prop {name:<24} {status}`** — mark
    is `✓` (U+2713) or `✗` (U+2717), then a literal ` prop `, the property name
    left-justified in a **24-column** field, a single separator space, then
    `passed 200 cases` or `FALSIFIED after N cases`. The 24 was reverse-engineered
    from a hexdump (status text begins at byte/col 32 = 1 mark + 6 `" prop "` +
    24 + 1). Nothing in the spec states this layout. *Disambiguated:* all 48
    `verify/*.txt` reproduce, including a name longer than 24
    (`antidistributes-over-append`), which shows the field does not truncate and
    the single separator space remains.

19. **`FALSIFIED after N cases` counts cases that PASSED before the failure**
    (0-indexed failing case): spin fails on case 0 → `after 0 cases`; bad-reverse
    on case 4 → `after 4 cases`. *Disambiguated* by both falsified fixtures.

20. **The counterexample line is `    counterexample: <inputs>` (4-space indent),
    inputs joined by `", "` in binder-declaration order, with an optional
    `  (runtime error: MSG)` (two leading spaces) appended** (§3.2). Inputs are
    printed from the *generated* values, before evaluation. *Disambiguated:*
    bad-reverse (two list inputs) and spin (the runtime-error suffix).

21. **Only two runtime-error message strings are observable.** `recursion too
    deep (likely non-termination)` (depth bound) is pinned by spin. The fuel
    message, `division by zero`, and `modulo by zero` are **UNTESTED** — every
    corpus function guards its divisors and nothing reaches the fuel bound, so my
    wording for those is a guess and could diverge.

22. **Value-printer branches beyond int/data are UNTESTED.** Only `Int` and data
    values (`(Cons -1 Nil)`, nullary `Nil` bare) appear in a counterexample. `Str`
    (Go `strconv.Quote`), `Record` (`{name value ...}`), `Closure` (`<fn>`), and
    the four `Native` renderings (`<fn x. x>`, `<fn x. A*x + B>`, `<fn _. V>`,
    `<fn {K→V ...} else D>`) are implemented from prose only — no fixture produces
    them, so their exact bytes are unverified.

## Evaluator (§3, §3.1)

23. **The §3.1 depth bound (100,000) assumes a growable host stack.** A direct
    recursive evaluator overflows Rust's 8 MiB main stack long before depth
    100,000, so the whole program runs on a worker thread with a 2 GiB stack (Go,
    the reference host, grows goroutine stacks automatically). Without this the
    kernel aborts instead of reporting the depth error. *Disambiguated:* spin's
    `recursion too deep` only reproduces once the host can actually reach the
    bound.

24. **Fuel accounting is barely constrained.** I charge 1 unit per term-node
    evaluation and 1 per application (§3.1). The *only* resource-bound fixture is
    spin, which hits the **depth** bound (~100k levels, well under the 2,000,000
    fuel), so the exact fuel count is never observed. A definition sitting exactly
    at the fuel boundary could reveal an off-by-some in my per-node vs
    per-application charging. **UNTESTED.**

25. **`ref`/`self` re-evaluate the definition body on every use** (§3), producing
    a fresh closure each time; `self` resolves against the *enclosing* def hash
    threaded through evaluation. Correct for the corpus, but the only stress case
    (spin) is a single self-call; mutual or nested self/ref interplay is lightly
    exercised.

## Deterministic generation (§4)

26. **Whether a single-candidate data choice consumes a draw is UNTESTED but
    assumed YES.** At size ≤ 0 the generator picks "uniformly among constructors
    with no recursive field"; when there is exactly one (e.g. `Nil` for a list at
    size 0) I still call `below(1)` (always 0, but it advances splitmix). This
    matters only when more values are generated *after* the size-0 sub-draw within
    the same case. In bad-reverse's reproduced counterexample the forced `Nil`
    happens to be the very last draw, so the fixtures do NOT distinguish
    draw-vs-no-draw here. A def whose counterexample depends on a size-0 sub-draw
    ordering could diverge.

27. **Passing properties do not constrain generation at all.** A property that is
    true for every input reports `passed 200 cases` under *any* generator, so of
    the whole §4 machinery only two things are actually pinned: integer generation
    (spin's `-1`) and `List Int` generation (bad-reverse's two lists). Everything
    else — the `Str` alphabet/length, `Bool`, `Int -> Int` identity/affine/table,
    general table functions (`n = 1 + below(3)`, key-then-value order, trailing
    default), record generation, and the exact recursion/`below` draw order for
    data — is implemented to spec but **UNTESTED** for draw-exactness. This is the
    single largest unverified surface in stage 2.

28. **Seed derivation and splitmix64 are exact and validated.** `base` = BE u64 of
    the first 8 hash bytes; `s = base ^ (pi<<32) ^ (c * 0xD1B54A32D192ED03)`;
    `size = c mod 8`; each case reseeds from its own `c` (draws do not carry across
    cases). Reproducing both counterexamples byte-for-byte pins these.

## Termination (§6.1)

29. **The lexicographic multi-position descent is exercised only by `merge`.** My
    implementation backtracks over head positions, discharges `lt` sites, and
    recurses `eq` sites on the remaining positions; merge (descends xs on one
    branch, ys on the other) verifies `structural`. Single-position descent
    (length, map, sum, …) and the `unknown` cases (spin) also reproduce. The
    "self without a full application spine is conservative" clause is **UNTESTED**
    (every self-call in the corpus is fully applied).

## Confinement (§6.2)

30. **The blessed-closure rule and the whole `inLam` machinery are UNTESTED.** No
    example body contains a `(fn ...)` literal or any inner lambda, so `inLam` is
    always false throughout, and the "lambda passed to a confined callee position
    is a blessed closure" path (the `(map (fn [u] ((. net fetch) u)) urls)` idiom
    from the spec) never fires. Implemented from prose; unverified. The five
    higher-order params that *are* tested (greet/greet-or-guest `net` → confined,
    map `f` → confined, leak/stash `net` → escapes) all reproduce, including
    "a type variable in result position counts as data" (map's `f : a -> b`).

## Mutation (§6.3)

31. **Mutation scores are STORE METADATA, recorded selectively — a conforming
    kernel cannot predict WHICH definitions carry one.** My engine reproduces all
    **41** fixture-recorded scores exactly (abs 3/5, length 7/7, merge 8/11, rot
    20/22, e-mod 17/20, t-member 4/5, …). But four `tested`/`proven` definitions
    with well-defined, non-empty mutation sets — `count`, `rot-h2`, `rot-h3`,
    `rot-hl` — carry **no** score in the fixtures (I compute 3/9, 9/9, 10/12,
    10/12). §8 makes mutation a per-hash verdict field populated by an explicit
    `oath mutate`; it is not a pure function of the `Def`. Consequence: check 5
    can only assert "every score the reference recorded, we reproduce" — my
    harness compares mutation *only where the fixture has it*.

32. **The self-chain "forgot to recurse" mutation fires only at the MAXIMAL
    application**, not at inner sub-applications of the same chain. I gate it on
    "this App is not the function-child of another App". Firing it at every
    sub-app would inflate totals. *Disambiguated* by matching counts (e.g. abs 5,
    count 9, merge 11).

33. **Match-arm-body swaps cover ALL pairs `(i,j)` with `i<j`, not just
    adjacent**, and cross-arity swaps are left in the candidate set to be rejected
    by the typecheck gate (de Bruijn misalignment). Int-literal mutations are
    `{old+1, old-1, 0}` minus the unchanged value, with exact duplicates collapsed
    by the by-hash dedup (original hash pre-seeded, typecheck-failing mutants
    dropped before counting). All *disambiguated* by matching the 41 totals.

## Guarantee / analyses coupling

34. **Check-5 files depend on check-6 (SMT) outputs, so stage 2 cannot fully
    satisfy them.** The `analyses/*.json` guarantee block carries a proof-derived
    `level: "proven"` and a `proven: N` count (§7.3) for 30 definitions. These
    come from the SMT prover, which the brief defers to stage 3. I compute the
    testing-derived base level (`asserted`/`tested`/`falsified`) and omit
    `proven`; my harness compares `level` modulo the proof upgrade
    (`proven` ≡ `tested`) and skips `proven`. The MANIFEST lists analyses (5) and
    proof (6) as separate checks, but the analyses *level* is not reconstructible
    without the proof outcomes — worth flagging as a spec/fixture coupling.

35. **Field presence in the analyses record is conditional and had to be
    inferred:** `termination`/`confinement` for every func; `cases: 200` iff
    `level ∈ {tested, proven}`; `mutants_*` only when a score exists AND is
    non-zero (`abs-small` has a body with no mutable node → 0 mutants → the fields
    are omitted, like a zero-value omission); `proven` iff `> 0`. Data defs carry
    only `name/hash/kind/level:"asserted"`.

## Suspected bug / fixture issue (stage 2)

- **The check-5 fixture set is internally inconsistent for mutation.** It presents
  `analyses/*.json` as the ground truth for "mutation ... match", yet four
  `tested`/`proven` definitions omit their (well-defined) mutation scores because
  `oath mutate` was never run on them in the reference store. A second
  implementation doing a naive byte/field comparison of the whole file will fail
  on `count`, `rot-h2`, `rot-h3`, `rot-hl` through no fault of its analysis
  engine. Either those scores should be materialized, or the manifest should state
  that mutation presence is store state, not a derived verdict.

# DIVERGENCES — Stage 3 (SMT / proof conformance: checks 6 + full 5)

Check 6, and the proof-derived upgrade that closes check 5 at full byte
equality. The SMT-LIB generation had never been implemented independently and,
as expected, produced the richest harvest. There is NO byte-level `.smt2`
fixture — only `prove/outcomes.json` (per property: `proven` true/false) — so my
encoding only has to be *logically* faithful enough that z3 4.16.0 returns the
same sat/unsat. All 48 definitions / 189 property outcomes reproduce.

## The load-bearing finding: lemma availability is a FIXPOINT, not an order

36. **§7.2's "proven earlier in the same run" underspecifies the lemma set; the
    real behaviour is a fixpoint over all-but-self proven properties.**
    `reverse.involution` (property index 0) is `proven` in the reference, but its
    inductive step needs `antidistributes-over-append` (index 1) as a lemma. Read
    literally — self-lemmas are only *earlier-indexed* proven props — involution
    cannot use a later sibling and z3 cannot close it: I got exactly 188/189,
    missing only involution. The reconciliation is §7.3's metadata: `proven_props`
    ACCUMULATES across `prove` runs, so by the time outcomes are recorded, BOTH
    of reverse's props are prior lemmas, each excluded only from its own proof. I
    reproduce this with a fixpoint — a property's self-lemmas are every OTHER
    proven property of the same definition, iterated to stability — which flips
    involution to proven and yields 189/189. This is precisely the "outcome
    depends on which lemmas exist when a prop is attempted" caveat the brief
    flagged. **Suspected spec bug:** §7.2 as written yields 188/189; it should say
    the lemma set is the fixpoint of proven props (all-but-self), or that outcomes
    are read after `proven_props` stabilises.

## Translation choices (SPEC §7.1, §7.2)

37. **Internal SMT naming (no byte fixture to match).** §7.1 prescribes sanitized
    sort/constructor/selector names (`Rec_<field>_<sort>`, `mk_<recordSort>_…`,
    `<constructor>_<fieldIndex>`, data names from metadata + type-arg sorts).
    Since only outcomes are checked, I use my own consistent scheme (data sort
    `T<hash8>_<argsorts>`, ctor `<Ctor>_<sort>`, selector `<ctor>_<idx>`, record
    `Rec_<field>_<sort>` with ctor `mk_<sort>`). A DIFFERENT-but-equivalent
    encoding; outcomes match. The §7.1 collision warning about metadata-derived
    names is sidestepped (hash-prefixed) and therefore **UNTESTED**.

38. **`/` and `%` exclusion fails the whole goal.** Any property whose
    translation reaches `/` or `%` — directly, or through an inlined non-recursive
    callee — aborts translation and is unproven. This is why `e-div`, `e-mod`
    (all), and every `rot*` variant (rot uses `%`) are 0/n. `rot` is
    non-recursive, so the `%` surfaces in the inlined goal and kills it before any
    z3 call (fast, no timeout).

39. **Induction is single-binder, structural, over datatype binders only.**
    `rle-expand` recurses on an `Int` (`n-1`); its only datatype binder is `Run`
    (one constructor, no self-recursive field → empty induction hypothesis) → z3
    cannot discharge → 0/5. `merge` needs a lexicographic 2-binder induction;
    single-binder leaves the other branch's self-call undischarged → 0/3. Both
    match, and both fall out of the single-binder rule with no special-casing —
    the `merge.oath` comment ("a prover rung that does not exist yet") is
    reproduced exactly.

40. **Quantifier-free `sat` = refutation; induction only when quantified.** With
    no recursive-function axioms or quantified lemmas present (e.g. `abs-small`
    once `abs` is inlined), z3's `sat` is a genuine refutation and I skip
    induction (SPEC §7.2). `abs-small.bounded-wrongly` is refuted → unproven,
    matching the "undertested" exhibit. This also makes every non-recursive
    Int/Bool/record/interval definition decide instantly.

    *Surface note (verified 2026-08-06).* The two kernels reach that verdict by
    different routes and say so differently. Go loads three quantified lemmas
    about `abs`, so its `sat` is NOT a refutation and it prints `· unproven
    bounded-wrongly  no direct proof; induction did not discharge`. My CLI
    prints only the tally — `abs-small\t0/1\t-` — so the refutation is internal
    and never rendered. Both record `proven: false`, so conformance is
    unaffected; the divergence is in the reason, not the outcome. Neither
    kernel prints a counterexample here.

41. **Recursion axiom gated on totality (§7).** A recursive callee is
    `declare-fun` + a `forall` defining-equation axiom with the application as
    `:pattern`, but only when its termination verdict is total; otherwise it is
    left uninterpreted. No non-total recursive callee reaches a provable goal in
    this corpus, so the ex-falso soundness guard is correct-by-construction but
    **UNTESTED** here.

42. **Non-recursive callees inlined by beta-reduction; `self` treated as a call
    to the definition.** Matches §7.2. `match` becomes a tester/selector `ite`
    chain; records are single-constructor datatypes; function-typed values use
    `(Array dom cod)` + nested `select`.

## Timeout and outcome stability

43. **Per-goal solver budget: the spec's 15 s is normative and now the default;
    a shorter budget is outcome-affecting — CONFIRMED IN CI.** Every goal that is
    provable at all in this corpus closes well under a second on fast hardware
    once its lemmas are present, so an initial 4 s budget reproduced all 189
    outcomes locally at ~a third of the wall-clock, and I flagged (matching the
    stage-2 brief's caveat) that a loaded/slow machine could push a borderline
    goal past a short budget and flip an outcome. **That prediction was validated
    empirically:** the GitHub Actions conformance job (ubuntu runner, slower than
    the dev Mac, z3 pinned 4.16.0) failed check 6 with "proof outcomes differ for:
    sum" — one of `sum`'s inductive goals crossed the 4 s budget on slower
    hardware, and check 5's `sum` analysis file diverged in consequence.
    **Resolution:** the budget defaults to the spec's normative 15 s and is
    configurable via the `OATHRS_Z3_TIMEOUT_MS` env var (milliseconds, must be
    > 0) so fast local runs can still opt down explicitly. Enforced with z3 `-t:`
    (soft) plus a `-T:` hard process cap (`ms/1000 + 2` s) so a runaway quantified
    goal cannot hang the run. The lesson generalizes: any wall-clock budget below
    the spec's is a latent conformance hazard on unknown hardware — the deviation
    was documented, but "documented" is not "safe," and CI is where such
    load-dependent divergences actually surface.

44. **`sat` vs `unknown` are not distinguished in the outcome.** I record proven
    only on `unsat`; `sat`/`unknown`/timeout/process-failure all map to
    `proven: false`, because `outcomes.json` records only a boolean. §7
    distinguishes refuted (report the model) from unproven for *reporting*; the
    fixture does not, and no proof **method** is recorded either, so §10 point 5's
    "methods MAY differ" is moot against this fixture.

45. **Falsified definitions are never proved (§7.3).** `spin`, `bad-reverse`: all
    props `proven: false`, because the tested→proven upgrade requires a prior
    `tested` level and I skip proving falsified defs entirely. Notably
    `bad-reverse.involution` would be trivially provable (reverse≡identity ⟹
    xs==xs) but is correctly left unproven because the definition is falsified.

## Performance note

- Check 6 is the slow gate: one z3 subprocess per goal plus structural
  induction, ~7 min at the 4 s budget (dominated by the ~40 genuinely-unprovable
  goals that run to the timeout, re-attempted as the lemma fixpoint iterates).
  This is inherent to driving a real solver per property and is documented rather
  than hidden.

# DIVERGENCES — Stage 4 (the wasm32 port: host assumptions made explicit)

Cross-compiling the kernel to `wasm32-wasip1` (target added via rustup; no wasm
runtime is installed here, so the deliverable is the green cross-compile plus a
documented `wasmtime` invocation — see `wasm-demo.sh`). The port is the sharpest
lens yet on what the kernel silently assumes about its host.

46. **Structure: pure library + native-only prover.** The kernel is now a library
    crate (`src/lib.rs`: identity, gate, eval, gen, verify, analyses) plus a thin
    CLI binary. The library is pure computation — it imports ZERO host functions —
    so it cross-compiles to wasm unchanged and would embed in a browser
    (`wasm32-unknown-unknown`) equally well. Only the CLI binary pulls host I/O.
    Chosen target `wasm32-wasip1` over `unknown-unknown`: the library needs no
    shim either way, and WASI covers the CLI's file/args/stdio with no
    hand-written JS glue. The built `oathrs.wasm` imports ONLY
    `wasi_snapshot_preview1` (16 functions: args, `path_open`/`fd_read`/`fd_write`
    under a `--dir` preopen, `random_get`, `proc_exit`) — verified by parsing the
    module's import section; no z3, no thread, no custom host.

47. **z3-as-subprocess is impossible in wasm ⇒ `prove` is native-only, behind a
    default cargo feature.** `--no-default-features` drops the `prove` module (the
    sole `std::process` user) cleanly. **Conformance consequence:** a pure-wasm
    deployment can run checks 1-5 *minus the proof-derived guarantee upgrade*
    (identity, gate, verify, termination/confinement/mutation, testing level).
    Check 6 and check 5's `level:"proven"`/`proven` fields require the native
    build with the `prove` feature and a z3 on PATH. This is an inherent host
    dependency of the SMT boundary (§7.1), not a portability defect.

48. **The §3.1 depth bound is a host-stack assumption, and wasm makes it
    unavoidable.** Stage 2 already found the evaluator recurses one host frame per
    nested Oath evaluation, needing a 2 GiB worker thread natively to reach the
    100,000 depth bound before overflowing. wasm32 has **no threads**, so that
    escape hatch is gone: the module runs on its own linear-memory stack (~1 MiB
    by default), which reaches far fewer than 100,000 frames. **Consequence for
    conformance:** on a default wasm build, a deep evaluation — the non-terminating
    `spin`, which walks to the depth bound — traps (wasm stack exhaustion) instead
    of producing the normative `recursion too deep (likely non-termination)`
    counterexample, so `spin`'s verify transcript is NOT reproducible on wasm
    without extra configuration. Terminating examples (lists ≤ 7, trees ≤ 7) stay
    well within the default stack, so the hash+gate+verify demo works. Reproducing
    the depth-bound case on wasm requires a larger stack, configured at build time
    (`RUSTFLAGS='-C link-arg=-zstack-size=<bytes>'`) and/or by the runtime
    (`wasmtime --max-wasm-stack=<bytes>`). The clean fix — a heap-allocated
    explicit evaluation stack so depth is independent of the host — is noted but
    out of scope for this port; the compromise is documented rather than hidden.
    The reference (Go, growable goroutine stacks) never had to confront this,
    which is exactly why the assumption stayed invisible until an independent
    port on a non-growable stack surfaced it — twice now.

49. **Determinism survives the host RNG.** `random_get` appears among the wasm
    imports because Rust's default `HashMap`/`HashSet` seed their hasher from the
    OS RNG. No kernel output depends on hash-map iteration order — everything that
    is serialized or compared uses `BTreeMap`/`Vec` (the object store, sort/order
    outputs) while `HashSet`/`HashMap` are used only for membership (positivity
    `visited`, mutation `seen`, elaboration name sets). So native and wasm produce
    identical hashes/verdicts/counterexamples despite per-run hasher seeding. This
    is a latent invariant, not an enforced one: any future code that iterates a
    `HashMap` into hashed or printed output would diverge across hosts (and across
    runs). **UNTESTED** here beyond the argument, since no wasm runtime was
    available to diff outputs — but the import surface confirms the RNG is the
    only nondeterminism source, and it is confined to hashing.

50. **`conformance.sh` stays native-only, by design.** It exercises the `prove`
    feature and (via `spin`) the full depth bound, neither of which a portable
    wasm build supports, and no runtime is installed to execute wasm here. The
    wasm deliverable is therefore a separate `wasm-demo.sh` (green cross-compile +
    import audit + documented invocation); native `conformance.sh` remains green
    and unchanged.

# DIVERGENCES — Stage 5 addendum (fixpoint perf, issue #24)

51. **Fixpoint re-attempt gating (§7.2 permission, issue #24) — and a
    budget-sensitivity it exposes.** The proof fixpoint now (a) processes
    definitions in topological order so a definition's transitive-dep proofs are
    FINAL before it is proved, computing its dep-lemma set once; and (b) runs a
    per-definition LOCAL fixpoint over that definition's own properties, gating
    re-attempts on lemma-set growth — a goal is re-attempted only when a
    same-definition sibling has been proven since its last failed attempt. This
    is the §7.2 permission ("a goal whose available lemma set has not changed
    since its last failed attempt need not be re-attempted"), and it makes each
    genuinely-unprovable goal burn its full solver budget ONCE rather than once
    per global cascade pass. It is outcome-identical to the naive global loop as
    a *fixpoint* (the dep graph is a DAG, so the per-definition decomposition is
    exact), and reproduces all 52 definitions / 198 property outcomes at the 15 s
    default.

    **UNTESTED / caveat — budget-sensitivity from front-loading the transitive
    lemma queue.** "Outcome-identical" holds for the fixpoint's *proven set*, but
    NOT necessarily for the outcome of a single goal *at a fixed wall-clock
    budget*. The old global loop happened to prove some goals EARLY, in a pass
    before all of their transitive-dep lemmas existed, i.e. with a *smaller*
    axiom set — which is faster. The topological order instead hands each goal
    the FULL §7.2 transitive lemma queue up front; a larger quantified-axiom set
    can slow z3 enough to cross the budget. Concretely, `sum`'s inductive goals
    proved at a 4 s budget under the old loop (small early axiom set) but now
    need the normative 15 s (they carry, e.g., `reverse.involution` as an extra
    lemma that is useless to them but still instantiated). At the spec-normative
    15 s default all 198 outcomes reproduce; but the change ERODES `sum`'s
    headroom — the same margin the CI `sum` failure (entry #43) was about — so it
    is a latent robustness trade the operator should know: the more spec-faithful
    "full lemma queue every time" is budget-heavier than an incremental
    "prove-with-whatever-suffices-first" strategy. The `OATHRS_Z3_TIMEOUT_MS`
    override remains the escape hatch, and a reduced local budget (e.g. 4 s) now
    flips `sum`, which it did not before.

# DIVERGENCES — O1 binary encoding (identity re-spec, issue #7)

SPEC §1 was rewritten: canonical bytes are now the "O1" tag-length-value binary
tree, not canonical JSON. A fresh independent read of a fresh encoding spec.
The six goldens reproduce byte-for-byte, all 62 corpus hashes + canonical/*.bin
are byte-identical, and the strict decoder round-trips and rejects the malformed
cases. Findings and settled ambiguities:

52. **The 2-byte magic `4F 31` is part of the HASHED bytes, not just the stored
    file.** §1 says "canonical-bytes is the O1 encoding … the exact bytes the
    store persists" and "canonical bytes begin with the 2-byte magic", so
    `SHA-256` covers `magic ++ Def`. An implementer could plausibly hash the Def
    body alone and treat the magic as a file wrapper — that yields different
    hashes. *Disambiguated:* `bool_bytes` hashes `4F 31 02 …`, i.e. including the
    magic (verified against the manifest hash).

53. **Tag namespaces overlap across node kinds and are position-dependent.** Def
    `data`=0x01 / `func`=0x02 collide byte-for-byte with Ty `int`=0x01 /
    `bool`=0x02; Ty tags (0x01-0x08) and Term tags (0x10-0x1E) are disjoint but
    the Def tag shares Ty's range. The decoder must pick the tag table from
    grammar position (the byte right after the magic is a Def tag), not from a
    single global table. A decoder that unified tag tables would mis-decode. Not
    ambiguous in the spec, but a real trap; flagged.

54. **Fixed widths, and the u32/i64 split.** Counts and indices are 4-byte
    big-endian `u32` (Ty `var`, Term `var`, `ctor` index, every list count,
    tyvars/ctor/prop counts); only integer *literals* (Term `int`) are 8-byte
    big-endian two's-complement `i64`. Easy to conflate the two widths, or to use
    little-endian. *Disambiguated:* `negative_int` pins `-401` =
    `FF FF FF FF FF FF FE 6F` (big-endian i64), and `empty_lists` pins the u32
    zero counts.

55. **No escaping and no field omission — two stage-1 rulebooks are now DEAD.**
    O1 strings are `u32` length ++ raw UTF-8 (`raw_strings` shows `"` `\` newline
    `<>&` U+2028 U+2029 all verbatim), so the entire stage-1 string-escape
    apparatus (old entries #1's Go/HTML `<` escapes, operator names getting
    escaped) is moot. And every field is always written — there is no zero-value
    omission — so the old "omit var/idx/int/bool/empty-array when zero" logic and
    the two-`var`-field-name trap (#1) and args-before-names ordering (#2) and
    no-trailing-newline (#5) are all gone. The re-spec deleted an entire category
    of divergence risk by construction: one encoding per definition, enforced by
    a strict decoder.

56. **Hash references are 32 raw digest bytes, held internally as hex.** On the
    wire a reference is the referenced def's 32-byte SHA-256 (natural digest byte
    order, i.e. what lowercase-hex reads left-to-right). I keep hashes as hex
    strings internally (so elaboration/checking/eval are unchanged) and convert
    at the codec boundary. *Disambiguated:* `hash_reference` = `00 11 … FF 00 11
    … FF` equals hex `0011…ff0011…ff`.

57. **"Strictly ascending" record names is enforced by the DECODER, redundantly
    with the producer.** The producer sorts+dedups record fields (§1.3); the
    strict decoder independently rejects names that are not strictly ascending
    (which also rejects duplicates). Both are required — the decoder cannot trust
    the producer, since objects can be written straight into the store (§8.1).
    My strict decoder rejects a descending-name record.

58. **Canonicality rests on "no trailing bytes"; there is no total-length
    field.** The O1 tree is self-delimiting via counts, with no envelope length,
    so a decoder MUST verify it consumed exactly `len(bytes)` and reject any
    surplus — otherwise a second encoding (valid Def ++ junk) would exist. My
    decoder checks the cursor lands exactly at end. **UNTESTED corner:** the spec
    says strings are "raw UTF-8"; my decoder validates UTF-8 and rejects invalid
    sequences, but no fixture exercises an invalid-UTF-8 body (the encoder only
    ever emits valid UTF-8), so the reference's exact stance on malformed UTF-8
    at decode time is unconfirmed.

## O1 re-conformance: generation/mutation findings (#7)

59. **Constructor selection ALWAYS draws one `below(k)`, including `k == 1`, in
    both size branches (SPEC §4, now explicit; resolves the untested #26).**
    History worth recording honestly. #26 flagged as untested whether a
    single-constructor choice draws `below(1)`. During O1 re-conformance I first
    concluded the two size branches were *asymmetric* — `size > 0` skips the draw
    for a lone constructor, `size ≤ 0` draws it — because that was the only rule
    that reproduced `i-hull` (then `12/15`), `merge` (`8/11`), and everything
    else at once. **That was overfitting to a stale fixture.** Adjudication
    against the reference established that `i-hull`'s `12/15` had itself been
    carried across the O1 identity change without re-scoring (mutation scores are
    facts about structure × *seed*, and seeds derive from hashes); the reference
    re-scores `i-hull` at `11/15` under O1. The true generator semantics, now
    stated explicitly in SPEC §4, is **no asymmetry**: selection consumes exactly
    one `below(k)` draw in every case, `k == 1` included. `merge`'s `8/11`
    reproduces under this rule too — its discriminating draws are on the
    multi-constructor `List`, never on single-constructor `Interval`. `gen.rs`
    draws `below(nctors)` (size > 0) and `below(#non-recursive)` (size ≤ 0)
    unconditionally. Lesson: a fixture is only evidence once you know it was
    regenerated under the current identity.

60. **`i-overlaps` mutation `9/11` (VINDICATED) and mutation is scored for
    falsified definitions too.** Two connected points:
    (a) I reported `i-overlaps` as `9/11` against a fixture claiming `11/11` and
    argued from first principles it was a stale fixture, not a kernel bug — the
    mutant encoding differs from the hash-matching original by exactly one op
    string, the seed/generation/catalog/60-case budget are all spec-exact, and
    the two `<=`→`<` survivors are first falsified only at cases 95 and 78 (>60).
    Adjudication **confirmed** this: the reference itself computes `9/11` under O1
    seeds; the `11/11` was carried from the pre-O1 store. The migrator now drops
    seed-dependent verdicts so migrations can't repeat this.
    (b) Fixing the stale fixtures surfaced a real latent bug on *my* side:
    `analyze` skipped mutation scoring entirely for `falsified` definitions. The
    guarantee level and the mutation verdict are independent (§6): mutation runs
    the catalog regardless of level, and is simply omitted when the total is 0.
    `spin` (falsified, non-terminating) has one mutant — its `(spin x)` self-call
    chain collapses to the spine argument `x`, which terminates and is killed by
    `claims-zero` — so `1/1`; `bad-reverse` (falsified) has a bare-variable body
    (`xs`) with no mutable node, so total 0 and no score emitted. Removing the
    `falsified → skip` short-circuit makes both match.

## Lemma relevance filtering (#25)

61. **Footprint tracks BOTH function and data definitions as first-class
    members (SPEC §7.2).** SPEC §7.2 defines a goal's footprint as the definition
    under proof plus every definition its property's binders/body reference,
    closed transitively through definition *bodies* (props never extend it), and
    admits a dependency lemma iff its definition and its binders/body references
    all lie inside the footprint. Sibling lemmas (properties of the definition
    under proof) are admissible unconditionally — the load-bearing exemption that
    lets, e.g., `sort.idempotent` route through its sibling `sorted-is-fixpoint`
    even though that lemma mentions `is-sorted`, which `sort`'s footprint never
    reaches.
    *History (honest):* my first cut projected the footprint to the function
    call graph only, leaving data references untracked — outcome-preserving on
    this corpus (data reaches no functions, so the projection is a superset of
    the full rule for the lemma-reference test) but a LATENT cross-kernel
    divergence: a future corpus could have a lemma whose only out-of-footprint
    mention is a datatype, which my projection would admit and the reference
    would drop. Adjudicated: the tighter rule is correct — such a lemma drags an
    unrelated datatype's SMT declarations into the problem, exactly the noise the
    filter removes — so §7.2 now states data membership explicitly and I track it.
    Implementation: the footprint is seeded by the property's binder *types*
    (data hashes) and the full reference set of its body — functions (`ref`),
    datatypes named by constructors/matches/type annotations, and datatypes
    named by instantiation type arguments — then closed through member bodies:
    a function through its body term, a datatype through its constructor field
    types (a member datatype's referenced datatypes are members). The
    dependency-lemma test checks the lemma's binder and body references, data
    included, against the footprint. Confirmed: full corpus reproduces 198/198
    outcomes at 15s. The per-property footprint (vs the previous per-definition
    transitive-dep set) is what realises #25 — each proof's axiom set is bounded
    by what the goal can reach, not by library size. Interacts cleanly with the
    #24 fixpoint gate: the admissible dependency set is fixed per property (deps
    are final in topological order) and only siblings grow, so lemma-set size
    stays monotone and the growth gate is unchanged.

## Lexicographic induction + script stability (#17)

62. **Lexicographic induction — subgoal construction choices (SPEC §7.2).**
    Implemented after single-binder induction: for each ordered pair (i, j) of
    distinct datatype binders in ascending order, accept the first pair whose
    subgoals all discharge. Per constructor c of i's datatype: a no-recursive-
    field c gives one base subgoal (i := c(fresh), other binders at goal
    constants, no hypotheses, j NOT split); a recursive c splits on each
    constructor c' of j's datatype, with hypothesis family (a) — for each
    recursive field of c, the property with i := that field and all other
    binders (j included) universally generalized — and family (b) — for each
    recursive field of c', the property with i PINNED to the constructed
    c(fresh) value, j := that field, remaining binders generalized. Two points
    §7.2 leaves to the implementation, neither outcome-visible (induction scripts
    are not byte-oracle-pinned, only direct attempts are): (i) SUBGOAL AND
    HYPOTHESIS ORDER within a pair — I emit family (a) before (b) and iterate
    constructors in stored order; z3 sees all hypotheses as an unordered
    assertion set, so order cannot change `unsat`. (ii) FRESH NAMES for the
    doubly-split fields — `g<fi>` for the first binder's fields, `h<fj>` for the
    second's, `b<m>` for goal constants, `q<m>` for generalized binders; all
    deterministic per subgoal. Corpus effect as specified: `merge` proves 3/3,
    including `keeps-sortedness`.

63. **`q-drop.drop-back-only` and the road to a byte-identical prover (SPEC §7.1,
    §7.2 — the deepest N-version findings of the project).** I first observed
    `drop-back-only` proving for my kernel (3/5) but recorded unproven in the
    fixture (2/5), and traced it to SMT-script name-sensitivity: at a 15s
    wall-clock budget the two kernels' byte-different scripts landed z3 on
    opposite sides of a budget-edge goal. Rather than force it green I flagged it,
    and adjudication replaced the whole non-determinism substrate with a
    fully-specified, byte-identical prover. The complete regime, now normative and
    verified by a byte oracle (`fixtures/prove/scripts.txt` + `scripts/*.smt2`):
    - **Deterministic budget.** The per-goal budget is z3's machine-independent
      `(set-option :rlimit 400000000)` (env `OATHRS_Z3_RLIMIT`), not wall-clock;
      the outcome is a function of (script bytes, solver version, rlimit). A
      wall-clock cap (env `OATHRS_Z3_WALL_CAP_MS`, default 600000 — see entry 70
      for the 180000 → 600000 raise) is a pure
      safety net: if it fires the run is INVALIDATED (process exits, no verdict),
      never recorded as a timeout. (My sandbox is slow enough that 400M rlimit
      can exceed 180s wall, so I run conformance with a raised cap — outcome-
      neutral, since the cap can only invalidate, never decide.)
    - **Byte-identical scripts.** With the naming/ordering rules below, all 161
      direct-attempt scripts hash-match `scripts.txt` and all 8 golden `.smt2`
      texts match byte-for-byte. `drop-back-only` now converges to a stable
      UNPROVEN at 400M — cold and warm agree — one theorem honestly lost to the
      budget edge in exchange for a ledger that cannot flip. My earlier proof was
      real but non-reproducible; the deterministic regime is worth more.
    Two of the rules were SPEC GAPS §7.1 never stated — I could not have derived
    them, and they are logged as entries 64-65 below alongside the two structural
    rules that fell out of the byte-oracle diff (66-67).

64. **SMT symbols are metadata-derived, and function symbols carry an `fn_`
    prefix (SPEC §7.1; the prefix was a SPEC GAP).** SMT identifiers are the
    sanitized metadata name, not the hash: a data sort is `<defName><typeArgs>`
    joined by `_` (`List_Int`), a constructor `<ctor>_<sort>` (`Cons_List_Int`),
    a selector `<constructor>_<fieldIndex>` (`Cons_List_Int_0`), a record sort
    `Rec_<field>_<sort>…` with constructor `mk_<recordSort>` and field selectors
    `mk_<recordSort>_<field>`. Functions were the gap: §7.1 gave the data/ctor
    scheme but not the function scheme, and my initial `f_<hash8>` reproduced
    nothing datatype-shaped. The reference form is `fn_` + sanitized def name +
    sanitized type-arg sorts (`fn_length_Int`, monomorphic `fn_spin`); §7.1 now
    states it. This one fix took the byte-oracle match from 15/161 to 33/161 —
    every script with a datatype or function had been diverging on identifiers.

65. **A nullary constructor renders with a trailing space before its close paren
    (SPEC §7.1; a SPEC GAP).** Constructor declarations are `(<ctor> <sel>…)`
    with selectors space-joined AFTER a leading space, so a zero-field
    constructor is `(Nil_List_Int )` — a space precedes the `)`. §7.1 never
    said so; the golden `length-0.smt2`/`spin-0.smt2` pinned it. Now byte-
    normative and applied to data and record constructors alike.

66. **The lemma-candidate dependency closure is UNIFORM body+props at every
    level; per-property admissibility, not closure membership, does the
    filtering (SPEC §7.2).** The closure seeds from the definition-under-proof's
    body AND property references and traverses each dependency likewise — a
    dependency's own PROPERTIES extend the closure. So `t-size`'s script declares
    `fn_is_sorted`/`fn_count` because a transitive dependency's (`t-flatten`'s)
    properties reach them, even though `t-size` never calls them. I first
    mis-read this two ways — body-only traversal (dropped q-drop's prop-seeded
    `append`/`reverse`) and body+prop with a narrower footprint — before the
    q-drop and t-size goldens pinned the uniform rule. Relevance (#25) still
    filters *emission* per property via the footprint; it does not prune the
    *declaration/axiom* set, which follows the full candidate closure.

67. **No rollback: declarations and axioms from a partial or non-total-callee
    body translation REMAIN even when nothing asserts them (SPEC §7.2).** A goal's
    script is built by translating every candidate lemma and every callee body
    for its side effects (registering datatypes/functions in first-touch order),
    and those registrations are never rolled back. Two consequences the goldens
    require: (a) a candidate lemma whose formula falls outside the fragment is
    skipped from emission but its already-registered symbols persist (q-drop-2
    declares `Option_Int`, used by no assertion); (b) a recursive callee's body
    is translated to discover its own callees regardless of totality, but the ∀
    defining axiom is asserted ONLY when the callee is proven total — so a
    non-total callee like `rle-expand`, reached through non-total `rle-decode`'s
    body during goal translation, is DECLARED (orphan) though neither gets an
    axiom (rle-encode-0). Implementation: `build_axiom` always translates the
    body; the totality gate wraps only the `(assert …)`. This is the same
    no-rollback principle the deterministic-script regime rests on.

68. **Per-script determinism is NOT verdict determinism: the proof fixpoint is
    itself path-dependent, and recorded verdicts must be RUN-STABLE (SPEC §7.2;
    found only by cold re-derivation of the whole corpus).** After the byte
    oracle went green — every script byte-identical, every outcome therefore
    reproducible FROM A GIVEN recorded state — a cold-parity run (fresh store,
    all proofs re-earned from ∅) still diverged on one definition: `q-drop`
    cold-converged to proven {0,1,2} while the settled store records {0,2}.
    Mechanism: `drop-back-only` (index 1) proves from a SMALL in-run lemma set
    (early in a cold pass, before `drop-empty` is proven) but FAILS once
    `drop-empty` is also asserted — a budget-limited (rlimit-bounded) solver is
    NON-MONOTONE in its axiom set; an extra, irrelevant lemma diverts the search
    into rlimit exhaustion. So a single cold pass RECORDS a proof that the very
    state it records cannot reproduce (re-running prove on that store drops it,
    {0,1,2} → {0,2}). The growth fixpoint alone is thus insufficient: its result
    depends on the ORDER siblings happened to prove within the run.
    Fix (now normative, and implemented as an outer loop around the growth
    fixpoint): a two-level fixpoint. Inner = the lemma-growth iteration. Outer =
    RUN STABILITY — the recorded set S must satisfy S = F(S), where F(S) attempts
    every non-falsified property once with candidate lemmas drawn from the fixed
    state S; iterate F from ∅ until stable (bounded 8 rounds; the corpus worst
    case is ∅ → {0,1,2} → {0,2} → stable for q-drop). The conformance outcome is
    defined as this limit, which converges to the warm verdicts (q-drop 2/5).
    Script bytes are UNCHANGED — the outer loop is run-level control flow; every
    attempt's script is still f(goal, recorded state), so scripts.txt and all 8
    goldens remain byte-identical and outcomes.json is untouched (every warm
    corpus state was already F-stable; only a cold pass could expose the hole).
    This is the N-version process at its sharpest: two independently-built
    kernels agreeing byte-for-byte on every emitted script still disagreed on a
    verdict, because the disagreement lived in the control flow that CHOOSES
    which scripts to emit and in what state — a layer no per-script oracle can
    see. Only re-deriving the entire corpus from nothing surfaced it.

69. **The run-stability round is a full inner GROWTH fixpoint (Gauss-Seidel),
    not a single pass (Jacobi) — the scheme, not just the criterion, must be
    pinned (SPEC §7.2).** My first cut of #68 ran each F-round as a single pass
    that attempted every property against the FIXED recorded state, deferring
    all in-round proofs to the next round (Jacobi iteration). The reference runs
    each round as the inner growth fixpoint: a property proven in-run
    IMMEDIATELY joins the candidate pool for later attempts in the SAME round
    (Gauss-Seidel), definitions in dependency order, properties in ascending
    index order, re-iterating until none newly proves. The two schemes have
    PROVABLY IDENTICAL stability criteria — S is stable iff every pi∈S proves
    against exactly S∖{pi} and every pj∉S fails against S∖{pj} — so on any
    definition with a unique reachable stable state (the entire current corpus)
    they agree. But when multiple self-consistent states exist, the PATH from ∅
    selects which one is reached, and Jacobi and Gauss-Seidel take different
    paths (and would record different last-states should the 8-round bound ever
    fire on a cycle). Determinism across independent kernels therefore requires
    pinning the ITERATION SCHEME, not merely the fixpoint equation. Implemented
    as the inner growth loop (candidate state = `recorded ∪ in-run`, minus own)
    wrapped by the outer S = F(S) iteration. Byte oracle unaffected: at the
    stable round in-run equals recorded, so every attempt still sees exactly
    S∖{own} — the state scripts.txt and the goldens encode.

70. **The wall-clock SAFETY CAP is outcome-relevant the instant an implementation
    RECORDS instead of INVALIDATES — and taking the spec literally exposed the
    reference doing the former (SPEC §7.2).** SPEC §7.2 says the deterministic
    budget is the rlimit and the wall-clock cap is a pure safety net: if it fires
    before the rlimit is reached, the run is INVALIDATED and no outcome is
    recorded. My kernel implemented that literally — `run_z3` exits(3) on cap
    expiry, aborting the whole prove with nothing recorded. Run through
    conformance on reference-class hardware, that exit(3) fired: burning 400M
    rlimit on quantifier-heavy goals legitimately exceeds a 180s wall cap there.
    The reference kernel, it turned out, was NOT invalidating — its `runZ3` used a
    context timeout that silently killed z3 at the cap and returned truncated
    output, which parsed as `unknown` and was RECORDED as unproven. So a goal that
    would have proven at minute four was recorded unproven the moment wall-clock,
    not rlimit, cut it off — a machine-dependent verdict, the precise disease the
    whole rlimit regime exists to cure. Two independent kernels, byte-identical
    scripts, and the disagreement was in what each did when the SAFETY net caught
    a slow-but-legitimate attempt: one recorded a hardware-dependent guess, the
    other refused. The reference now returns a cap-hit sentinel and aborts the run
    on invalidation, and the cap is raised 180s → 600s (a safety cap must sit far
    above legitimate rlimit exhausts; 180s demonstrably does not on real
    hardware). My change was one line — `DEFAULT_WALL_CAP_MS` 180000 → 600000; the
    exit-and-record-nothing semantics were already correct. Only a blind kernel
    that implemented the spec's invalidation rule instead of inheriting the host
    language's silent-timeout habit could have surfaced this.

## Attempt validity: non-verdict telemetry gating (#29)

71. **A non-verdict is an outcome ONLY when the solver's own telemetry proves the
    attempt was deterministic — the wall cap (entry 70) generalized (SPEC §7.2,
    #29).** §7.2 now makes the wall cap one instance of a general rule: anything
    other than `unsat`/`sat` is recordable ONLY when z3's appended
    `(get-info :rlimit)` and `(get-info :reason-unknown)` BOTH parse and the
    reason is deterministic — a genuine budget exhaust (`"canceled"` with
    consumed rlimit ≥ the budget) or a solver incompleteness give-up (any
    non-`canceled`, non-`memout` reason, a pure function of the script).
    Missing telemetry (process died mid-attempt), `memout` (memory bound fired),
    and `"canceled"` below budget (external cancel) are the ENVIRONMENT talking
    and INVALIDATE the run: record nothing, `eprintln!` a FATAL naming the failing
    condition, `exit(3)` — identical semantics to the wall cap. Implemented in
    `run_z3`: the two get-info lines are appended AFTER the core script (outside
    the byte-oracle hash, like the prepended `:rlimit` option), the first
    `sat`/`unsat` line in stdout is still taken as the verdict unconditionally
    (check-sat output precedes the get-info responses), and any other result is
    routed through `classify_nonverdict`, which parses the two infos with
    `info_int`/`info_value` (the value parser handles z3's quoted-string,
    balanced-s-expr, and bare-word reason forms). Byte oracle UNAFFECTED — all
    243 direct-attempt script hashes still match `scripts.txt` byte-for-byte,
    since the telemetry and options are runner wrapping, not core script bytes.
    Opt-in memory policy: `OATHRS_Z3_MEMORY_MB` (mirrors the `OATHRS_Z3_*`
    convention; reference env is `OATH_PROVE_MEMORY_MB`) prepends
    `(set-option :memory_max_size <MB>)` before the other options — NO default,
    per the §7.2 warning that z3 counts its multi-GB upfront arena RESERVATIONS
    against the bound (a value below the reservation instantly memouts otherwise-
    fine attempts).

    Verified end-to-end: `interval.oath` proves 18/18 with no spurious
    invalidation (z3 returns `unsat`; telemetry parsed but unused for verdicts);
    `OATHRS_Z3_RLIMIT=1000` flips most props to a RECORDED unproven at exit 0
    (exercising `classify_nonverdict`'s `"canceled"`-≥-budget branch end-to-end,
    which requires both info parsers to succeed); `OATHRS_Z3_MEMORY_MB=1` exits 3.

    Spec ambiguities found (flagged for tightening, not blockers):
    - **`memory_max_size` UNIT is not stated.** §7.2 names the z3 option
      (`memory_max_size`) and the reference env's MB suffix (`OATH_PROVE_MEMORY_MB`)
      but never says the runner passes the MB integer to the option verbatim vs.
      converting. I pass it verbatim (z3's `memory_max_size` is megabytes); the
      spec should state the unit rather than leave it inferable only from the env
      name.
    - **The `memout` reason is not cheaply reproducible, and a tiny bound trips
      MISSING-TELEMETRY, not `memout`.** With `OATHRS_Z3_MEMORY_MB=1`, z3 dies
      before emitting any get-info response (OS-level abort under the reservation),
      so the run invalidates via the missing-telemetry clause, not the memout
      clause. This actually CONFIRMS the spec's claim that "the missing-telemetry
      clause catches the OS-death case regardless," but it means the `memout`
      branch is hard to exercise deterministically without a heavy goal whose
      search overshoots a mid-size bound — my `memout` string-equality branch is
      therefore covered by construction/reasoning, not by an end-to-end run.
      Worth a spec note that clean `memout` requires z3 to trip the bound DURING
      search (heavy goal, mid-size bound), not merely a bound below the arena
      reservation, which OS-kills instead.
    - **Empty reason string is unclassified. ADJUDICATED (#29): a blank reason
      INVALIDATES.** z3 emits `(:reason-unknown "")` (observed on trivial `sat`
      results, i.e. verdicts, so never reaching `classify_nonverdict`). Were an
      empty reason ever attached to a genuine non-verdict, the literal reading
      "any non-canceled, non-memout reason ⇒ recordable incompleteness" would
      record it as unproven. Adjudication: the rule's philosophy is POSITIVE
      telemetry, and an empty string is the absence of evidence, not evidence of
      determinism — so a blank reason on a non-verdict INVALIDATES. §7.2 now reads
      "any NON-EMPTY, non-canceled, non-memout reason" and spells out the
      blank-reason rule. Implemented: `classify_nonverdict` invalidates on a
      trimmed-empty reason with its own FATAL wording, before the memout/canceled
      branches.
    - **Runner-wrapper option ORDER is unpinned.** §7.2 pins byte-exact core
      scripts but says nothing about the order of the prepended `set-option`s.
      I prepend `:memory_max_size` before `:rlimit`; since both lie outside the
      hashed bytes and z3 set-options are order-independent, nothing observable
      depends on it — noted only for completeness.

    (NB: the "record nothing, exit(3) immediately on any invalid attempt" model
    described above is REFINED to per-attempt granularity by entry 72 — an
    invalid attempt no longer ends the run by itself. Ambiguities 1/4 and the
    blank-reason adjudication stand unchanged.)

72. **Attempt validity is PER-ATTEMPT, not per-run: an invalid attempt yields NO
    EVIDENCE and taints only the negative case (SPEC §7.2 GRANULARITY; found by
    corpus re-validation, #29).** Entry 71's model — any invalid attempt exits(3)
    immediately — was TOO BLUNT, and cold corpus re-validation surfaced it on
    `t-insert`. On z3 4.16.0, z3 crashes with COMPLETELY EMPTY OUTPUT —
    deterministically — on `t-insert.insert-length`'s DIRECT-attempt script (no
    telemetry ⇒ missing-telemetry ⇒ invalid). But `insert-length` PROVES by
    structural induction; pre-#29 the empty-output crash was silently absorbed as
    `unknown` and induction proved past it. Run-level invalidation (entry 71) made
    `t-insert` PERMANENTLY unprovable on affected z3 builds — a strictly worse
    outcome than the silent-absorption bug it replaced. Refinement (now normative):
    `unsat` (and a quantifier-free `sat` refutation) is positive evidence no
    environment can fake, so a property proven or refuted by ANY valid attempt
    keeps its verdict regardless of other attempts' invalidity; invalidity taints
    only the NEGATIVE case — a property that would record UNPROVEN while any of its
    strategy attempts was invalid has no valid negative verdict, and only THERE
    does the kernel invalidate. Implementation: `run_z3`/`classify_nonverdict` now
    return `Result<Outcome, String>` (`Ok` = valid outcome incl. telemetry-backed
    `Unknown`; `Err` = invalid attempt, reason carried) and NEVER exit — even the
    wall cap and z3 spawn/wait failures return `Err` (the cap is "one instance of
    the general no-evidence rule", per §7.2). The strategy helpers
    (`try_direct`/`try_induction_binder`/`try_induction_lex`/`lex_subgoal`) return
    `Result<bool, String>` (`Ok(true)` proven, `Ok(false)` validly failed, `Err`
    tainted); `prove_prop` tracks the first taint reason, falls through every
    strategy (a later valid strategy can still win), and calls the sole surviving
    `invalidate()` ONLY when the property is unproven AND tainted. Because
    invalidation is a hard stop, this is safe inside the two-level fixpoint: a
    tainted-unproven attempt at any lemma state means the environment is
    non-deterministic for that goal, so the whole run is legitimately void; the
    corpus is designed so tainted attempts are always rescued by a valid proof
    (t-insert's `insert-length`).

    Verified end-to-end on z3 4.16.0: `prove list.oath sort.oath tree.oath`
    completes and `t-insert` lands EXACTLY its fixtured `[F,F,T,F,T]` (2/5) — the
    empty-output crash on `insert-length`'s direct attempt taints, structural
    induction proves it (taint moot), and the three honest unproven props
    (`insert-count-inserted`, `insert-count-others`, `insert-keeps-sorted`) record
    because all their attempts were valid. Byte oracle UNAFFECTED (243/243) — the
    change is run-level control flow, not emitted bytes. `interval.oath` still
    proves 18/18 (exit 0); `OATHRS_Z3_RLIMIT=1000` still records honest unproven
    (exit 0); `OATHRS_Z3_MEMORY_MB=1` now invalidates via GRANULARITY (every
    attempt dies, so every property is tainted-unproven) rather than on the first
    attempt — same exit(3), later trigger point.

    Empirical note (bonus find, recordable under the existing rule, no action):
    z3 also emits `(:reason-unknown "Overflow encountered when expanding vector")`
    on one `t-insert` attempt at ~43M consumed rlimit — an internal z3 exception
    surfacing as a non-empty, non-canceled, non-memout reason, i.e. a deterministic
    incompleteness give-up. It is a pure function of the script, so it correctly
    records as a valid `Unknown` (unproven), not an invalidation.

    Possible ambiguity (flagged): within a single strategy the helpers
    SHORT-CIRCUIT on the first subgoal that is not a valid `unsat` — so a strategy
    with both a valid-fail subgoal and an invalid subgoal is tainted or not
    depending on their (deterministic, constructor-order) order. This only affects
    the final unproven-vs-invalidate decision for a property that fails ALL
    strategies with a mixed strategy, which the current corpus never hits
    (t-insert's tainted `insert-length` is proven, not failed). If the reference
    evaluates all subgoals and ORs the taint instead of short-circuiting, the two
    could disagree on such a goal; worth pinning the taint-collection order in
    §7.2 if any corpus goal ever reaches it.

---

## 64. Lemma-free first attempt: WHAT the "no lemma library" script omits (#53)

**Found by:** blind Rust implementation of the #53 lemma-free-first rule, working
from SPEC §7.2 text alone. **Outcome: no divergence — both kernels resolved it the
same way — but the spec text genuinely underdetermined it, so §7.2 was tightened.**

SPEC §7.2 said the lemma-free attempt uses the goal's "declarations and
defining-equation axioms but no lemma library". That is ambiguous about the
DECLARATION stream: lemma translation has side effects (it can declare sorts and
functions that only a lemma mentions — the `Option_Int` case already recorded in
this log). Two readings:

- **(a) Drop only the lemma `(assert …)` lines**, keep translating lemmas for their
  declaration side effects. The script may then carry ORPHAN declarations for
  symbols no remaining assertion mentions.
- **(b) Shrink the declaration stream too**, to the goal's own footprint.

Both kernels independently chose (a): the Rust kernel keeps `build_lemmas` running
and blanks only its assert block; the Go kernel emits the accumulated `decls`/
`axioms` unconditionally and gates only the lemma emission. So they agree today.

But (b) is a plausible reading a third kernel could take, and it is NOT outcome-safe:
changing which symbols exist changes the problem the solver sees, and under a
budget that can change a verdict — not merely speed. §7.2 now states (a)
normatively and declares (b) non-conformant.

Secondary (resolved by analogy, no divergence): the reduced lemma-free budget is
clamped to the full budget in both kernels — `LEMMA_FREE_Z3_RLIMIT.min(z3_rlimit())`
in Rust, `lemmaFreeRlimit()` in Go — so an rlimit override below the reduced
constant cannot make the optional extra attempt STRONGER than the main search that
follows it. The spec was silent; both kernels reached the same defensive rule the
#50 direct budget already uses. (The Go kernel initially lacked this clamp on the
lemma-free path and gained it from the Rust reading — the second time in two
changes that the blind implementation improved the reference.)

Note: oathrs records no proof METHOD string at all (`prove_prop` returns `bool`;
proven properties are indices), so §7.2's "records the method as direct" is vacuous
on the Rust side. Methods are not part of any fixture, so this is presentational
only and cannot diverge.

## 65. Integer ranking functions (§6.1.1): parameter sorts vs. type variables

**Found by:** blind Rust implementation of the new `measure` termination verdict
(SPEC §6.1.1), working from the spec text and the `range`/`replicate` fixtures.
**Outcome: no fixture divergence** — `range`/`replicate` reproduce `"termination":
"measure"` and their laws prove — **but §6.1.1 leaves one detail to the
implementer.**

§6.1.1 step 1 says: declare each `Int` parameter as an SMT `Int`, and "every
other parameter over a fresh uninterpreted sort so translations mentioning it
stay well-formed." That pins the PARAMETER declarations. It does not say how the
per-site guard/argument translation (which reuses the §7 term→SMT translation)
should resolve a POLYMORPHIC type variable that appears *inside* a translated
term — e.g. a constructor type-argument, or a `let`/`match`/`lam` binder sort —
when the ranking check runs on the uninstantiated (generic) definition, with no
call-site type arguments to substitute.

Two readings:
- **(a)** Give the ranking translation a placeholder type environment (each type
  variable → some concrete sort) so translation stays total, relying on the fact
  that a type variable can never enter an *integer* measure: whatever sort it
  resolves to, the candidate measures are built only from `Int` parameters, and a
  translated term that structurally uses a type-var-typed value can only make a
  site's obligation *harder* to discharge (fail → conservative `unknown`), never
  pass it spuriously.
- **(b)** Refuse to translate anything mentioning a type variable, poisoning such
  sites outright.

Chose **(a)**: the parameters themselves follow the spec literally (Int → `Int`,
non-Int → a fresh `(declare-sort MSort_i 0)` constant), and `tr`'s internal
`apply_tyenv` is fed a placeholder environment mapping every type variable to
`Int` purely to keep translation total. This is sound (it can never yield a false
`measure`: the decrease obligation is pure linear arithmetic over the `Int`
parameter constants, and any type-var-typed subterm is either irrelevant to the
chosen measure or renders the site's obligation `sat`/ill-formed → not `unsat` →
candidate rejected). It is also the *reachable* reading for the fixtures:
`replicate`'s second parameter `x : a` is exactly such a non-Int, type-variable
parameter, and (a) declares it as an unused fresh-sort constant while the measure
`μ = n` is proven over the `Int` counter alone.

Secondary (internal, cannot diverge): the §6.1.1 step-4 obligation scripts are
NOT part of the byte oracle (`prove/scripts.txt` pins only the direct *proof*
scripts), so their exact SMT-LIB formatting — how the guard conjunction is
rendered, a zero-guard site asserting just `(not …)` — is free; only the
`unsat`/`sat` outcome of the decidable LIA query is observable, and that is
solver-deterministic. Callee *defining axioms* are deliberately omitted from the
obligation (only guards + negated decrease are asserted, per step 4); omitting
premises can only make `unsat` harder, so this is conservative and sound.

## 66. Spec strength vs. the `measure` verdict — the spec was silent (§6 / §6.3). RESOLVED.

**Found by:** blind Rust implementation of the `measure` verdict, reconciling the
first cut of the `range`/`replicate` analyses fixtures. **Status: RESOLVED — it was
a reference-side fixture-generation omission, not a semantic rule, and the spec has
since been made explicit.**

### What was observed (first fixture set)

§6.3 (mutation) describes a purely structural catalog gated only by the typecheck
gate; nothing in §6, §6.1, §6.1.1, or §6.3 tied it to the termination verdict. Yet
the FIRST regenerated `fixtures/analyses/range.json` and `replicate.json` carried
**no** `mutants_killed`/`mutants_total` fields, while both functions plainly have
type-preserving mutable operators (`<=`→`<`, `-`→`+`, operand swaps, integer
`±1`/`→0`) that pass the typecheck gate — a faithful §6.3 run yields **9** distinct
killed mutants for `replicate` and **7** for `range` (this kernel computed exactly
those). Every other category kept its mutants — including `unknown`-recursive
functions (`rle-expand` 10, `spin` 1, both reproduced here exactly) — so the ONLY
category missing a mutants field was `measure`. From the fixtures alone the only
consistent reading was "a `measure` verdict suppresses spec strength," and I
implemented that suppression to reach byte-identity.

### The actual cause (confirmed by the coordinator)

Not a rule. The reference's fixture-GENERATION step had simply not run the mutate
pass for the two brand-new `measure` definitions — an incomplete fixture set, not a
semantic decision. The suppression I inferred was therefore a false pattern fit to
a gap in the data.

### Resolution

- The fixtures were regenerated WITH spec strength: `range.json` now carries
  `7`/`7` and `replicate.json` `9`/`9` — exactly the counts this kernel computes.
- SPEC §6 (Spec strength bullet) now states normatively: *"Spec strength is
  computed for every function definition independent of its termination verdict: a
  `measure`-total function is mutated exactly like a `structural` one."*
- The `analyze()` special-case that skipped `mutation_score` when
  `termination == measure` has been REMOVED. Measure-verdict functions are now
  mutated like any other function.

### The finding worth keeping

The spec had been genuinely SILENT on the interaction between the new `measure`
verdict and §6.3, and an incomplete fixture is indistinguishable from an
intentional suppression to a blind implementer — the fixtures were, for a moment,
the only "spec" on this point and they pointed the wrong way. The lesson (now
acted on): a normative statement in §6 beats an inference from present-or-absent
fixture fields. With §6 explicit and the fixtures complete, both kernels agree that
`measure` functions carry the same spec-strength score as any other definition.

## 67. Recursion induction (§7.2): IH treatment of property binders beyond the arity

**Found by:** blind Rust implementation of "Recursion induction" (SPEC §7.2, #56),
which replaced Peano integer induction. **Outcome: no fixture divergence — the two
`measure` corpus witnesses (`replicate.length-is-n`, `range.length-is-span`) each
have exactly `dParams` property binders — but the spec is silent on one case.**

§7.2 says the STEP induction hypothesis `IH_s` is "the property with binder `j`
substituted by `A_s[j]` for every `j < dParams`". When the property has MORE
binders than the function's arity (`prop.binders.len() > dParams`), the text does
not say what happens to the trailing binders `j >= dParams` (which are extra
universally-quantified variables of the property, not function parameters). Two
sound readings:
- **(a)** Universally generalize them in `IH_s` (the hypothesis holds for ALL their
  values at the smaller-measure point) — the standard well-founded-induction shape.
- **(b)** Hold them at the goal's `b{m}` constants (the same values the conclusion
  fixes them to).

Chose **(a)**: `IH_s` is built with `forall_prop`, fixing `j < dParams` to `A_s[j]`
and universally quantifying every remaining binder with a fresh `q{m}`. This is the
sound and conventional reading (a stronger, fully-general hypothesis), and it is
consistent with how this kernel builds every other induction hypothesis
(structural, lexicographic). It is also UNOBSERVABLE for the current corpus: both
`measure` definitions are proved over properties whose binder count equals the
arity, so no trailing binder exists and (a) and (b) coincide. The BASE/STEP
obligation scripts are not part of the byte oracle (only direct-attempt scripts are
pinned in `prove/scripts.txt`), so the choice cannot perturb any fixture; it only
governs which future many-binder `measure` property a third kernel could prove.

**Spec action recommended:** §7.2 should state whether trailing binders
(`j >= dParams`) are universally generalized or pinned in `IH_s`. Until then a third
kernel could reasonably pick (b) and, on a hypothetical many-binder measure law,
diverge.

Secondary (no divergence, recorded for completeness): the recursion-induction walk
reuses the §6.1.1 site collector verbatim, which binds `match`/`let`/`lam` binders
to FRESH constants. For a `measure` function that extracts its counter through a
`match` (none in the corpus), those fresh constants appear free in `G_s`/`A_s`,
which can only make an obligation HARDER to discharge — so such a function is
conservatively left unproven, never wrongly proved. This follows the spec's
explicit instruction to walk "exactly as §6.1.1 collects self-call sites".

## 68. Datatype-field ranking measures (#57): §6.1.1 step 1 was not updated in step

**Found by:** blind Rust implementation of #57 (a counter carried as a FIELD of a
datatype parameter — `rle-expand` recurses on `(Run (- n 1) v)`). **Outcome: no
fixture divergence** (`rle-expand` reproduces `termination: "measure"` and proves
5/5, and exactly three definitions are `measure` corpus-wide) **— but §6.1.1 step 1
still contains two clauses that #57 only patched in steps 2–3, forcing a judgment.**

#57 updated §6.1.1 step 2 (match binds fields to the scrutinee's SELECTORS, adds
the constructor tester as a guard) and step 3 (candidate measures gain each
Int-typed field of a single-constructor datatype parameter, `(selector p_i)`). But
step 1 was left reading:
- "**If there are no Int parameters, the check fails.**" — yet `rle-expand`'s ONLY
  parameter is `r : Run`, a non-Int datatype; a literal reading fails it before the
  new field candidate is ever tried.
- "**every other parameter over a fresh uninterpreted sort**" — yet a field measure
  `(Run_Run_0 r)` and the step-2 selector bindings require `r` to carry its REAL
  datatype sort; over a fresh uninterpreted sort the selectors are ill-formed.

Both are internal contradictions between the (unchanged) step 1 and the (changed)
steps 2–3, not genuine design questions — the feature cannot work under the literal
step-1 text. Choices:
- **Early-out:** build the FULL candidate set first (Int params, differences, then
  single-constructor-datatype Int fields) and fail only when it is EMPTY — i.e.
  "no Int parameter" becomes "no candidate measure". This is exactly what step 3's
  new clause implies.
- **Parameter sorts:** declare Int parameters as `Int`, a TYPE VARIABLE over a
  fresh uninterpreted sort (divergence #65 stands — a type var never enters a
  measure), and every OTHER parameter (datatype, record, …) over its REAL sort via
  `sort_of` (registering the datatype), so selectors and matches stay well-formed.
  This is the minimal deviation from step 1's "fresh uninterpreted sort" needed for
  #57, restricted to the parameters whose structure the measure/selector actually
  reads.

Both choices are sound (a real datatype sort only adds TRUE datatype axioms —
selector-of-constructor reduces `(Run_Run_0 (Run_Run a b))` to `a`, the intended
semantics — so no measure is spuriously accepted) and are confirmed correct: all
113 `analyses/*.json` reproduce byte-for-byte, with exactly `range`/`replicate`
(positional) and `rle-expand` (field) as `measure`, and no other definition flipped.
The §6.1.1 obligation scripts are internal to the termination verdict (not part of
the `prove/scripts.txt` byte oracle), so the sort choice is unobservable beyond the
verdict it produces.

**Spec action recommended:** §6.1.1 step 1 should be updated in lockstep with #57 —
"if there are no candidate measures, the check fails" (not "no Int parameters"), and
"a single-constructor datatype parameter is declared over its real sort so its field
selectors are available; a type variable over a fresh uninterpreted sort".

## 69. Recursion induction CONSTRUCTOR case (#57, §7.2): trailing binders — moot here

Continuation of divergence #67 (positional case). The #57 CONSTRUCTOR case maps ALL
of the property's binders onto the single datatype parameter's fields (the field
sorts must EQUAL the binder sorts, so the counts match exactly). There are therefore
never "trailing" binders in the constructor case, and the ambiguity #67 raised for
the positional case (binders beyond `dParams`) simply does not arise here. IH binder
`j` is substituted by `(selector_j A_s)` of the single recursive argument `A_s`, per
the spec. Recorded only to note the interaction was considered; no new choice. The
STEP/BASE obligation scripts remain outside the byte oracle, so the constructor-case
formatting is unobservable beyond the proof outcome, which reproduces `rle-expand`
5/5 (`length-is-count-arg`, `every-element-is-v` by this case).

## 70. Type-argument inference (#35, §2.1): representation of an OMITTED bracket

**Found by:** blind Rust implementation of bidirectional type-argument inference.
**Outcome: no fixture divergence** — the whole corpus hashes identically and
`inferred.oath` (singleton `7eef2b2b…`, swap `b00e9f7d…`) reproduces its hashes and
proofs — **but the spec does not say HOW a kernel should mark "type arguments
omitted" internally, and the choice interacts with identity.**

The IR's `Ref`/`Ctor`/`SelfRef` carry `tyargs: Vec<Ty>`; the O1 encoding (§1)
hashes that vector, and a backfilled call MUST be byte-identical to the explicit
one. So the "omitted" marker cannot be a new IR field (it would change the
encoding). Choice: represent an omitted bracket as an EMPTY `tyargs` vector, and
have the checker treat "empty `tyargs` on a target whose `tyvars > 0`" as "infer".
This is unambiguous because elaboration rejects a PRESENT bracket of the wrong
count (including an empty `[]` on a `tyvars > 0` target), so an empty vector on a
generic target can only mean the bracket was absent. Elaboration's `parse_tyargs`
therefore returns `Option<Vec<Ty>>` — `None` = absent (defer to the checker),
`Some(v)` = present (count validated) — collapsing to the empty-vector sentinel
only after the count check has run. After inference the vector is non-empty
(== `tyvars`), so re-running the gate on a stored definition is a validating no-op.

Recorded because a third kernel could reasonably reach for an explicit
`Option<Vec<Ty>>` in its IR and, if it were not careful to erase it before
encoding, fork identity. The spec should note that the omitted/explicit
distinction is a SURFACE property that must not survive into the hashed AST.

## 71. Type-argument inference (#35): inference runs during ELABORATION, before hashing

**Found by:** the same work. **Outcome: no divergence, but a pipeline-ordering
decision the spec leaves open.**

§2.1 says inferred arguments are backfilled "into the AST before it is hashed".
In this kernel the hash is computed at the END of elaborating each definition, so
the bidirectional checker (`check_and_backfill`) runs THERE — after the body/props
are built, before the hash — mutating the AST in place. The separate post-
elaboration gate (`check_def`) becomes a validator that runs the same bidirectional
pass on a CLONE and discards the backfill (a no-op on the now-complete AST), so its
`&Def` signature and every caller (the `hash`/`verify` gate, mutation candidates)
are unchanged. Consequence: a type error is now reported during elaboration rather
than by a later gate — observably the same (the definition is rejected and not
stored), and the reject/accept fixtures still pass. A kernel that hashes only after
a global gate pass could backfill there instead; the spec does not mandate where,
only that it happens before hashing.

## 72. Type-argument inference (#35): primitives are bidirectional too (§2.1 silent)

**Found by:** the same work. **Outcome: no divergence** (the corpus's primitive
operands are all explicit) **but §2.1's inference rules enumerate only APPLICATION
and CONSTRUCTOR, not primitives.**

A primitive's operand types are fixed (`Int`/`Bool`/`Str`), or, for `==`, "both
operands the same type" (§2). To let an omitted-argument operand be inferred from
context — e.g. `(== xs (Nil))` or `(< n (foo))` — this kernel CHECKS each primitive
operand against its known operand type rather than synthesizing it, and for `==`
synthesizes whichever operand can be typed and CHECKS the other against it (then
enforces the no-function-type rule). This is sound (every operand is still checked
structurally, and the fixed operand types are exactly §2's rule) and is a strict
superset of synthesize-then-compare, so it accepts every explicit program the old
checker did — verified by the byte-identical hashes of the whole corpus. Related
minor threading choices, also unobservable on the (explicit) corpus: a `let`'s
bound expression is CHECKED against its own annotation, and in SYNTHESIZE mode an
`if`'s second branch is CHECKED against the first branch's synthesized type (the
spec threads the expected type through `if` only in CHECK mode). A third kernel
that left primitives synthesize-only would reject an inferred primitive operand the
author could reasonably expect to work; §2.1 should state that CHECK threads
through primitive operands as well.

## 73. List-literal sugar (#/§1.4) + first PARAMETERLESS function: two latent gaps surfaced

**Found by:** blind Rust implementation of the `(list …)` sugar (§1.4) and its
witness `one-two-three = (list 1 2 3)` — the corpus's first 0-parameter proven
function. **Outcome: no fixture divergence after the fixes** (all 119 hashes,
canonical bytes, verify, analyses, and 305 direct scripts reproduce), **but the
sugar's witness exercised two things the earlier corpus never had, each under-
specified.**

The sugar itself is unambiguous: `(list e0 … en)` → `(Cons e0 (Cons e1 … (Cons en
(Nil))))` with omitted (inferred) type arguments, `(list)` → `(Nil)`, `list` a
reserved head requiring `Nil`/`Cons` in scope. Implemented directly. Because it
desugars to the exact constructor chain, `singleton`'s hash is unchanged and
`one-two-three` matches. Two consequences needed judgment:

- **Bare nullary references.** `one-two-three` is referenced as a BARE name inside
  its own props (`(length [Int] one-two-three)`, `(== one-two-three …)`). §1.4's
  name-resolution bullet ("local variable, the function being defined → `self`,
  constructor, stored function") already covers this, but no prior corpus term used
  a bare self/constructor/function name — elaboration had only ever resolved a bare
  symbol to a local variable. Extended bare-name resolution to the full §1.4 order
  (emitting `self` for the definition under proof, else a constructor/function
  `ref` with omitted type args). SOUND and spec-mandated; simply newly exercised.
  The SMT prover likewise had to learn that a bare reference to a NULLARY function
  is a complete 0-argument call (§7.2: `self` is "translated the same way as a call
  to the definition's hash") — previously every `ref`/`self` reaching the
  translator was in application position, so a bare one was treated as an
  out-of-fragment function value and the goal silently went unproven.

- **Empty confinement in the analyses JSON.** §6.2 gives a 0-parameter function an
  EMPTY confinement verdict. The fixtures (the only contract for the analyses JSON
  layout) OMIT the `"confinement"` field entirely in that case rather than emitting
  `"confinement": []`. The spec text describes the verdict, not the JSON shape, so
  this is a format detail only the fixtures pin. Chose to omit the field when the
  vector is empty, matching `one-two-three.json` byte-for-byte. A third kernel that
  emitted `[]` would diverge on the analyses check; the analyses-output format
  should be documented, or the field always emitted, to remove the ambiguity.

## 74. String-length ranking measure (#32, §6.1.1): obligation bytes are internal

**Found by:** blind Rust implementation of the `(str.len p_i)` termination measure
(the shrinking string in `split`). **Outcome: no fixture divergence** — `split`
reproduces `termination: "measure"`, proves 3/3, and its analyses/mutation
(6/15) and the 325 direct-attempt proof scripts are byte-identical — **but the
coordinator flagged the ranking-obligation SMT bytes as a new-measure-kind risk,
so the choice is recorded.**

§6.1.1 step 3 adds, after the Int/difference/datatype-field candidates, one
candidate per `Str` parameter: `(str.len p_i)`. Step 4's obligation template is
UNIFORM across candidate kinds:
`(assert (and <guards> (not (and (< μ(args) μ(params)) (>= μ(params) 0)))))`.
For the string-length candidate this instantiates to `μ(params) = (str.len p_i)`
and `μ(args) = (str.len <arg_i>)` (the argument being a `str.substr`/`str.indexof`
term). The `(>= (str.len p_i) 0)` conjunct is retained verbatim even though
`str.len` is always non-negative — the spec says it "is discharged trivially",
not that it is omitted, so this kernel emits the uniform template and lets Z3's
sequence theory discharge both conjuncts. The `Str` parameters are declared over
their real `String` sort (as any non-Int, non-type-variable parameter is, since
#57), so `str.len`/`str.substr` are well-formed.

These §6.1.1 obligation scripts are INTERNAL to the termination verdict — they are
NOT part of the `prove/scripts.txt` byte oracle (which pins only direct-attempt
PROOF scripts). So their exact SMT formatting is unobservable across kernels; only
the resulting verdict is (`split` → `measure`, reproduced). The str.substr /
literal-`0` str.indexof bytes that ARE byte-visible live in `split`'s pattern-free
`measure` defining axiom inside the direct proof scripts, and those reproduce
exactly. A third kernel is free to format the ranking obligation differently as
long as it reaches the same verdict; the spec pins the semantics (candidate order,
the decrease-and-non-negativity obligation), not the obligation's byte layout.

## 75. Strings become an ordinary datatype (strings/structural): kernel deletion + a branch-consistency finding

**Found by:** blind implementation of the "strings are no longer primitive" rewrite
on branch `strings/structural`. **Outcome: kernel change is unambiguous and
complete; a corpus/fixture INCONSISTENCY on the branch had to be resolved.**

### Kernel change (unambiguous — pure deletion + a small addition)
Per the rewritten SPEC (§1.1/§1.2/§1.4/§2/§3/§5/§7): removed every string primitive
(`++`, `str-len`, `starts-with`, `ends-with`, `str-contains`, `substring`,
`str-index-of`) from parsing, typing, eval, SMT translation, and mutation; retired
the `Ty::Str` tag `0x03` and `Term::Str` tag `0x13` (the enum variants are gone and
strict decode now REJECTS those tags); deleted the `Str→String` SMT sort mapping and
all sequence-theory translation; deleted the string-length ranking measure (§6.1.1).
Added the STRING-LITERAL SUGAR (`"…"` → an `SCons`/`SNil` codepoint chain, each
`cᵢ` the Unicode scalar value) and let `Str` resolve to the ordinary `Str` datatype
(`e6bbed8b…`). The `str` ENCODING primitive (u32 len + UTF-8) is untouched — it still
carries metadata names. Net effect: the kernel got SMALLER, and the whole `str-*`
library (`str-len/append/prefix/take/drop/split/join/split-join`) proves by ordinary
structural induction — including `str-split-join`'s round-trip, which the sequence
theory could never reach.

### Branch-consistency finding (the ambiguous part)
The branch's AGGREGATE fixtures (`hashes.txt`, `prove/scripts.txt`,
`prove/outcomes.json`) were regenerated to a 122-definition corpus (matching the
coordinator's "96 unchanged + 26 re-forked = 122"), but the working tree still
carried, for 11 definitions NOT in that corpus:
- two straggler EXAMPLE files — `examples/arith.oath` (`fib`, `pow`) and
  `examples/inferred.oath` (`singleton`, `swap`, `one-two-three`), whose defs hash
  fine but appear in NO aggregate fixture; and
- stale PER-DEF fixtures (`canonical/*.bin`, `analyses/*.json`, `verify/*.txt`) for
  those five PLUS six removed old string-primitive defs (`has-prefix`,
  `has-substring`, `has-suffix`, `split`, `str-find`, `str-repeat`).

So `hash examples/*.oath` produced 127 defs against a 122-line `hashes.txt`, and the
per-def `canonical`/`verify` checks failed on 11 orphaned fixtures — a fixture
regeneration that rewrote the aggregates but did not delete the removed defs' per-def
artifacts or the two unrelated example files. This kernel reproduces every one of
the 122 intended defs BYTE-IDENTICALLY (all 122 hashes, canonical bytes, verify
transcripts, and 301 direct scripts match), so the failures were purely orphaned
corpus/fixture state, not a kernel divergence.

**Choice:** aligned the working tree to the authoritative `hashes.txt` (122) — `git
rm` the two straggler example files and delete the 11 orphaned per-def fixtures.
After that, byte-oracle conformance PASSES all checks. The deletions are reversible
(git-tracked) and are flagged here for the coordinator to confirm; the alternative
reading — that `hashes.txt`/`scripts.txt`/`outcomes.json` should instead GAIN the 5
straggler defs — contradicts the stated 122-def corpus, so it was not taken.

## 76. `Int` becomes ℤ — arbitrary precision (int/bignum): two findings

**Found by:** blind implementation of the "Int is ℤ" cutover on branch `int/bignum`.
**Outcome: conformance passes on the full 128-def corpus; one spec-precise choice
confirmed, one fixture-format detail surfaced.**

### The bigint canonical form (spec-precise, confirmed by test)
§1.1 pins the `bigint` wire form and §1.2 makes the `int` term (tag 0x11) use it:
`u8` sign (`0x00` for ≥0, `0x01` for <0) ++ `u32` magnitude byte-length ++ minimal
big-endian magnitude bytes; **zero is sign `0x00`, length 0**. The encoder derives
sign + minimal magnitude from the value (num-bigint's `to_bytes_be`, forcing an
empty magnitude for zero), and the STRICT decoder rejects every non-canonical
form. Directly tested: canonical `+5`/`0`/negative decode; a leading-zero magnitude,
a `0x01` sign with empty magnitude (negative zero), and any sign byte other than
`0x00`/`0x01` are all REJECTED. This is unambiguous in the spec — recorded per the
coordinator's request, not because a judgment call was needed. Implementation note:
this kernel adds a `num-bigint` dependency for ℤ (the Go kernel uses `math/big`);
it uses default features only (no rand/serde) and cross-compiles to wasm unchanged.
num-bigint's `Div`/`Rem` are truncated-toward-zero / dividend-sign — exactly §3's
Quo/Rem — verified against `±7 / ±3`. No SMT change: int literals still render in
decimal (`fmt_int` now over `BigInt`), so scripts are byte-identical in content and
re-fork only through the hash-dependent declaration order the corpus already fixes.

### `mutants_killed` omitted when zero (fixture-format, newly exercised)
The re-forked hashes changed the mutation SEEDS (seeds derive from the definition
hash, §4/§6.3), so five definitions (`greet-or-guest`, `set-inter`, `set-member`,
`shout`, `str-split`) now have a **zero-kill** mutation score (their surviving
mutants are semantically equivalent). The analyses JSON renders such a score as
`mutants_total` ALONE — the `mutants_killed` field is omitted when it is 0 (whereas
`mutants_total: 0` omits BOTH, divergence-#66 style). This kernel had emitted
`"mutants_killed": 0` unconditionally — a latent rendering bug no prior fixture
exercised, because before this branch every mutated definition happened to kill at
least one mutant. The spec describes the score, not the JSON shape; only the
fixtures pin it. Fixed to emit `mutants_killed` only when nonzero, which makes all
128 analyses byte-identical. A third kernel would hit the same surprise the first
time a re-seed produces a zero-kill score; the analyses-output format should be
documented (which mutation fields are omitted at which zero).

## 77. `Rat` primitive: generation draw-order was unspecified — RESOLVED

**Status: RESOLVED.** The gap below was real; it is now closed by a normative
`Rat` bullet added to SPEC §4 (immediately after the `Int` rule): *"draw the
numerator `intIn(-8,8)`, then the denominator `intIn(1,5)` (numerator first), and
reduce to lowest terms."* `gen.rs` was aligned to that exact draw order/ranges
(previously this kernel had inferred a different scheme — Int-boundary numerator +
`intIn(1,9)` denominator — which produced the same observable verdicts but NOT the
same internal draw sequence). Both kernels now generate byte-for-byte identical
`Rat` value streams, not merely identical observable outputs. The entry is kept as
the record of the ambiguity that was found and fixed.

**Found by:** blind implementation of the new `Rat` (ℚ, arbitrary-precision
rationals) primitive from SPEC §1.1–1.5, §2, §3, §7.
**Outcome: conformance passes (oracle mode: checks 1–4 + the 300-script byte
oracle; rat proofs 2/2, 2/2, 1/1 and rat analyses byte-identical when re-derived
in isolation). One genuine spec gap surfaced in §4 — since fixed.**

Everything byte-observable about `Rat` is pinned and reproduced exactly:
- Encoding: `Ty` tag `0x09`, `Term` tag `0x1F` = `bigint` numerator ++ `bigint`
  denominator in reduced form (den ≥ 1, gcd(|num|,den)=1, sign on numerator,
  0 = 0/1). The strict decoder REJECTS a non-positive denominator or a
  non-coprime pair. Validated against `fixtures/encoding/negative_rat.bin`
  (a func Def with body −7/4: `1f 01 00000001 07  00 00000001 04`).
- Lexer: integer tried first, then `big.Rat`-style rational (decimal `3.14`/`0.1`
  or fraction `num/den`, optionally signed), then symbol. The only rat literal in
  the corpus is `0/1`.
- Typing: `+ - * / neg < <=` numeric-overloaded over Int|Rat (synth the first
  operand to fix the kind, then check both against it); `%` Int-only; `< <=`
  return Bool; `/` truncating over Int, exact-real over Rat.
- Dynamic: exact ℚ arithmetic, results re-reduced; printing in lowest terms
  (den = 1 prints as a bare integer, else `num/den`).
- SMT: `Rat → Real`; literal `num/den → (/ NUM DEN)` (negative numerator `(- N)`);
  `/` over Real admitted, `/`,`%` over Int excluded. The three rat direct-attempt
  scripts (`rat-add` 0/1, `rat-mul` 0/1, `rat-recover` 0) are byte-identical to
  `fixtures/prove/scripts.txt`.

### The gap: §4 does not define `Rat` value generation
SPEC §4's "Generation by type — draw order is normative" enumerates `Int`, `Bool`,
`Str`, `Int -> Int`, other function types, `Record`, and `Data`. It says nothing
about `Rat`, yet the three rat properties are verified over **200 generated cases**
and mutation-tested over **60**. So a conforming kernel MUST generate `Rat` values
but has no normative draw order to follow.

**Why it still conforms:** the generated values are unobservable in the fixtures.
`verify/rat-*.txt` records only "passed 200 cases" (all three laws are true over ℚ,
so any generator passes), and `analyses/rat-*.json` records only kill COUNTS, not
values. The only value-sensitive requirement is that `rat-recover`'s if-branch-swap
mutant (`(if (== b 0/1) (* (/ a b) b) a)`) be killed, which needs a case where
`b = 0/1` (any other `b` makes the swapped body return `a`, agreeing with the law).

**Resolution (implemented, now matches §4):** the normative rule is numerator
`intIn(-8,8)` first, then denominator `intIn(1,5)`, reduced. Because the denominator
range starts at 1 and the numerator range includes 0, `0/1` occurs within the 60
mutation cases and `rat-recover`'s if-branch-swap mutant dies — so
`analyses/rat-recover.json` re-derives byte-identically with `mutants_killed: 4`.

*Historical note (the ambiguity that prompted the fix):* before §4 gained this
bullet, its draw-order list enumerated Int/Bool/Str/functions/Record/Data only, so
a conforming kernel had to generate `Rat` values with no normative guidance. The
values are unobservable in the fixtures (verify records only pass counts, analyses
only kill counts), so an inferred scheme reproduced the required COUNTS — but two
independent kernels would silently disagree on the actual draw sequence. That is
precisely the class of divergence N-version testing exists to catch: identical
observable outputs masking non-identical semantics. Pinning the rule in §4 makes
the two kernels' `Rat` generators bit-for-bit identical.

## 78. `Float` primitive (IEEE-754 binary64): three byte surfaces — all now RESOLVED

**Found by:** blind implementation of the new `Float` (IEEE-754 binary64)
primitive from SPEC §1.1–1.5, §2, §3.2, §4, §7.1, plus `docs/floats.md`.
**Outcome: conformance passes fully (oracle mode: checks 1–4 + the 304-script
byte oracle, 135 defs; empirically z3 4.16.0 proves `f-mul-id` 1/1 and
`f-double` 1/1 and falsifies `f-tenths` 0/1 and `f-scale-inv` 0/1; the four
`analyses/f-*.json` re-derive byte-identically from the float prove run).**

Originally three surfaces were under-pinned (byte-observable but not exercised by
any fixture), so an inferred reading could silently diverge from a differently
inferred kernel — exactly the class N-version testing exists to surface. **All
three were reported, then closed in the spec/corpus, and are now byte-verified or
grammar-pinned. Findings below are updated with their resolutions.**

Reproduced exactly (byte-pinned by fixtures):
- Encoding: `Ty` tag `0x0A`, `Term` tag `0x20` = 8 raw big-endian binary64 bytes,
  NaN canonicalized to `0x7FF8000000000000`. The strict decoder REJECTS any other
  NaN bit pattern (like a non-reduced rational); `-0.0`/`+0.0`/`±inf` are distinct
  accepted values. Validated against `fixtures/encoding/negative_float.bin`
  (a func Def with body −2.5 = `0xC004000000000000`).
- Identity/equality: a `Float` value IS its canonicalized 64-bit pattern (held as
  a raw `u64`), so structural `==` is bitwise Leibniz — `NaN == NaN` true,
  `+0.0 == -0.0` false — distinct from the IEEE `fp-eq` primitive.
- Lexer: integer first, then a `Float` literal (an `f`-suffixed token whose prefix
  parses as a binary64) BEFORE rational, then symbol. The corpus literals are
  `0.1f 0.2f 0.3f 1.0f 2.0f`.
- Typing: `+ - * / neg < <=` numeric-overloaded over Int|Rat|Float (synth the
  first operand to fix the kind); `%` Int-only; `fp-eq` Float-only → Bool;
  `< <=` → Bool. `/` over Float is admitted (IEEE division).
- Dynamic: IEEE ops at round-nearest-ties-even, TOTAL (x/0 = ±inf, 0/0 = NaN),
  NaN canonicalized on every result; `< <=` IEEE-ordered (NaN ⇒ false).
- Generation (§4): `below(4)`; on 0 `below(9)` into
  `[+0.0,-0.0,1.0,-1.0,0.5,2.0,+inf,-inf,NaN]`; else numerator `intIn(-8,8)` then
  denominator `intIn(1,4)`, `num/den` as binary64. (§4 DOES pin `Float`, unlike the
  `Rat` gap in #77.)
- SMT (§7.1): `Float → Float64`; literal → `(fp (_ bvSIGN 1) (_ bvEXP 11)
  (_ bvMANT 52))` from the exact canonicalized bits; `+ - * /` → `(fp.add RNE …)`
  etc.; `neg` → `(fp.neg …)`; `< <=` → `(fp.lt …)`/`(fp.leq …)`; structural `==`
  → SMT `=`; `fp-eq` → `(fp.eq …)`. The three float direct-attempt scripts
  (`f-mul-id` 0, `f-double` 0, `f-tenths` 0) are byte-identical to
  `fixtures/prove/scripts.txt`. NOTE — the SMT sort is emitted as Z3's built-in
  abbreviation `Float64`, not the spelled-out `(_ FloatingPoint 11 53)`; §7.1
  gives both as equal and the fixture hashes only pin the choice indirectly (via
  `f-mul-id`/`f-double`, whose `(declare-const b0 Float64)` line the hash covers).
  `Float64` reproduces the hashes; `(_ FloatingPoint 11 53)` does not.

### Finding 1 (#78a) — float PRINTING (§3.2) — RESOLVED (now corpus-verified)
§3.2 pins the finite-float print form to Go's `strconv.FormatFloat(f, 'g', -1,
64)` (shortest round-tripping decimal, fixed-point within a bounded exponent range
else lowercase-`e` scientific), with `f` suffix and specials `inff`/`-inff`/`nanf`.
Rust's native shortest-float formatter is not Go's `'g'` (different
fixed-vs-scientific thresholds, different special spellings), so I implemented
Go's `'g'` algorithm by hand (shortest digits + decimal-point position from Rust's
`{:e}`, then the `exp<-4 || exp>=21` selection).

*Originally* the corpus never printed a `Float` value (the only float
counterexample then, `f-tenths`, is a NULLARY prop with an empty printed-inputs
list), so this hand-rolled `'g'` printer was asserted from the spec but **not
pinned by any fixture**.

**RESOLVED.** The corpus gained `examples/float.oath : f-scale-inv` —
`(== (* (/ x 10.0f) 10.0f) x)` — whose falsified counterexample is a messy
non-round float. `fixtures/verify/f-scale-inv.txt` now pins the printed form, and
this kernel reproduces it **byte-identically**:
`    counterexample: -1.6666666666666667f`. That is a 17-significant-digit
shortest-round-tripping decimal in fixed-point form — precisely the value that
distinguishes a correct Go-`'g'` printer from a naive one — so float printing is
now empirically cross-kernel verified, not merely asserted.

### Finding 2 (#78b) — SMT special-value literal rendering — RESOLVED (doc fixed)
§7.1 (normative) says a float literal renders **uniformly** as `(fp (_ bvS 1)
(_ bvE 11) (_ bvM 52))` from its bits — which I implemented for ALL values,
including NaN/±inf/±0. `docs/floats.md` (a non-normative design note) had said
"literal → `(fp …)` / the appropriate FP constant (canonical NaN →
`(_ NaN 11 53)`)", implying special-value forms that §7.1 does not use. The two
docs disagreed on special values; no corpus float SMT script contains a special
literal (the scripts use only finite normals `0.1f 0.2f 0.3f 1.0f 2.0f 10.0f`), so
the choice was **unobservable** in the fixtures. I followed §7.1 (the authoritative
document) — uniform `(fp …)`.

**RESOLVED.** §7.1 is confirmed authoritative and `docs/floats.md` was corrected to
match — uniform `(fp (_ bvS 1) (_ bvE 11) (_ bvM 52))` for every value, no
`(_ NaN …)`/`(_ ±oo …)` forms. My implementation already matched §7.1; no code
change. Recorded here as the doc-inconsistency-now-fixed.

### Finding 3 (#78c) — float lexing acceptor — RESOLVED (portable grammar pinned)
The original lexer rule was "a token ending in `f` whose prefix parses as a
binary64", pinned to Go's `strconv.ParseFloat`. Go's `ParseFloat` accepts hex
floats (`0x1p-2`) and digit separators (`1_000.0`); a naive host-parser analog
might accept a different exotic set, so a token like `0x1p-2f` could lex as a
`Float` under one kernel and a `symbol` under another — a classification (hence
hash) divergence, unobservable in the then-current corpus.

**RESOLVED.** §1.4 was tightened to a PORTABLE, host-independent grammar:
`[+-]?( D+ (. D*)? | . D+ )([eE][+-]?D+)?` or case-insensitive
`[+-]?(inf|infinity|nan)`; hex floats and underscore separators are explicitly NOT
float literals (they fall through to symbols). I now check this grammar
**explicitly** in `parse_float`/`is_portable_float_syntax` (ASCII digits only, at
most one `.`, `[+-]?D+` exponent), rather than delegating classification to the
host float parser — so the kernel encodes §1.4 directly. Confirmed: Rust's own
`f64` parser already rejects `0x1p4`/`0x1.8p3`/`1_000.0`/`1_0`/`0b101` and accepts
exactly the portable decimal + inf/infinity/nan set, so the explicit gate and the
value parser agree, and both agree with §1.4. Verified classification on
`0x1p4f 1_000.0f 1.2.3f 1ef ff` → symbol; `0.1f 1f 3.14f 1e9f .5f 1.f -2.5f +.5f
1E9f inff nanf` → float.

## 79. Numeric conversions `to-rat`/`to-float`/`floor` (§1.3, §2, §3, §7) — RESOLVED, two under-corpus'd directions read from prose

Three overloaded unary primitives were added (`to-rat` : Int|Float → Rat;
`to-float` : Int|Rat → Float; `floor` : Rat|Float → Int). They are NOT new O1
type tags — they are prim operators like `fp-eq`, so identity/encoding is
unchanged (the prim string goes into the existing 0x18 `prim` node). Typing
(§2), dynamics (§3), and SMT (§7) are all spec-pinned, and the whole corpus is
byte-identical (140 hashes, 127 verify, 309 scripts) with `int-embed`/
`rat-floor`/`embed-add`/`tenth-f`/`third-f` PROVEN 1/1. No genuine ambiguity was
found — the prose fully determines every direction — but one direction was
initially exercised by the corpus only thinly and another not at all, so I record
the reading I implemented in case a future fixture pins them differently.

### Reading 1 — Rat→Float rounding (§3 "round to nearest binary64, ties to even") — RESOLVED (now corpus-verified at 1/10 AND 1/3)
Originally only `to-float 1/10` was corpus-exercised (`tenth-f` ⇒ `0.1f`). A
double-rounding shortcut (`n.to_f64() / d.to_f64()`) happens to give the right
bits for `1/10` because both operands are small exact integers and a single IEEE
divide is correctly rounded — but it is NOT correctly rounded for general
rationals (three roundings). I implemented a genuine correctly-rounded bignum
algorithm instead: scale `n/d` by a power of two so the floored quotient carries
≥ 54 bits (significand + guard) with a sticky bit from the remainder, normalize
down to `[2^53, 2^54)`, then round-nearest-ties-even off the guard bit, with
carry, overflow→±inf, and a subnormal re-rounding branch. This is my best reading
of the prose ("nearest binary64, ties to even") applied to ALL rationals.

**RESOLVED.** The corpus added `third-f` ⇒ `(to-float 1/3) == 0.3333333333333333f`.
`1/3` is non-dyadic, so it genuinely rounds (unlike `1/10` via the shortcut), and
a wrong rounding would falsify the property and break the transcript. My kernel
reproduces `third-f` byte-identically — hash `8364dad0…`, verify 200/200, SMT
script byte-identical, PROVEN 1/1 (z3 confirms `((_ to_fp 11 53) RNE (/ 1 3))`
equals the `0.3333333333333333f` bit pattern). So the Rat→Float direction is now
corpus-pinned at two witnesses (dyadic `1/10` and non-dyadic `1/3`), agreeing at
both. The correctly-rounded algorithm is the confirmed reading.

### Reading 2 — Float→Rat / Float→Int exact value (§3 "exact for a finite float")
No Float-source conversion appears in the corpus (they are partial — a runtime
error on NaN/±inf — and outside the proof fragment, like `/` over `Int`). §3 says
every finite binary64 is a dyadic rational; I decompose the IEEE fields exactly
(implicit leading bit + bias 1075 for normals, `2^−1074` for subnormals, `±0 ↦
0/1`) into `mant · 2^e`, then reduce. `floor` of a Float reuses the same exact
decomposition and floors toward −∞. NaN/±inf (`exp == 0x7FF`) yield the
division-by-zero-style runtime error. Spec-determined, but recorded because it is
entirely un-exercised by fixtures.

## 80. Untranslatable EAGER callee body suppresses the direct SCRIPT (#64, §7.2) — RESOLVED

**Status: RESOLVED.** A previously-latent script-generation divergence, now pinned
normatively in §7.2 (the EAGER-registration paragraph, the new "excluded operator"
sentences) and exercised by `examples/circle.oath`.

### The gap
§7.2 says registration is EAGER: every recursive callee is declared and its body
translated at first touch, regardless of totality, so its own callees get declared
too. What the prose did NOT originally pin is what happens when that eager body
translation reaches an operator EXCLUDED from translation (`/` or `%` over `Int`):
the callee's defining equation cannot be built. My kernel handled this by leaving
the callee uninterpreted with no rollback (correct for the ASSERT — a non-total
`show-*` recursing on `n / 10` stays uninterpreted anyway) — but it still went on
to EMIT the direct-attempt script for any property whose goal merely *applies* that
callee. The Go reference emits NONE: when eager body translation hits the excluded
operator, the direct-attempt script is not emitted at all, and the property's line
is ABSENT from `prove/scripts.txt`.

The distinction is subtle because an excluded op reached by INLINE (a *non-recursive*
callee such as `e-mod`/`e-div`, beta-reduced into the goal) already fails the goal
translation directly, so its script was correctly absent all along. Only the
*recursive* eager-body case (`show-nat` recurses on `n / 10`) survived goal
translation with the callee left uninterpreted, and there my kernel wrongly emitted
a script. `circle.oath` is the first corpus definition to exercise it: `show-nat`
prop 0, `show-int` prop 0, and `circle` props 0 and 1 all reach `show-nat`'s excluded
body through eager registration. My kernel emitted four extra script lines; those
were the ONLY divergence (hashes, canonical bytes, and verify transcripts for circle
already reproduced, since it is ordinary datatypes/defs).

### The fix (aligned to the spec)
A `Cx` flag `excluded_int_divmod` is set at the two `tr_prim` return points that
exclude `/`/`%` over `Int`, and `direct_script_opts` returns `None` (no script) when
it is set after building lemmas + goal. Because an excluded op reached by inline
already fails the goal `.ok()?`, this flag only ever changes the outcome for the
recursive eager-body case — matching the Go behavior of absence. The verdict is
unchanged: the callee is uninterpreted, so the goal is `unknown` with or without an
emitted script (`try_direct`'s `None` branch already maps to `Ok(Unknown)`). `/`/`%`
over `Int` remain untranslated; `/` over `Rat` (`rat-recover`) and `/` over `Float`
(`f-scale-inv`) are admitted and unaffected.

**RESOLVED.** With `circle.oath` in the corpus, `conformance.sh` (oracle mode) is a
full PASS: 324 direct-attempt scripts byte-identical to `fixtures/prove/scripts.txt`,
the four `circle`/`show-nat`/`show-int` lines correctly absent, and checks 1-4
(hashes, canonical, gate, verify) unchanged.

## 81. Author-supplied proof hints (#67, §7.2 + §10) — RESOLVED first-try; two sub-questions AMENDED INTO THE SPEC

**Status: RESOLVED for the corpus, and (b)/(c) below are now RESOLVED IN THE SPEC.**
Implemented blind from §7.2 ("Author-supplied hints") + §10 ("Hints in the fixture
channel"); the byte oracle went from 3 differing entries (`q-push` p3, `t-insert`
p0, `t-insert` p1 — exactly the corpus's three hinted goals) to byte-identical on
the first build, with the other 322 unchanged. The normative prose was sufficient
for the corpus: hints are a purely additive, per-goal admission override on the
§7.2 footprint relevance filter, inert unless the target `(defHash, propIdx)` is
currently proven, canonical `(defHash, propIdx)` emission order unchanged.

**Amendment (this is the blind method paying out).** The two open questions I
recorded here — (b) union-vs-concatenation for a redundant hint, and (c) a hint
naming the goal itself — were both genuine gaps, and (c) was a real SOUNDNESS hole:
nothing in the original prose stopped a kernel from admitting a hint at the goal and
asserting the property as its own axiom. §7.2's hints rule now carries a normative
paragraph, "Two consequences of *additive* that a kernel MUST NOT get wrong",
pinning both: (1) SET UNION, NOT CONCATENATION — a redundant hint is a no-op and the
bytes equal the unhinted script's; (2) A PROPERTY IS NEVER ITS OWN LEMMA — the
own-property exclusion is absolute and applied BEFORE hints, so a hint at the goal
MUST be discarded whatever the metadata says. Both readings I had guessed at (union;
and the observation that self-hints are unsound) are the ones the spec adopted; the
second I had NOT implemented, and it is now a guard plus a mutation-checked test.
The findings below are kept as written, each with its resolution appended.

Three points the prose left to the implementer. (a) is corpus-pinned; (b) and (c)
are now spec-pinned but remain UNEXERCISED BY THE CORPUS.

### (a) A hinted lemma outside the dependency CLOSURE — settled by the corpus
§7.2 says a hinted lemma "MAY belong to a definition outside the goal's footprint
(and outside the dependency closure); a kernel collects it as an additional lemma
candidate". All three corpus hints are exactly this case: `count-append` prop 0 is
not in the candidate list for `q-push`/`t-insert` at all (instrumentation confirms
all three take the *append a new candidate* path, never the *flip an existing
candidate to admissible* path). Its declarations/axioms therefore enter the problem
through the ordinary lemma-translation loop, in canonical position. Byte-confirmed.

### (b) **RESOLVED BY SPEC AMENDMENT, AND NOW CORPUS-PINNED** — a hint naming a lemma that is ALREADY a candidate

**Update.** The "still un-corpus'd" caveat below is obsolete: the corpus now
carries the witness this finding asked for. `q-push.push-length` hints
`append.length-adds`, which that goal's footprint ALREADY admits, and the emitted
script is byte-IDENTICAL to the unhinted one — verified before and after adding
it. The hint reaches every kernel through `prove/outcomes.json`, so a kernel
taking the concatenation reading would emit a second assertion and fail the byte
oracle on that exact line. This rule no longer rests on each kernel's own unit
tests, which by construction cannot catch two kernels disagreeing. §7.2 marks the
witness "do not remove".

**(b, original finding)**
Nothing in the corpus hints at a lemma the closure already collected. Two readings
of "the admitted set is … PLUS the proven hinted lemmas":
  1. SET-UNION (my choice): the hint flips the existing candidate's admissibility
     to `true` (or is a no-op if it was already admissible); one assert, in its
     canonical position.
  2. LITERAL CONCATENATION: the hinted lemma is appended as a second candidate, so
     an already-admissible lemma would be asserted TWICE.
Reading 2 makes the assert block sensitive to a redundant hint, which contradicts
"Admission is purely ADDITIVE … a hint never removes a lemma" read as a
set-theoretic statement, and would make an author's harmless duplicate hint change
the script bytes. I took reading 1. A one-line corpus witness (hint a lemma the
footprint filter already admits) would pin it; until then this is the highest-risk
spot for a cross-kernel byte disagreement in #67.

**RESOLVED — reading 1 is now normative.** §7.2: "If a hinted lemma is ALREADY an
admissible candidate for the goal, the hint makes no difference: the lemma is
asserted exactly ONCE, and the emitted bytes are identical to the unhinted script. A
redundant hint is a no-op, never a duplicated assertion." My kernel looks the
candidate up by `(defHash, propIdx)` and at most RAISES its admissibility — it never
pushes a second entry for the same key — so union is structural, not incidental.
Covered by `redundant_hint_on_admissible_dependency_is_a_noop` and
`redundant_hint_on_sibling_is_a_noop` (both candidate-set and script-byte equality);
mutation-checked — replacing the lookup with an unconditional `push` fails both.
**Still un-corpus'd:** no corpus definition carries a redundant hint, so this path
is pinned by spec + unit test only, never by a fixture byte.

### (c) **RESOLVED BY SPEC AMENDMENT — was a real soundness hole in my kernel; still un-corpus'd**
§7.2 defines hints as references "to proven properties of OTHER definitions", so a
self-hint is out of scope by construction. My kernel does not special-case it:
a hint at `(defUnderProof, pi)` would flip the own-lemma exclusion and assert the
goal as its own lemma — unsound. Nothing in the fixture channel can express this in
the corpus, and a hint-authoring path would have to reject it. Recording it because
the prose states the restriction in the definition rather than as a MUST on the
consumer; a defensive kernel might instead ignore self-hints. (If the reference
kernel *filters* self-hints rather than trusting the authoring path, that difference
is invisible until someone writes one.)

**RESOLVED — the consumer-side MUST now exists, and my kernel had the hole.** §7.2:
"The rule that a goal's own property is excluded from its lemma set is absolute and
is applied BEFORE hints: a kernel MUST discard any hinted lemma whose (definition
hash, property index) IS the goal being proven, whatever the metadata says." This is
the one place where writing the kernel blind found a defect in the *design*, not just
an ambiguity in the prose: trusting the authoring path is not a defence, because the
hint list is store metadata that any principal can put and that no hash protects, so
a single self-hint would have let the kernel assert a goal as its own axiom and
report anything as PROVEN. `candidate_lemmas` now discards `(def_hash, pi)` hints as
its FIRST test, before the proven/existence checks, so nothing downstream can rescue
one. Covered by `self_hint_at_the_goal_is_discarded`, which asserts the candidate
set, the admissibility flag, and the script bytes are all unchanged by such a hint,
plus a non-vacuity check that force-admitting the self-lemma DOES change the bytes
(one extra positive assert); mutation-checked — deleting the guard fails the test.
Note the guard is narrower than "hints at the definition under proof": a hint at a
SIBLING property is legal and, by (b), simply a no-op, since siblings are already
admissible unconditionally. **Still un-corpus'd**, and unrepresentable in the corpus
by construction — the fixture channel could carry a self-hint, but a conforming
authoring path will never write one.

### §10's fixture channel is under-specified for the FULL (cold re-derivation) mode
§10 pins hints in `prove/outcomes.json` and says "a kernel reproducing
`prove/scripts.txt` MUST apply the hints given for a property" — the byte-oracle
path. It says nothing about the other conformance path, check 6: re-deriving every
outcome by actually running the solver from source (`oathrs prove`). Hints are
metadata and are NOT in `.oath` source, so a source-only cold run gives the three
hinted goals a strictly smaller lemma set than the reference used, and check 6 would
be expected to diverge on them — through no kernel disagreement. I therefore added
`oathrs prove --hints <outcomes.json>` (hint lists only; the recorded verdicts are
NOT read, so the re-derivation stays cold) and `conformance.sh` passes it in full
mode. §10 would benefit from saying explicitly that the hint channel feeds the
re-derivation path too, not only the script oracle. **Note: this full-mode change is
unverified empirically** — a cold run is hours of solver time and was not run here;
oracle mode is a full PASS. **Still OPEN after the (b)/(c) amendment**: the amended
paragraph pins hint SEMANTICS, not the channel's reach, so §10 still speaks only of
reproducing `prove/scripts.txt`.

### What the corpus actually pins, after all of the above
Byte-confirmed by fixtures: (a) only — a proven hint at a lemma outside the goal's
footprint AND outside its dependency closure, admitted additively in canonical
position (3 goals: `q-push` p3, `t-insert` p0/p1, all naming `count-append` p0).
Pinned by spec + `cargo test` but by no fixture byte: redundant hints (b), self-hints
(c), inert hints at unproven targets, and hint isolation between sibling properties.
Adding a redundant hint to one corpus definition would convert (b) from unit-tested
to byte-tested at the cost of zero new definitions; (c) is unrepresentable in a
well-formed corpus and will stay test-only.

**Post-amendment validation:** 325/325 scripts still byte-identical (the two new
rules are no-ops on a corpus with no redundant or self-hints, exactly as predicted),
`conformance.sh` oracle mode PASS, `cargo test` 7/7.

## 82. Truncating `/` and `%` over `Int` become translatable (#71, §7.1) — RESOLVED first-try; one stale cross-reference and two under-pinned byte details

**Status: RESOLVED.** Byte-identical on the first build: 375 direct-attempt scripts
match `fixtures/prove/scripts.txt` exactly (376 lines incl. header), `conformance.sh`
oracle mode a full PASS, `cargo test` 7/7. The 50 lines that were missing —
`rot`/`rot-hl`/`rot-f`/`rot-h2`/`rot-h3` (7 props each), `e-mod` (6), `e-div` (5),
`show-nat`/`show-int`/`circle` (2 each), `parse-nat` (2, whose bytes also changed) —
all appeared with the right hashes without a single corpus-name special case.

### What the spec pins, and what it does not

§7.1's `/`-and-`%`-over-`Int` rule is unusually complete for a byte-significant
change: it gives the two `define-fun` bodies verbatim, the two translation targets
(`oath_tquo`/`oath_trem`), the both-together-on-first-use rule, and the explicit
not-hoisted rule. Three things it still leaves to inference:

**(a) Operand-first vs bridge-first, at the emission point.** "At the point of first
use, not hoisted" fixes the pair's position relative to *other* declarations, but not
relative to the declarations the operands of that very `/`/`%` first-touch. `/` is
numeric-overloaded (§2.1), so a kernel cannot even know it is looking at the `Int`
case until it has translated operand 0 to learn its sort — which means operand
declarations necessarily precede the pair in any straightforward implementation. My
kernel translates both operands, then calls `ensure_tdiv()`, then builds
`(oath_tquo A B)`. That reproduces the fixture bytes, so the reference does the same,
but the rule as written would equally permit a kernel that pre-scans for `%` (which
IS statically Int-only, §2.1 checks its operands against `Int`) and emits the pair
before descending into operands. Worth a sentence: *the pair is appended after the
declarations first touched by the operands of the triggering application.*

**(b) The verbatim block's indentation is markdown-relative.** The fenced block sits
inside a bullet and is therefore indented two spaces in `SPEC.md`; "verbatim" means
the DEDENTED text. A blind kernel copying the file bytes literally would emit two
leading spaces on the `(define-fun` lines and four on their continuations, and would
fail every one of the 50 new hashes with nothing to debug against (the fixture is
sha256-only — there is no expected text to diff). Also unstated, and byte-significant:
each definition is `\n`-terminated, there is no blank line between the two, and they
are two consecutive entries in the same declaration stream as `declare-datatypes` /
`declare-fun`. Cheap fix: note that the block is dedented, or move it out of the
bullet.

**(c) The repeal of the #64 script-suppression rule is left entirely to inference,
and §7's prose now contradicts §7.1.** The EAGER-registration paragraph in §7 is
unchanged and still reads: "If this eager body translation reaches an operator
EXCLUDED from translation (`/` or `%` over `Int`, below), the callee's body cannot be
fully registered, and the direct-attempt script is NOT emitted … a decimal `show`
over `Int`, which recurses on `n / 10`, is the canonical case." Every clause of that
is now false: `/` over `Int` is no longer below-excluded, and `show-nat` — the named
canonical case — is precisely one of the definitions that GAINS a script under #71.
The rule itself survives for the genuinely excluded operators (partial application,
lambda in argument position), but its parenthetical and its worked example must move.
This is the finding a blind kernel is built to surface: entry 80 above added that
suppression path on the strength of that same paragraph, and #71 silently deletes its
only trigger. My kernel therefore removed the `excluded_int_divmod` flag and its
`direct_script_opts` early-return outright rather than leaving dead machinery — no
remaining operator sets it, and leaving it would have been a latent trap for whoever
next adds an excluded primitive. **Recommend amending §7 in the same commit as §7.1.**

### The fix
`prove.rs` only. `Cx::excluded_int_divmod` → `Cx::tdiv_defined`; new
`Cx::ensure_tdiv()` pushes the two definitions (verbatim, dedented) onto
`Sorts::decls`, the shared first-touch declaration stream, guarded by the flag so
each is emitted at most once per script and both together. `tr_prim`'s early `%`
rejection is gone (it existed only because `%` is Int-only and was excluded), and the
former `/`-over-`Int` rejection becomes `(op == "/" || op == "%") && !is_rat` →
`ensure_tdiv()` + `(oath_tquo A B)` / `(oath_trem A B)`, result sort `Int`. Since the
flag lives on `Cx` and `Cx` is fresh per script, the once-per-script guarantee is
structural. `direct_script_opts` lost its `None` early-return. `/` over `Rat`
(`(/ A B)` over `Real`) and `/` over `Float` (`fp.div RNE`) are untouched, as §7.1
requires. Division by zero is left unconstrained — no zero-divisor guard anywhere,
per the explicit MUST NOT.

---

## 83. Per-property attempt validity (#72, §7.2 "Attempt validity") — IMPLEMENTED; four gaps, ALL now RESOLVED BY SPEC AMENDMENT — and (a) was a live defect in the REFERENCE kernel

**Status: implemented from the amended §7.2 bullet alone; NOT corpus-exercisable.**
The rule governs verdict RECORDING under environmental aborts, and every fixture was
generated from a clean run, so the byte oracle is blind to it: `prove/scripts.txt`,
`prove/outcomes.json` and the analyses are all byte-identical before and after this
change, and would stay so under an implementation that got the rule exactly
backwards. The evidence here is unit tests with a deterministically injected abort
(`prove_all_with` takes the per-property attempt as a parameter), not fixtures.

The normative prose was sufficient for the CORE of the rule — abort is per property,
prior PROVEN is carried forward and never demoted, siblings record normally, the run
succeeds with partial results, aborted is reported distinctly from unproven, an
aborted property contributes no new lemma. All six went straight in. Four things it
did not pin; **(a) and (c) have since been AMENDED INTO THE SPEC and are RESOLVED —
and (a) is the strongest payout the blind method has produced here, because the
reference kernel, not this one, was the kernel that had to change.** (b) and (d)
remain open findings.

### (a) **RESOLVED BY SPEC AMENDMENT — and the REFERENCE was wrong** — "already recorded" had no referent in a cold kernel
**Resolution.** §7.2 now pins the referent normatively: "STANDING VERDICT means the
proven set the kernel holds for the object AT THE START OF THE CURRENT ROUND of the
run-stability fixpoint — i.e. the recorded state as it stands, INCLUDING proofs this
run established in an earlier round. It is NOT a snapshot taken before the run: a
property proven in round 0 and aborted in round 1 keeps its proof … A kernel with no
recorded state (a cold `prove` …) simply has an empty standing set in round 0 and
carries nothing — the same rule, a different input." That is the reading this kernel
implemented, and the amendment adopts it. The REFERENCE kernel had implemented the
other one — carry-forward read from a PRE-RUN snapshot — so a property proven in
round 0 and aborted in round 1 silently lost its round-0 proof: an environmental
demotion, exactly what the rule it implements forbids. The reference has been fixed
to match. Two things are worth recording about how this surfaced. First, it was found
by a kernel that could not see the reference and therefore had to resolve the
ambiguity from prose alone — the ambiguity was invisible while only one
implementation existed to read the sentence. Second, it is INVISIBLE to the byte
oracle and to the whole fixture corpus (no fixture aborts), so no amount of
conformance running would have caught it; the discriminating artifact is a unit test,
`a_previously_proven_property_is_never_demoted_by_an_abort`, which mutation-checks
clean (forcing the pre-run-snapshot reading fails it, along with the carried-forward
lemma test).

The original finding, as written before the amendment:

### (a, original) "whatever the store ALREADY RECORDED stands unchanged" has no referent in a cold kernel — the one gap that can split two conforming kernels
The rule's carry-forward is phrased against a persistent store. `oathrs prove` is
COLD by construction (§10's fixture channel deliberately feeds it only hints, never
recorded verdicts, so the re-derivation cannot be contaminated): at the start of a
run nothing is recorded, so a property aborted on its FIRST attempt has no prior
state to stand. I read "already recorded" as the state carried by the run-stability
fixpoint — the `recorded` set that round N-1 settled — which is the only recorded
state a cold kernel has. Under that reading:
  * abort in round 0 → nothing recorded, property reported aborted;
  * abort in round ≥1 on a property round N-1 recorded PROVEN → proof carried forward.
A STATEFUL kernel proving into a live store reads the same sentence as "the store's
metadata", and would carry a prior PROVEN through even a round-0 abort. Same corpus,
same solver, same aborts, different recorded outcome — and the difference is invisible
to conformance, because no fixture aborts. **Recommend the spec say which state the
carry-forward reads: the persistent store's recorded verdict, the run's own fixpoint
state, or (my guess at the intent) their union, with the note that a cold kernel has
only the latter.** The `rot*` motivation in the bullet is a stateful-registry story,
which suggests the store is meant; a cold conformance run then simply never carries
anything forward, which is sound but means the "never demoted" clause is untestable
in the conformance kernel.

### (b) **RESOLVED BY SPEC AMENDMENT** — the run-stability fixpoint is no longer a fixpoint of F, and the spec did not say what replaces it

**Resolution.** The analysis below was accepted in full, including the judgement
that this is a reproducibility cost rather than a soundness hole. §7.2 now states
it normatively, under "CARRY-FORWARD WEAKENS THE FIXPOINT, and consumers must know
it": the settled state is a fixpoint of F only MODULO aborted properties, and both
consequences identified below are now obligations rather than folklore — a
conformance re-derivation "MUST report it as environmentally inconclusive rather
than as a divergence", and provenance consumers "MUST treat an aborted property's
verdict as CARRIED, not re-derived, since a lemma it leaned on may since have been
dropped — the verdict stays true but is not replayable from the recorded state
alone". The harness behaviour described below (reporting `!` as inconclusive) is
therefore now the specified behaviour, not a local choice.

**(b, original finding)**
**Asked directly whether this is a SOUNDNESS concern rather than a documentation gap:
it is not a soundness concern, and here is why, plainly.** A carried-forward verdict
is backed by a `unsat` from a VALID attempt, over a lemma set every member of which
was itself recorded proven at the time. Truth does not expire: the goal follows from
statements that are true, so the recorded PROVEN is true, and it stays true no matter
what a later round's solver does or fails to do within its budget. Nothing false can
enter this way — an abort never CREATES a verdict, it only declines to overwrite one,
and the only verdicts it can decline to overwrite are ones a valid `unsat` already
established. The failure mode #72 removes (demotion by abort) was the one that made
verdicts depend on the environment; the failure mode it introduces does not.

What it does cost is REPRODUCIBILITY, and that is worth stating precisely because a
downstream consumer can currently assume something that is no longer true. §7.2's
fixpoint exists to guarantee that the final recorded state is SELF-CERTIFYING: every
recorded proof is re-derivable from that state, so a fresh kernel replaying it
reproduces it. A carried-forward proof was derived from an EARLIER round's state and
was not re-derived from the final one — the attempt that would have done so aborted.
Two concrete consequences: (1) a conformance re-derivation cannot certify an aborted
property at all (my harness now reports `!` as an environmental inconclusive rather
than a divergence, since it can neither confirm nor deny an outcome that has no valid
verdict); (2) if a lemma L that a carried-forward proof leaned on is itself dropped
in a later round — a legitimate demotion, valid attempt, not proven — the recorded
state ends up holding a proof whose recorded justification is incomplete. It is still
TRUE (L is true whether or not the budget re-finds it), but it is no longer
REPLAYABLE from the recorded state alone, and an auditor replaying the journal would
see a proof it cannot reconstruct.

So: documentation gap plus a weakened invariant, not unsoundness. **Recommend the
spec (i) state the weakened criterion explicitly — the settled state is a fixpoint of
F MODULO aborted properties, i.e. a carried-forward verdict is exempt from the
re-derivation obligation for the round in which its attempt aborted — and (ii) say
that provenance/registry consumers must treat an aborted property's verdict as
CARRIED, not re-derived, so "re-verify from the recorded state" is not assumed to
succeed for it.** The original finding follows.

### (b, original) The run-stability fixpoint is no longer a fixpoint of F
§7.2's stability criterion is S = F(S): every recorded proof must be re-derivable
from the FINAL recorded state. A carried-forward proof is by definition NOT
re-derived this round — the attempt that would have re-derived it aborted. So the
settled state is a fixpoint of F only MODULO the aborted properties. The bullet's
"contributes no new lemma … the conservative direction for the run-stability
fixpoint" acknowledges the interaction but only in the direction that cannot record
anything new; it is silent on whether a carried-forward proof still satisfies the
stability obligation, and on whether the fixpoint iteration should keep going in the
hope the abort clears. My kernel: an abort NEVER sets `changed` and never enters the
in-run set on its own, so it cannot extend the fixpoint or prevent convergence; a
carried-forward proof re-enters the round's set without being counted as growth, so
`in_run == recorded` still detects convergence. Net effect: the recorded state is
"stable modulo aborts". **Recommend a sentence pinning that, e.g. "a carried-forward
verdict is exempt from the re-derivation obligation for the round in which its
attempt aborted; the fixpoint is otherwise unchanged".**

### (c) **RESOLVED BY SPEC AMENDMENT** — may an aborted property serve as a lemma?
**Resolution.** §7.2 now says: "A carried-forward proof REMAINS admissible as a
lemma: withdrawing it would make sibling verdicts depend on which attempts happened
to abort, i.e. on the environment. Only a property that has never been proven
contributes no lemma." That is the reading this kernel implemented and the reasoning
it recorded below, adopted verbatim in substance. Both halves are now unit-tested:
`an_aborted_property_contributes_no_new_lemma` (a never-proven abort is never offered
as a candidate to any goal) and `a_carried_forward_proof_is_still_admissible_as_a_lemma`
(a standing proof is still an ADMISSIBLE candidate for sibling goals in the very round
its own attempt aborted; mutation-checks clean). The original finding follows.

### (c, original) May an aborted property serve as a lemma? — answered only for the NEW case
"An aborted property contributes no NEW lemma" settles the property that was never
proven: it is not in the recorded state, so it is not a candidate, and my kernel
never offers it (unit-tested). It does not settle the CARRIED-FORWARD case: a
property recorded PROVEN in an earlier round whose attempt aborted this round is
still in the recorded state, and my kernel therefore still offers it as a lemma to
siblings. I believe this is right and is what "no NEW lemma" means (nothing was
gained; what was already there is untouched), and the alternative — withdrawing a
standing lemma because an unrelated attempt hit the wall cap — would make sibling
verdicts depend on the environment, exactly what the rule forbids. But the prose
admits both readings. **Recommend: "a property whose prior PROVEN is carried forward
remains an admissible lemma; only a property with no recorded proof contributes
nothing."**

### (d) **RESOLVED BY SPEC AMENDMENT** — "Reported DISTINCTLY" is not pinned to a surface, and the recorded state is two-dimensional

**Resolution.** The two-dimensionality identified here is now stated in §7.2, and
the analysis was accepted: a property can be simultaneously recorded-proven (by
carry-forward) and aborted-this-run, so a one-character surface cannot carry both.
Rather than mandate a rendering, §7.2 pins the three CLAIMS a kernel must satisfy —
never describe an aborted property as unproven; count a carried-forward proof as
proven wherever verdicts are aggregated; make the abort and any retained verdict
discoverable — and states explicitly that the surface is NOT pinned. The reference
kernel leads with the abort on a line-per-property surface and names the retained
verdict inline; this kernel puts the recorded state in the character and the detail
on stderr. Both conform, which is the intended outcome: conformance compares
recorded verdicts, not presentation.

**(d, original finding)**
A property can be simultaneously (recorded PROVEN, aborted this run). The `prove`
stdout surface — which check 6 of the conformance harness parses — is one character
per property, so it cannot carry both. My choice: stdout stays the RECORDED state
(`+` proven incl. carried-forward, `-` unproven), `!` marks an abort with no standing
verdict (never `-`, since `-` asserts "attempted validly, not proven" — a claim the
run cannot make), and the full detail — which property, which invalidating condition,
whether a prior proof was carried — goes to STDERR, one `ABORTED (no valid verdict,
SPEC §7.2 #72): …` line per property. `analyze --proofs` reads `c == '+'`, so an
aborted property contributes no guarantee upgrade, which matches "records nothing".
Two conforming kernels can render this differently; the spec pins only that unproven
and aborted must not be conflated.

### Consequential change to the conformance harness
`oathrs/conformance.sh` no longer has an exit-3 "run INVALIDATED" branch — the kernel
no longer has one to trigger. Instead, in FULL mode, `!` in the prove output is
reported as an ENVIRONMENTAL inconclusive (with the raise-the-wall-cap advice) and
fails the run: an aborted property has no valid verdict, so check 6 can neither
confirm nor deny its outcome. That is a harness policy, not a kernel verdict — the
prove run itself now exits 0 with partial results, per the rule.

### The fix
`prove.rs` only, plus the stdout rendering in `main.rs` and the harness branch above.
`Prover::prove_prop` returns `PropVerdict::{Proven, Unproven, Aborted(reason)}`
instead of `bool`; the `invalidate()` / `exit(3)` path is DELETED outright (no caller
remains — an invalid attempt is now always a per-property fact). The final
taint-composition step is factored into a free function `compose_verdict(proved,
taint)` so the soundness direction (a tainted non-proof is `Aborted`, never
`Unproven`; a valid proof beats any taint) is testable without a solver. `prove_all`
delegates to a new `prove_all_with(store, falsified, hints, attempt)` whose `attempt`
closure is the per-property prover — the injection point the tests use to abort
deterministically instead of by timing. The round loop records aborts in a
per-round map, carries a prior recorded PROVEN forward, and never lets an abort set
`changed`. `ProofResult` gains `aborted: Vec<bool>` alongside `proven`. Aborted
verdicts ARE cached like any other (keyed on the candidate set): re-attempting would
burn the wall cap again every round and an abort records nothing either way, so
caching cannot change what is recorded, only how long the run takes — the spec is
silent on this too, but it is verdict-neutral.

The STANDING VERDICT the round loop reads is `recorded`, which is assigned only at
round end and therefore holds, throughout a round, exactly "the proven set the kernel
holds AT THE START OF THE CURRENT ROUND" — the referent §7.2 now pins. No change was
needed for the amendment; the round-0-proven / round-1-aborted case it turns on is
covered by `a_previously_proven_property_is_never_demoted_by_an_abort`, which fails if
the carry-forward is switched to a pre-run snapshot (mutation-checked). One defensive
addition on re-reading: a property that aborts on one pass of the inner growth loop
and PROVES on a later pass of the same round has its stale abort entry removed, since
"aborted" asserts that no valid verdict EXISTS. Honest note, mutation-checked: that
line is not currently discriminated by any test — the per-round reset of the abort map
masks it everywhere except on the 8-round-cap exhaustion path, which this fixture
cannot reach. It is kept because the invariant should hold at every point, not only at
the settling round.

Six unit tests carry the rule (none needs z3): the composition direction, siblings
unaffected, aborted-is-not-unproven, never-demoted, carried-forward-still-a-lemma,
and no-new-lemma. The whole suite is 14 tests; the #67 hint tests are unchanged and
still pass.

## 84. The trusted crypto boundary — `hmac-sha256` / `bytes-eq-ct` (#78, §1.3, §7) — IMPLEMENTED first-try; the ALGORITHM is pinned, but almost nothing ABOUT ITS INTERFACE is corpus-observable

**Status: byte-identical on the first build.** 180 definition hashes, 179 canonical
`.bin`, 161 `verify/*.txt`, and all 401 direct-attempt scripts match the fixtures
exactly; `conformance.sh` oracle mode is a full PASS and `cargo test` is 22/22 (six
new RFC 4231 vectors). A cold z3 re-derivation of the webhook subset
(`list records str circle http webhook`) reproduces the recorded outcomes exactly:
`bytes-ok 3/3`, `hex-decode 4/4`, `hex-nibble 2/2`, `str-bytes 2/2`,
`within-window 3/3`, `webhook 0/3`. No corpus name is special-cased anywhere.

§1.3's crypto bullet is the most *self-explaining* normative text in the spec — it
says not only what the operations do but why each choice was made (why bytes are not
`Str`, why permissiveness on the range is the dangerous direction, why the pair is
digest-plus-compare rather than `verify`, why SMT modelling is not merely hard but
pointless). That prose settled every design question I would otherwise have had to
guess at. What it does not settle is a cluster of INTERFACE details, and — the real
finding — the corpus cannot settle them either, because **not one fixture observes a
digest**.

### (a) The spec names the type `(List Int)` but never says how a kernel IDENTIFIES it

These are the only primitives whose operands are an ADT, and `List` is an ordinary
corpus datatype, not a builtin: it has no reserved hash, no reserved tag, and nothing
in §1–§3 introduces it. A kernel must therefore *find* it. The two available readings:

1. **By metadata name** — locate the datatype named `List` (with `Nil`/`Cons`),
   exactly as §1.4 already requires `SNil`/`SCons` to be in scope for a string
   literal and the `list` sugar requires `Nil`/`Cons`.
2. **Structurally** — accept any `Data { args: [Int] }` whose shape is
   nullary-plus-`(Int, self)`, which would also admit a differently-named list.

I took (1), as `Store::byte_list_adt()`: it is the reading the kernel's existing
spec-mandated-ADT lookups already use, and it gives the digest a definite ADT hash to
be built from. Reading (2) is defensible and would accept strictly more programs;
nothing in the spec or fixtures discriminates. **Worth a sentence in §1.3**: the
operand type is the `(List Int)` instance of the datatype named `List`, whose
constructors are `Nil`/`Cons` — the same sentence §1.4 already spends on `SNil`/`SCons`.

Note the knock-on: for `hmac-sha256` the identification is not merely a gate question,
it decides the ADT HASH embedded in every cell of the returned value. In a store with
two structurally distinct `List`s, two conforming kernels could return digests that
are not `==` to each other. Unobservable in this corpus (there is exactly one `List`),
which is precisely why it should be written down before it is not.

### (b) The digest's BYTE ORDER is not stated — and no fixture would catch it

"returning the 32-byte digest as a byte list" does not say the list is in digest
order, head = first byte. That is the only sane reading and it is what I implemented,
but a kernel that built the list tail-first would produce a *reversed* digest and
still pass every check in `conformance.sh`. The same holds for the operand direction
(is the byte list read head-first into the HMAC input?). This is not pedantry: it is
the one place where a silent disagreement between two kernels produces signatures
that verify for one and not the other.

### (c) `hmac-sha256 key msg` — argument order is pinned in the signature, and equally unobservable

HMAC is not symmetric in its two arguments, so swapping them yields a different
32-byte value for every input. The signature line pins the order; nothing in the
corpus exercises it. Flagged together with (b) as the same gap: **the fixture set
contains no HMAC test vector.** `webhook`'s three properties are all reachable
without ever evaluating the primitive (the generator never produces the literal
header name `X-Signature`, so every one of the 200 cases takes the 401 path), and no
`examples/*.oath` property asserts a concrete digest. A kernel with a reversed byte
order, swapped arguments, or — at the limit — an HMAC that is plain
`sha256(key ++ msg)` passes conformance today. **Recommendation: put one RFC 4231
vector in the corpus as a property**, e.g. over `str-bytes`/`hex-decode`, which
already exist. I verified my implementation against RFC 4231 cases 1, 2, 3, 4, 6, 7
in Rust unit tests AND end to end through the language on a scratch definition
(`bytes-eq-ct (hmac-sha256 (str-bytes "Jefe") (str-bytes "what do ya want for
nothing?")) (hex-decode "5bdcc146…")` evaluates to `true`, digest length 32) — but
that is my own diligence, not conformance.

### (d) "An element outside `0..255` is a RUNTIME ERROR" — in `bytes-eq-ct` too, which does not need the values

The rule says "in both operations", and the rationale given is about digests over
altered input — which is an argument about `hmac-sha256`. `bytes-eq-ct` compares
elements and could compare them faithfully at any width. I read "both" literally and
validate every element of both operands of both operations; the alternative reading
(range-check only where a byte is actually consumed as a byte) is arguable and
unpinned. Also unpinned, and unobservable for the same reason as (b)/(c):
- **Detection order.** I decode operand 0 fully, then operand 1, left to right, and
  fault on the first out-of-range element — so the error message names the first
  offending byte of the leftmost bad operand. Any other order is equally conforming.
- **Error text.** Mine is `bytes-eq-ct: byte out of range 0..255: 256`. No fixture
  constrains it (no `verify/*.txt` reaches the primitive).
- **Range faulting vs constant time.** A range fault necessarily aborts early and so
  leaks *where* the bad element is — an early exit inside an operation whose whole
  point is not to have one. Harmless (an out-of-range element is a program bug, not
  a secret), but the two normative sentences do sit in tension and the spec does not
  acknowledge it. There is also no gate/reject fixture for the out-of-range case; I
  covered it with a scratch definition instead (`(bytes-eq-ct (Cons [Int] 256 (Nil
  [Int])) (Nil [Int]))` → runtime error, no truncation).

### (e) `bytes-eq-ct` on operands of DIFFERENT length is not specified

"equality that MUST examine every byte" presumes a common length. I compare unequal
(lengths differ ⟹ not equal) while still walking the longer operand to the end, so
the running time is a function of the lengths only — lengths are not the secret, and
the corpus relies on exactly this: `webhook` fails closed by comparing a 32-byte
digest against `hex-decode`'s `Nil` for malformed hex. That behaviour is *required*
for the corpus comment "invalid hex decodes to the empty list, which cannot equal a
32-byte digest" to be true, so it is pinned by intent — just not by text.

### (f) Constant time is a normative requirement with NO conformance witness

§1.3 says `bytes-eq-ct` MUST examine every byte, and the fixture set cannot tell that
apart from `==`. It is the only MUST in the spec I can satisfy or violate with no
observable consequence. Not a defect — timing is not in the identity model — but the
spec should say out loud that this obligation is *unchecked by conformance* and rests
on implementer good faith, the way it says elsewhere which behaviours are trusted.

### (g) §7's exclusion LIST was not updated, and the excluded-operator rule is written only for the recursive-callee case

§1.3 declares both primitives outside the provable fragment; §7's own bullet
"**Excluded, permanently or pending**: partial application; lambda values in argument
position" does not mention them. A kernel reading §7 alone would try to translate
them. Two sentences apart in the same document is fine for a careful reader, but the
list is the thing implementers grep for.

More substantively: §7's rule about an excluded operator is phrased entirely in terms
of EAGER RECURSIVE-CALLEE body registration ("If this eager body translation reaches
an operator EXCLUDED from translation … the direct-attempt script is NOT emitted for
any property whose goal triggers it"). `webhook` is NONRECURSIVE, so it is INLINED by
beta-reduction (§7.2) and the excluded operator lands in the goal term itself, not in
a callee registration. The observable outcome is identical — the property's line is
absent from `prove/scripts.txt` and it is recorded unprovable — and the fixtures
confirm it (all three `webhook` properties absent; `webhook` is `tested`, 0/3). But
the spec states the consequence only for the callee path; the goal path is left to
inference. My kernel bails in `tr_prim` BEFORE translating the operands, so no
declaration is appended for a translation that cannot succeed — declaration order is
byte-significant (§7.1) and a partial translation could otherwise perturb a script
that *is* emitted. Unobservable here (`webhook` emits nothing and nothing calls it),
but it is the safe order and the spec does not pin it.

### (h) Recurrence of divergence #31: the new definitions carry no mutation record

`analyses/*.json` omits `mutants_*` for all six new definitions (`bytes-ok`,
`str-bytes`, `hex-nibble`, `hex-decode`, `within-window`, `webhook`) even though each
has a well-defined non-empty mutation set — I compute 7/12, 1/1, 11/53, 14/17, 10/11,
3/176. This is #31 exactly: mutation presence is STORE STATE (`oath mutate` was never
run on them), not a function of the `Def`. The four definitions #31 originally named
have since been materialized, but the gap has reopened with three others already in
the tree — `echo-handler` (43/43), `header-first` (2/2), `excluded-witness` (3/3),
all of which predate this change and which I confirmed diverge on the UNMODIFIED
corpus. So full-mode check 5 (`cmp -s` over the whole analysis file) fails on nine
definitions, six of them new, none of them for any reason a kernel can fix. Oracle
mode does not run check 5 and is unaffected. Either materialize the scores or make
the harness compare mutation only where the fixture records it, as #31 asked.

### The change

`crypto.rs` (new): RFC 2104 HMAC over the SHA-256 already used for object identity —
no HMAC crate, so the wasm dependency surface is unchanged — plus `bytes_eq_ct` with
no early exit (`&`, not `&&`, on the final conjunction). `hash.rs` exposes the raw
32-byte digest alongside the hex form. `elaborate.rs` adds the two operator strings
to `PRIMS` and `Store::byte_list_adt()`. `check.rs` types both against `(List Int)`
— note the `0..255` range is NOT a typing obligation, since `(List Int)` cannot
express it (the corpus says the same thing in `bytes-ok`'s comment: this is the case
refinement types would cover), so it is enforced at runtime and nowhere else.
`eval.rs` decodes/builds byte lists through the store. `prove.rs` excludes both
operators from translation.

## 85. Campaign identity (#74, §11) — IMPLEMENTED first-try, every vector byte-for-byte; the encoding is well pinned, but the field TYPES and the framing's threat model are not

§11 is the best-specified new section I have implemented from. It is the first
one that states its own canonicality discipline out loud ("the encoding is
CANONICAL BY DEFINITION … the digest is simply `SHA-256(campaignEncode(d))` —
hash the bytes, interpret nothing"), gives the byte template inline, and names
the three canonicality claims the fixtures must carry. The result: **all seven
vectors in `fixtures/campaign/vectors.txt` reproduced on the FIRST run, encoding
AND digest, with no variation-hunting.** `campaign_hash` is literally
`sha256_hex(&campaign_encode(d))` and needs to be nothing more, which is the
property §11.2 was written to force.

What §11 DETERMINED, unambiguously, from text alone:

* **Field order** — the §11.2 template is an ordered listing and §11.2 says "in
  exactly this order". No inference.
* **Line/field framing** — "one `key=value` line per field … each terminated by
  a single LF (`0x0A`). No spaces around `=`, no trailing blank line". Explicit,
  including the negative (no trailing blank).
* **The domain separator** — the literal bytes `oath-campaign/1`, positioned
  first, in the template. §11.2 calls it "a domain separator LINE", which with
  the LF rule below settles that it is LF-terminated (confirmed by the vectors).
* **Absent vs. empty** — the strongest-specified point in the section: "the
  value is EMPTY and the line is still present (`waivers=` followed by LF):
  omitting the line would make 'no waivers' and 'field absent' the same bytes."
  A spec that states the failure mode it is closing is a spec you cannot get
  this wrong from.
* **Collection framing** — join with `,`, no brackets, no spaces. Explicit.
* **Set normalization and its ORDER** — "collapse duplicates, then sort
  ASCENDING as byte strings, then join with `,`", plus "Duplicates COLLAPSE
  rather than being rejected". Explicit, including which step comes first (they
  commute, but the spec does not rely on the reader noticing that).
* **Which fields are sets** — "`waivers` is the only set-valued field in this
  description", with the terminology paragraph warning against generalizing to
  sequences. Nothing to infer.
* **Hash representation** — "`SHA-256` over those bytes, rendered lowercase
  hex". Explicit, including case.
* **String encoding** — "UTF-8 throughout". Explicit.

What I had to INFER (each is a place a second implementation could disagree
without contradicting §11):

### (a) Integer formatting is `<decimal>` and nothing else — width, sign, and leading zeros are unstated

§11.2 writes `cases=<decimal>` / `fuel=<decimal>`. It does not say bare, does not
forbid a leading `+`, does not forbid leading zeros, does not give a width, and
does not bound the value. The vectors show `60`, `600`, `500000` — all of which
are equally consistent with a fixed-width or zero-padded rule that simply has no
witness (no vector has a value where padding would be visible, e.g. a
single-digit `cases`). **Inferred**: shortest bare decimal, no sign, no leading
zeros, no separators — modelled as `u64`, which makes every alternative
unrepresentable rather than merely unwritten. A vector with `cases=7` would pin
the no-padding rule; a vector with a very large `fuel` would pin the width.
Relatedly, §11 nowhere bounds these fields, so whether a description with
`fuel` ≥ 2^64 is representable is a kernel-local decision. **UNTESTED.**

### (b) The hex fields' TYPE is unstated, so hex CASE has no canonicalization rule — and that contradicts "canonical by definition"

§11.2 writes `artifact=<64 lowercase hex>` and §11.1 says waivers are "keyed by
mutant hash". Both are constraints on what a well-formed value LOOKS LIKE. What
§11 never says is whether `artifact` is a *hash* (which the encoder renders in
lowercase hex, making case unrepresentable) or a *string that must already be
lowercase hex* (which the encoder emits verbatim). The difference is invisible
in the vectors because every vector is already lowercase — but it is a real
canonicality hole: if `ABAB…` and `abab…` denote the same object, then they are
"semantically identical descriptions" and §11.2's canonicality claim REQUIRES
the encoder to fold them to one byte string. If they do not denote the same
object, §11 should say the field is a byte string compared literally.

**Inferred**: fields stay `String` and the encoder emits them verbatim; the
shape check lives in a separate `validate()` that is deliberately OFF the
encoding path (see (c)). I did NOT add case folding, because inventing a
normalization §11 does not mention is exactly the "explaining what the first
implementation intended" failure mode. **This is the one place I would amend
§11**: state that `artifact` and each waiver ARE hashes, and that the encoder
renders them lowercase — or state that they are literal strings and that a
non-lowercase description is a DIFFERENT description with a different digest.
Either is fine; silence is not, because the two produce different digests for
the same intent. **UNTESTED — no vector can distinguish them.**

### (c) Whether duplicate comparison happens before or after decoding — determined only by accident

§11.2 says sort "ASCENDING as byte strings", which pins the SORT key to the
textual form. It says nothing about the DEDUP key. **Inferred**: dedup on the
same textual bytes as the sort. This happens to be unobservable: for well-formed
64-lowercase-hex values, textual dedup and hex-decoded dedup agree exactly, and
byte-string order over lowercase hex coincides with numeric order over the
decoded 32 bytes — so a kernel that decoded first would still reproduce all
seven vectors. It becomes observable the moment (b) is resolved in the "mixed
case is possible" direction: `AB…` and `ab…` are two distinct byte strings but
one hash. So (b) and (c) are the same defect seen from two sides, and fixing (b)
fixes both.

### (d) The framing rationale addresses `=` but not the LINE TERMINATOR — the actual injection vector

§11.2 justifies the design: "no field value can be confused with a separator,
and a value containing `=` cannot shift the parse." The `=` claim is true and
the first-`=` split makes it so. But `kernel`, `engine` and `waiver-policy` are
free-form UTF-8 with **no escaping rule and no charset restriction**, so a
`kernel` value of `oath-kernel/0.7\nengine=mutants-9` encodes to bytes
INDISTINGUISHABLE from a genuine description with a different engine. That is a
real collision between two semantically different descriptions — the exact
failure §11.2's framing paragraph claims to have closed, missed because the
paragraph reasons about `=` (harmless) instead of LF (fatal). §11 owes one of:
forbid LF/CR in these values, specify an escape, or state that these values are
registry-controlled and never attacker-supplied. **Inferred**: `validate()`
rejects LF and CR in the three free-form fields; `campaign_encode` does not,
because §11 gives it the total signature `CampaignDescription -> bytes` with no
error case, and adding a rejection path a second kernel does not have would be
its own divergence. **UNTESTED.**

### (e) `campaignEncode` is named in the task and in §11's preamble, but §11's stated obligation is only `campaignHash`

§11's "The obligation on a kernel is a pure function" block lists only
`campaignHash : CampaignDescription → Hash`, while §11.2 then leans entirely on
`campaignEncode` being a separately-meaningful function ("the digest is simply
`SHA-256(campaignEncode(d))`"). A kernel reading the obligation block alone
could reasonably expose only the hash, which would make the encoding — the
byte-significant part, and the part the fixtures actually pin — unobservable
from outside and unavailable to an auditor reconstructing a description. Minor,
but the obligation block should name BOTH functions, since §11.4 requires
reproducing encodings and not just digests.

### (f) The fixture file's own format is not specified

`fixtures/campaign/vectors.txt` is described only as pinning "description →
digest pairs". Its actual shape — `#` comment line, blank-line-separated blocks,
each block being the canonical encoding followed by a `digest=` line that is NOT
part of the encoding — has to be reverse-engineered, and the `digest=` line is
syntactically indistinguishable from a real field line. It happens to be
unambiguous because `digest` is not one of the seven §11.2 keys, but a reader
could plausibly have taken the digest to be an eighth field covered by the hash.
Worth one sentence in §11.4. (This bit me not at all, but only because §11.2's
field list is closed.)

### What the vectors do and do not carry

Present and doing work: the empty-waivers line, one and two members, both
recording orders of the two-member set (identical bytes, which is the
order-independence claim), a repeat collapsing to the single-member encoding, a
member swap, and a cases-only change. That is exactly the §11.4 list. Not
covered by any vector, and each corresponding to an inference above: hex case,
integer padding, a value containing `=`, a value containing LF, a single-digit
integer, and three-or-more-member sorting where the sort is not already
order-preserving. My tests add the last one (three members in three orders) and
the `=`/LF cases at the kernel level, but they are kernel tests, not
cross-kernel fixtures, so they gate nothing in the other implementation.

### The change

`campaign.rs` (new, ~200 lines + tests): `CampaignDescription`, `campaign_encode`
(all normalization), `campaign_hash` (a one-line wrapper over
`sha256_hex(&campaign_encode(d))`), `campaign_hash_bytes`, and an off-path
`validate()`. No new dependencies; pure computation, so the wasm surface is
unchanged. `lib.rs` registers the module. Nothing else in the kernel was
touched — campaign identity does not intersect object identity, the gate, eval,
or the prover, and conformance checks 1-6 are unaffected (verified: oracle-mode
conformance PASSes unchanged, 183 hashes / 182 canonical / 164 verify / 407
scripts).

Tests are at the ENCODING level, not only the digest, per §11.4: order
independence over a three-member set in three orders, duplicate collapse
(including interleaved repeats), member sensitivity (swap AND growth), the
empty-value case (with an explicit check that `waivers=` and an omitted line
differ), the framing shape (8 lines, key order, no CRLF, no trailing blank), a
per-field identity-bearing check that every one of the seven fields moves the
digest, bare-decimal integer rendering, and a check that `campaign_hash` equals
a hand-computed SHA-256 of the fixture's own encoding bytes — which is the
"thin wrapper" property stated as a test rather than as a comment.

## 86. Source encoding was unspecified, and the two kernels already disagreed — the reference substituted U+FFFD INTO THE HASH (#133, §1.4)

Found from the Go side while implementing #133's boundary rule, not by a blind
round — which is why it is worth recording here: this is the first entry where
the REFERENCE was the divergent kernel and `oathrs` was already right.

`docs/SPEC.md` §1.4 said nothing about the encoding of source text. Both kernels
therefore inherited their host's default, and the hosts differ:

```
(defn bad [] [(x Int)] Str "A\xffB")      <- a bare 0xFF, no valid UTF-8 sequence

go     ✓ bad  #af78b48ff413  tested (200 cases per property) · total
rust   error: stream did not contain valid UTF-8
```

Rust's reader is typed to UTF-8, so `oathrs` refused the file without anyone
deciding it should. Go's `[]rune(s)` conversion substitutes U+FFFD per malformed
byte, so the reference ACCEPTED the file and elaborated the literal to
`(SCons 65 (SCons 65533 (SCons 66 SNil)))`.

**The substitution reached identity.** That codepoint is in the canonical
encoding, so it is in the hash, so four sources differing only in which
malformed octet they carry content-addressed to one object:

```
0xff -> af78b48ff413    0xc0 -> af78b48ff413
0xfe -> af78b48ff413    0x80 -> af78b48ff413
```

Non-injective, at the one layer that must be injective, with names, journal
entries and signatures all referencing that hash and publication permanent.

### Why nothing caught it

Not a gap in the checks so much as a gap in the CORPUS the checks quantify over.
Every `examples/*.oath` and `apps/*/*.oath` file is valid UTF-8, so the two
readers never met an input on which they disagree. Conformance compared 210
hashes and 191 verify transcripts and all of them matched — correctly. The
divergence lived entirely outside the population being sampled, which is the
familiar failure of deriving a witness's universe from the implementation
(here, from the corpus) rather than from the claim.

### The change

§1.4 now REQUIRES source text to be valid UTF-8 and requires an elaborator to
refuse anything else; §3 states the general rule this is one instance of, naming
ADMIT and PACK as the two transformations that carry `Str`'s meaning across a
boundary. The Go kernel validates in `lex`, the single entry to the parser, so
`put`, `eval`, the `--json` paths and MCP all inherit it rather than each call
site being patched.

`oathrs` needs NO change — it already had this behaviour. What it lacked was a
specification saying so, and a fixture proving the agreement is intentional
rather than coincidental: `gate/reject/malformed_utf8_source.oath` is now the
8th reject vector, so both kernels are pinned to refuse, and a future kernel
that quietly substitutes fails the gate instead of publishing a merged artifact.

## SPEC §7.4 — bridge obligations: eight underdeterminations, zero byte divergence

The blind round for §7.4 (#68's NARROW milestone) is the first where the Rust
kernel reproduced the reference bytes EXACTLY on the first attempt — all three
obligation scripts and the manifest, byte-identical, derived from the
specification with `oath/`, `codebase/`, `docs/experiments/` and `scripts/`
absent from the dispatch root and no expected-output fixture supplied.

**That agreement is the weaker half of the result.** The subject also reported
eight places where §7.4 did not determine an implementation, and it got the bytes
right while explicitly recording that two of them were GUESSES that would have
moved a published digest had they gone the other way. A round that had only
compared bytes would have called this a clean pass and left all eight in place.

The two that were coin-flips, both now settled in §7.4:

- **Does `measure-decreases` carry the §7.4.1 core?** §7.4.2 said the round-trip
  pair was "each appended to the §7.4.1 core"; §7.4.3 said only "its own
  obligation", which reads as a bare subgoal. The core is semantically dead
  weight there — that script mentions neither bridge function — so the reading
  was genuinely open. §7.4.1's "Every bridge obligation begins with this
  preamble" pointed the other way and the subject followed it. Now stated in both
  places.
- **Is the final `(check-sat)` LF-terminated?** §7.4.1 pinned "one LF after each
  line" for its OWN block only; the subgoal blocks said nothing. Applying the
  rule uniformly was a guess. All three digests change if it goes the other way.

The other six, all repaired: the manifest header mixed placeholder and literal
notation (`<TAB>` substituted, `sha256(script)` literal, nothing distinguishing
them); "each terminated by LF" did not visibly cover the header; `roundtrip2`
named the second of a pair whose first appeared nowhere in the document; the
manifest was SHOULD while the integration treated it as required; no rlimit was
stated for actually running an obligation, which §7.2 makes part of an outcome's
identity; and the hex width was never given.

**None of the repairs changed a byte** — both kernels already agreed on every
question the prose left open, which is exactly why the prose could stay wrong
indefinitely. The gate `check-bridge-bytes.py --kernel go|rust` now holds each
kernel to the SPEC separately rather than to the other, so a future divergence
names the side that moved.

One EXPORT-SURFACE finding, unrelated to the section: `cargo test` cannot compile
in the §7.4 dispatch root, because `campaign.rs` does `include_str!` on
`fixtures/campaign/vectors.txt` and the §7.4 surface ships no `fixtures/`. The
subject verified its tests in a scratch copy instead. A blind subject that cannot
run the existing suite is a weaker subject than one that can; the surface should
carry that fixture.

## 87. Sharded verification (#98, §7.5) — IMPLEMENTED as an OPTIONAL capability; the semantics are well pinned, but four operational points are choices §7.5 does not force

§7.5 is unusually precise about the SOUNDNESS core — seed from S, one application
of F, carry-forward-on-abort, the loud `union == S` self-check — and those needed
no guessing. What it leaves open is operational, and each was resolved toward the
reading that keeps `n = 1` exactly equal to the unsharded seeded verifier.

1. **The falsified set is recomputed globally, not carried in S.** §7.5 says
   "only proof EXECUTION is partitioned" and is silent on §7.3 falsification. A
   falsified definition is never proved (§7.3), and the from-empty driver skips
   it; the seeded verifier must skip it too or `n = 1` would diverge from the
   unsharded seeded run. Choice: run the tester once, globally (like the plain
   `prove` path), and skip falsified definitions in every shard. **UNTESTED** by
   any fixture — no corpus member carries both a falsified property and a shard
   split that would expose a disagreement.

2. **`first_64_bits` = the first 16 HEX characters of the stored hash.** The O1
   identity hash is 32 raw bytes (§1); this kernel stores it as 64 lowercase hex
   chars, so its leading 8 bytes big-endian are `u64::from_str_radix(&hash[..16],
   16)`. A kernel holding the hash as raw bytes would read the same 8 bytes big-
   endian — same value — but the hex-string route is a representation choice a
   second kernel must match at the VALUE level, not the byte-layout level.
   *Settled by construction* (agreement of `shard_of` across n in the unit tests,
   and a real-corpus partition that covers every definition exactly once).

3. **The seed identity's serialization is not pinned, only its VISIBILITY is.**
   §7.5 requires "the seed S's identity … visible, so two runs cannot claim the
   same verification from different seeds," but does not fix how to hash S.
   Choice: `sha256_hex` of the canonically-sorted proven set emitted as
   `hash\tpi\n` lines. This satisfies the two stated requirements (a function of
   S; changes when S changes) but is NOT cross-kernel identical — a second kernel
   free to choose its own serialization would print a different identity for the
   same S. **UNTESTED** cross-kernel; §10 does not pin it, so this is read as a
   local campaign-identity value rather than a conformance byte.

4. **The union self-check has two entry points, and the parallel one needed a
   WIRE FORMAT the spec does not pin.** §7.5 mandates that the union of the
   shards' verdicts be compared to S and fail loudly on mismatch, but not the
   mechanism, and #98's point is PARALLEL throughput — shards as independent
   jobs. So a shard emission must round-trip: `--shard i/n` writes the
   `oath-sharded-verification/v1` format on stdout — a `#` banner stating
   CONTRIBUTION ONLY (a single shard is not verified until merged), a
   `shard\ti\tn` line, a `campaign\t<identity>` line, then one
   `def_hash\tprop_index\tverdict[\treason]` line per attempted property, keyed by
   HASH (validated as a 64-char lowercase-hex O1 hash on parse) and sorted.
   `--merge-shards n --shard-in <file>…` reads the emissions, reconstructs each
   `ShardOutcome`, and runs the same `merge_and_check`; `--verify-shards n` is the
   single-process equivalent (serial, no throughput). The format's exact bytes are
   an implementation choice §10 does not pin: a second kernel is free to choose
   another, since §7.5 requires the union be checked, not that the interchange be
   cross-kernel identical.

   The admission gate binds the FULL determinism context, not just S. §7.2/§10.5
   make a proof outcome — hence `F(S)` — a function of (S, the author hints, the
   solver version, the effective rlimit), so the `campaign` id is a hash over all
   four (not the seed hash alone, which cannot see the other three). `--merge-
   shards` recomputes its OWN campaign id and REJECTS any emission whose id or
   declared `n` differs, and requires EXACTLY ONE emission per shard index
   (`{0,…,n-1}`, no missing/duplicate/out-of-range — an omitted shard that owns no
   property-bearing def would otherwise slip past the partition check). So a set
   of green `--shard` jobs run under different hints, a different z3, a different
   rlimit, or a different partition cannot be assembled into an unsound hybrid no
   single application of `F` produced.

## 88. Signed publication (#87, §8.6) — IMPLEMENTED against all 32 vectors; ONE OUTRIGHT CONTRADICTION, and three byte-level forks nothing witnesses

Blind round against `4f54cdc`: §8.6 implemented in Rust from `docs/SPEC.md` and
`fixtures/envelope/vectors.jsonl` alone, with `oath/` absent from the dispatch
tree rather than merely forbidden. Four new modules; Ed25519 and base64 written
by hand (no crate was reachable offline). All 32 fixture records pass.

**The strongest single result, and why it is worth more than the vector count.**
The fixture's `seed_b64` reproduces the recorded public key AND the recorded
signature over the recorded octets, byte for byte. §8.6.4a makes signing
deterministic, so that one assertion exercises field arithmetic, scalar
reduction, hash ordering and envelope encoding together, against values this
kernel did not produce. RFC 8032 §7.1 TEST 1 passes as independent corroboration
of the curve code.

### 88.1 §8.6.2 and §8.6.4 require opposite things — NOT an ambiguity, a contradiction

§8.6.2: *"An entry has applied a transition if and only if its `name_transition`
member is `applied`"*, and the legacy fold *"MUST NOT be extended to entries
that carry the member"*.

§8.6.4 ENV-VERIFY-DERIVED-TRANSITION: a verifier *"MUST DERIVE the transition
from the journal history preceding the entry (§8.6.2), and MUST NOT take it from
the entry's `name_transition` member"*.

For an entry carrying the member, §8.6.2 says read it and do not fold; §8.6.4
says fold and do not read it. §8.6.4 even cites §8.6.2 as the source of a
derivation §8.6.2 restricts to legacy entries. Both cannot be obeyed.

The subject chose §8.6.4, **inferred** from the fact that only §8.6.4 attaches a
threat model (a store labels a transition `unchanged`, attaches a genuine
signature over an unrelated envelope, and clause 5 never runs). That matches the
reference kernel, whose `deriveTransition` is documented as authoritative with
the stored member cross-checked against it — but the subject could not know
that, and a reader who picked the other side would be equally justified by the
text. This is the round's headline defect and the repair is §8.6.2's.

### 88.2 Three byte-level forks with no fixture anywhere

Each determines `chain`, entry signatures and entry digests, so two kernels
disagreeing reject each other's journals wholesale — the exact failure §8.2.1
opens by describing. All three were resolved by **guess or convention**:

- **§8.2.1 — the case of the hex digits in `\u00XX`.** Never stated. Chose
  lowercase.
- **§8 — is the chain `anchor` hex TEXT or raw BYTES?** `chain` is defined as a
  rendered lowercase-hex value, so "the chain of the most recent entry" admits
  both readings. Chose the text.
- **§8 — what "the entire byte prefix before this entry" includes.** Chose
  including the preceding entries' LF separators, from the word "entire", noting
  the tension with §8.2.1's "the record separator is NOT part of entry
  identity".

### 88.3 §8's member list has drifted from §8.2.1's, and it fails OPEN

§8 enumerates the entry's members and says *"This list names the members;
§8.2.1 fixes their bytes"* — but omits `parent_rev` and `applied_via`, both of
which §8.2.1 orders and §8.6.3 defines normatively. A reader building the entry
type from §8 alone silently drops `parent_rev`, which skips ENV-VERIFY-REVISION
— the only check that catches ABA replay — **while every vector still passes**.

Two sources for one fact, drifted twice: `parent_rev` before this round, and
`applied_via` in the commit that added it (1641a5e) three commits earlier.

### 88.4 §8.6.4a leaves two Ed25519 conditions undefined

- *"Canonical point encodings"* is used and never defined. Chose RFC 8032
  §5.1.3 — `y` as a 255-bit little-endian integer must be `< p`, the encoding
  must name a point, `x = 0` with the sign bit set is refused. A kernel reading
  "canonical" as merely "decodes to a point" accepts `y >= p` and diverges.
  **Inferred from RFC 8032**, which §8.6.4a cites for the verification equation
  but not for this.
- SIG-SMALL-ORDER constrains `A` and says nothing about `R`, so **no order
  condition is imposed on `R`**. Reported as the text as written, not as a
  judgement that it is harmless.

### 88.5 §8.5's `put`-kind entry cannot advance a revision under §8.6.2

§8.6.2 restricts applying entries to `kind` ∈ {`data`, `func`, absent}. §8.5
describes a verification worker repointing a name by journaling *"a `put`-kind
entry with `prev`"* — a kind that applies nothing, so a genuine repoint would
never advance the revision. Followed §8.6.2, which owns the rule. No fixture
reaches it.

### 88.6 Two clauses that cannot be witnessed, measured rather than argued

The subject applied §10.1's own delete-a-rule method to its own work. Six of
~25 rules were deletable with the suite green; four were exactly the clauses
§10.1 already lists as unwitnessed. Two are structural:

- **ENV-VERIFY-SIGNATURE's *"not over a re-encoding of the parsed envelope"* is
  unfalsifiable here.** Mutating the verifier to sign over `encode()` of the
  parse survives every test — it must, because ENV-REENCODE makes the two
  byte-identical for any envelope that parses. The clause is a safety margin for
  a NON-strict parser and cannot be witnessed by a strict one.
- **ENV-REENCODE is currently redundant.** Deleting it alone changes no verdict;
  deleting ENV-REV-CANONICAL's leading-zero clause alone changes no verdict;
  deleting both lets `parent_rev=01` through. `encode` is a function of the
  parsed fields and every field rule admits one text per value, so the parse is
  already injective. Kept anyway — a later field with real spelling freedom
  makes the redundancy vanish with nothing announcing it.

### 88.7 The fixture's journal line is not a valid journal under §8.2

`vectors.jsonl`'s journal record carries `"seq":0`, while §8.2 fixes `seq` as one
plus the number of existing records and §8 requires rejecting a gap. It is
evidently a template for the §8.6.4 obligations rather than a store's log — but
a blind implementation that wires it into a whole-journal verifier fails *because
it is correct*. The subject routed the fixture through the per-entry obligation
path instead.

### 88.8 Smaller underdeterminations

- **Empty `license=`** is neither admitted nor refused: §8.6.1 gives
  `SPDX | -` and says the field is deliberately not validated. Accepted it, since
  refusing would be the validation the section forbids. **Inferred.**
- **How many licence states a `/1` envelope needs.** §8.6.1 requires reporting
  the no-assertion state *"rather than as an empty field"* and distinguishes
  "the format had no licence line" from "the publisher chose to say nothing",
  without saying whether that is two states or three. Chose three. Requirement
  derived, shape inferred.
- **ENV-STORE-PRINCIPAL** says only to verify the signing key is the
  authenticated principal. Also required the envelope's `author` to equal it,
  reading §8.6.4 clause 3 forward — admitting a publication that would fail
  journal verification on landing is not defensible. No vector distinguishes the
  readings.
- **Reject record 14** is labelled *"wrong format version"* but carries an
  `oath-publish/2` tag with six fields, so the reachable rule under the current
  §8.6.1 is ENV-FIELD-COUNT, not ENV-TAG. A leftover from the era §8.6.1's own
  note describes. The fixture test therefore asserts REFUSAL only: §8.6.1 states
  its rules as a conjunction with no precedence, so which rule fires first is not
  fixed by the specification and is not a portable claim.

### What the round did not cover

No CLI surface (nothing in the dispatch root wires one and §8.6 requires none);
§8.7 is out of scope, so `recipient_sig` is carried as an opaque member in the
normative position and nothing interprets it; the Ed25519 is not constant-time
and says so at the site — everything §8.6 verifies is public data.

## 89. A falsified definition retains no proofs (#215, §5 line 762 / §7.3) — NOT a blind-round finding: both kernels AGREE and the SPEC SENTENCE is the outlier

Every other entry here records a place the specification let two kernels diverge.
This one records the opposite shape, which is why it is worth an entry at all: the
two kernels agree byte for byte, every conformance check is green, and the
normative sentence says something neither of them does. No cross-kernel gate can
see it, by construction.

§5 states retention at PROPERTY granularity — *"Only a `falsified` property
removes a proof, because a refutation and a proof of the same property cannot
both stand."* Three sites enforce it at DEFINITION granularity:
`oath/verify.go:159` strips `ProvenProps` for any falsified definition,
`oath/prove_worker.go:675` skips the definition, and `oathrs/src/prove.rs:4493`
never attempts it.

**The Rust kernel's citation is the interesting half.** Its comment reads
`// never proved (§7.3: upgrade requires tested)` — but §7.3 conditions the LEVEL
PROMOTION on a prior level of `tested`; its first sentence, *"`prove` updates
`Guarantee.proven` ... and `Meta.proven_props` with their indices"*, is
unconditional. The blind subject read a promotion condition as an attempt
condition, and arrived at the reference kernel's behaviour through a rule that
does not say it. Two independent kernels reaching one behaviour is normally the
strongest evidence this project has; here it is two readings of two different
sentences, agreeing by coincidence of outcome.

**And the Go kernel already disagrees with itself on scope.** `prove.go:2899`
excludes a falsified property from the latent-lemma set *per index*, documented as
deliberately not over-excluding "an unproven sibling that merely SHARES a name
with a falsified one". Both granularities are live in one file; the
definition-scoped one wins at retention.

**Measured, not argued.** `bad-reverse` is the identity function with two
properties: `involution` (index 0, TRUE of the identity) and
`antidistributes-over-append` (index 1, false, and the sole owner of the
counterexample). `oath prove bad-reverse` under the pinned z3 4.16.0 writes
`"proven_props": [0]`; `verifyDef` then clears it, and the Rust kernel derives
`[]`. So the ledger records that property unproven **by design, not by
omission** — and `apiProve` has no falsified guard, so the single-def path banks
a verdict the worker and the Rust kernel would never produce. The store change was
reverted; the honest reading is that the current rule makes a true,
machine-checkable property unprovable in principle rather than merely unproven.

§5 carries the precedent against that three paragraphs earlier ("AN `asserted`
LEVEL REACHED THROUGH INDETERMINACY IS PROVABLE"): excluding a definition on the
strength of one property's non-`tested` status "would make definitions whose
properties are unevaluable — the very ones most in need of a proof — unprovable
in principle". Substitute `falsified` for `indeterminate` and the argument
transfers unchanged.

The disposition — whether §5's sentence narrows to definition scope or the kernels
widen to property scope, and what each costs — is on #215. Not restated here: it
is the part that moves.

---

## §6.2 confinement: three divergences, all closed by a blind repair round

The last three standing confinement divergences were closed in one round
(`docs/experiments/blind-confinement-62-repair.md`). Recorded here for the
N-version property rather than for the fix: what each divergence COST the
project is that it was invisible to the gate every push runs.

    divergence                  reference   oathrs (before)   corpus witness
    -----------------------------------------------------------------------
    value-typed field projected  confined    escapes           gh-webhook
    bare, and the type-variable
    field case with it
    analysed (spine) arity vs    confined    escapes           NONE
    declared parameter list
    COMPLETENESS of a call that  escapes     confined          NONE
    hands over the capability

**Only the first had a corpus witness, and check 5 — which compares the
analyses — runs in FULL mode only.** So the one divergence the fixtures could
see was invisible to the push gate, and the other two were invisible to
everything. Two of the three are also the UNSOUND direction: the pre-repair
kernel branded `confined` a body that retains the capability past the call.

**The declared-arity reading was not well defined, which is stronger than
saying it disagreed with §6.2.** One object, hash `41dbe899d561`, bound under
two aliases in a single source file — `[(c R)] (-> Int Int)` returning a closure
and `[(c R) (y Int)] Int`:

    aliases declared 1-param first:   ['confined', '']
    aliases declared 2-param first:   ['escapes']

Same bytes, different values, different vector LENGTHS, decided by source order.
§8.1 puts verdict fields under the HASH and naming fields under the ALIAS, and
`param_names` is an alias field; reading arity from it made the verdict a fact
about the file instead of about the object. The reference answers `confined` in
both orders; the repaired kernel now does too.

**Was filed as latent, turned out not to be.** §6.1's termination analysis took
`n` from the same alias field. That was recorded here as a divergence in code
with no verdict known to diverge, on the evidence of one constructed definition
where both kernels answered `unknown`. The next section is what a second look
found.

## The arity basis reached §6.1 AND §7.2, and a proof outcome moved

Same root cause as the §6.2 entry above, measured rather than inferred, and
larger than it was filed as. The reference kernel takes the spine in all ten of
its sites that need an arity and reads `ParamNames` only to pick display names.
`oathrs` read `param_names.len()` in ten sites: one in `analyze.rs` (§6.1
termination and §6.1.1 measure) and NINE in `prove.rs` (§7.2 proof search).

**Termination.** One object `b42e5c67c50b`, two aliases, descent at surface
position 1:

    2-param alias first:   reference structural   oathrs structural
    1-param alias first:   reference structural   oathrs unknown

**A proof outcome.** `prove.rs`'s `register_fun` built the SMT `declare-fun`
SIGNATURE from that arity and `build_axiom` stripped lams by it, so a wrong
arity emitted a different script rather than mis-indexing one. Object
`8883a31d9a0f`, one true property:

    curried alias first:   reference PROVEN 1/1   oathrs 1/1 +
    plain alias first:     reference PROVEN 1/1   oathrs 0/1 -

No error, no timeout, converged after round 0. §10.5 requires proof outcomes to
match; on that input they did not.

**Why no gate saw either.** Of 366 stored function objects carrying both a
confinement vector and a declared list, ZERO have lengths that differ (248
live-name-reachable, also zero). No corpus definition's body is a closure, so
the fixtures are green against a kernel using either basis and cannot disclose
which is right. Both witnesses above are constructed, held back from the repair
subject, and scored against reference verdicts measured beforehand.

**The spec was wrong too, which is why this is not only a kernel entry.** §6.1
never said `n` was the spine length, the rule was stated only inside §6.2 —
under a heading about a different analysis — and §7.2 pushed the other way by
taking `dParams` as "the function's arity" with nothing tying it to the spine.
SPEC §6 now carries the definition once and §6.1, §6.1.1, §6.2 and §7.2 all
derive from it.

**The repair made the basis EXCLUSIVE rather than correct at ten call sites.**
`FuncInfo::param_names` is deleted; arity comes from `Store::analysed_arity(hash)`
derived from the hashed body. A later site cannot take the wrong basis because
the field it would have to read does not exist.

Verified: 14/14 held-back termination cases agree with the reference in BOTH
source orders (pre-repair, 6 names across 3 objects diverged, every one of them
order-dependent); the proof witness is 1/1 in both orders; 278/278 corpus
analyses agree with the committed fixtures on termination and confinement;
conformance checks 1-4 and 9 pass and the 618 direct-attempt scripts stay
byte-identical. Mutating the single arity authority to under-count by one fails
both new test modules, §6.2's completeness test and eight other prove tests,
and drops the held-back set from 14/14 to 4/14; restoring returns every one.

**That entry's "still open" successor is now closed — see below.**

## §7.1 named no one of an object's names, and the two kernels picked differently

`#219`. The family above, one layer out: #218 was a VERDICT keyed on a per-alias
field; this was the SCRIPT BYTES. §7.1 derived data sort names, constructor
names and declared function symbols from "the sanitized metadata definition
name", and a name is per-OBJECT metadata that one object may carry several of —
so the phrase denoted no single string and each kernel resolved it its own way.

WITNESSED on the committed corpus, not argued: reordering two source files moved
33 of the 618 direct-attempt script hashes across 7 names, with no definition,
hash or verdict changing. `#219` as filed claimed the corpus contained no
two-alias object and that a constructed probe could not reach the `scripts`
subcommand without a ledger entry. Both were wrong. Measuring corrected them.

**The two kernels disagreed with each other AND one disagreed with the spec.**
`oath` took function symbols from `NameOf` (the lexicographically least live
name) and data sorts from the top-level metadata (last put wins) — two bases in
one script, and neither is what §7.1 said. `oathrs` took both from the alias its
by-hash index happened to hold. For one recursive object bound under two names
they emit different bytes in the ALPHABETICAL feed order, which is the order
`ls examples/*.oath` gives conformance:

| feed order | `oath` before | `oathrs` before | both, after |
|---|---|---|---|
| alphabetical | `44755a68` | `33b8cbbd` | `44755a68` |
| reversed | `44755a68` | `44755a68` | `44755a68` |

**§10's byte oracle was green over this by accident.** The corpus has exactly two
objects bound under two names. `Interval`/`Run` is a data object and reaches 33
scripts. `rot`/`rot-f` is a function object and reaches NONE, because `rot` is
non-recursive and §7.2 inlines it, so no `fn_` symbol is ever emitted for it. No
committed definition is a recursive object under two names, so the half of §7.1
where the kernels actually disagreed had no witness at all.

**The repair names the quantity and gives it one owner.** SPEC §7.1 now defines
THE NAMING ALIAS — the lexicographically least name currently bound to the hash,
compared bytewise before sanitization, falling back to the object's own stored
name when no name is bound. `Store.NamingAlias` (Go) and
`Store::naming_alias_data` / `naming_alias_func` (Rust) return the name AND that
alias's record TOGETHER: resolving a sort name from one alias and its
constructor names from another emits a declaration no alias describes, which is
the mixed basis in new clothes. Note the §6.1 repair's move — delete the field —
is NOT available here, because §7.1's fallback clause requires the by-hash record
to stay reachable.

**What it deliberately does NOT buy, stated in §7.1 rather than left to a
reader.** Script bytes are a function of the live NAME SET, not of the hash.
Binding an earlier-sorting alias still moves them while every verdict is
unchanged, so a script hash is never evidence of identity.

Verified: `oathrs` reproduces all 618 script hashes byte-identically in BOTH
corpus orders; 184 Rust tests pass; conformance checks 1-4 and 9 pass with 249
transcripts byte-identical; three Go regression tests each assert two
publication orders agree and all three fail under a last-wins mutation, the
function one reporting `got fn_cd_b and fn_cd_a`. Outcome invariance was
MEASURED rather than inferred from alpha-equivalence, because solver heuristics
are not formally renaming-invariant: regenerating the whole fixture tree changed
zero of 249 verdict entries, and both variants of two proven affected properties
return `unsat`.

**Still open, noted by the round and not fixed:** §3.2's printed constructor
name (`value.rs`) reads the by-hash record, so it remains publication-order
dependent — §3.2 defines no naming alias and no committed transcript
distinguishes the readings. And §7.5's campaign identity enumerates the
determinism context of a proof outcome without the live name set, which §7.1 has
just added to what script bytes depend on.
