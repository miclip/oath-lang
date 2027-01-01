# Oath Kernel Specification

Version: `oath-kernel/0.7` · Status: normative, extracted from the Go
reference implementation (`oath/`).

This document defines what an Oath kernel **is**, independent of any
implementation. A conforming kernel MUST produce byte-identical definition
hashes, identical verdicts, identical counterexamples, and identical proof
outcomes on the same store. Where the Go implementation's behavior is an
accident of its host language, this spec promotes that behavior to normative
(and says so) — because the hash is identity, there is no such thing as an
innocent encoding difference.

## 1. Identity and canonical encoding

A definition's identity is `SHA-256(canonical-bytes)`, rendered as lowercase
hex. `canonical-bytes` is the "O1" binary encoding of the `Def` defined
below — the exact bytes the store persists in `objects/<hash>.bin`. Only
`Def` is ever hashed: names, guarantees, verdicts, and all other metadata
are outside identity (§9).

### 1.1 O1 primitives (normative)

O1 is a tag-length-value tree with no optional fields and no escaping.
Every field is always written; there is exactly one encoding per definition.

| primitive | encoding |
|---|---|
| `u8` | one byte |
| `u32` | 4 bytes, big-endian unsigned (counts, indices) |
| `i64` | 8 bytes, big-endian two's complement (used only for magnitudes, if ever) |
| `bigint` | `u8` sign (`0x00` ≥0, `0x01` <0) ++ `u32` magnitude byte-length ++ minimal big-endian magnitude bytes (no leading zeros; zero is sign `0x00`, length 0 — sign `0x01` with length 0 is a NEGATIVE ZERO and MUST be rejected) |
| `str` | `u32` byte-length ++ raw UTF-8 bytes (NO escaping of any kind) |
| `hash` | 32 raw bytes (the referenced definition's SHA-256) |
| `list<X>` | `u32` count ++ that many `X` |
| `bool byte` | `0x00` false / `0x01` true; any other value is malformed |

Canonical bytes begin with the 2-byte magic `0x4F 0x31` ("O1").

### 1.2 Tags and structure

`Ty` — one tag byte, then fields:

| tag | kind | fields |
|---|---|---|
| 0x01 | int | — |
| 0x02 | bool | — |
| 0x03 | *(reserved — was the `str` primitive type; strings are now the `Str` datatype)* |
| 0x04 | var | `u32` type-parameter POSITION — see §1.3, NOT a de Bruijn index |
| 0x05 | fun | Ty domain, Ty codomain |
| 0x06 | data | `hash`, `list<Ty>` args |
| 0x07 | rec | `list<Ty>` args |
| 0x08 | record | `u32` count, then per field: `str` name, Ty — names strictly ascending bytewise |
| 0x09 | rat | — |
| 0x0A | float | — |

`Term` — one tag byte, then fields:

| tag | kind | fields |
|---|---|---|
| 0x10 | var | `u32` de Bruijn index (0 = innermost) |
| 0x11 | int | `bigint` (arbitrary precision — `Int` is ℤ) |
| 0x12 | bool | bool byte |
| 0x13 | *(reserved — was the string-literal term; `"…"` now elaborates to an `Str` constructor chain)* |
| 0x14 | lam | Ty param, Term body |
| 0x15 | app | Term fn, Term arg |
| 0x16 | let | Ty, Term bound, Term body |
| 0x17 | if | Term, Term, Term |
| 0x18 | prim | `str` op, `list<Term>` args |
| 0x19 | ref | `hash`, `list<Ty>` tyargs |
| 0x1A | self | `list<Ty>` tyargs |
| 0x1B | ctor | `hash`, `u32` ctor index, `list<Ty>` tyargs, `list<Term>` args |
| 0x1C | match | `hash`, Term scrutinee, `list<Term>` arms (constructor order; arm *i* binds ctor *i*'s fields, first field outermost) |
| 0x1D | record | `u32` count, then per field: `str` name, Term — names strictly ascending |
| 0x1E | field | Term record, `str` field name |
| 0x1F | rat | `bigint` numerator ++ `bigint` denominator (reduced form: `gcd(|num|, den) = 1`, `den ≥ 1`) |
| 0x20 | float | 8 raw bytes: IEEE-754 binary64, big-endian, NaN canonicalized to `0x7FF8000000000000` |

`Def` — one tag byte after the magic:

| tag | kind | fields |
|---|---|---|
| 0x01 | data | `u32` tyvars, `u32` ctor count, then per ctor: `list<Ty>` fields |
| 0x02 | func | `u32` tyvars, Ty declared type, Term body, `u32` prop count, then per prop: `list<Ty>` binders, Term body |

Decoders MUST be strict: unknown tags, malformed bool bytes, record names
not strictly ascending, non-canonical integers (a leading-zero magnitude, or a
NEGATIVE ZERO — sign `0x01` with a zero-length magnitude, which would be a second
encoding of `0`), and trailing bytes are all rejected — so decode
followed by encode is the identity on valid objects, and no second encoding
of any definition exists.

(Kernels ≤0.6 hashed a canonical-JSON encoding; stores were migrated
wholesale by `oath migrate-encoding`, which rewrote embedded references
topologically and journaled every object's old→new mapping. The journal's
pre-migration entries retain v0 hashes.)

### 1.3 Canonicalization obligations

Producers (elaborators) MUST emit, and checkers MUST enforce:

- **TERM variables** (`Term` tag 0x10) are de Bruijn indices, 0 = innermost;
  binder names never appear in a `Def`. Alpha-equivalent programs are
  byte-identical.
- **TYPE variables** (`Ty` tag 0x04) are NOT de Bruijn indices. The index is the
  **0-based POSITION of the parameter in its declaring definition's parameter
  list, left to right.** For `(data Pair [a b] (Pair a b))`, `a` is 0 and `b` is
  1; for `(defn f [a b] …)`, the same. There is no shadowing to resolve: a
  definition's type parameters are one flat list, introduced once, and no type
  binder nests inside another.

  This is stated separately because the two conventions genuinely differ and the
  difference is invisible in the encoding — both are a `u32` under a tag named
  `var`. Blind round 10 could not determine it: the sentence above previously
  read "Variables are de Bruijn indices" without qualification, which is true of
  term variables and FALSE of type ones, and a subject implementing §14 had to
  choose. Under the other reading `(data Pair [a b] …)` numbers `b` as 0, which
  changes `Pair`'s hash and therefore the hash of every type built from it.

  Since identity IS the canonical encoding, an undefined numbering leaves every
  PARAMETERIZED datatype without a determined identity, and every type mentioning
  one inherits that. Sections that build on identity — the handler protocol's
  types among them — inherit this rule rather than restating it.
- Record fields (types and literals) sorted ascending by bytewise string
  comparison; duplicate names rejected.
- Match arms in constructor-declaration order, exhaustive, with the ADT
  hash recorded in the term.
- Primitive operators are the literal strings: `+ - * / % neg == < <= and
  or not fp-eq to-rat to-float floor hmac-sha256 bytes-eq-ct`. There are NO
  string primitives: strings are the ordinary `Str` datatype (§3), and every
  string operation is a definition. `fp-eq` is the IEEE-754 equality on `Float`, distinct from
  structural `==` (§3). `to-rat`, `to-float`, and `floor` are the numeric
  conversions (§2, §3), overloaded by source type.
- **Crypto over byte lists (normative, #78).** `hmac-sha256` and `bytes-eq-ct`
  are the only primitives whose arguments are an ADT rather than a scalar. Both
  take two `(List Int)` arguments — a BYTE list, one `Int` per byte in `0..255`.
  Byte strings are deliberately NOT `Str`: `Str` is a codepoint list (§3) that a
  kernel may represent as native text, and a signed payload is bytes which need
  not be valid UTF-8. Routing it through `Str` would corrupt any byte above
  `0x7F` inside the TYPE, where nothing downstream can recover it.
  - `hmac-sha256 key msg : (List Int)` — HMAC-SHA256 (RFC 2104 with SHA-256),
    returning the 32-byte digest as a byte list.
  - `bytes-eq-ct a b : Bool` — equality that MUST examine every byte regardless
    of where the operands first differ. Structural `==` on a byte list
    short-circuits and so leaks the position of the first difference; comparing
    a digest with `==` is a timing oracle, which is why this exists separately.
  Operands of DIFFERING LENGTH compare unequal — they are never an error. The
  corpus's fail-closed behaviour depends on this: malformed hex decodes to the
  empty list, which must simply not match a 32-byte digest.
  An element outside `0..255` is a RUNTIME ERROR in both operations. A kernel
  MUST NOT truncate or reduce modulo 256: a digest computed over silently
  altered input would verify against a message nobody sent, so the failure mode
  of being permissive here is accepting a forged payload.
  Note the pair is deliberately digest-plus-compare rather than a single
  `verify` predicate. A `verify` cannot be exercised on its ACCEPTING path by
  property testing, because the generator cannot forge a valid signature; with
  the digest exposed it can compute one, so both branches are testable.
  **Both are OUTSIDE THE PROVABLE FRAGMENT (§7).** They are the trusted boundary:
  modelling SHA-256 in SMT is not useful even where possible, and an
  axiomatization invented for the purpose would establish facts about the
  axiomatization rather than about the algorithm. A property whose goal reaches
  either operation is recorded `tested`, never `proven` — which is the honest
  guarantee level for a trusted primitive, and leaves the surrounding logic
  provable as usual.
- Rational (`rat`) terms are stored in reduced form: the denominator is
  positive (`≥ 1`) and coprime to the numerator (`gcd(|num|, den) = 1`); the
  sign lives on the numerator. `0` is `0/1`. Decoders MUST reject a `rat`
  whose denominator is `0` or `< 0`, or whose numerator and denominator share
  a common factor — so equal rationals have one identity.
- Float (`float`) terms are stored as the 8 IEEE-754 binary64 bytes with NaN
  canonicalized: every NaN (any payload, signaling or quiet) is the one
  pattern `0x7FF8000000000000`. Decoders MUST reject any other NaN bit pattern.
  `-0.0` and `+0.0` are distinct values (distinct bits, distinct identity), as
  are `±inf`. Producers canonicalize NaN at construction and after every
  operation — so a float value has exactly one encoding.

### 1.4 Surface syntax and elaboration

The surface syntax is not identity, but the examples corpus is a conformance
input. A conforming surface elaborator MUST therefore match these rules:

- **Source text MUST be valid UTF-8, and an elaborator MUST REFUSE input that
  is not.** This is an identity obligation rather than a convenience. A `"…"`
  literal elaborates to a codepoint chain (below), so any octet the reader
  turns into U+FFFD becomes a codepoint in the canonical encoding, and therefore
  in the HASH — and source files differing only in *which* malformed octet they
  carry then content-address to one definition. Decoding malformed input with a
  replacement character is the one substitution a content-addressed language
  cannot make: names, journal entries and signatures all reference that hash,
  and publication is permanent (§8). Refusal is the only disposition; there is
  no lossy-decoding mode.
- Whitespace is space, tab, carriage return, newline. `;` starts a comment
  through the next newline. Delimiters are `()`, `[]`, and `{}`.
- Atoms are integer literals, float literals, rational literals, string
  literals, or symbols. Lexing tries, in order: (1) a decimal integer
  (arbitrary precision, `big.Int` syntax — optional leading `-`, then digits)
  → `int`; (2) a **float** — a token ending in `f` whose prefix matches the
  PORTABLE decimal float grammar `[+-]?( D+ (. D*)? | . D+ )([eE][+-]?D+)?` or a
  case-insensitive `[+-]?(inf|infinity|nan)` (`0.1f`, `1f`, `3.14f`, `1e9f`,
  `-2.5f`) → `float`. Hex floats (`0x1p4`) and digit-separator underscores
  (`1_000`) are NOT accepted, even where a host `ParseFloat` would — so a second
  kernel with a plain decimal parser agrees byte-for-byte; (3) a
  **rational** (`big.Rat` syntax: a decimal like `3.14`/`0.1`, or a fraction
  `num/den`, optionally signed) → `rat`, reduced; (4) otherwise a symbol.
  Integer is tried first (so `3` is `int`, not `3/1`); the `f` suffix is tried
  before rational (so `0.1f` is `float`, `0.1` is `rat`); a bare symbol like
  `f` or `fold` has no numeric prefix and is unaffected.
- String literals are delimited by `"`. Supported escapes are `\n`, `\t`,
  `\"`, and `\\`; any other backslash escape is rejected. Newlines inside
  strings are accepted and count for later line numbers.
- Lists produce `list`, square brackets `brack`, and braces `brace`.
- Top-level forms are `(data Name [tyvars] ctor...)` and `(defn name [tyvars]
  [(param ty) ...] ret body prop...)`. An elaborator MAY also accept
  `(type Name ty)` — an OPTIONAL type-alias form; see the alias-sugar bullet below.
- Type syntax: `Int`, `Rat`, `Float`, `Bool`, `Str`, type variables, data
  names, `(Data arg ...)`, right-associated `(-> a b c)`, and record types
  `{field Ty ...}`.
  Record fields are sorted ascending by raw symbol bytes during elaboration;
  duplicate fields are rejected.
- Term syntax: ints, rationals, floats, strings, `true`, `false`, variables, `(fn [(x ty) ...]
  body)`, `(let (x ty expr) body)`, `(if c t e)`, `(match scrut ((Ctor x ...)
  body) ...)`, record literals `{field expr ...}`, field access `(. expr
  field)`, list literals `(list e0 e1 ...)`, primitives, and named application
  `(name [tyargs] arg ...)`. The `[tyargs]` group MAY be omitted and inferred
  (§2.1).
- LIST-LITERAL SUGAR: `(list e0 e1 … eₙ)` elaborates to
  `(Cons e0 (Cons e1 … (Cons eₙ (Nil))))` with the constructors' type arguments
  omitted (inferred, §2.1); `(list)` is `(Nil)`. `list` is a reserved head — the
  `Nil` and `Cons` constructors must be in scope. Because it desugars to the same
  constructor chain the author would write, identity is unchanged.
- STRING-LITERAL SUGAR: a `"…"` literal elaborates to the codepoint chain
  `(SCons c0 (SCons c1 … (SCons cₙ (SNil))))`, where each `cᵢ` is the Unicode
  scalar value (a decimal `Int`) of the literal's `i`-th codepoint in order;
  `""` is `(SNil)`. `Str` is an ordinary datatype (§3) and the `SNil`/`SCons`
  constructors must be in scope. There is no string-literal term and no string
  primitive — a literal is byte-identical to the constructor chain an author
  would write by hand.
- NESTED-CONSTRUCTOR-PATTERN SUGAR (OPTIONAL): in a match arm `((Ctor p0 p1 …)
  body)` a binder position `pᵢ` MAY itself be a nested constructor pattern
  `(Ctor' q0 q1 …)` instead of a plain name. It elaborates by binding `pᵢ` to a
  FRESH name `g` and wrapping the body in `(match g ((Ctor' q0 q1 …) body))`,
  recursively; nested positions are wrapped first-field-outermost, matching the
  hand-written two-step form. Because the fresh binder's name is not part of
  identity (§1.3) this produces the SAME `Def` as writing the two matches by
  hand, so identity is unchanged. `Ctor'` MUST be the sole constructor of its
  datatype: a single-arm inner match is exhaustive only for a product type, and
  a multi-constructor `Ctor'` would need every sibling arm merged under one outer
  arm (which this sugar does not do), so an elaborator that accepts nested
  patterns MUST refuse a multi-constructor nested pattern rather than emit a
  non-exhaustive inner match. This form is OPTIONAL — **no corpus definition
  uses it**, so it is not required for conformance; a conforming elaborator MAY
  reject nested patterns outright, and one that accepts them MUST use the
  identity-preserving desugaring above.
- TYPE-ALIAS SUGAR (OPTIONAL): a top-level `(type Name ty)` form binds `Name`, for the
  remainder of the elaboration batch, to the canonical elaboration of `ty`. Wherever a
  type is expected, `Name` then elaborates to a fresh copy of that type — so a definition
  written with the alias produces the SAME `Def` (and hash) as one spelling the type
  inline; identity is unchanged (a record type is its sorted fields, §1.3). An alias is
  batch-scoped elaboration sugar: it stores no object and appends no journal entry, and
  it therefore MUST NOT shadow anything that carries identity — a builtin (`Int`, `Rat`,
  `Float`, `Bool`), a stored data type, or an earlier alias in the same batch; an
  elaborator accepting aliases MUST reject such a redefinition. An alias MAY reference an
  earlier alias.
  A PARAMETRIC alias is written `(type Name [tyvars] ty)`: `ty` is elaborated with exactly
  those type variables in scope, and an application `(Name arg …)` (with as many arguments
  as the alias has parameters) elaborates by substituting each argument type for the
  corresponding variable in the body — again identically to the inline type. The ground
  form is the zero-parameter case; a `ty` mentioning a variable outside the alias's
  parameters is an unknown-type error, and using a parametric alias with the wrong number
  of arguments (a bare mention of a parametric alias included) is an arity error. This form
  is OPTIONAL — **no corpus definition uses it**, so it is not required for conformance;
  a conforming elaborator MAY reject `(type …)` outright, and one that accepts it MUST
  use the identity-transparent expansion above.
- Name resolution for a bare term name is, in order: local variable, the
  function currently being defined (emits `self`), constructor, stored function.
  Constructor lookup scans the current name index in ascending name order and
  chooses the first ADT whose metadata contains the constructor name.
  A local variable resolves to the INNERMOST binder of that spelling, so among
  duplicate parameter names the RIGHTMOST wins.
- Name resolution for a bare type symbol is, in order: the primitive types
  `Int`, `Rat`, `Float`, `Bool`; then the definition's declared type variables,
  where among duplicate spellings the LEFTMOST wins; then the datatype currently
  being defined; then a type alias, where the elaborator accepts them; then
  stored data names. `Str` is an ordinary datatype, so it resolves at the last
  step. Duplicate parameter and type-variable spellings are NOT rejected, and
  neither is a type variable spelled like a primitive type or a datatype. Where
  the losing candidate is a declared type variable or parameter (a duplicate, or
  a type variable spelled `Int`), that position is declared and simply unused.
  Where it is a datatype (a type variable spelled `Str`), the type variable is
  used and the datatype cannot be named by a bare symbol inside that definition
  (this order governs bare symbols only; the application form `(Str)` still
  resolves to the datatype). Because names
  are not identity (§9), this is the whole effect —
  `(data D [a a] (MkD a))` is the same object as `(data D [a b] (MkD a))`.
  The same shadowing reaches the datatype BEING DEFINED, which is the surprising
  case and so is stated rather than left to the order: a type variable spelled
  like its own datatype wins, and the declaration is parametric where it reads
  as recursive — `(data D [D] (MkD D))` is the same object as
  `(data D [t] (MkD t))`, NOT a type whose field is a `D`.

  THE TWO DUPLICATE RULES ABOVE HAVE DIFFERENT STANDING, and stating them
  together would otherwise invite a reader to take both for consequences of the
  calculus. The PARAMETER rule is FORCED: parameters become nested `lam` binders
  addressed by de Bruijn index, so "the innermost binder of that spelling" is
  already what a variable reference means, and "rightmost among duplicates" only
  restates ordinary shadowing. The TYPE-VARIABLE rule is a CHOICE: a definition's
  type variables are one flat, simultaneously declared list with no nesting among
  them, so no scope rule decides which duplicate a reference reaches. An order is
  nevertheless REQUIRED, because the two candidates are different positions and
  therefore different objects with different hashes — a kernel resolving the
  other way would disagree with this one on an identity, not merely render
  differently. This specification pins LEFTMOST because a choice had to be made
  and recorded, not because leftmost is derivable from anything.
- A constructor term is saturated by all remaining arguments in its surface
  application. Other applications elaborate to left-associated `app` chains.
- A `defn` body is wrapped in one `lam` per parameter, from last parameter to
  first, so the first surface parameter is the outermost lambda. Properties are
  elaborated in a separate term scope containing only their binders; they may
  refer to the function under proof via `self` by using the function's name.
- Match elaboration resolves constructor names, requires all arms belong to one
  ADT, rejects duplicates, orders arms by constructor index, and rejects
  non-exhaustive matches before hashing.

Errors are reported with best-effort source line numbers, but exact diagnostic
wording is not part of kernel identity.

### 1.5 Golden encoding fixtures

The conformance suite MUST include raw canonical-byte fixtures for at least:
raw (unescaped) strings containing quotes, backslashes, newlines, `<>&`, and
U+2028/U+2029; a negative `i64`; the bool byte; a 32-raw-byte hash
reference; empty lists (a bare zero count); a record whose encoding
witnesses the name-then-value pair layout in ascending name order; a
`rat` term whose encoding witnesses the reduced numerator/denominator
`bigint` pair (e.g. a negative, non-integer rational); and a `float` term
whose encoding witnesses the 8 canonical IEEE-754 bytes (e.g. a negative
non-integer value, or `-0.0` to witness that it is distinct from `+0.0`).

A second implementation should first pass these byte fixtures, then the full
examples corpus.

## 2. Static semantics (the gate)

Typechecking is bidirectional local synthesis. Every binder is annotated. A
reference to a generic definition or constructor MAY carry explicit type
arguments matching the target's `tyvars` count, OR omit them entirely, in which
case the typechecker INFERS them (§2.1) and BACKFILLS the solved arguments into
the AST before it is hashed — so an inferred call is byte-identical to the
explicit one and identity is unchanged. The only unknowns ever solved are these
omitted type arguments, by ONE-SIDED matching against argument and expected
types (never unification of two unknowns). `==` requires both operands the same
type, which must not contain a function type. `rec` types are legal only inside
`data` definitions. Prop binders must be concrete (no `var`/`rec`) and prop
bodies must be `Bool`. A definition failing any check MUST NOT be stored.

### 2.1 Type-argument inference (normative)

Checking runs in two modes: SYNTHESIZE a term's type, or CHECK a term against an
expected type `E`. The definition body is CHECKED against its declared type, and
every prop body against `Bool`; CHECK threads `E` through `if`/`let`/`match`/`lam`
(each branch/arm/body/codomain checked against the corresponding expected type)
and defaults, on any other form, to synthesize-then-compare. A generic reference
or constructor with OMITTED type arguments is solved as follows, over a solution
vector `S` of length `tyvars` (all initially unsolved):

- ONE-SIDED MATCH of a pattern type `P` (whose variable indices `< len(S)` are
  the unknowns) against a concrete type `G`: if `P` is one of those variables,
  bind it to `G` (or fail if already bound to a different type); otherwise `P`
  and `G` must have the same shape and their components match componentwise. A
  variable in `G` (an enclosing definition's type parameter) is an opaque
  constant a pattern variable may bind to.
- APPLICATION `(f a₁…aₖ)` with `f` a generic `ref`/`self`: peel one parameter
  type per applied argument from `f`'s type. In CHECK mode, match the result
  type (after peeling) against `E`. Then, for each argument that SYNTHESIZES a
  type, match its parameter type against it. If any `S` entry is still unsolved,
  the definition is rejected ("cannot infer type argument"). Backfill `f`'s type
  arguments from `S`; then CHECK each argument against its now-concrete parameter
  type (so an argument that could not synthesize — e.g. a bare `(Nil)` — is
  inferred from context).
- CONSTRUCTOR `(C a₁…aₖ)`: in CHECK mode, match the constructor's data type
  against `E`; then match each field type against every argument that
  synthesizes. Reject if any `S` entry is unsolved. Backfill and CHECK each
  argument against its now-concrete field type.
- PRIMITIVES split into groups. `and`/`or`/`not` have fixed `Bool` operands and
  CHECK against them. `%` is `Int`-only (it truncates). `fp-eq` is `Float`-only
  and returns `Bool` (IEEE equality, §3). The arithmetic and ordering
  primitives `+ - * / neg < <=` are NUMERIC-OVERLOADED over `Int`, `Rat`, or
  `Float`: SYNTHESIZE the first operand to fix the numeric kind, reject if it is
  none of the three, then CHECK every operand against that same kind (operands
  may not mix kinds). `+ - * neg` return the operand kind; `< <=` return `Bool`.
  `/` is admitted for all three but means different things: truncating integer
  division over `Int`, exact real division over `Rat`, IEEE division over
  `Float` (§3). `==` is polymorphic in
  its operand type: SYNTHESIZE whichever operand can be, then CHECK the other
  against it (so `(== xs (Nil))` infers the `(Nil)`); both must be the same
  non-function type, and — since the operands end at the same type — the
  backfilled arguments do not depend on which operand is synthesized first. An
  `==` where neither operand synthesizes (`(== (Nil) (Nil))`) is rejected.

Because matching is one-sided and every solution is checked structurally
afterward, inference never accepts an ill-typed term; and because the solved
arguments are the same the author would have written, the hash is unchanged. A
term whose type arguments cannot be determined this way (a bare `(Nil)` in
synthesize mode, a polymorphic reference passed as a value with no expected type)
is rejected, and the author writes them explicitly.

Detailed synthesis obligations:

- Type well-formedness checks type-variable bounds, data-reference existence,
  data arity, record field ordering/uniqueness, and `rec` placement. `rec` is
  legal only while checking an ADT's constructor fields and must be applied to
  exactly the ADT's type parameters.
- **Strict positivity.** A `data` definition MUST NOT place `rec` in a negative
  position: to the left of a function arrow, or inside the type arguments of a
  container that is not transitively arrow-free. Polarity flips on each function
  domain and is preserved through the codomain; a `rec` argument to an
  arrow-free (hence covariant) datatype keeps its polarity, otherwise it is
  treated as negative. This is required for soundness, not ergonomics: a
  negative datatype such as `data D = C (D -> D)` encodes nontermination with no
  syntactic self-recursion, which the structural termination checker (§6.1)
  cannot see and would wrongly certify `total`. The check conservatively
  over-rejects the (unusual) covariant-through-an-arrow container.
- Type substitution replaces `var i` with the `i`th type argument and recurses
  structurally through functions, data, records, and `rec`.
- Constructor field types are instantiated by substituting ADT type arguments
  and resolving `rec` to the ADT's concrete `data` type.
- Contexts are de Bruijn stacks: `ctx[len-1]` is `var 0`.
- `lam` checks its annotation is well formed, synthesizes the body under the
  extended context, and returns `fun(annotation, bodyType)`.
- `app` requires the function side synthesize to `fun(a,b)` and the argument
  synthesize exactly to `a`.
- `let` checks its annotation, requires the bound expression synthesize to that
  annotation, then synthesizes the body under the extended context.
- `if` requires a `Bool` condition and identical branch types.
- `record` terms synthesize record types from fields in canonical order.
  `field` requires a record type containing the requested field name.
- `ref`, `self`, and `ctor` require exactly the target's `tyvars` count in
  explicit type arguments; all type arguments must be well formed.
- `ctor` requires a data target, valid constructor index, and argument types
  exactly matching instantiated constructor fields.
- `match` requires a data scrutinee, the recorded match hash to match the
  scrutinee hash when present, exactly one arm per constructor, and all arm
  result types equal. Constructor fields are pushed into the arm context in
  declaration order; the first field is outermost and the last field is
  `var 0`.
- Primitive arities are fixed. Arithmetic and comparisons (`+ - * / neg < <=`)
  are numeric-overloaded over `Int`, `Rat`, or `Float` (operands share one
  kind); `%` is `Int`-only; `fp-eq` is `Float`-only → `Bool`; `and`/`or`/`not`
  are over `Bool`; and `==` is over equal first-order types only. There are no
  string primitives.
- The numeric conversions are unary and overloaded by SOURCE type, with a fixed
  result type: `to-rat` synthesizes an `Int` or `Float` operand → `Rat`;
  `to-float` an `Int` or `Rat` → `Float`; `floor` a `Rat` or `Float` → `Int`
  (an operand of any other type is a type error). Their runtime meaning is in
  §3 and their SMT translation in §7.

## 3. Dynamic semantics

- **Strict, left-to-right.** `app` evaluates function then argument;
  `prim`, `ctor`, and `record` (in canonical field order) evaluate all
  arguments left-to-right; `let` evaluates bound then body; `match`
  evaluates scrutinee then exactly the selected arm; `if` evaluates only the
  taken branch.
- **`and`/`or` are NOT short-circuiting** — all primitive arguments are
  evaluated before the operator applies. `(and false (diverge))` diverges.
- Closures capture their environment by value at `lam` evaluation.
- `ref`/`self` re-evaluate the referenced definition's body at each use
  (bodies are almost always `lam`, so this constructs a closure).
- **Integers** are ℤ — arbitrary precision. `+ - *` never overflow; `/`
  truncates toward zero; `%` takes the dividend's sign; division or modulo
  by zero is a runtime error. This matches the proof model exactly (the solver
  already reasons over unbounded integers), so there is no overflow caveat.
- **Rationals** (`Rat`) are ℚ — exact, arbitrary precision (numerator and
  denominator are unbounded integers, always kept in reduced form). `+ - *`
  are exact; `/` is exact real division (no truncation), so `(/ a b)` for a
  nonzero `b` is the true rational `a/b` and `(* (/ a b) b) = a`; division by
  zero is a runtime error. `neg`, `<`, `<=`, and `==` are the exact rational
  operations. Because ℚ is a field and Z3's real theory is complete, the
  algebraic laws IEEE floating point violates — associativity, distributivity,
  exact division-inverse — are provable (§7), and a decimal literal like `0.1`
  denotes exactly `1/10`, never a binary approximation. `Rat` and `Int` do not
  implicitly convert.
- **Floats** (`Float`) are IEEE-754 binary64. A value IS its 64-bit pattern;
  identity is bit-identity with every NaN canonicalized to one quiet pattern,
  so a value has one encoding. `+ - * / neg` are the IEEE operations rounding
  nearest-ties-even, and are TOTAL — division by zero yields `±inf` (`0.0/0.0`
  yields NaN), never a runtime error — with NaN canonicalized on every result.
  `< <=` are the IEEE ordered comparisons (a NaN operand ⇒ `false`). Structural
  `==` is **Leibniz** (bitwise on canonicalized values): `NaN == NaN` is
  **true** and `+0.0 == -0.0` is **false** — deliberately NOT IEEE equality.
  IEEE equality (`fp.eq`: `NaN ≠ NaN`, `+0.0 == -0.0`) is the separate opt-in
  primitive `fp-eq`. Because Z3's float theory is complete (§7), true float
  properties are provable; the algebraic laws IEEE floats break (associativity,
  `0.1f + 0.2f == 0.3f`) are falsified, correctly. `Float` does not implicitly
  convert to/from `Int` or `Rat`; a decimal without the `f` suffix is a `Rat`.
- **Numeric conversions** are explicit (there is no implicit coercion):
  - `to-rat` — `Int → Rat` is exact (`n ↦ n/1`); `Float → Rat` is exact for a
    finite float (every finite binary64 is a dyadic rational) and a RUNTIME
    ERROR on NaN or ±inf.
  - `to-float` — `Int → Float` and `Rat → Float` round to the nearest binary64,
    ties to even (total).
  - `floor` — rounds toward −∞ to an `Int`. `Rat → Int` is total; `Float → Int`
    is a RUNTIME ERROR on NaN or ±inf. (`floor` names its rounding rather than
    hiding a convention; other roundings are definitions built from it.)
  The NaN/inf errors follow the division-by-zero idiom: the narrowing has no
  answer, so it faults rather than inventing one. The total, exact directions
  (`Int→Rat`, `Int/Rat→Float`, `Rat→Int`) are provable (§7); the partial
  `Float→{Rat,Int}` directions are outside the proof fragment, like `Int` `/`.
- **Strings** are NOT primitive. A string is a value of the ordinary datatype
  `(data Str [] (SNil) (SCons Int Str))` — a sequence of Unicode scalar values
  (each an `Int` codepoint), built with the `SNil`/`SCons` constructors. It
  evaluates, matches, and compares (`==` structural on constructor index and
  fields) exactly like any other datatype; there are no string operators.
  Every string operation (length, concatenation, prefix test, substring,
  split, …) is a definition over `Str`, proven like any other. A `"…"` literal
  is surface sugar for the corresponding `SCons` codepoint chain (§1.4).

  **`Str` DENOTES TEXT: a sequence of Unicode scalar values** — `0..0x10FFFF`,
  excluding the surrogate range `0xD800..0xDFFF`. Two transformations carry that
  meaning, and both are total by REFUSING rather than by substituting:

  - **ADMIT** — octets from outside the language become a `Str`: source text
    (§1.4), a capability result, a command-line argument, a request field
    (§14.2). An implementation MUST decode the octets as UTF-8 and MUST REFUSE
    input that is not, naming what it refused. It MUST NOT substitute U+FFFD,
    MUST NOT expose malformed octets as pseudo-codepoints, and MUST NOT report
    malformed input through a value the program could also obtain from
    well-formed input — a failure indistinguishable from success on other input
    is the same collapse of distinct inputs, relocated.
  - **PACK** — a `Str` becomes octets. An implementation MUST encode each
    element injectively or REFUSE that element by name. Substituting U+FFFD
    would give three distinct `Str` values one encoding and leave the
    transformation with no inverse.

  Where the refusal is reported is the boundary's own question, not this rule's:
  §14.2 answers **400** for a request field, because a remote party must not be
  able to halt a host.

  **CONSTRUCTION IS UNCHECKED, and a KERNEL MUST NOT reject a non-scalar element
  at construction.** `(SCons -1 (SNil))` is an ordinary value of the semantics in
  this section. Types are structural (§1): `Str` is the canonical form
  `(data _ [] (_) (_ Int rec))` and nothing distinguishes it from any other
  datatype of that shape, so a rule attached to `SCons` would bind every
  `(data T [] (A) (B Int T))` — an integer stack, a run-length chain — and give
  Unicode semantics to types that carry no text. The scalar range is therefore a
  property of the boundaries a `Str` CROSSES, not of the datatype, and the two
  classes of guarantee are different in kind: this one is enforced by hosts, not
  by identity. Expressing it in identity instead needs refinement types, whose
  identity is syntactic and would give a refined `Str` a hash of its own.

  **That obligation binds kernels, not compiled backends.** A backend is free to
  represent a `Str` however it likes, and one that stores it as packed UTF-8
  performs PACK at the moment of construction — so refusing `(SCons -1 …)` there
  is the PACK obligation discharged early, not a second semantics. Both native
  backends do exactly this, one at compile time and one at run time. What a
  backend MUST NOT do is substitute: refusing a value this section calls
  ordinary is an honest subset boundary, and silently encoding it as U+FFFD is
  not. A verdict from such a backend is therefore never evidence that a value is
  illegal — only that this backend does not carry it.
- **Structural equality** (`==`) on data and records compares constructor
  index and fields recursively; applying it to function values is a runtime
  error (statically prevented).

### 3.1 Resource bounds

Two independent bounds, both normative for verdict reproducibility:

- **Fuel**: each term-node evaluation and each function application
  consumes 1 unit. Exhaustion is a runtime error.
- **Depth**: nested evaluation deeper than 100,000 is a runtime error
  (the fuel bound alone does not prevent host-stack exhaustion).

### 3.2 Runtime values and printing

Runtime values are erased: `int`, `rat`, `float`, `bool`, `closure`, `data`,
`record`, and generated `native` functions. Closures store an environment, lambda term,
and enclosing self hash. Native functions are used only by deterministic
generation: identity, affine, constant, and finite table.

Value printing is normative for counterexamples and conformance:

- Int and Bool print as decimal and `true`/`false`. Rat prints in lowest
  terms: an integer-valued rational as a bare integer (`3`, `-2`), otherwise
  `num/den` with the sign on the numerator (`1/2`, `-7/4`). Float prints with
  an `f` suffix so it round-trips and is distinct from a Rat: a finite value as
  its shortest round-tripping decimal + `f` (`0.5f`, `1f`, `-0f`,
  `0.30000000000000004f`), and the specials as `inff`, `-inff`, `nanf`. The
  finite form is the shortest decimal that parses back to the same binary64,
  formatted as Go's `strconv.FormatFloat(f, 'g', -1, 64)` (fixed-point within a
  bounded decimal-exponent range, else scientific with a lowercase `e`); this
  is a conformance-sensitive detail, like SMT string escaping.
- Strings, being `Str` datatype values, print as data (see below) — a chain of
  `(SCons <codepoint> …)` ending in `SNil`.
- Records print `{name value ...}` in canonical field order.
- Data values print `Ctor` for nullary constructors and `(Ctor field ...)`
  otherwise, using current metadata names where available.
- Closures print `<fn>`.
- Native functions print `<fn x. x>`, `<fn x. A*x + B>`, `<fn _. V>`, or
  `<fn {K→V ...} else D>` with table entries in generation order.
- A refuted property's counterexample is the comma-separated printed inputs of
  the first refuting case. An `indeterminate` property (§4.1) has no
  counterexample; it reports the reason its first `no-verdict` case reached no
  verdict, unadorned.

## 4. Deterministic generation

All random values derive from `splitmix64`:

```
next(s): s += 0x9E3779B97F4A7C15
         z = s; z ^= z>>30; z *= 0xBF58476D1CE4E5B9
         z ^= z>>27; z *= 0x94D049BB133111EB
         return z ^ (z>>31)
below(n)    = next() mod n            (modulo bias is normative)
intIn(lo,hi)= lo + next() mod (hi-lo+1)
```

Seed for property *pi*, case *c* of a definition with hash *h*:
`base = big-endian-uint64(first 8 bytes of hex-decoded h)`;
`s = base XOR (pi << 32) XOR (c * 0xD1B54A32D192ED03)`. Size = `c mod 8`.

Size is a recursion budget and is clamped to a minimum of 0 on entry to every
generation call. Data fields recurse at `size - 1` (below), so without the
clamp a `Str` nested inside a data value could be reached at size `-1` and draw
`below(0)` — a division by zero. The clamp is normative: it fixes the draw count
(and therefore the generated value) for the previously-undefined negative-size
case.

Generation by type — draw order is normative:

- `Int`: draw `below(4)`; on 0, draw `below(5)` into boundary table
  `[-2,-1,0,1,2]`; otherwise draw `intIn(-20,20)`.
- `Rat`: draw the numerator `intIn(-8,8)`, then the denominator `intIn(1,5)`
  (numerator first), and reduce to lowest terms. The denominator range starts
  at 1 so integer-valued rationals occur, and a zero numerator yields `0/1`;
  the reduction makes the resulting value canonical.
- `Float`: draw `below(4)`; on 0, draw `below(9)` into the boundary/special
  table `[+0.0, -0.0, 1.0, -1.0, 0.5, 2.0, +inf, -inf, NaN]` (so ±0.0, the
  infinities, and NaN are all exercised); otherwise draw the numerator
  `intIn(-8,8)`, then the denominator `intIn(1,4)` (numerator first), and take
  `numerator / denominator` as a binary64. Every generated NaN is canonical.
- `Bool`: `below(2) == 0`.
- `Str`: **the `Data` rule below governs. This entry is a pointer to it, not a
  competing rule** — `Str` is not a primitive type (§3), it is the datatype
  `(data Str [] (SNil) (SCons Int Str))`, and a `Str` is generated exactly as any
  other data value. **There is no length draw and no alphabet draw.** Because
  draw order is normative and `Str` is the type most likely to be looked up
  expecting an exception, the resulting sequence is spelled out here as a worked
  instance of the `Data` rule: size clamps to a minimum of 0 on entry; at size 0
  the sole constructor without a recursive field is `SNil` and its selection
  still consumes a draw, `below(1)`, giving the empty string; at size > 0 the
  selection is `below(2)` over the constructors in declaration order
  `[SNil, SCons]`, where 0 gives `SNil` and ends the string and 1 gives `SCons`,
  whose two fields are generated left-to-right at size−1 — first the `Int` head
  by the `Int` rule above, then the `Str` tail by this same rule. Every codepoint
  is therefore an `Int` draw. **Should this paragraph and the `Data` rule ever
  disagree, the `Data` rule is authoritative and this paragraph is the defect.**
- `Int -> Int`: draw `below(4)`: 0 → identity; 1,2 → affine with
  `NA = intIn(-3,3)`, `NB = intIn(-10,10)`; 3 → table (below).
- Any other function type: table with `n = 1 + below(3)` entries — for each,
  generate key (domain type, same size) then value (codomain, same size) —
  then a default value (codomain). Application: first key structurally equal
  to the argument wins, else default.
- Record: fields in canonical order, same size.
- Data: if size ≤ 0, choose uniformly among constructors with no recursive
  field (error if none); else uniformly among all constructors — and the selection ALWAYS consumes exactly one below(k) draw, including when k = 1 (single-candidate selection is not skipped, in either size branch). Fields
  generated left-to-right at size−1.

Verification runs **200 cases per property** with **2,000,000 fuel** per
case. Mutation testing runs 60 cases with 500,000 fuel.

### 4.1 Case outcomes and property outcomes

Each case has exactly one outcome:

| case outcome | when |
| --- | --- |
| `pass` | the property body evaluated to boolean `true` |
| `refute` | the property body evaluated to boolean `false` |
| `no-verdict` | the case could not be evaluated: the generator failed to build an input, evaluation raised a runtime error (including fuel and depth exhaustion, §3.1), or the body produced a non-boolean value |

A property's outcome is derived from its cases:

| property outcome | when |
| --- | --- |
| `passed` | every case passed |
| `falsified` | at least one case refuted |
| `indeterminate` | no case refuted and at least one case reached `no-verdict` |

**A REFUTATION DOMINATES A NO-VERDICT.** A kernel MUST NOT stop a property's
run on a `no-verdict` case; it MUST continue so that a later refuting case is
still found. It MAY stop on the first `refute`. Consequently a property with
both `no-verdict` and `refute` cases is `falsified`, and the recorded
counterexample is the first refuting input — the same input a kernel with
unlimited fuel would report.

**THE REPORTED CASE COUNT IS THE NUMBER OF `pass` CASES, NEVER THE NUMBER OF
CASES ATTEMPTED.** Both counts coincide unless a `no-verdict` case precedes a
refutation, and there they differ: a kernel reporting attempts would emit a
different number from one reporting passes for the same definition and the same
seed. Passes are what both the `passed N cases` and `FALSIFIED after N cases`
reports mean, so `no-verdict` cases are excluded from both. §10 point 2 makes
this byte-visible, which is why it is pinned here rather than left to the
renderer.

**A `no-verdict` CASE IS NOT A FAILURE.** Fuel and depth bounds are properties
of the evaluating kernel, not of the program under test, so a case that could
not be evaluated is evidence of nothing about the property. Recording it as a
refutation would assert a semantic fact on the strength of an implementation
limit. This is the same rule §7.2 already applies to aborted solver attempts,
where "no valid verdict exists" is required to be reported distinctly from
"not proven"; §4.1 applies it to the tester.

An `indeterminate` property records NO counterexample — no input refuted it —
and instead records the reason the first `no-verdict` case reached no verdict.

## 5. Verdicts

Guarantee levels: `asserted` (no properties, OR some property is
`indeterminate` and none is `falsified` — see below), `tested` (every property
`passed`), `falsified` (some property is `falsified` — those property names are
recorded, with the first counterexample), `proven` (§7 succeeded for all
properties). Falsified definitions ARE stored; rejection happens only at the
typecheck gate. `put` reporting (JSON mode) and the journal (§8) carry: name,
hash, kind, status, guarantee, termination, confinement, prior hash on repoint,
and per-property results with counterexamples rendered by the value printer.

**AN `indeterminate` PROPERTY YIELDS `asserted`, NOT `tested` AND NOT
`falsified`.** `tested` means the cases passed, which an unevaluated case did
not; `falsified` means a case refuted, which an unevaluated case did not
either. `asserted` — the property is stated and testing established nothing —
is the only level supported by what was observed. A kernel MUST NOT record a
case count on a guarantee reached this way, because no count of cases
established it.

`asserted` therefore covers two distinct situations, and the STORED GUARANTEE
(§8 metadata) MUST record which: alongside the `falsified` property names it
carries the names of the `indeterminate` ones, absent when the definition simply
has no properties. Without that a reader cannot distinguish "this definition
swears nothing" from "it swears things no case could evaluate", and reporting
the second as the first states an absence that is not there. Any surface
rendering a guarantee to a human MUST NOT describe the second as having no
properties.

This obligation is on the stored guarantee and on rendering, NOT on the
`analyses/*.json` conformance projection, which records `level` alone and
likewise carries no `falsified` names.

**AN `asserted` LEVEL REACHED THROUGH INDETERMINACY IS PROVABLE.** If §7 proves
every property of such a definition, its level becomes `proven` exactly as it
would from `tested`. Excluding it would make definitions whose properties are
unevaluable — the very ones most in need of a proof — unprovable in principle,
since testing can never lift them to `tested` for the proof to land on. An
`asserted` definition with NO properties is not promotable; there is nothing to
prove. On demotion, such a definition returns to `asserted`, never to `tested`:
no case ever passed, so no case count may be claimed on the way down.

**A STANDING PROOF SURVIVES AN `indeterminate` RUN.** If the prior recorded
level is `proven` and every property still carries a proof (§7.3), the level
remains `proven` when a run yields `tested` or `asserted`. A proof quantifies
over all inputs; a case the tester could not evaluate cannot subtract from it.
Only a `falsified` property removes a proof, because a refutation and a proof
of the same property cannot both stand.

## 6. Auxiliary analyses (metadata verdicts, never rejections)

**ANALYSED PARAMETERS — the one basis every verdict in this section, and every
proof outcome under §7.2, is computed over.**

THE ANALYSED PARAMETERS OF A DEFINITION ARE ITS BODY'S LEADING `lam` SPINE, NOT
THE DECLARED PARAMETER LIST, and the two differ whenever a body is itself a
closure. This is forced rather than chosen: a verdict is a fact about the HASH
(§8.1), the hashed definition is a type and a body with no parameter count in
it, and declared arity lives in the per-NAME alias record. One object can
therefore be bound under names declaring DIFFERENT arities —
`[(c R)] (-> Int Int)` returning `(fn [(y Int)] ...)` and `[(c R) (y Int)] Int`
are one object with one hash — so an answer keyed on the declared list would not
be a function of the hash: two aliases would demand different answers for the
same bytes, and which answer a kernel gave would be determined by nothing but
the order the two aliases were published in. This binds §7.2's proof search
exactly as it binds the verdicts below, and conformance compares both ends of
it: §10.4 compares termination and confinement verdicts, §10.5 compares proof
outcomes. A kernel taking arity from the declared list can fail either, because
the quantity it miscomputes is a relation environment in §6.1 and an SMT
SIGNATURE in §7.2.

`nparams` is the length of that spine, and the ANALYSED ARITY of a definition is
`nparams`. A `surface position i` is a position in that spine, and the variable
bound at surface position `i` has de Bruijn index `nparams-1-i` in the body
obtained by stripping the spine. Where a rule below or in §7.2 needs "the
parameters", "the parameter count" or "the arity" of a definition, it means
these and never the declared list.

- **Termination**: `structural` if some fixed argument position receives a
  strict subterm (obtained via match binders, transitively) at every
  self-call and every body-referenced function is itself total;
  `nonrecursive` if no self-calls and all callees total; `measure` if a
  Z3-verified integer ranking function bounds the recursion (§6.1) when
  structural descent fails; else `unknown`. `structural`, `nonrecursive`, and
  `measure` are the total verdicts.
- **Confinement**: a higher-order parameter is `confined` if every
  occurrence is applied, projected-and-applied, or projected without
  application at a field whose declared type is free of function types — none
  of those three under an inner lambda, unless it is a blessed closure — or
  passed at the same position in a self-call, or passed whole by a COMPLETE
  call to a callee position already `confined`; any other use (returned,
  stored, captured under an inner `lam`, a function-typed field projected
  without application, or passed whole by an INCOMPLETE call) makes it
  `escapes`. §6.2 is the algorithm; this bullet only summarises it.
- **Spec strength**: mutation catalog = type-preserving operator swaps
  (`+↔-`, `*→+`, `/→*`, `%→/`, `<↔<=`, `and↔or`), operand swaps of
  non-commutative binary prims (`- / % < <=`), integer literal ±1 and →0,
  if-branch swap. Score = killed/total. Spec strength is
  computed for every function definition independent of its termination verdict:
  a `measure`-total function is mutated exactly like a `structural` one.
- **Cross-check (N-version)**: for two definitions with identical signatures,
  each one's properties are evaluated against the other's body. Mutation scores
  a spec's tightness around ITS OWN body and is blind to misalignment (a spec
  tight around the wrong function); the cross-check is the disagreement between
  two independently-authored specs of one brief. Verdict `AGREE`/`DISAGREE`.

### 6.1 Termination algorithm

The termination checker analyzes only the function body after stripping the
leading `lam` spine. Let `n` be the ANALYSED ARITY (§6) — the length of that
spine, and never the declared parameter list. The initial relation
environment maps each parameter binder to `eq(i)` for its parameter position;
new binders with unknown size relation receive `nil`.

- A relation is a map `parameter-index -> eq|lt`; `ltOf(r)` turns every entry
  of `r` into `lt`.
- `argRel(term, env)` returns the relation of a variable term, accounting for
  de Bruijn indexing, or `nil` for any non-variable.
- The walker carries an application spine. In `app`, it walks the function
  with `argRel(argument)` prepended to the spine, and separately walks the
  argument with an empty spine.
- Seeing `self` records one call site with the current spine. Seeing `self`
  without a full application spine is therefore conservative and will fail the
  descent test.
- `lam` and `let` push `nil`. `match` first walks the scrutinee. If the
  scrutinee is a variable, every constructor field binder in every arm gets
  `ltOf(scrutineeRelation)`; otherwise fields get `nil`.
- Other terms recursively walk subterms with an empty spine.

The verdict is:

- `unknown` if any body-referenced function has missing metadata or a
  non-total termination verdict;
- `nonrecursive` if no self-call sites are recorded;
- `structural` if a LEXICOGRAPHIC order of parameter positions discharges
  every recorded self-call site (below);
- `measure` if the integer-ranking-function check (§6.1.1) succeeds;
- `unknown` otherwise.

The lexicographic search considers, per site and position `j`, only the
diagonal relation — how the argument passed at position `j` relates to
parameter `j` itself: `lt` (strict subterm), `eq` (the parameter unchanged),
or unknown. A position may head an order iff every remaining site is `lt` or
`eq` there and at least one is `lt`; sites at `lt` are discharged, sites at
`eq` must be discharged recursively by the remaining positions, and the
search backtracks over head choices. A single always-descending position is
the length-1 case, so this strictly extends the earlier rule: previously
`structural` verdicts are unchanged, and merge-style functions that
alternate descent between two arguments now verify. Soundness: each
self-call strictly decreases the tuple of parameters in the chosen order
under the well-founded subterm relation. Nested recursion whose outer
argument is a constructor application (Ackermann-style) is still `unknown`:
relations track variables only, and a non-variable argument has no relation.

Only refs in the body count as callee obligations; properties are not
production code and do not affect totality.

#### 6.1.1 Integer ranking functions

When structural descent fails, the checker attempts a well-founded integer
MEASURE: an integer expression over the parameters that strictly decreases and
stays non-negative at every self-call, given the path guards. This reaches
functions that recurse on an integer COUNTER rather than a shrinking datatype
(`replicate n x` on `n → n-1` guarded by `n>0`; `range lo hi` on `lo → lo+1`
guarded by `lo<hi`). Because the counter is unbounded, the guard is essential
and the check is discharged by the same solver host as §7.2. A kernel with no
solver host available takes the conservative branch (no `measure` verdict).

1. Strip the parameter lambdas. Declare each parameter as an SMT constant at its
   REAL sort — `Int` as `Int`, a datatype/record over its declared sort (so its
   field selectors are well-formed for a field measure, #57) — except a
   type-variable parameter, which has no ground sort and is declared over a fresh
   uninterpreted sort so translations mentioning it stay well-formed. The check
   fails only if step 3 yields NO candidate measure (a function with no `Int`
   parameter, `Int` datatype field, or `Str` parameter cannot be ranked here).
2. Walk the body collecting self-call SITES. Each site records the path guards
   reaching it and the SMT expression passed at each parameter position:
   - `if c t e`: translate `c`; walk `t` with guard `c` added and `e` with
     `(not c)` added. If `c` is untranslatable, both branches are POISONED.
   - `let`: bind the variable to its translated value (or, on failure, a fresh
     constant of the bound type) and walk the body.
   - `match`: walk the scrutinee; for each arm, bind the constructor's fields to
     the scrutinee's SELECTORS applied to the scrutinee's translated expression —
     so a measure over a datatype field (#57) stays connected to the counter the
     body reads (`(match r ((Run n v) …))` binds `n` to `(cnt r)`) — and add the
     constructor tester `((_ is Ctor) scrut)` as a path guard, omitted for a
     single-constructor datatype where the tester is always true. Walk the arm.
     If the field sorts or selectors cannot be determined, the arm is poisoned.
   - `lam` inside the body: bind its parameter to a fresh constant and walk.
   - an application spine bottoming at `self`: record a site with the spine's
     argument terms. A `self` reached with fewer arguments than parameters, on
     a poisoned path, or with an untranslatable argument sets a hard-fail flag.
   - all other terms: walk every subterm.
   If the hard-fail flag is set or no site is recorded, the check fails. (This
   COMPLETENESS is the soundness condition: every self-call must be discharged,
   so any call the walk cannot fully analyze forfeits the whole attempt.)
3. Candidate measures, in order: each `Int` parameter `p_i` by itself, then each
   ordered difference `p_i - p_j` of two distinct `Int` parameters, then each
   `Int`-typed FIELD of a single-constructor datatype parameter `p_i` as its
   selector applied to the parameter, `(selector p_i)` (#57 — the counter inside
   rle-expand's `Run`). (Recursion over a string needs no special measure:
   `Str` is a datatype, so a string-shrinking recursion is ordinary structural
   descent.)
4. A candidate μ succeeds iff, for EVERY site, the solver returns `unsat` for
   `(assert (and <site guards> (not (and (< μ(args) μ(params)) (>= μ(params) 0)))))`
   — i.e. `guards ⟹ (μ(args) < μ(params) ∧ μ(params) ≥ 0)` is valid. μ(params)
   substitutes each `p_i`; μ(args) substitutes the site's argument expressions.
   The obligation carries ONLY the parameter/binder declarations, the site
   guards, and the negated decrease — NO callee defining-equation axioms.
   Including a quantified defining axiom would make the query undecidable and let
   the solver answer `unknown`, so the verdict would stop being a pure function
   of the definition; omitting them only weakens the premises (it can never yield
   a false `measure`) and keeps the obligation decidable linear-integer
   arithmetic. The first candidate that clears every site yields `measure`.

   Translation of guards and arguments (per §7's term→SMT rules) runs on the
   UNINSTANTIATED definition, so it may meet a polymorphic type variable (a
   constructor type-argument, or a `let`/`match`/`lam` binder sort). Resolve
   every type variable to a fixed placeholder sort so translation stays total;
   this is sound because measures are built only from `Int` parameters, so a
   subterm of type-variable type is either irrelevant to the chosen μ or makes
   the site's obligation non-`unsat` — the candidate is then rejected, never
   spuriously accepted.

The verdict is a pure function of the definition and the solver's linear-integer
decision procedure (which is complete, so it never reports the solver's
`unknown`): no wall clock or rlimit participates, so `measure` is deterministic
and reproducible across kernels. Soundness: a strictly decreasing sequence of
non-negative integers is finite, so a μ clearing every site witnesses that no
infinite self-call chain exists. The measure ranges over parameters and, for a
single-constructor datatype parameter, its `Int`-typed fields (#57) — reaching a
counter extracted by `match`, as in rle-expand's `Run`.

### 6.2 Confinement algorithm

Confinement is computed for each top-level parameter whose type contains a
function. First-order parameters receive an empty verdict, which is the EMPTY
STRING `""`; one entry is always present per analysed parameter. §10 compares
these vectors across kernels, so the spelling is normative rather than a
presentation choice.

The parameters this vector covers are the ANALYSED PARAMETERS (§6): the body's
leading `lam` spine, never the declared parameter list. `nparams` is that
spine's length and `surface position i` is a position in it, so a vector's
LENGTH is as much a function of the hash as its contents are.

The checker walks the body stripped of that spine, targeting the de Bruijn index
§6 gives for surface position `i`, with an `inLam` flag initially false:

- A bare occurrence of the target variable is an escape.
- Direct application `(f ...)` of the target variable is allowed only when not
  under an inner lambda AND the application result is data: walking the
  parameter's declared type through one arrow per applied argument must leave
  a type free of function types. A partial application of a curried
  capability — or a capability whose result is function-valued — is a closure
  DERIVED from the capability, and letting it flow as data would smuggle the
  capability out. A type variable in result position counts as data: what a
  caller instantiates it with is that caller's own closure to analyze.
- Projection-and-application `((. f field) ...)` is allowed under the same TWO
  conditions, using the projected field's declared type: not under an inner
  lambda, AND the application result is data. Both conjuncts carry over, not
  only the result test. The blessed-closure rule below exists precisely to
  RESET the inner-lambda flag for the wrapper idiom it cites, and would be
  doing no work if a projection-and-application were already allowed under an
  unblessed one.
- Projection of a VALUE-TYPED field `(. f field)` WITHOUT application is
  allowed when not under an inner lambda AND the field's declared type is free
  of function types. Such a projection yields DATA, not authority: a field
  holding no function cannot be applied, so holding it grants nothing, and the
  lifetime bound that application supplies is not needed. A type variable in
  field position counts as data, for the reason it does in result position: an
  authority reaches such a field only by being STORED there, and storing the
  target in a record is already an escape under the catch-all below, so the
  caller that would have to place it there is reported `escapes` itself. The
  inner-lambda restriction is the one the application rules carry, and for the
  same reason: a closure mentioning the field captures the whole RECORD, which
  still holds whatever authorities its other fields declare. This admits
  `(let (secret Str (. caps secret)) ...)` for
  `caps {emit (-> Str Str) secret Str}`.
- Passing the whole parameter as an argument to `self` is allowed only at the
  same parameter position currently being checked.
- Passing the whole parameter as an argument to a referenced callee is allowed
  only when the callee metadata says that argument position is `confined`, and
  subject to COMPLETENESS below. A
  `ref` carries the callee's hash (§1.2), so the callee is already stored and
  its verdicts are already in `Meta` (§8.1); confinement therefore composes
  bottom-up over the reference graph exactly as termination does. If the
  metadata is absent, or the position is beyond the recorded vector, the
  occurrence is NOT allowed — the same conservative direction §6.1 takes for a
  missing termination verdict.
- A LAMBDA literal passed (not under an inner lambda) to a callee position
  whose metadata says `confined` is a blessed closure: the callee only ever
  invokes it during the call and never keeps it, so the walk continues into
  the closure body with the inner-lambda flag RESET (and the target index
  shifted by the closure's binders). Every smuggling route out of the closure
  is still caught by the ordinary rules — returning the capability bare,
  capturing it in a further unblessed lambda, or escaping a partial
  application. This admits the wrapper idiom
  `(map (fn [u] ((. net fetch) u)) urls)`.
- COMPLETENESS gates EVERY form above that hands the capability to another
  callable — the self-call, the referenced callee, and the blessed closure. Each
  is allowed only when the application is COMPLETE at that callee's analysed
  arity: it must supply at least as many arguments as the callee has analysed
  parameters. An incomplete call does not invoke the callee at all. It builds a
  CLOSURE retaining every argument already supplied — the capability among them,
  or a blessed lambda that captures it — and that closure outlives the call.
  `confined` says what a callee does WHEN INVOKED and therefore says nothing
  about a partial application of it; a `confined` position is not permission to
  retain. This is the direct-application bullet's rule — a partial application
  of a curried capability is a closure DERIVED from it — applied to the CALLEE
  instead of to the capability, and it is stated once here rather than on each
  bullet because the obligation belongs to the class and not to any one form.
  Two consequences worth naming, because each defeats a clause that is otherwise
  satisfied. `[(f (-> Int Int))] (-> Int Int)` with body `(k f)`, for a
  two-parameter `k` whose position 0 is `confined`, leaks `f` through the
  callee rule. `[(f (-> Int Int))] (-> Int Int)` with body
  `(k (fn [(x Int)] (f x)))` leaks it through the BLESSED-CLOSURE rule, whose
  justification — the callee only invokes the closure during the call and never
  keeps it — is false precisely when the call is incomplete, since then the
  callee is not invoked at all. A partial SELF-call cannot be returned, because
  its type would have to satisfy `C = (-> B C)`; completeness covers it anyway
  rather than resting the rule on that.
- Any other occurrence under an inner lambda, stored in a constructor or
  record, returned as a value, let-bound and later used bare, or projected
  without application where the rule above does not allow it, is an escape. A
  FUNCTION-TYPED field so projected is the authority itself, which is why
  applying it is what bounds its lifetime.
- `lam`, `let` and `match` adjust the target de Bruijn index by the number of
  binders they introduce, and entering a `lam` SETS the inner-lambda flag; the
  blessed-closure rule above is the only one that resets it. The `lam`
  adjustment is not optional bookkeeping: without it the target index does not
  follow the variable into a closure, no occurrence inside one ever matches the
  target, and every body whose capability use sits under an inner lambda is
  VACUOUSLY `confined` — the flag would have nothing to be true of.

If all occurrences are allowed the verdict is `confined`; otherwise `escapes`.

### 6.3 Mutation algorithm

Mutation scoring traverses the body pre-order over `A`, `B`, `C`, `Args`, then
`Arms`. For each single-node mutation, the whole definition is deep-copied,
typechecked, hashed, and skipped if its hash was already seen. The original
hash is pre-marked as seen. Mutants are not stored in the object database, but
are cached in memory under their candidate hash while properties run.

Mutations are attempted in this order at each node:

1. Primitive operator substitutions listed above, in the per-operator order
   shown by this document's catalog.
2. Operand swap for swappable binary primitives.
3. Integer literal to `old+1`, `old-1`, and `0`, skipping unchanged values.
4. If-branch swap.
5. At an `app` node whose function side is an `app`: swap the two adjacent
   call arguments.
6. At an `app` chain whose head is `self`: replace the whole chain by each
   spine argument in turn ("forgot to recurse").
7. At a `ctor` node: swap each adjacent argument pair.
8. At a `match` node: swap each arm-body pair `(i, j)`, `i < j`, in index
   order (de Bruijn policing makes cross-arity swaps fail the gate); then
   replace the whole match by the body of each arm whose constructor binds
   zero fields ("always take the base case").

Structural mutants rely on the typecheck gate as their filter — generators
are liberal, and only candidates that still typecheck count toward the total.
Surviving mutants can be semantically equivalent to the original (e.g. `<=`
vs `<` where equal elements are indistinguishable); the score's denominator
honestly includes such unkillable mutants rather than special-casing them.

Each mutant runs properties in property order with `mutantCases=60` and
`mutantFuel=500000`, seeded by the mutant hash using §4. **The first property
whose outcome is `falsified` (§4.1) kills the mutant, and only that.** A
property that comes back `indeterminate` does NOT kill: the tester reached no
verdict on that mutant, which is a fact about the 500,000-fuel budget and not
about what the specification excludes. Counting it as a kill would credit the
specification for the harness running out of budget — and since the score
already answers REACH rather than exclusion, admitting timeouts would leave it
answering neither. A mutant that survives only because no property could be
evaluated SHOULD be reported distinctly from one whose properties held.
Survivors are rendered with the projection printer.

### 6.4 Cross-check algorithm (N-version specification)

Mutation (§6.3) measures a spec's tightness around its own body; it cannot see
a spec that is internally tight around the WRONG function (a sum-of-squares
body whose every property is a true statement about sum-of-squares proves and
resists mutation exactly as a correct one would). The brief is not an object in
the system, so no single-spec analysis can read intent. The cross-check is the
defense with the right shape: independent redundancy. Two definitions authored
by disjoint processes for the same brief are made to collide.

Given two names resolving to hashes `hA` and `hB` with definitions `dA`, `dB`:

- **Preconditions (the analysis is REFUSED, not scored, if any fail).** Both
  MUST be `func`. `hA` and `hB` MUST differ (a definition cross-checked against
  itself is vacuous — identical structure content-addresses to one object).
  `dA` and `dB` MUST have identical signatures: equal `TyVars` and type-equal
  `Ty`. Cross-binding relies on the property-input generators of one side
  producing values admissible to the other body, which identical signatures
  guarantee.
- **Procedure.** For each property `i` of `dA`, run §4 generation seeded from
  `hA` exactly as `verify` would (base = first 8 bytes of `hA`; per-property
  and per-case seeding per §4), but evaluate the property body with the
  `self` reference bound to `hB` (i.e. `dB`'s body). Symmetrically, each
  property of `dB` is seeded from `hB` and evaluated with `self` bound to `hA`.
  Each property runs `propCases` (200) cases with `propFuel`. Seeding from the
  property OWNER's hash — not the body's — means the cross-run and an ordinary
  `verify` of that owner draw the identical input stream, so a falsifying
  counterexample is directly comparable across the two bodies.
- **Verdict.** `AGREE` iff no property of either side is `falsified` (§4.1)
  against the other's body; `DISAGREE` otherwise. An `indeterminate` property
  is NOT a contradiction — the two authors have not been shown to disagree if
  nothing could be evaluated — but it constrains nothing either, so a kernel
  MUST report such properties distinctly rather than letting them read as
  checks that held. Because `self` is name-free (§1), the
  rebinding is purely mechanical. The verdict is a pure function of
  `(hA, hB, store)` and is therefore reproducible and cross-kernel comparable.
  On `DISAGREE`, the falsifying `(side, property, counterexample)` localizes the
  divergence; WHICH property falsifies names which author's function the other
  body implements. Detection is mechanical; a human adjudicates which body
  matches the brief.
- **Effect.** Read-only: the cross-check never rejects or mutates a stored
  definition. It MAY append a journal entry (§8) of kind `cross` with status
  `accepted` (AGREE) or `falsified` (DISAGREE) naming both hashes, as durable
  provenance that the two specs were reconciled.

Honest limits, normative to record: two authors misaligned to the SAME wrong
function still agree; intent enters as an axiom from a trusted party regardless.
Redundancy lowers the probability of undetected misalignment the way mutation
lowers the probability of undetected weakness; neither reaches zero.

## 7. Proof obligations (SMT boundary)

The provable fragment and its translation, normative for outcome
reproducibility (given the same solver):

- Sorts: `Int`, `Bool`; monomorphic data instances as algebraic datatypes
  (names derived from metadata per §7.1 — semantically inert for outcomes, but
  BYTE-significant: script identity is fixtured, §7.2); records as
  single-constructor datatypes; function types as `(Array dom cod)` applied via
  `select`. `Str` is not special — it is a monomorphic datatype instance
  (`SNil`/`SCons`) and translates as an ADT like any other, so Z3's sequence
  theory is not used at all.
- Primitive translation: arithmetic and comparison operators map to their
  SMT-LIB counterparts. There are no string primitives to translate — string
  operations are ordinary recursive definitions over the `Str` datatype, so
  their properties discharge by the structural / measure induction below, never
  by a string decision procedure.
- Non-recursive callees are inlined (beta-reduction); recursive callees are
  declared uninterpreted. Their defining equation is asserted as a universally
  quantified axiom with the application as pattern **only when the callee is
  proven total** (termination `structural` or `nonrecursive`, §6.1). This gate
  is a soundness requirement: the defining equation of a non-terminating
  function can be inconsistent (e.g. `f x = f x + 1` ⟹ `∀x. f(x) = f(x)+1`,
  which is UNSAT), and an inconsistent axiom lets the solver discharge every
  goal by ex falso — certifying false properties and, through the lemma
  library, poisoning every dependent. A non-total recursive callee is therefore
  left uninterpreted with no defining equation: sound, merely weaker (goals that
  needed its definition return `unknown`). Registration is EAGER and the
  totality gate governs only the ASSERT: every recursive callee is declared
  and its body translated at first touch regardless of totality — so a
  non-total callee's own callees get declared too. This is byte-visible in
  the script fixtures as orphan `declare-fun`s (`fn_rle_expand` in the
  rle-encode goldens arrives through non-total `rle-decode`'s body). If this
  eager body translation reaches an operator EXCLUDED from translation (see the
  exclusion list below), the callee's body cannot be fully registered, and the
  direct-attempt script is NOT emitted for any property whose goal triggers it:
  the property is recorded unprovable with no script, and its line is ABSENT
  from `prove/scripts.txt`. The verdict is unchanged — the callee is
  uninterpreted, so the goal would return `unknown` from an emitted script
  anyway. (Until #71 this rule's canonical witness was a decimal `show` over
  `Int`, which recurses on `n / 10`. That example is now OBSOLETE: `/` and `%`
  over `Int` translate, and `show-nat` consequently GAINS a script and proves.
  The rule still governs the operators that remain excluded, and it is
  witnessed again: `excluded-witness.reaches-excluded-op`
  (examples/exclusion.oath) reaches a PARTIAL APPLICATION through a non-total
  callee's body, so its line is ABSENT from `prove/scripts.txt` while its
  sibling `independent-of-exclusion` emits one — pinning both the suppression
  and the fact that it is PER GOAL, not per definition. Do not delete that
  definition to tidy the corpus; it looks pointless precisely when it works.) Additionally, a property already
  refuted by deterministic testing (§4) is never recorded as proven even if the
  solver reports it valid — the concrete counterexample governs.
- `match` translates to tester/selector ite-chains.
- **`/` and `%` over `Int` (normative, #71).** The kernel's `/` truncates toward
  zero and its `%` takes the DIVIDEND's sign (Go `big.Int` `Quo`/`Rem`), whereas
  SMT-LIB's `div`/`mod` are Euclidean (`0 ≤ (mod a b) < |b|`). They agree when
  the dividend is non-negative and differ otherwise, so `div`/`mod` MUST NOT be
  emitted directly — that would prove a different theorem. They are instead
  DEFINED in terms of them. A kernel translating an `Int` `/` or `%` MUST emit
  these two definitions, verbatim and exactly once each, before first use, and
  translate `(/ a b)` to `(oath_tquo A B)` and `(% a b)` to `(oath_trem A B)`:

  ```
  (define-fun oath_tquo ((a Int) (b Int)) Int
    (ite (>= a 0) (div a b)
      (ite (= (mod a b) 0) (div a b)
        (+ (div a b) (ite (> b 0) 1 (- 1))))))
  (define-fun oath_trem ((a Int) (b Int)) Int
    (ite (>= a 0) (mod a b)
      (ite (= (mod a b) 0) 0
        (- (mod a b) (ite (> b 0) b (- b))))))
  ```

  For `b ≠ 0` this is exactly the kernel's semantics: it is the unique `(q, r)`
  with `a = b·q + r`, `|r| < |b|`, and `r` sharing `a`'s sign or zero — which is
  machine-checkable, and `oathrs`'s conformance run is expected to reproduce the
  emitted bytes rather than re-derive the algebra.

  **Division by zero is deliberately left unconstrained.** In the kernel `/` and
  `%` by zero are ERRORS — the operations are partial — so there is no value to
  model. SMT-LIB leaves `div`/`mod` by zero unspecified, and the definitions
  above inherit that, making the translated term an arbitrary fixed value there.
  This is the SOUND direction: a property whose truth depends on the result of
  division by zero simply will not prove, because the solver may choose any
  value. A kernel MUST NOT "helpfully" pin a zero-divisor result (e.g. to 0);
  doing so would prove properties the kernel's own evaluator cannot run.

  Emit the definitions ONLY when an `Int` `/` or `%` is actually translated, so
  scripts for goals that use neither are byte-identical to those emitted before
  this rule existed. Two placement details are BYTE-significant, hence normative:
  - **Both, together, on first use of either.** Translating an `Int` `/` emits
    `oath_trem` as well, and vice versa. A kernel MUST NOT emit only the operator
    it happens to need.
  - **At the point of first use, not hoisted.** The pair is appended to the
    DECLARATION stream at the moment the first `Int` `/` or `%` is translated, so
    it sits after whatever declarations were already accumulated and before those
    that follow. A kernel MUST NOT float them to the top of the script.
  - **Operands first.** Within the triggering application itself, the OPERANDS are
    translated before the pair is appended — so any declaration first touched by
    an operand precedes the two definitions. (This is forced for `/`, which is
    numerically overloaded: the `Int` case is not known until operand 0's sort
    is. `%` is statically `Int`-only per §2.1 and could in principle be
    pre-scanned, so the ordering is stated rather than left to inference.)
  - **The code fence above is INDENTED for markdown; "verbatim" means the
    DEDENTED text.** Each definition is `\n`-terminated with no blank line
    between them. A kernel that copies the leading two spaces literally will fail
    every affected hash, and because `prove/scripts.txt` stores only sha256 there
    is no expected text to diff against — so this is called out explicitly.
- **Excluded, permanently or pending**: partial application; lambda values in
  argument position; `hmac-sha256` and `bytes-eq-ct` (§1, the trusted crypto
  boundary — permanently, by design rather than pending). Note the exclusion
  bites on two distinct paths: eager registration of a non-total recursive
  callee (above), and — for a NONRECURSIVE definition, which is inlined — the
  excluded operator landing directly in the goal. Both yield the same outcome:
  no direct-attempt script, the property recorded `tested`, its line absent from
  `prove/scripts.txt`. Note `/` over `Rat` (exact real division) and `/` over
  `Float` (IEEE `fp.div`) are NOT excluded — both translate faithfully
  (§7.1), so rational division-inverse and float division laws are provable.
- Proof search: direct (assert negation, check-sat), then structural
  induction on each datatype-typed binder in order — one subgoal per
  constructor, induction hypotheses for datatype-recursive fields with all
  other binders universally generalized.
- Lemma library: proven properties of transitively referenced definitions,
  and previously proven properties of the definition itself, are asserted
  as axioms — a property is never an axiom in its own proof.
- `sat` on a quantifier-free direct attempt is a refutation (report the
  model); `sat`/`unknown` otherwise is merely "unproven".
- Integers are unbounded on both sides — the solver reasons over ℤ and the
  kernel's `Int` is arbitrary precision — so proofs hold without an overflow
  caveat.

### 7.1 SMT-LIB generation details

- Z3 is invoked as `z3 -in`. The per-attempt budget and the disposition of any
  non-verdict output (process failure, stderr-only output, output not beginning
  with `sat` or `unsat`, or a wall-cap hit) are governed EXCLUSIVELY by §7.2's
  **Deterministic proof budget (normative)** and **Attempt validity (normative,
  #29)** rules. This subsection adds no timeout of its own and no alternate
  outcome mapping.
- SMT identifiers are produced by replacing every character outside
  `[A-Za-z0-9]` with `_`. This is not guaranteed collision-free; fixture
  coverage must include collision-prone metadata names before relying on such
  names in a public store.
- Negative integer literals render as `(- N)`. Non-negative integers render in
  decimal.
- `Rat` translates to the SMT sort `Real` (Z3's linear real arithmetic is a
  complete, decidable theory — the reason `Rat` is a primitive rather than a
  structural datatype). A rat literal `num/den` renders as `(/ NUM DEN)` with
  a negative numerator rendered `(- N)` as above; `0/1` is `(/ 0 1)`. The
  numeric-overloaded prims propagate the operand sort: `+ - * neg` over `Real`
  stay `Real`, `< <=` yield `Bool`, and `/` over `Real` is admitted (exact
  real division), translated directly — unlike `/` over `Int`, which is
  admitted through the truncation bridge given above.
- `Float` translates to the SMT sort `Float64` = `(_ FloatingPoint 11 53)`
  (Z3's float theory, FPA, is decidable — the reason `Float` is a primitive).
  A float literal renders as `(fp (_ bvS 1) (_ bvE 11) (_ bvM 52))` from its
  exact canonicalized bits (sign, 11-bit exponent, 52-bit mantissa) — no
  rounding, one literal per value. Over `Float` operands the prims translate to
  FPA: `+ - * /` to `(fp.add RNE …)`/`(fp.sub RNE …)`/`(fp.mul RNE …)`/
  `(fp.div RNE …)` (round-nearest-even), `neg` to `(fp.neg …)`, `< <=` to
  `(fp.lt …)`/`(fp.leq …)`. Structural `==` over `Float` is SMT `=` (Leibniz —
  `NaN = NaN`, `+0.0 ≠ -0.0`), matching kernel identity; the `fp-eq` primitive
  is IEEE `(fp.eq …)`. `/` over `Float` is admitted (total IEEE division),
  translated directly rather than through the `Int` truncation bridge.
- Numeric conversions translate on their total, exact directions: `to-rat` of
  an `Int` is `(to_real N)` → `Real`; `to-float` of an `Int` is
  `((_ to_fp 11 53) RNE (to_real N))` and of a `Rat` is `((_ to_fp 11 53) RNE
  R)` → `Float64`; `floor` of a `Rat` is `(to_int R)` → `Int` (SMT `to_int` is
  floor). The `Float`-source conversions `to-rat`/`floor` are PARTIAL (NaN/inf
  have no rational/integer) and are EXCLUDED from translation.
- SMT string literals double `"` characters inside the SMT string. Other
  string escaping must match SMT-LIB accepted literal syntax and the examples
  corpus.
- Function types translate to array sorts `(Array dom cod)` and application of
  function values translates to nested `select`.
- Record sorts are named `Rec_<field>_<sort>...` in canonical field order and
  declared as single-constructor datatypes. Field selectors are
  `mk_<recordSort>_<field>`.
- **THE NAMING ALIAS — the one name every symbol below is derived from.**
  A name is per-OBJECT metadata and an object may be bound under SEVERAL names
  (§8.1), so "the metadata definition name" does not by itself denote one
  string. THE NAMING ALIAS OF A STORED OBJECT IS THE LEXICOGRAPHICALLY LEAST
  NAME CURRENTLY BOUND TO ITS HASH, compared bytewise over the name as
  published, BEFORE sanitization; if NO name is currently bound to that hash —
  reachable for a superseded dependency — it is the object's own stored
  metadata name, so the rule is total. Where a rule below derives a symbol from "the
  metadata definition name", "the constructor metadata" or any other naming
  field, it means THAT alias's record and never whichever alias a kernel's
  by-hash index happens to hold. ALL name-derived components of one object's
  declaration come from that ONE record: taking a sort name from one alias and
  its constructor names from another would emit a declaration no alias
  describes.

  This is forced by the same argument as §6's analysed parameters, one layer
  out. Two names declaring one object are one hash, so a kernel keying a symbol
  on the alias it happens to hold emits SCRIPT BYTES determined by nothing but
  the order the aliases were published in — and §7.2 fixtures those bytes.
  Choosing the least name makes the symbol a function of the object's live NAME
  SET rather than of publication order.

  **WHAT THIS DOES AND DOES NOT MAKE SCRIPT BYTES A FUNCTION OF.** It does NOT
  make them a function of the hash. Binding a new alias that sorts earlier, or
  repointing the least one away, changes the naming alias and therefore the
  bytes, while the object and every verdict about it are unchanged. Script
  bytes are a function of (the definition, the live name set, the solver
  version, the rlimit) — so §10's byte comparison is between kernels reading
  the SAME store, and a script hash is never evidence of identity. A symbol
  carries no meaning beyond its script: renaming one consistently throughout a
  script leaves an alpha-equivalent problem, which is why this rule is free to
  fix a convention rather than obliged to encode identity.
- Data sort names start with the naming alias's sanitized definition name plus
  sanitized type-argument sorts. Constructor names are that same alias record's
  sanitized constructor metadata plus `_` plus the data sort name. Selector
  names are `<constructor>_<fieldIndex>`.
- Declared function symbols are `fn_` plus the naming alias's sanitized
  definition name plus sanitized type-argument sorts, `_`-joined
  (`fn_length_Int`; monomorphic `fn_spin`). The prefix keeps function symbols
  from colliding with sort or constructor names under sanitization.
- Byte form of a constructor declaration: `(<ctor> <selectors...>)` with
  selectors space-joined after a leading space — a NULLARY constructor
  therefore renders with a trailing space, `(Nil_List_Int )`. Scripts are
  byte-fixtured (§7.2), so this detail is normative.

### 7.2 Calls, lemmas, and induction

- Calls must be fully applied. Partial application and over-application are
  outside the provable fragment.
- Non-recursive callees are inlined by beta-reducing through their top-level
  lambda spine after type substitution.
- Recursive callees are declared with `declare-fun`; their defining equation is
  asserted as a quantified axiom over the top-level parameters. The pattern is
  the full function application, EXCEPT for a callee whose termination verdict is
  `measure` (integer-counter recursion, §6.1.1): its axiom is asserted with NO
  pattern. An integer-recursive pattern would E-match without bound — `f(n)`
  instantiates `f(n-1)` instantiates `f(n-2)`…, with none of the datatype
  acyclicity that halts the descent for structural recursion — so any goal
  mentioning the function would diverge. Pattern-free, the solver falls back to
  model-based instantiation, which terminates and discharges both the function's
  direct laws and the recursion-induction obligations (§7.2). This is part of the
  current proof fragment and must be treated as trusted proof-kernel behavior by
  a conforming implementation.
- `self` inside a property means the definition under proof and is translated
  the same way as a call to the definition's hash.
- Candidate-lemma closure: the transitive dependency closure of the
  definition under proof, where a definition's dependencies are EVERYTHING
  its body AND its properties reference — uniformly, at the seed and at
  every traversal step (a dependency's own properties extend the closure).
  Traversal order is irrelevant: only MEMBERSHIP matters, because
  candidates are collected first and then translated in ascending
  (definition-hash, property-index) order. For every function member,
  metadata `proven_props` indices contribute candidates.
- A candidate lemma whose formula fails to translate is skipped, but
  declarations and axioms already accumulated by the partial translation
  REMAIN in the context — there is no rollback. This is deterministic
  (canonical candidate order) and byte-visible in the script fixtures: a
  script may declare sorts or functions that no surviving assertion
  mentions (`Option_Int` in the q-drop goldens arrives this way).
- Previously proven properties of the definition itself are also lemmas, tagged
  by property index. A property's own lemma is excluded while proving that
  property. A property proven earlier in the same `prove` run becomes a lemma
  for later properties.
- **Self-lemma availability is a TWO-LEVEL fixpoint, not a single ordered
  pass.** Inner level (growth): within a run, iterate proving (each
  property's lemma set = every *other* proven property of the definition,
  whether proven earlier in this pass or in a prior one) until no new
  property proves. Attempts proceed in ascending property-index order, and
  an in-run proof joins the lemma set IMMEDIATELY (available to the next
  attempt of the same pass, not deferred to the next pass) — this
  Gauss-Seidel path is normative, not just the stability criterion: when
  several self-consistent states exist, the path from the start state
  selects which one is reached, so two kernels must walk the same path. A single declaration-order pass is insufficient — the
  canonical witness is `reverse`: `involution` (index 0) is provable only
  with `antidistributes-over-append` (index 1) as a lemma, so it proves on
  the second iteration. (Found by independent implementation: a literal
  one-pass reading yields 188/189 conformance.)
  Outer level (RUN STABILITY, normative): the recorded `proven_props` MUST
  be a fixpoint of the whole-run map F(S) = the proven set produced by
  running the inner fixpoint with S as the recorded state. Growth alone is
  not enough, because a budget-limited solver is NON-MONOTONE in its axiom
  set: a property proven early in a cold run (small lemma set) is not
  necessarily re-provable from the final state — extra lemmas can divert
  the search into budget exhaustion. The corpus witness is `q-drop`:
  `drop-back-only` proves from `{drop-front-nonempty}` alone but NOT once
  `drop-empty` is also asserted, so a single cold pass records a proof the
  recorded state cannot reproduce, and the next run silently drops it —
  warm and cold runs land on different verdicts. A kernel MUST therefore
  iterate F until S = F(S) before recording (the reference bounds this at
  8 rounds and has never seen more than 3): every recorded proof is then
  re-derivable from exactly the state the store records, and warm/cold
  runs converge to the same self-consistent verdicts. Conformance
  outcomes (`prove/outcomes.json`) are the limit of F from the empty
  state. If a kernel's bound is reached with S still changing (S ≠ F(S)),
  no fixpoint was found and there is NO conformance outcome: the kernel
  MUST fail rather than record the non-fixpoint state, since "the recorded
  set MUST be a fixpoint of F" admits no exception for a truncated run. The
  bound is an implementation safety limit, not a licence to record a
  non-fixpoint — a corpus that legitimately needs more rounds requires a
  larger bound, never a recorded approximation.
- **Lemma relevance (normative).** A goal's *footprint* is the smallest set
  of definition hashes containing the definition under proof and every
  definition referenced by the property's binders and body, closed
  transitively through definition BODIES (a member's body references are
  members; props do not extend the footprint). Lemma admissibility: a lemma
  belonging to the definition under proof is admissible unconditionally
  (sibling lemmas are the self-lemma fixpoint's foundation — their proof
  chains may route through symbols the goal never mentions); a DEPENDENCY
  lemma is admissible iff its own definition and every definition its
  binders/body reference lie inside the footprint. Footprint membership
  and the admissibility test cover DATA definitions as first-class
  members, not only functions: a lemma whose only out-of-footprint
  reference is a data type is inadmissible (it would drag an unrelated
  datatype's declarations into the problem — the noise the filter
  exists to remove). This bounds each proof's
  axiom set by what the goal can reach instead of by the library's size
  (#25).
- **Author-supplied hints (normative, #67).** A definition's metadata MAY
  carry, per property index `pi`, a list of *hints*: references `(defHash,
  propIdx)` to proven properties of OTHER definitions. Hints are metadata
  only — they are NOT part of the object's canonical encoding (§1) and do not
  affect its hash; two objects differing only in hints are the same object,
  and hints merge on re-put like other verdict-adjacent facts. For the goal
  that is property `pi` of the definition under proof, a hinted lemma
  `(defHash, propIdx)` is admissible EVEN WHEN the footprint relevance test
  above would exclude it, PROVIDED `propIdx` is a currently-proven property of
  `defHash` (present in that definition's proven-property set). A hint whose
  target is unproven, falsified, or missing is INERT — never admitted. A
  hinted lemma MAY belong to a definition outside the goal's footprint (and
  outside the dependency closure); a kernel collects it as an additional lemma
  candidate, and its declarations enter the problem as any lemma's do.
  Admission is purely ADDITIVE: the admitted set is still the sibling and
  footprint-admissible lemmas, PLUS the proven hinted lemmas, emitted in the
  same canonical (defHash, propIdx) order; a hint never removes a lemma and
  never affects the lemma-free attempt (which admits none). Soundness is by
  construction — only already-proven facts are ever asserted, so a hint can
  make a true goal reachable within budget but can never make a false goal
  `unsat`; hints are a reachability lever over the same non-monotone solver,
  not a change to what counts as proved. A property proven with at least one
  hinted lemma in its admitted set, by a strategy other than the lemma-free
  attempt, is REPORTED as hinted (the method string carries a `(hinted)`
  suffix); this is a legibility annotation and does not affect the verdict.
  Two consequences of "additive" that a kernel MUST NOT get wrong:
  - **Set union, not concatenation.** If a hinted lemma is ALREADY an admissible
    candidate for the goal, the hint makes no difference: the lemma is asserted
    exactly ONCE, and the emitted bytes are identical to the unhinted script. A
    redundant hint is a no-op, never a duplicated assertion.
    CORPUS WITNESS (do not remove): `q-push.push-length` carries a hint naming
    `append.length-adds`, which that goal's footprint ALREADY admits. It exists
    solely to pin this rule in `prove/scripts.txt` — the hint is carried to every
    kernel through `prove/outcomes.json` (§10), and a kernel that concatenated
    rather than unioned would emit a second assertion and fail the byte oracle on
    that line. Without it the rule would rest on each kernel's own unit tests,
    which cannot catch the two disagreeing.
  - **A property is never its own lemma (soundness).** The rule that a goal's own
    property is excluded from its lemma set is absolute and is applied BEFORE
    hints: a kernel MUST discard any hinted lemma whose (definition hash,
    property index) IS the goal being proven, whatever the metadata says. Without
    this a hint could assert the goal as an axiom and "prove" anything, so this is
    a soundness requirement, not a preference. Hints naming the definition under
    proof are in any case redundant — sibling lemmas are already admissible
    unconditionally — and authoring tools SHOULD refuse to record one.
- **Attempt reuse within one property (normative, #98).** Several rules below
  say a kernel MUST ATTEMPT a strategy or subgoal, and a strategy sequence can
  build the SAME solver problem more than once for one property. Two ways, and
  each is NARROWER THAN IT FIRST LOOKS — stated at its true width because an
  overstated example sends an implementer looking for reuse that cannot occur:
  a ZERO-FIELD non-recursive constructor makes the lexicographic BASE subgoal
  byte-identical to the structural-induction one. The zero-field qualifier is
  load-bearing: script stability below names single-binder induction's field
  constants `f<fi>` and the lexicographic ones `g<fi>`, so a constructor WITH
  fields differs in every field-constant token and shares no key. Both kinds
  occur in this corpus, and no figure for either is recorded here: a count of
  them is a fact about the corpus, which `fixtures/` derives and prose rots.
  Separately, a goal with no admissible lemmas makes the lemma-free attempt
  byte-identical to the direct attempt — but that yields REUSE only where the
  two also share a budget, which is on an inductive-eligible goal; where the
  direct attempt runs at the full budget the bytes agree and the KEY does not.
  THE PERMISSION, AND ITS SCOPE. Fix one property and one execution of its
  strategy sequence; call that execution THE SEQUENCE. Within the sequence, a
  kernel MAY answer an attempt with an EARLIER VALID OUTCOME OF THAT SAME
  SEQUENCE, if and only if the two attempts have the same KEY.
  THE KEY IS THE TRIPLE (core script bytes, rlimit, solver version). The CORE
  SCRIPT BYTES are the script as script stability below defines it — the emitted
  script without the prepended runner options and without the appended telemetry
  commands. The RLIMIT is the one this section assigns that attempt; this section
  fixes every such value, so it is read off the strategy, never chosen. The
  SOLVER VERSION is a component like the others, and a kernel that cannot change
  solver within a sequence may omit it, because a constant cannot distinguish two
  attempts; a kernel that could change solver MUST carry it.
  Matching is PER SOLVER CALL, not per strategy: a multi-subgoal strategy matches
  subgoal by subgoal. Such a reuse SATISFIES the `MUST attempt` requirement it
  answers.
  EVERY KEY COMPONENT BINDS, AND THE BUDGET IS THE ONE THAT CATCHES A READER
  OUT: the reduced direct attempt and its full-budget fallback are
  byte-identical and are NOT one another's reuse, because their whole point is
  that the second may answer where the first ran out.
  THE SEQUENCE IS THE UNIT, AND IT IS NARROWER THAN "THE PROPERTY". The two-level
  fixpoint above may execute a property's strategy sequence again in a later
  round; that is a DIFFERENT sequence. Nothing here licenses answering an attempt
  of one sequence from an outcome of another — whether that other sequence
  belongs to a later round or to a different property. THE LEMMA-GROWTH GATE
  BELOW IS A SEPARATE PERMISSION WITH A DIFFERENT KEY, and this rule neither
  grants nor limits it: that gate skips a whole GOAL on an unchanged lemma set,
  where this rule answers ONE solver call on a matching key. A kernel may
  implement either, both, or neither.
  AN INVALID ATTEMPT (attempt validity, below) IS NOT AN OUTCOME. It MUST NOT be
  reused, and it MUST NOT be recorded under its key, so a later attempt at a key
  holding NO valid outcome MUST run — otherwise one environmental abort would
  suppress every duplicate after it. (The qualifier is what keeps this from
  contradicting the next sentence: where a valid outcome already stands, that
  outcome remains reusable and no rerun is owed.) It also does NOT displace anything: if a key already holds a valid
  outcome and a kernel nonetheless runs that key again and the run is invalid,
  the earlier valid outcome STANDS and remains reusable. An invalid attempt adds
  nothing and removes nothing. (Two DIFFERENT valid outcomes at one key cannot
  arise — that is the purity this permission rests on — so a kernel needs no rule
  for it and MUST NOT invent one that changes a verdict; failing loudly is a
  legitimate response to the impossible.)
  VALIDITY, NOT ACCEPTANCE, DECIDES WHAT MAY BE REUSED. Some strategies DISCARD
  an outcome they are not allowed to act on — the lemma-free attempt below
  accepts only `unsat` and discards everything else. Discarding governs what that
  attempt may CONCLUDE; it does not make the outcome invalid, and a discarded
  valid outcome is reusable at its key like any other. This changes nothing: a
  later attempt at that key would have obtained the same answer by running.
  A reuse makes no solver call, so it produces NO §7.5 cost record, in sharded
  mode as anywhere else; §7.5's requirement that repeated attempts be
  distinguishable is unaffected, since a reuse records nothing to collide with.
  **REUSE IS OPTIONAL, AND BOTH CHOICES ARE CONFORMANT.** It is licensed because
  the SOLVER's answer is a pure function of the key, so a reused outcome is the
  one a rerun would have produced.
  THAT DOES NOT MAKE THE TWO KERNELS' RECORDED STATE IDENTICAL, and the
  difference is worth stating rather than leaving to be discovered. Every rerun is
  a fresh exposure to attempt validity below: a duplicate the reusing kernel
  answers from a valid outcome may, on the rerunning kernel, hit the wall cap or a
  memout and be INVALID. So the rerunning kernel can report a property ABORTED
  where the reusing kernel records a verdict. That is not a divergence between
  them — it is the environmental boundary attempt validity already draws, which is
  why a conformance re-derivation reports an aborted property as environmentally
  inconclusive rather than as a mismatch. Reuse moves that boundary toward FEWER
  environment-dependent records, and it never invents a verdict, since it only
  replays an outcome the solver actually produced.
  THAT EXCUSE COVERS THE ABORTED PROPERTY AND NOT ITS SIBLINGS, which is worth
  stating rather than leaving to be found. An aborted property that has NEVER
  BEEN PROVEN contributes no lemma (a carried-forward proof still does — run
  stability below), so a SIBLING that was itself validly attempted may be
  recorded unproven on the aborting run and proven on a run that did not abort.
  THAT IS A REPRODUCIBILITY FACT ABOUT TWO RUNS, AND IT ADDS NOTHING TO THE
  CARRY-FORWARD CAVEAT BELOW — the claim is about the SIBLING and no wider.
  The sibling records UNPROVEN, so it contributes no recorded proof for
  self-certification to re-derive; and where the aborted property carries a
  proof, that proof's lemma is in the final set, so the sibling is unaffected in
  that case too. Whatever the carried proof itself does to self-certification is
  the existing modulo-aborted-properties caveat, unchanged by any of this. The
  sibling's own verdict is recorded normally under attempt validity above and
  compared exactly by §10; nothing here licenses withholding it.
  This is not created by
  reuse: it is the pre-existing consequence of an abort suppressing a lemma, and
  it is reachable by any two kernels that abort differently. Reuse only changes
  how OFTEN a duplicate is exposed to it. So the honest claim is the narrow one —
  reuse never invents a verdict — and NOT that two kernels choosing differently
  must record identical outcomes.
  The key determines an outcome across sequences too, so WIDER REUSE WOULD BE
  EQUALLY SOUND and is not declared wrong here; it is simply not what this rule
  licenses, and a kernel wanting it needs a rule that says so rather than an
  extension of this one.
- **Lexicographic induction (normative).** When single-binder induction
  fails, kernels MUST attempt lexicographic induction on each ordered pair
  (i, j) of distinct datatype-sorted binders, in ascending (i, j) order,
  accepting the first pair whose subgoals all discharge. For each
  constructor c of binder i's datatype: if c has no recursive fields, one
  subgoal with i := c(fresh fields) and every other binder at its goal
  constant, no hypotheses; otherwise, for each constructor c' of binder
  j's datatype, one subgoal with i := c(fresh), j := c'(fresh), under
  hypotheses (a) for each recursive field x of c: the property with
  i := x and every other binder universally generalized, and (b) for each
  recursive field y of c': the property with i pinned to the SAME
  c(fresh) value, j := y, and remaining binders generalized. Sound by the
  lexicographic subterm order. (The corpus witness is merge, whose
  recursion shrinks either argument.)
- **Recursion induction (normative, #56).** When structural and lexicographic
  induction fail and the definition UNDER PROOF is `measure`-total (§6.1.1), a
  kernel MUST attempt induction along that function's OWN recursion. First map
  the property's binders to the function's inputs, choosing the FIRST applicable:
  - CONSTRUCTOR case (#57): the function has ONE parameter of a single-constructor
    datatype whose field sorts equal the property's binder sorts (the law applies
    the function to `(ctor b0 b1 …)`, as `length (rle-expand (Run n v)) = n`).
    Bind that parameter to `(ctor b0 b1 …)`; a site's recursive argument is then a
    datatype value, and IH binder `j` is substituted by `(selector_j A_s)` where
    `A_s` is that single argument.
  - POSITIONAL case: otherwise, if the property has at least `dParams` binders
    (`dParams` = the function's ANALYSED ARITY, §6 — the leading `lam` spine's
    length, never the declared parameter list), the leading binders ARE the
    parameters;
    IH binder `j` (`j < dParams`) is substituted by the argument `A_s[j]` passed
    at position `j`, and binders at index `≥ dParams` are left generalized.
  If neither applies, skip. Walk the function body — exactly as §6.1.1 collects
  self-call sites, over the mapped binder constants — to recover every self-call
  SITE: its path guard `G_s` (the conjunction of `if`-conditions reaching it,
  `true` if none) and its recursive argument(s). Skip if the walk cannot fully
  analyze the body or finds no site. Then discharge, all `unsat`:
  (a) BASE — the goal under `(assert (not G_s))` for EVERY site (the complement
  of the recursive region — where no self-call fires);
  (b) STEP — GROUP the sites by their guard `G_s` (in first-seen order), and for
  each group prove the goal under `(assert G_s)` together with the induction
  hypothesis `(assert IH_s)` of EVERY site in the group, where `IH_s` is the
  property with each binder substituted per the mapping above (the property at
  that recursive call's arguments — a point of strictly smaller measure). A
  function with several recursive calls on one path (`fib`'s `fib(n-1)` and
  `fib(n-2)`) thereby gets all their hypotheses at once; a single-recursive-call
  function has one site per guard, so its obligation is unchanged.
  Sound by well-founded induction on the measure the function is total by: the
  recursive arguments strictly decrease it, so a false property fails either the
  base (false off the recursion) or some step (false where its smaller-measure
  hypothesis holds). This subsumes single-counter induction and also reaches a
  counter that INCREASES toward a bound. Each obligation runs at the reduced
  budget `(set-option :rlimit 4000000)` under model-based instantiation on the
  pattern-free `measure` axiom. Corpus witnesses: `replicate.length-is-n`
  (`length (replicate n x) = n`, decreasing counter) and `range.length-is-span`
  (`length (range lo hi) = hi − lo`, increasing counter, measure `hi − lo`).
- **Deterministic instantiation (normative).** z3's search is non-monotone in its
  axiom set, and on COMPOSED RECURSION — a recursive observer applied to the result
  of a recursive transformer over the induction binder — the quantified
  defining-equation axioms need not e-match to a proof at any budget. So on EACH
  constructor subgoal of single-binder structural induction (above), BEFORE the
  quantified subgoal attempt, a kernel MUST first attempt that subgoal with the
  quantified defining-equation axioms of a selected set of functions REPLACED by
  ground instances of those equations, at the reduced budget
  `(set-option :rlimit 4000000)`. Only `unsat` is accepted — it discharges the SAME
  negated subgoal from a SUBSET of the premises (finitely many ground instances in
  place of the universally quantified equation, which entails them), so it is sound;
  the recorded method is `induction on <binder>`, indistinguishable from the
  quantified path. Any other result is DISCARDED and the constructor subgoal
  proceeds to the unchanged quantified attempt, so no goal that discharges without
  this strategy can regress.

  The selection is STRUCTURAL and TOTALITY-GATED. Scanning the property body, a
  kernel identifies each COMPOSITION `g(f(b_i))`: a one-argument function `g` (the
  observer) applied to a one-argument function `f` (the transformer) applied to the
  induction binder `b_i`, where BOTH `f` and `g` are recursive functions the kernel
  has proven total (§6.1) and therefore axiomatizes. A non-total function has no
  equation to instantiate and yields no composition; a body with no such composition
  yields no attempt. For each composition and each constructor `C` with fresh field
  constants `x0..xn` (the subgoal binds `b_i := (C x0..xn)`), a kernel emits exactly
  these ground instances — each the function's defining equation specialized to the
  named argument, which is a selector-on-constructor identity applied structurally,
  never a fresh axiom:
  - `f((C x0..xn))` — `f`'s equation at the constructed value;
  - `g((C x0..xn))` — `g`'s equation at the constructed value;
  - `g(R)`, where `R` is the RIGHT-HAND SIDE of the first instance as the kernel
    translates it (with non-recursive callees inlined, per §7.2's inlining rule) —
    the observer at the transformer's RESULT;
  - `g((f xi))` for every RECURSIVE field `xi` of `C` — the terms the induction
    hypotheses `g(f(xi)) = g(xi)` already speak about.
  Each instance is the function's single defining equation SPECIALIZED to its
  argument and translated by the ordinary rules (§7.1): when the body is a `match`
  directly on its parameter and the argument is a constructor application, the
  right-hand side is the selected arm with the constructor's fields substituted;
  otherwise it is the whole body translated at the argument (a tester/selector `ite`
  chain). Both denote the same equation — the fold is a convenience, not a
  precondition — so a composition is attempted whatever the shape of `f` and `g`, and
  yields no instances (proceeding to the quantified attempt) only if some required
  instance is UNTRANSLATABLE. A composition is identified by the two functions AND
  their type arguments: the same polymorphic pair at two instantiations is two
  compositions, each instantiated at its own monomorphization. The quantified axioms
  of `f` and `g` are OMITTED from this attempt's script (the instances replace them),
  and every OTHER function keeps its quantified axiom; every other declaration, the induction hypotheses, and the negated subgoal
  are exactly as in the quantified attempt. Instances are emitted in the order above
  with duplicates dropped (so a `g = f` composition, e.g. `reverse (reverse xs)`,
  collapses its first two instances), and this attempt's script is not pinned across
  kernels, so instance order relative to the hypotheses carries no conformance
  weight — only the VERDICT does. SOUNDNESS is the totality gate and nothing else: `f(t) = body(t)` is a
  theorem only where `f` is defined, so a partial function's equation at an undefined
  point would assert a falsehood — a kernel MUST instantiate only equations of
  functions it has proven total. This attempt is NOT pinned in `prove/scripts.txt`;
  like every induction-phase script it is compared across kernels by the VERDICT it
  produces, not byte-for-byte. (Corpus witnesses: `opt.preserves` and
  `commute.preserves` in examples/optimizer.oath, whose `Mul` subgoals exhaust the
  full budget quantified and discharge in a few thousand rlimit instantiated; the
  wrong-transform control in the reference test suite returns `sat`, so the schema
  proves rather than fabricates.)
- **Deterministic proof budget (normative).** The per-goal budget is z3's
  resource limit — `(set-option :rlimit 400000000)`, PREPENDED BY THE RUNNER
  ahead of the core script and therefore outside the hashed bytes (script
  stability below), not part of the emitted script itself — not wall-clock time:
  same script + same solver version + same rlimit yields the same outcome on any
  machine. A wall-clock safety cap
  (600s) exists only to contain pathological environments; a kernel whose
  wall cap fires before rlimit exhausts on a goal MUST NOT record an
  outcome for that goal — recording "unknown" on a cap hit smuggles
  machine-dependence back in (a goal that proves at minute four on one
  machine would be silently unproven on a slower one). Scope is PER GOAL,
  not the whole run: a cap hit INVALIDATES that goal's attempt and is
  handled by the per-property invalidity rule below (#72) — the goal is
  reported aborted with its standing verdict unchanged, and its siblings
  record normally.
  The cap must sit far above any legitimate budget exhaust: burning the
  full rlimit on quantifier-heavy goals takes minutes of wall time, which
  is why the cap is 600s and not lower. (History: the cap was first set at
  180s, and the reference kernel recorded cap hits as unknown; the blind
  Rust kernel implemented invalidation correctly from this text and its
  exit-on-cap fired on hardware where the reference had been quietly
  recording — cross-kernel conformance catching the reference violating
  its own spec.)
- **Lemma-free first attempt (normative, #53).** Before any other strategy, a
  kernel MUST attempt the goal with its declarations and defining-equation
  axioms but **no lemma library**, at the reduced budget
  `(set-option :rlimit 4000000)`. Only `unsat` is accepted from this attempt —
  it proves the goal from strictly fewer premises, which is sound — and it
  records the method as direct. Any other result (including `sat`) is
  DISCARDED and the goal proceeds through the unchanged strategies below, so
  the recorded outcome is the UNION of lemma-free and the existing search: no
  property provable before can regress. Rationale: a budget-limited solver is
  non-monotone in its axiom set, and the effect is severe enough to decide
  verdicts, not merely speed. The corpus witness is `q-peek.peek-is-head`,
  which discharges at 2,294 rlimit with no lemmas and does NOT terminate
  within the full 400000000 once its twelve *legitimately relevant* lemmas are
  admitted — the relevance filter is not at fault; the axiom COUNT is.
  Lemma-free successes cost milliseconds, so the reduced budget catches them
  while failing fast for goals that genuinely need their chain (`sort` does
  not prove lemma-free and reaches its verdict through the strategies below).
  Because the lemma-free script omits the lemma block, it is NOT the script
  pinned by `prove/scripts.txt`; the canonical with-lemmas direct-attempt
  script is unchanged and is still what the byte oracle hashes. To be precise
  about WHAT is omitted: only the lemma `(assert …)` lines are dropped. The
  declaration and defining-equation-axiom streams are emitted UNCHANGED — a
  kernel MUST still perform lemma translation for its declaration side effects,
  so a lemma-free script may legitimately carry orphan declarations for sorts
  or functions that only a now-omitted lemma mentioned. Shrinking the
  declaration stream to the goal's own footprint is NOT conformant: it changes
  which symbols exist and, under a budget, can change outcomes.
- **Lemma-free structural-induction subgoal (normative, #211).** Before the full
  attempt on each STRUCTURAL-induction subgoal — the per-constructor subgoals of
  induction on a single datatype binder — and BEFORE the deterministic-
  instantiation preview below, a kernel MUST attempt that subgoal with its
  declarations, its defining-equation axioms and its induction hypothesis, but
  **no lemma library**, at the reduced budget `(set-option :rlimit 4000000)`.
  Only `unsat` is accepted — it discharges the subgoal from strictly fewer
  premises, which is sound — and the subgoal is then treated as discharged. Any
  other result (including `sat`, which under a case split is not a refutation)
  is DISCARDED and the subgoal proceeds to the unchanged full attempt, so the
  recorded outcome is again the UNION: no property provable before can regress.
  A wall-cap hit here is NOT recorded as an invalid attempt, for the same reason
  as the deterministic-instantiation preview: the attempt is optional, the full
  attempt runs regardless, and that attempt's own validity governs the negative
  case. Rationale: this is the SAME non-monotonicity the lemma-free first
  attempt addresses, applied where it decides more outcomes. The first attempt
  is made on the WHOLE goal — but a goal with a datatype binder is
  inductive-eligible precisely because it is expected to need induction, so its
  direct attempt is usually futile and the probe is spent where it cannot help,
  while the subgoals that would benefit never receive it. The corpus witness is
  `insert.commutative`, whose `Cons` subgoal carries five admissible lemmas
  about `length`, `is-sorted` and `count` while the subgoal is about two nested
  `insert` applications: with them it costs 586,960 rlimit under one solver
  version and does not terminate within 50000000 under another; with the lemma
  block dropped it discharges at 25,918 and 27,211 respectively. To be precise
  about WHAT is omitted: only the lemma `(assert …)` lines are dropped. The
  induction-hypothesis assert, the field declarations introduced for the
  constructor, and the declaration and defining-equation-axiom streams are
  emitted UNCHANGED, for the same reason given above — shrinking the declaration
  stream is not conformant. Like every induction-phase script, this one is not
  pinned in `prove/scripts.txt`; it is compared across kernels by the VERDICT it
  yields, not byte-for-byte.

  Six further obligations, each stated because an independent implementation of
  an earlier draft had to INFER it:

  - **ORDER against the preview below is FIXED, and it is not a free choice.**
    Both say "before the … attempt" and both anchor on the same full attempt, so
    neither "first" ordered them against the other. Verdicts are identical
    either way — both accept only `unsat` and both discharge the same subgoal —
    but the solver-call count and the §7.5 emission are not, so two conformant
    kernels would differ observably. This probe runs FIRST. The choice is
    measured rather than aesthetic: it is unconditional and discharges most
    structural subgoals in milliseconds, while the preview fires only where a
    composition exists, so probing first does strictly less total work.
  - **PER SUBGOAL, not per phase.** A kernel probes and fully attempts one
    constructor subgoal before probing the next. Probing every constructor
    up-front is NOT conformant: it changes the emitted record set and makes
    calls a kernel that fails an earlier subgoal never needs.
  - **NO invalidity condition of this attempt taints the property**, not only a
    wall-cap hit. §7.2's attempt validity has four (wall cap, missing telemetry,
    memout, cancellation below budget) and an earlier draft named one, leaving a
    literal reader free to let a probe memout invalidate a goal the full attempt
    then proved. This attempt is optional; the full attempt's own validity
    governs the negative case, for every condition.
  - **The recorded method is that of the strategy that would otherwise have
    discharged the subgoal** — `induction on <binder>`, indistinguishable from
    the quantified path, exactly as the preview below records. The probe is not
    a separate method.
  - **Its §7.5 label MUST distinguish it from the full attempt on the same
    subgoal.** §7.5 requires a property's attempts to be distinguishable, and
    probe and full attempt share `(binder, constructor)` — so reusing the
    quantified attempt's label is not conformant.
  - **It runs even when the admissible set is EMPTY**, where the probe script is
    byte-identical to the full attempt's and only the budget differs. The
    obligation is unconditional, and §7.2's attempt reuse does not collapse the
    two because its key includes the rlimit. A kernel MAY NOT skip the probe on
    that ground. Note the cost this implies: on a goal the probe does not
    rescue, a kernel buys one extra reduced-budget call per structural subgoal.

  Hinted lemmas (#67) are dropped with the rest — "only the lemma `(assert …)`
  lines" means all of them — so `oath hint` has no effect on this attempt. SCOPED DELIBERATELY: this clause binds structural
  induction only. The lexicographic and recursion-induction schemes emit their
  own subgoals and are NOT covered, because the corpus evidence above is from a
  structural subgoal and extending an outcome-affecting MUST past its evidence
  would oblige every kernel to a search this one has not measured. Widening it
  is a separate change with its own witness.
- **Direct-attempt budget on inductive-eligible goals (normative, #50, #56).** A
  goal is INDUCTIVE-ELIGIBLE if it has at least one datatype-typed binder (a
  candidate for structural/lexicographic induction) OR at least one `Int`-typed
  binder (a candidate for recursion induction, #56). Such a goal runs its
  DIRECT attempt at the reduced budget `(set-option :rlimit 4000000)`; its
  structural and lexicographic induction and the fallback below use the full
  `400000000` — except the recursion-induction obligations themselves, which are
  reduced-budget (above). A goal with no datatype-typed and no `Int`-typed binder
  runs its single direct attempt at the full budget.
  The direct attempt on an inductive-eligible goal is almost always futile
  (the goal needs induction) yet at the full budget burns minutes of wall
  time before failing; every direct proof that SUCCEEDS in the corpus consumes
  under ~3K rlimit. IN THIS CORPUS, therefore, the reduced budget has never
  changed a direct success — it only fails a futile attempt ~100x faster. That
  is a measurement over the exhibits this project chose, NOT a property of the
  budget scheme: a goal needing between the reduced and the full budget is
  admitted by these rules and would be answered only by the fallback below,
  which is why the fallback exists and why its attempt is keyed separately from
  the reduced one (attempt reuse, above). To preserve the budget-part-of-identity
  invariant, after structural and lexicographic induction both fail the kernel
  MUST retry the direct attempt at the FULL budget (the fallback); a goal
  provable only by heavy direct search thereby keeps its verdict, and the
  recorded outcome is identical to a kernel running a single full-budget
  direct attempt. The direct-attempt SCRIPT is byte-identical at either budget
  (the rlimit is a runner option outside the hashed core, above), so
  `prove/scripts.txt` and the emitted script texts are unaffected.
- **Attempt validity (normative, #29).** The wall cap is one instance of a
  general rule: a non-verdict (anything other than `unsat`/`sat`) is an
  OUTCOME only when the solver's own telemetry proves the attempt was
  deterministic. The runner appends `(get-info :rlimit)` and
  `(get-info :reason-unknown)` after the core script (outside the hashed
  bytes, like the prepended options), and an attempt is VALID only when
  BOTH infos parse and the reason is
  deterministic: either a genuine budget exhaust (`"canceled"` with
  consumed rlimit ≥ the budget; z3 overshoots by a few units) or a solver
  incompleteness give-up (any NON-EMPTY, non-canceled, non-memout
  reason — a pure function of the script). A BLANK reason on a
  non-verdict invalidates: the rule demands positive telemetry, and an
  empty string is absence of evidence. The opt-in memory bound is passed
  to `memory_max_size` verbatim in MEGABYTES (z3's unit). Note the two
  distinct memory failure modes: a bound below z3's arena reservation
  kills the process before any telemetry (caught by missing-telemetry),
  while a bound tripped mid-search yields a clean `memout` reason —
  both invalidate. Missing telemetry means the process died
  mid-attempt (crash, kill); `memout` means the memory bound fired; and
  `"canceled"` below budget means something external canceled — all three
  are the ENVIRONMENT talking, and recording them as unproven would make
  verdicts depend on RAM and signals. (Empirical origin: during the #17
  settles, z3 segfaulted under memory pressure at ~21GB per attempt and
  the reference recorded the deaths as unproven — found via macOS crash
  reports, not via any in-band signal, which is exactly why the rule
  demands positive telemetry.) A solver memory bound
  (`memory_max_size`) is OPT-IN environment policy, never a default and
  never outcome-determining: z3 counts its upfront arena RESERVATIONS
  (tens of GB on quantifier-heavy goals) against the bound, so any value
  below the reservation instantly memouts attempts that would have run
  fine. Environments that prefer a clean memout invalidation over an
  OS-level death may set it (reference: `OATH_PROVE_MEMORY_MB`); the
  missing-telemetry clause catches the OS-death case regardless.
  GRANULARITY: an invalid attempt yields NO EVIDENCE — it does not by
  itself end the run. `unsat` (and a quantifier-free `sat`) is positive
  evidence no environment can fake, so a property proven or refuted by
  any valid attempt keeps its verdict regardless of other attempts'
  invalidity. Invalidity taints only the NEGATIVE case: a property that
  would be recorded UNPROVEN while any of its strategy attempts was
  invalid has no valid negative verdict, and the kernel MUST NOT record
  an outcome for it. **This is PER PROPERTY, not per run (normative,
  #72).** For such a property its STANDING VERDICT stands UNCHANGED — if it
  was proven, it stays proven, since demoting it would turn an
  environmental abort into a verdict, the very thing this rule forbids —
  and it is reported DISTINCTLY as aborted, never as unproven,
  because "no valid verdict exists" is a different claim from "not
  proven".
  REPORTING (normative, #72): the recorded state of a property and whether
  its attempt aborted are INDEPENDENT — a property can be recorded proven
  (by carry-forward) AND have aborted this run — so a kernel MUST satisfy
  three claims and is otherwise free in how it renders them. (1) It MUST
  NOT describe an aborted property as unproven, since "attempted validly,
  not proven" is a claim the run cannot support. (2) A carried-forward
  proof MUST still count as proven everywhere a verdict is aggregated —
  proven counts, guarantee level, `prove/outcomes.json` — because it IS
  the recorded state; the abort withholds new evidence, it does not
  withdraw old. (3) The abort MUST be discoverable, together with whether
  a standing verdict was retained. The SURFACE is deliberately NOT pinned:
  a one-character-per-property rendering cannot carry both dimensions and
  may put the recorded state in the character and the abort alongside it,
  while a line-per-property rendering may lead with the abort and name the
  retained verdict inline. Both satisfy the claims above; the reference
  and the Rust kernel legitimately differ here, and conformance compares
  recorded verdicts rather than presentation. Sibling properties are unaffected: a property whose own
  attempts were all valid records its verdict normally, and the run as a
  whole SUCCEEDS with partial results rather than failing. An aborted
  property contributes no new lemma (it gains nothing this run), which is
  the conservative direction for the run-stability fixpoint below.
  (Earlier this invalidated the ENTIRE run, so one intractable property
  hid every sibling's status and made the definition permanently
  unrecordable — the `rot*` flywheel arms, 28 properties across four
  definitions, were stuck exactly this way once #71 made their goals
  translatable: one goal exceeds the wall cap at any practical budget, and
  the other six could never be recorded.)
  STANDING VERDICT means the proven set the kernel holds for the object AT
  THE START OF THE CURRENT ROUND of the run-stability fixpoint below —
  i.e. the recorded state as it stands, INCLUDING proofs this run
  established in an earlier round. It is NOT a snapshot taken before the
  run: a property proven in round 0 and aborted in round 1 keeps its
  proof, because that proof was derived from a valid attempt and losing it
  is the same environmental demotion this rule forbids. A kernel with no
  recorded state (a cold `prove` that reads no stored verdicts, §10) simply
  has an empty standing set in round 0 and carries nothing — the same rule,
  a different input. This referent is spelled out because it is otherwise
  ambiguous between "the store's pre-run metadata" and "the fixpoint's
  current set", and the two disagree observably on the round-0-proven,
  round-1-aborted case while being INVISIBLE to the byte oracle.
  A carried-forward proof REMAINS admissible as a lemma: withdrawing it
  would make sibling verdicts depend on which attempts happened to abort,
  i.e. on the environment. Only a property that has never been proven
  contributes no lemma.
  CARRY-FORWARD WEAKENS THE FIXPOINT, and consumers must know it. This is
  not a soundness hole — a carried verdict is backed by a valid `unsat`
  over lemmas themselves recorded proven, and truth does not expire; an
  abort never CREATES a verdict, it only declines to overwrite one. But the
  run-stability fixpoint below otherwise makes the settled state
  SELF-CERTIFYING (every recorded proof re-derivable from it), and a
  carried-forward proof was derived from an earlier round's state, not
  re-derived from the final one. The settled state is therefore a fixpoint
  of F only MODULO aborted properties. Two consequences a kernel or
  consumer MUST respect: a conformance re-derivation cannot certify an
  aborted property at all and MUST report it as environmentally
  inconclusive rather than as a divergence; and provenance consumers
  (§8) MUST treat an aborted property's verdict as CARRIED, not
  re-derived, since a lemma it leaned on may since have been dropped —
  the verdict stays true but is not replayable from the recorded state
  alone.
  (Empirical origin of the
  granularity: z3 crashes with empty output — deterministically — on
  t-insert.insert-length's direct-attempt script, while structural
  induction proves the goal; run-level invalidation would have made the
  definition permanently unprovable on affected z3 builds.) The budget
  value is part of outcome identity. (Calibration, a corpus SNAPSHOT
  rather than a live gate — nothing re-derives it, and it moves with the
  corpus, the solver pin and the lemma state: measured 2026-12-18, the
  heaviest successful proof in the corpus consumes ~159M, so the budget
  allows 2.52x that. It read ~115M and 3.5x for some time after a heavier
  property entered the corpus.)
- **Script stability (normative).** A goal's emitted SMT script is a pure
  function of (goal, recorded lemma state): byte-identical across attempt
  histories, warm/cold runs, and independent kernels. Three rules deliver
  this: (1) STRUCTURAL NAMING — no counters exist; symbols are named by
  intrinsic position: property binders `b<i>`, universally generalized
  binders in lemma/hypothesis formulas `q<i>` (binder index),
  single-binder induction field constants `f<fi>` (field index),
  lexicographic field constants `g<fi>` (first binder) and `h<fj>`
  (second), axiomatized-function parameters `p<i>` (parameter index).
  (2) FRESH CONTEXT PER ATTEMPT — declarations and axioms are accumulated
  from scratch for each property attempt (library lemmas first, then goal
  translation), never shared across attempts. (3) CANONICAL EMISSION —
  lemma assertions carry no comments and are emitted in ascending
  (definition-hash, property-index) order; script layout is: datatype and
  function declarations in first-touch order of the canonical build,
  defining-equation axioms, admissible lemmas, binder declarations,
  negated goal, `(check-sat)`, and `(get-model)` iff NO quantifier was
  introduced anywhere during context construction — by a defining-equation
  axiom or by translating ANY candidate lemma with binders, including
  candidates later excluded from emission (footprint-inadmissible or the
  property's own lemma). The flag is a property of the build, not of the
  emitted bytes: a script can contain no quantifier and still omit
  `(get-model)`. An uninterpreted (non-total, axiom-less) callee introduces
  no quantifier. The conformance suite fixtures `prove/scripts.txt`:
  sha256 of every property's direct-attempt script under the recorded
  lemma state — a conforming kernel MUST reproduce these hashes, which
  pins the scheme without prose ambiguity. `prove/scripts/` holds full
  golden script texts for a curated structural sample (recursive axioms,
  uninterpreted callee, lemma-heavy interleaving, lexicographic-fragment
  recursion) so a hash divergence is debuggable byte-by-byte.
  WHY THIS IS NORMATIVE AND NOT AN INTERNAL DETAIL: solver heuristics are
  sensitive to both symbol names and assertion order, so without these
  rules an unrelated prover change or a warm-versus-cold difference flips
  borderline goals — nondeterminism that reads as regression. (The corpus
  witness is q-drop.drop-back-only, which sat exactly at the budget edge
  and flipped between warm and cold runs until the order was
  canonicalized; it is now stably unproven at the normative budget.)
- **Attempt-sequence stability (normative).** The rules above govern EVERY
  script the strategy sequence emits, not only the direct attempt: the
  lemma-free first attempt, each structural-induction constructor subgoal AND
  THE TWO PER-SUBGOAL PREVIEWS THAT PRECEDE IT (the lemma-free subgoal probe and
  the deterministic-instantiation preview), each lexicographic subgoal, and each
  recursion-induction base and step obligation. This list had omitted the
  instantiation preview since that strategy was added; both previews are named
  here now, because a list of "every script" that silently excludes two of them
  invites a kernel to treat their bytes as unconstrained. `prove/scripts.txt` witnesses only the direct attempt — 618
  of the 3404 scripts this corpus emits — so a kernel could reproduce it
  exactly while emitting different bytes for every inductive subgoal.
  Consequently the bytes of each such script are determined by the rules
  above for a given (goal, lemma state, strategy, subgoal) — a consequence
  of those rules, not a further obligation.
  `prove/attempts.txt` is the reference kernel's serialization of that set:
  sha256 of every script the sequence can emit FOR A GOAL UNDER THE
  RECORDED LEMMA STATE, in emission order, keyed by (name, property,
  strategy, detail). **REPRODUCING IT IS NOT A CONFORMANCE REQUIREMENT, BY
  DECISION AND NOT BY OMISSION.** §10 enumerates the conformance surface
  and this fixture is deliberately outside it: §10 tolerates differing
  proof METHODS where multiple proofs exist, so requiring a common
  candidate-script format would standardize proof-search INSTRUMENTATION
  rather than observable proof SEMANTICS, constraining legitimate
  implementation diversity. It would also mean designing labels, a detail
  vocabulary, ordering and an encoding as an interchange format; the
  shapes used here exist only in the reference implementation and are
  deliberately unspecified, since an obligation no reader could
  reconstruct from this document is worse than none.
  **THE DECISION HAS A COST, AND IT IS STATED RATHER THAN ARGUED AWAY.**
  Matching candidate hashes under a pinned solver and rlimit WOULD
  determine a goal's verdict for the recorded lemma state — that is
  precisely what makes the fixture valuable within one kernel. Declining
  the interchange format therefore gives up cross-kernel verdict
  determination for goals that reach induction; those are covered by
  empirical re-derivation instead. The exchange is deliberate: the
  guarantee is recoverable by other means, whereas a standardized
  search-instrumentation format would constrain every future kernel.
  **A kernel that does not emit this fixture is NOT deficient.**
  What stays binding is the paragraph above, and its scope is exactly the
  attempts a kernel actually makes: WHEN a kernel emits a script for a
  given (strategy, subgoal) under a given goal and lemma state, the naming
  and subgoal rules DETERMINE its bytes. A kernel exercising a different
  permitted method may never emit some of these attempts at all, and owes
  nothing for the ones it does not make. The obligation is real and
  conditional; only the cross-kernel witness is declined. And enumerating what
  the sequence CAN emit rather than what one run DID emit is what keeps
  the fixture independent of that method tolerance to begin with. The
  pinned set is what the sequence can emit rather
  than what one run did emit — a subgoal skipped because an earlier
  strategy succeeded still determines the outcome on a corpus where that
  strategy fails, and pinning only the executed subset would make the
  fixture a function of the outcomes it exists to determine.
  WHAT IT DOES NOT PIN, stated because the fixture is otherwise easy to
  read as total: the lemma state is a PARAMETER of script identity (see
  the previous rule), and both `scripts.txt` and `attempts.txt` fix it at
  the recorded one. A cold fixpoint run attempts a goal under
  intermediate, smaller lemma sets as sibling properties become proven,
  and those scripts carry different assertions and different hashes. So
  these fixtures close the STRATEGY dimension of the emitted set and leave
  the LEMMA-STATE dimension open: they determine a goal's outcome given a
  lemma state, not the path by which the fixpoint reaches one. Empirical
  re-derivation remains the only check covering that path.
- Kernels MAY gate fixpoint re-attempts on lemma-set growth: a goal whose
  available lemma set has not changed since its last failed attempt need
  not be re-attempted — with a deterministic solver and fixed budget the
  outcome is identical, and the full-budget timeout burns on genuinely
  unprovable goals happen once instead of once per iteration (#24).
  A FAILED ATTEMPT HERE MEANS A VALID ONE THAT DID NOT PROVE THE GOAL. An
  INVALID attempt (attempt validity, above) produced no outcome, so an unchanged
  lemma set has nothing to reproduce and the justification above does not reach
  it. A kernel MAY still let one quiet the gate for the rest of the ITERATION it
  occurred in — that costs nothing, since the iteration is over when the lemma
  set stops growing — but it MUST NOT let an invalid attempt suppress the goal
  PERMANENTLY: the goal MUST remain re-attemptable while the run continues.
  Otherwise one environmental abort silences a goal for the whole run, which is
  the harm the attempt-reuse rule forbids inside a sequence, arriving across
  rounds instead.
- Direct proof declares property binders as constants, translates the property,
  asserts its negation, and checks satisfiability. `unsat` proves it. `sat`
  refutes only when the formula is quantifier-free; otherwise `sat` is
  reported as unproven.
- Induction is attempted after direct proof, over datatype-typed property
  binders in binder order. For each constructor, fresh constants are declared
  for fields. For every field whose sort is the induction sort, an induction
  hypothesis is asserted by substituting that field for the induction binder
  and universally quantifying all other property binders. The constructor
  subgoal substitutes the constructed value for the induction binder and keeps
  other binders as the direct-attempt constants. All constructor subgoals must
  be `unsat` under negation for the property to be proven.

### 7.3 Proof metadata

`prove` updates `Guarantee.proven` with the number of proven properties and
`Meta.proven_props` with their indices. If all properties are proven, no
property was refuted, and the prior guarantee level is `tested`, the guarantee
level becomes `proven`.

Conformance fixtures SHOULD record, for every proof attempt: kernel version,
solver name/version, property index, method (`direct` or induction binder),
outcome, and a hash of the emitted SMT-LIB obligation. The current metadata
stores only the proven count and property indices, so these proof-provenance
fixtures are external to the hashed definition.

### 7.4 Bridge obligations (normative BYTES, OPTIONAL capability, #68)

A kernel MAY emit **bridge obligations**: SMT scripts witnessing that an Oath
datatype and an SMT `Seq` sort carry the same information, so that a goal about
the datatype could be re-encoded onto the sequence theory. This section pins the
BYTES of the obligations for `List Int`, and nothing else.

**THIS IS NOT PART OF §10's CONFORMANCE SURFACE, BY DECISION AND NOT BY
OMISSION.** A kernel that emits no bridge obligation is NOT deficient — the same
disposition §7.2 reaches for `prove/attempts.txt`, and for the same reason:
requiring it would standardize an optional analysis rather than observable proof
semantics. What this section forbids is emitting DIFFERENT bytes under the same
name. A kernel that offers the capability MUST emit exactly the scripts below,
because the only thing a second kernel's agreement can witness is agreement on
bytes somebody wrote down first.

**Why the bytes and not merely the claim.** These obligations are not expressible
as Oath properties: `Seq` is an SMT sort with no Oath spelling, so no property can
mention `seq.++`, and there is no `Def` whose translation produces them. The
ordinary §7.2 machinery — first-touch declaration order over a translated body —
therefore does not determine them, and without a normative spelling two kernels
would each be free to invent one.

#### 7.4.1 The core

There are two FAMILIES of bridge obligation and they carry different preambles.
The CARRIER obligations (§7.4.2, §7.4.3) establish that `to-seq` and `of-seq`
are mutually inverse; the TRANSPORT obligations (§7.4.4 onward) establish that
one bridged function commutes with `to-seq`.

**TWO PREAMBLES, TWO NAMES, USED CONSISTENTLY FROM HERE ON:** the block below is
**the CARRIER CORE**, and §7.4.4's is **the TRANSPORT PREAMBLE**. Where the rest
of §7.4 says "the core" unqualified it means this one, which is the historical
name and why the heading keeps it. The distinction is not decoration: an
implementation that read "begins with this preamble" as family-agnostic would
emit eight scripts with the wrong first four lines, which is exactly the mistake
this naming exists to make impossible to reach by accident.

**EVERY CARRIER obligation for `List Int` — all three, including
`measure-decreases` — begins with this preamble, verbatim, one LF after each
line.** And every carrier obligation's COMPLETE script is this core followed
immediately by its subgoal block, with the final `(check-sat)` likewise
terminated by one LF and nothing after it. Both halves of that are stated
because either one left implicit moves a digest: a subgoal emitted without the
core, or a script without its trailing LF, is a different byte string and
therefore a different obligation.

```
(declare-datatypes ((List_Int 0)) (((Nil_List_Int ) (Cons_List_Int (Cons_List_Int_0 Int) (Cons_List_Int_1 List_Int)))))
(declare-fun fn_to_seq_Int (List_Int) (Seq Int))
(assert (forall ((p0 List_Int)) (! (= (fn_to_seq_Int p0) (ite ((_ is Nil_List_Int) p0) (as seq.empty (Seq Int)) (seq.++ (seq.unit (Cons_List_Int_0 p0)) (fn_to_seq_Int (Cons_List_Int_1 p0))))) :pattern ((fn_to_seq_Int p0)))))
(assert (= (fn_to_seq_Int Nil_List_Int) (as seq.empty (Seq Int))))
(assert (forall ((q0 Int) (q1 List_Int)) (= (fn_to_seq_Int (Cons_List_Int q0 q1)) (seq.++ (seq.unit q0) (fn_to_seq_Int q1)))))
(declare-fun fn_of_seq_Int ((Seq Int)) List_Int)
(assert (forall ((s0 (Seq Int))) (! (= (fn_of_seq_Int s0) (ite (= (seq.len s0) 0) Nil_List_Int (Cons_List_Int (seq.nth s0 0) (fn_of_seq_Int (seq.extract s0 1 (- (seq.len s0) 1)))))) :pattern ((fn_of_seq_Int s0)))))
```

Three byte-level details are load-bearing and a kernel that "tidies" any of them
emits different bytes:

- The datatype line follows §7.1's existing spelling, including the SPACE after a
  nullary constructor name (`(Nil_List_Int )`).
- `(as seq.empty (Seq Int))` MUST carry the `as` annotation. `seq.empty` takes no
  arguments, so its range sort is otherwise ambiguous and a solver may reject the
  bare form.
- Symbol names are structural, per §7.2: `fn_<name>_<sorts>` for the bridge
  functions, `p<i>` and `q<i>` for binders by index, `s0` for the sequence binder
  of a sequence-recursive definition.

**BOTH FUNCTIONS ARE DEFINED, NOT DECLARED, AND THIS IS A SOUNDNESS REQUIREMENT
RATHER THAN A STYLE.** An uninterpreted `of-seq` constrained by implications is
an ARBITRARY function: the round-trip obligations below are then satisfiable when
negated for reasons that have nothing to do with the encoding, so the obligation
would fail for every possible bridge and would be measuring its own defect.
`to-seq` is pinned uniquely on the datatype's finite elements by its per-
constructor equations; `of-seq` is pinned by well-founded recursion on `seq.len`,
which is why §7.4.3 is an obligation and not an assumption.

**THE THIRD ASSERTION IS THE ONE §7.4.4 DROPS, AND WHAT IT IS FOR IS WHAT
DECIDES THAT.** The patterned `ite`-form equation lets `to-seq` unfold at an
argument that is not syntactically a constructor application. Exactly one
situation in this section produces such an argument: the round-trips apply
`to-seq` to `(fn_of_seq_Int s)`, an opaque `List_Int` term that neither
per-constructor equation can match. It is therefore load-bearing for the carrier
family and inert for the transport family, whose every `to-seq` argument is a
constructor application or a bridged-function result that unfolds to one — and
an inert axiom is not free, because its trigger `(fn_to_seq_Int p0)` matches
every `to-seq` term a transport goal builds. §7.4.4 states the resulting rule
positively rather than as an exception.

#### 7.4.2 The `seq.len` induction scheme

**THE NAME `roundtrip2` IS NOT A DANGLING REFERENCE.** A datatype/sequence
bijection has TWO carrier round-trips — `∀xs. of-seq(to-seq xs) = xs` and
`∀s. to-seq(of-seq s) = s` — and this section pins only the second. The first is
deliberately absent rather than forgotten: it inducts structurally over `List`,
which §7.2 already supplies, so it needs no new scheme and no new normative
bytes. The numbering names its position in that pair, and a kernel implementing
the CARRIER family emits `roundtrip2-base`, `roundtrip2-step` and §7.4.3's
`measure-decreases` and no others. The transport family is §7.4.4's, counted
separately.

`∀s. to-seq(of-seq s) = s` cannot be discharged directly: it requires induction
on `seq.len s`, an integer measure over the SEQUENCE sort, which is neither
structural induction over an Oath datatype (§7.2) nor lexicographic induction
over datatype binders. A kernel offering this capability MUST emit it as exactly
two subgoals, each appended to the §7.4.1 core.

`roundtrip2-base`:

```
(declare-const s (Seq Int))
(assert (= (seq.len s) 0))
(assert (not (= (fn_to_seq_Int (fn_of_seq_Int s)) s)))
(check-sat)
```

`roundtrip2-step`:

```
(declare-const s (Seq Int))
(assert (> (seq.len s) 0))
(define-fun ih_tail () (Seq Int) (seq.extract s 1 (- (seq.len s) 1)))
(assert (= (fn_to_seq_Int (fn_of_seq_Int ih_tail)) ih_tail))
(assert (not (= (fn_to_seq_Int (fn_of_seq_Int s)) s)))
(check-sat)
```

This is the sequence-sorted analogue of §7.2's recursion induction — induct along
the function's own recursion, with the hypothesis at the argument the recursive
call is made on. Both subgoals `unsat` establish the universal, subject to §7.4.3.

#### 7.4.3 The measure obligation

The scheme above is sound only if the measure strictly decreases. A kernel MUST
emit this as its own obligation, `measure-decreases` — its own SCRIPT, appended
to the §7.4.1 core exactly like the other two, not a bare subgoal — and MUST NOT
assert it as a hypothesis inside `roundtrip2-step`. The core is redundant for
this particular goal, which mentions neither bridge function; it is included
anyway so that every CARRIER obligation has one shape, and because
"its own obligation" would otherwise be readable as "its own subgoal alone":

```
(declare-const s (Seq Int))
(assert (> (seq.len s) 0))
(assert (not (= (seq.len (seq.extract s 1 (- (seq.len s) 1))) (- (seq.len s) 1))))
(check-sat)
```

**The separation is the point.** Asserted into the step, it would be a supplied
lemma and the step would prove nothing about whether the recursion terminates —
the two subgoals would still report `unsat` while no longer implying the
universal. Emitted separately, it is a check on the SCHEME. A kernel whose
solver answers anything but `unsat` here MUST NOT report the round-trip as
established, however the other two subgoals answered.

#### 7.4.4 The transport preamble

A TRANSPORT obligation says that one bridged function commutes with `to-seq`:
that carrying a `List Int` operation across the bridge and performing the
corresponding `(Seq Int)` operation give the same RESULT. Not "the same
sequence" — `length` lands in `Int` (§7.4.6), so a quarter of the family would
be excluded by its own general statement. Four functions are bridged —
`append`, `length`, `take`, `drop` — one subsection each below, and a kernel
implementing the TRANSPORT family emits those eight subgoals and no others.
"The transport family", not "this section": §7.4.2 says the same of the three
carriers, and a section-scoped reading of either would contradict §7.4.9's
eleven.

**AN OBLIGATION'S `id` IS THE BACKTICKED LABEL INTRODUCING ITS SUBGOAL BLOCK**,
here and in §7.4.2/§7.4.3 — `transport-append-base` and the rest — and §7.4.9
lists exactly those strings. Stated because it was otherwise derivable only by
inference, and an id is not a private matter: the manifest is keyed by it, so
two kernels disagreeing about ids disagree about the artefact §7.4 exists to
make comparable.

**THE TWO FAMILIES ARE INDEPENDENTLY OPTIONAL.** §7.4 as a whole is an optional
capability (§7.4 preamble), and a kernel MAY offer either family without the
other. What is pinned is what it emits IF it emits: a kernel offering only the
carriers emits §7.4.9's first three lines in that order, and a manifest listing
the obligations that kernel actually offers is conformant. What is forbidden
throughout is different bytes under one name.

**A TRANSPORT OBLIGATION IS KEYED BY DEFINITION AND TYPE INSTANTIATION, NOT BY
NAME.** All four functions are polymorphic in Oath; every obligation here is
stated at `List Int` and licenses nothing at any other instantiation. A kernel
that recorded a bare-name result from these scripts would be claiming an
`Int`-only proof at `List Str` and every other element type.

**THAT PROHIBITION IS ON RECORDING A RESULT, NOT ON NAMING A SCRIPT**, which is
worth separating because §7.4.9's manifest is keyed by the bare id
`transport-append-base` with no element type in it. An id names one fixed byte
string, and that byte string mentions `List_Int` throughout; there is nothing
for it to be ambiguous about. A VERDICT is what must not be filed under a bare
name.

Every transport obligation begins with this preamble instead of §7.4.1's core,
verbatim, one LF after each line, and its COMPLETE script is this preamble, then
the bridged function's declaration block from its own subsection, then the
subgoal block — three parts concatenated in that order with no separator, the
final `(check-sat)` terminated by one LF and nothing after it:

```
(declare-datatypes ((List_Int 0)) (((Nil_List_Int ) (Cons_List_Int (Cons_List_Int_0 Int) (Cons_List_Int_1 List_Int)))))
(declare-fun fn_to_seq_Int (List_Int) (Seq Int))
(assert (= (fn_to_seq_Int Nil_List_Int) (as seq.empty (Seq Int))))
(assert (forall ((q0 Int) (q1 List_Int)) (= (fn_to_seq_Int (Cons_List_Int q0 q1)) (seq.++ (seq.unit q0) (fn_to_seq_Int q1)))))
```

That is §7.4.1's core minus `of-seq`, which no transport goal mentions, and
minus the patterned `ite`-form equation, for the reason §7.4.1 gives. `to-seq`
is still DEFINED and not merely declared: the two per-constructor equations pin
it uniquely on the datatype's finite elements, which is the whole of what makes
the extension conservative. Dropping a redundant consequence of those equations
is not dropping the definition.

**THE INDUCTION IS SUPPLIED, NOT HOPED FOR.** Each equation is universally
quantified over a `List Int` and is not quantifier-free, and a solver does not
induct on its own. So each is emitted as exactly two subgoals — `-base` and
`-step` — structurally over the cons-list, which is the same scheme §7.2 already
supplies for an Oath property with a datatype binder. Both `unsat` establish the
universal. The naming follows §7.2's structural rule with no new vocabulary:

- `b<i>` for the obligation's own binders, declared as fresh constants in
  parameter order, ALL of them — including the one the induction replaces, which
  is therefore declared and unused. Declaring exactly the binders and
  substituting into the formula are separate steps in §7.2, and a kernel that
  merged them here would emit a different byte string.
- `f<i>` for the constructor's field constants, by field index: `f0` is the
  `Cons` head and `f1` the tail.
- `q<i>` for the binders the induction hypothesis GENERALIZES — every binder
  other than the one being inducted on, quantified in the hypothesis at the
  index it has in the obligation.
- `s_nil`, `s_tail`, `s_cons` for a `define-fun` naming `(fn_to_seq_Int x)` at,
  respectively, `Nil_List_Int`, the tail `f1`, and the constructed
  `(Cons_List_Int f0 f1)`. Only §7.4.7 and §7.4.8 use these, and only where the
  same sequence appears more than once in one formula. Each names a DECLARED
  CONSTANT's image, so each is usable everywhere in its script — inside the
  induction hypothesis's `forall` included, which is where §7.4.7 and §7.4.8 do
  in fact use `s_tail`. What those hypotheses write out longhand instead is the
  CLAMP, and only the clamp, because the clamp mentions the bound `q0` and a
  `define-fun` cannot mention a bound variable. That asymmetry is forced, not
  stylistic, and it is between the two HALVES of the expression rather than
  between the hypothesis and the goal.

**WHERE THE PROSE AND THE BLOCKS DISAGREE, THE BLOCKS WIN, AND THE BULLETS
ABOVE ARE DESCRIPTIVE RATHER THAN GENERATIVE.** They fix the spellings; they do
not fix the sorts of `f0`/`f1`, the order of the declaration groups, that
`s_tail` precedes `s_cons`, or that the hypothesis is asserted before the
negated goal. Every one of those is settled only by reading the eight blocks,
which is sufficient because §7.4 pins exactly these eight — a reader deriving a
NINTH transport from the bullets alone would not get determinate bytes, and
would be adding an obligation this section does not have.

**AND THE INDEXES IN `take`/`drop` ARE CLAMPED, WHICH IS A SOUNDNESS
REQUIREMENT AND NOT A CONVENIENCE.** Writing `s` for the sequence and `k` for
the index, every occurrence is

    c  =  (ite (< k 0) 0 (ite (> k (seq.len s)) (seq.len s) k))

`take` and `drop` are TOTAL in Oath at every `k`: `take -1 xs` is `Nil`,
`drop -1 xs` is `xs`, and both saturate above `length`. `seq.extract` does not
behave that way at a negative offset. A GUARDED equation holding only for
`0 ≤ k ≤ length(xs)` would be the alternative, and it is not available: an
obligation is a global fact about the bridged function, there is no notion of a
guarded one, and registering a guarded equation as if unguarded would license an
invalid rewrite on any goal passing an out-of-range index. The clamped form is
total, needs no guard, and is what a kernel MUST emit. A kernel that emits a
guarded form emits different bytes under the same name, which §7.4 forbids.

#### 7.4.5 `append`

`∀ xs ys. to-seq(append xs ys) = (seq.++ (to-seq xs) (to-seq ys))`, inducting on
`xs` and generalizing `ys`. The declaration block:

```
(declare-fun fn_append_Int (List_Int List_Int) List_Int)
(assert (forall ((p0 List_Int) (p1 List_Int)) (! (= (fn_append_Int p0 p1) (ite ((_ is Nil_List_Int) p0) p1 (Cons_List_Int (Cons_List_Int_0 p0) (fn_append_Int (Cons_List_Int_1 p0) p1)))) :pattern ((fn_append_Int p0 p1)))))
```

`transport-append-base`:

```
(declare-const b0 List_Int)
(declare-const b1 List_Int)
(assert (not (= (fn_to_seq_Int (fn_append_Int Nil_List_Int b1)) (seq.++ (fn_to_seq_Int Nil_List_Int) (fn_to_seq_Int b1)))))
(check-sat)
```

`transport-append-step`:

```
(declare-const b0 List_Int)
(declare-const b1 List_Int)
(declare-const f0 Int)
(declare-const f1 List_Int)
(assert (forall ((q1 List_Int)) (= (fn_to_seq_Int (fn_append_Int f1 q1)) (seq.++ (fn_to_seq_Int f1) (fn_to_seq_Int q1)))))
(assert (not (= (fn_to_seq_Int (fn_append_Int (Cons_List_Int f0 f1) b1)) (seq.++ (fn_to_seq_Int (Cons_List_Int f0 f1)) (fn_to_seq_Int b1)))))
(check-sat)
```

#### 7.4.6 `length`

`∀ xs. length(xs) = (seq.len (to-seq xs))` — the one transport that lands in
`Int` rather than in a sequence, inducting on `xs`. It has a single binder, so
the induction hypothesis generalizes nothing and carries no quantifier; that is
the general rule applied, not a special case. The declaration block:

```
(declare-fun fn_length_Int (List_Int) Int)
(assert (forall ((p0 List_Int)) (! (= (fn_length_Int p0) (ite ((_ is Nil_List_Int) p0) 0 (+ 1 (fn_length_Int (Cons_List_Int_1 p0))))) :pattern ((fn_length_Int p0)))))
```

`transport-length-base`:

```
(declare-const b0 List_Int)
(assert (not (= (fn_length_Int Nil_List_Int) (seq.len (fn_to_seq_Int Nil_List_Int)))))
(check-sat)
```

`transport-length-step`:

```
(declare-const b0 List_Int)
(declare-const f0 Int)
(declare-const f1 List_Int)
(assert (= (fn_length_Int f1) (seq.len (fn_to_seq_Int f1))))
(assert (not (= (fn_length_Int (Cons_List_Int f0 f1)) (seq.len (fn_to_seq_Int (Cons_List_Int f0 f1))))))
(check-sat)
```

#### 7.4.7 `take`

`∀ k xs. to-seq(take k xs) = (seq.extract s 0 c)` with `s = (to-seq xs)` and `c`
the clamp of §7.4.4, inducting on `xs` and generalizing `k`. `k` is the FIRST
parameter of `take` in Oath, so it is `b0` and the list is `b1`. The declaration
block:

```
(declare-fun fn_take_Int (Int List_Int) List_Int)
(assert (forall ((p0 Int) (p1 List_Int)) (! (= (fn_take_Int p0 p1) (ite (<= p0 0) Nil_List_Int (ite ((_ is Nil_List_Int) p1) Nil_List_Int (Cons_List_Int (Cons_List_Int_0 p1) (fn_take_Int (- p0 1) (Cons_List_Int_1 p1)))))) :pattern ((fn_take_Int p0 p1)))))
```

`transport-take-base`:

```
(declare-const b0 Int)
(declare-const b1 List_Int)
(define-fun s_nil () (Seq Int) (fn_to_seq_Int Nil_List_Int))
(assert (not (= (fn_to_seq_Int (fn_take_Int b0 Nil_List_Int)) (seq.extract s_nil 0 (ite (< b0 0) 0 (ite (> b0 (seq.len s_nil)) (seq.len s_nil) b0))))))
(check-sat)
```

`transport-take-step`:

```
(declare-const b0 Int)
(declare-const b1 List_Int)
(declare-const f0 Int)
(declare-const f1 List_Int)
(define-fun s_tail () (Seq Int) (fn_to_seq_Int f1))
(define-fun s_cons () (Seq Int) (fn_to_seq_Int (Cons_List_Int f0 f1)))
(assert (forall ((q0 Int)) (= (fn_to_seq_Int (fn_take_Int q0 f1)) (seq.extract s_tail 0 (ite (< q0 0) 0 (ite (> q0 (seq.len s_tail)) (seq.len s_tail) q0))))))
(assert (not (= (fn_to_seq_Int (fn_take_Int b0 (Cons_List_Int f0 f1))) (seq.extract s_cons 0 (ite (< b0 0) 0 (ite (> b0 (seq.len s_cons)) (seq.len s_cons) b0))))))
(check-sat)
```

#### 7.4.8 `drop`

`∀ k xs. to-seq(drop k xs) = (seq.extract s c (- (seq.len s) c))` with the same
`s` and `c`, inducting on `xs` and generalizing `k`. The clamp appears TWICE in
each formula — once as the offset and once inside the length — and both
occurrences are written out; a kernel that factored one of them into a
`define-fun` would emit different bytes. The declaration block:

```
(declare-fun fn_drop_Int (Int List_Int) List_Int)
(assert (forall ((p0 Int) (p1 List_Int)) (! (= (fn_drop_Int p0 p1) (ite (<= p0 0) p1 (ite ((_ is Nil_List_Int) p1) Nil_List_Int (fn_drop_Int (- p0 1) (Cons_List_Int_1 p1))))) :pattern ((fn_drop_Int p0 p1)))))
```

`transport-drop-base`:

```
(declare-const b0 Int)
(declare-const b1 List_Int)
(define-fun s_nil () (Seq Int) (fn_to_seq_Int Nil_List_Int))
(assert (not (= (fn_to_seq_Int (fn_drop_Int b0 Nil_List_Int)) (seq.extract s_nil (ite (< b0 0) 0 (ite (> b0 (seq.len s_nil)) (seq.len s_nil) b0)) (- (seq.len s_nil) (ite (< b0 0) 0 (ite (> b0 (seq.len s_nil)) (seq.len s_nil) b0)))))))
(check-sat)
```

`transport-drop-step`:

```
(declare-const b0 Int)
(declare-const b1 List_Int)
(declare-const f0 Int)
(declare-const f1 List_Int)
(define-fun s_tail () (Seq Int) (fn_to_seq_Int f1))
(define-fun s_cons () (Seq Int) (fn_to_seq_Int (Cons_List_Int f0 f1)))
(assert (forall ((q0 Int)) (= (fn_to_seq_Int (fn_drop_Int q0 f1)) (seq.extract s_tail (ite (< q0 0) 0 (ite (> q0 (seq.len s_tail)) (seq.len s_tail) q0)) (- (seq.len s_tail) (ite (< q0 0) 0 (ite (> q0 (seq.len s_tail)) (seq.len s_tail) q0)))))))
(assert (not (= (fn_to_seq_Int (fn_drop_Int b0 (Cons_List_Int f0 f1))) (seq.extract s_cons (ite (< b0 0) 0 (ite (> b0 (seq.len s_cons)) (seq.len s_cons) b0)) (- (seq.len s_cons) (ite (< b0 0) 0 (ite (> b0 (seq.len s_cons)) (seq.len s_cons) b0)))))))
(check-sat)
```

#### 7.4.9 Emission order and the manifest

The obligations are emitted in this fixed order — `measure-decreases`,
`roundtrip2-base`, `roundtrip2-step`, then `transport-append-base`,
`transport-append-step`, `transport-length-base`, `transport-length-step`,
`transport-take-base`, `transport-take-step`, `transport-drop-base`,
`transport-drop-step` — scheme soundness first, so that a reader meeting a
failure meets it before the results it invalidates, then the carriers, then the
transports in §7.4.5-§7.4.8's order.

**A TRANSPORT RESULT IS NOT USABLE WITHOUT THE CARRIERS, WHICH IS WHY THEY ARE
EMITTED FIRST AND NOT MERELY LISTED FIRST.** The transports establish that every
`List Int` maps to a sequence with its operations preserved. That is enough to
carry a REFUTATION back — a list counterexample would appear as a sequence
counterexample — and it is not enough to carry a SATISFYING witness back, since
nothing in a transport says every sequence is the image of a list. The carriers
are what supply that, so a kernel whose carrier obligations did not all answer
`unsat` MUST NOT report a `sat` obtained over this encoding as refuting an Oath
goal, however the transports answered.

A kernel exposing this capability MAY omit a manifest entirely. If it emits one,
these bytes are REQUIRED — optional to offer, pinned once offered, because a
manifest whose layout varied would be useless for the cross-kernel comparison it
exists to serve.

The manifest is a header line followed by one line per obligation in the
emission order fixed above, EVERY line including the header terminated by a
single LF (`0x0A`), with
no trailing blank line. The header is the literal string

    `#`, SPACE, `id`, TAB, `sha256(script)`

— that is 19 bytes before its terminating LF — and each subsequent line is the
obligation's id, one TAB (`0x09`), and the digest
as exactly 64 LOWERCASE hex characters with no `0x` prefix. **Written out
longhand because the obvious shorthand is ambiguous**: a notation like
`# id<TAB>sha256(script)` uses angle brackets as a substitution placeholder on
one line and, for `sha256(script)`, as literal column text on the same line —
and nothing in it says which is which.

The digest is `SHA-256` over the script bytes ALONE — for a carrier obligation
the §7.4.1 core plus the subgoal, for a transport obligation the §7.4.4 preamble
plus the declaration block plus the subgoal — with no rlimit header and no
trailing `get-info` lines, matching §7.2's rule that runner options sit outside
a script's identity. The digest is over the COMPLETE script in both families,
which is the fact that does not vary; only what "complete" concatenates does.

**THIS SECTION FIXES NO SOLVER BUDGET, AND THAT IS A SCOPE BOUNDARY RATHER THAN
AN OVERSIGHT.** §7.4 pins what the obligations ARE, not what running them proves.
§7.2's budgets govern proof scripts for definitions in a store; a bridge
obligation belongs to no definition and is not part of any verdict a kernel
records. A caller that runs these scripts therefore chooses and must STATE its
rlimit, since §7.2 already makes an outcome a function of (script bytes, solver
version, rlimit) — an outcome quoted without the last two is not comparable to
anything.

### 7.5 Sharded verification (OPTIONAL capability, #98)

A kernel MAY provide a sharded verification mode. **A kernel that does not is NOT
deficient** — like §7.4 and `prove/attempts.txt`, this is an OPTIONAL capability,
pinned once offered. It is a THROUGHPUT feature and changes NO verdict: its result either equals the pinned proven set `S` exactly (verifying `S` is
run-stable) or the run FAILS. This is NOT the same as re-establishing the §7.2
cold-from-empty limit — see "What it verifies, and what it does NOT" below.

**What it verifies, and what it does NOT.** §7.2 requires the recorded proven set
`S` to be run-stable — `F(S) = S` — and defines the conformance outcome as the
limit of `F` from the empty state. Sharded mode verifies ONLY the run-stability
property `F(S) = S` of a GIVEN `S`, with the single application of `F` partitioned
across shards. It does NOT re-establish the from-empty limit, which remains §7.2's
serial obligation. This distinction is normative because more than one
self-consistent state can exist (which is why §7.2 pins the iteration scheme): a
kernel offering sharded mode MUST NOT present a passing sharded run as
establishing the §7.2 outcome from cold. It establishes that the pinned `S` is a
fixpoint, not that it is THE fixpoint the cold iteration reaches.

**Seed (normative once offered).** The recorded proof state is INITIALISED from the
pinned proven set `S` carried by `prove/outcomes.json` — the same fixture that
carries author hints — NOT accumulated during the run. §7.2's candidate-lemma
construction reads the proven state as a whole set filtered by a goal's static
dependency closure; with the state fixed at `S`, each goal's candidate set — hence
its script bytes, hence its verdict — is a pure function of `(S, corpus, hints)`,
independent of iteration order or partition.

**Assignment (normative once offered).** The unit of assignment is a PROPERTY,
not a definition. Property `p` of the definition whose O1 identity hash (§1) is
`h` is assigned to shard

    first_64_bits(SHA-256(h ++ "#" ++ decimal(p))) mod n

where `h` is the 64-character lowercase hex hash as it appears in the store, `++`
is byte concatenation of the US-ASCII spellings, `decimal(p)` is the property
index in base ten with no leading zeros or sign, and `first_64_bits` is the
digest's leading 8 bytes read big-endian; `n ≥ 1` and the shard index satisfies `0 ≤ i < n` (half-open, which `mod n` can
never leave). Every
property of every function definition belongs to exactly one shard. A definition
with no properties has no proof work and lies outside the partition entirely (it
can contribute nothing to `S`).

Assignment MUST NOT depend on input-file position or elaboration order — those
are unstable across file moves and cannot be reproduced by an independent runner.
`n = 1` is exactly the unsharded seeded verifier.

`prove/shards.txt` pins this rule for every property of the conformance corpus at
several values of `n`, and is its only witness. Everything else about the
partition is self-referential — the merge recomputes assignments with the same
function that produced them, and the self-check compares a campaign against
itself — so a kernel that digests the identity's raw bytes rather than its
64-character hex spelling, or separates with something other than `#`, or reads
the leading 8 bytes little-endian, agrees with itself perfectly and partitions
the corpus differently from every other kernel. Only a pinned expectation
computed OUTSIDE any kernel can say so.

**WHY THE PROPERTY AND NOT THE DEFINITION, AND WHY NOT FINER.** A partition can
never place a shard below its largest INDIVISIBLE unit, so the unit decides what
sharding can achieve, and no `n` or assignment rule recovers a unit chosen too
coarse. Measured on this corpus at the full budget: the heaviest DEFINITION is
22.1% of the campaign's solver cost, so definition-level assignment could not put
any shard under 22.1% however many shards were used — and observed runs did sit
at 23.5%, already near that floor with no balancing headroom left. The heaviest
PROPERTY is 6.9%.

It does not go finer. §7.2's strategy sequence is SEQUENTIAL AND CONDITIONAL —
the full-budget direct fallback runs only after structural and lexicographic
induction have both failed — so the attempts within one property are not
independent work and cannot be assigned to different shards without changing
what runs. A property is the FINEST SOUND unit, and it is sound precisely because
the seed `S` is fixed: a goal's candidate set does not depend on this run's own
progress, so two properties never depend on each other's outcome here.

A definition's properties therefore spread across shards. Nothing in the merge or
the self-check depends on them staying together, because both are already stated
per property.

**Elaboration is GLOBAL.** All input definitions are parsed and elaborated
regardless of shard. An elaboration failure fails the whole run, from every shard.
A shard MUST NOT suppress an elaboration error because the affected definition
lies outside it — doing so would turn a broken corpus into a green run.

**Attempt.** Shard `i` attempts each property ASSIGNED TO IT exactly once, with
candidate lemmas drawn from `S` per §7.2. It attempts no other property of a
definition it holds a property of. No rounds and no
within-shard dependency ordering are required, because a goal's candidate set does
not depend on this run's own progress.

**Carry-forward on abort (normative once offered).** A property whose attempt
ABORTS (§7.2 #72 — any environmental invalidating condition, not only a wall-cap
timeout) and that is recorded proven in the seed `S` carries `S`'s verdict
unchanged; it is NOT a mismatch. This mirrors §7.2's run-stability carry-forward.
Only a VALID verdict (proven or unproven) that DIFFERS from `S` is a mismatch.

**The self-check IS the mode (normative once offered).** Sharded verification is a
VERIFIER, not a recomputation taken on trust. The union of all shards' ATTEMPT
RESULTS MUST be compared to `S` property by property, and the run MUST FAIL LOUDLY on any
mismatch: a valid verdict differing from `S`, a PROPERTY ATTEMPTED by no shard,
or a PROPERTY attempted by more than one.

**AND THE MERGE MUST VERIFY THE ASSIGNMENT ITSELF, not only the coverage it
produces.** For every attempt result an emission carries, the merge MUST
recompute the property's shard from the rule above and FAIL if it does not equal
the emitting shard's index. Without this the self-check has a blind spot exactly
the size of the partition: two shards that swap their assignments wholesale
produce a campaign in which every other stated failure condition is absent —
each property attempted exactly once, every verdict agreeing with `S` — so a
merge would PASS a run that violated "attempts each property ASSIGNED TO IT"
throughout. Coverage establishes that the work was DONE; only recomputation
establishes that it was done BY THE PARTITION THIS CAMPAIGN CLAIMS.

**A property counts as ATTEMPTED by a shard exactly when that shard's emission
carries an ATTEMPT RESULT for it** — either a valid verdict or an abort. The
neutral term is deliberate: §7.2 and the cost emission below both reserve
"outcome" for a valid verdict, an abort being expressly not one, so defining
coverage in terms of outcomes would have excluded the aborted properties that
carry-forward exists to handle. The merge sees emissions and nothing else, so
coverage has to be decided from what an emission carries; and an emission MUST
NOT carry a separate membership list alongside its attempt results, because two
accounts of the same fact can disagree and the check would then have to choose
which to believe.

The coverage condition is ATTEMPTED, not proved, and the distinction is not
cosmetic: a property legitimately absent from `S` is proved by no shard on every
correct run, so a "proved by no shard" test would reject every campaign over a
corpus that contains an unproven property — which is every real corpus. What the
self-check needs from coverage is that the PARTITION held: each property was
someone's work, exactly once. Its VERDICT is then checked separately against `S`,
where being unproven is an ordinary answer.

Both conditions are stated per property because the partition is: a definition is
now normally split across shards, so "attempted by more than one" read per
definition would be the ordinary case and would fire on every correct run. A sharded run that merely completes is
not a pass — the equality is the pass. As a consequence this self-check is the
only mechanism in the system that detects a seed `S` that is not run-stable
(`F(S) ≠ S`); §7.2's producer does not itself record convergence.

**EXCLUSION-SCOPED CAMPAIGN (normative once offered, #98).** A campaign MAY
declare a set `E` of properties it does not attempt, and report equality over the
corpus MINUS `E`. This exists because the coverage rule above is all-or-nothing
and one property can make the whole campaign unrunnable: a property is
INDIVISIBLE, so where a single property's attempt exceeds the runner's ceiling no
`n` and no assignment rule reaches below it, and the campaign never completes.

**WHEN `E` IS EMPTY THIS SECTION IS UNCHANGED.** Everything above — every
property attempted exactly once, union equal to `S` — is the rule, and an empty
`E` is the ordinary case. What follows applies only to a campaign that declares a
non-empty one.

For a non-empty `E`:

- **`E` MUST be an ARTEFACT the campaign reads, not a value compiled into it**,
  and each member MUST carry the property's identity (definition hash and
  property index), the REASON it is excluded, and the CONDITION under which it
  returns. A campaign that cannot say why it skipped something has not narrowed
  its claim, it has weakened it silently.
- **NO SHARD HOLDING A MEMBER OF `E` MAY HOLD AN IN-SCOPE PROPERTY.** A shard is
  the unit a campaign can decline to run, so a declined shard holding an in-scope
  property drops that property too — a silent widening of `E` beyond what it
  names. The campaign MUST refuse an `n` that does not satisfy this.
  THE RULE IS EXACTLY ITS REASON, AND NOT THE STRONGER ONE IT IS TEMPTING TO
  WRITE. "Every member is ALONE in its shard" would also be sufficient, and is
  the ordinary case with a single exclusion, but it forbids something harmless:
  two MEMBERS sharing a shard drop only each other, and both are named. What
  must never happen is an UNNAMED property going with them.
- **COVERAGE NARROWS, THE OTHER CONDITIONS DO NOT.** Each property NOT in `E`
  MUST still be attempted exactly once and its verdict MUST still equal `S`. Each
  property IN `E` MUST be attempted by NO shard: a member that was attempted
  anyway is a campaign disagreeing with its own scope, and is a failure, not a
  bonus.
- **THE REPORTED IDENTITY MUST BIND `E`.** A campaign identity binding the
  determinism context and the partition but not the exclusion set would let two
  runs covering different subsets claim the same verification. The identity a
  scoped campaign reports MUST therefore bind both the base campaign identity
  above and the exclusion artefact.
- **A PASS MUST NAME WHAT IT DID NOT COVER**, at the point the result is
  reported, and MUST state that the full-corpus guarantee is not established. A
  scoped pass establishes `F(S) = S` over the corpus MINUS `E` and NOTHING
  WIDER — it is a strictly weaker claim than this section's ordinary one, and
  reporting it as though it were the ordinary one is the defect the whole
  self-check exists to prevent.

**WHAT IT COSTS, STATED RATHER THAN SOLD.** The guarantee stops covering the
whole corpus. For each member of `E` the campaign no longer verifies that the
property's verdict under `S` is still what `S` records — including, where the
member is recorded UNPROVEN, that it is still unproven. That is a real reduction
in what a green campaign means. What it buys is that the campaign RUNS: a check
that completes over a stated subset is worth more than one that has never
completed over everything, and the subset is stated precisely so a reader can see
which of the two they have.

**Campaign identity across parallel shards (normative once offered).** The
throughput of this mode comes from running the shards as SEPARATE parallel jobs
and merging their emitted results.

**THIS IS A KERNEL-LOCAL INTERCHANGE, NOT A CROSS-KERNEL ONE, AND SAYING SO
REPAIRS A CONTRADICTION THIS SECTION CARRIED.** §7.5 pins no encoding and no
destination for a shard result, yet required one to CARRY things — and the
cost-emission subsection below states, as a general principle, that a requirement
phrased against an unpinned artifact cannot be checked. §10 does not reference
§7.5 at all, so the obligation had no witness anywhere. The requirement is
therefore scoped to what it can actually bind: a kernel's own emissions, merged
by that same kernel. Two kernels are NOT expected to merge each other's shard
results, and a kernel is free to choose the encoding, the spelling of the
granularity, and the digest — none of that is observable semantics, and §10
compares none of it.

What remains normative is WHAT must be bound, not how. An emitted shard result
MUST carry a CAMPAIGN IDENTITY binding the FULL determinism context — the proven set `S`, the author
hints, the solver version, the effective rlimit, THE KERNEL'S STRATEGY SEQUENCE
(the inputs §7.2/§10.5 make a
proof outcome a function of), and THE PARTITION — both the assignment granularity
and the shard count `n`. The partition belongs there because emissions produced
under different ones are not one application of `F`: their union can
double-attempt one property and miss another. The self-check would catch that,
but it would report it as a corpus defect rather than as the mixed campaign it
is. `n` matters as much as granularity — two campaigns identical in every input
but sharded 8 ways and 16 ways produce overlapping shard indices, so a merge that
bound granularity alone would accept a set of emissions drawn from both.

THE STRATEGY SEQUENCE IS NAMED EXPLICITLY BECAUSE THIS LIST SILENTLY WENT
INCOMPLETE ONCE BEFORE. §7.2's sequence decides WHICH goals prove, so it is an
input a proof outcome is a function of, and the parenthetical above already said
as much — but the enumeration did not carry it, and two §7.2 strategies were
added under that enumeration without it being revisited. Emissions from binaries
whose sequences differ are not one application of `F`: one shard's property can
discharge under a strategy the other's binary never attempts, and the merge would
accept the union as a single campaign. A kernel binds this however it likes — a
revision counter, a digest of the sequence, or the identity's own version — since
§7.5 pins no encoding; what is normative is that two binaries with different
strategy sequences MUST NOT merge as one campaign. A kernel that adds, removes or
reorders a strategy without moving this binding has made its campaign identity
stop discriminating, which no self-check downstream can recover. A merge MUST reject any emission whose campaign
identity differs from its own BEFORE running the self-check: verdicts produced
under different hints, a different solver, or a different budget are not one
application of `F`, and their union verifies nothing. The merge MUST also require
exactly one emission per shard index `i` with `0 ≤ i < n` — a missing, duplicate,
or out-of-range shard is a loud failure, never a silent partial pass. A single
identity, recomputed by the merge, is what stops two runs from claiming the same
verification from different contexts.

**Per-attempt cost emission (OPTIONAL, pinned once offered).** A kernel offering
sharded mode MAY additionally emit a COST RECORD per §7.2 property-proof SOLVER
attempt. BOTH qualifiers bind. `solver`, because every member below describes a
solver call: a property attempt that never reaches the solver — §7.2's
translation bails — has no budget, no counter and no verdict to report, and is
OUT. `property-proof`, because §6.1.1's termination-measure search also reaches
the solver, per DEFINITION, with no property index to key a record to, and is
equally OUT. So a consumer reads this as the solver cost of proving properties,
neither as every property attempt nor as the whole solver cost of a run. A kernel
that does not is NOT deficient, and no verdict, campaign identity, merge result
or conformance outcome may depend on the emission or its absence — it is a
diagnostic, in the sense §7.4 and `prove/attempts.txt` already use, and §10 does
not compare it across kernels.

It exists because the cost of a sharded campaign is not otherwise recoverable.
Shard assignment is required above to be reproducible by an independent runner,
which forbids deriving it from wall-clock time; and the campaign's own cost
cannot be measured by a cheaper run, because a reduced budget truncates exactly
the attempts that dominate it. The only place the full-budget cost of an attempt
exists is the run that performs it.

**Wire format (normative once offered).** The emission is UTF-8 text, ONE JSON
object per line, each terminated by a single LF (`0x0A`). The emission MUST be
SEPARATELY ADDRESSABLE: a consumer reads it without parsing, or even locating, a
shard result. That is stated as a property of the emission rather than as a
relation to the shard result, because this section pins no destination or encoding
for the latter — a requirement phrased against an unpinned artifact could not be
checked. Each object MUST carry AT LEAST these members,
and MAY carry others (see the forward-compatibility rule below, and the
wall-clock permission at the end of this subsection):

    hash        string   the definition's identity hash
    prop        integer  the property index within that definition
    strategy    string   an OPAQUE, kernel-chosen label for the §7.2 strategy
                         that emitted the attempt
    detail      string   an OPAQUE, kernel-chosen discriminator within that
                         strategy, "" when it has none
    budget      integer  the effective rlimit for THIS attempt, which is not
                         always the run's nominal budget — §7.2's reduced-budget
                         attempts run at their own. NEVER null: §7.2 requires an
                         exact rlimit on every property-proof solver invocation
                         and §7.5's campaign identity binds it, so an in-scope
                         attempt always has one. A kernel whose solver imposed no
                         such budget has not met §7.2 for that attempt, and
                         reporting null here would let that pass as conforming
    consumed    integer  the solver's reported resource counter, or NULL when
                         and only when the solver reported none. This is
                         INDEPENDENT of `invalid` in both directions: §7.2
                         classifies `memout` and a below-budget `canceled` as
                         aborts, and both exit normally WITH a counter, while a
                         killed process leaves none. A producer MUST NOT derive
                         either member from the other, and MUST NOT invent a
                         number for a measurement that was never taken.
    invalid     boolean  true iff the attempt was an abort (§7.2 #72) — a wall
                         cap, a memout, missing telemetry, any environmental
                         invalidating condition. An abort is NOT an outcome.
    verdict     string   "unsat" | "sat" | "unknown" when `invalid` is false, and
                         NULL when it is true. §7.2 gives an aborted attempt no
                         valid verdict, so there is none to write: a producer
                         MUST NOT substitute "unknown", which is a real solver
                         answer meaning the budget was spent without deciding,
                         and a consumer that saw it there would count an
                         environmental failure as a measurement.

Unknown members MUST be ignored by a consumer, so the format can gain fields
without breaking one — which is the same rule read from the producer's side, and
the reason the list above is a floor rather than the whole object. A record MUST be complete on its line: a consumer reads
whole lines and never reassembles an object across them.

**A record MUST be written and flushed BEFORE the attempt that follows it
begins.** This is what makes "a valid prefix" well defined rather than a hope: a
run killed at any instant leaves a file whose every complete line is a complete
record, and a consumer MUST treat a trailing partial line as absent rather than as
corrupt. Without a stated encoding and this flush rule the prefix guarantee is not
implementable — a buffered array, a CSV, and a JSON document would all satisfy a
list of fields while disagreeing about what a truncated file means.

**`strategy` and `detail` are OPAQUE, and this is not an oversight.** §7.2 keeps
its strategy labels, detail vocabulary, ordering and encoding DELIBERATELY
unspecified — it says so, and it gives the reason: an obligation no reader could
derive is not one to impose. A shared vocabulary here would contradict that
directly, so this section does not create one. The only requirements are that the
values DISTINGUISH a property's attempts from one another WITHIN ONE EMISSION —
including attempts a driver repeats, which are separate attempts and MUST NOT
collide — and be STABLE across one kernel BUILD, which is what makes a kernel's
own emission joinable to its own scripts. Neither obligation reaches further: a
label is not a compatibility surface across versions, and treating it as one would
rebuild the interchange contract this section declines.
Two kernels' labels are NOT comparable and a consumer MUST NOT join on them; the
portable key is `(hash, prop)`. A reader wanting per-attempt correspondence across
kernels is asking for the interchange format §7.2 declined to build.

**Consumed resource is REPORTED, never compared.** The value is the solver's
counter, and this specification requires only that a kernel report what its
solver reports. Two kernels running byte-identical scripts under the same pinned
solver are expected to agree, but agreement is NOT required and a difference is
NOT a conformance failure — the quantity is instrumentation about a search, not
an observable semantic. A kernel MUST NOT admit it into a campaign identity, a
proof outcome, or a merge decision.

**Records MUST be emitted as they are produced, not assembled at the end.** A
shard that exhausts its environment's time limit is the case the emission most
needs to survive: its attempts are the expensive ones, and an emission written
only on completion loses precisely the records that motivated collecting it. So a
consumer MUST be able to read a valid prefix of the emission from a run that was
killed, and a kernel MUST NOT buffer records to the end of a shard.

**What is portable, and what is not.** The FRAMING is fixed so that any consumer
can mechanically read any kernel's emission: the encoding, the line discipline,
the member names, and the types. The VALUES of `strategy` and `detail` are
kernel-local, and §10 does not compare this emission across kernels at all. So
"normative once offered" binds the shape a kernel writes, not an agreement between
two kernels about what they wrote.

**Wall-clock time MUST NOT be required.** A kernel MAY report it additionally,
clearly distinguished, but it varies with the machine and cannot be part of an
obligation a second implementer could satisfy.


## 8. The journal

Append-only, one JSON object per line: `seq`, `time` (RFC3339 UTC),
`author` (principal string, self-reported in local mode), `verifier`
(kernel version string), `name`, `kind`, `status`
(`accepted`|`falsified`|`rejected`|`blocked` (repoint refused by store policy; object stored, name unchanged)|`pending` (repoint DEFERRED awaiting an out-of-band proof under a `require_proven` policy (§8.5); object stored, name unchanged until a verification worker resolves it to `accepted` or `blocked`)), `hash`, `prev` (previous binding; §8.2), `error`,
`guarantee`, `termination`, `context`, `pubkey` (optional; §8.4), `sig`
(optional; §8.4), `envelope_b64`, `author_pubkey`, `author_sig` (the author's
publication statement; optional, all-or-none; §8.6.3), `recipient_sig` (the
SECOND signature over the same octets, transfer only; §8.7), `parent_rev` (the
revision the author SIGNED AGAINST, a decimal string; §8.6.3), `name_transition`
(`applied`|`unchanged`|`none`; §8.6.2), `applied_via` (the store's declared
application mechanism; §8.6.3), `chain`.

The exact member ORDER, the omission rule, and string escaping are normative — see
§8.2.1. This list names the members; §8.2.1 fixes their bytes, and §8.2.1's order
is the authoritative enumeration — if the two ever disagree, §8.2.1 is right and
this list is stale.

> **This list omitted `parent_rev` and `applied_via`, and the omission failed
> OPEN.** A reader building the entry type from this section alone silently drops
> `parent_rev` and therefore skips ENV-VERIFY-REVISION — the only check that
> catches ABA replay — while every conformance vector still passes, because no
> vector exercises the revision. One member drifted out unnoticed; the second was
> never added when §8.6.3 introduced it. Two hand-maintained enumerations of one
> fact disagree eventually, so `make check-spec-member-lists` now derives the
> comparison rather than trusting either.

Note that `prev` is the previous binding on EVERY publication of an existing name,
including one that re-publishes the hash already bound; it is omitted only when the
name did not previously exist (§8.2). Whether the binding changed is
`name_transition`, and MUST NOT be inferred from `prev`.

Every submission attempt MUST
be journaled, including gate rejections (which store no object). A cross-check
(§6.4) recorded to the journal uses `kind` = `cross`, status `accepted` (AGREE)
or `falsified` (DISAGREE), with the two cross-checked object hashes carried in
`hash` and `prev` — here `prev` names the OTHER operand, not a repoint origin.

`context` is the author-supplied hash of the context slice the submission was
built against: SHA-256 (lowercase hex) of the newline-joined, byte-sorted
definition hashes actually served by a `context` query. The slice output ends
with a `-- context-hash: <hex>` line; a submitter passes it back via
`put --context` (CLI) or the `context` argument (MCP). It hashes the served
identity set, not the rendered text, so presentation changes cannot alter what
"built against these specs" means. Self-reported and optional in local mode —
like `author`, it becomes trustworthy only under a hosted store that
associates served slices with sessions — but once journaled it is sealed by
the chain, making implemented-against-stale-specs detectable after the fact. The journal is
metadata: never part of definition identity, wall-clock timestamps permitted
(the kernel's no-clock rule protects verification semantics only).

`chain` makes the journal tamper-evident. For each appended entry:
`chain = SHA-256(anchor + "\n" + entry-bytes)` rendered as lowercase hex,
where `entry-bytes` is the entry's compact JSON with `chain` empty (omitted),
and `anchor` is the `chain` of the most recent chained entry — or, when no
chained entry exists yet (a journal predating this field), the SHA-256 of the
entire byte prefix before this entry, which retroactively seals legacy lines.

`anchor` is the 64-character lowercase HEX TEXT in both cases, never the 32 raw
bytes it renders, and `+` is concatenation of that text with the LF and the entry
bytes. The legacy prefix is every byte of the file before this entry's first
byte, INCLUDING the LF separators that terminate the preceding entries. Both are
stated because neither is recoverable from the surrounding prose: `chain` is
defined as a rendered value, so "the `chain` of the most recent entry" reads
equally as the text or as the bytes, and "entire" does not by itself say whether
a record separator belongs to the prefix. A kernel choosing differently on either
point computes different chain values for the same journal, and the two then
reject each other's logs wholesale — with no fixture anywhere to catch it. Found
by an independent implementation that had to guess both.
A verifier MUST reject a journal containing an unparseable line, a `seq` gap
or reorder, an unchained entry after a chained one, or a `chain` mismatch.
One limitation is inherent and disclosed rather than papered over: deleting
entries from the TAIL leaves a self-consistent file; an external anchor (the
version-control history of the store) is required to detect it.

### 8.1 Store layout

The reference filesystem store layout is normative for local conformance:

```
codebase/
  objects/<hash>.bin   canonical O1 Def bytes (§1)
  meta/<hash>.json      indented metadata JSON, two-space indent
  names.json            indented object mapping name -> current hash
  log.jsonl             append-only compact JSON log entries
  proofq/<hash>.job     pending verification-worker jobs (§8.5); .lease when claimed
```

`proofq/` is an optional work queue, not part of identity or the conformance
corpus; a kernel without the async proof gate (§8.5) need not create it.

Object filenames MUST match their hash, and a conforming reader MUST reject or
at least report an object whose canonical bytes do not hash to the filename.
A conforming reader MUST ALSO re-validate a loaded object against the static
semantics (§2) before use, rejecting it on failure: content addressing proves
the bytes are intact, not that they encode a well-formed definition, and the
typechecker and evaluator are not total on malformed `Def`s (a nil type or body
would fault them). Objects written directly into the store — the team/hosted
threat model — never passed the gate, so the store is trusted because it is
checked, not merely because it is content-addressed. Validation MAY be lazy
(on first access) and cached, since objects are immutable.
Names are mutable local aliases. Repointing a name never deletes or mutates the
old object.

`names.json` is metadata and may be rendered with ordinary JSON object key
ordering for the host implementation; hash identity never depends on it. For
deterministic API output, commands that list names sort name keys ascending.

Writes to `names.json`, `meta/`, and `objects/` MUST be atomic (write to a
temporary file in the same directory, sync, rename): the name index and the
journal are not reconstructible from `objects/`, so a crash-truncated write is
unrecoverable outside version control. A store opener MUST refuse to open a
store whose `names.json` exists but does not parse, rather than treating it as
an empty index — silently losing every name is strictly worse than failing.

`meta/<hash>.json` contains `Meta`: definition name, type-variable names,
constructor names, property names, guarantee, mutation score and waived
mutants, termination, author, parameter names, confinement verdicts, and
proven property indices. Metadata may change without changing the object
hash.

Metadata splits along a naming/verdict boundary. NAMING fields (definition,
type-variable, constructor, property, and parameter names) belong to an
ALIAS: structurally identical definitions content-address to the same
object, so one object may be bound by several names, each with its own
vocabulary. The top-level naming fields hold the most recent put's naming;
prior aliases are preserved in an `aliases` map keyed by name. Constructor
resolution (§1.4) resolves each name through its own naming block — the
alias entry when the name is not the object's most recent one. VERDICT
fields (guarantee, termination, confinement, proven property indices,
mutation score, waived mutants) belong to the HASH: a proof of an object is
a fact about the object regardless of which name submitted it. A put of an
already-present object therefore MERGES metadata rather than clobbering:
verdict fields carry over, and when the incoming name differs, the previous
name's naming block moves into `aliases`.

`waived_mutants` records surviving mutants judged semantically equivalent to
the original, keyed by the mutant's content hash, each carrying a
justification, the judging principal, and optionally a reference to a
machine-checkable equivalence artifact. Waivers are annotations, never
kills: mutation scoring reports them separately and the killed/total score
is unaffected. A waiver may only be recorded for a mutant that currently
survives every property.

### 8.2 Journal sequencing

`seq` is one plus the number of existing newline-terminated log records. Local
time format is `time.Now().UTC().Format(time.RFC3339)` equivalent: UTC with
`Z`, no subsecond field. Hosted stores may use stronger sequencing, but a
conformance fixture must specify exact journal bytes if journal replay is under
test.

Gate rejection logs contain no object hash. Accepted and falsified logs contain
the stored object hash; `prev` is the hash the submitted name pointed at BEFORE
this entry — **always**, including when it already pointed at the same hash. It
is omitted only when the name did not previously exist.

> **Amended.** This previously also omitted `prev` "when the name already
> pointed at the same hash". That was harmless while nothing signed the
> transition, and became a contradiction once §8.6 bound the parent: a same-hash
> re-publication journalled an absent `prev`, while its envelope named the real
> parent, so §8.6.4(5) compared `-` against a hash and MUST fail. A correctly
> signed, correctly accepted publication produced a journal that failed its own
> verifier. Collapsing an unchanged binding to "absent" destroyed the distinction
> between *there was no previous value* and *the previous value was the same
> one* — and the second is exactly what a parent commitment needs to express.
>
> This defect was found by an independent implementation reading only the
> normative text, which derived the contradiction before any code was compared.

Whether the binding CHANGED is recorded separately and MUST NOT be inferred from
`prev` — see `name_transition` in §8.6.3.

### 8.2.1 Canonical entry encoding

A journal entry is a compact JSON object whose members appear in exactly this
order:

```
seq, time, author, verifier, name, kind, status, hash, prev, error,
guarantee, termination, context, pubkey, sig,
envelope_b64, author_pubkey, author_sig, recipient_sig, parent_rev,
name_transition, applied_via, chain
```

Field order is NORMATIVE, not a formatting preference. `chain` (§8) and the
entry signature (§8.4) are both computed over "the entry's compact JSON", so two
implementations ordering these members differently compute different chain values
and different signatures for the same logical entry — and each then rejects the
other's journal wholesale. An undefined order is a byte-level fork waiting for a
second implementation.

Members whose value is empty (or zero, for `seq`) are omitted, except `seq`,
`time`, `author`, `verifier`, `name`, and `status`, which are always present even
when empty.

> `verifier` was missing from this list in the first draft of §8.2.1. Because the
> conformance vectors carry `"verifier":""`, a strict reader implementing the prose
> literally REFUSED the fixture's own journal line — so the prose and the vectors
> described two different chains, signatures and entry digests for one entry, which
> is the exact divergence §8.2.1 exists to prevent, occurring inside §8.2.1. Found
> by an independent implementation running the vectors against the text.

String values are escaped MINIMALLY: only `"`, `\`, and characters below U+0020
are escaped, using JSON's short forms where they exist (`\"`, `\\`, `\b`, `\f`,
`\n`, `\r`, `\t`) and `\u00XX` otherwise, where `XX` is LOWERCASE hex (`\u001f`,
never `\u001F`). The case is normative for the same reason the member order is:
the chain, the entry signature and the entry digest are all computed over these
bytes, so two kernels spelling one control character differently fork every
journal containing one. The rule was silent on it until an independent
implementation picked lowercase by convention and said so. All other characters, INCLUDING
non-ASCII, appear as literal UTF-8. `<`, `>`, `&` and `/` MUST NOT be escaped.

Two exceptions, both required: U+2028 and U+2029 MUST be escaped as `\u2028` and
`\u2029`. They are Unicode line terminators and the journal is a line-delimited
format, so a literal one invites a reader splitting on Unicode line boundaries to
see two records where there is one.

Member order alone is not sufficient for byte agreement while string values still
have several valid spellings. `error` and `guarantee` are free-form, so a rejection
message containing `<` is enough to fork two implementations — and since chain
hashes, entry signatures and entry digests are all computed over these bytes, that
fork means each rejects the other's journal wholesale. Note that at least one widely
used encoder escapes `<`, `>` and `&` by default for HTML safety; that is a
language-specific habit, not an RFC 8259 requirement, and it is not canonical here.

The canonical line is the JSON object bytes ALONE. The record separator (a single
LF between entries) is a framing concern and is NOT part of entry identity: it does
not enter the chain, the entry signature, or the entry digest.

A verifier MUST read entries STRICTLY: parse the line, re-encode it canonically,
and reject the journal unless the result is byte-identical to the stored line.
Unknown members, duplicated members, reordered members, added whitespace, and
trailing content after the object are all errors.

Canonical writing with lenient reading protects nothing: a normative order would
then bind writers while readers accepted several spellings of one entry, and
since `chain` and signatures are over these bytes, accepting a second spelling
means accepting two identities for one entry. It follows that a tool MUST NOT
parse a non-canonical line, normalize it, and verify the normalized form — that
verifies a statement other than the one the journal contains.

### 8.2.2 Publication identity

An artifact hash identifies CONTENT, not a publication of that content. The same
artifact may be published more than once — a re-publication of the hash already
bound is a valid recorded no-op (§8.6.2) — so an artifact hash does not address a
publication, and a reader that selects the first or last matching entry is
guessing which was meant.

The identity of one publication is its **entry digest**: SHA-256 over the exact
canonical entry line of §8.2.1, lowercase hex — the object bytes only, excluding the
record separator.

Where the entry is CHAINED, the digest also fixes its position, because `chain` is
part of the line and two entries identical in content at different positions have
different chains. Where it is NOT chained, the digest identifies content only: an
unchained entry duplicated verbatim at another position has the same digest.

> An earlier draft claimed the digest fixes position unconditionally. It does not:
> `chain` is not an always-present member, so a digest cannot establish position
> without a chain or a signed external index. An implementation relying on
> positional uniqueness MUST therefore require the entry to be chained.

An ordinal (`seq`) is a convenience for humans and does not survive copying
between stores; the entry digest does. An implementation SHOULD return both when
accepting a publication, so a client can verify the exact accepted transition
rather than searching for it.

### 8.3 API and MCP result shape

The CLI and MCP server share one API layer. Tool results are text unless a
command explicitly documents JSON mode.

- `put` accepts source text plus an author, stops at the first elaboration error
  or gate rejection, journals every attempted top-level form, and returns one
  report per processed form. CLI exit code is `0` for all accepted, `1` for a
  rejection or command error, and `2` when at least one processed definition is
  falsified and no rejection occurred.
- `put --json` returns an array of reports with fields `name`, `hash`, `kind`,
  `status`, `guarantee`, `termination`, `confinement`, `prev`, `ctors`,
  `error`, and `props`.
- `context` prints spec projections in breadth-first dependency order from the
  requested names. Dependencies are sorted by hash before enqueuing. Each
  section's token estimate is `len(section)/4 + 1`; sections that would exceed
  a positive budget are omitted and named in the footer.
- `dependents` scans all object hashes in ascending order and prints current
  names or `name@shortHash` for superseded objects.
- MCP uses JSON-RPC 2.0 over newline-delimited stdio. Supported methods are
  `initialize`, `ping`, `tools/list`, and `tools/call`; notifications get no
  response; unknown methods return `-32601`. Tool call failures are encoded as
  successful JSON-RPC responses with `isError: true` and a text body beginning
  `error: `.

### 8.4 Signed entries (authorship)

A journal entry MAY be signed, making authorship unforgeable and verifiable
offline — the host is not the root of trust. A principal IS an Ed25519 keypair;
its public key is its identity. The chain (§8) seals ORDERING; a signature seals
AUTHORSHIP, and the two are independent (re-chaining a forged entry does not make
it verify).

- `pubkey`: lowercase hex of the 32-byte Ed25519 public key of the signer.
  Absent (or empty) means the entry is **unattributed** — signing is opt-in and
  a store of unsigned entries is conformant.
- `sig`: lowercase hex of the 64-byte Ed25519 signature over the entry's
  *signed content*.

The **signed content** is the entry's compact JSON with the store-assigned
fields `seq`, `time`, `verifier`, `applied_via`, and `chain`, and the `sig` field
itself, all set empty/omitted — i.e. the signature covers exactly the authored
fields (including `pubkey`), independent of where the entry lands in the log.

The exclusion list is exactly the set the STORE assigns rather than the author.
`applied_via` (§8.6.3) belongs to it for a reason worth stating, because
including it would break signatures in a way that looks like tampering: the
author cannot know which mechanism the store will use, so a signer would
necessarily sign the member empty while the store persists it populated, and
every signed entry would then fail verification against its own honest record. A signer
sets `pubkey` and `sig` before the `chain` is computed, so the chain covers the
signature too.

A verifier MUST, for every entry whose `pubkey` or `sig` is non-empty, reject
the journal unless `pubkey` is a well-formed 32-byte key and `sig` is a valid
Ed25519 signature under it over the signed content. An entry carrying a `pubkey`
with no valid signature (or vice versa) is a forged attribution and MUST be
rejected, not treated as unattributed. Entries with neither field are
unattributed and impose no signature obligation. This is metadata (never part of
definition identity); the reference kernel key format is hex of the 64-byte
Ed25519 private key (a 32-byte seed is also accepted) in a `.key` file.

### 8.5 The async proof gate (require_proven)

Every guarantee a repoint policy (§8.3 / the store policy model) enforces —
`forbid_falsified`, `require_total`, `min_mutation_score` — is recomputed
synchronously in the put path: the kernel re-runs the tests, termination, and (on
demand) the mutation engine against the submitted object before deciding the
name. **Proof is the exception.** SMT proving is unbounded work (§7.2) and cannot
run inside a submission, so a `require_proven` rule cannot be decided
synchronously.

A `require_proven` rule therefore splits the repoint decision in two:

1. At put time, after the synchronous policy checks pass, the object is stored
   and its verdicts recorded, but if it is not already fully proven the name is
   **not** moved. The attempt is journaled `pending` and the object hash is
   enqueued for out-of-band proving. A def that can never be proven — one that is
   `falsified`, or one that swears no properties — is journaled `blocked`
   instead, not `pending`.
2. A verification worker proves the queued object (deterministically — seeds
   derive from the content hash and the solver is pinned, so any worker yields
   the identical verdict). When every property proves, the worker re-checks the
   synchronous policy and repoints the name, journaling `accepted` (a `put`-kind
   entry with `prev`); the worker MAY sign this entry (§8.4), making the bound
   `proven` badge an authenticated "the verifier re-proved this" rather than a
   publisher's claim. If the object does not fully prove, the name stays put and
   the attempt is journaled `blocked`. The worker also records the proof itself
   as a `prove`-kind `accepted` entry.

This is metadata mechanism, not identity: the queue, the `pending` state, and the
worker are all outside the hashed `Def`. A kernel MAY omit the gate entirely
(treating `require_proven` as unsupported); one that implements it MUST NOT bind a
`require_proven` name to an object that is not fully proven. Because proofs are
re-earned by whoever consumes the object, a consumer never has to trust that the
worker actually proved anything — the gate is a convenience and a policy-
enforcement tier, not a root of trust.

### 8.6 Signed publication (the author's statement)

§8.4 signs a journal ENTRY, which seals custody: the entry has not been altered
since it was written. It does not establish authorship to a third party, because
the entry is composed by the store — a store could sign an entry naming anyone.
A **publication envelope** is the author's own statement, signed before submission
and persisted verbatim, so authorship becomes checkable without trusting the store.

The two are independent and MAY both be present. They answer different questions:

| | question answered | signer |
|---|---|---|
| entry signature (§8.4) | has this record been altered? | whoever holds the store's key |
| publication envelope | who requested this exact transition? | the author |

An envelope covers only what the author controls: the name, the artifact, and the
transition. It MUST NOT cover store-derived verdicts (`status`, `guarantee`,
`termination`, policy outcome) — those are re-derivable from content bytes (§7),
and an author cannot predict them, so requiring a signature over them would make a
policy decision indistinguishable from a forged statement.

#### 8.6.1 Canonical encoding

An envelope is a byte string: a version line, then a fixed number of `key=value` lines,
in the order below, each terminated by one LF (`0x0A`). There is no other
whitespace, no trailing content, and no optional field (**ENV-FIELD-COUNT**,
**ENV-FIELD-ORDER**, **ENV-LINE-LF**).

```
oath-publish/2
op=put
name=<name>
artifact=<64 lowercase hex>
parent=<64 lowercase hex | ->
parent_rev=<canonical decimal>
author=<64 lowercase hex>
license=<SPDX expression | ->
```

`license` is the terms the publisher ASSERTS for this publication (§12), and `-`
asserts none. It is deliberately NOT validated here: this layer is the notary for
what the author signed, and checking expression syntax would drift publication
into policy enforcement.

`oath-publish/1` is the same shape WITHOUT the `license` line — six lines, not
seven. Implementations MUST still read it: §8.6.4 requires an entry to be
verified under the format it was recorded with, and a kernel that read only its
newest shape would reject correct historical signatures, destroying evidence
rather than admitting it. A `/1` envelope asserts no terms, and MUST be reported
as that explicit no-assertion state rather than as an empty field — "the format
had no licence line" and "the publisher chose to say nothing" are different
historical facts.

> This section documented only `/1` for several commits after the kernel began
> emitting `/2`, so the normative text described an envelope the reference no
> longer produced and the vectors no longer contained. A blind implementation
> reading it would have built `/1` and failed every canonical vector — which is
> precisely how it was found.

The version line is inside the signed bytes, so a signature under one format
version can never be mistaken for another.

The octets are UTF-8. (An implementation reading them as bytes never needs to
decode, but a name may contain non-ASCII, and two encodings of one name would be
two different statements.)

A conformant implementation MUST reject an envelope, on both encoding and
verification, unless all of (**ENV-REENCODE** additionally requires that parsed
octets re-encode to themselves byte-for-byte):

- **ENV-TAG.** the first line is a format tag this version DEFINES — `oath-publish/2`, or
  `oath-publish/1` for historical verification (§8.6.1). Any OTHER tag is not a
  newer envelope to be interpreted — it is an envelope this version cannot verify, and accepting it
  under these rules would read a signature made under one format as though it
  were made under another;
- **ENV-VALUE-CHARS.** every value is free of LF, CR, and any character below `0x20` or equal to
  `0x7F`. A value containing LF would inject a line, and the encoding would stop
  being uniquely decodable. Note this rule is reachable only on the ENCODING
  side: an injected LF in stored octets presents as a line-count error, never as
  "a value contained an LF";
- **ENV-OP-PUT.** `op` is `put` (the only operation defined in this version);
- **ENV-HEX-LOWERCASE.** `artifact` is 64 **lowercase** hex characters. Uppercase MUST be rejected: the
  encoding is compared as bytes, so `ABAB…` and `abab…` would be different
  statements about one artifact;
- **ENV-PARENT-FORM.** `parent` is 64 lowercase hex, or exactly `-` meaning the name had no previous
  value;
- **ENV-REV-CANONICAL.** `parent_rev` is a non-negative integer in canonical decimal — no leading zeros,
  no sign, no spaces. `03` and `+3` MUST be rejected, since they would be distinct
  bytes for one revision. It is **unbounded**: an implementation MUST NOT impose a
  machine-word limit, because doing so would declare a valid historical statement
  malformed once a name had been repointed often enough;
- **ENV-NAME-NONEMPTY.** `name` is non-empty and otherwise unconstrained by this section beyond the
  character rule above. In particular a name MAY contain `=`; parsing splits each
  line at its FIRST `=`, so `name=a=b` names `a=b` and is not ambiguous;
- **ENV-PARENT-CONSISTENT.** `parent` is `-` **if and only if** `parent_rev` is `0`. A first publication has
  both or neither; allowing disagreement would let one envelope describe two
  different states;
- **ENV-AUTHOR-HEX.** `author` is 64 lowercase hex.

> This bullet read "exactly `oath-publish/2`" while the paragraph above it said
> "Implementations MUST still read `/1`". Both were added by repairs, in
> different rounds, and neither round re-read the other's text — so the section
> simultaneously REQUIRED and FORBADE accepting a `/1` envelope. Nothing
> witnessed either reading: every `/1` vector in the corpus is a `reject` record
> refused on other grounds, so a conformant implementation could take either side
> and pass. A contradiction no fixture can see is invisible to conformance and
> visible only to someone implementing from the prose.

Parsing MUST be strict: unknown keys, missing keys, duplicated keys, reordered
keys, a missing trailing LF, and trailing bytes are all errors. An implementation
MUST additionally verify that re-encoding the parsed value reproduces the input
bytes exactly. Canonical encoding without canonical parsing would protect identity
at creation and discard it at verification.

#### 8.6.2 The name revision

`parent_rev` is the number of journal entries that have **applied a transition** to
that name. It versions the name BINDING; it is not a publication counter, and the
journal already counts and orders events.

A revision therefore counts distinct name STATES:

| before → after | transition | revision |
|---|---|---|
| (none) → A | `applied` | increments |
| A → B | `applied` | increments |
| A → A | `unchanged` | **unchanged** |
| no name operation | `none` | unchanged |

A re-publication of the hash already bound is a recorded **no-op**: valid,
journalled, and not a new version of the binding. If it advanced the revision, a
harmless no-op would invalidate every envelope prepared against a state that never
changed. ABA protection is unaffected: A → B → A increments twice, so an envelope
naming the first A carries the wrong revision even though the hash matches again.

Whether an entry applied a transition is DERIVED from journal history, for EVERY
entry, and is never read from the entry's `name_transition` member. An
implementation MUST derive it as follows:

- entries whose `kind` is none of `data`, `func`, `put` (nor absent) applied
  nothing. A `prove` (§8.5) or `cross` entry concerns an ARTIFACT and touches no
  name, so counting it would inflate a name's revision. `put` IS a name-moving
  kind and its omission here was a defect: §8.5's verification worker repoints a
  name by journaling exactly a `put`-kind `accepted` entry, so excluding it made
  a genuine repoint derive as `none` and the revision never advance — silently,
  since such an entry moves the binding whether or not the fold counts it. The
  effect is confined to names bound through the async proof gate, and it weakens
  precisely the ABA protection this section exists to provide, for those names
  only. No conformance vector reaches it and the reference corpus contains no
  `put` entry, because that corpus is built by direct publication rather than
  through the gate — so nothing available to either kernel could have caught it.
  Found by an independent implementation reading §8.5 and §8.6.2 together;
- otherwise, `accepted` and `falsified` applied a transition, EXCEPT where the
  entry's `hash` already equals what the name is bound to at that point in the log,
  which is a no-op (`unchanged`);
- every other status applied nothing.

The derivation is a FOLD over the name's entries, not a per-entry predicate. It
must track what the name is bound to as it goes, and compare each entry's `hash`
against that running value. Entries written before `name_transition` existed
carry no member and need no special case: the fold is the same computation for
every entry, which is what makes the member's absence harmless.

The stored `name_transition` member (§8.6.3) is a RECORD of what the store
computed, never the authority for it. §8.6.4's ENV-VERIFY-DERIVED-TRANSITION
requires a verifier to derive the value and to FAIL any entry whose stored member
disagrees — so the member is redundant by construction, kept for diagnosis and
for cross-checking the store, and an implementation MUST NOT take it as the
answer for any entry.

> **This paragraph required the OPPOSITE until an independent implementation
> found it could not obey the specification at all.** It read *"an entry has
> applied a transition if and only if its `name_transition` member is
> `applied`"*, and confined the fold above to legacy entries — while §8.6.4 said
> a verifier MUST derive the transition and MUST NOT take it from the member, and
> cited THIS section for a derivation this section forbade it to use. Each
> sentence was defensible alone; together they were unsatisfiable.
>
> Resolved toward §8.6.4 because only §8.6.4 states a failure direction: reading
> the member inverts the trust model for exactly the field that decides whether
> clause 5 runs, so a store could label a transition `unchanged`, attach a
> genuine signature over an unrelated envelope, and never be checked. A
> specification that determines no answer determines no interoperability, and
> the blind implementation had to GUESS which half to obey — it guessed the one
> the reference kernel had also chosen, which is luck rather than derivation.

> A per-entry test — "`prev` equals `hash`, so it was a no-op" — cannot work, and
> the first draft of this section specified exactly that. The rule legacy entries
> were written under (§8.2, before amendment) omitted `prev` whenever the name
> already pointed at the same hash, so a legacy no-op carries NO `prev`, and an
> absent `prev` is irrecoverably ambiguous between "the name was new" and "the name
> was already here". The test therefore misses not some no-ops but ALL of them.
>
> Measured on the reference corpus: 169 of 187 names would receive an inflated
> revision, one counting 8 revisions for a single distinct state, with 526 entries
> in the ambiguous state. That turns the revision back into the publication counter
> this section opens by saying it is not, and quietly falsifies the replay-protection
> property for every pre-amendment name. Found by an independent implementation,
> which proved it from the pre-amendment §8.2 text quoted in §8.2's own amendment
> note.

A revision MUST be monotonic per name and MUST NOT be reused. This is what makes
replay protection survive an A→B→A cycle, where a `parent` hash alone becomes valid
again. Names in this version are only ever repointed, never deleted, so an
unresolvable name is one that was never published (`parent=-`, `parent_rev=0`). An
implementation that adds deletion MUST NOT allow a revision to reset, or every
historical envelope for a recreated name becomes replayable; a tombstone retaining
the revision, never reusing a deleted name, or a permanent name epoch inside the
envelope are the safe designs.

#### 8.6.3 Journal fields

- `envelope_b64`: the exact envelope octets, base64-encoded. A store MUST persist
  the octets verbatim and MUST NOT re-encode, normalize, or reformat them at any
  point. They are the historical statement; the duplicated fields below are its
  interpretation. Reconstructing them later from those fields would let an encoder
  change silently invalidate old signatures — the signature would remain correct
  and stop verifying.

  **Base64 is a storage representation, not a transformation of the statement.**
  Envelope octets contain LFs and a journal is one JSON object per line (§8.1), so
  they cannot appear literally. "Verbatim" therefore means the exact octets are
  recoverable as the DECODED value of this member.

  The dialect is pinned, because "base64" alone admits several spellings of one
  byte string and this member is compared and re-encoded (§8.2.1): RFC 4648 §4
  **standard** alphabet (`+` and `/`), padding **required**, no line breaks, no
  whitespace anywhere, no URL-safe substitutions (**ENV-B64-DIALECT**). **ENV-B64-CANONICAL**: a verifier MUST additionally
  reject the member unless re-encoding the decoded octets reproduces it exactly,
  so alternate spellings that decode to the same octets from different stored
  bytes are refused.

- `author_pubkey`: lowercase hex of the key that signed the envelope octets.
- `parent_rev`: the revision the author SIGNED AGAINST, as a decimal STRING. It is
  the author's own claim about what they were publishing over, preserved verbatim
  rather than recomputed. A JSON string and never a number: §8.6.1 makes the
  revision unbounded, and a float64 reader corrupts values past 2^53.
- `author_sig`: lowercase hex of the 64-byte signature over the **decoded**
  envelope octets. Never over the base64 text, and never over the JSON string
  bytes that carry it.
- `name_transition`: `applied`, `unchanged`, or `none` (§8.6.2). This records what
  happened to the NAME, which is a different dimension from `status`, which records
  what the store concluded about the ARTIFACT. A definition may be `falsified` and
  still bind its name; a request may be `rejected` and belong in the journal
  without moving anything; a `prove` or `cross` entry concerns an artifact and
  touches no name. Deriving either dimension from the other is not reliable, so
  both are recorded.

- `applied_via`: the serialization mechanism the store applied this entry under
  — `none`, `advisory-lock`, or `transactional-cas`. It is recorded on every
  entry a store writes, not only on those that move a name: the regime is a fact
  about the write, and an auditor reading a store's history needs it to be
  continuous rather than to appear only where a transition happened. **Absent is a fourth state and is not
  `none`.** Absence is the absence of a record; `none` is a positive statement
  that no coordination mechanism was used. Collapsing them would retroactively
  make a claim on behalf of every entry written before this member existed, and
  the fabricated claim would be the WEAKEST one — describing a store's own
  history as uncoordinated when the journal simply never asked.

  The values name the MECHANISM and assert no guarantee by themselves:

  - `none` — the store states no serialization mechanism was used (a
    single-process local store).
  - `advisory-lock` — the store states it used a lock that narrows the
    shared-writer window without closing it.
  - `transactional-cas` — the store states that the parent/revision comparison,
    the name update, AND the journal append all participate in ONE atomic
    operation. All three are required: a transaction around the name update
    alone leaves exactly the lost-update window this value exists to rule out,
    so "a transaction was used" is not the property being claimed —
    "the compare and the apply were indivisible" is.

  Unlike every other member in this section, this is the STORE's statement about
  its own behaviour rather than the author's. It is therefore store-assigned and
  excluded from the entry signature (§8.4), and §8.6.5 governs how it may be
  read.

These are metadata and never part of definition identity (§9). Their position in
the entry's member order is normative — see §8.2.1.

#### 8.6.4 Verification obligations

A verifier MUST, for every entry where any of `envelope_b64`, `author_pubkey`,
`author_sig` is non-empty, reject the journal unless ALL of:

1. **ENV-VERIFY-PRESENT.** all three are present. Any one alone attests to nothing;
2. **ENV-VERIFY-DECODE.** `envelope_b64` decodes under §8.6.3's pinned dialect, and the decoded octets
   parse under §8.6.1 and re-encode to themselves;
3. **ENV-VERIFY-AUTHOR.** the envelope's `author` equals `author_pubkey`;
4. **ENV-VERIFY-SIGNATURE.** `author_sig` is a valid signature under `author_pubkey` over the octets
   **decoded from** `envelope_b64` — not over a re-encoding of the parsed
   envelope, and not over the base64 text;
5. **ENV-VERIFY-AGREES.** for an entry whose transition is `applied` — DERIVED by
   the verifier from journal history, never read from the entry — the envelope's `name`,
   `artifact`, and `parent` equal the entry's `name`, `hash`, and `prev`
   respectively, where an empty `prev` corresponds to `-`.

> Clause 5 was previously UNSCOPED, which made it impossible to journal a refused
> publication honestly. §8 requires every submission attempt to be journalled and
> §8.6.4 says a failed attempt SHOULD be, but a refused attempt records the state
> that caused the refusal — a `prev` naming the current binding while the envelope
> names the stale one it was signed against. Unscoped, clause 5 then rejects the
> whole journal. Gate rejections were worse: they carry no `hash` at all, while
> `artifact` must be 64 hex, so the clause could never hold.
>
> The scope follows from the clause's own rationale — "the store recorded a
> transition its author did not sign" is a statement about an entry that RECORDED a
> transition. An entry that applied nothing makes no such claim, and its envelope is
> a record of what was attempted rather than of what happened. Found by an
> independent implementation, which noted this is the round-one §8.2 defect one layer
> up: a rule written for the accepted case, applied to every case.

> This section previously named a member `envelope`, which §8.6.3 had renamed to
> `envelope_b64`. That reading FAILS OPEN, which is why it matters more than a
> typo: an implementation checking presence member-by-member finds `envelope`
> always absent, concludes no obligation applies, and accepts every forged
> publication while passing every vector. Found by an independent implementation
> reasoning about the failure direction rather than the wording.

Failing (5) means the store recorded a transition its author did not sign, which
MUST be a hard failure rather than a warning.

**ENV-VERIFY-REVISION.** For an entry carrying `parent_rev`, the value MUST equal
the envelope's `parent_rev`, and MUST equal the name's revision derived from the
journal history preceding the entry.

> Without a persisted revision, ABA replay survives offline verification
> entirely: after `n` → A → B → A, an envelope signed against the FIRST A carries
> a stale revision, but clause 5 compares only name, artifact and parent — all of
> which are valid again after the cycle — and no entry member records the
> revision that would expose it. §8.6.2 claims "ABA protection is unaffected"
> because the envelope carries the revision; the journal then discarded it at
> admission, so the protection held only inside a live store. An offline auditor
> could not check the one property the revision exists to provide.
>
> Entries predating this member are verified without the check, and a verifier
> SHOULD report that the revision was unavailable rather than that it matched.

**ENV-VERIFY-DERIVED-TRANSITION.** A verifier MUST DERIVE the transition from the
journal history preceding the entry (§8.6.2), and MUST NOT take it from the
entry's `name_transition` member. Where a stored `name_transition` disagrees with
the derived value, the entry MUST fail verification.

> **What the journal preserves: everything the publisher SIGNED, and nothing the
> registry merely COMPUTED.** That single line decides both of this section's
> record-model rules and would have predicted them. A revision the author signed
> against is evidence and is kept verbatim; a transition the registry calculated
> is a computation and is re-derived. The journal had it exactly backwards —
> storing the computed transition and discarding the signed revision.
>
> Offline verification derives facts; it does not consume them. `name_transition`
> is not a publisher claim — it is a property of journal history, and it is
> written by the store. Reading it inverts the trust model for exactly the field
> that decides whether clause 5 runs at all: a store could label a transition
> `unchanged`, attach a genuine signature over an unrelated envelope, and the
> entry would pass every clause. Demonstrated by an independent implementation of
> this section.
>
> The consequence is that entry verification is a WHOLE-JOURNAL operation, not a
> per-entry one. That is not a new cost. Chain integrity, replay protection,
> revision evolution and ownership history are already journal properties — an
> isolated entry has never been independently meaningful, and `name_transition`
> was the one field pretending otherwise.
>
> For entries recorded before the field existed, the transition is derived by
> historical reconstruction under the KIND restriction of §8.6.2, and a verifier
> SHOULD report it as reconstructed rather than as stated. History is not
> rewritten; how it was interpreted is disclosed. Entries with none of the three fields
impose no obligation and are conformant.

A store accepting a publication MUST, **before** the name moves:

- **ENV-STORE-PRINCIPAL.** verify the signing key is the **authenticated principal**, not the key the
  envelope names. Verifying against the envelope's own `author` would always
  succeed, so a caller could submit any valid statement made by anyone;
- **ENV-STORE-ARTIFACT.** recompute the artifact hash from the submitted content and require it to equal
  the signed `artifact`. Because identity is a pure function of content (§1), this
  makes agreement between the client's and the store's elaboration an enforced
  precondition;

  **What `artifact` REFERS TO.** Where the submitted content is the canonical
  OBJECT octets, `artifact` is the hash of exactly those octets, and a store MUST
  validate and store the octets it received rather than deriving the object again
  from source. A store MAY decode them — decoding is total and injective over
  canonical bytes (§1.5), so a store can CHECK its reconstruction by re-encoding
  and comparing, and MUST refuse the publication if the result differs. Source
  MAY accompany the request for display, provenance and reproducible rebuilding;
  it MUST NOT be the input from which the stored object's identity is derived.

  > The distinction is not decoration, and the weaker arrangement is the tempting
  > one. If the publisher signs the result of ONE elaboration and the store
  > elaborates SOURCE a second time to decide what to store, then this rule is a
  > guard over two independent derivations rather than a property of one: any
  > later difference in normalisation, defaults, dependency resolution or kernel
  > version reopens the split, and the guard reports it as a refused publication
  > rather than preventing it. A store that receives the object cannot have that
  > class of disagreement, because there is only one derivation and the re-encode
  > check is decidable against the bytes in hand.
- **ENV-STORE-NAME.** require the signed `name` to be the name being published.
  Where the submission carries no separate target — object publication does not,
  since a canonical object is name-free (§1) — the signed `name` IS the name
  being published, and the rule's content is that a store binds THAT name and no
  other. The rule is not thereby retired: it still binds any interface that
  accepts a target alongside a statement, and such an interface MUST refuse a
  target that differs from the signed name rather than preferring either;
- **ENV-STORE-CAS.** require the signed `parent` to be the name's current binding;
- **ENV-STORE-REV.** require the signed `parent_rev` to be the name's current revision. This is what makes ABA replay detectable, since a hash alone is not monotonic.

**A SIGNED PUBLICATION SUBMITS THE OBJECT, AND SOURCE PUBLICATION IS UNSIGNED.**
A store MUST NOT accept an author statement alongside submitted SOURCE, and MUST
REFUSE such a request rather than ignoring the statement: a caller that sends one
is claiming these bytes are bound to its key, and a store that dropped the claim
would journal an unsigned publication the caller believes it signed. The two are
separate operations because they make different claims — source publication asks
the store to elaborate and the store owns the resulting identity; object
publication asks it to validate and store an object the publisher already
identified and signed.

The combination this forbids is the one that reads as strongest and is not: a
signed envelope plus source the store elaborates independently means the
signature covers one derivation while the stored object is another, with the
checks above reduced to comparing two results that agree today. Requiring them to
agree does not make them one, and the failure mode is a valid publication being
refused in production the first time they diverge.

A statement failing any check MUST NOT move the name. The object itself MAY still
be stored: storage is idempotent under content addressing and an unreferenced
object is inert. A failed attempt SHOULD be journalled, so the log records what
happened rather than only what succeeded.

#### 8.6.4a The signature convention

"A valid Ed25519 signature" is not a single predicate, and the choices are
observable between implementations: a signature one kernel accepts another may
reject. This version pins them.

**SIG-COFACTORLESS.** Verification MUST follow RFC 8032 §5.1.7 with the **cofactorless** equation
(`[S]B = R + [k]A`), and MUST reject a signature unless:

- **SIG-S-CANONICAL.** the encoded `S` is canonical, i.e. strictly less than the group order `L`.
  Non-canonical `S` values admit a second signature over the same message under
  the same key, which contradicts an envelope being *the author's statement*;
- **SIG-POINTS-CANONICAL.** `R` and `A` are canonical point encodings. A
  **canonical point encoding** is one where the 32 octets, read as a 255-bit
  little-endian `y` plus a sign bit, satisfy ALL of: `y` is strictly less than
  `p = 2^255 - 19`; `y` names a point on the curve; and the encoding is not
  `x = 0` with the sign bit set. The definition is spelled out because
  "canonical" alone does not carry it: a verifier reading the word as merely
  "decodes to some point" accepts `y >= p`, which re-admits the second encoding
  of a point that this rule exists to exclude. RFC 8032 §5.1.3 is the same rule;
  citing it for the verification equation and not for this left the strictest
  half of the convention to the reader.

**SIG-SMALL-ORDER.** A small-order `A` MUST be **rejected**. A point is
small-order iff `[8]A` is the identity — stated as the cofactor condition rather
than as a list of the eight points, because an enumeration is a set someone wrote
down and the condition is what it was written from.

**No order condition is imposed on `R`.** That is the rule as written and it is
deliberate here only in the sense that nothing in this version depends on it;
SIG-SMALL-ORDER constrains `A` alone. It is stated explicitly because the
surrounding text constrains `R` in SIG-POINTS-CANONICAL, so its absence from
SIG-SMALL-ORDER otherwise reads as an oversight a careful implementer would
"repair" — and a verifier that rejects small-order `R` rejects signatures a
conformant one accepts, which is the portability failure this section opens by
describing.

> This was previously a MAY, which is not a tenable option in this position: if two
> conforming verifiers may disagree about whether one signature is valid, then
> journal validity is not portable, and "is this journal well-formed" stops having a
> single answer. The argument for permitting it — that no real key is small-order —
> is probabilistic, and conformance is not. MUST-reject is chosen over MUST-accept
> because a small-order key cannot make a meaningful authorship claim: signatures
> under it verify for parties who do not hold it.

Signing is deterministic (RFC 8032), so a signature is a function of the private
key and the message with no randomness to record. Conformance vectors therefore
pin a seed rather than a nonce.

#### 8.6.5 What this does not guarantee

The envelope expresses a compare-and-swap; it does not by itself make application
atomic. Where compare and update are separate operations, two correctly signed
publications naming the same parent can both verify before one overwrites the
other. Historical **replay** is prevented — an old envelope fails the parent or
revision check — but concurrent same-parent publication is not. A store claiming
atomic signed transitions MUST enforce the comparison and the update in a single
atomic operation; an implementation that cannot MUST NOT claim it.

That prohibition is made OBSERVABLE by `applied_via` (§8.6.3), which gives the
claim somewhere to be made and somewhere to be read. A store recording
`transactional-cas` while applying the transition by any other means is
non-conformant in a way an auditor can detect from the journal alone; a store
that records nothing claims nothing, and absence MUST NOT be read as a claim of
weakness.

**`applied_via` is a self-declaration, not re-derivable evidence, and a
conformant surface MUST present it as one.** Unlike a guarantee or a termination
verdict, the mechanism is not a function of any bytes the artifact carries — it
is a statement about how a write happened, and it is unobservable after the
fact. What the chain adds is only that the store said this at write time and has
not since changed its story. It never establishes that the statement was true.
A surface reporting it therefore MUST keep it separate from re-derived evidence
and MUST NOT present it as verified.

**No signature ever covers it, on any entry.** §8.4 excludes `applied_via` from
the signed content because the store assigns it, so a surface MUST NOT describe
the member as attested, signed, or authenticated — not even on an entry whose
`sig` verifies. What a valid entry signature establishes is authorship of the
AUTHORED fields, and the mechanism is not among them. The journal chain DOES
cover the member, since the chain is computed over the whole entry; that is the
strongest available statement about it, it is strictly weaker than attestation,
and it holds only for a verifier that has actually checked the chain.

Distinct signing keys for spec and body are also not evidence of independent
authorship: one process holding both keys produces an identical record. Custody
separation is a separate, stronger claim and is not established by any mechanism in
this version. Whether distinct keys signed at all is itself derived, not recorded —
§8.6.6.

#### 8.6.6 Lineage evidence (derived)

A definition's metadata attributes its properties and its body to principals, and
carries each attribution forward across a repoint that leaves that part unchanged.
Those attributions are labels (§9): they name a principal and do not say whether a
key stood behind it — a bearer-authenticated write and a key-signed one can record
the same pair of distinct strings. Whether a key did is a DERIVED fact, re-derivable
from the journal and the immutable objects, and it is not stored. A kernel MAY omit
this derivation. A kernel or surface that REPORTS whether a lineage was key-signed
MUST derive it exactly as below, and MUST NOT persist the result as metadata: a
stored copy of what the journal determines is correct only until the journal grows.

**Lineages.** The PROPS lineage of a definition is its property list. The BODY
lineage is its body together with its constructor list. A component the
definition's kind does not carry is absent, and absent equals absent. The declared
type and the type-variable count belong to neither lineage. A transition CHANGES a
lineage when that component of the new object differs from the same component of
the object it replaced, compared structurally over the decoded `Def` (§1).

An object is PRESENT when it loads as §8.1 requires: its bytes hash to its name,
decode (§1), and re-validate (§2). An object that fails any of these is ABSENT for
this derivation, exactly as if its file did not exist.

The derivation reads the journal as recorded and does NOT itself verify it (§8,
§8.4, §8.6.4). An entry that would fail §8.6.4 is judged by the rule below like any
other, and comes out UNKNOWN. Whether the journal as a whole verifies is a separate
result, and a surface reporting it reports it separately.

It does not verify the journal, but it MUST read ALL of it. If any line of the
journal cannot be decoded as an entry, both lineages are UNKNOWN (a line does not
parse) and no replay is performed. Not verifying is not the same as tolerating a
gap: the replay walks POSITIONS, so a decoder that skipped an unreadable line
would renumber everything after it and could present a later entry as a first
transition — reaching KEY_SIGNED from a history it never saw. A positive verdict
must never rest on a record that was not read in full, and an incomplete journal
is the one case where absence of evidence is silently indistinguishable from
evidence.

**Replay.** If `N` is not bound, both lineages are UNKNOWN (the name is not bound)
and no replay is performed. Otherwise, to derive the evidence for name `N`,
currently bound to hash `H`:

1. Compute every entry's EFFECTIVE transition by the fold of §8.6.2 — derived from
   history, never read from a stored `name_transition`. Visit, in journal (line)
   order, only the entries for `N` whose effective transition is `applied`. Order
   and association are by POSITION, not by `seq`: this derivation does not verify
   the journal, so `seq` values are not assumed unique. Every other entry is
   skipped — whatever its kind or status, and including `unchanged` republications,
   refused, blocked and pending attempts, `prove` and `cross` records, and all
   entries for other names.
2. Track the replayed binding `B` (initially none) and revision `R` (initially 0).
   For each visited entry `E`, its PARENT is `B` and its PARENT REVISION is `R`;
   then set `B` to `E.hash` and increment `R`. For each `E`:
   - If `E` RECORDS a `prev` that differs from its parent, the history is
     INCONSISTENT. This includes a first visited entry that records a `prev`: the
     journal names a predecessor it never shows.
     `E` RECORDS a `prev` exactly when the field is present AND its value is not
     the empty string; an absent field and an empty one are the same state here,
     namely NO recorded predecessor, and neither makes a history inconsistent.
     Stated because the distinction is otherwise decidable two ways and they
     disagree on the outcome rather than on a detail: read the other way, a first
     entry carrying `prev: ""` would make every such lineage UNKNOWN
     (inconsistent) where this reading can reach KEY_SIGNED.
   - If `E` has no parent (a first publication) and its object is present, `E`
     establishes BOTH lineages. If its object is absent, both become unestablished.
   - Otherwise, if either `E`'s object or its parent's object is absent, both
     lineages become unestablished. If both are present, `E` establishes each
     lineage it changes; a lineage it does not change keeps its establishing entry.
3. After the replay, both lineages are UNKNOWN if `B` is not `H` (the history does
   not reach the current binding, including a name with no visited entry), and
   otherwise both are UNKNOWN if the history is INCONSISTENT. Otherwise each
   lineage is judged separately: an unestablished lineage is UNKNOWN (an object it
   depends on is missing), and an established one is judged by its establishing
   entry `E`, with `E`'s parent and parent revision from step 2.

**Judging an establishing entry.** The lineage is KEY_SIGNED by key `A` if and only
if all of the following hold. Otherwise it is UNKNOWN.

- `E` carries `envelope_b64`, `author_pubkey` and `author_sig`.
- The decoded octets parse as a publication envelope (§8.6.1).
- The envelope's author is `A`, and `A` equals `author_pubkey`.
- `author_sig` verifies under §8.6.4a over the decoded octets themselves, never
  over a re-encoding under a different format version (§8.6.1).
- The envelope's `name`, `artifact`, `parent` and `parent_rev` equal `N`, `E.hash`,
  `E`'s parent (`-` when there is none), and `E`'s parent revision.

The replayed parent and revision are used, not the entry's recorded `prev` or
`parent_rev`, so an envelope replayed onto a later transition (A → B → A) is not
evidence for it. Only the author's envelope counts. The §8.4 entry signature seals
the store's record, not authorship (§8.6), and MUST NOT make a lineage KEY_SIGNED.

**Outcomes.** There are exactly two, and an UNKNOWN carries exactly one of seven
reasons: a journal line does not parse, so the history may be incomplete; the name
is not bound; the history does not reach the binding; the history is inconsistent;
an object is missing; the establishing entry carries NONE of `envelope_b64`,
`author_pubkey` and `author_sig` (no author envelope); or it carries any of them and
the judging rule fails (the envelope does not verify for this transition). UNKNOWN MUST NOT be reported as "not key-signed" or "unsigned". An
entry with no envelope may predate envelopes while its principal was itself a key,
or be a bearer write; the journal does not say which, so no journal state
establishes the negative.

**The async gate.** A `put`-kind entry is judged by the same rule as any other
entry; there is no special case. Under §8.5 the author's statement accompanies the
`pending` entry, which applies no transition, and the binding is applied later by
the worker's `put`-kind entry, which carries no author envelope. So a lineage
established through the gate comes out UNKNOWN (no author envelope). Nothing in the
journal links the worker's entry to a particular pending statement, and the name
may have moved between the two, so a kernel MUST NOT borrow a pending entry's
envelope as evidence for the worker's transition.

**Stability.** An entry's effective transition depends only on the entries before
it, and objects are immutable. So an appended entry can change the outcome only by
being an applied transition of `N` that changes the binding. Entries for other
names, `unchanged` republications and `none` entries leave it identical.

*Informative — the reference `explain` ladder.* The reference kernel places spec and
body authorship on a ladder, as a projection (§9) of the attribution labels and this
derivation:

| rung | recorded state |
|---|---|
| `UNATTRIBUTED` | a spec or body principal is not recorded |
| `SAME_PRINCIPAL` | one principal for both, whatever signed |
| `DISTINCT_PRINCIPALS_CUSTODY_UNVERIFIED` | distinct principals; key possession UNKNOWN for at least one lineage, or a signature by a key other than that lineage's principal |
| `DISTINCT_KEYS_CUSTODY_UNVERIFIED` | distinct principals, each lineage KEY_SIGNED by the key its establishing entry records as its principal under this name — not by a label another name bound to the same object supplied |
| `SEPARATE_CUSTODY_ATTESTED` | defined and UNREACHABLE — no mechanism in this version establishes custody |

The top reachable rung still establishes only that two keys signed. It does not
establish that separate parties held them: one process holding both key files
produces the same record.

### 8.7 Namespace reservation (prefix authority)

Two questions about a name look alike and are not the same:

| question | answered by | established |
|---|---|---|
| who first bound `alice/foo`? | exact-name ownership | INFERRED from a publication |
| who may govern `alice/*`? | prefix authority | DECLARED by a signed act |

The first may be inferred, because binding a name IS the act. The second MUST NOT
be: publishing one child would otherwise capture a whole namespace its publisher
never reasoned about.

**RES-NEVER-INFERRED.** An implementation MUST NOT derive prefix authority from
any publication, however many names beneath the prefix a key has published.
Prefix authority arises ONLY from a reservation recorded under this section.

#### 8.7.0 The objects

This section reasons about five objects. Each is defined HERE, before any rule
uses it, because a rule that compares, orders, or replays an undefined object is
an algorithm without an alphabet.

**AUTHORITY.** The authority over a prefix is the PUBLIC KEY currently governing
it, or the sentinel `-` when no key does. It is a principal, not a record and not
a hash.

This follows the division the rest of this specification already makes: FACTS are
identified by hashes, CLAIMS AND AUTHORITY by principals. A reservation is an
authority act BY a principal, so the value a reservation compares against is the
principal it expects to find. Were it a hash, a further rule would immediately be
needed to say WHICH hash, since one authority may issue many reservations, and
that rule would carry no additional meaning.

**AUTHORITY REVISION.** The authority revision of a prefix is the VERSION OF ITS
AUTHORITY STATE: a non-negative integer, `0` for a prefix no key has ever held.

**RES-REV-SUCCESSOR.** An accepted reservation carrying `authority_rev = n`
advances the prefix's authority revision TO `n + 1`. It is stated as a
destination rather than as an increment deliberately: under the concurrency
§8.7.6 admits, two reservations may both be accepted carrying the same `n`, and
an increment rule would then demand `n + 2` while the derived state is `n + 1`.

The first draft said "advances by exactly one" and forbade accepting a
reservation that left the revision unchanged — which the tie case violates, since
the second acceptance moves nothing. A rule contradicted by a state the same
section admits is reachable is a defect regardless of which reading an
implementer takes.

The successor relation is not an implementation detail; it is what gives the
revision meaning. The pair `(authority, authority_rev)` is a compare-and-swap, and
if acceptance did not advance the revision the pair could not distinguish the state
before an accepted reservation from the state after it — which is the only thing it
exists to do.

An authority revision is unrelated to the `parent_rev` of any name beneath the
prefix (§8.6.1). They count different things about different objects.

**ORDER.** Where this section says FIRST, it means first in the registry's
SERIALIZATION OF ACCEPTED AUTHORITY TRANSITIONS — the order in which the registry
committed the acceptances, as recorded in the journal.

**RES-ORDER-RECORDED.** A verifier MUST read that serialization as THE ORDER OF
ENTRIES IN THE JOURNAL. The journal is the registry's record of what it committed
and in what sequence; it carries no separate member naming a commit order, so any
other reading would make this rule unimplementable by a third party holding only
the journal.

The distinction between the two is therefore about what a registry MAY DO, not
about what a verifier reads. A registry that replicates, shards, or runs its
journal transactionally MUST record entries in the order it committed them — the
constraint falls on the writer. A verifier never has to reconstruct a commit
order; it reads the recorded one.

The wording is deliberate. An earlier draft said the order "deliberately does NOT
mean physical position in a file" and stopped there, which defined the operative
term as the one thing no member carries: §8.2.1 has no commit-order member, so a
verifier could not implement the rule that makes §8.7.4 total. Pinning a choice
before it becomes observable is legitimate; defining it as unreadable is not.

**RES-FIRST-DEFINED.** Where two accepted reservations of the same prefix carry the
same authority revision — the concurrent state §8.7.6 admits is reachable — the
EARLIER one in that serialization governs. This makes §8.7.4's resolution total; a
"highest revision" rule alone is not an order, because it ties.

**EXACT-NAME OWNERSHIP.** The owner of an exact name is the principal named as
`author` in the signed publication envelope (§8.6.1) of the FIRST accepted
publication that bound that name, in the serialization defined above.

Three consequences the dependent rules need and could not otherwise obtain:

- It is the key named IN THE SIGNED STATEMENT, not the entry's recorded author
  field. §8.6.4 already requires those to agree for an applied transition, so
  where both exist they are the same key — but only one of them is signed, and a
  rule about ownership must rest on the signed one.
- It does NOT move on re-publication. A later publication by another key does not
  become the owner, or ownership would be a moving target and the rules depending
  on it would say nothing.
- A name whose first binding publication carried NO signed envelope has no
  cryptographic owner. An implementation MUST NOT synthesise one from an unsigned
  record; it may enforce an unsigned recorded principal, but MUST NOT report that
  as cryptographic ownership.

An ACCEPTED PUBLICATION, for the purposes of this definition, is an entry whose
signed statement parses as a publication envelope (§8.6.1), whose signature
verifies against the key that envelope names as `author`, and which the registry
recorded with the status `accepted`. The publication envelope has no `pubkey`
member, so the key verified against is the one the statement itself names.

**ACCEPTED.** Replay (RES-DERIVED) counts an entry as an accepted reservation if
and only if ALL of the following hold. Anything else is not a reservation for the
purposes of this section.

1. its signed statement parses as a reservation envelope under §8.7.2;
2. that statement's signature verifies (RES-SIGNED);
3. the registry recorded the entry with the status `accepted`.

**AUTH-VERSION-IS-SIGNED-DATA.** A statement's format version is part of the
signed octets, not ambient information supplied by the verifying implementation.
A verifier MUST dispatch from the version recorded in the parsed envelope,
reproduce that version's canonical encoding when checking the signature, and
recognise every statement kind it has ever accepted.

Re-encoding a historical statement under the current emitter INVALIDATES CORRECT
SIGNATURES rather than rejecting bad ones — the failure is silent in the
dangerous direction, since a verifier that cannot read a statement reports the
history as broken rather than reporting its own gap.

Two instances, both from one format bump: verification re-encoded `/1`
statements as `/2` before checking them, and the kind-dispatch matched only the
CURRENT version constant, so older statements stopped being recognised as that
kind at all.

Both were caught against the LIVE journal and neither against the committed
corpus, which held no statements of the affected kind. **A compatibility corpus
must contain the history it exists to protect**; fixtures that predate a feature
cannot defend it.

**AUTH-REFUSALS-ARE-PRESERVED.** An authority submission path MUST journal every
AUTHENTICATED signed attempt, including refusals, before returning the refusal.

The boundary is whether there is a trustworthy signed assertion to preserve:

- MALFORMED bytes, or a signature that does not verify, MAY be refused before
  journaling. They assert nothing, and recording them would let anyone write into
  the journal by submitting garbage.
- A statement relayed by someone other than its signer MAY be refused before
  journaling. It is somebody else's assertion being replayed, and recording it
  would let any observer of a valid envelope append at will.
- A STRUCTURALLY VALID statement with a VERIFIED signature, submitted by its
  signer, MUST be journaled with the refusal status and the reason, even when it
  is refused.

A refused entry MUST produce no authority transition and no revision change; the
API MAY return an error after the append.

This is the shape a blocked publication already has — the object is stored and the
attempt journaled while the name does not move — and the inconsistency was real:
an implementation refused authenticated delegations as API errors and discarded
them, so "someone tried to delegate to this key and was refused" did not survive.
That is precisely the record an incident review needs, and a discarding
implementation destroys it while looking correct, because authority is right and
only history is gone.

**AUTH-ACCEPTANCE-IS-THE-BOUNDARY.** Protocol effects derive ONLY from accepted
journal entries. A signed but unaccepted statement is EVIDENCE, NOT STATE.

Three things exist and are routinely conflated:

| | what it is | what it creates |
|---|---|---|
| a signed statement | "I intend to reserve / delegate / revoke" | evidence of intent |
| an accepted entry | a registry validated it against current authority and journaled it | history |
| replay of accepted entries | derivation over that history | authority |

Only the second creates history, and only the third creates authority. Holding a
correctly signed envelope confers nothing, however valid its signature: a verifier
MUST NOT grant authority on the strength of a statement no registry accepted, and
an implementation MUST NOT treat possession of a signed statement as equivalent to
its having taken effect.

This governs every authority mutation — reservation, delegation, revocation, and
any operation added later. It is stated here rather than per-operation because the
per-operation reading is the one that goes wrong: each rule looks obviously
correct in isolation while the boundary it shares with the others goes unstated.

The failure is observable. A validly signed delegation submitted to a registry
that refused it — for any real reason, an unknown operation, a stale revision, a
rejected submission — grants nothing, appears in no replay, and leaves the subject
unable to publish. The signature remains valid and remains evidence of what its
signer intended; it is not state.

**RES-ACCEPTED-CLOSED.** The status test is a WHITELIST. An entry whose status is
absent, empty, unrecognised, or any value other than `accepted` MUST NOT be
counted. An implementation that instead excludes a list of known rejection words
and counts the remainder FAILS OPEN: a status it has never seen would grant
authority, and the set of statuses a registry may record is not closed by this
specification.

#### 8.7.1 What a reservation means

A reservation establishes AUTHORITY OVER A PREFIX STRING in one registry. It is
not identity, affiliation, endorsement, or authorship.

**RES-NOT-ENDORSEMENT.** A reservation of `openai/*` establishes only that a key
won this registry's first-come rule for the octets `openai`. An implementation
MUST NOT present it as evidence of any relationship to an external organisation
of that name, and MUST NOT treat it as authenticating the holder.

This is a consequence of the model, not a caveat about it. Authorship remains
what the publication envelope (§8.6) says; identity remains the artifact hash
(§1). A reservation adds a governance fact and nothing else.

#### 8.7.2 The reservation envelope

The canonical signed octets, in this exact order and count:

```
oath-reserve/1
op=reserve
namespace=<prefix pattern>
authority=<64 hex | ->
authority_rev=<decimal>
pubkey=<64 hex>
```

Terminated by LF; no trailing blank line. `-` in `authority` is the explicit
sentinel for a prefix no key holds — distinct from an empty field, because "I
checked and it was unclaimed" and "nobody populated this" are different facts.

`pubkey` names the key making the claim and is INSIDE the signed octets. A
detached signature would establish that some key signed these bytes; only this
member makes the bytes say whose claim it is.

`authority` and `authority_rev` are the authority state the reservation replaces,
as defined in §8.7.0: a PRINCIPAL and a version, not a record and not a hash.
Together they form a compare-and-swap, so a reservation is a REVISION OF
AUTHORITY rather than a standalone assertion.

They are positionally analogous to `parent`/`parent_rev` in §8.6.1 and are NOT
the same kind of value: `parent` identifies a fact and is a hash, `authority`
identifies who governs and is a public key. Read as an analogy rather than as the
definition in §8.7.0, this member has no determinable domain — which is the
defect this paragraph now exists to prevent.

**RES-AUTHORITY-REV-DISTINCT.** `authority_rev` counts AUTHORITY transitions of
the prefix. It is unrelated to, and MUST NOT be conflated with, the `parent_rev`
of any name beneath that prefix. Publishing a thousand names under `alice/*`
leaves its authority revision unchanged.

`authority_rev` is an arbitrary-precision non-negative decimal in canonical form
(no leading zeros, no sign). A verifier MUST NOT impose a machine-word bound.

**RES-HEX-LOWERCASE.** `authority` and `pubkey` MUST be lowercase hexadecimal.
The reasoning §8.6.1 gives for the same rule applies with more force here: these
values are compared as bytes against derived state in RES-AUTHORITY-CURRENT and
identify principals during replay, so `ABAB…` and `abab…` would be two different
statements about one key.

**RES-AUTHORITY-CONSISTENT.** `authority = -` MUST be accompanied by
`authority_rev = 0`, and a non-sentinel `authority` MUST NOT be. An unheld prefix
at a non-zero revision, or a held one at revision zero, describes no state this
section can produce.

**RES-PARSE-STRICT.** A parser MUST reject any octet sequence that does not
re-encode to itself under this encoding — reordered members, absent or extra
members, non-canonical integers, or an unknown format line. Signatures cover
bytes; a decoder accepting variant spellings would let two byte strings verify as
one statement.

#### 8.7.3 Acceptance rules

A registry MUST refuse a reservation failing any of these.

**RES-SIGNED.** The signature MUST verify against `pubkey` over the canonical
octets, AND the authenticated principal MUST equal `pubkey`. Both halves are
required: the first proves the key signed the statement, the second proves the
submitter holds that key.

**RES-PATTERN.** `namespace` MUST be of the form `<segments>/*` with a non-empty
prefix and no other `*`. An exact name MUST be refused — exact-name ownership is
established by publication, and a second, stronger path to it would give one name
two answers. `*` MUST be refused: a claim to the whole registry is a takeover, not
a reservation, and no first-come rule may grant it.

**RES-AUTHORITY-CURRENT.** `authority` and `authority_rev` MUST equal the
registry's currently derived state for the prefix (`-` and `0` when unheld). This
is the replay defence: a reservation signed against a state the registry has
since left cannot be applied later.

It is deliberately NOT claimed as an ABA defence. An earlier draft asserted that
"a revision never repeats even if a prefix returns to a key that held it before",
and neither half holds in this version: no operation releases, transfers or
expires a prefix, so a prefix cannot return to anyone, and under §8.7.6's
concurrency two distinct accepted transitions can carry the same revision. A
rationale must not defend against an attack the version cannot express.

**RES-FIRST-COME.** A reservation MUST be refused when a prefix held by a
DIFFERENT key OVERLAPS it in either direction — that is, when either prefix is a
segment-wise ancestor of the other. `alice/*` and `alice/sub/*` are one claim
spelled two ways, not two independent claims.

#### Transfer (`oath-transfer/1`)

Two valid principals could agree on a change of authority and earlier versions
could not express it. The rule forbidding transfer existed to stop a HOSTILE
seizure and caught every CONSENSUAL handover with it; a design that refuses a
transaction all parties want is wrong independently of any adversary.

The statement is:

```
oath-transfer/1
op=transfer
namespace=<pattern>
from_authority=<hex>
to_authority=<hex>
authority_rev=<decimal>
attempt=<64 lowercase hex characters>
```

**XFER-SCOPE.** `namespace` MUST be a prefix pattern, the same form a reservation
takes. An exact name is not transferable: exact-name ownership is inferred from a
name's first binding, not held, so there is no authority record to move.
`from_authority` MUST differ from `to_authority` — a self-transfer changes nothing
while advancing both revisions and clearing every delegation, which would be a way
to revoke wholesale without going through the delegation path.

**XFER-SIGNED-BOTH.** A transfer carries TWO signatures over the SAME canonical
octets: one by `from_authority`, one by `to_authority`. A verifier MUST check
both. A separate acknowledgement MUST NOT be accepted in place of the second
signature — a detached document can be replayed against a different transfer, and
one statement with two signatures cannot.

Neither signature is part of the signed octets; both are carried beside them. A
verifier MUST match each signature against the key it is claimed for
(`from_authority`, `to_authority`) rather than by position, so the order in which
an implementation transmits or stores them carries no meaning.

**XFER-RECIPIENT-CONSENTS.** Custody carries obligations: a reservation counts
against the recipient's cap and confers duties over everything beneath the prefix.
A namespace MUST NOT be pushed onto a key that did not countersign.

**XFER-HOLDER-CURRENT.** The signer named by `from_authority` MUST be the current
holder.

**XFER-AUTHORITY-CURRENT.** `authority_rev` MUST equal the prefix's current
authority revision; a transfer signed against any other value MUST be refused.

**XFER-RESERVATION-LIMIT.** A transfer that would take the recipient past a
registry's reservation cap MUST be refused at ADMISSION. Otherwise transfer is a
way around the cap.

A namespace held by transfer counts toward the recipient's cap exactly as a
reserved one does, and stops counting toward the sender's — the cap counts what a
key HOLDS, not how it came to hold it.

REPLAY MUST NOT RE-VALIDATE THE CAP. The cap is registry-local configuration and
its value MAY differ between registries; re-checking it during derivation would
make a journal replay to a different holder depending on the verifier's
configuration. Derivation trusts the recorded acceptance, which is what
AUTH-ACCEPTANCE-IS-THE-BOUNDARY already requires. The consequence is stated rather
than hidden: a third party cannot verify from the journal alone that a registry
applied its own cap correctly.

**XFER-NO-CAPTURE.** A transfer moves the PREFIX. Exact-name ownership beneath it
is unchanged, and retained names MUST be reported. Acquiring ground must never be
a way of acquiring other parties' names.

**XFER-ADVANCES-AUTHORITY-REV.** An accepted transfer advances the authority
revision by exactly one. A REFUSED transfer MUST NOT advance it.

**XFER-AUTHORSHIP-UNCHANGED.** Transfer changes who CONTROLS a prefix and never
who WROTE anything. Journal authorship is untouched, as it is by revocation.

**XFER-CLEARS-DELEGATIONS.** An accepted transfer revokes every delegation under
the prefix, and advances the delegation revision by EXACTLY ONE — unconditionally,
including when the prefix had no delegations, and regardless of how many it had.
Advancing per cleared delegation, or not advancing when the set was empty, would
put two conformant implementations at different delegation revisions after the
same transfer, so the next grant would be accepted by one and refused by the other
under DEL-CAS. The grants were made by the OLD
holder; carrying them across would give the recipient publishers it never
authorised — authority by inheritance, which is what reservation exists to
prevent. The revision advance is what stops a grant envelope written before the
handover from being replayed after it.

**XFER-ATTEMPT-ONE-SHOT.** A validly signed transfer attempt is SINGLE-USE. Once
the registry preserves it — as accepted OR as refused — those signed bytes can
never produce a later authority transition. A replay of a consumed attempt MUST be
refused, and MUST NOT itself be journaled: the original is already recorded, and
preserving every replay would let anyone holding the bytes grow the journal
without bound.

Consumption is keyed on `attempt`, not on the whole statement. Keying on the
octets would let a party alter one field and resubmit under the same consent,
which is the resurrection this closes. Only the two parties can consume their own
nonce, since an entry is journaled only when both signatures verify.

**XFER-FRESH-CONSENT.** A later attempt at the same transfer requires a DISTINCT
`attempt`, covered by both signatures. The nonce is required because Ed25519 is
deterministic: without a fresh signed field, two parties re-signing the same
logical transfer would produce byte-identical octets and signatures, so consuming
the bytes would make a legitimate retry impossible forever.

Together these give a refusal the meaning it appeared to have when it was
recorded — *that transaction did not happen* — rather than *it may happen
automatically once its blocking condition disappears*. A transfer refused because
the recipient was at their cap does not become effective a month later when the
cap frees; both parties must sign again.

The guarantee is deliberately narrow, and MUST NOT be described as revocable
consent. It closes resurrection AFTER a submission. It does not let a recipient
withdraw a countersignature the holder has never submitted — that would require a
separate signed cancellation, or an expiry model, and this version has neither.

**XFER-REFUSALS-ARE-PRESERVED.** Once both signatures verify and the caller is a
party, a refusal is a statement real principals made: it is journaled and confers
nothing. When EITHER signature fails to verify, the statement is not authenticated
and MUST NOT be journaled — a half-signed document attests to nothing, and
preserving it would let anyone write into the journal by pairing a real signature
with a forged one. A transfer submitted by anyone other than the two parties MUST be
refused, and such a relay is not preserved.

The net effect of an accepted transfer:

```
holder             A → B
authority_rev      n → n+1
delegates          cleared
delegation_rev     advances
exact-name owners  unchanged
authorship         unchanged
```

Transfer is NOT recovery. It requires the current holder's signature, so a lost
key cannot be transferred and this version offers no mechanism that survives key
loss.

**RES-RESERVATION-LIMIT.** A registry MAY cap how many namespaces one principal
holds; the reference registry caps it at five. Only ACCEPTED reservations count
toward the cap — a refused statement confers nothing and so consumes nothing.

The cap is a mistake guard rather than a squatting defence: keys are free, so a
determined party generates more of them. Namespaces nest, so a held prefix covers
everything beneath it and additional top-level claims are rarely necessary.

**RES-NO-CAPTURE.** Names already published beneath the prefix whose exact-name
owner is another key MUST be RETAINED by that owner. The reservation MUST NOT be
refused on their account, and MUST NOT transfer them.

RES-NO-CAPTURE is the rule most likely to be implemented backwards, so its
reasoning is normative context rather than commentary. Refusing a reservation
because some name beneath it is already owned makes every namespace DENIABLE:
anyone could publish one name into `alice/*` and permanently block Alice from
reserving it. Retention has no such vector, preserves the historical fact instead
of seizing it, and is simply most-specific-wins (§8.7.4) applied consistently — an
exact name is more specific than a prefix, so its owner keeps it. A registry
SHOULD report the retained names to the reserver at reservation time.

**RES-PROSPECTIVE.** A reservation MUST NOT alter the authorship, ownership, or
transition of any entry recorded before it. Authority changes what MAY happen
next; it never rewrites what happened.

#### 8.7.3a What authority DOES

The rules above say how authority is established. This says what it is FOR, and
without it a conformant registry could accept every reservation, resolve every
name, and let authority govern nothing.

**RES-GOVERNS-BINDING.** Where a reservation governs a name (§8.7.4), a registry
MUST refuse to bind that name to an artifact on behalf of any principal other
than the prefix's current holder.

**RES-EXACT-OWNER-PREVAILS.** Where the name additionally has an exact-name owner
(§8.7.0) who is not the prefix holder, that owner MAY continue to bind it and the
prefix holder MAY NOT. This is RES-NO-CAPTURE at binding time: the reservation
promised not to seize the name, and a promise kept only at reservation time and
broken at every subsequent publication is not kept.

**RES-GOVERNS-INDEPENDENT-OF-CONFIGURATION.** This refusal MUST NOT depend on any
operator configuration. A reservation is an authority record in the journal, and
a registry that enforced it only when separately configured to would leave a
publisher's namespace unprotected on exactly the registries where no operator has
acted on their behalf — which is the case the operation exists for.

Nothing here grants the holder authority OUTSIDE the prefix, and nothing changes
what §8.7.1 says a reservation means: refusing a binding is an access decision by
one registry, not a statement about who anyone is.

#### 8.7.7 Delegation

A holder MAY grant another key permission to bind names under their prefix,
WITHOUT granting authority over it. The grant and its withdrawal are signed acts
recorded in the journal.

This exists so that automating publication does not require handing over the
namespace. Since this version has no transfer, release or expiry, a key that
holds a prefix holds it permanently — so a deployment that gave its automation
the holder's key would be choosing between never automating and accepting a risk
it could never undo. Delegation makes that choice unnecessary.

**DEL-PERMISSION-NOT-AUTHORITY.** A delegate MAY bind names under the prefix. A
delegate MUST NOT reserve any prefix, MUST NOT delegate onward, and MUST NOT
revoke. Only the holder may grant or withdraw, and authority never moves.

**DEL-SCOPE.** A grant MAY narrow the permission it conveys to a SCOPE smaller
than the whole prefix. A scope is either an exact name or a sub-prefix `p/*`, and
MUST lie strictly under the granting namespace: segment-matched by
RES-SEGMENT-MATCH, and NOT equal to the namespace itself — a grant OF the whole
prefix is an unscoped grant, not a scope equal to it. A grant carrying no scope
conveys the whole prefix, exactly as before this version.

A scoped delegate MAY bind a name only when the scope COVERS it. An exact-name
scope covers only that one name; a sub-prefix scope `p/*` covers exactly the names
RES-SEGMENT-MATCH admits under `p`. A name outside the scope is refused as though
the key were not a delegate at all. The holder is unaffected by any grant's scope,
and an unscoped delegate continues to cover every name under the prefix.

A scope narrows PERMISSION, never AUTHORITY (DEL-PERMISSION-NOT-AUTHORITY is
undiminished): a scoped delegate still may not reserve, delegate onward, or
revoke, and the names it binds are recovered by the holder on revocation
(DEL-REVOCATION-RECOVERS) whatever the scope was.

**DEL-SCOPE-ONE-PER-SUBJECT.** A prefix carries at most one scope per subject. A
later accepted grant to the same subject REPLACES the earlier scope rather than
adding to it; re-granting at the SAME scope changes nothing and is refused under
DEL-ACCEPTANCE, while re-granting at a DIFFERENT scope is a deliberate re-scoping,
is accepted, and advances the delegation revision. A revocation removes the
subject's grant whatever its scope.

**DEL-GRANTOR-IS-HOLDER.** A delegation is counted only if its `authority` equals
its `pubkey` AND that key is the prefix's holder as derived from the entries
preceding it. A key that briefly held a prefix MUST NOT leave behind delegations
that outlive its authority.

**DEL-NO-SELF.** A grant whose subject equals its grantor MUST be refused. It
conveys nothing, and it would create a record whose revocation would appear to
remove the holder's own rights.

**DEL-REV-DISTINCT.** A prefix carries a DELEGATION REVISION versioning its
delegated-permission state, separate from the authority revision versioning who
HOLDS it. Every accepted grant or revocation advances it by exactly one; a
REFUSED statement MUST NOT advance it.

**DEL-CAS.** A grant or revocation MUST state the delegation revision it
replaces, and MUST be refused when that value does not equal the registry's
derived state.

Without it, revocation is not durable: a grant signed BEFORE a revocation stays
submittable AFTER it, because nothing in the envelope records which permission
state it was written against — so resubmitting the original bytes silently
re-activates a revoked delegate. That was demonstrated, not theorised, and the
realistic replayer is not an attacker but a retry loop or a redeploy holding an
old envelope.

The two revisions MUST NOT be merged into one. They version different states, and
sharing a counter would make every delegation event invalidate any pending
statement signed against the prefix's authority.

**DEL-REVOCABLE.** A withdrawal takes effect from the point it is recorded.

**DEL-REVOCATION-RECOVERS.** After withdrawal, the former delegate MUST NOT be
able to bind or repoint any name it published under the prefix. Those names are
governed by the holder again.

This is the rule that makes "revocable" mean anything, and it does not follow
from DEL-REVOCABLE alone. Exact-name ownership is established by first
publication, so a delegate acquires ownership of everything it binds — and
RES-EXACT-OWNER-PREVAILS would then protect that ownership FROM THE HOLDER. A
revoked key would keep every name it had published and could go on repointing
them, so revocation would stop new names and recover nothing.

The resolution is that RES-NO-CAPTURE's retention is scoped to names that PREDATE
the reservation, which is what it was always for: a reservation must not seize a
name somebody already held. A name bound under the prefix afterwards belongs to
the namespace, whoever signed the publication.

AUTHORSHIP IS UNAFFECTED. The journal continues to record which key signed each
publication, and revocation does not and must not alter that. What returns to the
holder is CONTROL of the name, not credit for the work.

A compromised delegate can therefore publish until it is revoked, can do nothing
to prevent the revocation, and retains nothing afterwards but the historical fact
that it signed.

**DEL-ACCEPTANCE.** A registry MUST validate a submitted delegation before
journaling it: the signature verifies, the authenticated caller is the signer, the
signer holds the prefix NOW, and `(authority, authority_rev)` match the derived
state. A grant that would change nothing (re-granting a current delegate) and a
withdrawal of a key that is not a delegate MUST both be refused rather than
recorded — a revocation that appears to succeed against a key that was never
granted tells an operator they removed access they never gave, which is the wrong
thing to believe during an incident.

Replay remains the verifier and MUST NOT rely on this having happened: it ignores
any grant it cannot justify from the journal alone. The duplication is deliberate.
A registry that only checked at submission would be trusting its own past
acceptance; a verifier that only checked at replay could not explain a refusal.

**DEL-DERIVED.** The current delegate set MUST be derived by replaying the
journal, never read from a stored table. A stored permission table could be
edited to un-revoke a key; a replayed one cannot, because the withdrawal remains
in the history.

The envelope carries `op` (`delegate` or `revoke`), `namespace`, `subject`, and
the same `(authority, authority_rev)` compare-and-swap a reservation carries — a
grant signed against an authority state the prefix has since left is a grant its
signer would not make today. Three versions exist, distinguished by their first
line. The canonical signed octets, in this exact order and count, terminated by
LF with no trailing blank line and no space around `=`:

```
oath-delegate/2
op=<delegate | revoke>
namespace=<prefix pattern>
subject=<64 lowercase hex>
authority=<64 hex | ->
authority_rev=<decimal>
delegation_rev=<decimal>
pubkey=<64 hex>
```

```
oath-delegate/3
op=delegate
namespace=<prefix pattern>
subject=<64 lowercase hex>
scope=<exact name | sub-prefix pattern>
authority=<64 hex | ->
authority_rev=<decimal>
delegation_rev=<decimal>
pubkey=<64 hex>
```

`/3` differs from `/2` in exactly one line: a `scope` line immediately after
`subject`, carrying the DEL-SCOPE pattern. The two are otherwise byte-identical in
field order and count. `/3` is GRANT-ONLY: its `op` MUST be `delegate`. A
revocation removes the subject's grant whatever its scope (DEL-SCOPE-ONE-PER-SUBJECT),
so a scoped `revoke` would attest to a per-scope withdrawal this version does not
have — a `revoke` is therefore always a `/2` (or `/1`), never a `/3`, and a `/3`
envelope whose `op` is `revoke` MUST be refused. Version selection is not free: a
grant MUST be written as `/3` when and only when it is scoped — a `/3` envelope
MUST carry a non-empty `scope`, and a whole-prefix grant MUST be a `/2` (never a
`/3` whose scope equals the namespace). So a whole-prefix grant's wire form is
unchanged by this version.

`oath-delegate/1` is the original and carries no `delegation_rev`: its octets are
the `/2` layout without that line. It reads as delegation state 0 — acceptable
only as a prefix's FIRST delegation, and stale forever after (DEL-CAS). A `/1`
grant conveys the whole prefix; there is no scoped `/1`. Existing `/1` and `/2`
records replay identically under this version.

#### 8.7.4 Authority replay and resolution

**RES-DERIVED.** Authority state MUST be derived by replaying the journal,
counting exactly the entries §8.7.0 defines as ACCEPTED. An
implementation MUST NOT maintain a mutable ownership table as the authority: a
stored summary can drift from the history it summarises, and the journal is what
a third party actually holds. The current holder of a prefix is the `pubkey` of
the accepted reservation with the highest authority revision for that exact
prefix string, and where revisions tie, the earlier one in the serialization
(RES-FIRST-DEFINED). Highest-revision alone is not an order.

**RES-MOST-SPECIFIC.** Where several reservations cover a name, the one with the
LONGEST prefix governs. Where a reservation and an exact-name owner both apply,
the EXACT NAME governs (this is RES-NO-CAPTURE at resolution time).

**RES-SEGMENT-MATCH.** A prefix `p/*` covers a name `n` if and only if `n` begins
with `p` followed by the separator `/`. Matching is by SEGMENT, never by
substring: `alice/*` covers `alice/foo` and `alice/sub/foo`, and does NOT cover
`alice2/x` or the bare name `alice`. A namespace and a definition sharing leading
characters are different things.

#### 8.7.5 Protocol roots

A small fixed set of first segments is not reservable. This version defines:

```
key
sys
```

These are INTRINSIC to the protocol: their meaning is assigned by the kernel and
no publisher governs them. A namespace that is merely important to the protocol —
including one holding a standard library — is NOT intrinsic; it has a governing
party and therefore MUST remain reservable, or the protocol could never represent
who governs it.

**RES-PROTOCOL-ROOT.** A reservation whose FIRST SEGMENT equals a protocol root
MUST be refused. Compared on the first segment only: `oathkeeper/*` and `keys/*`
are ordinary first-come prefixes.

**RES-ROOT-CONSTRAINS-RESERVATION-ONLY.** A protocol root constrains RESERVATION
and nothing else. A name such as `key/foo` that exists, or is later published,
retains its exact-name ownership and its history unchanged; an implementation
MUST NOT refuse, seize, or reinterpret it merely because its prefix cannot be
reserved. Unreservable is not forbidden.

**RES-ROOTS-NOT-CONFIGURABLE.** The protocol-root set MUST be fixed by the
implementation. It MUST NOT be operator-configurable, since an editable reserved
list reintroduces the allocation power reservation exists to remove.

#### 8.7.6 Known limits

These are properties of this version, not defects to be worked around.

- **Squatting is permitted, deliberately.** Human-readable prefixes are
  first-come. Holding a string confers no ability to impersonate anyone
  (RES-NOT-ENDORSEMENT): every artifact is signed, every publication attributable,
  every authority chain public. The alternative — allocating attractive names by
  some other mechanism — would be registry configuration outside the protocol, and
  would reintroduce the operator this section removes.
- **Transfer is a distinct operation.** A reservation naming a prefix another key
  holds MUST still be refused rather than treated as a transfer. Changing hands is
  `oath-transfer/1`, below, and requires both parties' signatures.
  DELEGATION exists (§8.7.7) and is a different act: it grants permission to
  publish without granting authority.
- **First reservation is not atomic** where compare and append are separate
  operations, exactly as §8.6.5 describes for publication. Two first reservations
  of the same prefix can both verify. A registry claiming atomic first-come MUST
  enforce the check and the append in one atomic operation.
- **Authority is per-registry.** A reservation is a fact about one journal.
  Nothing in this version relates reservations across registries.
- **A protocol root is not a protected root.** Because it cannot be reserved, a
  name beneath one is governed only by whatever exact-name ownership the registry
  has enabled — whereas an ordinary prefix can be defended by a reservation with
  no operator configuration at all. "Unreservable" therefore means LESS
  registry-enforced protection, not more. This is acceptable only because protocol
  roots exist to hold kernel-defined names; an implementation MUST NOT rely on
  protocol-root status to protect a published name.

## 9. The hashed/metadata boundary

Hashed (identity): the `Def` — structure, types, bodies, properties.
Everything else is metadata, mutable without changing identity: all names
(definition, type-variable, constructor, property, parameter), guarantee
level and history, termination/confinement verdicts, spec strength, proven
property indices, author, the name→hash index, and the journal.

A `Def` stores only POSITIONS: a count of type variables and `var` indices into
them, `lam` binders and de Bruijn indices, constructor and property indices. The
naming vocabularies in metadata are unhashed labels for those positions. Some of
them are used by surface tools — constructor names resolve constructor terms
and patterns during elaboration (§1.4), and property names identify properties
in reports and commands — but PARAMETER and TYPE-VARIABLE names play no part in
a formed `Def`'s internal references: once elaborated, every such reference is
an index. Those two vocabularies are therefore not required to be distinct or
to avoid spellings that another resolution rule takes first (§1.4). A parameter
or type-variable vocabulary that renders two positions alike is not an
ambiguous object, since the object never contained the names.

**Projections are non-normative.** The human renderings a kernel produces from
an object and its metadata — `get`, `context`/`explain` spec projections, and
the like — are for reading. They MAY be lossy, and they are NOT source: a kernel
need not make them re-elaborate at all, let alone to the same hash, and nothing
in this specification promises that pasting one back into a file reproduces the
object. A projection may therefore read ambiguously, as when a vocabulary
repeats a name or spells a type variable `Int`; that is a property of the
rendering, not of the definition. A MACHINE consumer that needs the definition
MUST use the canonical object bytes (§1) and verify that they hash to the
expected identity, never a projection.

## 10. Conformance

A candidate kernel conforms if, against a reference store:

1. It computes byte-identical hashes for every definition in the store
   (equivalently: re-elaborating `examples/*.oath` reproduces every hash).
2. Given the same definition hash, it reproduces every property outcome
   (§4.1 — `passed`, `falsified` or `indeterminate`), pass count, and
   counterexample or no-verdict reason byte-for-byte.
3. Its gate accepts and rejects exactly the same definitions.
4. Termination and confinement verdicts match.
5. Proof outcomes match, given the same solver version (proof *methods* —
   direct vs induction binder — should match but MAY differ where multiple
   proofs exist).
6. **It produces byte-identical JOURNAL bytes**: for every entry, the canonical
   encoding of §8.2.1, the entry digest of §8.2.2, and the `chain` of §8
   recomputed from the preceding bytes. The chain must be RECOMPUTED rather than
   read back — a kernel that echoes the stored value has demonstrated that it can
   copy, which is not the claim.

   This point is separable from the other five and was added last, because the
   corpus that witnesses it had to be built. A store's real journal exercises
   member order and the ordinary chain path, and in the reference store exercises
   NOTHING ELSE in §8.2.1: measured there, 1972 entries contain no control
   character, no non-ASCII byte, no U+2028/9 and no pre-chain prefix. A conforming
   suite therefore needs a corpus constructed to reach the escaping rules, the
   characters that MUST NOT be escaped, and the legacy-anchor path, or agreement
   on it means only that two kernels agree about the easy cases.

The `examples/` corpus plus the journal of a reference store constitutes
the initial conformance suite. Cross-kernel agreement on all six points is
the intended CI gate for any second implementation.

The conformance suite SHOULD be materialized as fixtures, not only prose:

```
fixtures/
  canonical/*.bin           raw canonical O1 Def bytes
  hashes.txt                name/hash table from elaborating examples
  gate/*.oath               accepted and rejected examples
  verify/*.txt              property verdicts and counterexamples
  analyses/*.json           termination, confinement, mutation scores
  prove/*.smt2              emitted obligations or obligation hashes
  prove/outcomes.json       solver version, outcome, method, detail;
                            per-property author hints (#67)
  journal/vectors.jsonl     a journal built to REACH §8.2.1's escaping rules and
                            §8's legacy anchor: C0 controls, the short escapes,
                            U+2028/9, the characters that must stay literal, every
                            member populated, and a pre-chain prefix
  journal/digests.txt       the reference kernel's seq/entry-digest/recomputed-chain
                            for that corpus, pinned so a harness compares against a
                            committed answer rather than recomputing both sides
  api/*.txt                 stable CLI/MCP text outputs
```

**Hints in the fixture channel (normative, #67).** Author hints are store
METADATA, not source: a kernel that reads only `.oath` text cannot know them, so
a hinted goal's script would be irreproducible from source alone. `prove/
outcomes.json` therefore carries them, per property, alongside the recorded
proof outcome — it is already the channel by which recorded proof state reaches
an independent kernel, and a hint is proof state in the same sense. Each entry
names its target as `{"def": <definition hash>, "prop": <index>}`; targets are
HASHES, never names, so they resolve identically in any kernel (each computes
hashes itself). A kernel reproducing `prove/scripts.txt` MUST apply the hints
given for a property when assembling that property's lemma set, and MUST NOT
apply them to any other property. The field is absent when a property has no
hints, so a hint-free corpus produces byte-identical fixtures to one from a
kernel predating the feature.

### 10.0a Fixture filenames

A fixture derived from a definition NAME is stored under an ENCODED filename. The
encoding is applied to EACH CHARACTER of the name in turn, and the results
concatenated:

| character | output |
|---|---|
| `_` | `__` |
| an ASCII uppercase letter, `A`–`Z` | `_` followed by that letter's ASCII lowercase form |
| anything else | unchanged |

`Map` becomes `_map`, `map` stays `map`, `_map` becomes `__map`, and `KV`
becomes `_k_v` — the per-character rule applied twice.

**CONF-FIXTURE-FILENAME.** Implementations MUST use this encoding for every
fixture named after a definition — `canonical/`, `analyses/`, `verify/`. It does
NOT apply to fixtures named after anything else: §1.5's golden encoding cases are
case names, not definition names, and encoding them would rename `bool_bytes.bin`
to `bool__bytes.bin`.

The encoding is an INJECTION, not a bijection. Distinct names always produce
distinct filenames, so nothing collides — but the image is a proper subset of all
strings, so DECODING IS PARTIAL. `Map`, `_1` and `m_` are not in the image and
have no pre-image. A decoder MUST reject them rather than guess:

- read left to right; a character other than `_` is itself;
- `__` is `_`;
- `_` followed by an ASCII lowercase letter is that letter's uppercase form;
- `_` followed by anything else, or by nothing, is NOT a valid encoded filename.

> Earlier text asserted "the encoding is a bijection, so a name is recoverable
> from its filename". That is false, and load-bearing: recoverability is real but
> partial, and a decoder written to the claim would have no rule for input outside
> the image. Found by an independent implementation, which checked the property
> rather than accepting the assertion.

**KNOWN LIMITATION — the rule does not fully achieve its purpose.** Only ASCII
`A`–`Z` are escaped, so names differing only by NON-ASCII case still collide on a
case-insensitive filesystem: `Élan` and `élan` both encode to themselves, and one
silently overwrites the other. This is the `map`/`Map` defect the encoding was
introduced to fix, surviving for names outside ASCII.

Extending the escape to full Unicode is not a drop-in repair — Unicode case
mapping is not injective (U+212A KELVIN SIGN and `K` both lower-case to `k`) and
is not one-to-one in length (U+0130 maps to two code points), so the encoding
would stop being an injection at all. The current corpus is entirely ASCII, which
is why the gap is latent rather than active. It is stated here rather than left
for the next reader to rediscover.

**CONF-COVERAGE-FROM-CORPUS.** A conformance check over a fixture family MUST
derive its work list from the CORPUS — the set of names bound in the store,
enumerated in `hashes.txt` — and never from the fixture directory.

Where a family emits a fixture for every definition (`canonical/`, `analyses/`),
the check MUST require one per definition. Where a family is SPARSE by
construction, it MUST instead require presence AGREEMENT: a fixture exists if and
only if the definition emits one. `verify/` is sparse — a data declaration or a
property-free function produces no verdict text, so the corpus of 187 yields 168
verify fixtures, and demanding one per definition would require 19 files that
must not exist.

Directory enumeration defines coverage as "whatever files exist", so a missing
fixture is not compared, not counted, and cannot fail. The check reported "186
canonical/*.bin byte-identical" — true, and useless, because the number described
the test rather than the thing tested.

**CONF-FILENAME-EXACT.** A check comparing fixture filenames MUST match names
EXACTLY, against a directory listing. It MUST NOT rely on filesystem lookup
(`test -f`, `open`), because on a case-insensitive filesystem a lookup for
`_Map.bin` succeeds when only `_map.bin` exists — and a byte comparison then
compares a file with itself and passes.

> This made CONF-FIXTURE-FILENAME unfalsifiable on macOS, the platform it was
> written for. Measured: an implementation emitting `_X` instead of `_x` produced
> 0 failures under lookup-based checking and 15 under exact-name matching. A rule
> that cannot fail on the developer's own machine is not being tested there.

### 10.1 Signed-publication vectors

`fixtures/envelope/vectors.jsonl` is the conformance surface for §8.6, and the
independent kernel DOES read it — through `oathrs/tests/envelope_vectors.rs`,
which CI runs on pushes to `main` and on pull requests, and NOT through
`oathrs/conformance.sh`. The distinction is worth stating only because that
script is otherwise what "the conformance gate" means here, and §8.6 is not among
the families it consumes.

WHAT THAT TEST COVERS IS NOT RESTATED HERE, deliberately. Four successive
attempts to write it down were each wrong in a new way — the CI trigger, the
`analyses` family, whether the vectors are the whole of it — because every one
restated a fact the test file and the workflow already determine, which is the
duplicated-authority defect this specification warns about elsewhere. Read
`oathrs/tests/envelope_vectors.rs` and `.github/workflows/conformance.yml`. What
this section owns, and what follows, is the OBLIGATION and the measured gaps in
the VECTORS — never a record of what some harness ran. It is JSONL,
and every octet string is carried as canonical base64 (§8.6.3) — deliberately, so
reading the fixtures requires no knowledge of any implementation's string-literal
syntax. A fixture format that presumes the reference language is not a cross-kernel
fixture.

Four record kinds, each keyed by `kind`:

- `canonical` — a structured `envelope` and the `octets_b64` it MUST encode to.
  These octets are what a signature is computed over, so one differing byte makes
  every signature that implementation produces unverifiable elsewhere. The failure
  is silent: the signature stays correct and stops verifying.
- `reject` — `octets_b64` (or `envelope_b64`) a conformant implementation MUST
  refuse, with the reason.
- `signature` — the whole path: `envelope`, `octets_b64`, `envelope_b64` as stored,
  `author_pubkey`, `author_sig`, `journal_line_b64`, and the expected `verdict`.
  Tamper records carry `tampered_field` and MUST fail verification; a signed field
  that still verifies after tampering is not bound by the signature.

Keys are derived from `seed_b64`. Signing is deterministic (§8.6.4a), so a
signature is a function of seed and octets.

Coverage is stated here because a vector suite that silently under-covers reads as
conformance it has not established. Round two of the blind-implementation exercise
passed every vector while three defects survived in the prose, and the three rules
§8 had most recently added were exactly the three nothing exercised — prose written
in response to an audit is the most likely to lack a fixture, because nothing has
ever run against it.

> **This paragraph previously overstated coverage on four of its five clauses.** An
> independent implementation measured the suite by disabling each normative rule in
> turn and re-running it: **15 of 17 rules could be deleted with the suite still
> passing.** A conformance claim is a claim like any other, and this one was not
> derived — it was asserted from having written the vectors. The corrected statement
> follows, and the method is the one this project already uses on specifications:
> mutate the thing under test and see whether anything notices.

Witnessed, and measured to be so: §8.6.1's encoding and its rejection rules;
§8.6.3's base64 dialect including non-canonical spellings; §8.2.1's member order;
§8.6.4a's canonical-`S` rule and its small-order rule (the latter only since a vector
carrying an actual universal forgery replaced one that any rule-less verifier passed).

NOT witnessed, and each is a real gap rather than an oversight:

- **§8.6.2's revision arithmetic, entirely.** The vectors carry revision *values*, not
  arithmetic. The transition table, the three-valued member, the FOLD, the KIND
  restriction, the A→A no-op and ABA are all unexercised.
- **Three of §8.6.4's five clauses.** Clause 1 needs an entry with a PARTIAL field set;
  clause 3 is only distinguishable from clause 4 when a signature is valid under
  `author_pubkey` while the envelope names someone else; clause 5 needs an entry
  disagreeing with its envelope, and the file contains exactly one journal line — the
  honest one.
- **§8.4's signed content.** Still unwitnessed: no vector carries an entry whose
  signed content is checked independently of the envelope.
  §8.2.1's escaping, §8.2.2's entry digest and §8's chain were listed here too, on
  the grounds that no journal fixture family existed anywhere in the tree. THAT IS
  NO LONGER TRUE: `fixtures/journal/` exists and pins entries, their digests and a
  chain. Whether and where those pins are exercised is the harness's to state, not
  this section's. How the bullet went stale is the reason for the warning above —
  a hand-maintained record of coverage drifts in BOTH directions, understating it
  here while the paragraph above overstated it, and neither announces itself.
- **The reachable majority of §8.6.1's value-character rule.** LF is unreachable from
  the parse side, but CR, DEL and NUL are not: `name=a\rb` is seven well-formed lines
  whose value contains a forbidden character.
- **Cofactorless versus cofactored verification, and small-order `R`.** §8.6.4a names
  only `A`, and no vector distinguishes the two equations.

Also witnessed, via a fourth record kind: §8.6.4's three store-side MUSTs. A `store`
record carries a `state` (what the store currently believes about the name) and a
`request` (the signed octets, the signature, the authenticated principal, and the
artifact hash the store recomputed from submitted content), with the expected
`verdict`. Expressing these needs state-plus-request rather than a single record,
which is why they were unwitnessed until now — and half of §8.6's normative weight is
store-side, so a kernel could previously pass every vector without implementing any of
it.

Currently NOT witnessed: the LF-in-a-value rule of §8.6.1, which is unreachable from
the parse side by construction (an injected LF presents as a line-count error), so it
is an encoder obligation a fixture cannot express; and full §8.6.4a small-order
coverage beyond the identity point, which needs curve arithmetic.

## 11. Campaign identity (normative, #74)

A mutation score is evidence, and evidence is only trustworthy when the
computation that produced it has a REPRODUCIBLE IDENTITY. A bare killed/total
answers "how many" and never "out of which mutants, under which policy" — so the
score is attached to the digest of a CAMPAIGN DESCRIPTION, and a consumer decides
whether the score is current by comparing digests rather than by reasoning about
version strings and dates.

This section specifies **only the identity**: the description, its encoding, and
the digest. It does NOT specify the mutation engine, the worker, scheduling, or
storage — those are registry concerns and may differ between implementations. The
obligation on a kernel is a pure function:

    campaignEncode : CampaignDescription → bytes
    campaignHash   : CampaignDescription → Hash

Both are obligations: §11.2 and §11.4 pin the ENCODING, not merely the digest, so
a kernel must expose the bytes to be checkable.

A kernel need not run mutation testing. It must be able to reproduce the identity
of the computation being CLAIMED, which is what lets an auditor reconstruct a
description and verify the digest instead of trusting the registry's assertion
that some hex string is the right one. Specifying it is what stops "independently
auditable evidence, except for the function that decides which evidence counts".

### 11.1 The description

Every field is included because it can change the outcome:

| field | why it is identity-bearing |
|---|---|
| `artifact` | a score is about ONE object (its content hash) |
| `kernel` | evaluation semantics decide whether a mutant is caught |
| `engine` | the mutant generator revision; a new mutation kind is a different campaign |
| `cases` | a survivor at 60 cases may be a kill at 600 — the budget is part of the claim |
| `fuel` | evaluation budget per case |
| `waiver-policy` | how waivers affect the score |
| `waivers` | the waived-mutant SET. Waivers count toward the score, so adding one changes the number WITHOUT changing the code — the drift this digest exists to expose |

### 11.2 Canonical encoding (BYTE-significant)

A domain separator line, then one `key=value` line per field in exactly this
order, each terminated by a single LF (`0x0A`). No spaces around `=`, no trailing
blank line, UTF-8 throughout:

```
oath-campaign/1
artifact=<64 lowercase hex>
kernel=<kernel version string>
engine=<engine id>
cases=<decimal>
fuel=<decimal>
waiver-policy=<policy id>
waivers=<hex,hex,...>
```

**The encoding is CANONICAL BY DEFINITION**: it emits exactly one byte
representation for every semantically identical description. Normalization
therefore belongs here and nowhere else, and the digest is simply
`SHA-256(campaignEncode(d))` — hash the bytes, interpret nothing. Splitting the
job (encoder serializes a sequence, hasher reinterprets it as a set) would leave
a conforming implementation free to hash the encoded bytes directly and get a
different answer while believing it followed this section.

`waivers` is a genuine SET — **order and multiplicity are both non-semantic**.
Waivers are keyed by mutant hash and a mutant can be waived once, so a repeat
carries no information. The encoder therefore MUST, in this order: collapse
duplicates, then sort ASCENDING as byte strings, then join with `,`. Duplicates
COLLAPSE rather than being rejected — a description naming the same waiver twice
is meaningless, not invalid.

When there are none the value is EMPTY and the line is still present (`waivers=`
followed by LF): omitting the line would make "no waivers" and "field absent" the
same bytes.

**Terminology is load-bearing here.** A field may be sorted and deduplicated ONLY
where order and multiplicity carry no meaning. An ordered execution phase, a
precedence rule, or any staged mutation sequence is a SEQUENCE and MUST NOT be
normalized this way — doing so would erase meaning rather than canonicalize it.
`waivers` is the only set-valued field in this description.

**Field values MUST NOT contain LF (`0x0A`) or CR (`0x0D`).** A producer given
such a value MUST reject the description rather than encode it. This is a
DECODABILITY requirement and NOT a collision-resistance one; the distinction is
worth keeping exact rather than overstating a cryptographic risk. No LF-based
digest collision exists: the encoder always writes exactly these seven keys in
this order, so an embedded LF ADDS a line rather than replacing a field and the
byte streams differ.

Unique decodability is required for a different reason — **an independent auditor
must be able to verify that the committed bytes correspond to the claimed
structured description.** Auditing means parsing the bytes back into fields and
re-encoding them; a stream that parses more than one way cannot be reconstructed
with confidence, so the commitment stops being checkable by anyone who did not
produce it. That is the property this rule protects.

DECODING: split each line at the FIRST `=`; everything after it is the value,
verbatim. A value may therefore contain `=` safely, and a vector pins this. (An
earlier draft justified line framing by pointing at `=` — true, irrelevant, and
the wrong character. `=` is harmless under first-match splitting; LF was the
hazard.)

`artifact` and the `waivers` members are **opaque, case-SENSITIVE byte strings
written in a restricted textual alphabet — they are NOT hexadecimal numbers whose
case is presentation trivia.** This deliberately overrides the usual convention
that hex case is insignificant, and it overrides it here even though these values
are called hashes elsewhere in this document.

Consequences, stated so no implementation "helpfully" repairs them:
- `abab…` ≠ `ABAB…`. They are DIFFERENT descriptions denoting different
  campaigns, not one description with two spellings — which is what keeps
  canonicality literal, since no hidden decoding or folding exists to disagree
  about.
- An implementation MUST NOT case-fold, normalize, or hex-decode these values at
  ANY point — not while encoding, and not after parsing. Deduplication compares
  these same literal bytes, before any decoding.
- Producers MUST emit lowercase. A description carrying uppercase is well-formed
  and simply denotes something else.

Integers are rendered as SHORTEST BARE DECIMAL: no sign, no leading zeros, no
padding, no separators. `0` encodes as `0`.

The digest is `SHA-256` over those bytes, rendered lowercase hex.

Changing this encoding changes every campaign identity, which is a fork of what
"current evidence" means and must be treated as such — not as a refactor.

### 11.3 Freshness

Given a recorded campaign digest and a description reconstructed from the
CURRENT engine, kernel, configuration and waiver set for the same artifact:

- digests equal → **MEASURED**: the score was produced under the campaign now in
  force.
- digests differ → **STALE**: authentic evidence, for a reproducible campaign
  other than the one currently recognised. STALE does NOT mean false, corrupted
  or expired, and a kernel MUST NOT present a stale score as current.
- no recorded score → **UNMEASURED**: no campaign exists. This is distinct from a
  score of zero, and MUST NOT be reported as one.

Timestamps and signatures are deliberately absent from the description. They
record WHEN and BY WHOM a result was captured, not WHAT was measured, and they
belong in the journal (§8) — which is already append-only and signed. Admitting
them here would make the identity non-reproducible and break byte-for-byte
agreement between kernels for a property nothing needs.

### 11.4 Fixtures

`fixtures/campaign/vectors.txt` pins description → digest pairs. A kernel
reproduces every digest without consulting another implementation. Three vector
classes carry the canonicality claim:

1. **Order-independence** — a two-waiver description in both recording orders
   MUST produce identical encoding and digest.
2. **Duplicate collapse** — a description naming one waiver twice MUST produce
   the SAME digest as naming it once.
3. **Member sensitivity** — changing one set member MUST change both encoding and
   digest.

Plus: the empty-waiver line; a description differing only in case budget (a
survivor at 60 cases may be a kill at 600, so the budget is part of the claim);
UPPERCASE hex (a different description, since nothing folds case); single-digit
and zero integers (pinning shortest bare decimal); a THREE-member set given out
of order (a two-member vector cannot distinguish a sort from a swap); and a value
containing `=` (harmless under first-match splitting — pinned rather than argued
about).

The file's own format: each block is the canonical encoding followed by a
`digest=<hex>` line, blocks separated by a blank line. The `digest=` line is not
part of the encoding — it is distinguishable because §11.2's key set is closed.

No second implementation is trusted until it passes the fixtures without
consulting the Go source.

## 12. License evaluation (normative)

A publication may ASSERT licensing terms in its signed envelope (§8.6.1,
`license`). This section defines what a registry may DERIVE from those
assertions across a dependency closure, and how such a derivation is
identified.

The two are different claims and MUST NOT be reported as one. An assertion is
signed, historical and the publisher's. An evaluation is computed, will be
recomputed differently as the model changes, and is the registry's.

**This section does not define legal meaning.** SPDX supplies identifiers, not
semantics; the mapping from an identifier to the grants below is a MODEL, is
versioned, and is fallible. An evaluation reproduces what a particular model
concluded from particular signed assertions — nothing more. It is not advice,
and it MUST NOT be reported as a proof (§7): compatibility over a finite lattice
is decided by evaluation, not proved over unbounded inputs.

Each normative rule below carries a STABLE IDENTIFIER. Identifiers exist so a
conformance report can say which obligation a vector witnesses, and so a reader
can tell a specification defect from a missing fixture — without them, "the
vectors constrain something the prose does not" and "the prose states something
no vector witnesses" are indistinguishable.

### 12.1 Three-valued grants

An evaluation reports, per dimension, one of `YES`, `NO`, `UNSTATED`.

`UNSTATED` is not a synonym for `NO`. It means the model has no basis to answer,
and the distinction is what stops an absence becoming a permission.

The dimensions are of two KINDS, and the kind determines how values combine:

- **permissions** — `commercial`, `redistribute`, `modify`, `patent_grant`.
  "May I?"
- **obligations** — `share_alike`. "Must I?"

### 12.2 Combination

For a composition — an artifact together with its transitive dependency closure
— each dimension is folded across every member's asserted terms.

**LICENSE-PERMISSION-NO / LICENSE-PERMISSION-UNKNOWN.** Permissions combine
conservatively toward denial:

| inputs contain | result |
|---|---|
| any `NO` | `NO` |
| otherwise, any `UNSTATED` | `UNSTATED` |
| otherwise | `YES` |

**LICENSE-OBLIGATION-YES / LICENSE-OBLIGATION-UNKNOWN.** Obligations combine
conservatively toward the obligation:

| inputs contain | result |
|---|---|
| any `YES` | `YES` |
| otherwise, any `UNSTATED` | `UNSTATED` |
| otherwise | `NO` |

The two orders are OPPOSITE and a conformant implementation MUST NOT use one
operator for both. A prohibition anywhere defeats a permission; a reciprocal
requirement anywhere binds the whole composition. Folding an obligation with the
permission rule reports "no reciprocal obligation" about terms nobody has read.

`UNSTATED` is CONTAGIOUS in both directions. Ignorance can establish neither a
permission nor the absence of an obligation, so one unknown input makes the
composition unknown however many others were definite.

Equivalently, over the total order `NO < UNSTATED < YES`, permissions fold as
MINIMUM and obligations as MAXIMUM. Contagion is then not a separate rule but a
consequence of `UNSTATED` sitting between the two definite values. An
implementation MAY use either formulation; they agree on every input.

**LICENSE-FOLD-NONEMPTY.** The fold is NEVER applied to an empty input set. A
composition always contains at least the artifact itself, so an implementation
that reaches an empty fold has mis-assembled the closure, and MUST yield
`UNSTATED` in every dimension rather than the operator's identity element.

> This matters because the identity for permissions is `YES` — the tables above,
> read literally over zero inputs, fall through both rows and grant everything.
> A false `YES` produced by reading the specification CORRECTLY is a
> specification defect, not an implementation defect, and it is exactly the
> permissive direction the note below demands be checked. Found by a blind
> implementation working from this section alone.

> The asymmetry that matters: a false `UNSTATED` is inconvenient, a false `YES`
> is harmful. An implementation MUST be checked in the permissive direction —
> for each dimension, mutating the combiner toward permissiveness must be
> detectable. A suite that catches false denials while missing false permissions
> is pointed the wrong way for this domain.

### 12.3 Model lookup

An asserted expression resolves to a set of grants, or to none.

**LICENSE-LOOKUP-UNKNOWN.** An implementation MUST yield all-`UNSTATED`, never a
grant. The tests are applied IN THIS ORDER, and the order is normative:

1. the expression is absent, or is the explicit no-assertion sentinel `-`;
2. the expression is COMPOUND — containing ` OR `, ` AND `, or ` WITH `;
3. the identifier is not in the model.

**LICENSE-LOOKUP-PRECEDENCE.** The compound test precedes the model lookup.
Since a model MAY contain any set of identifiers, one containing a compound key
would otherwise let a lookup-first implementation RESOLVE a compound expression,
which `LICENSE-LOOKUP-COMPOUND` forbids. Unordered, the two rules contradict each
other on an input the specification permits to exist.

**LICENSE-LOOKUP-EXACT.** The identifier is matched by EXACT OCTET EQUALITY. An
implementation MUST NOT case-fold, trim whitespace, strip punctuation, or
otherwise normalise the expression before lookup. An unmatched identifier is
already safe — it yields `UNSTATED` — so normalisation buys nothing and risks
everything: it converts a value the publisher did not write into a grant.

> This was the largest unconstrained surface in this section. With matching
> undefined, `mit`, `MIT ` and `(MIT)` each yield `UNSTATED` from one conformant
> registry and a FULL COMMERCIAL GRANT from another that helpfully normalises,
> with both passing every vector. §12.2's fold was checked hard in the permissive
> direction while the lookup one layer down was not checked at all — and the fold
> cannot protect against a wrong answer handed to it.

**LICENSE-LOOKUP-COMPOUND.** Compound expressions MUST NOT be resolved by the
registry. `MIT OR Apache-2.0`
requires choosing a disjunct, which is a decision with legal consequence and
belongs to the consumer.

A model MAY contain any set of identifiers. A missing entry is safe: it yields
`UNSTATED`. A wrong entry is not, because it yields a confident falsehood.

**LICENSE-ASSERTED-BY-PUBLICATION.** A licence is asserted by a PUBLICATION, not
by a name transition. Every ACCEPTED publication of a name carries its author's
asserted terms, whether or not the name moved — an entry whose transition is
`unchanged` asserts terms exactly as one whose transition is `applied` does. Only
an entry that published nothing (`none`) asserts nothing.

Scoping the assertion to `applied` discards the terms on a re-publication of
identical content, which is precisely how RELICENSING works: the code does not
change, the terms do. It would also make dual licensing unexpressible, since a
second publication of the same artifact under different terms would be silently
ignored rather than recorded.

> Found by the first real signed publication to a registry, after the fixture
> family reported 22/22 obligations witnessed. No vector could have caught it:
> vectors supply assertions directly to the evaluator and never travel through a
> name transition, so the entire coupling between publication and transition was
> outside what the witness family could express. A conformance suite cannot
> witness an interaction its fixtures do not model.

**LICENSE-MODEL-SCHEMA.** The published model is a JSON object with exactly
these members:

| member | type | meaning |
|---|---|---|
| `model` | string | the model version bound as `model=` by §12.4 |
| `note` | string | informational; carries no normative weight |
| `licenses` | object | identifier → row |

A ROW is a JSON object with exactly the five dimension members of §12.1 —
`commercial`, `redistribute`, `modify`, `patent_grant`, `share_alike` — each
whose value is exactly one of the strings `YES`, `NO`, `UNSTATED`.

An implementation MUST treat as `UNSTATED`, for that dimension:

- a row member that is absent;
- a value outside `{YES, NO, UNSTATED}`, including one differing only in case.

Both are safe by the argument §12.3 already makes — a missing entry yields
`UNSTATED`, a wrong entry yields a confident falsehood — and BOTH readings had to
be stated, because the permissive alternatives are the natural ones. Defaulting
an absent `share_alike` to `NO` reports "no reciprocal obligation" about a row
that never said so, and case-folding `"yes"` to `YES` grants terms nobody wrote.

The model MUST NOT carry an `engine` member. The engine is the evaluator and the
model is the lattice it consults (§12.3, LICENSE-ENGINE-DEFINED); carrying one
inside the model's bytes made `engine=` and `model-digest=` non-independent
components of the same identity.

> None of this was specified. A blind implementation could read the supplied
> file but could not know its shape was fixed, what an out-of-vocabulary value
> meant, or which member was the version — so a schema change would silently
> break every independent implementation while every gate stayed green.

**LICENSE-MODEL-PUBLISHED.** The model is NOT part of this specification, and
this section deliberately does not fix its contents: a lattice mapping
identifiers to grants is a policy artifact with legal consequence, it is
expected to be corrected and superseded, and §12.4 already makes each version
distinguishable. Freezing it here would make every correction a specification
fork.

It MUST NEVERTHELESS BE PUBLISHED. Conformance is always relative to a NAMED
model, and the model this corpus is scored against is supplied as a fixture at
`fixtures/license/model.json`, carrying the same version string the digest
binds. An implementation reproduces verdicts by reading that file, not by
inferring the table from the vectors.

> Before this was stated, §12.3 described a mechanism whose inputs appeared
> nowhere: a reader with the prose and no fixtures could not derive a single
> verdict, and an independent implementation reverse-engineered rows from the
> vectors instead. That silently promotes the fixtures to normative text —
> whereupon a row no vector exercises is unconstrained, and any values at all
> for it pass the suite. The model must be an input the specification POINTS AT,
> not one it implies.

### 12.4 Evaluation identity

An evaluation MUST record the ENGINE, the MODEL version, the POLICY, and a
DIGEST over the assertions consumed. Without them a verdict is a claim whose
method can change invisibly: alter the lattice and every historical result
silently means something else. This is the requirement of §11 applied one layer
out.

The digest is SHA-256, lowercase hex, over a canonical encoding: the domain
separator `oath-license-eval/1` and one LF-terminated line each, in this order:

```
oath-license-eval/1
engine=<engine>
model=<model version>
model-digest=<64 lowercase hex>
policy=<policy>
subject=<64 lowercase hex>
input-artifact=<64 lowercase hex>       (one TRIPLE per closure member)
input-publication=<64 lowercase hex>
input-license=<asserted expression>
```

All lines are UTF-8, with no space around `=` and no trailing blank line.

**LICENSE-IDENTITY-MODEL-CONTENT.** `model-digest` is SHA-256 over the published
model's exact bytes (§12.3), and a verifier MUST RECOMPUTE it from the model it
consulted rather than accepting the field as given.

Without recomputation the field is an assertion, and the attack it exists to stop
survives intact: a registry can serve lattice `M` publicly, evaluate against `M'`
with one `NO` flipped to `YES`, and publish `model-digest = SHA-256(M)`. Every
identity then verifies against bytes nobody used. Binding the version STRING alone is not sufficient
and MUST NOT be relied on: a version string is an assertion by whoever edits the
lattice, so a table can be changed while the string stays fixed, and every
historical digest then still verifies while meaning the opposite of what it
meant. That is verbatim the harm this section opens by naming — "alter the
lattice and every historical result silently means something else" — so the rule
was stated and the encoding permitted precisely it.

> §11.2 hashes the waiver SET rather than a waiver-set version, for exactly this
> reason. §12.4 claimed to be §11 applied one layer out and then bound a name
> where §11.2 binds content. A blind implementation demonstrated the swap: flip
> one `NO` to `YES` in the lattice, leave `spdx-lattice/1` untouched, and every
> published evaluation identity still checks out.

> **A licence evaluation is a verdict about exact artifacts under exact
> publication terms. Names are discovery paths and MUST NOT contribute to
> evaluation identity.**

**LICENSE-IDENTITY-SUBJECT.** `subject` is the artifact hash the evaluation is
ABOUT — the artifact §12.2's composition is formed around. It is bound in
addition to the closure, never in place of it.

Without it an evaluation identity names a method and a set of members but never
what it is an evaluation OF, and two consequences follow that the identity is
supposed to prevent. Evaluating `A` over closure `{A, B}` and evaluating `B` over
closure `{B, A}` — two entry points into one component, or a dependency cycle —
produce the SAME digest, so a verdict cannot be attributed to a subject. And
every mis-assembled closure collapses: with no members there is nothing to
distinguish them, so "we failed to assemble `app`" and "we failed to assemble
`payments`" are one published evaluation. `LICENSE-FOLD-NONEMPTY` fixes the
VERDICT for an empty closure and says nothing about its identity.

> §12.2 defines a composition as "an artifact TOGETHER WITH its transitive
> dependency closure". The distinguished artifact was in the definition from the
> start and absent from the encoding — a rule and its encoding disagreeing again,
> which is the defect class §12.4's notes already record twice.

**LICENSE-IDENTITY-ARTIFACT.** An input triple identifies its member by ARTIFACT
HASH, never by name. Names are PROVENANCE — they record how the closure was
located and MUST be reported alongside an evaluation — but they are not part of
its identity.

§9 states that names are mutable without changing identity, so binding them here
would make an evaluation change when nothing about the evaluated software did:
rename `app` to `service`, leave every artifact and every asserted expression
untouched, and the identity would move. That is the same defect as making
artifact identity depend on a repository path. It is also inconsistent with the
rest of this specification — §11.2 binds `artifact=<64 hex>`, and every verdict
the kernel records is a hash-keyed fact — so the name-bound form was the outlier
rather than the pattern.

The two claims are different and both are wanted:

| claim | answers | bound by |
|---|---|---|
| the EVALUATION | these exact artifacts, under this exact model and policy, produced this verdict | §12.4 |
| the PUBLICATION | this name pointed at this artifact when the evaluation was requested | §8.2, §8.6 |

**LICENSE-IDENTITY-PUBLICATION.** Each triple ALSO binds the PUBLICATION
IDENTITY — the entry digest of §8.2.2 — of the publication whose assertion was
consumed. The artifact hash identifies the code being evaluated; the publication
identity identifies WHOSE grant is being relied on.

Both are required, and neither substitutes for the other. Licensing is a
publication claim rather than a property of the code (§8.6.1), so the same
artifact hash can legitimately carry different assertions under different
publications — and, just as importantly, the SAME expression asserted by two
different principals is two different grants over the same bytes. Binding the
artifact and the expression alone would collapse those into one identity, which
is the same class of error as binding the name: an identity that fails to
distinguish claims that differ in who made them.

The three components answer three separate questions, and an evaluation needs
all three to be reproducible:

| component | answers |
|---|---|
| `input-artifact` | which code was evaluated |
| `input-publication` | whose grant was consumed |
| `input-license` | what terms that grant asserted |

**LICENSE-PUBLICATION-SENTINEL.** A closure member whose publication identity
cannot be determined MUST encode `input-publication=-`, the same no-assertion
sentinel §8.6.1 uses. It MUST NOT be omitted, and MUST NOT be given a
substituted value.

Omitting the line would collapse the triple into a pair and let an
unidentifiable member borrow an identifiable one's encoding, which is the same
collision LICENSE-INPUT-COMPLETE forbids one paragraph down. Substituting some
other value — a name, a placeholder string, the artifact hash again — is worse:
the digest would then attest to a publication identity that does not exist.

> The reference kernel emitted a literal `unpublished` here, a magic value
> appearing nowhere in this document. Two published vectors were consequently
> IRREPRODUCIBLE from the normative text: an independent implementation searched
> more than 160,000 candidate encodings for them and correctly refused to tune
> its implementation to match. An undocumented sentinel in the reference is
> indistinguishable, to a blind reader, from a specification that cannot be
> implemented.

**LICENSE-IDENTITY-UNAMBIGUOUS.** Each component of a triple occupies its own
LINE, and every value MUST exclude LF, CR, any octet below `0x20` or equal to
`0x7F`, and the code points U+2028 (LINE SEPARATOR) and U+2029 (PARAGRAPH
SEPARATOR). A producer given such a value MUST REJECT the evaluation rather than
encode it.

> §11.2 and §8.6.1 both state the rejection obligation explicitly; §12.4 stated
> only the exclusion, so the obligation was carried by a FIXTURE rather than by
> the prose — a vector asserting a rule the specification does not contain, which
> is the exact inversion §13 exists to detect, occurring inside the section §13
> is about.

> U+2028/U+2029 are not control octets, so an exclusion phrased only in terms of
> `0x20`/`0x7F` admits them — and a Unicode-aware line splitter (ECMAScript's
> `split(/\r?\n|\u2028|\u2029/)`, ICU, several text pipelines) then reads a
> ONE-member evaluation as a multi-member composition carrying a grant nobody
> published. §8.2.1 escapes both by name for precisely this hazard; §12.4 again
> inherited a rule's letter without its purpose. Both rules are load-bearing, and neither is decorative:

- a single `input=<member>=<expression>` line has no sound split, because a value
  may itself contain `=` — so `"a=b"` with `"MIT"` and `"a"` with `"b=MIT"`
  encode to identical bytes;
- without the character rule an expression containing an LF injects a line, so
  ONE assertion can reproduce the digest of a DIFFERENT composition — a forgery
  surface in the one value whose purpose is to make a change of method visible.

Both collisions were demonstrated against the previous encoding, and both
violated LICENSE-IDENTITY-INPUT below: the rule was already stated and the
encoding did not satisfy it. §8.6.1 had established the same character
discipline for the same reason; §12.4 inherited none of it. A rule and the
encoding that must implement it are separate obligations, and stating the
rule does not discharge the encoding.

**LICENSE-ENGINE-DEFINED.** `engine` names the EVALUATOR that produced the
verdict — the implementation of §12 itself, versioned independently of the model
it consults. The engine of this specification is `oath-license/1`. An
implementation that changes how §12's rules are applied MUST advance this
identifier rather than reuse it.

`engine` is NOT a property of the model, even where a published model file
happens to carry one for convenience: the model is the lattice, the engine is
what consults it, and conflating them makes the two components of the digest
non-independent.

> This identifier had no definition, no vocabulary and no stated source — the
> identical defect the paragraph below records for `policy`, one line further up
> and left unfixed when `policy` was repaired. Fixing one instance of a defect
> class and not looking for its siblings is how the class survives.

**LICENSE-POLICY-DEFINED.** `policy` names the rule by which the input set was
SELECTED from the store. Exactly one value is defined by this specification:

| policy | meaning |
|---|---|
| `composition` | the artifact together with its exact transitive dependency closure (§12.2) |

An implementation MUST NOT invent a policy value, and MUST treat an evaluation
carrying an unrecognised policy as one it cannot reproduce, rather than
evaluating it under `composition` and reporting agreement.

Concretely, on an unrecognised policy an implementation MUST:

- ENCODE the policy verbatim and produce the digest normally — the identity
  records what was claimed, and an evaluation nobody can reproduce still has to
  be nameable in order to be reported as unreproducible;
- WITHHOLD the verdict, yielding all-`UNSTATED`, rather than folding under
  `composition`.

> The rule previously said what an implementation must NOT do and never what to
> emit, so refusing outright and encoding-then-withholding were both conformant —
> and they disagree on the digest, which is where identity lives. A blind
> implementation chose the first, left three vectors failing rather than tune to
> them, and reported the gap. Naming a prohibition is not the same as defining
> the behaviour.

> Before this table existed, `policy` was a REQUIRED component of a normative
> identity with no vocabulary, no default, no semantics and no stated source —
> derivable only by reading it out of a fixture. It was the single hole that made
> "implementable from the prose alone" false: without the vectors an
> implementation could not produce any digest at all. A field that selects the
> input set also silently changes the verdict, so leaving it open was not a
> documentation gap but an unbounded one.

**LICENSE-INPUT-COMPLETE.** EVERY member of the selected closure contributes
exactly one input TRIPLE, INCLUDING a member that asserts nothing — which
contributes its no-assertion sentinel `-`. Members are never skipped, never
deduplicated, and a member appearing twice in the closure contributes twice.

> Skipping non-asserting members is the reading that collides. Under it
> `{a:MIT, b:(none)}` and `{a:MIT}` encode identically while their verdicts
> differ — all-`UNSTATED` against a commercial grant — so one evaluation identity
> would cover two compositions that disagree. Demonstrated, and both readings
> passed every vector.

**LICENSE-ORDER-INDEPENDENT.** Input TRIPLES are sorted before hashing by
artifact hash, then publication identity, then asserted expression, comparing by
OCTET value so ordering never depends on locale, language, or a Unicode
collation. Artifact hash alone is not a total order — the same artifact may
appear in a closure under several publications — so the full triple is what
determines the order. The same assertions evaluated in
a different order are the SAME evaluation, and MUST produce the same digest —
otherwise fixture or traversal order would make one evaluation appear to be two.

**LICENSE-IDENTITY-INPUT.** Changing the engine, the model version, the model
digest, the policy, or any consumed artifact hash, publication identity or
asserted expression MUST change the digest. Changing a NAME MUST NOT.

> This rule previously named "any consumed name" and omitted the model digest,
> the artifact hash and the publication identity — so it simultaneously
> CONTRADICTED LICENSE-IDENTITY-ARTIFACT above and under-described the encoding
> below it. A rule that enumerates the digest's components must be re-checked
> against the encoding whenever either moves; nothing else notices.

**LICENSE-CLOSURE-EXCLUSIVE.** ONLY assertions belonging to the artifact and its
exact transitive dependency closure are consumed. An artifact outside the closure
MUST NOT affect either the verdict or the digest — otherwise an unrelated
publication elsewhere in the registry could change what a composition is reported
to permit.

**LICENSE-MODEL-VERSIONED.** Changing the model MUST produce evaluations
distinguishable from earlier ones rather than reinterpreting them. A historical
verdict remains a statement about the model that produced it.

### 12.5 What an evaluation does not establish

- It is not a legal opinion, and MUST be presented as derived.
- It does not verify that an asserted expression is valid SPDX. The publication
  layer is the notary for what the author signed, not an authority on licence
  syntax; validating there would drift publication into policy enforcement.
- It does not resolve compound expressions on a consumer's behalf.
- `UNSTATED` is not permission. A consumer may adopt "treat `UNSTATED` as deny"
  or "require explicit grants"; a registry MUST NOT choose that for them.

## 13. Independent implementability (normative, measurement)

Conformance asks: does this implementation agree with the vectors? This section
asks a different question, about the SPECIFICATION rather than about any
implementation:

> Could an independent implementer build this honestly from the published
> surface alone, without hidden knowledge?

The two are not the same question, and passing the first tells you almost
nothing about the second. Two implementations can agree perfectly with each
other and with every vector while both disagree with the document — or while the
document alone determines neither of them. A specification that requires its
reader to infer rules from fixtures has ALREADY FAILED, however green the suite
is, because the next implementer is not guaranteed to infer the same rules.

### 13.1 The measurement

**IMPL-MEASURED-BY-CONSTRUCTION.** Independent implementability is measured by
an INDEPENDENT IMPLEMENTATION ATTEMPT and by nothing else. It cannot be measured
by review, by checklist, by counting rule identifiers, or by an author's
judgement that the text reads completely. The property is precisely that
somebody who does not already know the answers can reconstruct them, and only
somebody who does not already know the answers can test it.

**IMPL-SCORE-IS-NOT-EVIDENCE.** A passing vector score is NOT evidence of
independent implementability, and MUST NOT be reported as though it were. An
implementer who resolves an ambiguity by trying a reading and keeping whichever
one passes has demonstrated that the FIXTURES are sufficient — which was never
in question — while saying nothing about the prose. This inverts the usual
reading of a green suite, deliberately.

**IMPL-OBSERVATION-LABELLED.** A recorded fact that is neither asserted by a
participant nor derivable from history is an OBSERVATION — known only to the
actor that performed the event. It MUST be preserved, because nobody else can
recreate it, and it MUST be presented as an observation rather than as an
assertion or a derived fact.

An observation is authoritative about the observer and about nothing else. A
journal's acceptance timestamp is not "the publication time"; it is the time that
registry claims it accepted the publication. No verifier can check it — a
registry can backdate an entry and nothing in the record contradicts it — so a
reader MUST NOT be invited to treat it as checked. The checkable ordering
evidence is `seq` and `chain`.

Labelling is the whole obligation. An unlabelled observation is read as an
assertion by the next person, which silently converts an unverifiable claim into
apparent evidence.

**IMPL-EQUIVALENCE-PINNED.** Wherever this specification depends on two things
being "the same" — two signatures, two encodings of one value, two byte sequences
naming one publication — the EQUIVALENCE RELATION MUST be stated explicitly,
versioned, and applied consistently. An implementation MUST NOT leave it to a
library's default or to what is conventional.

Such a choice is CONVENTIONAL: there is no mathematically correct answer to "when
are two signatures the same signature", and reasonable systems differ. That is
precisely why it must be pinned rather than reasoned about. An unstated
equivalence is the defect that makes two correct implementations disagree
permanently, each certain the other is wrong, with no fixture able to arbitrate
because both satisfy every stated rule.

> §8.6.4a is the model: it selects the cofactorless equation, requires canonical
> `S`, requires canonical point encodings, and rejects small-order keys — then
> says in its own words that this version pins them, and explains why a MAY was
> untenable. That is what every equivalence decision in this document should look
> like. Where one is still open, it is open BECAUSE the convention has not been
> chosen, not because the question is unclear.

> **Three questions for any normative identity.** The rules below are stated
> separately because each is independently checkable, but they are one review
> discipline and apply to anything that hashes a semantic object — publication
> identity, campaign identity, evaluation identity, and whatever comes next:
>
> - **SOURCE** — does every byte contributing to this identity have a normative
>   source? (IMPL-NORMATIVE-SOURCE)
> - **SUBJECT** — what is this identity a name FOR? (IMPL-IDENTITY-SUBJECT)
> - **SURFACE** — is every normative input it depends on explicitly declared?
>   (IMPL-SURFACE-DECLARED, §13.1a)
> - **SESSION** — does the implementer's environment contribute knowledge the
>   surface does not? (IMPL-ISOLATED-SESSION, below)
>
> Each was learned from a defect that field-level review did not catch, and each
> is now enforced mechanically rather than by recollection.

**IMPL-REPRODUCIBLE-INSTRUMENT.** Every artifact an implementability claim
depends on — the exported surface, the tool that produced it, and the record that
verifies it — MUST be reproducible from the historical commit that produced it. A
claim whose surface can only be rebuilt from current sources is not bound to
anything.

This is measurement identity, not harness sophistication. A digest is a
measurement, and a measurement is meaningless without its instrument; an
instrument that has since been repaired cannot reproduce what it measured before.
The failure is self-inflicted and recurring in a specific way: ACTING ON A
ROUND'S FINDINGS IS WHAT BREAKS THE ROUND'S OWN EVIDENCE. A round finds the
harness leaked, the harness is fixed, and the round's digest stops reproducing. A
round finds a section under-defined, the section is repaired, and the kit built
from it stops reproducing.

A ledger that fails in those situations punishes exactly the behaviour it exists
to provoke, and the only way to keep it green would be to leave findings unfixed.
Three separate instruments needed this before it was stated as a rule rather than
applied as three repairs.

**IMPL-FROZEN-APPARATUS.** Once a round is dispatched, three things are FROZEN
until it returns and its outcome is recorded: the SURFACE that was supplied, the
INSTRUMENT that produced it, and the PRE-REGISTRATION stating what was expected
and how the result would be read. None may be edited, reinterpreted, or improved
in flight, including in ways that would make the round easier to pass or its
findings easier to accept.

This is the append-only discipline the journal already has, applied to
experimental evidence — and for the same reason. A record that can be revised
after the fact by the party it judges is not evidence about that party.

The prohibition covers changes that look like improvements. Repairing the section
under test mid-round makes the subject's findings describe a document that no
longer exists. Sharpening a prediction after seeing partial results converts a
falsifiable claim into a narration. Fixing the harness invalidates the surface
digest. Each is locally correct and destroys the round.

The corollary is that a limitation, once declared, STAYS declared. It is not
removed from the record when the tooling later improves; a subsequent round
records that it was satisfied, and the earlier round keeps saying it was not.

**IMPL-REPRODUCIBILITY-CLASS.** A claim MUST state which of two classes it
belongs to, because they are not the same guarantee and reporting them together
overstates the weaker one:

- **FULLY REPRODUCIBLE** — the surface, the tool that produced it, and the record
  that verifies it are all pinned to commits, so the measurement can be
  re-derived exactly by anyone holding the repository. Nothing outside the
  repository is depended on.
- **ENVIRONMENT-CONSTRAINED** — reproduction additionally depends on properties
  of the implementer's execution environment that the repository cannot pin or
  verify, IMPL-ISOLATED-SESSION being the current instance.

The distinction is not a caveat about rigour; it is a boundary on what the
experiment can measure at all. An environment-constrained claim may be perfectly
executed and still cannot be re-run identically by a third party, because the
thing that differs is not in the artifact.

Where a required property cannot be enforced by the available tooling, a round
MUST declare that BEFORE it runs. A limitation discovered afterwards is
indistinguishable, in the record, from one discovered because the result was
disappointing.

**IMPL-UNOBSERVABLE-PINNED.** A specification MAY normatively fix a distinction
that no current implementation or vector can observe, and such a rule is NOT
under-witnessed merely because nothing distinguishes its alternatives today.

THREE STATES, which a single word "unwitnessed" used to collapse into one. They
have different remedies, and confusing them either manufactures defects or hides
them:

| state | the specification | a witness | remedy |
|---|---|---|---|
| UNWITNESSED | makes an observable claim | none constrains it | write the vector |
| UNOBSERVABLE BUT PINNED | chooses one alternative | none CAN distinguish them under any currently permitted implementation | say so; the choice is the point |
| UNDEFINED | chooses nothing | nothing to witness | define the object |

Round 7 found several instances of UNDEFINED and, for a time, they were reported
as if they were UNWITNESSED — which suggested writing vectors for rules that did
not yet have meanings. A vector cannot witness an undefined object; it can only
freeze one implementer's guess about it.

**RES-PINNED-RECOVERABLE** (prerequisite). A pinned choice MUST be recoverable
from the protocol state. Otherwise it is not pinned — it is merely asserted.

This separates two things that both look like "unobservable" and are not the same:

- **CURRENTLY OBSERVATIONALLY EQUIVALENT** — every implementation the model
  permits today behaves identically under either alternative, and the value is
  still reconstructible from what the protocol records. Pinning it early is
  correct and is what stops divergence when the distinction becomes visible.
- **FUNDAMENTALLY UNREADABLE** — the chosen value cannot be reconstructed from
  protocol state at all. This is not a pinned choice. It is an UNDEFINED OBJECT
  wearing the vocabulary of a decision, and it must be repaired as one.

Only the first qualifies. The failure is easy to make from inside, because both
produce the same symptom — no vector distinguishes the alternatives — while only
one of them is a specification a third party can implement.

Such a rule MUST say which is the case. The present instance is §8.7.0's ORDER:
committed serialization and physical journal position coincide for a
single-writer append-only journal, so no fixture can separate them, and the
specification still has to pick one because a replicated or transactional
registry would separate them.

**IMPL-ISOLATED-SESSION.** A SUFFICIENCY claim — a verdict of `PASS` — MUST NOT
be made from a run whose execution environment carried project-specific normative
knowledge outside the exported surface. Where such knowledge was present, the run
MUST disclose it and identify every value it may have supplied, and what such a
run MAY still record is governed by IMPL-CONTAMINATION-IS-NOT-A-MEASUREMENT
below.

This sentence originally forbade any claim at all. That was unworkable rather
than merely strict: §13.3 requires a verdict of every completed round, so a
disclosed-contaminated run that finished had nowhere to be recorded, and three
consecutive rounds recorded one regardless. A prohibition the schema cannot
express is a prohibition that will be violated silently, so it is narrowed here
to the claim that is actually unsupportable — sufficiency — rather than left
broad and disobeyed.

An implementation is a function of `(surface, session)`, not of `surface` alone.
A clean archive establishes only that the archive is clean; if the implementer's
environment separately describes the system — project instructions, retained
memory, a prior conversation — then the measured quantity is the surface PLUS
that environment, and the claim overstates the surface by exactly the difference.

This contamination is strictly harder to detect than an artefact leak, because it
is INVISIBLE FROM THE EXPORTED BYTES. A preflight over the archive cannot see it
by construction, and no digest of the surface changes when it is present.

It was found by a run whose archive passed preflight and whose environment
carried a project description the subject had not chosen to load. The subject
disclosed it unprompted and identified the single value it supplied — a status
token the excerpt never publishes. That disclosure did not weaken the round's
finding; the finding WAS that the token is unspecified, and being able to supply
one from memory is precisely what would have made the round look more successful
than the text warranted.

**IMPL-CONTAMINATION-IS-NOT-A-MEASUREMENT (normative).** A run that disclosed
project-specific knowledge under IMPL-ISOLATED-SESSION MUST NOT record a verdict
of `PASS`. It MAY record `FAIL` or `PASS-WITH-INFERENCE`, and such a verdict's
INFERENCE COUNT is not a measurement of the surface in either direction. It MUST
NOT be reported as a bound, a score, or a comparison against another round.

Only the PASS prohibition is asymmetric, and it is the one that matters: a
sufficiency claim is unsupportable from a contaminated run, because the
environment is exactly the thing that may have supplied what the surface lacked.

**The count is not a bound, and an earlier draft of this rule wrongly said it
was.** That draft argued contamination can only REDUCE the inferences a subject
needs — it can resolve an ambiguity silently, it cannot invent one — so the count
would be a floor. The argument is false, and the round that produced this rule is
its own counterexample. Contamination also INFLATES: prior knowledge primes a
subject to consider alternatives a naive reader would not, to notice conflicts
with an implementation it half-remembers, and to classify as an inference a
reading it would otherwise have taken directly. Round 9's largest finding — that
§14 defers its central type to a store outside the surface — was reported by a
subject that said it *suspected such a store existed*. A clean subject might have
declared a pair type of its own and never noticed the deferral at all.

So what survives contamination is not the number but the EVIDENCE. An individual
finding may be relied on exactly insofar as it is INDEPENDENTLY VERIFIABLE FROM
THE SURFACE: "§14.2 defers to a type bound in a store, and no supplied file
declares it" is checkable by reading §14.2, and does not require trusting
anything about the subject's state. A finding that rests only on the subject's
judgement does not survive, and neither does any arithmetic over the set.

The record carries an explicit, REQUIRED isolation marker — recorded BEFORE
dispatch, so its value cannot be chosen after the outcome is known — and separate
from the reproducibility class: `true` (clean session), `false` (contamination
disclosed), or `null` (unknown; the round predates this rule). **A `PASS`
requires an affirmative `true`.** `false`, `null` and a missing field all forbid
it, because absence of evidence of contamination is not evidence of isolation.
Keying the prohibition on the reproducibility class alone would leave it
bypassable by a contaminated round relabelled `FULLY REPRODUCIBLE`, and a rule
that can be evaded by relabelling is a rule stated in prose only.

Two further obligations follow from the marker being the thing a `PASS` rests on:

- **It MUST be the value the round was DISPATCHED under**, and that is checkable
  because the ledger is committed — git is the tamper-evident record of what the
  pre-registration said. Reading only the final value would let the marker be
  flipped in the same edit that records the outcome. The first `DISPATCHED`
  revision governs; a `READY` one does not, because READY is editable by design.
- **A `PASS` that discloses ANY contamination MUST state why none of it was
  session-borne.** The disclosure list mixes kinds — an archive leak is not a
  session leak — so the two are not automatically in conflict, but that is
  precisely the shape in which an inadmissible `PASS` would pass unnoticed.

This rule and its predecessor both exist because the ledger had been
contradicting the prose. IMPL-ISOLATED-SESSION forbids a claim from a
contaminated run, while §13.3 requires a verdict of every completed round — so a
disclosed-contaminated run that finished had nowhere to be recorded, and three
consecutive rounds recorded a verdict anyway. The schema and the prose
disagreed, and the schema won silently: the same defect this section exists to
catch, occurring in this section.

**IMPL-IDENTITY-SUBJECT.** Every normative identity MUST explicitly identify its
SUBJECT — the object the identity is an identity OF. Binding the identity's
inputs is not sufficient and does not imply it.

The question a review must ask of any identity encoding is not "are all the
fields bound?" but "identity of WHAT?". Those come apart precisely when the
subject is implied by context that the encoding does not carry. §12.4 bound a
method and a multiset of members and never the artifact the evaluation was
about — so two entry points into one dependency component produced the same
identity, and every empty closure produced one identity for every possible
subject. Each field was correct; the encoding still did not say what it
identified.

The failure is invisible to field-level review because nothing is missing from
the list of inputs. It is only visible by asking what the resulting value is a
name for, and then checking that the encoding contains an answer.

> **Four questions for any conformance witness.** The SOURCE / SUBJECT / SURFACE
> triad above interrogates a normative IDENTITY. A witness needs its own, because
> a witness can be wrong in ways the specification is not:
>
> - **CLAIM** — which exact normative clause does this witness say it exercises,
>   and is that clause named in the PROSE? (§8.6's vectors cited a vocabulary
>   present only in the fixtures and the reference kernel.)
> - **CARRIER** — can its representation preserve every value needed to exercise
>   that clause? (A bignum witness carried as a JSON number cannot.)
> - **CAUSALITY** — does disabling the clause change the result? (This is what the
>   §10 mutation scorer measures, and it is the only one of the four that was
>   already enforced.)
> - **SELF-REPRODUCTION** — can the witness regenerate any bytes, digest,
>   signature or record it claims to contain?
>
> CAUSALITY alone is not sufficient and was long assumed to be. It answers whether
> a rule matters to the outcome; it cannot show that the fixture faithfully
> represents the input it says it does.

**IMPL-WITNESS-FAITHFUL.** A conformance witness MUST be able to produce what it
witnesses, and MUST NOT be carried in a form that defeats the rule it exists to
demonstrate.

A witness is not merely a test case; it is a claim about the specification, and
it can be wrong in ways the specification is not. Both failure modes were found
in one section:

- an envelope `canonical` record pairs a structured envelope with the octets it
  claims to encode to. For months the structured half carried the SIX keys of
  `oath-publish/1` while the octets carried `/2`'s seven — so no record could
  produce its own bytes, while §10.1 and the fixture manifest both asserted that
  they could;
- the record labelled "arbitrary precision, not a machine word" carried its
  revision as a JSON NUMBER. A float64 reader decodes `2^128 + 1` OFF BY ONE, so
  the witness for the unbounded-integer rule was defeated by its own carrier —
  and the file was internally inconsistent, since other records already used a
  string.

Neither is visible to the gates that compare committed fixtures against generated
ones: both halves were equally wrong, so nothing drifted. A witness has to be
checked against the property it claims, not only against its producer.

**IMPL-NORMATIVE-SOURCE.** Every byte contributing to a normative identity MUST
have a normative source. A constant, sentinel, separator or key that exists only
in an implementation makes every value containing it irreproducible from the
specification — and to a blind reader that is indistinguishable from a
specification which cannot be implemented at all.

This is stated as a general obligation because the defect is not tied to any one
value. A reference kernel encoded an undeterminable publication as the literal
`unpublished`; had the constant been `none` or `missing` the defect would have
been identical. What went wrong was that the IMPLEMENTATION KNEW SOMETHING THE
SPECIFICATION DID NOT, and an identity encoding is the one place where that is
fatal rather than untidy, because every byte of it is load-bearing for a value
others must reproduce exactly.

### 13.1a The normative surface

A specification is not only prose. Real protocols incorporate grammars,
registries, Unicode tables, opcode assignments — data that determines behaviour
and lives outside the sentences. This document does the same, and the
implementability measurement is only well defined once the boundary is explicit.

Material divides into three kinds, and conflating any two makes a verdict
meaningless:

| kind | what it is | may an implementation consume it? |
|---|---|---|
| NORMATIVE PROSE | algorithms, semantics, identities, obligations | yes — it is the specification |
| NORMATIVE DATA | versioned artifacts this document incorporates BY REFERENCE, whose schema and interpretation it defines | yes — it is part of the specification |
| CONFORMANCE WITNESSES | fixtures that demonstrate the rules, and tooling that measures coverage | for SELF-CHECKING only; never as a source of rules |

**IMPL-NORMATIVE-DATA.** An implementation MAY consume any artifact whose SCHEMA
and INTERPRETATION are normatively defined by this document. It MUST NOT infer
either. An artifact incorporated by reference without its schema specified is not
normative data — it is a fixture the prose gestures at, and reading rules out of
it is inference (§13.2).

**IMPL-SURFACE-DECLARED.** The normative surface is the union of this document
and the NORMATIVE DATA listed in §13.1b — not "whatever files a particular export
happened to contain". A `surface_digest` covering more than the declared surface
measures a different and easier experiment than the one being claimed.

> The distinction matters in the permissive direction. Round three's subject
> disclosed that a coverage-measuring SCRIPT, supplied in its dispatch surface,
> carried a label that nudged one of its pre-boundary assumptions. That script is
> neither prose nor data — it is our measurement apparatus, describing our
> intent — so a rule taken from it is inferred, not derived, and its presence
> made the surface easier than the specification. Witnesses and tooling are for
> checking an implementation, never for building one.

### 13.1b Normative inputs

The following artifacts form part of this specification. Each is incorporated by
reference, versioned, and has its schema and interpretation defined in the
section named:

| artifact | schema and interpretation | version binding |
|---|---|---|
| `fixtures/license/model.json` | §12.3 (LICENSE-MODEL-SCHEMA, LICENSE-MODEL-PUBLISHED) | `model` member; bound into every evaluation identity as `model=` and `model-digest=` (§12.4) |
| **RFC 8032** (Ed25519) | §8.6.4a selects the variant and the rejection rules; RFC 8032 supplies the curve parameters, point encoding, hash and key expansion | cited by RFC number; §8.6.4a pins the choices RFC 8032 leaves open |

RFC 8032 is an EXTERNAL normative reference: incorporated by reference like any
other normative data, but retrieved from its publisher rather than from this
distribution, so IMPL-DATA-RETRIEVABLE is satisfied by the RFC number.

> It was not declared at all until an independent implementation of §8.6 pointed
> out that a reader holding only this document cannot obtain `p`, `L`, `d`, the
> base point, the hash, or the clamping rule — and therefore cannot implement
> §8.6.4a. Every one of those is a byte contributing to a normative identity with
> no source in the declared surface (IMPL-NORMATIVE-SOURCE), and the omission was
> invisible because a competent implementer supplies them from habit. That is
> exactly the substitution §13.2 classes as INFERENCE: a correct implementation
> built from undocumented knowledge is still evidence the specification was
> insufficient.

The following are CONFORMANCE WITNESSES ONLY. They demonstrate the rules and a
candidate implementation may check itself against them, but they define nothing
and no rule may be read out of them:

| artifact | witnesses |
|---|---|
| `fixtures/license/vectors.jsonl` | §12 |
| `fixtures/envelope/vectors.jsonl` | §8.6 |
| `fixtures/campaign/vectors.txt` | §11 |
| `fixtures/canonical/`, `fixtures/encoding/` | §1 identity encoding |
| `fixtures/verify/`, `fixtures/analyses/`, `fixtures/prove/`, `fixtures/gate/` | §2–§7 verdicts |
| `scripts/rule-matrix.py` | coverage measurement; NOT part of any dispatch surface |

**IMPL-DATA-RETRIEVABLE.** Normative data MUST be retrievable from its declared
path in this specification's distribution, and a consumer MUST verify the bytes
it retrieves against the content digest the identity binds.

Publication alone is not enough for an identity to be auditable by a third party.
An evaluation naming `model=spdx-lattice/1` and `model-digest=a3aa…` gives an
outside auditor a content digest and, absent this rule, no stated way to resolve
it — so the reproducibility §11 exists to establish would hold only for readers
who already have the repository.

**IMPL-DATA-SUPERSEDED.** Normative data is versioned, never edited in place. A
future `model-v2.json` does not invalidate earlier evaluations: their identities
name the artifact they consumed, by version and by content digest, so old
evaluations stay reproducible while new ones bind the new artifact. This is
§11's campaign-identity discipline applied to the specification's own inputs.

### 13.2 The three verdicts

| verdict | meaning |
|---|---|
| `PASS` | every rule and encoding detail was stated in the normative text or supplied as a NAMED input the text points at. Nothing was inferred, guessed, or confirmed against a fixture. |
| `PASS-WITH-INFERENCE` | a working implementation was produced, but at least one rule had to be inferred rather than derived. The implementation is evidence; the specification is not yet sufficient. |
| `FAIL` | no working implementation was produced from the supplied surface. |

**IMPL-INFERENCE-DEFINED.** A rule is INFERRED, not derived, if the implementer:

- worked it out by observing what a vector expected;
- guessed a value, encoding detail, separator, ordering, or default and then
  confirmed it against a fixture;
- resolved an ambiguity by selecting whichever reading made a vector pass; or
- supplied it from prior knowledge of this project rather than from the text.

The distinction is about the ORDER OF DISCOVERY, not the final correctness. A
rule that happens to be right is still inferred if the document did not
determine it — and it is exactly those rules that a second independent
implementer may get differently.

**IMPL-PRE-REGISTERED.** A run's HYPOTHESIS SHOULD be recorded before dispatch,
and MUST NOT be edited after the outcome is known. A hypothesis written
afterwards is a narration of the result: it converts every round into a
confirmation and makes the measurement unfalsifiable, which is the one failure
this ledger cannot detect from its own contents.

**IMPL-CONSTRUCTIVE-FAILURE.** A run MAY be annotated CONSTRUCTIVE when the
implementer, on failing to reproduce a published fixture, declined to infer the
missing rule and reported the fixture as irreproducible instead of adjusting the
implementation until it matched.

The annotation records something a score cannot. A suite passed by adaptation
demonstrates that the fixtures are reachable; a suite deliberately LEFT FAILING,
with the gap reported, demonstrates that the specification was insufficient AND
that the measurement resisted teaching-to-the-test. The second is stronger
evidence, and a lower vector count carrying it is a better result than a higher
one without.

**IMPL-VERDICT-BY-SUBJECT.** The verdict is reported by the implementer, not by
the specification's authors. An author is the one party who cannot measure this,
having the answers already. A claim of `PASS` MUST carry the implementer's own
statement that nothing was inferred; absent that statement the verdict is
`PASS-WITH-INFERENCE` at best.

### 13.3 What a claim binds

**IMPL-SURFACE-BOUND.** "This specification is implementable" is never a
statement about a document; it is a statement about an exact set of supplied
bytes. A claim MUST therefore record:

| field | why |
|---|---|
| `source` | the pinned commit the surface was exported from |
| `surface_digest` | SHA-256 over the manifest of every supplied file and its digest |
| `verdict` | §13.2 |
| `inferred` | each rule that had to be inferred, or an empty list |
| `contamination` | anything the subject saw beyond the supplied surface, including prior knowledge of the project |

The commit alone is NOT sufficient to identify a surface: the same commit can be
exported with a different file selection, and adding one file can turn
`PASS-WITH-INFERENCE` into `PASS` without the document changing at all. The
surface digest is recomputable from the source, so this half of every claim is
checkable rather than asserted.

**IMPL-CONTAMINATION-RECORDED.** Anything the subject saw beyond the supplied
surface MUST be recorded, including partial exposure and prior familiarity with
the project, and MUST NOT be discounted on the grounds that it probably did not
matter. Whether it mattered is a judgement; whether it happened is a fact, and
only the second belongs in the record.

### 13.4 Scope

**IMPL-VERDICT-SCOPED.** A verdict applies to the SECTIONS a run actually
attempted, on the SURFACE it was given, and MUST be reported in those terms. The
form is:

> §12, on normative surface `e0ee5df5…`, was independently implemented without
> inference.

and NEVER "the specification is independently implementable". The narrower
sentence is the stronger one, because it is exactly true: it names what was
attempted and the bytes it was attempted against, both of which a reader can
check. The broad sentence is unfalsifiable and, on any document with sections
nobody has attempted, false.

This constraint was written while a run was IN FLIGHT and its outcome unknown.
That timing is the point — deciding how a `PASS` may be phrased after obtaining
one is indistinguishable from shaping the claim to fit the result, which is the
same defect IMPL-PRE-REGISTERED addresses one paragraph up. Implementability is not a property the specification has
uniformly: one section can be fully reconstructible while its neighbour is
determined only by fixtures.

> Why this section exists. Three consecutive blind runs of this specification
> produced the same shape of result: the implementation passed, the vectors
> passed, and the implementer independently reported that it could not have
> built the thing honestly from the prose. The defects that surfaced were almost
> never algorithmic — they were fields participating in identity with no stated
> meaning, encodings contradicting rules the same section had already stated, and
> a lattice that determined every verdict while living outside the normative
> surface entirely. None of those is visible to a conformance suite, because a
> conformance suite is written by someone who already knows the answers.

## 14. The handler protocol: the Request model (normative, #122)

### 14.0 What this section binds, and what it does not

Sections 1–13 bind a KERNEL: identity, semantics, verdicts, the journal, and the
evidence layers built on them. This section binds a BACKEND — an implementation
that compiles an Oath handler entry point and connects it to a network. The
distinction is load-bearing and is stated here rather than inferred:

- A kernel that does not compile programs conforms to this specification without
  implementing §14 at all. §10's five conformance points do not reach it.
- A backend that compiles `(-> Request Response)` MUST implement §14. Two
  backends satisfying it produce the SAME `Request` value from the same HTTP
  request, and that is the entire obligation.

A §14 claim is scoped exactly as §13.4 requires of any other: name the backend
and the surface, never "this implementation is conformant" unqualified.

### 14.1 The governing principle

The prior rule was *normalize as little as possible*. It is withdrawn. It read as
a prohibition on all transformation, and under it the reference backend both
canonicalized header-name case and imposed an ordering — because the rule
described a disposition rather than an obligation, and because part of what it
demanded is not obtainable from the transport at all.

**HDR-PRINCIPLE.** Every distinction the transport can supply receives EXACTLY
ONE of five dispositions: **PRESERVE** what the transport means, **CANONICALIZE**
what it does not define, **DISCARD** what describes the transmission rather than
the request, **LIFT** what arrives by a route other than a field line, and
**REFUSE** what this model cannot represent faithfully.

§14.2's table is the enumeration, and it is normative. This principle states the
vocabulary; the table assigns it.

The count reached five by being wrong twice, which is worth recording because the
same failure produced both. It began as two — preserve and canonicalize — while
the section already discarded nine framing names; blind round 10 found that, and
DISCARD was added. It was then three while the section's most-argued rule
REFUSED a request outright; blind round 11 found that, in the repair that added
DISCARD. LIFT was missing throughout, and nothing found it: the authority and the
receipt time both arrive by routes that are not field lines, and neither
preserving nor canonicalizing describes what happens to them.

Two of the three misses were repairs of each other, which is the argument for
enumerating dispositions in one table rather than describing them in prose. The third was missing from an earlier statement of
this principle while §14 was already exercising it — REQ-FRAMING-FIELDS-EXCLUDED
drops nine field names and everything `connection` nominates, which is neither
preserving nor canonicalizing — so the governing rule excluded a category its own
section used, and the classification table below had no row for it. Blind round
10 found the omission. Preserving is not permission to pass through
whatever a host library happens to expose, and canonicalizing is not permission
to discard information the transport carried.

The classification is a matter of HTTP, not of taste:

| distinction | HTTP's position | §14 |
|---|---|---|
| repeated field lines with one name | significant; order is meaningful (RFC 9110 §5.3) | PRESERVE |
| the field value's octets | significant | PRESERVE |
| method | case-sensitive (RFC 9110 §9.1) | PRESERVE |
| request target, with query | significant, and signed schemes rely on the raw form | PRESERVE |
| body octets | significant | PRESERVE |
| field-name case | insignificant (RFC 9110 §5.1); HTTP/2 and HTTP/3 mandate lowercase on the wire (RFC 9113 §8.2.1), so the sender's case does not survive the transport | CANONICALIZE |
| order ACROSS distinct field names | not significant (RFC 9110 §5.3) | CANONICALIZE |
| message framing (`content-length`, `transfer-encoding`, `trailer`, …) | describes the TRANSMISSION; discharged once the body is octets | DISCARD |
| fields `connection` nominates | connection-specific to one hop (RFC 9110 §7.6.1) | DISCARD |

Field-name case is the decisive row. A rule that preserved it would be
unsatisfiable over HTTP/2, where the case never arrives — so making it normative
would make backend agreement depend on which transport a client negotiated.

### 14.1a The protocol types (normative, round 9)

§14 could not previously be implemented from §14. Blind round 9 established that
its central obligation — *two backends produce the SAME `Request` value* — was
not evaluable from the supplied surface, because §14 deferred the type itself:

> The type is the one bound to the name `Request` in the store.

No section declared it, and the gap was wider than one type: `List` and `Pair`
were undeclared too, and they are the structure of the header list this section
spends most of its text specifying. The subject implemented the transformation
correctly and had to invent a pair constructor to hold the result — so two
conformant backends could agree on every rule below and still build values of
different types, with different identities and different printings.

`Int` and `Str` are already normative (§3). The remaining four are declared here:

```
(data List [a]
  (Nil)
  (Cons a (List a)))

(data Pair [a b]
  (Pair a b))

(data Request []
  (Req Str Str (List (Pair Str Str)) (List Int) Int))

(data Response []
  (Resp Int (List (Pair Str Str)) (List Int)))
```

`Req`'s fields are, in order: `method`, `path`, `headers`, `body`, `received-at`.
`Resp`'s are `status`, `headers`, `body`. §14.2 binds each obligation to one of
them by name.

**PROTO-TYPES-BY-IDENTITY.** An entry point is a handler because of the
IDENTITY of its argument and result types, never because of the names a store
binds them to. A store MAY bind these types to any name, or to none; a store that
binds the name `Request` to some other type does not thereby acquire a handler
protocol, and a backend MUST NOT recognize one by name.

The identity is not pinned here as a digest, deliberately. It follows from the
declarations above under §1's canonical encoding — including §1.3's numbering of
type parameters, which `List` and `Pair` depend on and which this section does
NOT restate — exactly as every other identity in this specification does — so a kernel computes it rather than trusting a
constant, and a constant could not stay correct across an encoding change that §1
already says forks reality. What is normative is the STRUCTURE; the hash is its
consequence.

This is also what makes §14.0's obligation checkable at all. "The same `Request`
value" is now a statement about a value of a determined type, and two backends
disagreeing about that value can be shown to disagree.

That last sentence was FALSE when first written, and blind round 10 found it: the
declarations fixed the type's shape while §1 left type-parameter numbering
unstated, so `Pair`'s identity — and therefore `Request`'s — was undetermined,
and the deferral this subsection removed had simply moved one level down. §1.3
now closes it. The rule belongs there because every section that builds on
identity inherits it, and stating it here would have made this section the second
place a reader had to consult and the second place it could drift.

### 14.2 The transformation (normative)

**§14 is ONE total transformation, and this table is its normative centre.** Every
distinction the transport can supply appears exactly once, with exactly one
disposition. A reader needs one row, not a clause from each of three subsections.

    wire request
      → canonicalize names             (row 8, so rows 15-16 can match)
      → discard transport-only facts   (rows 15-17: framing, nominations, trailers)
      → refuse conflicting authority   (rows 22-23, while candidates still exist)
      → lift what arrives elsewhere    (rows 3-5, 20: the authority, the receipt time)
      → validate representability      (row 9: REFUSE what Str cannot carry)
      → canonicalize the remainder     (rows 13-14: order, repeats)
      → construct Request

**The order is normative.** Three constraints make it so, and each was got wrong
in a draft of this very sketch:

- **Canonicalize names BEFORE discarding** (8 before 15-16), or those rows cannot
  match a name whose case differs from the option or the excluded spelling.
- **Discard BEFORE validating** (15-17 before 9), or an unrepresentable octet in
  a field nobody delivers refuses a request that could have been served.
- **Lift BEFORE validating** (3-5, 20 before 9), or row 9 cannot inspect the
  lifted authority it is required to cover — an `:authority` carrying an
  unrepresentable octet would reach the value unchecked.
- **Refuse conflicts BEFORE lifting** (22-23 before 3-5), because lifting applies
  row 4's precedence and precedence DESTROYS the losing candidates. A draft put
  these refusals at construction, after resolution — by which point the duplicate
  `Host` lines and the disagreeing `:authority` are gone. Row 24 is different: it
  fails before any of this, since an unframeable message never becomes an input. A first draft of this sketch put validation first and
contradicted row 9 — the same distributed-model failure the table exists to end,
committed in the summary OF the table.

**WHY A TABLE AND NOT MORE PROSE.** Three successive repairs to this section each
fixed a real omission and introduced another at the boundary it touched — the
parser input, the governing principle, the coverage claim. Blind rounds 10 and 11
classified three of their findings as REPLACED for exactly that reason. The
diagnosis is not that sentences were missing: it is that the model was
DISTRIBUTED, so a disposition lived in one subsection and the rule applying it in
another, and a gap between them was invisible from either. Six readings a subject
could not determine all turned out to be rows whose disposition was already
agreed and whose applying rule was absent. Consolidating is the repair; another
corrective sentence would not have been.

The five dispositions are exhaustive: **PRESERVE** what the transport means,
**CANONICALIZE** what it does not define, **DISCARD** what describes transmission
rather than request, **LIFT** what arrives by a route other than a field line,
and **REFUSE** what this model cannot represent faithfully.

| # | distinction | where | disposition | rule |
|---|---|---|---|---|
| 1 | method octets | adapter | PRESERVE | **REQ-METHOD-VERBATIM.** As received, case-sensitive. |
| 2 | request-target octets | adapter | PRESERVE | **REQ-PATH-IS-RAW.** As received, query retained, NOT percent-decoded, NOT dot-segment-normalized, absolute form kept whole. |
| 3 | authority inside an absolute-form target | adapter | LIFT | **PROTO-TARGET-AUTHORITY.** The octets after `://` up to the first `/`, `?`, `#`, or end of target, with any `userinfo@` prefix EXCLUDED. Userinfo is deprecated in `http`/`https` URIs and MUST NOT be sent (RFC 9110 §4.2.4), every mainstream parser separates it before an adapter sees the authority, and `path` retains the target verbatim under row 2 — so nothing is lost from the value, only from the `host` entry. A draft required it INCLUDED, which no stack that splits the URI can supply without reconstruction: the same failure as requiring a transport fact the parser has already separated. Asterisk-form (`*`) and authority-form (`CONNECT host:port`) lift nothing. |
| 4 | `:authority` pseudo-header | adapter | LIFT | **PROTO-AUTHORITY-SOURCE.** Precedence: `:authority`, then absolute-form target, then `Host` field line. |
| 5 | `Host` field line | adapter | LIFT | **REQ-HOST-IS-A-HEADER.** Becomes the `host` entry; never remains a field line. AT MOST ONE `host` entry — exactly one when an authority is supplied, none otherwise, never synthesized. |
| 6 | `:method`, `:path` | parser | DISCARD | Already carried by rows 1 and 2. |
| 7 | `:scheme` | **parser** | DISCARD, **with loss** | **PROTO-SCHEME-IS-NOT-CARRIED.** The `Request` type has no field for it and rows 1–2 do not carry it, so a handler CANNOT distinguish `http` from `https`. Stated as a loss rather than left implied: an earlier version claimed the pseudo-headers' information was "already placed in method and path", which is true of `:method` and `:path` and false of `:scheme`. Reconstructing an absolute-form `path` for HTTP/2 was rejected — it would make the same logical request yield different `path` values across versions, the divergence §14.0 exists to prevent. |
| 8 | field-name case | adapter | CANONICALIZE | **REQ-HEADER-NAMES-LOWERCASE.** ASCII only: `A`–`Z` (0x41–0x5A) → `a`–`z` (0x61–0x7A); every other octet unchanged. NOT Unicode case folding. |
| 9 | field-name and field-value octets, `method`, `path`, and any LIFTED authority | adapter | REFUSE if unrepresentable | **REQ-TEXT-OCTETS-ARE-ASCII.** Any octet outside 0x20–0x7E — other than HTAB (0x09), permitted inside a field VALUE and a lifted authority and nowhere else — gives **400**, handler not invoked. Applied AFTER rows 15–17, so a discarded field's octets never matter. A lifted authority is included by construction: it becomes a `Str` in the value, and this rule governs every `Str` built from the request. |
| 10 | field-value octets | adapter | PRESERVE | **REQ-HEADER-VALUE-OCTETS.** Unchanged: no trimming, decoding, re-encoding or case-mapping beyond rows 11–12. |
| 11 | OWS surrounding a field value | **parser** | DISCARD | Parsing, not normalization (RFC 9110 §5.5). Applied AFTER row 12, on the reconstituted value. |
| 12 | obsolete line folding | **parser** | CANONICALIZE | **PROTO-OBS-FOLD-IS-ONE-SPACE.** Each fold — CRLF followed by SP/HTAB — becomes EXACTLY ONE SP; the whitespace consumed is the run on BOTH sides, the trailing run before the CRLF and the leading run after it. |
| 13 | order across distinct names | adapter | CANONICALIZE | **REQ-HEADER-ORDER-LEXICOGRAPHIC.** Ascending by lowercase name as unsigned octets; a shorter name that is a prefix sorts first. |
| 14 | repeats under one name | adapter | PRESERVE | **REQ-HEADER-REPEATS-PRESERVED** and **REQ-HEADER-VALUES-NOT-JOINED.** Arrival order, stable under row 13, never reordered, deduplicated, dropped, or comma-joined. |
| 15 | `connection`, `keep-alive`, `proxy-authenticate`, `proxy-authorization`, `te`, `trailer`, `transfer-encoding`, `upgrade`, `content-length` | adapter | DISCARD | **REQ-FRAMING-FIELDS-EXCLUDED.** They describe the TRANSMISSION. `content-length` in particular: `body` is authoritative on how many octets arrived, and trusting a field that disagrees with it is what request smuggling is built on. |
| 16 | fields nominated by `connection` | adapter | DISCARD | **PROTO-NOMINATION-BY-PRESENCE.** The value is a comma-separated list of connection OPTIONS. Each element: split on `,`, then strip SP and HTAB from both ends; an empty element is ignored; a remaining element that is not an RFC 9110 token is ignored. Options and field names are compared AFTER row 8's ASCII lowercasing, so `Connection: x-hop` nominates `X-Hop`. An option nominates a field only if a field of that name is PRESENT; absent, it is a control token with no effect. Union across several `connection` lines. Cannot reach `host` (row 5 is unconditional) — such a nomination is ignored, not refused. |
| 17 | trailer-section fields | **parser** | DISCARD | **PROTO-TRAILERS-ARE-NOT-HEADERS.** They arrive after the body and exist only under one framing. |
| 18 | body octets | parser | PRESERVE | **REQ-BODY-IS-OCTETS.** `(List Int)`, one element per octet, each `0..255`, in order, not decoded as text. |
| 19 | transfer coding | **parser** | DISCARD | Discharged once `body` is octets. |
| 20 | the receipt-time observation | **parser** | LIFT | **REQ-TIME-IS-DATA** and **PROTO-TIME-IS-INTEGRAL.** `Int`, whole seconds since the Unix epoch, truncated toward negative infinity, truncation performed at the parser. A field, never an ambient clock: the handler stays a deterministic function of its argument. |
| 21 | HTTP version | parser | DISCARD | Not in the value, and not needed: row 4's route tag carries the only version-dependent distinction §14 makes. |
| 22 | more than one `Host` field line | parser **or** adapter | REFUSE | **400** (RFC 9112 §3.2). Enforced at or before the boundary — see §14.2a. |
| 23 | `:authority` disagreeing with a `Host` field line | parser **or** adapter | REFUSE | **PROTO-AUTHORITY-MUST-AGREE.** HTTP/2 and /3 only. Disagreement is OCTET inequality — no case folding, no default-port normalization. **400**. Does NOT extend to an HTTP/1.1 absolute-form target differing from a `Host` field: row 4's precedence answers that, per RFC 9112 §3.2.2. |
| 24 | a message that cannot be framed | **parser** | REFUSE | **PROTO-UNFRAMEABLE-IS-REFUSED.** **400**, no `Request` constructed. Named instances, none of them separate distinctions: no colon in a field line; a malformed request line; a body shorter than its declared length; and SP or HTAB before a field line's colon, since a name ends at the colon and may not contain either (RFC 9112 §5.1), so `X-A : v` is malformed rather than a field named `x-a `. |
| 27 | an HTTP/1.1 request with NO `Host` field | **parser** | REFUSE | **400**. `Host` is mandatory in HTTP/1.1 (RFC 9112 §3.2). Version-dependent, so it is discharged where the version is known — the same reason rows 22-23 sit there and row 21 can discard the version. Added after review found the exhaustive table had no row for it while §14.3 still called such a request illegal: two backends could then differ, one constructing a `Request` and one refusing. HTTP/2 and /3 carry the authority as `:authority`, so this row does not reach them. |
| 26 | a present but EMPTY `Host` value | adapter | DISCARD | **NO authority is supplied and NO `host` entry appears** — an authority of zero length identifies nothing, so present-empty and absent are the same outcome. A draft said the opposite, producing `("host", "")`, and that is not implementable: mainstream parsers collapse the two before an adapter sees them (Go removes `Host` from the field lines and leaves an empty string either way), so the presence bit does not survive the boundary. Requiring it would be a rule no supported stack can satisfy. |

**Every row has exactly one disposition, and every distinction has exactly one
row.** Row numbers are LABELS, not a sequence: 25 is retired, having been a
restatement of row 24 rather than a distinction of its own, and reusing the
number would silently repoint a reference. A rule that would need two rows is a sign the model is wrong, not that the
table needs a footnote.

**The `where` column is load-bearing.** A row marked **parser** is discharged
BEFORE §14.2a's boundary and is therefore not observable to the transformation —
it is stated here because the distinction must have a disposition SOMEWHERE, not
because an adapter performs it.

**Rows 22 and 23 say "parser or adapter" because §14.2a offers two boundary
forms, and which layer can discharge them follows from which form is supplied.**
Given the tagged COLLECTION, every candidate is visible and the adapter performs
both refusals. Given a single resolved value, the losing candidates are gone and
the parser must already have performed them — which is what §14.2a requires of
that form. Marking these rows `parser` unconditionally, as a draft did,
contradicted the collection form the same section explicitly permits. Round 11 found this exact confusion in the
previous text, where an obligation was written as though the adapter could still
see something the parser had already resolved. The column was in the design pass
that produced this table and was omitted from the first draft of it, which
reproduced the defect one more time.

### 14.2a The parser boundary (normative)

The table above is a transformation OF something. This is that something, and it
is enumerated exhaustively because §14 is a function of it and of nothing else.

| component | notes |
|---|---|
| header-section field lines | `(name, value)` in arrival order, folds already resolved per row 12, surrounding OWS already removed per row 11 |
| the authority | absent, or ALL candidates that arrived, each tagged by route (pseudo-header, absolute-form target, `Host` field lines — plural) — OR a single resolved value, admissible only if the parser has already performed rows 22 and 23 |
| the method | as received |
| the raw request target | as received |
| the body octets | after any transfer coding is decoded |
| the receipt-time observation | already integral, per row 20 |

**PROTO-PARSER-BOUNDARY.** §14 binds the adapter, and the adapter's input is
exactly the six components above. **DO NOT REQUIRE A TRANSPORT FACT TO BE
RECONSTRUCTED AFTER THE PARSER HAS ERASED IT** — that principle is why the list
is closed rather than illustrative, and it has been violated three times in this
section's history by rules needing something the boundary had discarded.

**TWO REFUSALS TRAVEL WITH THE AUTHORITY, whichever form supplies it** — rows 22
and 23. Resolving precedence destroys the losing candidates, so a parser that
resolved without first comparing would satisfy this boundary while delivering a
request row 23 calls malformed, and one that collapsed repeated `Host` lines
would do the same for row 22. Both are undetectable downstream once the authority
is a single value.

That is the enumeration's own principle applied to itself, and blind round 11
found it violated HERE first: the authority was enumerated as ONE component while
the same paragraph required a duplicate-`Host` rejection that needs a LIST.

**So the tagged form is a COLLECTION, not a winner.** It carries every candidate
that arrived — including repeated `Host` lines, plural — because rows 22 and 23
compare candidates and a selected winner has destroyed what they compare. The
alternative remains available and is the same obligation stated the other way: a
parser MAY supply one resolved value, but ONLY if it has already performed both
refusals. What is forbidden is the middle: selecting a winner, discarding the
losers, and leaving the refusals to a layer that can no longer see them.

A first draft of this section said "tagged by route (pseudo-header, absolute-form
target, `Host` field line)" — singular, and therefore the same defect round 11
had just reported, reintroduced in the paragraph acknowledging it.

### 14.3 Worked vectors

Two, because §14.2's table contains FIVE refusal rows — 9, 22, 23, 24 and 27 — and
no delivered request can witness a refusal.

A first version of this sentence said SIX, counting "the representability check"
as distinct from row 9, which IS the representability check, and counting a row
since retired as a restatement. **That is the third miscount recorded in this
section** — the earlier two are noted below — and all three shared one shape: a
number asserted about a set rather than counted from it.

**COVERAGE IS STATED AGAINST THE TABLE, and it is partial.** The two vectors
witness the delivered path and one refusal. They do NOT witness rows 22
(duplicate `Host`), 23 (authority disagreement), 24 (unframeable), or 26 (an
empty `Host` value yielding no entry) — and rows 7 and 21 can be
witnessed by nothing, since neither the scheme nor the version reaches the value
in any form.

That is a coverage GAP for rows 22–24, 26 and 27 — observable, and unwitnessed.
Remedy: write the vectors.

**A `parser` row is NOT automatically unwitnessable, and a draft of this
paragraph said it was.** These vectors are WIRE-LEVEL, so they reach the parser:
row 11 is witnessed by `Accept`'s surrounding OWS being stripped while its
interior space survives, and row 20 by the `Date` field differing from the stated
observation. Only rows whose effect never reaches the value at all are beyond any
vector — **row 7** (`:scheme`, discarded with loss) and **row 21** (the HTTP
version). Everything else is either witnessed or a gap, and calling parser rows
unreachable hid which ones actually need vectors. Stating which is which is the point: the
previous version claimed the vectors "cover every rule", and blind rounds 10 and
11 each found that false, the second time immediately after the first was
repaired.

One row remains witnessed by nothing BY CONSTRUCTION.** That is not a coverage gap: PROTO-NOMINATION-BY-PRESENCE is §13's
UNOBSERVABLE-BUT-PINNED state — the specification chooses between readings that
produce identical `Request` values, and says so — so no vector can distinguish
them and none should be claimed to.

An earlier version of this table said the two vectors "cover every rule" and
named a witness for that one. Blind round 10 disproved it by building the mutant
for the unpinned reading and watching it survive the entire suite. The table was
answering *"does every rule have a witness?"* while intending to answer *"is
every rule covered?"* — and the first question has no affirmative answer for a
deliberately unobservable choice.

#### 14.3.1 A delivered request

A legal HTTP/1.1 request, arriving as these octets:

```
POST /hook%2Fadmin?attempt=2 HTTP/1.1
Host: example.test:8443
X-GitHub-Event: push
Accept:   text/html, */*
X-Example: first
X-Example: second
X-Ab: two
X-A: one
X-Hop: connection-scoped
Date: Wed, 01 Jan 2025 00:00:00 GMT
Content-Type: application/json
Content-Length: 2
Connection: close, X-Hop

hi
```

Suppose the backend observes receipt at Unix second **1750000000**. It produces
`method = "POST"`, `path = "/hook%2Fadmin?attempt=2"`, `body = [104, 105]`,
**`received-at = 1750000000`** — NOT 1735689600, which is what the `Date` field
encodes — and exactly this `headers` list:

```
[ ("accept",         "text/html, */*")
, ("content-type",   "application/json")
, ("date",           "Wed, 01 Jan 2025 00:00:00 GMT")
, ("host",           "example.test:8443")
, ("x-a",            "one")
, ("x-ab",           "two")
, ("x-example",      "first")
, ("x-example",      "second")
, ("x-github-event", "push")
]
```

#### 14.3.2 A refused request

Notation, because this vector is normative and must be reproducible: every
character below is a literal ASCII octet EXCEPT `<0xFF>`, which denotes the
single octet 0xFF. Line endings are CRLF. Written as octets, the `X-Note` field
line is `58 2D 4E 6F 74 65 3A 20 63 61 66 FF 0D 0A`.

```
POST /hook HTTP/1.1
Host: example.test:8443
X-Note: caf<0xFF>
Content-Length: 0

```

produces **400**, and the handler is not invoked. `0xFF` is legal `obs-text` in a
field value and `Str` cannot carry it, so the request is refused rather than
transcoded.

Now ADD a `Connection: close, X-Note` line while KEEPING `X-Note: caf<0xFF>`
exactly as it is. The same request then **succeeds** with no `x-note` entry,
because exclusion precedes the octet check and an excluded field never enters a
`Str`. That pair is the witness: a backend validating every field value before
applying exclusions refuses both, and fails the second.

#### What each obligation is witnessed by

| obligation | witnessed by |
|---|---|
| REQ-HEADER-NAMES-LOWERCASE | `X-GitHub-Event` arrives, `x-github-event` appears |
| REQ-HEADER-ORDER-LEXICOGRAPHIC | output order is not arrival order; `x-a` precedes `x-ab`, the shorter prefix first |
| REQ-HEADER-REPEATS-PRESERVED | `first` precedes `second` under one name |
| REQ-HEADER-VALUES-NOT-JOINED | those two remain TWO entries, not one comma-joined value |
| REQ-HEADER-VALUE-OCTETS | `Accept`'s surrounding OWS is stripped; its internal space and comma survive, so a comma inside one field line is not a separator |
| REQ-TEXT-OCTETS-ARE-ASCII | §14.3.2, both the refusal and the exclusion-precedes-check case; the request target is covered by the same rule |
| REQ-FRAMING-FIELDS-EXCLUDED | `content-length` and `connection` were sent and do not appear |
| PROTO-NOMINATION-BY-PRESENCE | **PINNED, AND NOT WITNESSABLE — by construction, not by omission.** §14.2 states that the presence and no-presence readings are behaviourally identical, so no `Request` value distinguishes them and no vector can. This is §13's UNOBSERVABLE-BUT-PINNED state: the specification chooses, says it chose, and a mutation cannot witness a distinction the model deliberately erased. The vector exercises the rule (`x-hop` is nominated and present, so it is excluded; `close` nominates no present field) without witnessing it. |
| REQ-HOST-IS-A-HEADER | `Host` appears as an ordinary `host` entry, sorted among the rest |
| REQ-METHOD-VERBATIM | `POST` crosses unchanged |
| REQ-PATH-IS-RAW | `%2F` is NOT decoded to `/`, and the query is retained |
| REQ-BODY-IS-OCTETS | `hi` becomes `[104, 105]`, not a `Str` |
| REQ-TIME-IS-DATA | the request carries `Date: Wed, 01 Jan 2025 00:00:00 GMT` (Unix 1735689600) while `received-at` is 1750000000 — so a backend reading the time OUT OF THE MESSAGE produces a different value and is caught. The `Date` field itself still appears as an ordinary `date` entry, since §14 excludes only framing fields. |

**The previous vector witnessed four of these thirteen and was not a legal
request** — it
carried no `Host`, which REQ-HOST-IS-A-HEADER calls mandatory in HTTP/1.1, so the
section's only example was a message the section elsewhere described as
impossible. It also miscounted, claiming three obligations while naming four rule
identifiers. Both were blind round 9 findings.

### 14.4 What this makes true, and what it does not

A handler may look a field up by its lowercase name and get the answer on every
conformant backend and every HTTP version. Case-insensitive lookup is therefore
unnecessary rather than merely inconvenient, and `header-first`'s case-sensitive
comparison becomes correct by construction rather than a hazard the author must
remember.

This does NOT make a handler portable in any larger sense. It fixes the value a
backend constructs; it says nothing about TLS termination, proxies that add or
rewrite headers before the backend sees them, request smuggling, or limits on
header count and size. A rewrite performed upstream of the backend is invisible
to this section by construction — §14 binds the adapter, and the adapter's input
is whatever reached it.

**The RESPONSE is deliberately not constrained.** A `Response`'s header names are
the handler's own choice, HTTP compares them case-insensitively, and a backend
MAY transmit them in whatever case its library produces. The asymmetry is not an
omission: inbound needs one canonical form because agreement BETWEEN BACKENDS
about the same request depends on it, and nothing analogous is at stake on the
way out. A handler that needs an exact outbound spelling is depending on
something HTTP does not guarantee, from any implementation.
