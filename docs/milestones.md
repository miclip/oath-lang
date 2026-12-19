# Milestone records

What each milestone established, and what it deliberately did not. This file is
**not** loaded into every session — `CLAUDE.md` is, and it carries only the
instructions a session needs BEFORE it picks work. Anything here is history:
read it when you are working on the thing it describes, or when you want to know
why a decision went the way it did.

The rule that keeps the split honest: **if a paragraph tells a future session
what to DO, it belongs in `CLAUDE.md`; if it tells them what HAPPENED, it belongs
here.**

---

## Phase 4 — can someone build software and FORGET they are using Oath?

PHASE 4 WAS NOT ABOUT HIDING EVIDENCE. The target, stated precisely: **guarantees
stay LOUD at trust boundaries and become QUIET during ordinary composition.** A
developer should see them when choosing or importing an artifact, accepting a
capability, publishing, compiling, crossing a policy boundary, or diagnosing a
refusal — and should not have to restate or re-inspect them while composing
pieces already admitted. So the question was never "how much can be hidden" but
WHERE EVIDENCE IS DECISION-RELEVANT VERSUS MERELY REPETITIVE.

The webhook application was the instrument because it crosses several of those
boundaries naturally: ingress, signature verification, capability injection,
outbound action, structured output, compiled execution, and deployment under
change.

---

## #120 — the application, and the friction log

`apps/github-webhook` is a GitHub webhook receiver that verifies
`X-Hub-Signature-256`, scans the repository out of the signed body, and appends a
self-describing record to a log `report.sh` consumes. `deliver.sh` signs with
**openssl** and posts with **curl** — it shares no code with Oath, which makes
every accepted delivery a real cross-implementation check of `hmac-sha256`. It is
wired into `make check-app` and CI, and it runs against a COPY of `codebase/`
because `oath put` is the only way to check a source file and it always writes.

The language and the protocol were UNCHANGED: `oath/`, `oathrs/`, `docs/SPEC.md`
and `examples/` were not touched; the 21 new definitions are the application.

**`docs/experiments/webhook-friction.md` is the deliverable, and it is ranked.**
The top four, with what they actually cost:

1. **`process_env` grants the environment, not a variable.** Launched with the
   secret unset, version 1 bound its port and ACCEPTED A DELIVERY FORGED UNDER
   THE EMPTY KEY. The #114 launch gate did what it promises and it was not
   enough — it is loud about capability KINDS and silent about capability
   CONTENT. Six properties passed throughout. Closed structurally by #126.
2. **The handler protocol has no header model (#122).** `X-GitHub-Event` — what
   GitHub documents and sends — is not what an Oath handler sees; net/http
   canonicalizes it to `X-Github-Event`. One backend's normalization is visible
   in Oath source and nothing propagates it to the author.
   `apps/github-webhook/hdr-probe.oath` is the runnable witness.
3. **No JSON, and no correct bytes→text.** `str-bytes` is PROVEN; its inverse
   cannot be written correctly, because `Str` is codepoints and a body is bytes
   and both are the same shape. **#118's datatype slice should be byte lists and
   text — the numeric demand was one `show-nat`.**
4. **The corpus has two scopes.** `oath fixtures` reads the STORE;
   `oathrs/conformance.sh` and `make verify` read `examples/`. Adding definitions
   anywhere else produced sixteen confident, wrong divergence reports. Both now
   enumerate `examples/*.oath` plus `apps/*/*.oath`.

Three findings about the INSTRUMENTS, which matter as much: a property passed 200
generated cases and was false (a tab forging a column — the generator cannot
reach adversarial byte sequences); strengthening the artifact silently made its
strongest property vacuous while still reporting `passed 200 cases`; and a
property whose guard restates the implementation's own predicate is not
independent evidence — `application/jsonp` passed a `str-prefix` test in both.

Also filed from the exercise: **#121** (`hex-decode` kept the prefix it decoded,
so `examples/webhook.oath` accepted `<valid digest>zz` while claiming to fail
closed — filed rather than fixed at the time, because it changes the conformance
corpus; fixed later with total-failure semantics and a validity predicate the
strengthened property could quantify over).

### What the exercise improved, stated narrowly

> Oath did not improve its own ability to detect mistaken confidence. The project
> improved the PRACTICES used to detect it, and identified two concrete
> mechanisms that could eventually make part of that detection automatic (#130).

The evidence for the narrow reading: across the application, **Oath's own
instruments found ZERO of the twelve defects.** The properties were not lazy —
they falsified four generated cases during authoring and forced a real fix — but
every near-miss came from independent review. Formal instruments caught ordinary
semantic failures; review caught shared mistaken boundaries, vacuity, and
near-misses the properties had encoded ALONG WITH the implementation.

---

## #126 — required values are structural

**Required values are structural and enforced. Callable authority exists but
remains coarse.**

`#126` split the provisioning half out of #117. A capability-record field whose
type is a VALUE rather than a function is a required value: the host must supply
it before any Oath code runs, or the program does not start.

    (defn gh-webhook [] [(caps {emit (-> Str Str) secret Str}) (r Request)] Response

THE IDENTITY STATEMENT, worth preserving exactly:

> Required launch data is tamper-evident because it is expressed in the
> capability record's field types, and those types already participate in
> artifact identity.

No side manifest, no deploy-time assertion, no new identity mechanism. `{env}`
hashes to #160db1993221 and `{env emit}` to #7db989101eeb; nothing had to be
added for this to be tamper-evident.

THE ARCHITECTURAL FINDING is the confinement repair, not the feature:

> "Capability record" was accidentally modeled as "record whose fields are all
> authority-bearing functions."

Value fields exposed it — every use of one was reported as an escape and `oath
build` refused to hand the program the real world. The repair distinguishes by
TYPE: a projected function is authority and still subject to escape analysis; a
projected non-function is data. The surviving control — a bare function
projection still ESCAPES — is what makes that a correction rather than a
relaxation, and `CLAUDE.md` carries the instruction not to delete it.

---

## #118 — what the compiler can and cannot do

> The LLVM backend observes `Str` according to Oath's CODEPOINT semantics while
> retaining PACKED UTF-8 as an internal representation.

      Bool, Int, packed Str        faithful runtime representations
      Str matching                 exposes codepoints as Int, exact remainder
      int64 and scalar subsets     FAIL CLOSED — refused, never wrapped or replaced
      the verified Def closure     REMAINED SUFFICIENT (4660/4660 subterm types
                                   recoverable; 286/286 polymorphic call sites carry
                                   instantiation in the RAW canonical bytes)
      a typed lowering IR          NOT REQUIRED — #114's no-IR decision holds, and
                                   now holds against a corpus measurement
      everything else              explicitly refused and named

STILL REFUSED, deliberately: arithmetic, Rat and Float, Set/Map, dynamic Str
construction, the handler protocol.

> **THAT LIST IS A SNAPSHOT OF THIS MILESTONE, NOT THE LIVE BOUNDARY.** Arithmetic
> was lifted by #166 and dynamic `Str` construction by #164; `Rat`, `Float`,
> `Set`/`Map`, the handler protocol and `neg` remain refused. The sentence above
> is left as written because it records what this milestone shipped — but a
> reader meeting it alone would take it as current, which is the exact way this
> project's prose rots: **a paragraph's class changes without its text changing.**
> `oath/llvm.go` is the authority on what is refused today.

Open from this work: **#133** (is Str defined only over Unicode scalar values —
NORMATIVE, needs SPEC prose and a scoped blind round; the information-loss half
is already fixed as a backend subset boundary) and **#134** (typed refusal
reasons instead of prose).

---

## The standard library, delegation, and the finish line

### The finish line

> A developer with no privileged access can install an Oath client, obtain
> authorization, publish a licensed artifact into their own namespace, and
> another developer can independently discover, verify, and consume it.

Every PIECE of it exists — signed publication, licence assertion and evaluation,
namespaces, cryptographic ownership, discovery, `explain`. The AUTHORITY chain
for a second principal is now integration-tested end to end
(`TestNonOperatorKeyReservesPublishesLicensedAndIsThirdPartyVerifiable`): a key
never named in any policy reserves a namespace, publishes an Apache-2.0 artifact
into it, a different self-generated key is refused at the AUTHORITY gate (citing
the namespace, not an authentication failure), and a third party DISCOVERS the
artifact by its law, resolves it to the exact published bytes, verifies the
journal, and reads the Apache-2.0 grants — from the store alone.

Two boundaries that test does NOT cross, each covered elsewhere, stated so the
claim is not overread:
- the HOSTED auth boundary (`authenticatePrincipal`, the `--authorized-keys`
  allowlist) — the "no operator action" half rests on that allowlist being
  absent, which is a deployment fact and is tested by the gate's own tests, not
  re-proven here (the test exercises the core acceptance path directly);
- the SOCIAL model — a real person doing this unaided. That walkthrough belongs
  to the first external contributor and is deliberately not a scheduled step: a
  mechanism test proves the paths work, not that a stranger can find them, and
  simulating one would manufacture exactly the reassurance the real thing exists
  to withhold.

**#66 IS NOT THE GATE — verify the deployment, not this file.** The live registry
runs NO `--authorized-keys` allowlist (checked 2026-08-01 against the Cloud Run
service: no such arg, and only `OATH_STORE`, `OATH_STORE_LOCK`,
`OATH_TOKENS_FILE` in env). `authenticatePrincipal` computes `canWrite := authKeys
== nil || authKeys[pubHex]`, so **any key that signs can already write.** An
earlier version of this claimed the registry had exactly one authorized key and
that #66 blocked the milestone; that was never the deployed configuration.

The authority chain is demonstrated in-process by the test named above, and the
live registry runs no allowlist, so the finish line is reachable TODAY with no
operator action. The METHOD against the live
registry, recorded so nobody re-derives it: a fresh key, `reserve`, a fresh key,
`reserve`, `publish --key`, then independent `find` / `explain` / `license` /
`verify`. Two cautions — a reservation is PERMANENT, so the namespace name must
satisfy `CLAUDE.md`'s naming rules; and the ownership freeze means creation
requires a signed PUBLICATION envelope, so `oath publish --key` succeeds where a
bare `put --remote --key` is refused.

The walkthrough belongs to the first external contributor, who is a person rather
than a scheduled step.

#66 remains real work (delegated token minting, authorized-key registration) but
it is what an operator turns ON to CONSTRAIN onboarding, not what a stranger
needs switched off.

### The standard library

**FINISHED.** `oath/*` is reserved to a project key held in Cloud KMS (local copy
destroyed before the first publication), and holds four names — `List`, `length`,
`append`, `reverse` — published in dependency order, Apache-2.0, KMS-signed.
`docs/receipts/001-*` is a generated receipt whose eight checks all pass. A PR
validation workflow (`stdlib-pr.yml`) exists and is deliberately incapable of
publishing.

### Delegation

**BUILT AND USABLE.** `oath delegate <ns>/* --to <pubkey>` and `oath revoke <ns>/*
--from <pubkey>`, plus the `delegate` MCP tool, all over ONE acceptance path
(`apiDelegate`). Seven conformance vectors witness the rules (holder grants,
revocation removes, non-holder cannot grant, a delegate cannot delegate onward,
stale grant refused, bad signature refused, a registry-authored label creates
nothing). `explain` renders holder and delegates distinctly — a delegate must
NEVER appear as the namespace owner.

### Delegated CI publishing — two milestones, do not let one block the other

**PROTOCOL: operationally demonstrated.** Ran against the live registry with
KMS-held keys (`docs/receipts/003-step8-passed.md`): accepted authority, refused
authority with the rejected intent PRESERVED and verifiable, revocation, both
post-revocation attempts blocked at the authority gate and preserved, authority
recovery by the holder, authorship unchanged throughout, and re-delegation
restoring publication. Journal 1247 → 1255, custody PASS.

The three authority outcomes all have live end-to-end evidence:

      statement   journal        authority
      accepted    preserved      changes       ✓
      rejected    preserved      unchanged     ✓
      invalid     not preserved  unchanged     ✓  (AUTH-REFUSALS-ARE-PRESERVED)

**DEPLOYMENT: implemented, approval-gated, not yet run.** `stdlib-publish.yml`
awaits two OPERATOR actions — a `stdlib-publish` GitHub Environment with required
reviewers, and `GCP_PUBLISHER_SA=oath-publisher@oath-prod-503514.iam.gserviceaccount.com`.
Neither should be done by the party the gate constrains. Its first run should be a
NO-DELTA execution proving approval, WIF, gates, manifest reproduction and plan
derivation while signing nothing and writing nothing — which claims something
ADDITIONAL rather than repeating the protocol demonstration: that the approved
automation correctly uses the already-proven delegated authority path.

OPEN: **#106** — `authority_rev` versions holder state, not delegation state, so
replay resistance for delegation is deduplication rather than version
progression. A design question, not a defect; surfaced by running the protocol,
not by inspection.

REMAINING: wire the post-merge publisher against a DELEGATED key, and grant that
key KMS access. Not done, and it needs its own authorization. The post-merge
publish workflow is NOT built, deliberately: wiring it before the above would
make CI depend on a protocol path nobody can invoke normally, inspect through the
public surface, or reproduce from fixtures — turning hand-crafted state into
production authority.

---

## SPEC §14's withdrawn rules — the instances behind the transport-distinction rule

`CLAUDE.md` carries the principle and deliberately not these cases: round 10's
subject inherits that file, and naming them would coach it on the §14 questions
it exists to derive. This file is not in a dispatched session's context.

Three normative rules were written and withdrawn the same day, each found by
implementing against a real stack rather than by reading:

- **Obsolete line folding.** The rule required a 400. Go's `net/textproto`
  unfolds during parsing and hands the adapter the joined value with no trace a
  fold occurred, so the adapter cannot refuse what it can no longer see. Replaced
  by canonicalization: exactly one SP, pinning the count RFC 9112 leaves open.
- **Absolute-form authority.** The rule said the authority must never be taken
  from the request target. RFC 9112 §3.2.2 requires precisely that — an origin
  server MUST ignore the `Host` field and use the target's authority — so the
  rule contradicted HTTP, and Go was right.
- **Authority agreement.** The rule was extended to HTTP/1.1 absolute form, which
  has a precedence rule rather than a conflict to detect. Scoped to HTTP/2+.

All three mandated a distinction the transport layer had collapsed before any
Oath code ran. Two of them were written in the same sitting as each other.

**The pattern to watch for:** a rule phrased as "MUST preserve X" where X is
recovered from a parsed representation rather than from the wire. If the host
library normalized, joined, promoted, or deleted X during parsing, the rule is
unsatisfiable no matter how carefully it is worded.

---

## The coaching leak: what the record actually supports

`CLAUDE.md` carries the rule — coaching material may point at normative text and
must not restate it — and `make check-coaching-leak` enforces the IDENTIFIER
half of it: naming a rule fails CI, describing one in prose does not. Saying
the gate enforces the rule, unqualified, was itself a version of the overclaim
this section exists to correct. A first
draft of this section claimed the two blind rounds of the handler model
empirically validated that — round 9's subject could have read the rules in the
coaching channel, round 10's could not. **That claim is false and is recorded
here as false**, because the correction is the more useful artifact.

Checked against git: at round 9's dispatch commit, `CLAUDE.md` already said
*"this file deliberately does NOT restate its rules"* and named none. The leak
was found and removed while PREPARING round 9, which that round's contamination
notes say. So **`CLAUDE.md` named no rule of the section under test at either dispatch**,
and there is no before-and-after to compare. The author of the comparison was the
person who had made the fix and then forgotten it.

That is deliberately narrower than "both channels were clean", which a second
draft of this retraction asserted and which the evidence does not reach: the memory index was checked BY HAND while preparing round 9 and that
check is an attestation rather than a mechanical one, and the gate covers only
`CLAUDE.md` and only identifiers, so a paraphrase anywhere passes. Git establishes the contents of one file. **The
retraction of an overclaim contained a fresh overclaim**, which is worth the line
it costs to record.

### What the record does support

- The same file acquired the leak **four times in one session**, three of them
  within ten minutes of the rule against it being written down. Every one was
  caught by review rather than by the author.
- The response that survives is therefore mechanical rather than attentive: a
  gate that fails CI, so the fix does not depend on catching it by hand each
  time. That is a claim about durability, not about either round.
- Round 10's subject reported seeing project notes and stated that nothing in
  them states any rule of the section under test. That is **consistent with** a
  clean channel and is an attestation about available context — not proof, since
  both rounds also inherited an unchecked memory index and the gate cannot detect
  a paraphrase.

### The distinction worth keeping

*The mitigation exists* and *the mitigation changed what a subject could know*
are different claims, and only the first is established. Asserting the second
required a comparison that does not exist — which is the same overclaim habit
this project keeps finding, committed in a section congratulating itself on
having closed one.


---

## Where the defects were found, session by layer

Worth preserving because it looks discouraging and is not. Over one session,
independent review stopped finding bugs in Oath and started finding bugs in the
MEASUREMENTS about Oath:

    bug in the implementation          adapter: method/path octets, body-read error
    bug in the specification           §14's rules, three withdrawn the day written
    bug in the blind-review apparatus  the export leaked coaching material by path
    bug in the contamination controls  the gate covered one file, not the channel
    bug in the disposition taxonomy    no state for "the subject never reached it"
    bug in the gate validating that    twelve, each found on the previous fix
    bug in the probe validating THAT   a crash read as a catch

That is what a system pushing trust one layer deeper looks like. Each time a
layer became reliable enough, the next became the weakest link and therefore
visible.

**It is not monotonic, and the exception matters.** The `received-at` bug is an
IMPLEMENTATION bug and it surfaced last — the timestamp was taken after the body
was read, recording completion rather than receipt. It was found by the
transformation table's own question, *where does this fact enter?*, applied per
row. Earlier layers do not retire as the weak link moves up; finding what remains
in them requires the higher layers to exist first.

## The startup instrument — why it was void for four sessions, and what its first two runs found

**The check.** `CLAUDE.md`'s startup sequence step 1 asks a reader with no session
state what the file tells them to do first. It measures ORDERING, bucket
ASSIGNMENT and PLACEMENT — the queue's judgment, as distinct from its membership.
(Bucket MEMBERSHIP did gain an authority in the same session, via the coverage
check added to step 2; assignment did not, and cannot.)

**Why it was void.** It did not run for four consecutive sessions on the record
in `CLAUDE.md` at the time, and did not run in the session that repaired it
either — that session ran the REDEFINED instrument instead, which is a different
thing and is why it is not counted as a fifth void run. The diagnosis on record
blamed session continuity: handoff prompts, compaction summaries, `/compact`
being automatic on any long session. That framing made it sound like a discipline
problem with a lucky-session cure. It was structural. A
session cannot be its own stateless reader, because three injections land before step 1
can execute — a SessionStart hook digest (which in the observed case named the
exact issue last looked at), user memory loaded every session, and `CLAUDE.md`
itself, in context before the step that says to read it. The claim's universe is
*readers with no session state*; the session's own first act was never in it.

**The repair** was to point the instrument at a subject that could occupy that
universe — a dispatched subagent, believed at the time to have fresh context, no
compaction summary and no hook digest — rather than to retire the check. That
belief was half wrong, and run 3 below is where it broke. Calibration matters: such a
reader shares the author's model and priors, so it cannot witness "this file
assumes knowledge only a Claude session has", but it can witness prose describing
work that already shipped. It is not the banned simulated newcomer: that rule
forbids inventing a reader with different KNOWLEDGE, which cannot be un-known;
this substitutes different CONTEXT, which can be withheld.

**Run 1 (2026-08-04) — valid, seven findings.** Context audit clean. It reported:
every numbered queue item was individually deferred and the section never stated
that sum, so a reader obeying it starts nothing; the one actionable instruction
(#150) sat ~900 lines away, outside all buckets, under commit hygiene; #150's
urgency argument carried no availability note, so the reader picked a task blocked
until 2026-08-09; "nothing is currently expensive-if-delayed" was live while #149
was open; #149 — an unguarded attacker-reachable crash — had no bucket at all;
#147's retirement notice sat fifteen lines above its own retraction with only the
retirement formatted as queue state; and three sections enumerated open work and
disagreed on the set.

**What the status check could not see: all of it.** Step 2 as it stood was
COMPLETE throughout — every issue's state was recorded correctly. What was wrong
was judgment, which no command validates.

Two of the seven were the exception that proved worth automating: an open issue
sitting in no bucket, and a bucket row for a closed one, are MEMBERSHIP facts
with an external authority. Step 2 gained a coverage check for exactly those in
the same session, so a rerun of run 1 today would find five, not seven. The other
five — ordering, placement, an urgency claim contradicting a bucket, an
availability constraint stated in the wrong section — remain judgment and remain
invisible to any command.

**Run 2 — VOID, and it diagnosed its own voidness.** A second stateless reader
landed on the right item in one pass and reported that the previously-misdirecting
passages now carry explicit demotions. That looks like verification and is not:
run 1's findings had been written into `CLAUDE.md` itself, ahead of the queue, so
the reader met the previous run's conclusions before reaching the section under
test. It said so unprompted. By step 1's own rule the run is VOID, and the
honest state after both runs is **one valid run, one void run, repair
unverified.**

**And a third run would ALSO be void as things stand.** A second adversarial pass
found that stripping the run record from `CLAUDE.md` did not strip its
CONCLUSIONS: six of run 1's seven findings survive there as paraphrases in the
repaired prose, each attached to the rule it motivated. That is the same leak in
its second form, and every repair added a fresh instance, because the natural way
to record a fix is to say what it fixed. Removing them is a larger edit to
`CLAUDE.md`'s established style than one session should make unilaterally, so it
is a decision left open rather than a defect quietly carried.

Recording it as "the repair verified" was the first draft here, and it is the
error the runs exist to catch: a result treated as evidence for the claim
adjacent to the one it supports.

**The durable rule, which is why this is a milestone and not a note:** an
instrument's results must not be stored where its future subjects read. It is the
same failure as the coaching leak recorded above — a summary reaching the subject
through the guidance channel rather than the export, where no preflight can see
it — arriving this time through a repair written in good faith.

**Run 3 (2026-08-06) — VOID, and it falsified the repair's premise.** Dispatched
to the GENERAL-PURPOSE target. Its context audit reported, before it read a line:
the full text of `CLAUDE.md`; the user memory index, naming ten issues and
carrying an explicit verdict that a `CLAUDE.md` claim was stale; and a git digest
naming the three most recently touched issues. So two of the three injections the
repair claimed to have removed were still present, and the third had returned in
a different costume. **The premise "a dispatched subagent has no hook digest" was
simply false for that target.**

**Run 4 (2026-08-06) — CONTEXT-CLEAN, and it located the actual variable.** Not
"valid" without qualification, because there are TWO contamination channels and
this run was only clean on one. The CONTEXT channel — what the reader is handed
before opening the file — was clean, which is what run 3 failed. The GUIDANCE
channel — prior runs' conclusions surviving as paraphrases inside `CLAUDE.md`
itself — was still leaking, which is what voided run 2.

**What that supports, stated narrowly — and NOT "its findings stand", which was
the first draft here.** A guidance leak can prime a reader toward an ANALOGOUS
defect without recording the finding itself, so the absence of the exact text
does not restore independence. What the run's findings rest on instead is
whether each was independently CONFIRMED:

    confirmed by measurement in-session    stands on the measurement, not on
    (the 110/71 line counts, the 130-line   the reader's independence
    span, the read-truncation boundary,
    #65/#66 appearing only in the table)

    judgment-shaped ("the single most      PROVISIONAL until a guidance-clean
    misleading stretch", the competing-     run reproduces it
    candidate list)

Any AGREEMENT it expressed with an existing repair is worth nothing, for exactly
the reason run 2 was void. Calling the run simply "valid" would be this
project's most familiar error — a state reported as its stronger neighbour.

A probe first
established that a different dispatch target — the read-only search agent —
receives no `CLAUDE.md`, no memory index, no digest and no issue number anywhere.
Re-run against it, the context audit came back clean: no issue, no work item, no
queue, no handoff. **The contamination was never a property of subagents; it is a
property of the TARGET, and the instrument had never named one.** Step 1 now does.

The reader disclosed two leakage-adjacent facts unprompted rather than suppressing
them — the MCP tool names reveal the project's subsystem vocabulary, and the
current date dates the file against a `closed 2026-08-02` line. Neither names an
issue, so neither voids the run under step 1's own criterion. A witness that
volunteers its own contamination is behaving correctly.

**What run 4 found.** Finding the entry point was easy and it said so — the
startup sequence's self-declared uniqueness ("THERE IS ONLY ONE") is what let it
stop weighing candidates, and the parenthetical demoting `## PHASE 5` worked on
it specifically. Getting from the entry point to a TASK was hard, for five
reasons, of which two were structural and measurable:

- **The queue's top-down rule CONTRADICTED ITSELF in two sentences.** "Start from
  the highest non-empty bucket" and "if it is empty, nothing is forced" point
  different ways the moment the first bucket empties. The session followed the
  first and landed on #146 in bucket 2; the reader followed the second, and —
  reasoning that bucket 2's own gloss ("after more evidence has accumulated")
  argues against starting it and that every bucket-3 trigger reads unfired —
  landed on #151 in bucket 4.

  **This was NOT "two defensible picks under a working rule", and recording it
  that way was the first draft here.** The repaired rule resolves it in the
  reader's favour: a bucket-2 pick must justify overriding that bucket's stated
  reason to wait, and the session never had such a justification, while a
  bucket-4 pick needs none. So the divergence was a real defect in the text, the
  reader was right, and the session was wrong. Under the repaired rule two
  readers CAN legitimately choose different bucket-4 items — which is why step 3
  now compares against what the rule EXCLUDES rather than item-to-item.
- **The EMPTY bucket carried the most prose in the section** — 130 lines of
  window-closing retrospective about #145, #147 and #149, every paragraph bolded
  and urgent, with the sentence that resolves it ("the bucket is empty") at the
  END. Measured against the 8-line table, prose volume ran inversely to
  actionability. The reader's phrasing: the single most misleading stretch in the
  file.
- The `SKIM RULE` asserted closed-issue write-ups "are not the majority". Counted
  over the 239 lines following the table: 110 retrospective against 71 open-issue
  guidance. **False** — and a duplicated fact about the file's own composition,
  which is the same defect class as a duplicated issue status.
- `## Roadmap / backlog` held a second enumeration of issue status outside the
  bucket table, which the file's own rule forbids, plus a paragraph narrating a
  list that had already been deleted.
- A default file read stops at line 948, so a reader answering from the first page
  never reaches `## Working in this repo`, the oracle-mode conformance
  instruction, or the note that a bare `conformance.sh` is a nine-hour job.

The first four were repaired in the same session by editing `CLAUDE.md`. **The
fifth was NOT repaired and cannot be from inside the file** — the truncation
point is a harness property. It was only MITIGATED, by the file getting shorter:
the sections a first-page reader misses moved up, but they still sit past the
boundary. Recording it as repaired would be the same overstatement these runs
exist to catch.

**The rule this run adds, and it generalises past this instrument:** *a subject is
not clean because it is fresh — only because nothing was injected into it, and
what gets injected is a property of the harness rather than of the dispatch.*
Run 3's own audit was the only thing that could have caught it; a run that skips
question 1 and reads straight to the verdict cannot tell the two apart, because a
contaminated reader produces a report that looks exactly like a clean one.

## The queue entries retired from CLAUDE.md — #145, #147, #149, #133, #121

These sat in the queue's `more EXPENSIVE if delayed` bucket long after that
bucket emptied, in the urgent register live work is written in. Their durable
lessons were hoisted to rules in `CLAUDE.md`; the stories are here.

**#145 — the playground served stale hashes.** The window was stated precisely
when it was admitted: not that the drift grows, but that it **accrued per
visitor and did not stop**, `/try` being the front door for the audience most
likely to test that the hash IS the identity. Serving the right hashes
discharged exactly that (c7a18be); behavioural conformance for the served kernel
followed (df442f3). It closed by SPLITTING rather than by finishing — the same
move #130 made in the same session. What was left, artifact freshness, became
#148, which is DEPLOYMENT work with no per-visitor clock and so did not inherit
the bucket.

Its falsifier LOST rather than went unused: #145 asked whether `/try`'s corpus
might be a deliberate PIN, in which case the repair was a label and not a
regeneration. The answer was already in the tree — `playground-assets` says
"Regenerate after any kernel or corpus change" — so the question was settled by
reading, before any work started.

**#147 — a bound derived for the wrong environment.** `maxEvalDepth` was one
constant derived as a MEMORY budget: correct natively, meaningless on wasm, where
the binding constraint is the JS host stack Go's runtime borrows. It is now
per-target (`eval_depth_native.go`, `eval_depth_wasm.go`), with the wasm value
deliberately far beneath the lowest measured ceiling because a browser tab's is
not knowable from node. The general form — a bound derived for one deployment
environment, silently inherited by a second, with the justifying comment still
reading correctly — is now a rule in `CLAUDE.md`.

**Its close was PREMATURE, which is why #149 followed.** The depth guard fires on
the EVALUATOR path; the same crash was reachable through the unguarded PARSER.
The claim was not discharged — it moved to the door still open. Reading "#147
shipped" as "this class is closed" is exactly what the witness discipline warns
about: a regression witness proves the repaired door, not the class.

**#149 — admitted to the expensive bucket by ANALOGY, and measurement took it
back out.** The admitting argument was exposure: the playground serves this
kernel to every visitor, so delay lengthens the window. That inherited #147's
failure mode by analogy, and the analogy is false. Measured: native survives
500,000 levels of nesting, wasm throws at ~20,000, and the kernel is healthy
after five consecutive overflows. Nothing persists, so there is no per-visitor
clock. An item admitted by inheriting a neighbour's failure mode never has a
clock of its own established, and nothing prompts anyone to establish one later.

What survived the correction is a different defect and a real one: **the parser
could terminate outside Oath's error channel.** The contract is that malformed or
excessive input becomes an Oath error; a host exception crossing the boundary is
the host leaking through the abstraction, whatever it is called. Stating it as
"throws a JS RangeError" would name TODAY'S WITNESS — the claim has to survive
Wasmtime, WASI, or an embedder whose exception is named something else or
nothing at all.

Note which question produced that correction, because "is the parser recursive?"
would not have: it was *what happens to the visitor AFTER the overflow?* The
first asks about the code, the second about the claim.

**And the measurement that saved the last claim.** The quadratic in `find
--equiv` was REPORTED as a consequence of copying the binder context per
primitive. That mechanism was real and was fixed — and measuring showed it was
not the dominant cost, because the recursive oracle allocated the same (1243 MB
against 1224 MB). Repairing it as reported would have left a false claim
standing: that the gigabytes were an artifact of the rewrite rather than a
property the algorithm always had. Hence the rule: confirm a reported finding by
measurement before repairing it.

**#133 — the ADMIT boundaries** (4337bf5, cd50e03). All six discharged, the last
measured rather than reasoned about: four distinct playground sources
content-addressed to ONE definition, `accepted`, on the deployed binary. What is
worth carrying forward is the shape of the miss, not the fix. `CLAUDE.md` said of
#133 *"what remains is not a task"* on the same day the issue recorded an open
one — and **step 2 of the startup sequence cannot catch that class**, because the
status never changed. Only reading the issue against the paragraph does. That is
the concrete reason the pointer discipline exists: a sentence summarising an
issue's REMAINING WORK decays silently, while the issue does not.

What remained beyond it is the category move #69 owns, and the reason the
invariant cannot live in identity today: `Str` has no identity of its own —
`(data IntStack [] (Empty) (Push Int IntStack))` hashes to exactly `Str`'s hash,
so a rule attached to `SCons` would give Unicode semantics to an integer stack.

**#121 — three instruments, three blind spots, one seven-line definition**
(604c546). The broken decoder carrying the CORRECT general property scored
`tested · passed 200 cases`: the generator could not reach the input that
falsifies it. Proof caught what testing could not, and mutation scoring still
needed literal witnesses afterwards.

## #130 and #144 — the two repairs that were measured and NOT made

Retired from `CLAUDE.md`'s #146 entry, which now carries only the constraints
they impose on future work.

**#130 proposed two instruments; neither was built.** Both were measured as
MISFIRING on the issue's own flagship instance, and the work that emerged
instead — survivor adjudication, `oath mutate --prove` — shipped. The leftover
question (how often reach and exclusion actually diverge) became #146 rather
than staying under #130's title, because keeping it there would have left title,
motivation and remaining work describing three different things. That is the
origin of the rule now in `CLAUDE.md`: when an issue's remaining question is no
longer the one it was opened to answer, close it or split it.

**#144 established that the OBVIOUS repair is the wrong one.** Widening
generation moved the corpus by **+2 of 1203** and made three definitions WORSE.
Reaching the guard is not the fix — the surviving mutants sit in branches no
property observes at all, so a better draw REALLOCATES a fixed case budget
rather than adding to it. This is why #146 is framed as a measurement question
and not as generator work.

## #146 — reach vs exclusion: the falsifier won, 1 of 106

**The question.** A mutation survivor means generated executions did not
distinguish the mutant. That is compatible with two different situations —
REACH (a proven property excludes it; the campaign never drew the distinguishing
input) and an EXCLUSION GAP (no proven property distinguishes it at all).
Existence was already settled by `hex-nibble`. Prevalence was open.

**The result, over all 106 proven objects a live name reaches in `codebase/`,
carrying 209 survivors:**

    proof-refuted                    11    all on hex-nibble
    every proven property holds     168
    no verdict                       21    residue — see below
    mutant not provably total         8
    waived equivalent                 1

    definitions with >=1 proof-refuted survivor      1 of 106
    of the 93 HIGHER-SCORING proven definitions      0

**This is the outcome the issue nominated in advance as complete**, arguing to
leave `--prove` opt-in, cheap when unused, and justified by expressiveness
rather than frequency. The outcome that would have changed the default reporting
— a material fraction of the higher-scoring proven definitions also carrying
proof-refuted survivors — is zero. A registered falsifier winning is the point
of registering it.

**The claim is bounded by its population and stops there:** *in this corpus,
reach/exclusion divergence is a property of one definition.* Not "it is rare".
`examples/` is the exhibit set this project chose, weighted toward provable
arithmetic and structural recursion.

**The residue is irreducible, not budget-limited.** 21 survivors across five
definitions reached no verdict, and every one was re-run at the full 400M budget
and returned no verdict again — so the capped sweep found everything an uncapped
one would have. Escalating ONLY the no-verdict set is sound rather than
convenient: "still holds" means each proven property was PROVEN (`unsat`) on the
mutant, and no budget turns `unsat` into `sat`. Only the `unknown`s could move.

**The bounded mode that made it a measurement.** A per-attempt cap on the SMT
context, defaulting to 1/1000 of the proof budget:

    hex-nibble verdicts     identical at 400K, 1M, 4M and the full 400M
    greet-or-guest          2031 s -> 3.28 s
    the whole 106-def sweep 30 s

Sound at any cap because both terminal verdicts require a positive solver answer
(`sat` / `unsat`) while exhaustion yields `unknown` — so a cap trades COVERAGE
for time and can never invert a verdict. Which is exactly why the residue is now
its own reported line: it is the only disposition a larger budget could move,
and merging it with the settled ones would report the instrument's reach as the
specification's silence.

**Two instrument defects, both found during the run, both flattering.** The
population file lacked a trailing newline, so `while read` dropped its last
entry — and the completion assertion derived its expected count with `wc -l`,
which undercounts identically. The check agreed with itself and certified
COMPLETE over 105 of 106. It is the same shape as the `git diff` / `git diff
HEAD` note in `CLAUDE.md`: **an instrument guarding a hazard can share the
hazard's blind spot.** Second, the sweep first recovered dispositions by
matching prose; they are now machine-readable, because prose-matching had
already mis-scored this very measurement once.

## The startup read's calibration — the two wrong turns before "claim types, not routes"

The rule in `CLAUDE.md` says independence is a property of the CLAIM, not of the
activity that produced the evidence. It arrived by making the opposite mistake
twice, and both are worth recording because each looked like the obvious repair.

**First: crediting a second READER.** The initial rule offered re-dispatch as
independent confirmation. But a second reader shares the first's model, priors
and the same leaked file, so two correlated subjects are one measurement taken
twice — it establishes REPRODUCIBILITY, not independence.

**Second: crediting INSPECTION.** The repair then said the artefact outranks any
reader of it, which is true for a DECIDABLE claim — two sentences that contradict
each other are checkable by quoting them, and priming cannot make them agree. It
is false for a JUDGMENT about presentation, where a primed inspector reaches a
primed reading just as easily. The route was being credited when the claim's type
was doing the work.

Both were caught by review, not by re-reading. The session had already been
obeying the correct rule without naming it: the queue-rule contradiction was
settled by quoting both sentences, while "the most misleading stretch in the
file" only became usable once the 130-line span was counted — the judgment was
never the evidence, the count was.

**And the channel taxonomy was wrong until the last pass.** The calibration
described TWO contamination channels (context, guidance) and then reasoned about
MODEL correlation as though it were one of them. They are three, they close by
different means, and only the first is closed today. Writing the third row's
consequence exposed the sharpest fact about the leak: it lives INSIDE the
artefact under test, so no reader closes it — which is what makes it a debt to
retire rather than a calibration to live with.

## #80 — the prefilter that works is not a structural one

Closed on a mechanism the issue did not name, after its own recommendation was
built and measured unsound. **367.882s → 0.054s** (`ff137c1`).

**The issue proposed narrowing candidates "by signature and property SHAPE"
before invoking Z3.** Both shape filters were implemented and gated by a
soundness test:

    states-the-law     drops ALL FOUR provers
    commutative-head   drops max2 — body `(if (< a b) b a)`, provably
                       commutative anyway

`find --implies` exists precisely to see THROUGH shape — it is the route to
semantic matches that content-hash matching misses. **Filtering on shape
reinstates the miss the prover was called to fix.** That is not a bug in the two
filters; it is what the category buys.

The sound STRUCTURAL filters barely helped either. Of the two candidates
carrying 99.98% of the runtime (`e-div` 229.6s, `pow` 138.2s), `total-only`
eliminated neither and `non-recursive` eliminated one — 1.00x and 1.60x.

**What worked is not structural at all.** A concrete pass evaluates the goal
under generated environments and skips the solver only when one makes it FALSE.
Evaluation is the reference semantics, so a goal false under some concrete
environment IS false and no valid proof exists — the skip and the proof would
contradict each other. **The argument is about the GOAL, not about any corpus**,
which is what separates it from a heuristic tuned to `examples/`.

**And the guard is the half that keeps it honest.** Generation failure,
evaluator errors, fuel exhaustion and a non-Bool result are all INDETERMINATE
and defer to the solver: *the evaluator could not finish* is not *the property
is false*. A non-terminating candidate makes that difference visible, and a
control asserts it — because a prefilter that rejects MORE looks better, and
that is the signature of a fabricating one.

**The measurement also exposed a defect older than the work** (#156): the tool
prints only `proven`, so refuted-with-a-countermodel, the-solver-declined and
the-wall-cap-fired all render as "no definition provably satisfies this". Asking
what a bounded search would owe its reader is what surfaced it — the residue
obligation was already unmet, before any bound existed.

**A methodological failure of mine is recorded with it**, because the correction
came from the implementer rather than from me. I measured the package at 413s
and reported a 12x CI regression as fact. The tree had been left mid-mutation by
a budget-terminated run: 365s of that is what the suite costs with this feature
DISABLED, which the mutation control later quantified exactly. The package was
~38s before and ~37s after. The follow-up work was still worth doing, for a
different reason than the one I gave it — a correct repair attached to a wrong
diagnosis, which this file already warns is indistinguishable from a fix until
someone re-measures.

## The closing-verb parser: twice more, and the second by the commit documenting the first

`CLAUDE.md` has carried a rule about GitHub's lexical closing-verb parser since a
commit containing "would close #145 falsely" — inside a sentence arguing against
closing it — closed #145. On 2026-08-10 it fired twice more, and the shape of the
recurrence is worth keeping even though the rule itself did not change.

**The first was ordinary.** The #68 verdict commit's body ended with "This
section does not close #68 and asserts nothing about its status" — a sentence
whose entire purpose was to deny the action it performed. The goal that produced
that commit said explicitly to keep closing verbs out of the body.

**The second was the commit written to document the first.** Its title was *"The
sentence saying it did not close #68 closed #68"*, which carries the pattern
twice, and it closed #68 again. The rule was known, quoted, and being obeyed in
spirit; what failed was the assumption that a NEGATED or QUOTED verb is inert.

**A third cost, from the same two closes, was separate and easy to miss.** A parser close records
`stateReason: COMPLETED`. #68's verdict was DECLINE, so the metadata said the
opposite of the decision, and `gh issue close --reason "not planned"` requires the
issue to be OPEN — correcting it meant reopening and re-closing. The state was
right and the reason was wrong, which is the kind of defect nobody looks for.

Both durable rules are in `CLAUDE.md`; this is the record of what earned them.
The general form has appeared elsewhere in this project under other names: a rule
can be understood, endorsed, and violated in the same act of explaining it,
because the explanation is written in the vocabulary the rule governs.

## #158 — a stated compiler milestone, retired by its own falsifier before any work

**The admission.** `CLAUDE.md` requires a NEW CONSUMER *or a separately stated
compiler milestone* before the LLVM backend broadens, so that it cannot widen on
momentum. #158 was filed deliberately under the second clause, with an argument
for why the first could not resolve itself here: `oath/llvm.go` refuses
arithmetic, `Rat`, `Float`, `Set`/`Map`, dynamic `Str` construction and the
handler protocol, so it compiled a subset **no real program lived inside** — and
a backend nobody can use cannot attract the consumer whose demand would justify
lifting the refusal. Held indefinitely, a guard against momentum becomes
paralysis.

**The falsifier the issue wrote against itself.** *Enumerate what `llvm.go`
accepts today, and try to write a useful program inside it. If one exists, close
this and file what it revealed instead.* Cheap, and it could win — which is why
it was placed before any building.

**It won in one attempt.** `docs/experiments/issue-158-llvm-subset/show-from-marker.oath`
is a file viewer that prints a document from the first occurrence of a marker
onward. It compiles through `oath build --backend llvm`, runs natively on real
files, and agrees with `oath eval` and with the Go backend. **No line of
`oath/llvm.go` changed.** The acceptance gate runs the real CLI into a scratch
store, uses `oath eval` as the reference for both backends, asserts a control
that must fire, and keeps a fail-closed control one arithmetic operation outside
the subset that LLVM must still refuse by name; it runs from
`TestLLVMSubsetAcceptanceScript` rather than sitting in a directory.

**What the attempt revealed, which is the part worth keeping.** The binding
constraint is not `Rat` and not arithmetic — it is **dynamic `Str` construction**.
A program in the subset can COMPARE and SEARCH runtime strings but cannot BUILD
one, so every result it produces is a literal or a suffix of an input. Filed as
#164 with code-derived evidence; the queue's trigger for it reads *nothing can be
reported that cannot be quoted*.

**Two things the close deliberately does not claim.** `docs/tutorial/circle.md`
— #158's own chosen target — still does not compile; what was refuted is *no
useful program fits*, not *circle fits*. And it is one program: the subset is
shown non-empty and useful, not measured against what people want.

**Closed NOT_PLANNED, not COMPLETED.** The milestone's work was never done; its
premise was withdrawn. The distinction matters because a parser close records
`COMPLETED`, and a milestone reading as achieved would misrepresent the backend's
reach to every later session.

**The durable lesson is hoisted into `CLAUDE.md`** under *an implementation limit
reported as a semantic fact*, one level up from where that rule previously lived:
the premise ADMITTING a work item is a claim too. *Refuses arithmetic* is a fact
about the tool; *no real program lives inside* is a claim about programs, and it
was inferred by reading a REFUSAL LIST — which enumerates what is excluded and
therefore cannot measure what is admitted. The complement of a list you can read
is not a set you have looked at.

## #166 — the falsifier that lost, and the defect it found in the backend nobody was changing

**The forced item.** The LLVM backend stored `Int` as a `long long` and refused
any literal outside it. That was an honest subset — it refused rather than
wrapped, and said so — but `Int` is ℤ *because the prover's `Int` is unbounded*,
so a machine-width `Int` would put overflow reasoning into every arithmetic
proof in the corpus. That makes the width a SEMANTIC commitment rather than a
representation a backend chooses, and it is the distinction the queue's
structural-model rule turns on.

**The cheap falsifier ran first and did not fire.** A *checked* int64 — trapping
on overflow with a named diagnostic — is fail-closed rather than wrapping, so if
nothing the backend accepts could distinguish it from ℤ, the trap was the honest
design. It was built, not argued about, and pointed at the boundary. Three
things made the negative result decisive:

- the distinguishing property is **PROVEN**, so the artifact was not disagreeing
  with another implementation — it was failing to exhibit a property the kernel
  proved of the definition it was compiled from;
- a second entry took its operand from `argv`, so **one binary took both sides
  of the boundary from its input**: no argument completed, and any NON-EMPTY
  argument refused. The qualifier is not pedantry — the entry matches `SNil`
  first and returns `"empty-argument"` before reaching the addition, so an empty
  argument completes too, and "any argument refuses" was false as first written.
  What the witness needs is only that ONE runtime-supplied value crosses the
  boundary and another does not, which it does. No build-time analysis
  reproduces that, and it closes the objection that a compiler could simply
  refuse the overflowing case statically;
- the old `int-range` check meant the subset **could not name the right answer**
  — `9223372036854775808` was itself a refused literal — so ℤ's result was
  observable only as "none of the above".

Scope, stated because it is easy to overread: this establishes that the subset
ADMITS a distinguishing program. It is not a claim that programs anyone wants
overflow. Different populations, and only the first was measured.

**The representation.** Sign-magnitude, base 2³², least-significant limb first,
written into the emitted C runtime; 32-bit limbs so every intermediate fits a
64-bit unsigned, avoiding compiler-specific 128-bit types as well as any
library. Literals cross as **decimal digits rather than limbs** — the digits are
the canonical form the AST already holds, so nothing has to agree with the
runtime about limb order or width. That is what retired `int-range`.

**The finding worth more than the feature.** Holding all three paths to *naming*
the by-zero condition, rather than merely to failing, exposed a defect in the Go
backend, which nothing in this work was changing. `big.Int.Quo` and
`big.Int.Rem` BOTH panic with `division by zero`, so a compiled artifact
reported a division fault for a modulo the program never performed, while the
interpreter distinguished the two. It had been wrong since the Go backend gained
arithmetic, and the comment above the emission asserted precisely the
correspondence that did not hold.

> **A DIFFERENTIAL GATE THAT COMPARES ONLY SUCCESS-PATH VALUES IS BLIND TO
> EVERY DIFFERENCE IN HOW THE PATHS FAIL.**

The first draft of this paragraph credited the wrong instrument — it said a
two-way gate could not have seen this because both sides inherited the error
from one host library. That is a true sentence about a different situation. It
is not what happened: `oath eval` reports `modulo by zero` itself and inherits
nothing, so eval-versus-Go was already a disagreement and TWO paths would have
been enough. What no number of paths supplies is the assertion. The gate
compared the values programs printed, and a program that dies prints nothing to
compare — so the divergence sat in a channel the gate never read.

Adding the third path is what happened; asserting the DIAGNOSTIC is what found
it. Recorded this way round because attributing a discovery to the more
impressive-sounding mechanism is a recurring error here — the same shape as
crediting the prover for a defect a single evaluation exposed.

**Two assertions replaced under #156's rule, each pinning more than before.**
The old refusal test asserted one bit, and "refused" is satisfied by a backend
that refuses everything; the replacement pins the VALUE — the digits must reach
the emitted IR, and a sum leaving int64 must equal the exact answer, excluding
wrapping (int64 min) and saturating (int64 max) by naming the value that is
neither. And the acceptance runner's floor of 20 checks permitted deleting the
entire arithmetic section while the script ran 67: **a count is a proxy for
coverage**, so the families are now asserted by LABEL, which is what owns the
claim.

**Verifying that second one took three attempts, and the two failures are the
general lesson.** The first mutation broke the script, so the test failed at its
did-not-reach-a-verdict check rather than at the new assertion — a probe asking
"did it fail?" cannot tell a working gate from a crashing one. The second was
served from Go's **test cache** and measured nothing at all, which looks
identical to a pass. It fires correctly under `-count=1` with a mutation that
leaves the harness valid.

**The fuzzer's own instrument was wrong first.** It passed a deliberately
injected carry bug 150 cases at a time, because two independently drawn operands
almost never sum across a 32-bit limb boundary — a random *k*-bit operand has a
top limb that is not full. The one defect class the fuzzer existed to catch was
the one its generator could not reach.

**Provenance, recorded because it shaped the outcome.** The work began under a
two-agent session whose transcript body was lost mid-run to a known front-end
defect; the session was aborted rather than continued into a live turn, and the
remainder finished directly. What was in the tree was sound — the bignum runtime
and its evidence. What the interrupted run had not yet reached was everything
describing the OLD boundary: a test table still listing `/` and `%` as refused, a
fail-closed control built on `/` after `/` had been lowered, and three prose
descriptions. All were found by review. **An interrupted run leaves the artefacts
that describe its own starting state, and those are the ones nothing fails on.**

Landed `c6b5dd9`. Retired from the forced bucket on landing, without waiting for
its neighbour — which is what per-entry retirement conditions are for.

## #119 — the entry's interface becomes one variant, and exhaustiveness becomes a type error

**The defect was a defect CLASS, which is why the fix is an API and not two
lines.** `if len(prog.Requirements) > 0` decided whether to build and apply the
capability record. But an entry typed `(-> {} (-> (List Str) Str))` requires no
authority and STILL takes the record, because arity comes from its type — so the
count passed argv where the record belonged. The Go backend printed a closure;
the LLVM backend did the same thing independently, hours apart, in a file that
shares no code with the first. **A bug that reproduces itself in a fresh file is
an API problem, not an attention problem.**

Two questions were being answered by one field: *"requires nothing"* is about
AUTHORITY, *"takes no argument"* is about SHAPE. Nothing stopped a backend author
from reaching for the more obvious-looking one.

**`EntryShape` names the four COMBINATIONS** — cli, cli-with-capabilities,
handler, handler-with-capabilities — rather than carrying a protocol plus a flag,
because a protocol-and-a-boolean is still two things a consumer can read one of.
`CapTy` is gone from `CompiledProgram` entirely, which is what makes "no arity
inference" structural rather than a convention: the record type is still derived
during planning for `entryRequirements`, it is simply never carried where a
backend could reach it. `len(Requirements)` survives only where it sizes provider
arrays and prints the authority list — the question the list actually answers.

**EXHAUSTIVENESS IS A COMPILE ERROR, NOT A TEST**, which Go does not give you for
free:

    type entryShapeTable = [numEntryShapes]struct{}
    var _ entryShapeTable = [len(goEntries)]struct{}{}

Two array types are identical only when their lengths are, so a missing or
surplus row is a type error at the declaration, in the file that owns the
decision. `numEntryShapes` is a terminal sentinel in the iota block, so the
variant's size is DERIVED rather than written down.

**THE FIRST ATTEMPT WAS WEAKER AND LOOKED FINISHED, WHICH IS THE PART WORTH
KEEPING.** It used maps plus a hand-written `entryShapes()` list and checked
totality at every lookup. That is a real check — but the LIST is itself a place a
new constant can be omitted, and omitting it there leaves every "does this table
decide every shape?" check passing while measuring a universe smaller than the
variant. **The authority for the size has to be something the compiler derives.**
The issue is about inferring a fact instead of consuming it, and the first repair
reproduced that one level up.

**A LENGTH CHECK IS NOT A COVERAGE CHECK**, stated rather than papered over: a
table can reach the right length with a MIDDLE index left at its zero value, and
for one backend the zero value is a legitimate row — exactly the plain CLI
answer, so it cannot be rejected on sight. Each row therefore names the shape it
decides, checked against its index at run time. The compile-time half catches an
omitted shape; the run-time half catches a hole. **Neither subsumes the other.**

**A REFUSAL IS A CASE.** The LLVM backend covers a subset, and the shapes it
declines are rows in the same table rather than an early `if` that has to
remember. The row holds a constructor rather than a stored `refusalReason`,
because the refusal vocabulary is closed by tracing assignments to declared
constants and a reason carried through a struct field is not traceable —
correctly, since a computed reason is not vocabulary.

**Also corrected: a comment claiming the manifest's reader recovers arity from
`requirements`.** False, and the empty capability record is the counterexample —
the same presence-versus-contents confusion this variant exists to remove,
reappearing one layer up in the record that describes the build.

**The test set covers both directions, which is more than exhaustiveness.**
Totality alone is satisfiable by a variant carrying cases nothing can produce —
a green check over a universe partly made of fiction. `TestClassifyEntryInhabits
EveryShape` closes that from the other side: every named shape is reachable from
a real entry type, so the variant is neither under- nor over-specified.

Landed `ebff84e`.

## #167 — the fix that would have made a handler killable from the internet

**The asymmetry.** A host-side refusal in a go-emit artifact panicked: status 2
plus a goroutine dump naming the temp directory the Go source was emitted into.
The same condition in an llvm-ir artifact wrote one stderr line and exited 70.
One source definition, two answers to a supervisor reading the status. The
falsifier — *maybe exit status is not part of the contract* — lost on evidence:
70 is asserted in four test files and documented in `docs/effects.md` and
`README.md`.

**THE OBVIOUS FIX WAS WRONG, AND WORSE THAN THE DEFECT.** Writing the line and
`os.Exit(70)` at the detection site is what landed first. A handler is a
long-lived server whose input a remote party chooses, and a well-typed handler
can reach a refusal from that input — **dividing by a body byte that arrived as
zero is enough.** Exiting at the raise site hands that party the process,
against SPEC 14.2's rule that a remote party must never be able to end a host.
net/http had been recovering the panic per connection, so the process survived;
the "improvement" would have introduced a remote process-kill.

**So the CONDITION is a fact about the language and the DISPOSITION is a fact
about the boundary, and only the boundary knows it.** `oathRefuse` raises an
`oathRefusal` value; each boundary disposes of one — standalone `main` exits 70,
the handler adapter answers 500 and keeps serving. The boundary owns the
transformation, not the place that detected the condition, which is the pattern
this project keeps arriving at from unrelated directions.

**The classification, stated rather than implied.** A REFUSAL is reachable by a
well-typed program: a codepoint outside the scalars, a zero divisor, octets that
are not text. A PANIC is unreachable unless the compiler is wrong. Applying the
split found a merge that described a broken representation as *"out of range
0..255"* — an implementation defect reported as a semantic fact, which is this
file's own named failure mode. `oathRefusalOf` is the single place the two are
told apart, and it re-raises what is not a refusal, because `recover()` cannot be
selective.

**The witness gap, and why a structural assertion was not enough.** The
handler's re-raise was covered only by *"both boundaries call one classifier"* —
which establishes that the code is SHAPED correctly, not that a running artifact
BEHAVES correctly. The behavioural witness pins both directions: a clean response
means a compiler defect was swallowed, a dead process means SPEC 14.2 is
violated. Verified by removing the re-raise.

**And six unguarded skips would have hidden it.** Four `go toolchain` and two
filename skips meant an absent toolchain or an unaccommodating filesystem would
remove these witnesses in CI while the run stayed green — the failure
`requireClang` names twenty lines above in the same package, reproduced by tests
written after it.

**FOUR REVIEW FINDINGS ON ONE TEST, ALL THE SAME SHAPE.** The assertion was for a
line's ABSENCE, and every defect made absence easier to observe than presence: a
`signal 0` liveness probe that fails on Windows against a healthy server; a
stderr condition that passed when both substrings appeared; a bare
`bytes.Buffer` read while `os/exec` was writing it; and `cmd.Process.Wait`, which
waits for the process and leaves the copy goroutine running, where `cmd.Wait`
joins the copiers.

> **A WITNESS FOR SOMETHING NOT HAPPENING HAS TO PROVE IT WAS IN A POSITION TO
> SEE IT.**

Landed `43f457c`, witnesses completed `3c80992`.

## #168 — the compiler stops being a coin flip, and the cause the issue named was half of it

Both backends walked the dependency closure with `for dep := range
collectDepsBody(d)`, each into its own `order` slice, so definitions with no
edge between them came out in whatever order Go's map iterator chose. The
generated program was a permutation of itself run to run. Measured on the
committed corpus before the repair, over 30 emissions each: `gh-webhook` 29/29
differed from the first, `main-echo` 25/29, `circle` 13/29, `main-fetch` 0/29
(its closure is one definition, so nothing could permute). After: 0/29 for all
four, and the emitted source is a PURE PERMUTATION of what it was — same length,
same multiset of lines, so nothing was added or dropped by the change.

**The consolidation, not two sorts.** `emissionOrder` in `program.go` is now the
only dependency-ordering walk; both backends call it and neither retains any
closure code. The order is deterministic because each definition's dependencies
are visited in HASH order — canonical identity, so the order is a property of
what is being compiled.

**A backend's native lowerings are PRUNED, not filtered.** The Go backend lowers
recognised `Set`/`Map` operations at their call sites, and the sorted-list
helpers those operations are defined in terms of are reachable only through them.
Filtering a single fixed order would have emitted those helpers as dead code —
or, had the filter also dropped their names, left the emitted program calling
functions nobody wrote. So the native set is an ARGUMENT to the shared walk. The
emitted definition set is byte-for-byte the same as before the change, checked
on all four corpus entries.

**THE ISSUE NAMED THE CLOSURE WALK. THE CLAIM WAS "EMISSION IS A FUNCTION OF ITS
INPUTS", AND A SECOND CAUSE SAT OUTSIDE THE NAMED DECOMPOSITION.** Both emitted
function names are built from `Store.NameOf`, which returned the first name Go's
map iterator produced for a hash. A hash may carry SEVERAL names — structurally
identical declarations are one object, and `Interval`/`Run` and `rot`/`rot-f`
alias in this corpus today — so an aliased definition anywhere in a program's
closure moved the generated source independently of any ordering. It now returns
the least name. Nothing in the four corpus closures is aliased, which is exactly
why fixing only what the issue named would have looked complete: the corpus
cannot currently witness the second cause, and the test fixture was built to.

That is `derive the universe from the CLAIM, not from the implementation's
decomposition` arriving again — the walk was the enumerated proxy, and
`NameOf` is one layer out from it.

**The control had to be structural.** The first version asserted that the
pre-#168 walk produced ≥2 distinct orders over 100 draws, which asserts that Go
RANDOMISES map iteration — unspecified, not promised to vary. It now asserts that
the fixture contains two EMITTED definitions that are dependencies of a common
parent and of neither each other, so its order is genuinely free; the observed
variety is logged, not claimed. Restricting that count to emitted definitions was
not cosmetic: counting datatype dependencies made it pass over a fixture whose
order was forced, since datatypes are erased and pairwise independent.

**And the fixture's own first draft was refuted by content addressing.** Four
identity functions on `Str` are ONE object under four names, so the closure held
a single sibling and there was nothing to permute. The control caught it.

N=100 repetitions is worth stating against the measured rates rather than
asserted: the pre-repair Go split of 27/3 recorded in
`docs/experiments/issue-116-reproducibility` implies a majority rate p ≈ 0.9, so
a still-broken emitter passes 100 repetitions with probability ≈ 3e-5, and the
LLVM split of 25/5 gives ≈ 1e-8. Those rates were measured on the experiment's
program, not on the test fixture; the structural control is what establishes that
the fixture can vary at all.

**What this does NOT establish.** Artifact-level reproducibility of `oath build`
end to end: `-trimpath` and the LLVM basename cause are recorded in the same
experiment, independent, and deliberately out of scope. Cross-machine
reproducibility is untouched. And no corpus entry compiles under the LLVM
backend today — the LLVM half of the byte-identity witness runs on the fixture
only.

## The startup read, run against a dispatched reader — and the channel that leaked

The stateless read prescribed by `CLAUDE.md`'s step 1 was run against the
read-only search target. Its context audit came back clean on all four forbidden
categories: no work item or queue, no memory index, no commit digest or branch
state, no handoff summary. The target receives none of them, as the sequence
claims.

**And the run was contaminated anyway, through a channel the sequence does not
name.** The dispatch prompt paraphrased the file's own step 1 — including its
list of forbidden categories, nearly verbatim — so the reader recognised the
startup sequence rather than met it, and said so unprompted:

> when I reached that passage I recognised it rather than met it … my answer is
> **not** independent evidence that the startup sequence is what a cold reader
> finds first.

The file's calibration already named three — CONTEXT, closed by the dispatch
target; GUIDANCE, living inside the artefact and closable by no reader; and
MODEL, closable only by a reader that does not share these priors. The PROMPT is
a FOURTH: written fresh each run by the party who already knows what the file
means to say, invisible to any preflight, and invisible to question 1 as well,
since a leading prompt carries no work state. The rule that follows is in
`CLAUDE.md`; it is not restated here.

**What the run established, and it is the decidable class only.** Three defects
were confirmed by inspection and repaired: a bucket entry whose sentence ended on
a bare comma and ran into the next issue with no separator, so the boundary
between `#116`'s trigger and `#162`'s entry was unreadable; a list introduced as
"Three rules" carrying four bullets; and the first bucket's retirement rule
stated twice, eighty lines apart, each copy carrying something the other lacked
(the per-item retirement condition, and the measure-the-analogy requirement).
The two copies were merged into one and the second deleted. Those hold whatever
the reader was primed with, because the artefact settles them.

**What it did not establish.** The reader's account of what the file says to do
first is void for the reason above. Its structural observation — that the bucket
the rule sends an unforced session to carries eight bare issue numbers while the
buckets it tells you to justify overriding carry every elaboration in the
section — is a JUDGMENT about presentation, reduces to a count nobody has taken,
and stays provisional. So does its report that `## PHASE 5 — READ THIS BEFORE
PICKING WORK` competes for the first slot despite the parenthetical that defuses
it 250 lines earlier.

**One QUANTITATIVE observation** — settled by a measurement rather than by the
artefact, and nobody had taken it: the file did not fit a single read. The reader's first `Read`
returned 948 of 1896 lines against a token cap. The queue sits inside that first
page; the naming rules, the conformance-mode warning and the `codebase/` reset
hazards do not. A reader that stopped at the cap would have the work list and
none of the operational hazards.

### The second read, and the limit the instrument cannot escape

The read was re-run against the same target with a deliberately narrow prompt:
name the file, ask the three questions, nothing else. The forbidden-category
check moved out of the dispatch and onto the operator, where it cannot prime
anything.

**It leaked anyway, and the reason is structural.** The three questions are
SPECIFIED IN THE FILE. Any faithful dispatch quotes them, so the reader meets
its own task written down in the artefact and recognises step 1 rather than
finding it:

> when I reached lines 120-127 I **recognised** the startup sequence as the
> thing I was already executing rather than discovering it cold … Discount my
> answer to question 2 accordingly: it is evidence the sequence is findable, but
> weaker evidence than a clean run would give.

That calibration is right and is the disposition to keep: question 2 is WEAK
evidence by construction, not void. A reader still has to locate the sequence in
1,900 lines; recognising the questions does not say where the answer lives. But
no dispatch through this route can make it strong, and no rule about prompt
wording changes that.

**Question 3 is unaffected**, because its findings are decidable from the
artefact. Both runs converged on several independently — two readers, different
prompts, same defects — which clears "not one reader's say-so" without either
run's priming mattering, since the artefact settles them either way.

**What was repaired.** The file forbade recording a run's findings or their
provenance, and carried both: a paragraph narrating a falsifier firing and the
diagnosis that preceded it; a count attributed to "a primed reader"; three
sentences recording that an earlier draft of the surrounding prose had been
wrong. Each is the GUIDANCE channel the file names as closable by no reader,
self-inflicted. The rules were kept and the stories deleted.

**What was NOT repaired, and is left for a session with the appetite.** Both
readers reported, decidably: closed issues occupying top-level sections against
the file's own instruction; long parked-experiment descriptions where it demands
pointers; issues elaborated as live work that the bucket table does not hold;
and six of seven bucket-4 items appearing nowhere else in the file, so the bucket
an unforced session is steered to is the one the file describes least. These are
checkable and were not acted on here.

### The queue's descriptions, replaced by the pointers its own rule demands

Two readers converged on the queue's buckets being informationally lopsided:
the bucket an unforced session is steered to carries seven bare issue numbers,
while the buckets whose stated reason to wait must be overridden carry every
elaboration in the section. Both framed it as bucket 4 being under-described.

**The file's own rule says the repair runs the other way.** It prefers a POINTER
over a description "because a pointer cannot go stale in this direction", and
says a description "must be re-verified every time anything lands". By that rule
the bare numbers are correct and the elaborations are the defect. Removed:
sixteen lines of runbook for a parked experiment, a closed issue's precision
correction, and a status sentence claiming an issue was unanswered that had since
been closed.

**One deletion was wrong and review caught it.** The runbook was removed on the
strength of a keyword grep against the issue — `20a24cc`, `throwaway`, `frozen
codebase` all matched, so the content looked present. It was not: the issue named
the revisions without carrying the procedure, so the pointer would have led to a
trigger nobody could evaluate. The measurement confirmed that TOKENS appeared, not
that the PROCEDURE did. The procedure is now on the issue, with the two traps that
make the trigger unfireable if missed, and the pointer is honest.

**A tooling note that cost three separate mistakes in one session.** This file is
hard-wrapped near 78 columns, so any multi-word `grep` silently misses a phrase
that spans a line break. It reported no duplicate paragraph where one existed, and
no parent rule where one existed. Normalise first — `tr '\n' ' '` — before
concluding a phrase is absent.

## #181 — the run-stability fixpoint stops committing a non-fixpoint

SPEC §7.2 already required the recorded proven set to BE a fixpoint of F, and
both kernels violated it at the one place the requirement is hardest to keep:
when the round bound is reached while S is still changing. oathrs committed the
last (non-fixpoint) set SILENTLY; the Go reference committed it with a warning.
Either way, `outcomes.json` could carry a truncation indistinguishable
downstream — the cross-kernel oracle, the #139 fingerprint, the #98 sharded
verifier all trust S to be F(S).

Measured before touching anything, and the measurement set the fix's shape: the
committed corpus converges at ROUND 2 of the 8-round bound, and NO member of S is
present only via abort carry-forward. Latent-with-margin — so the response is to
fail LOUD on bound-exhaustion (a corpus that needs more rounds raises the bound),
not to quietly raise it. The measurement itself was only cheap because the round
structure is driven solely by the PROVING properties: a reduced z3 rlimit makes
the ~145 futile goals abort fast while every genuine proof (reached far below the
budget) survives, turning a nine-hour derivation into a two-minute one — verified
faithful by the proven set matching, and the budget-starved inductive proofs all
recovering at round 0 under a higher budget.

Both kernels now REFUSE instead of recording, and one clause of §7.2 makes the
only conformant option explicit. The durable lesson is NOT new: it is the
universe-from-the-claim rule again. #181 was filed against `oathrs/src/prove.rs`,
and an oathrs-only fix passed its own tests — but the CLAIM is a §7.2 rule whose
structural owners are BOTH kernels and the spec, so hardening one file created a
deterministic cross-kernel divergence. Review caught that, then two more defects
the first fix introduced reaching for the same too-narrow universe: the Go error
path left the non-fixpoint set in the store's CACHED `Meta` pointer (restored
now), and `scanBulkProve` swept the error under "scan complete" and recorded the
done-fingerprint (withheld now, so a failed scan retries). Three consecutive
repairs failing for the same reason — routing around a claim wider than the file
named — is the tell the file already documents.

The new normative sentence had a scoped blind round. A clean read-only reader,
given the exported SPEC alone (no kernel, no CLAUDE.md, `.git`-free,
preflight-verified) and a neutral prompt, reconstructed the required behaviour
from the text exactly — MUST fail, MUST NOT record, no outcome — and found no
second defensible reading, noting the clause names and forecloses every
alternative. It volunteered two underspecifications, both acceptable: the bound
VALUE is deliberately the reference's choice (larger allowed), and the operational
mechanics of "fail" are unpinned — but the only conformance-observable half of
that (writing a partial `outcomes.json`) is already forbidden by "MUST NOT record
the non-fixpoint state," leaving just the exit-code, which is ordinary impl
latitude. A single clean-target read, so weighed as such; the volunteered gaps are
evidence it read rather than agreed.

## Deterministic instantiation — §7.2's non-monotonicity resolved at the root, in both kernels

The thread began as a friction log from an application (a ledger built on Oath):
`oath prove` sometimes LOWERED a stored verdict, and #2c asked for `prove` to be
made monotone. Diagnosis first, and it inverted the request: the drop is SPEC §7.2
working as specified. z3's search is non-monotone in its axiom set, so a proof
recorded in one pass need not re-derive from the final state; the `q-drop` corpus
witness IS that phenomenon, and §7.2 handles it by iterating F to a fixpoint and
DEMOTING what will not reproduce. The demand — "never lower a verdict" — is
therefore unsound: it asks for history-dependent verdicts, and a `TestStaleProvenDemoted`
run made the cost concrete, retaining a `proven` for an untranslatable property that
can never be earned. Retention cannot be the fix because the demotion is the SPEC's
guarantee that a verdict is a function of the artifact, not of proof order.

So the fix removes the CAUSE. Deterministic instantiation replaces the quantified
defining-equation axioms of a composed-recursion induction subgoal — a recursive
observer applied to a recursive transformer over the induction binder — with GROUND
instances at the terms the subgoal mentions, totality-gated. An experiment had
cracked `opt.preserves` this way (15M rlimit exhausted → ~5,000, unsat); the go/no-go
was whether it generalized, measured on `swap`/`commute` (correct by commutativity,
a structurally different transform and the STUCK-UNPROVEN direction of the same
non-monotonicity), with a wrong-transform control returning `sat`. It did. Because
the instantiated proof no longer depends on the ambient lemma set, F becomes monotone
for these goals — dissolving BOTH directions the friction named (proof-dropped, and
provable-but-stuck) — which retention, being history-dependent, could never do.

Phase 1 shipped the strategy OPT-IN (default off). The reason is a measurement, not
caution: default-on could only prove more-or-equal, and the preview budget is fixed
independent of the full budget, so a zero-gain sweep at 20M rlimit forces zero gains
at the normative 400M — the committed corpus reproduces byte-identically with the
flag off, and default-on has no committed beneficiary because the corpus holds no
composed-recursion goal of that shape. The lever was real but had no caller. Phase 2
was pulled into being by ADDING one — `examples/optimizer.oath`, a verified peephole
optimizer whose two `preserves` properties are exactly the goals the strategy
discharges. (Its operand-swap is named `commute`, not `swap`: a `swap` Pair
combinator already lived in `inferred.oath`, and a stray `oath put` repointed it
before the collision was caught — the permanence rule earned again, this time before
a commit.)

Phase 2 made instantiation NORMATIVE in §7.2, default-on, and — the load-bearing
half — implemented it in the SECOND kernel BLIND. `scripts/blind-export.py` gained a
§7.2 repair surface (oathrs + conformance witnesses, `oath/` and the algorithm
writeups absent by construction, preflight-verified), and a fresh agent reconstructed
the strategy in Rust from the §7.2 prose alone. It reproduced the verdicts: oracle
conformance byte-identical, `opt`/`commute` proven in BOTH kernels. This is the whole
N-version argument arriving on a new strategy — two independent derivations of the
same behaviour from the specification.

And it paid the same dividend #181 did, twice. The blind round volunteered §7.2
ambiguities a single kernel hides — chiefly what happens when the observer's body is
not a direct `match` on its parameter — and the text was tightened to the behaviour
both kernels had reached. But `codex review` then caught that the tightening was
ITSELF wrong: it said "fall through," while the reference actually emits the observer's
WHOLE-BODY equation (a tester/selector chain), and the blind Rust emitted a PARTIAL
instance set — three behaviours where the spec author believed there was one. That is
the universe-from-the-claim tell landing on the prose, not the code: the claim is
"instantiate the defining equation at the argument," whose owner is the ordinary
translation rule, not a match-shape precondition. The corrected §7.2 states it once
(folded arm or whole-body, attempted whatever the shape, abandoned only on an
untranslatable instance; compositions distinct up to type arguments), and the fix
went back to the blind agent — never to the Go source — preserving independence.
Review caught a second latent gap too: the Rust deduped compositions without their
type arguments, collapsing distinct monomorphizations. Both were masked on the corpus
(`ev` is a direct match, monomorphic) and both are real.

The honest miss is recorded because the file names its own cure: the local gate sweep
enumerated `check-doc-numbers` and `check-web-docs` from memory and skipped
`check-web-ledger`, so CI — not the author — caught a stale ledger sentence in an
essay after the proven counts moved (143→145). `make ci-local` is the authoritative
gate set and was green once run; the sweep should have started there. The history was
then reshaped so every commit is individually green (one corpus-add commit had landed
the checker-differential golden a commit too late), and the whole line — evidence,
design, Phase 1, corpus beneficiary, Phase 2 — is on `main`, CI green across both
kernels.

## The startup instrument's fourth run: three of four findings were in the queue table itself (2026-09-03)

A routine stateless read, dispatched to the read-only search target so nothing about
work state reached it. Question 1 came back clean — no issue, no memory index, no
commit digest, no handoff — with two borderline items reported rather than waved
through: the deferred tool list names Oath subsystems (`prove`, `authority`,
`license`), and `sinesync` tools capable of retrieving work state were present but
never called. Both are domain rather than work state, so the run stood.

**The finding belonged to a class step 3's taxonomy did not have, and establishing
that was worth more than the finding.** The rule returned "nothing is forced" and the reader took bucket
4's only item, #66 — whose own closing comment says it is trigger-gated with *nothing
to build now*. It is tempting to record that as the instrument catching a misrouted
reader. It is not, and `codex review` caught the miscalibration: step 3's criterion is
EXCLUDES, not differs-from, and bucket 4 explicitly PERMITS an unforced choice without
justification. The reader was inside the rule; the rule was working. What was wrong
was the ASSIGNMENT, and that was established by reading the issue, not by the reader.

So the reader's answer is not the evidence for the defect — it is evidence about its
COST, which is a different and still useful thing: it demonstrated that a fully
permitted path led to an item with nothing to build. Recording it the other way would
have taught future runs to treat permitted choices as failures, which would
manufacture a defect on almost every run.

Filing it as `file vs gh` was then the SECOND wrong classification, caught the same
way: that row means a status or coverage mismatch, both settled by a command that had
already run and passed. An assignment error is neither — it is a third class, and
step 3 had only two rows. **The taxonomy was incomplete, not misapplied**, and the
repair added the row: an item correctly listed, correctly open, correctly covered, and
sitting in a bucket its own issue contradicts. It is invisible to step 2 by
construction and un-indictable by step 1, because a wrongly-bucketed item is still a
permitted pick. Only reading the issue finds it — the pointer discipline paying out,
and the concrete reason an entry cites an issue instead of describing it.

Step 2 was green throughout, and that is the durable part: it validates membership,
never assignment, so an issue can be correctly listed, correctly open, and in the
wrong bucket with every check passing.

Three more, all decidable from the artefacts and settled by inspection rather than by
a second reader:

- **The SKIM RULE was a competing entry point.** *"A reader looking for what to do
  next should read the table"* is addressed to exactly the question the startup
  sequence answers, names a different starting artefact, and carried no rebuttal — so
  followed literally it skipped the stateless read and both `gh` checks. The two
  rebuttals that DO exist (for the PHASE 5 heading and for the prefer-depending-on-Oath
  instruction) sit inside step 4, reachable only by a reader who already resolved the
  competition correctly. Repaired by derivation, not by a new rule: the skim rule now
  says it governs how to read the section and that the table is never an entry point,
  because it is the artefact the earlier steps check for staleness.
- **A retired item's story was inside the live table.** Bucket 1 read "(none)" plus a
  SHA and two lines on what that commit achieved — a retrospective in the one table the
  file insists is read as live, and the first thing step 4 shows a reader. Its durable
  lesson (a bound derived for one deployment environment is not inherited by a second)
  was already hoisted; only the story remained, and it is below.
- **#188's parenthetical read as "closed".** The word applied to the design question
  settled on its predecessor, not to #188, which is open — the exact condition the
  coverage check reports as a defect, sitting in the table the check passes.

The pattern across all four: every one lived in the queue table or its immediate
instructions, and every one was invisible to both `gh` checks by construction. What
the reader measured was not whether the table's contents were true but whether a
correct application of the rule lands somewhere useful — and the answer, on a green
tree with green CI and a self-consistent file, was no.

### The retired first-bucket item, moved here from the table

`084531c` ran compiled programs on a large dedicated stack. The LLVM backend's
recursion ceiling was ~3,949 records for the webhook consumer on the default 8 MB
stack — below the ~25,000 an ordinary repo lifetime reaches, so the batch job died on
realistic data. The emitted entry became a thin `@main` handing the program body to
the runtime's `o_run`, which runs it on a ~1 GiB pthread and falls back to the main
thread if none can be created: a smaller ceiling, never a lost guard. The stack
guard's floor is re-derived from the WORKER thread, since the constructor's
rlimit-derived main-thread floor would otherwise compare frame pointers against an
unrelated region. Verified on the committed artifact: 40,000 records at exit 0 where
it crashed at 3,949, and a recursion past 1 GiB refuses legibly rather than
segfaulting. The next binding constraint is the HEAP, not the stack — past ~50,000
records the immutable native Set's O(N²) rebuild into an unfreed request arena is
OOM-killed. That limit was always present and was masked by the stack crash; fixing
the stack revealed it, above realistic use, and it was filed apart (landing later as
#180's arena fix).

### A fifth finding, and the pointer discipline is what produced it

The four above came from the reader. The fifth came from following the queue's own
pointer to #139 instead of trusting the file's description of it — which is exactly
what the pointer-over-description rule is for, working as designed.

CLAUDE.md said full mode was *"the only thing exercising that half of §7.2 — which is
a reason to pin those scripts too."* Both halves of that sentence had expired.
`fixtures/prove/attempts.txt` pins the candidate scripts for every declared strategy,
guarded by its own Go suite, so the STRATEGY dimension is closed on the
reference-kernel side (the row count is deliberately not written here — it moves with
the corpus, and the harness prints it from the fixture); and the cross-kernel candidate-SCRIPT comparison was
DECLINED by the §10 decision the same file records a few hundred lines earlier —
the SCRIPT comparison only, which is the distinction the next paragraph is about. So the file carried a
standing instruction to do work that was half done and half refused, while elsewhere
calling that same question settled — a self-contradiction that no gate reads and that
step 2 cannot see, because both statements are prose about an issue that is correctly
open.

The first repair then overcorrected, and `codex review` caught it — the instance that
earns this write-up. Told that the strategy dimension was closed and that §10 had
declined the cross-kernel comparison, the new text said full mode buys the LEMMA-STATE
dimension and named nothing else. `conformance.sh` names TWO residues, and §10 declined
comparing candidate SCRIPTS while explicitly resting on the fact that the guarantee is
*recoverable by empirical re-derivation* — which full mode is. So a goal whose direct
attempt is inconclusive and whose induction succeeds has its cross-kernel outcome
witnessed by re-derivation and not by the push gate, and the repair would have
licensed a later #139 scoping pass to delete that coverage. A spent PINNING instruction is not a spent WITNESS; collapsing the
two is the same move as reading a declined byte-comparison as an absent guarantee.

A second review pass then narrowed the correction itself, which is the same lesson a
third time: the repair called full mode the SOLE cross-kernel witness for those
verdicts, and §7.5's `--merge-shards` is another — it self-checks the Rust union
against the Go-derived seed S property-by-property and fails on any mismatch. It is
`workflow_dispatch`-only today (#98 defers the wider sharding a scheduled run would
need) and it works from the RECORDED lemma state, so what is genuinely unique to full
mode is COLD reachability through the intermediate lemma sets — narrower again than
the second draft, and narrower than the first by a different axis. Three passes, each
correcting an overclaim the previous one introduced while fixing the last: the
original said full mode was the only witness for a half of §7.2 that was already
pinned; the first repair said the strategy question was closed so only lemma state
remained; the second said full mode alone witnessed induction verdicts. A fourth pass
then found that §7.5's merge CARRIES S FORWARD through an environmental abort —
`ok()` is `mismatches.is_empty()`, and a carried verdict is not a mismatch — so a
green merge may echo S rather than re-derive it, and the third draft's "second
witness" was itself conditional.

**Five drafts, five different reasons, and that is the missing-artefact trigger this
file already names.** The repairs were not converging on a better sentence; each was
routing around the absence of an authority. `conformance.sh`'s scope comment IS that
authority — it enumerates the residues, it sits next to the code that implements them,
and it moves when they move. So the fifth repair stopped summarising and made the
paragraph a POINTER, keeping only the one claim that is a fact about CLAUDE.md rather
than about the harness: the "pin the induction scripts too" instruction is spent, and
a spent pinning instruction is not a spent witness. The pointer discipline was already
the rule; a summary of a neighbouring component's scope is the same defect as a
summary of an issue's status, and it took five wrong drafts to see that the rule
applied here.

What full mode still buys is deliberately NOT restated here either — this record would
drift from the script exactly as the guidance did. `conformance.sh`'s scope comment is
the authority. What this history contributes instead is the reason the queue
ONCE bundled #139 with #140 as *more valuable if delayed* — scoping a re-derivation you
cannot yet byte-check is scoping it on faith. That reason expired when the
byte-checkable half landed, and the two were separated the same session (below). The
queue's own entry was correct; the paragraph 1300 lines away describing the same work
was not. The repair points at `conformance.sh`'s scope comment rather than restating
it.

### The taxonomy gap, and the check that closed it — found by review, validated on its first run

Recording the assignment class as a third row of step 3 was the wrong shape of repair,
and `codex review` named it against this file's own rule: **asserting an obligation
cannot create the structure needed to satisfy it.** A new failure class had been
documented with no instrument that could ever detect it — step 2 goes green over
assignment by construction, and step 1 cannot indict it either, because a
wrongly-bucketed item is still a PERMITTED pick. So another such error would stay
invisible unless a session happened to choose it.

The missing structure was small: **read every bucketed issue's own latest disposition,
every startup.** The evidence was never hidden — it was on the issue, and the queue's
pointer discipline meant the table deliberately did not repeat it, so nothing prompted
anyone to look. The check excerpts each bucketed issue's last-updated date and the
opening of BOTH its body and its most recent comment, with the same VOID discipline as
its neighbours; every control was run and fires.

**The first draft was narrower and review caught it overclaiming**, which is worth
recording because the defect was in the verdict line rather than the query: it printed
one truncated comment line and announced `READ ALL`. Two bucketed items have no
comments at all and so were shown NOTHING while still counting toward that total —
the check reporting completeness over items it had not displayed, this repo's most
familiar failure appearing inside the instrument built to catch a different one. The
fix widened the window and added the body fallback, and renamed the verdict to
EXCERPTED, with the excerpt explicitly an instruction to open the issue when it does
not settle the bucket.

It stays honest about a second limit that no widening removes: a bucket encodes a
CLOCK, which is judgment, and no command reads judgment. What it establishes is only
that the judgment is made with the issue's own latest word in front of it.

**It found two more assignment errors on its first execution**, which is the
validation the instrument needed and could not have been given by argument:

- **#139** — its latest comment reads *"Reversed the decline — the scoping gate is
  finished and landed"*, and states all three parts delivered: induction scripts
  pinned, exposure decision recorded, full run scoped. CLAUDE.md still filed it as
  *more valuable if delayed* with the elaboration that scoping a re-derivation you
  cannot yet byte-check is scoping it on faith — a reason that expired when the
  byte-checking landed.
- **#140** — bundled with #139 on the ground that neither could be judged without the
  other's answer. That answer now exists, and #140's own falsifier has RUN, with two
  populations and acceptance criteria stated on the issue. Its share of the
  calibration reason is spent too, so it moves to the no-clock bucket — which
  incidentally restores an unforced choice to the queue by evidence rather than by
  rule, after the #66 correction had emptied it.

Note what the disposition lines looked like: *landed*, *reversed*, *parked*,
*blocked*, *reframed*. Those words are the signal, and they were sitting in `gh` the
whole time. The session that recommended #139 as the next work — on the strength of
CLAUDE.md's description of it — would have started an issue whose design work was
already done, which is the same failure as #66 wearing different clothes and was
caught only because the check ran before the work did.

### The check's own drifted-anchor control was the last defect, and it was silent

Review then found that the new instrument failed the very control the surrounding text
required of it. Both startup snippets extract the bucket table with a `sed` RANGE, and
the emptiness guard only catches a lost OPENING anchor: with the CLOSING anchor renamed,
`sed` prints to end-of-file, the extraction is non-empty, and the check sails past its
guard. Measured rather than reasoned about — the disposition check then queried **thirty**
issues instead of ten and printed its success line.

Two things about this are worth keeping. The failure is the repo's signature shape, in
the instrument written to catch a different instance of it: *a probe that proves only
that SOMETHING was produced*. And the first two attempts to TEST it were themselves
invalid — `sed` was applied to the extracted script rather than to `CLAUDE.md`, so the
guard correctly saw intact anchors and the control could never fire. It took building a
scratch repository with a deliberately mutated `CLAUDE.md` to exercise it: an
anchor-uniqueness assertion now fires on a missing opening anchor, a missing closing
anchor, and a DUPLICATED one, and an intact copy passes through to the next stage.

**A control applied to the wrong artefact reports exactly like a control that passed** —
which is the same lesson one level up, and the reason the control list now names
"a drifted anchor at EITHER END" instead of "a drifted anchor".

One more round found the completeness assertion **comparing the loop against the same
file the loop reads**. A list truncated from ten ids to five printed `EXCERPTED 5/5`
and passed, because both sides of the comparison shrank together; the earlier
truncation control had missed it by truncating only the loop's INPUT while the count
still read the full file. The expected count is now taken from the TABLE before the
list is written, and the same fix was applied to the coverage check, whose named-id
loop had the identical shape. All three truncation cases VOID now.

That is three consecutive defects in one small instrument, each found only by running
a control rather than reading one, and each invisible to the previous control. The
general form is the one this file already states — a probe that proves only that
SOMETHING was produced — but the specific form is worth naming because it is so easy
to write: **a completeness assertion whose expected value is derived from the same
artefact it is checking asserts nothing at all.**

One finding was declined rather than repaired. Review argued that #66's trigger should
be derived from the live registry rather than read from the issue. It should not: the
trigger is *a second principal whose need is OBSERVED*, which is a judgment about a real
party, not a principal count, so a registry query would answer a neighbouring question
with an authoritative-looking number. The queue entry now says so explicitly. Declining
a claim is a repair.

## The prove-worker delta, and the class of defect a dependency graph cannot see (2026-09-03)

`oath prove-worker --scan` now re-attempts the dependents closure of what moved
rather than the whole corpus. The measured saving is the issue's own: the median
change re-attempts 0% of the heavy tail and 114 of 208 definitions re-attempt
none, while a `List`-class change reaches 80% — small in the common case,
bounded in the foundational one, which is why the 12-hour timeout stays
load-bearing and the withdrawn sentence stays withdrawn.

**What the work actually turned out to be about is not scoping.** A delta must
answer one question — *which definitions could newly prove?* — and answering it
needs four things to be right: the EDGES along which provability can travel, the
TRIGGER that decides which movement along them counts, a complete OBSERVATION of
the store, and an ORDERING consistent with those edges. Six defects surfaced in
review; each broke exactly one of the four, and each broke it silently in the
fail-open direction, so the definition is never proven and nothing records that
it was skipped.

    EDGES        author hints (#67) are admitted from OUTSIDE the dependency
                 closure BY DESIGN, so a hint target that newly proves grows a
                 consumer's lemma set with no AST edge to carry it
    EDGES        a hint-only change (`oath hint`) moves neither hash nor proven
                 set, so it was invisible to the fingerprint AND unseedable
    TRIGGER      seeding on GROWTH alone: §7.2's solver is non-monotone, so
                 REMOVING a lemma can newly prove a dependent
    ORDERING     planning was taught the hint edges and scheduling was not, so a
                 consumer could run beside its target and miss the lemma
    OBSERVATION  a proof landing mid-scan was banked as the scan's own work,
                 consuming the movement that would have re-seeded dependents
    OBSERVATION  a failed read is not an absence. `GetDef`/`GetMeta` errors were
                 taken as "this definition has no dependencies", dropping real
                 edges; and `AllHashes` reports a failed ENUMERATION as an empty
                 store, indistinguishable from a corpus with nothing in it. Both
                 forms settle a scan over a graph it never saw

**Stating it as "state that moves without moving a hash or a proven set" is
wrong, and the first draft of this entry said exactly that** — three of the six
DO move a proven set (the hint target, the shrink, the concurrent proof), and two
are not state movement at all. The defect in that summary is the one this project
keeps naming: a generalization that the evidence under it contradicts. The
four-way split above is what the six actually share — and the SECOND draft got
that wrong too, claiming three classes while listing four, which is the same
error one turn later and is why the count is written out here rather than left to
be inferred from the table.

**The corpus witnessed the first one rather than an argument doing it**:
`t-insert` and `q-push` both hint at `count-append`, which is in neither's
dependency closure. That is what turned "hints might matter" into a test.

**The equivalence CHECK had the same blind spot as the planner** — both read
`sortedDepHashes` — so the instrument was green over precisely the defect it
existed to catch. It now reads a test-local reimplementation, deliberately not
the production helper, so the two are independent statements of one claim.

**Three separate causes collapsed into one rule: CANNOT-SETTLE.** A hint cycle,
an incomplete graph read, and a failed object listing all mean the scan cannot
establish that it saw the whole graph, so recording "settled" is a claim it has
not earned. It takes the pass and writes no marker. Repeating work is
recoverable; banking a false settled is not, because the missed work leaves no
trace in the fingerprint to re-arm it. Getting there took two wrong turns worth
recording: declining the delta on a cycle does NOT repair it, because a full pass
still banks the target's proof afterwards; and the cycle flag had to move ahead
of the config check, since a cycle means never settle whatever else made the pass
full.

### The structural argument was sound and could not have found any of this

Every prior equivalence test reasoned: excluded definitions face an identical
lemma library, the prover is deterministic, therefore the proven sets match.
True, and it never runs a pass — so it can only ever be as right as the notion of
"lemma library" it uses, and it is blind to everything the argument assumes
rather than checks. Against the four classes:

    EDGES        it SHARED the defect. Both it and the planner read
                 `sortedDepHashes`, so it was green over the missing hint edge
    TRIGGER      invisible: it compares the excluded set against a marker, and
                 never asks which movements should have seeded
    ORDERING     invisible: the consumer IS in the attempt set. Nothing about
                 exclusion is wrong; it simply runs at the wrong time
    OBSERVATION  invisible: it reasons about a snapshot and says nothing about
                 what may be banked afterwards

So "the structural check could not have found these" is not a criticism of the
argument, which is valid. It is the point that a proof about the excluded SET
cannot reach errors in the edges it is stated over, in when work runs, or in what
is recorded afterwards. The empirical test runs both passes with real z3 over two
independently built stores and diffs the results — which reaches OUTCOMES, and so
can in principle catch all four.

**It failed first for a bug in the test**, and the bug is the familiar one: the
legacy digest was captured AFTER the change, so the outer gate short-circuited
and the "full pass" never ran — a real delta was being compared against a pass
that did nothing. The control had asserted that a full pass was PLANNED, not that
it RAN. What it establishes and what it does not is now written into the test:
new-definition deltas only, not transitive unlock, not corpus-scale graphs.

### An invalid control, found by running it

A control applied to the wrong artefact reports exactly like one that passed. The
listing-failure test passed under its own mutation because a SECOND guard caught
the case: the plan-level listing check and the closure's own check each suffice,
so removing either alone changes nothing and only removing both fails the test.
That is now stated at the test, so neither guard reads as dead code and a future
reader does not delete one as redundant.

### A near-miss worth recording

A layout-inspection command ran `oath put --new` WITHOUT `OATH_STORE`, so it
defaulted to `codebase` and bound `dbl` and `quad` in the committed corpus —
exactly the hazard the naming rules describe, with `--new` supplied by hand
defeating the guard built for it. `TestCorpusCensus` caught it, the diff was
confirmed to hold only those two unattributed puts and nothing authored, and the
documented reset restored it. The names never reached a commit or the registry.
The guard works on the act it was built for; what it cannot cover is an operator
who supplies `--new` deliberately while pointing at the default store.

## A watched hypothesis promoted: checks that fail by sharing their subject's notation (#143, 2026-09-19)

#143 was filed as an observation under deliberate restraint — three instances,
one of them hours old, kept OUT of `CLAUDE.md` so the promotion decision would be
made on evidence rather than on whoever remembered it. It asked for a fourth to
have somewhere to land. Three arrived in one day, and the last two were expensive
enough to settle it.

**The four earlier instances**, each a control that recognised its subject by the
subject's own spelling: the structural-recursion gate's three passes (`[]Term`,
`args[i].Args`, `args[1:]` — one relation written four ways), and the
contamination check that proved only that identifiers were absent.

**The fifth** was `check-spec-member-lists`, built to stop §8 and §8.2.1 drifting
apart. It read member names as backticked lowercase words — which is also how §8
spells status VALUES (`accepted`, `pending`, `require_proven`), so it reported
nine false positives on its first run; and the same pattern excluded digits, so
`envelope_b64` matched as `envelope_b` and was reported MISSING from a list
containing it. Both defects are the check adopting its subject's notation as
though that notation distinguished what was being counted. It does not: in that
artefact the spelling is shared by members, values and vocabulary alike.

**The sixth and seventh were measured in review rounds.**
`check-structural-numbers` took nine; the essay-claims ratchet took fourteen.
Every round was correct about the previous omission and blind to the next:

    check                    recognised                  missed
    ---------------------------------------------------------------------------
    structural-numbers       number-then-(command)       "`wc …` reports 5,200"
                             docs/*.md                   docs/tutorial/, experiments/
                             docs/**/*.md                apps/, plugin/, mirrors
                             substring `wc -l`           `wc --lines`
                             first token is `wc`         `env …`, `cd x && …`
                             any `wc` token              grep's PATTERN
    essay ratchet            a count of numbers          an exchange
                             `\d[\d,]*`                  -12, .5, 1e6, 12:22Z
                             skip className LINES        prose beside an attribute
                             strip attributes only       `<code>10</code>` keyed on the tag
                             key on preceding word       `<span>43 definitions`
                             scan line by line           next-line qualifiers; reflow
                             four pages, listed          what-remains, then the index

**What made the cost visible rather than invisible** is that both checks fail
OPEN: a recogniser short by one form does not error, it silently matches less,
and every artefact it did match still passes. Without a reviewer reading the
recogniser itself, each would have reported success over a population smaller
than the one it named.

**Promoted as a general form rather than a fourth bullet**, per this file's own
preference for finding the parent: the structural-recursion case is ONE instance
of *a check written in its subject's own notation inherits its subject's
ambiguities*, and markdown punctuation and shell-command-shaped text are others.
The rule in `CLAUDE.md` carries the prospective test (*can I say what this
recognises without quoting the subject's syntax?*), the sequence diagnostic
(three consecutive repairs each blind to the next), and the repair — an authority
that already owns the answer: git's index, a parse, the canonical hash.

The instances live here; the rule lives there. #143 closed on promotion.

## z3 5.3.1 measured against the 4.16.0 ledger — one confirmed regression, in the flagship

Homebrew moved local z3 to 5.3.1 while CI pins 4.16.0, so every local conformance
run was red and the upgrade needed sizing rather than assuming. The answer came
out the opposite way from the first evidence, and the arc is the point.

**THE 32-GAIN FIGURE IN THIS SECTION'S ORIGINAL TEXT, AND IN COMMIT a26c3a0'S
SUBJECT LINE, WAS WRONG.** It is corrected below rather than deleted, because
the commit is immutable and because the way it was produced is the lesson.

A 4M sweep of the corpus found 32 properties the LEDGER records as unproven and
the sweep proves, which reads irresistibly as "5.3.1 proves 32 more". It is not
a statement about the solver. The baseline differed in more than the solver:
the committed ledger's verdicts were derived by an OLDER KERNEL, so the diff
conflates nine months of prover improvement with the version change. The
control that settles it is one command — the same sweep under 4.16.0 shows the
SAME gains, and the real `apiProve` path proves `gh-rejected` 6/7 under 4.16.0
where the ledger records 0/7.

**SO THE COMMITTED LEDGER IS STALE AGAINST ITS OWN KERNEL**, which is a finding
worth more than the one being hunted: the corpus is under-proven by roughly
twenty-seven properties with no version change at all, and every figure derived
from it understates what the machine can currently establish.

**The honest solver delta — same kernel, same method, same settled lemma state,
same 4M budget, z3 the only difference — is +7 and -3 out of 681.** 5.3.1 proves
`e-div` x2, `e-mod`, `rot-h2` x3 and `secret-is-usable.latin1-is-usable`; 4.16.0
proves `config-has-key.finds-head`, `rot-h3.decomposes-in-range` and
`rot-hl.decomposes-in-range`. Net +4, not +32.

> **THE ASYMMETRY IS THE DURABLE LESSON, AND IT IS ABOUT THE MEASURER RATHER
> THAN THE MEASUREMENT. The REGRESSIONS here were measured rigorously — the
> exact script extracted, both solvers run on identical bytes, consumed rlimit
> reported — and they survive. The GAINS were measured against a baseline that
> differed in more than one variable, and they did not.** The careful method was
> in hand the whole time and was applied to the result that was doubted, not to
> the result that was wanted. A control is cheapest exactly when the answer is
> already pleasing, which is when it is least likely to be run.

**Then the normative budget contradicted it.** `sort.preserves-counts` —
insertion sort's 7/7, the exhibit named first in `CLAUDE.md` — comes back
`unknown` at 400M with zero capHits, a matching pin and a clean exit. Every
escape is closed, so it is a verdict and not a candidate: `sort` becomes 6/7.
`insert.commutative` is also unproven at 4M — but that is a CANDIDATE, not a
second regression: its 400M job was OOM-killed with no record, and 4M cannot
separate a lost proof from an exhausted budget. One confirmed loss, one
unmeasured.

    target             status        caps  pin    wall    verdict
    ------------------------------------------------------------------
    str-code:3         proven        0     True     23s   not a regression
    config-has-key:1   proven        0     True    753s   not a regression
    sort:2             unknown       0     True   3045s   CONFIRMED REGRESSION
    insert:4           no record     -     -       222s   indeterminate (runner OOM)
    rot-h3:6           invalidated   2     True   7218s   indeterminate (wall cap)
    rot-hl:6           invalidated   2     True   7213s   indeterminate (wall cap)

**WHY THE CHEAP SWEEP COULD NOT HAVE FOUND IT, which is the durable lesson. A
REDUCED BUDGET CANNOT DISTINGUISH "LOST THE PROOF" FROM "RAN OUT OF BUDGET", so
its gains are sound and its regressions are only CANDIDATES.** A gain at 4M is
conservative — the candidate reached it with 100x less than the ledger allowed,
and a smaller budget cannot flatter it. A loss at 4M says nothing until the
normative budget is spent on it. The two directions of one measurement had
different epistemic standing, and treating them alike in either direction
produces a confident wrong answer: downplaying the gains, or inventing six
regressions where one was real.

**AND THE MEASUREMENT UNDERSTATES THE UPGRADE COST BY CONSTRUCTION.** The sweep
loads the SETTLED lemma library — the verdicts 4.16.0 recorded — which is
correct for isolating the solver as the only variable, and means every goal was
proved against lemmas the ledger holds rather than against what 5.3.1 can
re-establish. A real upgrade re-derives cold: an unproven lemma is not recorded,
and everything downstream attempts its proof without it.

That bites on the CONFIRMED loss without needing the unmeasured one. Within one
object, earlier proven props become axioms for later ones, so
`sort.preserves-counts` is a lemma available to props 3-6 of `sort` — and all
four of those (`snoc-is-insert`, `sorted-is-fixpoint`, `idempotent`,
`reverse-invariant`) passed here WITH it recorded. Cold, they would attempt
their proofs without it. So *proves N fewer on the committed lemma state* and
*re-deriving the corpus yields N fewer* are different claims, and only the
second is the upgrade.

**THE CASCADE IS UNMEASURED IN SIZE AND IN DIRECTION, AND THE SECOND HALF OF
THAT IS EASY TO GET WRONG — a draft of this paragraph asserted the direction was
"not in doubt" while the next paragraph refuted it.** Solver search is NOT
MONOTONIC in its lemma set: `q-peek.peek-is-head` below proves in 2,294 rlimit
lemma-free and diverges at 400M with its twelve lemmas, so REMOVING
`preserves-counts` from props 3-6 could leave them unchanged, break them, or
make them cheaper. What is established is that cold re-derivation asks a
DIFFERENT question of those four properties than this measurement did. Which way
it answers needs the cold job that has never completed in CI (#193).

**`oath hint` is not the remedy, and the kernel says why.** Three admitted count
lemmas did not recover the proof at 4M, and at 400M the hinted run grew to
4109MB in 15 minutes against an unhinted CI run that completed in 51 — consistent
with `prove.go`'s own measured note that admitting legitimately-relevant lemmas
can strangle a goal (`q-peek.peek-is-head`: 2,294 rlimit lemma-free, divergent
at 400M with its 12). The 400M hinted attempt was guard-aborted, so it is
unmeasured rather than refuted.

Disposition: **stay on 4.16.0 and downgrade local Homebrew to match.** Not
because 5.3.1 is worse at proving — it is better at 32 things — but because the
one thing it is worse at is the exhibit the project cites as evidence it works,
and the cold-derivation cascade is unmeasured. The procedure for evaluating a LATER candidate is an
instruction and lives in `CLAUDE.md`, not here — its defaults are 5.3.1's
candidate set and a session reading only this file would dispatch them against a
different solver.

**Three instrument defects worth keeping, because all three reported health while
measuring something else.** A watchdog on `vm_stat` available held flat at
~2800MB through the entire memory emergency, because inactive pages count as
available while swap drains. Its replacement, on swap free, then nearly aborted a
healthy run at 332/680 — macOS had RESIZED total swap 5120->4096MB, so the
denominator moved rather than the pressure, and an unrelated stalled process was
holding 2.47GB. Both measured a population the run does not own; keying on the
run's OWN z3 RSS is what worked. And the probe's verdict step read the record
BEFORE classifying the exit status, while the sweep flushes only after `proveOne`
returns — so on every signal kill the file existed and was empty, and the
signal-specific diagnosis was unreachable in precisely its primary case. The
right words existed and nothing could reach them.

## z3 5.4.1 measured against the 4.16.0 ledger — three confirmed regressions, the flagship among them

The second candidate evaluated under the two-measurement procedure, and the
first run where that procedure was followed rather than invented. Release
`b548bac48ef2452b4e09ea2945cf4b011d5f43fcf39e4799df268ee7e0769d85`, measured
against a ledger that `7911181` had just brought current with its own kernel —
so unlike the 5.3.1 round there was no nine-month kernel drift hiding inside the
baseline, and the gain figure needed no retraction.

**The control sweep was run first, and it earned its cost again.** Same kernel,
same method, same settled lemma state, same 4M budget, z3 the only difference:
**+7 and −5 out of 681.**

    5.4.1 proves, 4.16.0 does not        4.16.0 proves, 5.4.1 does not
    ----------------------------------------------------------------------
    e-div:0   division-identity          config-has-key:1  finds-head
    e-div:2   shift-by-divisor           gh-group:0        it-is-repository-…
    e-mod:3   periodic                   gh-spec-secret:0  is-usable
    gh-line-ok:2 the-old-four-field-…    rot-hl:6          decomposes-in-range
    rot-h2:0  zero-is-identity           t-insert:0        insert-count-inserted
    rot-h2:5  periodic-in-length
    secret-is-usable:5 latin1-is-usable

One further status change is NOT a lost exhibit: `f-scale-inv:0 recovers` goes
`refuted` → `unknown`. Its `falsified` level is decided by the DETERMINISTIC
verify pass (54 hash-seeded cases, counterexample `-1.6666666666666667f`), not
by the solver, so a candidate that merely stops refuting it moves no ledger
verdict. Reading it as a lost refutation would be the standing mistake — an
implementation limit reported as a semantic fact — arriving one layer out from
where the procedure warns about it.

**THE CANDIDATE SET IS DERIVED FROM THE LEDGER, NOT FROM THE A/B DIFF, AND THAT
DISTINCTION IS WHAT CAUGHT THE FLAGSHIP.** The two derivations are not the same
set, and the difference is exactly one property:

    A/B diff at 4M        5 properties — 4.16.0 proves them, 5.4.1 does not
    ledger comparison     6 — those 5, PLUS sort:2

`sort:2 preserves-counts` is `unknown` at 4M under BOTH solvers, because its
ledger verdict was derived at the normative 400M. So it cancels out of any
differential taken at the reduced budget and is invisible there:

> **A DIFFERENTIAL AT A REDUCED BUDGET IS BLIND TO EVERY REGRESSION IN A
> PROPERTY THAT BUDGET DOES NOT SETTLE FOR EITHER SIDE.** Two solvers failing
> the same goal cheaply look identical, whatever they would do at the budget the
> ledger actually used.

The A/B sweep remains necessary — it is what disciplines the GAINS, which is the
direction the 5.3.1 round got wrong — but it is the wrong authority for the
candidate list. The ledger is. `CLAUDE.md` already specified that derivation and
now carries the reason; the reason is this property.

The control is also what keeps the gains honest in the other direction: under
4.16.0, `rot-h2:0` and `secret-is-usable:5` are themselves ledger-proven
properties that do NOT prove at 4M, so 5.4.1 reaching them inside 4M is a
conservative gain measured against more than the diff shows.

**Then the normative budget settled all six.** `rlimit=400000000`,
`z3_memory_mb=0`, `wallcap=3600s`, run 49147932583:

    target             status        caps  pin    wall    verdict
    ------------------------------------------------------------------
    config-has-key:1   proven        0     True    151s   not a regression
    gh-spec-secret:0   unknown       0     True     84s   CONFIRMED REGRESSION
    gh-group:0         unknown       0     True    153s   CONFIRMED REGRESSION
    sort:2             unknown       0     True   1895s   CONFIRMED REGRESSION
    t-insert:0         invalidated   1     True   4591s   indeterminate
    rot-hl:6           invalidated   2     True   7237s   indeterminate

Three verdicts, not candidates: `unknown` at the normative budget, zero capHits,
a script matching `fixtures/prove/scripts.txt`, clean exit. Every escape the
procedure enumerates is closed. The two `invalidated` rows are SPEC §7.2's "no
valid negative verdict exists" and are NOT losses — they are not measured, and
`rot-hl:6` reached that state under 5.3.1 as well, at the same wall cap.

`config-has-key:1` is the row worth noticing: a 4M loss that the normative
budget clears entirely, which is the reduced-budget asymmetry paying out exactly
as predicted rather than as argued.

**Disposition: stay on 4.16.0.** The count is net +1 at 4M and that is the wrong
statistic to decide on. What the normative budget shows is three machine-checked
properties lost, including `sort.preserves-counts` — the 7/7 exhibit
`CLAUDE.md` names first — and `gh-spec-secret:0`, which takes a definition from
`proven` to 0/1 eight hours after `7911181` promoted it. The cold-derivation
cascade makes it worse and remains unmeasured: `sort`'s props 3–6 proved here
WITH `preserves-counts` recorded as a lemma, and a real upgrade re-derives
without it.

**THE SAME FLAGSHIP PROPERTY NOW FAILS UNDER TWO CONSECUTIVE CANDIDATE
SOLVERS.** 5.3.1 and 5.4.1 both return `unknown` on `sort:2` at 400M where
4.16.0 proves it. One is an incident; two is a property of the upgrade path.
5.4.1 is strictly worse than 5.3.1 by this measure: same +7 gains, three
confirmed losses against one. What a session should DO with that is an
instruction and lives in `CLAUDE.md`, not here — this entry is the evidence it
rests on, and recording the procedure in both places is how the last four
superseded copies of things got made.

**ONE SENTENCE OF THIS ENTRY WAS WRONG. IT IS CORRECTED HERE RATHER THAN
DELETED, BECAUSE A READER WHO ACTED ON IT NEEDS TO MEET THE CORRECTION.** It
read that `bad-reverse:0 involution` was BANKABLE without any version change,
and that the property stays unproven in `fixtures/prove/outcomes.json` only
"until a `prove` run under the PINNED solver records it".

The measurement behind it is sound: `involution` proves at 4M under both
solvers while the ledger records it unproven. The inference is false. A `prove`
run DOES write the verdict — and `verifyDef` strips it again, because
`oath/verify.go:159` clears `ProvenProps` for any `falsified` definition,
`prove_worker.go:675` skips such a definition, and the Rust kernel never derives
one. So the ledger records that property unproven **BY DESIGN, not by
omission**, and a bank attempt was made under the pinned solver and reverted:
the single-def path writes a verdict the worker and the second kernel would
never produce, which full conformance would surface as a divergence. #215
carries the scope question underneath it — SPEC §5 states retention per
PROPERTY, both kernels enforce it per DEFINITION — and `oathrs/DIVERGENCES.md`
entry 89 carries the measurement.

What stands unchanged is the rest: were it bankable, `bad-reverse` would stay a
`falsified` exhibit, because prop 1 (`antidistributes-over-append`) is the honest
refutation it exists to carry. One property would move; the level would not.

## z3 5.5.0 recovers the flagship and still fails rung 0 — and the instrument lied twice before the measurement did anything wrong

First candidate evaluated under the flip criterion rather than on judgement, and
the first to be refuted at step 0 alone: three probe jobs, no corpus sweep, 24
seconds to 138 seconds each. The whole evaluation cost less than one goal of the
5.4.1 round.

    property                            status    caps  pin   wall   verdict
    ---------------------------------------------------------------------------
    sort:2            preserves-counts  proven    0     True     6s  not a regression
    gh-spec-secret:0  is-usable         proven    0     True     2s  not a regression
    gh-group:0        it-is-repository- unknown   0     True   138s  CONFIRMED REGRESSION
                      then-event

**`sort.preserves-counts` PROVES IN SIX SECONDS.** Both 5.3.1 and 5.4.1 returned
`unknown` on it at the full 400M. The 5.4.1 entry called that "a property of the
upgrade path" rather than an incident, and this retires the general form of that
claim: it was a property of two consecutive versions. What survives is the
narrower, still useful statement — the flagship is the property most sensitive to
a version change, in both directions.

**Disposition: the pin stays at 4.16.0.** `gh-group:0` is `unknown` at the
normative budget with zero capHits on a script matching
`fixtures/prove/scripts.txt`, which closes every escape the procedure enumerates,
so it is a verdict and not a candidate. One confirmed loss ends the evaluation —
that is rung 0 of the criterion working as designed, and a candidate that is
better than its two predecessors still does not clear it.

### Two instrument failures, both caught, neither in the measurement

**THE PROBE'S JOB CONCLUSION IS NOT ITS VERDICT, AND A SUMMARY BUILT FROM
CONCLUSIONS REPORTED A CLEAN RUN.** All three jobs ended `success`, including the
one printing `CONFIRMED-REGRESSION`: the workflow reserves `exit 1` for
`refuted`, because failing a job on a regression conflates *the instrument broke*
with *the measurement found something*. That is the right design and it makes the
run-level conclusion carry no information about the outcome. What exposed it was
not the design review — it was the run settling in two minutes when `sort:2`
alone had taken 1895s under 5.4.1. A suspicious DURATION, not a suspicious
status. The rule now lives in `CLAUDE.md`.

**AND A FACT ABOUT THE HOST WAS ASSERTED FROM A FACT ABOUT AN ARTIFACT.** The
probe's install step had hardcoded the asset name `z3-<ver>-x64-glibc-2.39.zip`,
which upstream stopped publishing after 5.4.1 — from 5.4.2 the x64 Linux build is
`-x64-glibc-2.43.zip`, so the dispatch would have 404'd. That much was real, and
the repair (the asset filename becomes an input; the binary is FOUND under the
unpacked tree rather than constructed) stands.

The claim attached to it did not. The commit asserted that the glibc-2.43 build
"does not start on the runner image (24.04, glibc 2.39)" and that the release's
manylinux wheel was therefore the only way to probe any version past 5.4.1. The
GLIBC_2.43 requirement was measured, read out of the binary's own version
requirements. The RUNNER half was never measured at all: `ubuntu-latest` is
`ubuntu-26.04`, which the job log says plainly, and a control probe under the
release zip ran it without complaint.

> **A REQUIREMENT READ FROM AN ARTIFACT IS NOT A CLAIM ABOUT THE HOST THAT WILL
> EXECUTE IT.** One half was measured and the other was supplied from memory, in
> a single sentence, with the measured half making the whole sound checked.

The same control bought the second answer for free, because it re-ran the
property that HAD regressed under the other build:

    gh-group:0, wheel build        unknown, 0 capHits, pin matched,  138s
    gh-group:0, release-zip build  unknown, 0 capHits, pin matched,  593s

Same verdict, 4.3x the wall time. That is consistent with the rlimit being a
logical work counter — an outcome bounded by it would then be build-stable while
timings are not.

**AND THAT SENTENCE IS WHERE A THIRD OVERCLAIM WAS CAUGHT, IN THE SAME SHAPE AS
THE OTHER TWO.** A draft of this paragraph read "so an outcome under it IS
build-stable… now evidence instead of reasoning". It is ONE property. One
agreement does not establish build-stability, the 4.3x timing spread is itself a
reason not to assume the builds are interchangeable, and the probe pins asset
BYTES precisely because they might not be. The supportable sentence names the
property; the tempting one quantifies over all of them.

What the control does NOT shrink, either — the third correction, and the only
one that would have cost real time: a draft said adopting a later solver needs
the conformance workflow's asset filename changed "and nothing more".
`conformance.yml` carries FOUR pin blocks, each embedding the release-tag URL
(the version twice), the pinned sha256, and the extracted directory added to
`PATH` — plus the step name, and `fixtures/prove/outcomes.json`'s `solver` field
and `oath/bridge.go`'s constant outside the workflow. Changing only the filename
fails the digest check, and changing only the URL leaves `PATH` pointing at a
directory that does not exist. Those four blocks are themselves one fact written
four times, which is a duplication this repo would normally have removed
already; the flip is when it stops being free.

### What the register did, and what it is not

`sort:2` and `gh-spec-secret:0` stay in the step-0 register even though 5.5.0
proves both. The register is the cumulative set of what SOME candidate lost, not
a list of currently-failing properties — a later version can lose again what this
one recovered, and 5.5.0 is itself the evidence that these verdicts move in both
directions.

## What the pin gate is actually made of: `gh-group:0` proves only under one solver's instantiation order (#216)

The register's one blocking member, taken apart locally — six runs, 1s to 242s
each, no CI. Every script was dumped from the committed store and hash-verified against
`fixtures/prove/attempts.txt` before use; the rlimit is prepended outside the
hashed core (§7.2), so the runs vary the SOLVER and nothing else.

    lemma-free attempt (the one carrying the verdict)
    solver   result             wall   rlimit-count   quant-inst   rlimit/inst
    -------------------------------------------------------------------------
    4.16.0   unsat (PROVEN)       1s      1,986,457       41,834            47
    5.3.1    unknown            123s    400,003,239    1,294,037           309
    5.5.0    unknown             14s    400,003,239       96,867         4,129

    direct attempt (what fixtures/prove/scripts.txt pins)
    4.16.0   unknown             72s    400,003,558    7,475,013
    5.3.1    unknown            242s    400,003,558    9,087,079
    5.5.0    unknown            152s    400,003,558    2,824,345

**The property is a CLOSED GROUND equation** — empty binders, two string literals
— but `Str` is an inductive codepoint datatype, so each literal is a ~40-deep
`SCons_Str` chain against 27 uninterpreted functions and 27 quantified axioms.
Nothing is searched; terms are unfolded. Provability is a property of E-matching
ORDER.

**Three things the measurement refuted, which is why it was worth running rather
than reasoning about.**

*The lemma library does not explain the candidates' failure — and it demonstrably
harms the PINNED solver.* The `direct` attempt fails under all three, including
4.16.0, where adding the library turns `unsat` into `unknown`: that is a measured
harm. For 5.3.1 and 5.5.0 both forms are already `unknown`, so no effect on THEM
is demonstrated at all — which is precisely why the library cannot be the reason
they miss the lemma-free proof. Saying it "hurts everyone equally" would claim an
effect the data cannot show. Its 11 added assertions are mostly inert for this goal — five ground facts about
unrelated literals, plus `∀ q0 q1. fn_str_split q0 q1 ≠ Nil` whose trigger
matches every split term; `fn_str_split` applications go 11 → 30 and `SCons_Str`
nodes 294 → 570. A second instance of the `q-peek.peek-is-head` effect.

*The exchange rate DID change; it just does not EXPLAIN the failure.* Those are
different claims and an earlier draft of this paragraph collapsed them, announcing
the hypothesis "refuted". The change is measured: on the direct script all three
exhaust at an identical rlimit-count while instantiations differ 2.8M/7.5M/9.1M,
so a unit of rlimit buys 2.6x fewer instantiations under 5.5.0 than under 4.16.0.
What is refuted is its SUFFICIENCY as an explanation — 4.16.0 proves the goal in
41,834 instantiations and 5.3.1 performed **31x that many and still missed it**,
so a solver with ample instantiations to spare still fails. At least part of the
difference is which terms get instantiated, not how many.

*And 5.3.1 fails it too, which nothing knew.* It was never probed under 5.3.1 —
that round's targets came from the A/B diff, before the ledger-derived rule
existed. A session-level claim that it had "failed three consecutive candidates"
was made BEFORE this run and was unsupported by the record at the time; it is
true now because it was measured, not because the record said so. The order
matters: the claim preceded its evidence.

**And the byte oracle pins a script the pinned solver cannot discharge.**
`scripts.txt` records the `direct` attempt per property; the sequence tries
`lemma-free` first and wins there, so for this property the pinned script never
executes — and run deliberately, 4.16.0 returns `unknown` on it. The verdict rests
on an attempt `scripts.txt` does not pin and `attempts.txt` does. A concrete
instance of the gap #139 was opened about, rather than an argument for it.

**The durable shape, which is this file's own rule arriving from the solver
side.** `CLAUDE.md` says PROVE OVER THE STRUCTURAL MODEL. A ground equation over
deep datatype literals uses none of it — no induction, no general law, only
unfolding — so its proof is an accident of search order, and the ledger's
`proven` here means "4.16.0's E-matching reaches this in 42k instantiations". One
margin makes the fragility concrete: the proof costs 1,986,457 rlimit against
`proveLemmaFreeRlimit`'s 4,000,000, **2.01x headroom**. Name the budget, because
an earlier draft called it "the cheap sweep's allotment" and that understated the
finding: 4,000,000 is a KERNEL CONSTANT bounding the lemma-free attempt on every
run, the normative one included, so the margin is not an artifact of measuring
cheaply. The budget that discharges this goal is the one the attempt carries, not
`proveRlimit`.

What is NOT claimed: 146 of 681 per-object properties have empty binders, and
nothing here says the other 145 are fragile. The measured claim is about this property.
Sizing the class would take the rlimit cost of every proven property under the
pinned solver, which no fixture records today — the cheapest next measurement if
the question is ever worth answering.

## Sizing the class `gh-group:0` belongs to: 546 proven properties, both solvers, one loss (#216)

The entry above closed by naming the missing measurement — *the rlimit cost of
every proven property under the pinned solver, which no fixture records today*.
This is that measurement, plus the candidate arm it makes possible.

**The instrument is the prover's own observer seam, not a re-enumeration.**
`TestProveReasonsSweep` drives `proveOne` through `proveObserver`, so every
attempt's strategy, verdict, consumed rlimit and z3 reason come from the real
prove path. It calls `proveOne` deliberately rather than `apiProve`, so it writes
no verdicts and the store does not move under the measurement. One property per
invocation (`OATH_SWEEP_ONLY`) into its own output file, because the sweep uses
`os.Create` and a shared path silently keeps only the last record — measured, not
assumed. Serial throughout: `GOMAXPROCS=1`, one z3, the observer seam `t.Fatal`s
if a second prover publishes telemetry concurrently.

**THE UNIVERSE IS PER-OBJECT, AND SAYING SO IS NOT PEDANTRY.** A verdict is a
fact about the HASH. The store holds 278 live names over 276 distinct objects —
`rot`/`rot-f` and `Interval`/`Run` each alias one object — so the per-name ledger
reads 688/549 where the per-object corpus is 681/546. The entire 7-property,
3-proof difference is those aliases. Two independent routes agree on 546: a
structural walk of every live object's properties, and the sweep's own record
count. Three apparent "failures" in each arm were `rot-f:0/1/2`, which is not a
failure — the sweep keys on the canonical live name.

**THE CONTROL IS CLEAN: the pinned solver re-derives all 546 of its own ledger
verdicts.** Without that line none of the rest is evidence, because a sweep that
cannot reproduce the baseline cannot adjudicate a candidate.

    arm                  outcome over the 546-property pinned-proven baseline
    ------------------------------------------------------------------------
    4.16.0 (pinned)      546 proven  — the control
    5.5.0 (candidate)    543 kept, 1 VALID NEGATIVE, 2 UNDETERMINED (aborted)

`undetermined` rather than `not measured`: both were run repeatedly — at 300s, at
1800s, and one script for eight hours — and every attempt was INVALIDATED without
yielding a valid outcome. They were measured at length; what they lack is a
verdict.

**The class has exactly one confirmed member: `gh-group:0`.** It is a valid
negative by the rule and not by inspection — every one of its attempts exhausted
its own budget with z3 reason `canceled` (lemma-free 4,003,239 of 4,000,000;
direct 400,003,558 of 400,000,000), which is what SPEC §7.2 requires before a
non-verdict counts as an outcome. It carries only two attempts because it is
ground: `inductionEligible` is computed from BINDERS, so a goal with none skips
induction and its direct attempt receives the full budget.

**THE TWO UNRESOLVED PROPERTIES STAY UNDETERMINED, AND NO AMOUNT OF WALL CLOCK
SPENT HERE HAS DECIDED THEM.** `rot-h3:6` and `rot-hl:6` return
`invalidated` under 5.5.0 — a wall-cap hit, §7.2's "no valid negative verdict
exists". Re-running them at a higher cap was the obvious repair and it failed
twice, at 300s and at 1800s per attempt. Running the deciding script directly at
the normative budget — sound, because an outcome is a pure function of (script
bytes, solver version, rlimit), and the enumerated `direct` bytes hash-match both
the executed attempt and the committed fixture — aborted again after **8 hours of
100% CPU on one subgoal of one strategy** (28,807s), and its `direct-fallback` —
the only remaining attempt that could still have returned `unsat` — aborted too at
a 4-hour bound (14,400s). Roughly twelve hours of solver time on one property,
yielding no verdict.

**The harness driving that run then printed `RESOLVED = unproven`, from two
environmental aborts.** Its classifier keyed on `VERDICT == unsat` and fell
through to `unproven` when a killed attempt printed no verdict at all — the same
conflation the prove path gets right by recording a cap hit as `invalidated`. It
was predicted before the run and the raw `EXIT`/`TELEM` lines were used instead,
so nothing downstream inherited it. Recorded because a throwaway measuring script
reproduced, unprompted, the exact defect class this file warns about: the
distinction is not obvious enough to survive being written in a hurry.

**AN ABORT IS EVIDENCE IN NEITHER DIRECTION, AND AN EARLIER DRAFT OF THIS ENTRY
GOT THAT WRONG.** It argued that because a valid negative requires EVERY attempt
to exhaust its budget, and an aborted attempt never does, these two could only
ever resolve as *kept* — never as losses. That reasons from a property of THIS
RUN to a property of the WORLD. On a host fast enough to reach the rlimit, the
same attempt would terminate, and its budget exhaustion would be a perfectly valid
negative. The abort shows only that this host did not finish; it forecloses
nothing. Which is this project's standing error — *an implementation limit
reported as a semantic fact* — committed in the act of writing it down, and caught
by review rather than by re-reading.

**So the measured class size is ONE confirmed member of 546, with TWO
undetermined: between 1 and 3, not exactly 1.** `gh-group:0` is the only member
established, and deciding the other two needs more COMPUTE TIME than this
measurement spent — not different hardware. This host would very likely reach the
deterministic rlimit given a large enough wall cap; 8 hours on one attempt was the
budget chosen, not a ceiling discovered.

Both prove under the pin in a SINGLE lemma-free attempt — 413,532 and 1,032,642
rlimit, under a second. Under 5.5.0 they burn six attempts, discharging one
induction subgoal at ~3,005 rlimit while a sibling exhausts 4,000,000.

**AND THE KERNEL ALREADY STATES WHAT THAT MEANS.** `proveRlimit`'s own comment:
*"a kernel whose wall cap fires before rlimit exhausts is running on pathological
hardware and MUST report the run as non-conformant."* Under 5.5.0 the wall cap fires before
rlimit exhausts on this host at every cap tried — 300s, 1800s, and an 8-hour
direct run that was aborted still short of the budget. **Stated at exactly that
width:** no conformant run COMPLETED within the caps tested. It is not that none
can exist, because `proveWallCapDefault` is configurable
(`OATH_PROVE_WALLCAP_SEC`) precisely so a slower machine can raise it, and the
8-hour run never reached rlimit to prove otherwise. What the pin decision rests on
is the cost ratio, which is not in doubt: under a second against more than eight
hours, on a goal the pin discharges in one attempt.

**What the cost distribution says, including one stale constant.** ONE definition
throughout, because an earlier draft mixed two and the totals then did not
reconcile: the cost of a proof is the rlimit consumed by the attempts that
RETURNED UNSAT — the attempts that actually constitute it — excluding failed
subgoal probes that a sibling later supersedes. Over the 546 proven properties:
min 14, p50 2,252, p90 38,752, p99 2,218,317, max 158,981,550
(`secret-is-usable:5`), total 233,459,018.

    oath/prove.go:47   const proveRlimit = 400_000_000 // 3.5x the heaviest successful proof

That comment was stale: 400,000,000 / 158,981,550 = **2.52x**. A true 3.5x would be
556,435,425. Nothing was broken — the corpus grew a heavier proof after the
constant was calibrated, and no gate reads a comment. REPAIRED SUBSEQUENTLY, in
the kernel comment and in SPEC §7.2's calibration parenthetical, which carried
the same figure as `~115M` and `3.5x` — two copies of one unchecked number, both
self-consistent and both wrong. Both now state a DATED SNAPSHOT and say that
nothing re-derives it; `oathrs/src/prove.rs` carries a third copy, deliberately
left for the blind kernel to correct from the specification.

**93.2% of proven properties are decided by a NON-`direct` attempt** — 509 of 546
(lemma-free 397, induction-lemma-free 79, induction 20, recursion-induction 7,
lexicographic 3, induction-instantiated 2, direct-fallback 1; `direct` 37).

**THAT IS NOT THE BYTE ORACLE'S DECLINED SCOPE, AND THREE DRAFTS IN A ROW GOT THE
SCOPE WRONG BY ANSWERING FROM THE STRATEGY NAMES.** They said 37/509, then 38/508,
then "at least 39" — each correct about the previous omission and blind to the
next, which is this file's own signal that a recogniser is enumerating spellings
instead of deriving a population. The question is not which STRATEGY won; it is
whether the bytes of the attempts constituting the proof are the bytes
`scripts.txt` pins. Derived from the fixtures themselves — every proven property's
winning-strategy attempts, hashed through `attempts.txt`, compared against that
property's `scripts.txt` entry:

    byte-oracle COVERED  :  67 of 546  (12.3%)   direct 37, lemma-free 29, direct-fallback 1
    byte-oracle DECLINED : 479 of 546  (87.7%)   lemma-free 368, induction-lemma-free 79,
                                                 induction 20, recursion-induction 7,
                                                 lexicographic 3, induction-instantiated 2

Two facts the strategy names hide, and both cut against the earlier answers.
`direct-fallback` emits bytes IDENTICAL to `direct` — the budget is a runner
option outside the hashed core — so it is covered despite not being `direct`. And
`lemma-free` SPLITS: 29 of its 397 wins are covered, because for those the
relevance filter admitted nothing and the lemma-free script is byte-for-byte the
direct script; the other 368 carry lemmas and are not. So the declined set is
neither "the non-direct attempts" nor "the induction-phase scripts" — it is every
proof whose deciding bytes differ from the one hash per property that
`conformance.sh` compares.

This is NOT the discovery of a gap. That scope comment already states the declined
guarantee, its recovery path, and the case it costs. What the census adds is the
MAGNITUDE — 87.7% of proven properties in this corpus — which is the kind of fact
#139 can be ranked with, and the earlier 6.8%/93.2% reading had it both reversed
and measuring the wrong thing.

**HEADROOM IS REFUTED AS A FRAGILITY PROXY, which was the measurement's own
hypothesis.** Ranking proven properties by consumed/budget against the attempt's
OWN budget puts `gh-group:0` third:

    f-double:0            2,287,440 of   4,000,000   57.2%   lemma-free
    gh-group:3            2,218,317 of   4,000,000   55.5%   lemma-free
    gh-group:0            1,986,457 of   4,000,000   49.7%   lemma-free
    rot-h2:2              1,647,505 of   4,000,000   41.2%   direct
    secret-is-usable:5  158,981,550 of 400,000,000   39.7%   direct

The proxy fails in both directions. `gh-group:3` — same definition, also ground,
a 28-char literal, second-tightest headroom — proves under 5.5.0 at **431,774, five
times cheaper than under the pin**. `f-double:0`, the tightest of all, is kept.
Meanwhile the one property that IS lost sits at rank 3. Fraction-of-budget does not
order fragility, and the ranking must be computed against each attempt's own
budget: a lemma-free proof is bounded by 4,000,000, so a fraction taken against
`proveRlimit` would understate it a hundredfold.

**The candidate is a RESHUFFLE WITH A CLIFF, not a uniform regression — and the
aggregate hides it.** Across the 543 properties proven under both, total proof
rlimit falls from 230,026,387 to 33,326,793 (0.14x) while the median barely moves
(2,252 → 1,953). The shared total reconciles with the 546-property total above
exactly: 233,459,018 less the three excluded (1,986,457 + 413,532 + 1,032,642 =
3,432,631). It reads as follows — the aggregate is dominated by a handful of large wins, chiefly
`secret-is-usable:5` at 44x cheaper and `rot-h2:0` at 812x. Fifteen properties get
>2x cheaper and seven get >2x dearer. The strategy that closes the goal CHANGES on
eight properties — `gh-spec-secret:0` moves lemma-free→direct, `secret-is-usable:5`
direct→lemma-free, `config-has-key:1` induction→lexicographic. **Solver search is
not monotonic between versions in either cost or strategy**, which is the
mechanism behind the ladder's rung-2 requirement: gains measured against a settled
lemma library are conditional on a lemma state a real upgrade dissolves.

**Structurally, ground-ness does not predict hardness.** Per-object, properties
with no binders prove at 121/146 = 82.9% against 425/535 = 79.4% for quantified
ones — ground properties are marginally EASIER, not harder. So the fragility
established for `gh-group:0` is not a property of groundness as a prevalence
matter; what the earlier entry argued is that THIS goal's proof is an accident of
E-matching order, and the class sizing neither strengthens nor weakens that.
Literal length does correlate with proof rate, but NOT monotonically, and
splitting the corpus by provenance shows the two INTERACT rather than stand in for
one another:

    longest Str literal in the property   props   proven   rate
    ---------------------------------------------------------------
    none                                    516      437   84.7%
    1-9                                      88       77   87.5%
    10-19                                    37       17   45.9%
    20-39                                    29       14   48.3%
    40+                                      11        1    9.1%

A short literal is marginally BETTER than none; the collapse starts at 10.

**An earlier draft called length and provenance COLLINEAR, and splitting the
corpus refutes that — they INTERACT.** Taking webhook code as
`apps/github-webhook/*` plus `examples/webhook.oath`:

    band     webhook code              everything else
    ----------------------------------------------------------
    none     104 props,  67.3%         412 props,  89.1%
    1-9       68 props,  83.8%          20 props, 100.0%
    10-19     32 props,  37.5%           5 props, 100.0%
    20-39     24 props,  37.5%           5 props, 100.0%
    40+       11 props,   9.1%          (does not occur)
    ----------------------------------------------------------
    all      239 props,  62.3%         442 props,  89.8%

Length carries INDEPENDENT signal inside webhook code — 67.3% down to 9.1% across
the bands, which provenance alone cannot produce since provenance is constant down
that column. Outside webhook code the effect vanishes entirely: all 30 properties
carrying a literal up to depth 39 prove, and depth 40+ never occurs. So a long
literal is costly only in this app's setting, and for the 40+ band SPECIFICALLY
the two cannot be separated at all, because that band exists nowhere else.

That is a sharper and weaker claim than collinearity, and it took splitting the
table to see: the figures as first reported — one length ladder and one provenance
ratio — were equally consistent with one effect or two, and asserting either from
them was choosing.

Measuring this at all required fixing the instrument twice, and both failures
reported a clean zero rather than an error. A walk keyed on `k == "str"` found no
literals ANYWHERE, because `Str` is an inductive codepoint datatype and a literal
is a chain of `SCons_Str` ctor applications. Keying on ctor-chain depth then
counted `List` and `Tree` chains as literals — 407 properties looked to carry one,
against 165 once the chain was restricted to `Str`'s own ADT hash. The control that
caught both: `gh-group:0` must report ~38, the depth its own write-up names.

**WHAT IS NOT CLAIMED.** One loss of 546 is a statement about the Oath corpus
under one candidate at one budget, not about programs. The structural cross-cuts
of that single loss — ground 1/121, quantified 0/425, literal depth 20-39 1/14 —
are one event sliced several ways, and n=1 supports none of them. Note the loss is
NOT in the worst literal band: `gh-group:0`'s chain is 38 deep, so it sits in
20-39, and the single proven property carrying a 40+ literal was KEPT. The two
undetermined properties carry no string literal at all (depth 0) and two binders
each, so they do not share `gh-group:0`'s shape in any respect. The candidate arm
proves against the SETTLED lemma library and therefore understates a real upgrade
by construction; only a cold re-derivation (rung 2) measures that, and it has not
run. And the two undetermined properties are undetermined only WITHIN THE WALL
BUDGETS TRIED — more compute time, on this host or another, could convert them in
either direction.
