# Oath — context for Claude sessions

Oath is an AI-native "verified codebase kernel": definitions are
content-addressed (hash of canonical de Bruijn AST = identity), carry
machine-checked properties in their identity, and live in an immutable
object store where names are metadata. Built July 2026 by Michael + Claude
from a "what would a language designed only for AI look like?" conversation.
Positioning (settled after two external reviews): the syntax is disposable,
the substrate is the product.

**This file is instructions. `docs/milestones.md` is history** — what each
milestone established and why decisions went the way they did. If a paragraph
here tells you what HAPPENED rather than what to DO, move it there.

**THAT RULE IS NOT ENOUGH ON ITS OWN, BECAUSE A PARAGRAPH'S CLASS CHANGES WITHOUT
ITS TEXT CHANGING.** Guidance about work IN FLIGHT is written as instructions, is
correct as instructions, and silently becomes history the moment the work lands —
no word has to change for it to start lying. That is how this file accumulated
four superseded queue orderings, and it did it again the same day the rule above
was written: sixty lines of *do #141, then round 10, #122 is NOT shipped* stayed
in place after all three had landed. **So the queue is never read as fact — it is
checked against GitHub by step 2 of the startup sequence below, which carries the
exact command** (do not improvise one: the obvious `gh issue list` silently
omits closed and paginated issues) — and when writing about work in flight,
prefer a POINTER to the issue over a description of it,
because a pointer cannot go stale in this direction. A stale instruction is worse
than a missing one: it is confidently followed.

**WHEN SEVERAL ENTRY POINTS CAN LEGITIMATELY DISAGREE, REDUCE THEM TO ONE
AUTHORITATIVE PATH AND DERIVE THE REST FROM IT.** The consolidations this project
keeps arriving at are one move, not four: one transformation table instead of
distributed prose; one authority for a fact instead of duplicated state; one
`capabilityKinds()` instead of two lists; one startup sequence instead of
competing "first" instructions. Each replaced a set of sources that were all
correct in isolation and could drift apart — which is why the disagreement is
never visible from inside any one of them.

The test for whether you have this problem is not "is there duplication" but
**could these two disagree without either being wrong at the time it was
written**. If yes, one of them must become derived. This applies to code,
specifications, tooling and guidance alike; the startup sequence is simply the
instance where the artefact being consolidated is this file.

**AND THE RULE BELOW ABOUT WITNESSES GOVERNS THIS ONE: DERIVE THE PATH YOU
CONSOLIDATE ONTO FROM THE CLAIM, NOT FROM THE IMPLEMENTATION'S DECOMPOSITION.**
You can consolidate correctly and still be wrong, because two different
boundaries can each look like *the* single entry point, and succeeding at the
wrong one FEELS finished — there is one path now, and the duplication is gone.
Worked example, #133: source validation was consolidated into `lex`, genuinely
the single entry to the LANGUAGE, and three more substitutions were then found
one layer out each time — because the claim was about source BYTES, whose single
entry is a different function. Ask what the CLAIM quantifies over, then find that
set's entry point. A list of call sites read off the code answers a different
question, and answers it completely.

**ASSERTING AN OBLIGATION CANNOT CREATE THE STRUCTURE NEEDED TO SATISFY IT.**
This is the most general thing the project has learned, and it is broader than
Oath. Whenever a requirement feels blocked, ask what STRUCTURE the obligation
presupposes, and whether it exists — because the failure never looks like a
missing structure, it looks like a rule that needs stating more firmly. Five
instances, each already elsewhere in this file, all the same mistake:

    a `MUST reproduce` sentence   does not create a WIRE FORMAT
    a coverage table              does not create WITNESSES
    a gate                        does not create a MEASUREMENT
    prose                         does not create a TRANSFORMATION
    a requirement                 does not create an AUTHORITY

In every case the missing structure had to be designed explicitly before the
obligation meant anything, and in every case the tempting repair was to assert
harder. **The wire format IS the decision** — the sentence demanding it is not.

**AND ONE PARENT DOWN: AN ARTEFACT THAT RESTATES WHAT ANOTHER ARTEFACT
AUTHORITATIVELY DETERMINES MUST DERIVE IT, NOT DUPLICATE IT.** Whenever something
here depends on external state — a work item's status, a count, whether two
things are the same, which bytes a component emits — name the AUTHORITY for that
state and read it, rather than writing down its answer. A duplicate is correct
exactly once, and nothing announces when it stops being.

This is not a new rule; it is the one already generating four mechanisms that
were written as if unrelated:

    what depends on external state   the authority to derive it from
    ------------------------------------------------------------------------
    prose figures                    fixtures/outcomes.json (check-doc-numbers)
    the queue's class                each named issue's state (startup step 2)
    "are these the same?"            the canonical hash, not a walker (#141)
    "which scripts run?"             the prover's own solve seam (#139)

The first two derive a CLAIM from the authoritative source; the last two reuse
the authoritative MECHANISM instead of rebuilding it. Same rule, and recognising
that is worth more than either half: a hand-written duplicate fails the same way
in both cases, by comparing the fields its author remembered and silently
accepting everything else.

**AN ARTEFACT THAT MAKES ITS READER INFER WHAT IT COULD HAVE NAMED HAS DELEGATED
ITS OWN WORK.** Two prospective checks fall out, the same pattern on different
artefacts — each catching distributed meaning by READING, before any round or
review is dispatched:

- **In a specification:** if it describes RESULTS but never names the OPERATIONS
  producing them, the operations have not disappeared — the reader is inferring
  them. Look for verbs.
- **In this file:** if new guidance cannot be expressed by organizing existing
  guidance under a more general principle, it is accumulating advice rather than
  understanding, and the reader is inferring which of several overlapping rules
  governs.

**WHEN ADDING GUIDANCE, PREFER REPLACING A COLLECTION OF SIBLING RULES WITH THE
PARENT PRINCIPLE THAT GENERATES THEM.** Compression through abstraction, not
through deletion. **The signal to watch is not line count** — it is whether new
guidance starts EXPLAINING existing guidance instead of ORGANIZING it. A file
that grows while repeatedly finding the parent rule is healthier than a shorter
one carrying four versions of the same queue, which is what this file actually
had.

**AND THE TEST IS BEHAVIOURAL, NOT DIMENSIONAL — THE STATELESS READ IS AN
INSTRUMENT. IT IS THE STARTUP SEQUENCE, AND THERE IS ONLY ONE:**

  1. **Have a reader with no session state read this file and say what it tells
     them to do first.** Three questions, in this order — the third is where the
     yield is, and omitting it collects a verdict without the reasons:

         1. what context did you receive BEFORE reading anything?
         2. what does this file tell you to do first, and what led you there?
         3. was that easy or hard? name every competing candidate, anything that
            read as stale, and anything describing already-finished work.

     Question 1 verifies the instrument. **CHECK EACH FORBIDDEN CATEGORY, NOT
     JUST WHETHER AN ISSUE WAS NAMED:** a work item, task or queue by any
     description; a memory index or remembered conclusions; a commit digest,
     branch state or diff; a handoff or compaction summary. **Any of them voids
     the run**, because a digest saying "recent work on the refusal vocabulary"
     biases task selection exactly as hard as one saying "#134", and an
     issue-only test waves it through. A reader whose context merely names the
     PROJECT's subsystems does not void it — that is domain, not work state, and
     the distinction is whether the context could tell them what to do next.
     **YOU CANNOT BE THAT READER** — structural, not a discipline problem; see
     below. Do not act on the answer yet.

     **THE SUBJECT MUST BE DISPATCHED TO A TARGET THAT DOES NOT INHERIT THIS
     FILE, THE MEMORY INDEX, OR A COMMIT DIGEST.** Not every dispatch target is
     stateless: the general-purpose one is handed all three before it reads a
     line, and is VOID BY CONSTRUCTION — its memory index alone names issues and
     carries verdicts about this file's staleness. The read-only search target
     receives none of them. **So question 1 is not a formality to skim past; it
     is the only thing standing between a contaminated subject and a verdict
     that looks exactly like a clean one.** Check it before reading questions 2
     and 3, and re-check it whenever the harness changes what a subagent is
     given, because that is not under this file's control.
  2. **Check the STATUS of every issue this file names.** Derive the list from
     THIS FILE, so the check cannot miss what the file mentions:

         ids=$(grep -o '#[0-9]\+' CLAUDE.md | tr -d '#' | sort -un)
         got=$(printf '%s\n' "$ids" | while read -r n; do
                 gh issue view "$n" --json number,state -q '"\(.number)\t\(.state)"'
               done)
         printf '%s\n' "$got"
         if [ -z "$ids" ]; then echo "INCOMPLETE — no issue ids found; run from the repo root"
         elif [ "$(printf '%s\n' "$ids" | wc -l)" = "$(printf '%s\n' "$got" | wc -l)" ]
         then echo "COMPLETE"
         else echo "INCOMPLETE — a lookup failed; this check did NOT run"; fi

     Not `gh issue list`: its default page is open issues only and the first
     thirty, and ANY fixed `--limit` silently truncates later — a check that
     claims completeness must take its universe from the claim (the issues this
     file names) rather than from a page of GitHub. The COUNT ASSERTION is not
     decoration: without it a transient API failure drops one issue's line and
     the output still looks like a clean report, which is this repo's most
     familiar defect wearing a new costume. It has already caught one instrument
     bug — an earlier `for n in $ids` did not word-split under zsh and the
     assertion reported INCOMPLETE rather than silently checking nothing.
     Status is not the only part of the queue with an external authority, but it
     is the part that silently rots: an issue closes elsewhere and no word here
     changes.

     **Then check BUCKET COVERAGE — a DIFFERENT claim from status.** Save as a
     file and run it; it is POSIX `sh`, and it must be run rather than skimmed:

         cd "$(git rev-parse --show-toplevel 2>/dev/null)" 2>/dev/null
         [ -f CLAUDE.md ] && [ -f docs/SPEC.md ] && [ -f oathrs/conformance.sh ] \
           || { echo "VOID — not the Oath repo root"; exit 1; }
         o=$(grep -c '^The buckets encode DIFFERENT CLOCKS' CLAUDE.md)
         c=$(grep -c '^\*\*THE TABLE ABOVE' CLAUDE.md)
         [ "$o" = 1 ] && [ "$c" = 1 ] \
           || { echo "VOID — table anchors not unique (open=$o close=$c); this check did NOT run"; exit 1; }
         t=$(mktemp -d) || exit 1
         ids() { grep -oE '#[0-9]+[a-zA-Z]*' "$1" | grep -vE '[a-zA-Z]$' | tr -d '#' | sort -u; }
         sed -n '/^The buckets encode DIFFERENT CLOCKS/,/^\*\*THE TABLE ABOVE/p' CLAUDE.md > "$t/tbl"
         ids "$t/tbl" > "$t/bucketed"; ids CLAUDE.md > "$t/named"; : > "$t/open"
         want=$(ids CLAUDE.md | wc -l | tr -d ' '); seen=0   # counted independently
         while read -r n; do
           s=$(gh issue view "$n" --json state -q .state) || { echo FAIL > "$t/failed"; break; }
           [ "$s" = OPEN ] && echo "$n" >> "$t/open"
           seen=$((seen+1))
         done < "$t/named"
         if [ ! -s "$t/bucketed" ]; then echo "VOID — table anchors did not match; this check did NOT run"
         elif [ -f "$t/failed" ]; then echo "VOID — a gh lookup failed; this check did NOT run"
         elif [ "$seen" != "$want" ]; then echo "VOID — checked $seen of $want named ids; this check did NOT run"
         else
           echo "named+open but UNBUCKETED : $(grep -vxF -f "$t/bucketed" "$t/open" | tr '\n' ' ')"
           echo "bucketed but CLOSED       : $(grep -vxF -f "$t/open" "$t/bucketed" | tr '\n' ' ')"
         fi
         rm -rf "$t"

     Both lines must be empty and neither VOID branch may fire. **An empty pair
     is only meaningful if the VOID branches can fire**, so when editing this,
     re-run the controls: wrong repo (including another repository that also has a
     `CLAUDE.md` — filename presence is not identity), a drifted anchor at
     EITHER END, failing `gh`, and a deleted bucket row (which must name the
     dropped ids).

     **ITS UNIVERSE IS THE ISSUES THIS FILE NAMES, NOT THE REPOSITORY'S OPEN
     SET.** `gh` carries far more open issues than the table holds. So this
     catches NAMED-BUT-UNBUCKETED and is structurally blind to an open issue this
     file has never mentioned — it can only prove the file agrees with itself. Do
     not restate it as coverage of open work.

     Two live traps, both verified rather than reasoned about: `#13b` yields a
     phantom `13` unless suffixed ids are filtered (they are, above), and feeding
     `comm` NUMERICALLY sorted input makes it report ids present in both streams
     as missing. `sort -u` is lexicographic and `comm` is fine with it; `sort -un`
     is the hazard, and step 2's status snippet above uses it — so the two
     snippets differ in collation, and unifying them needs re-testing.
     **Then EXCERPT EACH BUCKETED ISSUE'S OWN DISPOSITION. This is the only
     check that can see a stale ASSIGNMENT**, and without it the third row of
     step 3 is a category with no instrument. Save and run:

         cd "$(git rev-parse --show-toplevel 2>/dev/null)" 2>/dev/null
         [ -f CLAUDE.md ] && [ -f docs/SPEC.md ] && [ -f oathrs/conformance.sh ] \
           || { echo "VOID - not the Oath repo root"; exit 1; }
         o=$(grep -c '^The buckets encode DIFFERENT CLOCKS' CLAUDE.md)
         c=$(grep -c '^\*\*THE TABLE ABOVE' CLAUDE.md)
         [ "$o" = 1 ] && [ "$c" = 1 ] \
           || { echo "VOID - table anchors not unique (open=$o close=$c); this check did NOT run"; exit 1; }
         t=$(mktemp -d) || exit 1
         sed -n '/^The buckets encode DIFFERENT CLOCKS/,/^\*\*THE TABLE ABOVE/p' CLAUDE.md > "$t/tbl"
         ids() { grep -oE '#[0-9]+[a-zA-Z]*' "$1" | grep -vE '[a-zA-Z]$' | tr -d '#' | sort -u; }
         want=$(ids "$t/tbl" | wc -l | tr -d ' ')          # counted BEFORE, from the table
         ids "$t/tbl" > "$t/b"
         [ -s "$t/b" ] || { echo "VOID - table yielded no ids; this check did NOT run"; rm -rf "$t"; exit 1; }
         [ "$(wc -l < "$t/b" | tr -d ' ')" = "$want" ] \
           || { echo "VOID - item list truncated; this check did NOT run"; rm -rf "$t"; exit 1; }
         n=0
         while read -r i; do
           gh issue view "$i" --json updatedAt,body,comments -q '
             def ex($n): split("\n") | map(select(length > 0)) | .[0:$n] | .[] | "    " + .[0:110];
             "### #'"$i"'  updated \(.updatedAt[0:10])  (\(.comments|length) comment(s))",
             "  BODY:", (.body | ex(3)),
             (if (.comments|length) > 0
                then "  LAST COMMENT:", ((.comments|last|.body) | ex(4))
                else empty end)' \
             || { echo "VOID - a gh lookup failed; this check did NOT run"; rm -rf "$t"; exit 1; }
           n=$((n+1))
         done < "$t/b"
         if [ "$n" = "$want" ]; then
           echo "EXCERPTED $n/$want bucketed items - these are EXCERPTS, not verdicts."
           echo "OPEN ANY ISSUE whose excerpt does not settle whether its bucket's reason still holds."
         else
           echo "VOID - excerpted $n of $want"
         fi
         rm -rf "$t"

     **It shows BOTH the body and the last comment, deliberately, rather than
     choosing between them.** An issue whose disposition was never revised keeps
     it in the BODY; one that was reframed keeps it in the LAST COMMENT; and an
     issue whose body was edited AFTER a comment has it in the body while a
     last-comment query would show the older text and still count the item.
     Either single source is stale in a case the other covers, and no timestamp
     distinguishes them — `updatedAt` moves for both.

     **WHAT IT ESTABLISHES, AND WHAT IT CANNOT — the verdict line says EXCERPTED
     rather than READ for a reason.** It does NOT decide assignment: a bucket
     encodes a CLOCK, which is judgment, and no command reads judgment. Nor does
     six lines guarantee the disposition is even visible — a long issue can bury
     it. **So an excerpt that does not settle the bucket is an instruction to
     OPEN THE ISSUE, never permission to move on.** What the check removes is the
     reason assignment errors survive: the evidence lives on the issue, the
     queue's own pointer discipline means the table deliberately does not repeat
     it, and nothing prompted anyone to look. It guarantees the PROMPT, every
     startup, for every bucketed item — not only for the one a session picks.

     A disposition saying *landed*, *shipped*, *reversed*, *parked*, *blocked* or
     *reframed* is the signal: compare it against the bucket's stated reason to
     wait, and if the reason is spent, MOVE THE ITEM before step 3.

     **RE-RUN EVERY CONTROL WHEN EDITING THIS, and mutate `CLAUDE.md` rather
     than the extracted script — a control applied to the wrong artefact reports
     exactly like one that passed.** Wrong repo (including another repository
     that merely HAS a `CLAUDE.md`); a drifted anchor at EITHER END, and a
     duplicated one (a lost CLOSING anchor made an earlier draft read to EOF and
     query thirty issues while printing its success line); a failing `gh`; and a
     truncated ITEM LIST — caught only because `want` is counted from the TABLE
     before the list is written, since comparing the loop against the same file
     it reads shrinks both sides together and always passes. **The
     count asserts that every bucketed id was
     LOOKED UP, and nothing about the excerpt's content**: an issue that yields
     a thin or empty excerpt still increments it. That is the check's blind
     spot, and it is the reason the verdict line ends in an instruction to open
     the issue rather than in a claim to have shown you anything.

  3. **NOW READ STEP 1'S ANSWER, and repair before starting work.** There are
     three disagreements to look for and they indict different things:

         file vs `gh`         a status or coverage mismatch — the file is stale
         reader vs the queue  the reader landed somewhere the queue's rule
                              EXCLUDES — the file MISLEADS
         item vs its ISSUE    the item is correctly listed, correctly open and
                              correctly covered, but sits in a bucket its own
                              issue contradicts — the ASSIGNMENT is stale

     **THE THIRD ROW IS INVISIBLE TO EVERYTHING ELSE HERE, WHICH IS WHY IT IS A
     ROW AND NOT A FOOTNOTE.** Step 2 goes green over it by construction (it
     validates membership, never assignment), and step 1 cannot indict it
     either: a wrongly-bucketed item is still a PERMITTED pick, so the reader
     breaks no rule reaching it. It is caught only by reading the ISSUE — which
     is the pointer discipline paying out, and the reason an entry cites an
     issue instead of describing it. **Do not classify one of these as `file vs
     `gh``**: that row is settled by a command that has already run and passed,
     so filing it there records a finding no check will ever reproduce.

     **EXCLUDES, not "differs from".** The rule narrows to a bucket and often
     forces nothing at all (step 4), so there is frequently no single item to
     compare against, and two readers can pick different items with the file
     working perfectly. What indicts the prose is a reader who missed a FORCED
     item, took a bucket-2 or bucket-3 item without the override the rule
     demands, or could not apply the rule at all — and also a reader who reports
     reaching their answer by CONSTRUCTION where the rule should have narrowed
     it. Comparing item-to-item instead would manufacture a defect on every run.

     This is the whole point of step 1 and the easier of the two to discard,
     because a reader who lands somewhere plausible is easy to wave through. It
     is not a vote on what to work on. It is evidence about what this file
     COMMUNICATES, and a confirmed mismatch means the prose, not the reader, is
     wrong. Skipping either repair discards the measurement and leaves the next
     session to rediscover it.

     **CONFIRM BEFORE REPAIRING — the reader is not yet a clean-room subject.**
     A `file vs gh` mismatch needs nothing: `gh` is the authority and step 2
     already ran. A `reader vs the queue` mismatch is a claim about prose, and
     the guidance channel into this file is still open, so confirm it by COUNT,
     INSPECT or RE-DISPATCH — the three routes, and why agreement and
     disagreement are not worth the same, are with the instrument's calibration
     below. Most such findings are settled by INSPECT in seconds; this is a
     step, not a delay. Repairing on unconfirmed output would edit this file
     from a subject that read part of its own previous conclusions.
  4. **Then apply the queue's rule — and note that it does not always return an
     item.** This step exists because "what is first" is otherwise two-valued —
     the SEQUENCE is first for the session, the QUEUE's item is first for the
     work — and a sequence that ends without handing off to the work is not
     finished. (`## PHASE 5` below says READ THIS BEFORE PICKING WORK; it frames
     the phase, it does not compete for the first slot.)

     **THE RULE NEVER NARROWS TO AN ITEM.** No bucket carries an ordering, so
     wherever it leaves the session, the session still picks — which is why a
     reader has to orient rather than transcribe.

     **A NON-EMPTY FIRST BUCKET FORCES THAT BUCKET**: everything in it is due,
     and the session starts one of them now rather than weighing them on merit.
     **Otherwise the rule returns "nothing is forced", and that is a COMPLETE
     ANSWER, not a gap to patch.** All three remaining buckets stay selectable,
     on different terms: buckets 2 and 3 each state a reason to WAIT, so taking
     one means overriding its stated reason and saying why now, while bucket 4
     states no reason at all and needs no justification — which makes it the
     ordinary home of an unforced choice, **not the mandatory one.**

     **"NOTHING IS FORCED" BINDS THE QUEUE, NOT THE SESSION. THE SESSION STILL
     PICKS ONE AND STARTS IT** — the sequence is finished only when work has
     begun, and an unforced queue is the ordinary case, not an exit. The only
     thing a pick must justify is the one stated above: overriding a bucket 2 or
     3 reason to wait.

**Step 2 validates MEMBERSHIP but not ASSIGNMENT.** It derives the two facts with
an external authority — every named issue's state, and that the buckets cover
every issue this file names and leaves open — but the ORDERING, the CHOICE of
bucket, and the TRIGGERS are judgment recorded here, and no command can check
them. An issue can be correctly listed, correctly open, and in the wrong bucket,
and step 2 will be green. Do not let it read as a validated queue.

**AND STEP 1 DOES NOT TEST ASSIGNMENT EITHER — do not reach for it here.** A
wrongly-bucketed item in an unforced bucket is a PERMITTED pick, so a reader
breaks no rule by taking it and breaks no rule by taking something else; there
is nothing for step 3's EXCLUDES criterion to catch. What step 1 tests is
whether the file COMMUNICATES its rule. What prompts the assignment judgment is
step 2's disposition excerpt, and the judgment itself stays with the session.

Ask throughout: can a fresh reader orient correctly, quickly, and without acting
on stale guidance? Do NOT substitute a line budget or a token budget; size is
neither good nor bad, and a number is easy to satisfy without changing what a
reader does.

It earned instrument status the way anything here does — by catching what nothing
else could. CI was green, every gate passed, the issues were internally
consistent and the tree was clean, and a reader starting from this file would
still have begun the wrong work inside a minute, because sixty lines described
work that had already shipped. **No other check in this repo measures startup
correctness.** It is the same criterion as the conformance work, applied to
prose: not *is the document short*, but *does it produce the intended behaviour
in an independent reader* — which is why it must be run by the reader whose
behaviour is being measured and never by the author, who already knows what the
file meant to say. **The prohibition is on the AUTHOR, not on delegation** — the two are
easily conflated, and forbidding delegation would rule out the only subject that
can actually run it.

**THE SESSION'S OWN FIRST ACT IS NOT IN THE CLAIM'S UNIVERSE AND CANNOT BE PUT
THERE.** This is structural, not a discipline problem with a start-fresh cure.
Three independent injections land before step 1 can run, none of them under a
session's control:

    a SessionStart hook digest   named the exact issue last looked at
    user memory (MEMORY.md)      loaded every session by construction
    this file itself             in context before step 1 says to read it

So the instrument was asking the session to occupy a perspective the harness
makes unreachable — this file's own rule about repairs that require stepping
outside their own perspective, arriving at its own startup check.

**The repair follows the universe discipline, not a weaker version of the old
check.** The CLAIM is *a reader whose only context is this file orients onto the
right first task*. That universe is readers with no session state; it never
contained the session's first act, and no amount of starting-fresh puts it there.
A dispatched subagent CAN be in it — but only some are, and which ones is a
property of the HARNESS, not of dispatching. **A subagent is not stateless
because it is fresh; it is stateless only if nothing was injected into it**, and
the injection is invisible from the dispatching side. Step 1 names the targets
that qualify; question 1 is what confirms it per run.

**Its own falsifier, restated for the new subject, so it stays held to the
standard everything else here is:**

- If a dispatched reader's context answer keeps showing it was NOT stateless,
  retire the check outright — the substitute would be void for the same reason
  the original was, and a second void instrument is worse than none.
- If it reports the first task correctly while this file is known-stale, retire
  it too: it would be agreeing with the author rather than reading.

**WEIGH ITS OUTPUT ASYMMETRICALLY: AGREEMENT IS WEAK EVIDENCE, DISAGREEMENT IS
WORTH CHECKING.** There are FIVE contamination channels, they close by
different means, and only the first is closed today:

    CONTEXT   what the reader is handed before it opens this file.
              CLOSED by the dispatch rule above; verified per run by question 1.
    PROMPT    what the DISPATCH ITSELF says. It must name the file to read and
              ask the three questions — the reader has not inherited this file
              and cannot find it otherwise — and **BEYOND THAT, NOTHING: no
              paraphrase of these instructions, no section names, and no list of
              the forbidden categories the reader is being asked to check for.** Doing so makes the reader
              RECOGNISE the startup sequence instead of finding it, which is
              precisely what question 2 exists to measure. This channel is
              written fresh every run, by the party who already knows what the
              file means to say, and NO PREFLIGHT CAN SEE IT — question 1 cannot
              catch it either, because the prompt carries no work state. Closed
              only by writing the dispatch narrowly, every time.
    GUIDANCE  prior conclusions surviving INSIDE this file as paraphrases
              attached to the rules they motivated — stripping the run RECORDS
              does not strip these paraphrases. Closed only to the extent the file has
              actually been cleaned, and NOT closable by any reader.
    HISTORY   the recent commit SUBJECT LINES, which a dispatched subject
              receives REGENERATED at dispatch time. This project writes long
              explanatory subjects, so the last few commits touching a section
              state that section's answers in prose. **NOT CLOSABLE BY EDITING
              ANYTHING** — the levers are dispatching BEFORE the answers are
              committed, or discounting the result by exactly what the log gave
              away. Of the five channels this is the only one that gets WORSE
              the more carefully the work was documented.
    MODEL     the reader shares this one's priors, so it cannot witness what
              those priors hide. Closed only by a genuinely different reader;
              the standing limit recorded below.

**A GUIDANCE REPAIR IS NOT IN EFFECT WHEN IT IS COMMITTED. IT IS IN EFFECT WHEN
THE SUBJECT RECEIVES IT, AND THOSE ARE DIFFERENT MOMENTS.** This file reaches a
dispatched subject as a SNAPSHOT taken when the session started; the commit log
it also receives is regenerated per dispatch. So cleaning a paraphrase here and
dispatching in the same session ships the subject the OLD paraphrase together
with a fresh subject line announcing that it was cleaned — the worst of both,
and invisible from the dispatching side, where the file plainly reads as fixed.
**Verify what the subject ACTUALLY RECEIVED by asking it, every run.** A
mitigation visible in the file is not evidence that the subject saw it, and the
asymmetry runs the wrong way by default: the channel carrying the answers
refreshes, the channel carrying the repair does not.

**THAT IS A DEBT TO DRIVE TO ZERO, NOT A CONDITION TO LIVE WITH** — the hard
rule below requires removing such paraphrases, and this calibration exists
because the removal is never provably complete, not as permission to stop
removing. While any remain, the subject is imperfectly independent of previous
measurements, and the two verdicts are not worth the same:

    the reader AGREES with a repair    worth little — it may be reading the
                                       previous run's conclusion back to you
    the reader DISAGREES, or reports   worth MORE, and still not self-standing:
    something never written down       check it before acting

**The second row is a RANKING, not a licence.** A leak primes ATTENTION as well
as wording, so it can steer a reader toward an analogous defect it never spelled
out — a novel-looking finding is therefore not proof of independence.

**TWO DIFFERENT BARS, and using one word for both is what makes a rule like this
read as self-contradictory:**

    to ACT on a finding      it must not rest on ONE READER'S say-so
                             — CORROBORATION
    to RECORD it as          it must not rest on the LEAK
    established              — INDEPENDENCE

All three clear the first bar. The second is where the routes stop mattering:

> **ROUTES PRODUCE EVIDENCE. CLAIM TYPES DETERMINE WHAT EVIDENCE IS SUFFICIENT.**

That is more stable than assigning epistemic weight to procedures. Independence
is a property of the CLAIM, never of the activity that produced the evidence:

    DECIDABLE from the artefact    two sentences that contradict each other, a
                                   duplicated authority, a status that
                                   disagrees with `gh`. Anyone who looks sees
                                   the same thing; priming cannot make two
                                   sentences agree. The ARTEFACT settles it.
    QUANTITATIVE                   line spans, proportions, timings. A
                                   MEASUREMENT settles it.
    A JUDGMENT about presentation   "this is misleading", "this heading
    or interpretation              dominates that parenthetical". A primed
                                   inspector reaches a primed reading just as
                                   easily, so neither inspection nor a
                                   correlated reader settles it. **REDUCE IT
                                   TO ONE OF THE ROWS ABOVE, or it stays
                                   PROVISIONAL** — which is not a bar to
                                   repairing it, only to recording it as
                                   established.

**REDUCING MEANS REPLACING, NOT VALIDATING — and getting this backwards is how a
judgment gets laundered into a fact.** A measurement establishes ITSELF and
nothing above it. Counting the lines that elaborate an empty bucket establishes
exactly that; it does NOT establish that the passage is the most misleading in
the file, and the choice of WHAT to count is itself a judgment made by whoever
chose it. So
when a judgment is reduced, the measured claim SUPERSEDES it: record the count,
drop the interpretation, and repair whatever the count justifies. Keeping both —
the number as evidence and the judgment as its conclusion — is the same defect
as reporting a corpus figure as a statement about programs in general.

**FOR A READER-BASED JUDGMENT CLAIM — the third row only — ALL FIVE CHANNELS
MUST BE CLEAR, AND A DIFFERENT-MODEL READER CLOSES ONLY ONE.** Decidable and
quantitative claims are unaffected: the artefact and the measurement settle
those whatever any reader inherits, which is exactly why reducing a judgment to
one of them is the escape. A different-model reader closes MODEL. CONTEXT still has to be closed by dispatching it the
same way, and PROMPT by writing the dispatch narrowly — a different model asked
a leading question answers the leading question. And GUIDANCE is closed by NO reader, because the residue lives INSIDE
the artefact under test — every reader of this file inherits it, whatever model
they are. There is no reader who has read this file and not read what it still
carries. HISTORY is closed by no reader either, and by nothing an author can
edit: the log states what the work concluded, and a reader cannot unsee it.

**Hence the debt's sharpest consequence.** While any paraphrased conclusion
remains, a different-model judge is NECESSARY but not SUFFICIENT for a judgment
claim about this file — so such claims are reducible (to a decidable or
countable form) or PROVISIONAL, and not establishable by a reader alone.
**Retiring the debt is what would make them establishable at all** — the
concrete cost of leaving it, and the reason it is a debt and not a calibration.

Within the decidable class the ordering is principled rather than a preference:
**the ARTEFACT outranks any reader of it.** Re-reading the text is MORE
independent than consulting a second reader — the opposite of what "get a second
opinion" suggests — because a correlated observer can inherit the priming and
the text cannot.

    COUNT it            the claim is quantitative — line spans, proportions,
                        which sections exist. Settled by a command.
    INSPECT it          the claim names a defect VISIBLE in the artefact once
                        pointed at — two sentences that contradict each other
                        are checkable by reading them, not by trusting whoever
                        noticed. Most communication defects land here.
    RE-DISPATCH         the claim is purely behavioural and neither of the
                        above reaches it. A SECOND reader, clean target, and
                        NOT told the first's finding — naming it would destroy
                        the very thing being tested.

**RE-DISPATCH CLEARS THE FIRST BAR AND NOT THE SECOND, EXACTLY.** A second
reader shares this one's model, priors and leaked file, so it can reproduce the
same priming rather than corroborate the finding — two correlated subjects are
one measurement taken twice. What it does buy is real: the finding is no longer
one reader's say-so, which separates a systematic effect from a one-off.
Defeating the MODEL correlation needs a reader that does not share the model —
the limit recorded below for what this instrument can witness at all — and that
is NECESSARY, not sufficient, for the reason in the next paragraph.

So for a behavioural finding reaching only RE-DISPATCH: **REPAIR IT — step 3
stands, and prose two readers stumble on is worth clarifying whatever the cause.
RECORD IT AS PROVISIONAL**, and never let a further agreeing reader upgrade it.
That is the agreement trap one level down.

That asymmetry is not a defect of the instrument; it is how to READ one whose
subject is imperfectly independent. **Do not resolve it by counting agreements.**

**And the honest limit, because a substitute witness must be calibrated, not
just adopted.** A dispatched reader shares this one's model and priors, so it
CANNOT witness "this file assumes knowledge only a Claude session has" — that
needs a genuinely different reader. It CAN witness the thing the instrument was
built to catch: prose describing work that already shipped, which is what a
stale queue looks like from outside.

**This is NOT the banned simulated newcomer**, and the distinction is worth
having explicitly, because the two look alike and the rule against the other one
is a few sections down. That rule forbids inventing a reader with different
KNOWLEDGE — a newcomer to Oath — which no session can simulate, because it
cannot un-know the language. This substitutes a reader with different CONTEXT,
which is real and removable. Context can be withheld; knowledge cannot.

**NEVER RECORD A RUN'S FINDINGS IN THIS FILE — not the findings, not their
provenance, not "a reader reported X". They go to `docs/milestones.md`.** This is
not the ordinary history/instructions split; it is a HARD requirement of the
instrument, learned by breaking it in the same session the instrument was fixed.

> **AN INSTRUMENT'S RESULTS MUST NOT BE STORED WHERE ITS FUTURE SUBJECTS READ.**

Same failure as the coaching leak, arriving the same way — through the guidance
channel rather than the export, where no preflight can see it. The difference,
and the reason it is a rule rather than a caution: the contaminating text was
written BY the repair. Nothing about recording a finding feels like leaking one.

**AND THE LEAK HAS A SECOND FORM THAT SURVIVES DELETING THE RECORD.** Writing up
a run elsewhere is not enough if its conclusions are then PARAPHRASED into the
prose — *"a stateless reader found this section confusing"* is the finding, minus
the citation, still sitting in the artefact under test. Writing the rule down
does not prevent this; the paraphrases arrive with the repairs that follow it.
When repairing something a run found, state the RULE and delete the discovery: the next reader
must meet the repaired file, not the story of its repair.

The one worked example of the parent rule so far: "verify the measuring instrument before
interpreting its output" was placed ABOVE the gate advice it generates rather
than beside it as another peer bullet.

## PHASE 5 — READ THIS BEFORE PICKING WORK

  Phase 1  Can AI own software?                   registry, proofs, trust
  Phase 2  Can the trust model survive reality?   authority, delegation, CI, transfer
  Phase 3  Can the implementation be replaced?    Go backend, LLVM backend, the boundary
  Phase 4  Can someone build software and FORGET they are using Oath?
  Phase 5  Can the compiler FAITHFULLY OBSERVE the language?             <- here

Sharper: **Phase 5 is about reducing the semantic gap between specification and
execution.** #114, #115's LLVM half, #126 and #118 all fit that description, and
none of them made Oath more expressive — they made existing semantics more
faithfully realized.

**IMPLEMENTATION IS NO LONGER THE LIMITING FACTOR; CALIBRATION OF CLAIMS IS.**
That sentence explains nearly every significant correction of recent sessions:
distinguishing launch failure from failure before OBSERVABLE STARTUP; separating
provisioning from authority narrowing; refusing rather than replacing; a backend
SUBSET versus language semantics; deriving a witness's universe from the CLAIM
rather than the implementation; and evidence versus mechanism. The same
distinction keeps arriving in new clothes — *findings repaired* is not
*inferences resolved*, *requested by the harness* is not *required by the
protocol*, *not reached* is not *derived*, and **a completed milestone is not a
completed issue** (#115's LLVM half shipped while the issue is the wider #13b).
Each pair is one state being reported as a stronger neighbouring state, and each
was found by asking what the state actually MEANS rather than whether it looked
green.

**AND THE COMMONEST FORM HAS A NAME, WHICH MAKES IT CHECKABLE: AN IMPLEMENTATION
LIMIT REPORTED AS A SEMANTIC FACT.** *No proof* is not *disproof*, *unknown* is
not *different*, *timeout* is not *counterexample*, *not witnessed* is not
*false*, and — the instance that produced this line — *termination not PROVED* is
not *diverges*. `terminationOf` is conservative and answers `unknown` for any
shape it cannot handle, so a comment saying a mutant "destroys termination"
promoted the analyser's blind spot into a claim about the program.
So the diagnostic, askable of any verdict before it is written down:
**is this sentence about the WORLD, or about my TOOL?** The two read identically
in a status line, and only one of them stays true when the tool improves.

**AND IT IS NOT ONLY VERDICTS: A WORK ITEM'S PREMISE IS A CLAIM, AND THIS ONE
COST AN ISSUE.** *Refuses arithmetic* is a fact about a backend; *compiles a
subset no real program lives inside* is a claim about programs — and the second
was inferred from the first by reading a REFUSAL LIST, which enumerates what is
excluded and therefore cannot measure what is admitted. **The complement of a
list you can read is not a set you have looked at.** Writing a program inside
the subset settled it in one attempt, with nothing lifted. So ask it of the
sentence that JUSTIFIES work, not just of the verdicts the work produces: a
premise stated as a limitation of the tool is checkable, and a premise stated as
a fact about the world usually has not been.

**THE THROUGH-LINE, across authority, transfer, the compiler boundary, the
application, the blind rounds and §14: each step reduced where UNVERIFIED
ASSUMPTIONS could hide.** Different domains, one trajectory, and
the general form of "reducing the semantic gap".

**And it does NOT move defects upward — it makes previously hidden defects at
EVERY layer observable.** That distinction is load-bearing: an implementation
bug can legitimately surface late without contradicting architectural progress.
The session's own example is `received-at`, taken after the body was read, found
only once the specification was structured enough to ask the right question of
each row.

**So the metric is not size.** The temptation is to equate "the compiler is
getting bigger" with "the compiler is getting better". The opposite is the
measure: *the compiler gets better when its observable behaviour converges on the
language semantics, regardless of how many features it implements.* This is where
the project stopped accumulating MECHANISMS and started accumulating EVIDENCE —
most of the important commits were not new-feature commits; they narrowed a claim
until it exactly matched what had been demonstrated. Continue that.

### THE QUEUE — one ordering, in four buckets; position is not priority

**SKIM RULE — IT GOVERNS HOW TO READ THIS SECTION, NOT WHERE A SESSION STARTS.**
The bucket table below is the queue, and a session reaches it at the LAST step of
the startup sequence near the top of this file, with the earlier steps already
run. **The table is never an entry point of its own**: it is the artefact those
steps check against `gh` for staleness, so reading it first is reading an
unchecked queue. Once here: read the table and the entry for the item you pick,
SKIP any closed-issue write-up, and **read to the end of the section, because the
standing instructions after the entries are live and several apply to work in
progress.** Skip-what, not stop-where — a reader who stops at the entries never
reaches the standing instructions.

**A CLOSED ISSUE'S WRITE-UP DOES NOT LIVE HERE. Its durable lesson is hoisted to
a RULE and its story goes to `docs/milestones.md`.** Retrospectives are written
in the same urgent register as live work and are indistinguishable from it while
skimming, so they cost a reader far more than the space they occupy. **And do
not assert what PROPORTION of this section is retrospective** — that is a fact
about the file's own composition, it changes with every entry added or retired,
and a written-down proportion rots exactly like a written-down issue status.

**SETTLED, so that it is not reopened as a gap: candidate-script exposure is
OUTSIDE §10's conformance surface** — decided, recorded on #139, and reflected in
SPEC §7.2 and in `conformance.sh`'s output. `prove/attempts.txt` is a
reference-kernel diagnostic guarded by the Go suite; a kernel that does not emit
it is not deficient. The bytes remain DETERMINED by §7.2 for every kernel, so
what was declined is the cross-kernel SCRIPT-BYTE witness, not the obligation —
**and NOT the cross-kernel witness for an induction-proved VERDICT, which is a
separate claim with its own coverage and its own gaps** (`conformance.sh`'s
scope comment is the authority on those; do not summarise it, here or below).
§10 could decline the byte comparison precisely BECAUSE verdict coverage stays
recoverable by empirical re-derivation — so keeping the two apart is what stops
a #139 scoping pass reading this paragraph as permission to delete that. **Do not
re-derive this from the harness output** — the reasoning is on the issue,
because a later reader meeting only the absence would reasonably read it as
missing coverage.

The buckets encode DIFFERENT CLOCKS, not just different priorities:

  more EXPENSIVE if delayed   (none) — NOTHING IS FORCED
  more VALUABLE if delayed    #38 — after more evidence has accumulated to
                              calibrate it
                              #139 — its three parts (scripts pinned, exposure
                              decision, full run scoped) are DELIVERED; what
                              remains is operational and composes with the
                              wider-sharding work. The prove-worker delta it was
                              once bundled with has SHIPPED and left this table;
                              they were paired because neither could be judged
                              without the other's answer. Read the issue before
                              assuming anything is left to design
  waiting for a TRIGGER       #148 (operator provisioning), #117/#69,
                              #116 — the reproducibility premise is MEASURED
                              and fails; the disposition is recorded. Trigger:
                              a party that needs to verify an artifact it did
                              not build — NOT an argument that attestation would
                              be good.
                              #162 — designed, measured, PARKED. TRIGGER IS A
                              MEASUREMENT, NOT A FEELING: land it only if the
                              step-2 campaign shows survived->killed > 0. How to
                              run that campaign without reproducing zero forever
                              is ON THE ISSUE, in detail, because it is a
                              procedure that goes stale and a pointer does not
                              #188 — production hardening for `oath resolve`
                              (the module/import tool; its DESIGN question is
                              settled elsewhere — THIS issue is the HARDENING,
                              a separate item from that settled design and not
                              discharged by it):
                              the three scoped edges the demonstrator left, none
                              touching identity/SPEC. NOT forcing — the
                              demonstrated fresh-store local flow hits none.
                              Trigger: a real consumer resolving into a non-empty
                              store, against a policy-governed store, or a
                              constructor-only remote dep. The edges and their
                              fixes are ON THE ISSUE
                              #66 — delegated token minting. TRIGGER: a
                              SECOND real principal whose need is OBSERVED
                              rather than assumed. Until then minting is
                              ergonomics — a key that can sign can already
                              publish. **NO CHECK DECIDES THIS TRIGGER**: an
                              OBSERVED need is a judgment about a real party,
                              not a principal count, so querying the registry
                              would answer a neighbouring question. Startup's
                              disposition excerpt PROMPTS the judgment; the
                              reasoning is ON THE ISSUE, and the deciding
                              evidence is a person, which is why this one waits
                              on the first external contributor rather than on
                              any instrument
                              #193 — CI has no passing evidence for §10's COLD
                              dimension. The legibility work has landed; what
                              remains needs capabilities in the BLIND kernel, so
                              it is a SPEC change plus a blind round, never a
                              workflow edit. TWO TRIGGERS, either sufficient: a
                              reason to want the cold dimension in CI
                              SPECIFICALLY — not a feeling that the job ought to
                              pass, since `union == S` already covers the seeded
                              dimension over the full corpus; or the run
                              COMPLETING inside the harness's own self-limit,
                              stated against THAT rather than the platform
                              ceiling because a run costing more than the
                              self-limit is invisible, and a trigger nothing can
                              observe is not one. A §7.5 draft FAILED its blind
                              read — read the issue before writing another, the
                              reason is structural. Everything else, including
                              why sharding is the repair and what a witness for
                              it can and cannot be, is ON THE ISSUE
                              #215 — SPEC §5 states proof retention per
                              PROPERTY; both kernels enforce it per DEFINITION,
                              and they AGREE, so no conformance gate sees it.
                              MEASURED on the committed corpus: of three live
                              `falsified` definitions, ONE carries a non-refuted
                              property, and for the other two the readings are
                              indistinguishable — so the choice rests on a
                              population of one HERE, which says nothing about
                              programs generally. TRIGGER IS A QUERY, NOT A
                              JUDGMENT: a second such definition. The query,
                              both answers and what each costs are ON THE ISSUE.
                              NOT forcing — the no-change-required answer
                              (narrow the sentence, make `apiProve` refuse
                              instead of write-then-strip) moves no verdict in
                              the corpus
  no CLOCK at all             (none)

**THE TABLE ABOVE IS THE ONLY PLACE THAT INTRODUCES AN ISSUE AS WORK. Prose
below may ELABORATE a row; nothing may add an issue the table does not hold.**
That is the checkable form, and the looser "nowhere else may list issues by
number" was written first and is simply false — the entries below are numbered
and cite issues, legitimately, because each expands a row rather than competing
with it. Note also TRIAGED, not open: `gh` carries far more open issues than this
table holds, and claiming otherwise asserts what step 2's coverage check cannot
establish. The fourth bucket exists so *named* and *bucketed* are the same set.

**AND WHEN NEITHER BUCKET 1 NOR BUCKET 4 HOLDS ANYTHING, THE SESSION IS NOT
THEREBY FORCED TO OVERRIDE SOMETHING.** That state is reachable and is not a
defect: it means every TRIAGED item has a stated reason to wait. Two legitimate
moves, and the second is the one a session will otherwise forget exists —
**this table is TRIAGED, not the open set, and `gh` carries far more open issues
than it holds.** So either override a bucket-2 or bucket-3 reason and say why
now, or take untriaged open work from `gh` (and, if it deserves a clock, add it
here). What is NOT available is treating an empty bucket 4 as permission to stop
before work has begun.

**ONLY THE FIRST BUCKET FORCES ANYTHING. If `more EXPENSIVE if delayed` is
non-empty, its contents are what to start, and that is the whole of the rule. If
it is empty, NOTHING IS FORCED — and the rest do NOT then become a priority
order.** Buckets 2 and 3 each state a reason to WAIT, so taking one of those
means overriding its stated reason and saying why now. **Bucket 4 states no
reason to wait, so taking one of ITS items needs no justification at all — it is
the ordinary home of an unforced choice.** Position in the table is not
priority; it is which CLOCK the item is on.

That is the queue's conclusion stated as a RULE, and the distinction from
stating the ANSWER is load-bearing rather than stylistic: a named winner ("start
#N") would make the sequence's step 1 unfalsifiable, because a reader asked what
to do first would transcribe the sentence instead of orienting, and the context
audit cannot catch contamination living inside the artefact under test.

The rule survives the table changing; the answer would not.

**A PREDICATE OVER A VALUE CANNOT SEPARATE TWO ROLES THAT ONE VALUE CARRIES.**
Refinements of the form `{v : (List Int) | P v}` cannot separate bytes from
text, because both roles are carried by one value, so any such predicate admits
or excludes it in BOTH roles and there is no third option. Measured, not argued
(#159).

**THE CRITERION IS AN EXCLUSION TEST, NOT A SUFFICIENCY TEST, and stating it the
other way is the overclaim this file keeps having to correct:**

> a mechanism is OUTSIDE that result iff how it classifies a value is not solely
> a function of the ORIGINAL, UNCHANGED `(List Int)`

Failing that test means a mechanism is not refuted. It does NOT mean it works.
Both qualifiers earn their place: *original* and *unchanged*, because a record
wrapper classifies from its new wrapped value and may preserve provenance
perfectly well; and *classifies*, because two drafts wrote ROLE as the subject,
which is vacuous — the role is never a function of the value, that being the
defect itself.

Two corollaries worth carrying, both measured: **different type hashes are not
kept apart at a call** when subtyping is implication, since mutually implying
predicates interchange freely; and a predicate mentioning the PRODUCER is vacuous
whenever that producer is onto, because its negation is empty. Record:
`docs/experiments/issue-159-refinements.md`, whose own scope statement is the
thing to read before reusing any of this — records, opaque types and distinct
datatypes were outside the construction tested and are not refuted by it.

**THE FIRST BUCKET'S ADMISSION AND ITS RETIREMENT ARE THE SAME ACT, AND
RETIRING IS THE HALF THAT GETS SKIPPED.** A stated window that is not re-read
when the work lands leaves the queue urgent about something already done — so
the bucket loses its meaning by keeping a spent item, not by admitting a weak
one. To admit one, say what makes it cheaper NOW than later AND what will make
it stop belonging. **WHEN THE BUCKET HOLDS SEVERAL, EACH CARRIES ITS OWN
RETIREMENT CONDITION AND IS CHECKED ALONE** — a shared condition keeps a spent
item sitting here looking urgent until its neighbour lands. **And if the
argument for admitting is an ANALOGY to another item, MEASURE the analogy
first**, because an item admitted by inheriting a neighbour's failure mode never
has a clock of its own, and nothing prompts anyone to establish one later. It
just sits there looking urgent.

**A PATTERN WORTH KNOWING BEFORE RANKING ANY LANGUAGE WORK — it is why such
work rarely belongs in the first bucket: PROVE OVER THE STRUCTURAL MODEL, RUN
OVER A NATIVE REPRESENTATION.** `Str` is a codepoint datatype proven inductively and
compiled to a host string; `Set` and `Map` are canonical sorted lists (#37)
refined AT COMPILE TIME ONLY into a native representation (now a persistent tree,
#180's O(N²)-arena fix). The prover never sees the host type. So a backend's
representation choices bind NOTHING — the obligation is to match `oath eval`,
never to match the other backend. One consequence of that native tree, recorded
so a future backend inherits it rather than rediscovers it: a tree is NOT
canonical, so a future `Set`/`Map` `==` must traverse in-order rather than compare
bytes. `==` on Set/Map is refused today, so nothing depends on this yet.

Which sorts the language's commitments into two classes, and only one of them
constrains a future backend:

    SEMANTICS, forced on every backend   REPRESENTATION, each backend's own
    ---------------------------------------------------------------------
    `Int` is ℤ — the prover's Int is     `Set`/`Map` as hash maps, sorted
    unbounded, and a machine-width Int   arrays, or anything else that
    would put overflow reasoning into    matches the canonical model
    every arithmetic proof
    `Rat` is ℚ, exact                    how a `Str` is laid out in memory
    `Float` is binary64, bit-identity,   how closures are represented
    `==` is Leibniz/SMT `=`
    `Str` is an inductive datatype so
    structural induction is available

**The test for a new language capability is therefore whether it has a STRUCTURAL
MODEL, not whether it is cheap in the current backend.** One defined as an Oath
datatype costs a future backend a representation choice; one that smuggles in a
primitive with no structural model costs it a semantic obligation forever. That
is the guard, and it is cheaper than any ledger of accumulated debt.

**AND A SECOND GUARD, FOR ANY CAPABILITY WHOSE POINT IS TO PREVENT A MISUSE:
OPACITY RESTRICTS WHO MAY CONSTRUCT A VALUE, SO WHETHER IT PREVENTS ANYTHING IS
DECIDED BY ITS EXPORTS — EACH ONE, AND EACH IN COMPOSITION WITH THE OTHERS.**
Ask whether the reachable compositions RECONSTRUCT the protected representation.
Two exports that each look harmless can expose separate halves, so checking them
singly approves what they jointly defeat. An INVERTIBLE decoder defeats a seal by
itself — where `encode(decode(x)) = x`, its output re-encodes through ordinary
definitions and hands back the original. Normalization does not by itself save a seal: it
helps only if it CHANGES some admitted input, and where the admitted values are
already canonical a normalizing decoder round-trips exactly and defeats the seal
too. So what must be established, rather than assumed, is invertibility over the
ADMITTED domain — not a property of the decoder in general. A digest is not a
total payload view — which is the most that can be said for it, and NOT that a
holder learns nothing: against a low-entropy or enumerable body, hashing
candidates recovers it, so an export's safety depends on its input domain and
not on its width alone.

That makes the hazard specific rather than universal, and it bites hardest where
the export is the abstraction's whole purpose: a type sealed to stop a value
being READ WRONG must hand out a way to read it, and that way out is the escape.
So state which exports are invertible before claiming a seal, and treat *this
value cannot be misused* as a claim about COMPOSITION rather than about
visibility — shown, not assumed.

**Read the friction log before ranking language work.**
`docs/experiments/webhook-friction.md` is a demand list produced by BUILDING
something, which is worth more than any ordering argued from taste — and its own
conclusion is that the datatype slice should have been byte lists and text.

**Compiler/runtime — one item, and it is DEBT rather than a feature.** #117/#69
turns out never to have belonged here: the standing instruction below already
says it stopped blocking anything when #126 closed and must wait for a real
consumer to fix its scope. So it has a TRIGGER, not a position, and listing it
under a closing window contradicted the same file's own instruction.

**AND THE RULE THAT CAME OUT OF #156 IS WORTH MORE THAN EITHER ISSUE. "DO NOT
WEAKEN A TEST" IS UNENFORCEABLE WHEN THE CONTRACT ITSELF CHANGES**, because
every legitimate update looks like a weakening from inside the old assertion.
The workable form is comparative: **an assertion may be REPLACED when the
contract it encodes has deliberately changed, but the replacement must pin the
new contract AT LEAST AS TIGHTLY as the old one pinned the old.** If it cannot
be made at least as strong, that is the signal to stop and ask rather than to
proceed carefully.

**#148 IS BLOCKED ON OPERATOR PROVISIONING, NOT ON ENGINEERING**, and the
distinction decides what a session should do with it: nothing. Its design is
settled and the halves that can be RUN have landed (5db823c) — the manifest
producer and the digest verifier, with the upload between them deliberately not
stubbed. What remains needs a bucket, a public-read-no-list policy and a
create-only WIF binding to exist; writing the workflow first would ship an
"implemented but unproven" surface, which is the exact class #148 exists to
remove. **Do not treat "the design is decided" as "the work is available."**
**And NO behavioural gate discharges it** — such a gate is green over a
stale-but-agreeing binary by construction. The provisioning criteria and the
one-shot end-to-end proof that follows them are on the issue.

**#69 CARRIES A CATEGORY MOVE, AND IT MUST NOT BE RE-FILED AS "ADD A CHECK".**
`Str`'s scalar range is enforced today by HOST DISCIPLINE at the boundaries
octets cross; refinement types would move it into ARTIFACT IDENTITY. Those are
different CLASSES of guarantee, not different amounts of one. SPEC §3 settles
what a kernel does here; read it there.

**Four rules the retired entries paid for, kept because each generalises past
the queue:**

- **A DESCRIPTION here must be re-verified every time anything lands; a POINTER
  must not.** That is why an entry cites an issue instead of summarising it, and
  it is the whole reason the pointer discipline exists.
- **WHEN AN ISSUE'S REMAINING QUESTION IS NO LONGER THE ONE IT WAS OPENED TO
  ANSWER, CLOSE IT OR SPLIT IT — never repurpose it.** Preserving issue IDENTITY
  is what keeps a backlog readable; history accumulating under an old title is
  what does not, because title, motivation and remaining work then describe
  three different things.
- **CONFIRM A REPORTED FINDING BY MEASUREMENT BEFORE REPAIRING IT.** A correct
  repair attached to a wrong diagnosis is indistinguishable from a fix until
  someone re-measures.
- **A BOUND DERIVED FOR ONE DEPLOYMENT ENVIRONMENT IS NOT INHERITED BY A
  SECOND**, and the justifying comment goes on reading correctly after the
  inheritance — which is what makes it invisible. Adding a target is the moment
  to re-derive every constant whose comment names an environment.

**The retired entries are in `docs/milestones.md`.**

**Feedback/tooling — the window is NOT closing.** Improves confidence in future
work; nothing depends on it immediately.

  **A NAME SHARED BY TWO WORK ITEMS IS NOT AN ORDERING.** More than one distinct
  question has been filed as "#139" — the conformance-scoping one and the §10
  exposure decision — so say which you mean; the table holds the row that is
  live. That is why this entry never called either a half or a part.

### Standing instructions attached to the queue

- **A CHEAP, OPEN ITEM IS NOT THEREBY NEXT.** Being small and easy is exactly
  what tempts an item to jump the queue and interrupt momentum, so cheapness is
  a reason it can WAIT rather than a reason to start it. The bucket a thing sits
  in is set by its CLOCK, never by how quick it looks.

- **EVERY ARCHITECTURAL ISSUE MUST KEEP A CREDIBLE PATH TO "NO CHANGE
  REQUIRED".** A backlog of architectural questions is evidence of a stable
  foundation ONLY if those questions can still be answered no; otherwise
  architecture becomes unfalsifiable and the work becomes research for its own
  sake, which is indistinguishable from progress while you are doing it. So
  before starting one, state what result would show the current design is
  already correct — and prefer a falsifier that is MEASURABLE on the committed
  corpus over one that is merely arguable.
  Worked example, the prove-worker delta pass: the issue argued for it without
  stating its own "no". The sharp form turned out not to be *delta vs corpus* but *heavy
  tail outside the delta vs the whole tail*, because runtime is dominated by
  properties that never prove. Measuring it half-fired — median change
  re-attempts 0% of the tail, but a `List`-class change re-attempts 80% — which
  left the core argument standing and WITHDREW one sentence of it. Note what
  produced that: a falsifier stated precisely enough to be run. A vaguer one
  ("is this worth it?") would have returned the answer the author already held.

- **Do NOT reopen #118 as "add arithmetic".** Broadening the backend should
  require A NEW CONSUMER or a separately stated compiler milestone, not
  momentum. It would change the question from *is the compiler faithful?* back
  to *how much language can we implement?* — different goals, different
  evidence.
- **SCOPED AUTHORITY (#117) GOES LATE, and its scope must not widen.** It stopped
  blocking anything when #126 closed the webhook's fail-open structurally; what
  remains is a large type-system project. It risks becoming the next long
  infrastructure branch unless a real user or application demands a concrete
  scope first. The settled scope and the "keep the predicate vocabulary minimal"
  line live **on the issue** — read it there rather than re-deriving it.
- **THE FIRST EXTERNAL CONTRIBUTOR IS NOT A SCHEDULED STEP.** It depends on a
  real person's availability, so it arrives when it arrives. **Do NOT substitute
  invented "external-user" work for an actual external user** — a simulated
  newcomer walkthrough would produce exactly the reassuring evidence the real
  thing exists to withhold, and this project has already learned that a witness
  which cannot disappoint you is not a witness.
- **When CHOOSING NEW work, prefer DEPENDING on Oath to improving it** — but this
  ranks candidates, it does NOT outrank the queue, and it was phrased as "the next
  work is…", which reads as a fourth competing answer to *what do I do first*.
  The application (#120) ran first, so it now constrains the
  compiler rather than the other way round: it did not redesign the language, it
  produced a ranked demand list. `docs/experiments/webhook-friction.md` is that
  list — read it before adding something new, not before starting something the
  queue already holds.

## State of the project

- Two kernels: `oath/` (Go reference, zero deps in the DEFAULT build — the
  optional GCS+Postgres store backend adds a Postgres driver only under
  `-tags cloud`; conformance/wasm/default builds stay dependency-free) and
  `oathrs/` (independent Rust, built BLIND from the spec — see "The second
  kernel"). `docs/SPEC.md` is NORMATIVE — any change
  affecting hashes, verdicts, or semantics MUST update it; identity is the O1
  binary encoding (§1), and encoding changes fork reality.
- Guarantee system, all real and CI-guarded: asserted → tested
  (deterministic, hash-seeded) → PROVEN (Z3, direct + structural induction,
  relevance-filtered lemma library per §7.2; `oath hint` admits a named proven
  lemma the filter excluded — sound, identity-neutral, #67). Per-def verdicts:
  termination (lexicographic), confinement (closure-tracking), spec strength
  (mutation + justified waivers), provenance (append-only tamper-evident
  journal, authenticated principals on the HTTP store).
- The fully-PROVEN count is DERIVED and climbs whenever a PROVE run banks more
  (a regeneration then reflects it; regenerating does not itself prove), so
  it is not written here: `fixtures/prove/outcomes.json` is the authority, and
  `check-doc-numbers` holds the prose that quotes it to that authority. What the
  population CONTAINS is stable and worth naming: insertion sort 7/7,
  reverse-involution, the KV world laws, native set/map laws,
  queue/tree/interval. Honest exhibits
  remain deliberately: bad-reverse (falsified), spin (termination unproven),
  abs-small (tested-but-refuted), and the SMT-incomplete/non-theorem defs stay
  `tested`.
- KEY OPERATIONAL FACT: mutation scores and waivers are structure×SEED
  facts (seeds derive from hashes) — never carry them across identity
  changes; `oath migrate-encoding` drops them by design. A fixture is only
  evidence once you know it was regenerated under the current identity.
- KEY OPERATIONAL FACT: **`make prove` — and `make check`, which is `verify
  prove` — WRITE PROOF VERDICTS BACK into `codebase/`** (meta/*, log.jsonl), so
  the next run reads them and proves MORE. Counts climb run over run, and
  `check-doc-numbers` starts failing on prose that was correct when written.
  Proving is therefore never a safe reflex when a gate is red: it mutates the
  thing being measured.
  **`oath fixtures` IS NOT IN THAT CLASS, and this bullet asserted for a long
  time that it was.** It DERIVES `fixtures/` from whatever the store already
  holds and writes nothing back — `TestFixturesDoesNotMutateTheStore` is the
  authority, and it exists because nothing here was checkable. Proving more is
  `apiProve`'s job; the two were one command once and this sentence outlived the
  split. What regeneration DOES rewrite is the committed `fixtures/` tree and
  `website/lib/outcomes.json`, which is its own reason not to reach for it when a
  gate is red, and a different reason from the one that was written here.
  So if `check-fixture-integrity` fails, check `git status codebase/` first —
  **and read what the read-only result does and does not license. It is a
  NEGATIVE: regenerating put nothing there. It does NOT name what did**, because
  many commands write to that store (`prove`, `verify`, `put`, `mutate`, `waive`,
  the migrations), and naming two of them would be the enumerated-population
  mistake this file warns about everywhere else. READ `git diff HEAD --
  codebase/`; restore by the reset rules under "Working in this repo"
  (`git checkout HEAD --`, after reading, since not everything under `codebase/`
  is regenerable).
  **When the STORE has moved, commit `codebase/` and `fixtures/` together** — a
  commit with one and not the other leaves them disagreeing, which is exactly the
  drift the gate exists to catch. Note the converse is NOT that drift and the
  unconditional phrasing used to imply it was: a regeneration can legitimately
  change `fixtures/` and `website/lib/outcomes.json` with the store untouched —
  after a generator edit, for instance — and there is no `codebase/` change to
  commit alongside it.

## The live registry (#14, closed)

The public content-addressed registry is DEPLOYED and live at
**registry.oath-lang.org** (GCP Cloud Run, deployed keyless from GitHub Actions;
custom domain + managed TLS; see `docs/deploy.md`). What it runs:
- **Signed puts** — Ed25519 signatures on journal entries (SPEC §8.4); a
  principal is a keypair (`oath keygen`, `put --key`).
- **Verification worker pool** — `oath prove-worker` proves `require_proven`
  names out of band (SPEC §8.5); the bulk `--scan` proves the corpus in
  dependency order, IN PARALLEL by dependency level (one z3 per core), gated on a
  proof-state fingerprint so a settled corpus is a no-op. `docs/registry-verification.md`.
- **Auth** — signature auth (`X-Oath-Pubkey`/`X-Oath-Signature`; the principal IS
  the key) with capability-limited bearer tokens (read-only by default) for
  MCP/AI clients; policy gains `owner_pubkey` (key-scoped names). `docs/registry-auth.md`.
- **Store-driver seam** — Store runs over a pluggable `backend` (backend.go):
  fs + in-memory (tested), and a GCS-objects + Postgres-index cloud backend
  behind `-tags cloud` (CI-integration-tested, `oath migrate-store` + Terraform
  wiring staged; the live cutover is deliberate — `docs/store-drivers.md`). The
  live registry still runs the fs-over-gcsfuse store (single-instance).
- **Release pipeline** — `git tag vX` cuts a GitHub Release of both kernels for
  all platforms (`.github/workflows/release.yml`); deploy is manual (`deploy.yml`).

The standard-library, delegation and finish-line state is in
`docs/milestones.md`. The one live fact worth carrying here: **the registry has
no authorized-key allowlist, so any key that signs can write** — verify the
deployment, not a document, before claiming otherwise.

## Blind implementation is a DEFINITION OF DONE, not an activity

Run it when a change introduces new normative text, scoped to that text — then
fix what matters and ship. Do NOT run rounds until they stop finding things: a
good reviewer can always improve a specification, and the rounds will happily
keep discovering their own unknowns.

  build -> stabilise the design -> if it added normative text, blind-test that
  text -> fix what matters -> ship -> move on

The stopping rule for a round is not "nothing more can be found" but **does this
change what a user can do**. By that measure rounds 4-6 had already stopped
earning their cost, while still producing genuinely good findings — which is
exactly how this becomes hard to notice from inside.

**A DISPATCHED SUBJECT INHERITS THIS FILE, SO: CLAUDE.md POINTS AT NORMATIVE TEXT
AND NEVER PARAPHRASES IT.** A summary of a section under test hands a "blind"
subject the model without it ever opening the specification — the contamination
problem arriving through the coaching channel rather than through the export,
where no preflight can see it. `make check-coaching-leak` catches a rule NAMED
here; it cannot catch a rule DESCRIBED here, and that half is discipline. The
rule outlives any particular round for a second reason: a paraphrase drifts from
the SPEC, which is the same disease as the four superseded queue orderings this
file used to carry.

## NAMING: names are permanent, so treat every one as a publication

The journal is append-only and there is NO unbind operation. A name bound in a
public namespace exists there forever, whatever the manifest later says about it.
Repointing changes what it resolves to; nothing removes it.

Two names under `oath/*` are already a mistake made this way —
`oath/step8-probe-disposable` and `oath/step8-probe-second`, created by a security
exercise and named after a step in a conversation. "step8" means nothing to
anyone who was not in that conversation, and they sit in the namespace reserved
for the standard library. They are recorded in the manifest as `export: false`
with the reason, because documentation is the only correction available.

**RULES, in the order they would have prevented that:**

1. **NEVER publish test or exercise artifacts into `oath/*`.** Reserve a separate
   prefix. An exercise needs *a* namespace with the right authority shape, not
   *the* namespace holding the standard library. Conflating the two was the whole
   error; the naming was downstream of it.
2. **A name must be legible to a stranger with no context.** Not to you, not to
   this session's transcript, not to a receipt it cross-references. Traceability
   to an internal record is worth far less than being self-explanatory, because
   the reader you are writing for has neither.
3. **No references to process, steps, dates, tickets, or agents in a name.**
   `step8`, `phase2`, `wip`, `tmp`, `claude-test` are all the same mistake.
4. **Ask "would I want this in `git log --all` forever?"** and then remember that
   a name is stronger than that — a bad commit can be reverted; a bound name
   cannot.
5. **The namespace and the standard library are DIFFERENT SETS.** `oath/*` is
   what the project governs; the standard library is what
   `stdlib/oath-stdlib.json` declares. Publishing into the namespace does not make
   something library, and the manifest is what a consumer should be reading —
   but everything under the prefix is what they will SEE.
6. **BINDING A NEW NAME NOW REQUIRES `--new`; re-putting an existing one does
   not.** `oath put` refuses fresh bindings without it, because creating a name
   is the only irreversible thing `put` does — and `storeDir` defaults to
   `codebase`, so a bare put on a scratch file used to reach the committed,
   git-tracked, append-only store with no flag, warning or confirmation. For
   anything exploratory: `OATH_STORE=$(mktemp -d) oath put <file> --new`.

   Note `put` has NO `--dry-run` (it is on `transfer` and `plugin install`
   only). This rule used to recommend one, which meant the single mitigation the
   naming rules named did not exist for the operation those rules govern.

   **THE REASON THE GAP PERSISTED IS WORTH MORE THAN THE GAP, and it generalises
   past naming.** The original incident was filed as a NAMING problem, and the
   only correction available for an already-bound name is documentation — so the
   entire response came out documentation-shaped. Framed as "be careful what you
   name things" there is nothing to enforce, because name quality is judgment.
   Framed as "casual writes reach the canonical store" the enforcement point is
   mechanical and obvious. **Naming the hazard wrongly hid the artefact that
   would have prevented it** — and the guard, once built, took twenty lines.

   It guards the ACT, not the SPELLING: a name-shape check would have caught
   `polyspine50` and waved through `spine`, which is identical pollution. What
   distinguishes a probe from a publication is not what it is called, it is
   whether anyone decided to create it.

   **AND ONLY THE CANONICAL STORE IS GUARDED — keyed on the store's IDENTITY,
   not on how it was selected.** Guarding every store broke CI within the hour:
   publishing into a FRESH store makes every name new BY DEFINITION, and in an
   empty store a new name is a RECONSTRUCTION rather than a publication decision,
   so the premise the guard rests on does not hold there.

   The first repair exempted any run with `OATH_STORE` set, treating the variable
   as evidence of intent. **That is sound while it is typed per-command and false
   the moment it is exported** — `export OATH_STORE=codebase` in a shell profile
   would have disabled the guard permanently and invisibly, for the exact store it
   protects. Resolved-path comparison closes that: an explicitly-named canonical
   store is still the canonical store.

   **ITS WIDTH, so it is not overread:** this prevents accidental creation in the
   repository's canonical corpus. It does NOT detect whether some OTHER
   explicitly configured store was chosen thoughtfully — a wrapper pointing at a
   second long-lived corpus gets nothing. A real limit, and still worth far more
   than inferring publication intent from a name.

   > **WHEN A RECURRING MISTAKE LOOKS SUBJECTIVE OR UNENFORCEABLE, CHECK WHETHER
   > THE HAZARD HAS BEEN NAMED AT THE WRONG LAYER. The visible symptom may be a
   > judgment call while the underlying STATE TRANSITION is mechanical.**

   Name quality is subjective and unenforceable; creating a new permanent
   binding is neither. That is the whole distance between eight years of advice
   and twenty lines of code, and it is the same move as every other
   consolidation in this file — the enforceable boundary was invisible only
   because the problem had been given the wrong name.

The asymmetry is the point, and it is the one the protocol exists to make you
feel: publishing is one command, and permanence is the guarantee. If a name is
not worth defending in a year, do not bind it.

## Publishing to the LIVE registry — never bulk-sync; publish per name, as the right authority

**THE LIVE REGISTRY'S CORPUS DRIFTS FROM `codebase/`, AND THAT IS EXPECTED — NOT A
DEFECT TO "FIX" BY SYNCING.** `deploy.yml` ships the SERVER and deliberately
PRESERVES the store (it snapshots and refuses to deploy without store custody); it
never pushes the corpus. So after a stretch of kernel work the live corpus lags —
the server is current, the changed definitions are not. A stale-but-internally-
consistent corpus that nobody resolves wrongly is FINE; leave it. Verify drift by
comparing `oath-registry` hashes to `codebase/names.json`, never by assuming.

**A BULK SYNC OF `codebase/` INTO PROD IS THE `oath/*`-naming mistake AT SCALE,
AND WORSE.** Prod is governed by SEVERAL distinct authority keys — the audit
behind this rule found three: `oath/*` the GCP-KMS PROJECT key (+ a delegate),
`michael/*` a personal key, `sandbox/*` a third — so a bulk push writes across
owners it does not hold. The live write gate has NO allowlist, so a wrong key is
not REFUSED, it CLOBBERS: names are permanent, repointing is irreversible, and no
one is watching. The drift is almost entirely in `michael/*` and legacy bare
names — one person's namespace, theirs to update with their key — while the
governed `oath/*` library is project-signed and current for its unchanged members.

**SO PUBLISH TO PROD ONLY DELIBERATELY, ONE NAME AT A TIME, AS THE AUTHORITY THAT
OWNS THAT NAME:**

- **`oath/*` is published as the PROJECT key, never a personal one** — the GCP-KMS
  authority `stdlib/oath-stdlib.json` declares (`authority_kms`, pubkey
  `4ecd572d…`) or its delegate, through the PR flow. Stdlib membership is a
  manifest entry, not a push.
- **Prefer `referenced` membership over republishing.** The library RECOMMENDS a
  definition living in its author's namespace (`map → referenced → alice/map`); it
  does not copy others' work under `oath/*`. Referencing is the default and a
  complete endorsement; `project-publication` is the exception, for core code the
  project itself owns.
- **Personal or experimental work stays in a personal namespace under a personal
  key** — never `oath/*` (naming rule 1 above), never a bulk shove of the corpus.

`docs/publishing.md` is the how and `docs/authority.md` is the why; this states
only the prohibition and who-signs-what, which is what a session about to "just
sync prod" needs and would not find in a mechanism guide.

## The compiler boundary (#114, closed 2026-08-02)

`oath/program.go` is BACKEND-NEUTRAL and `oath/compile.go` is the Go backend. The
dependency runs one way — Oath semantics → neutral requirements → backend
provider — and `oath/boundary_test.go` enforces it by resolving every identifier
to its declaring file (bindings, not names: a backend METHOD on a shared type is a
dependency; a same-spelled local is not).

- A capability record field denotes a KIND (`http_request`, `process_env`,
  `file_read`, `record_sink`). Backends supply kinds. **No new language or
  capability semantics may be defined in terms of Go constructs** — when adding to
  `compile.go`, ask whether you are describing Oath or describing Go.
- There is deliberately NO expression IR: the neutral representation of a body is
  the verified `Def` closure. #118 measured that decision against the corpus and
  it held (4660/4660 subterm types recoverable, 286/286 polymorphic call sites
  carrying instantiation in the raw canonical bytes).
- Every declared requirement resolves exactly once before launch or the program
  exits 70; undeclared authority is ABSENT from the binary (imports are
  requirement-driven), not merely unused.
- `oath provenance <file>` reads an embedded canonical manifest without executing
  the artifact and without opening a store. It is UNSIGNED — evidence about a
  cooperative artifact, not attestation (#116).

**THERE ARE NOW TWO BACKENDS.** `oath build --backend llvm` (`oath/llvm.go`) emits
textual LLVM IR plus a C runtime and shells out to clang — no new dependencies,
same pattern as emitting Go. It consumes `CompiledProgram` and references NOTHING
in compile.go. It is narrow on purpose and REFUSES the rest by name; it also
refuses `http_request`, which is the point — two backends may support different
subsets of one vocabulary.

**THREE THINGS NOT TO DELETE**, each a control that makes a claim a correction
rather than a relaxation:

- **The bare-projection boundary SPEC §6.2 draws inside a capability record.**
  #126 relaxed escape analysis on one side of it; the control on the other side
  is what keeps that a repair of a modeling error rather than a loosening. **The
  rule itself is NOT restated here, deliberately** — §6.2 is the authority, and
  a paraphrase of it in this file reaches a blind subject's system prompt before
  the subject opens the specification, which is the coaching channel no
  preflight can see. Read the rule there; what belongs here is only *do not
  delete the control*.
- **The `Str` tail is a VIEW, and the condition is written at the line.**
  Immutable buffers with program lifetime permit views; shorter-lived storage
  requires copying. A future runtime change has a precise place where its old
  assumption becomes invalid — and it must change to a copy, not to a hope.
- **Unsupported constructs FAIL CLOSED** — refused and named, never wrapped,
  replaced, or silently approximated. That is what makes "backend subset" an
  honest claim instead of a semantic divergence.

TWO KNOWN LIMITATIONS, carried forward so "backend-neutral" is not mistaken for
"semantically complete": the capability vocabulary is global and name-based
(#117), and the manifest is not bound to the bytes it describes (#116).

## Writing a gate — the discipline that has found the most defects

**VERIFY THE MEASURING INSTRUMENT BEFORE INTERPRETING ITS OUTPUT.** That is the
class; everything below is an instance of it. The same mistake has now appeared
in five unrelated layers, each time as an instrument that reported success while
measuring something other than its claim:

  a property whose guard prevented ever reaching its conclusion
  a timing test that never observed the ordering it asserted
  a contamination check that proved only that identifiers were absent
  a coverage table that proved only that rows existed
  a gate probe that proved only that SOMETHING failed — while the gate was broken
  a mutation score that measured the GENERATOR'S REACH while claiming the
    SPECIFICATION'S STRENGTH — in this repo's own tooling, demonstrated where a
    PROVEN definition scored worst in the corpus

The last is the sharpest and the easiest to repeat: a probe asking "did it fail?"
cannot distinguish a working gate from a crashing one. So a probe must check for
a crash first, and **the gate must PASS on the real input before any probe of it
means anything.**

**AND THE COMPANION QUESTION TO "WHAT MUTATION MAKES IT FAIL?" IS "WHAT MAKES IT
FIRE?" — BECAUSE A MISSING CONSTRAINT PRESENTS AS EXTRA SENSITIVITY.** An
instrument that knows LESS about its subject usually reports MORE, and more
findings is the feeling of a better instrument. Worked example, f6ea8d6: a
mutant reaching the prover without its termination classification is left an
UNINTERPRETED function, so z3 "refutes" properties using arbitrary values for it
— `str-take` produced 6 refutations that way and all 6 were false. Supplying the
metadata took it to 0, and the prediction going in (mine and the reviewer's) was
that the fix would ADD refutations. **The direction of the error was backwards,
and only checking the findings BY HAND settled it** — each of the 6 was refuted
in one line of arithmetic, no solver involved. So when a change makes a
measurement more productive, verify a sample of the new findings independently
before believing the change was an improvement; a fabricating instrument and a
sensitive one look identical from the summary line.

**ASK WHAT MUTATION MAKES IT FAIL.** This repo is mostly gates, and the recurring
failure is a test that demonstrates the SETUP or one prerequisite and is then read
as evidence for the claim. If the only mutation that breaks a test is in parsing,
setup, or fixture generation, it is not witnessing its claim. VERIFY BY REVERTING
— undo the fix, watch it fail with the message you expect, restore. A test never
observed failing is a hypothesis. Prefer extracting the claimed behaviour into a
pure function and asserting every outcome, and assert the CONTROL so you know the
measurement discriminates.

**TWO QUESTIONS, AND THEY ATTACK DIFFERENT DIMENSIONS. Ask both.**

  1. **What mutation makes this fail?**
     — does the witness distinguish truth from falsehood?
  2. **What defines the universe this claim quantifies over?**
     — is it even looking at the right set?

**THEY ARE STEPS 3 AND 2 OF A PROCEDURE, AND WRITING THE WHOLE PROCEDURE DOWN
MATTERS BECAUSE ITS LAST STEP IS THE ONE THIS FILE KEPT OMITTING:**

    1. state the CLAIM
    2. derive the UNIVERSE from the claim
    3. verify the INSTRUMENT measures that universe
    4. repair EITHER the instrument OR the claim until they coincide

**Step 4's "either" is the missing degree of freedom.** Everything above is
written as though a mismatch means the instrument is broken, and often it is —
but the sharpest result this project has produced went the other way. `oath
mutate` was measuring correctly and its LABEL was wrong: every number it had
ever produced was a true statement about generated executions, reported as
"spec strength", a claim about what the specification excludes. Nothing about
the measurement needed fixing. Reaching for the instrument there would have led
straight to the generator, which #144 had already measured as the wrong repair.

Declining a claim is also a repair, and a real answer: §10 DECLINED the
candidate-script obligation, and #145 DECLINED freshness rather than closing it
on a check that could not discharge it. A narrowed claim that is exactly
supported beats a broad one that is nearly.

A witness can pass the first and fail the second completely: perfectly
discriminating, over the wrong population. The principle underneath the second:

> **A witness must derive its universe from the CLAIM, never from the
> IMPLEMENTATION.** The implementation's boundaries are hypotheses. The claim's
> boundaries are what you are trying to establish.

**AND THE STEP AFTER IT, WHICH IS WHERE FIVE SEPARATE DEFECTS LIVED:**

> **Derive the universe from the claim. Then locate the STRUCTURAL OWNER of that
> universe and make the invariant EXCLUSIVE there.**

Two steps, not synonyms. The first says which population matters. The second
says where completeness can actually be ENFORCED — because a guard that
enumerates callers, paths, shapes or setup conditions is approximating a
population it does not own, and the approximation is invisible from inside.

Five unlike instances, all found by external review AFTER strong local controls
passed, each changing the repair rather than merely explaining it:

    claim                              proxy population        structural owner
    ---------------------------------------------------------------------------
    detect recursive structural cycles cycle shapes imagined   transitive call
                                                               reachability
    count machine suspension           known stack writes      the sole
                                                               stack-growth seam
    admit every external structure     remembered API paths    the canonical
                                                               constructors
    protect decoded objects            downstream reads        construction,
                                                               before caching
    recognise the canonical corpus     the caller's CWD        repository-root
                                                               identity

Note what the proxies have in common: every one was a set someone could
ENUMERATE. That is the tell, and it is available before any code is written —
if the guard's population is a list you wrote down, ask what artifact the claim
says owns that list.

**AND THE OWNER MUST BE RECOGNISED BY THE CLAIM'S VOCABULARY, NOT THE EXAMPLES'
SYNTAX.** A control written from known instances encodes the SHAPE of those
instances; a control derived from the claim has to normalise incidental forms
away before deciding coverage. The structural-recursion gate got this wrong three
times in a row, each time enforcing a policy narrower than the one it stated:

    it looked for                     so it missed
    ------------------------------------------------------------------
    parameters typed Term/Ty          acFlatten([]Term)
    a child as ONE selector on a      args[i].Args — two steps, through
      parameter                         an index
    selectors and indexes             walk(args[1:]) — a slice

Every miss was a different ENCODING of the same structural flow, and every fix
was the same realisation: `[]Term`, `*Term`, `args[i].Args` and `args[1:]` are
one relation written four ways. The gate became useful only when its
representation matched the claim — *any recursive cycle carrying a structural
descendant* — rather than the four spellings already in mind.

**AND THE GENERAL FORM, WHICH THAT IS ONE INSTANCE OF: A CHECK WRITTEN IN ITS
SUBJECT'S OWN NOTATION INHERITS ITS SUBJECT'S AMBIGUITIES.** Recognising Go AST
shapes by their Go spelling is the version above. Recognising markdown claims by
their markdown punctuation, or shell invocations by what a command looks like as
text, are the same move in other notations — and each fails the same way, because
a notation shared with the subject cannot distinguish the categories the subject
uses it for. Backticked lowercase in prose spells member names, status values and
vocabulary alike; a number beside a backticked span is a citation, a version, or
nothing.

**IT FAILS OPEN, WHICH IS WHY IT SURVIVES REVIEW.** A recogniser short by one
form does not error — it silently matches less, and every artefact it did match
still passes. So the check reports success while covering a population smaller
than the one it names, and nothing distinguishes that from a clean run.

**THE DIAGNOSTIC IS A SEQUENCE, NOT A SYMPTOM: consecutive repairs each correct
about the previous omission and blind to the next.** One miss is a bug; three in
a row means the recogniser is enumerating spellings rather than deriving a
population, and the fourth repair will be found the same way the third was.
Notice the shape and stop patching.

**THE PROSPECTIVE TEST, askable before the check is written:** *can I say what
this recognises without quoting the subject's syntax?* If the only honest
description is a pattern, the population is that pattern rather than the claim's.
The repair is always an authority that already owns the answer — git's index for
what files exist, a parse for what a command runs, the canonical hash for whether
two declarations are the same — never a better regex.

**AND OWNERSHIP MUST BE DEMONSTRATED, NOT DECLARED — or the rule repeats the
defect one level higher.** A comment saying "this is the single entry point" is
worth nothing; the enforcement is what makes it true. Each of the repairs above
is mechanical: raw constructors have no callers outside their admitting
wrappers, stack growth has one legal producer, cycle detection walks the actual
call graph. Those are checkable claims. "I have centralised this" is not.

**AND ITS CONSEQUENCE FOR REPAIRS, WHICH IS EASY TO MISS BECAUSE THE EVIDENCE
LOOKS SO GOOD:**

> **A REGRESSION WITNESS PROVES THE REPAIRED DOOR. CLOSING THE CLASS REQUIRES
> DERIVING AND CHECKING THE FULL SET OF DOORS FROM THE CLAIM.**

A green witness over the path you just fixed is exactly as convincing as a green
witness over the whole class, and means far less. Two unlike instances, which is
why this is stated as a parent rather than as a note on either:

    #147/#149  the claim is EVERY attacker-controlled recursive descent
               reachable from `oathCheck` — not the evaluator path that
               happened to crash first. `spin` passing said nothing about the
               parser, and the parser was unguarded.
    #148       the claim is the artifact actually FETCHED AND SERVED — not a
               locally rebuilt equivalent, and not a pipeline that merely
               completed successfully.

The second shows the rule is not about recursion or about bounds. It is why
#148's proof runs the corpus sweep and the survival probe on the FETCHED bytes:
that binds three facts which otherwise drift independently — the published
digest names the downloaded bytes, those bytes reproduce the corpus identities,
and those same bytes survive the runtime probe. Without the chain a pipeline can
be fresh, correctly authenticated, and faithfully delivering the wrong
artifact.

Six instances in one session, in six unrelated layers, every one the same
mistake — *measuring the implementation's decomposition instead of the
property's*:

  claim                       measured                     should have measured
  ------------------------------------------------------------------------------
  nothing is listening        the ports I expected         every `oath serve --http`
  the corpus is verified      examples/                    what `oath fixtures` reads
  backends match Oath         providers -> vocabulary      both directions
  non-JSON is refused         the impl's own predicate     a longer type does not match
  the failure path works      "FAIL" was printed           the suite reached its verdict
  a tab cannot inject         an escaped `\t`              an actual 0x09 byte
  the corpus scores X         every meta/*.json            objects a live name reaches

This is why `pgrep -f 'oath serve --http'` is right and a port list is not; why
`capabilityKinds()` became one source of truth; why the three-way verdict became
a PURE FUNCTION with every outcome asserted; and why the port-order test checks
OBSERVABLE STARTUP rather than an exit code.

**THE LAST ROW IS THE CHEAPEST TO REPEAT, BECAUSE THE WRONG UNIVERSE IS THE ONE
ON DISK.** OBJECTS are immutable and repointing deletes nothing, so `meta/`
accumulates a record for every object ever stored — superseded ones included,
each still carrying the verdicts it held when a name last pointed at it. (The
store as a whole is NOT immutable: `names.json` and the journal both move, and
`SetMeta` overwrites metadata under an existing hash, because verdict fields are
facts about the hash that are meant to be updated.) A directory walk therefore
answers a question about the STORE'S HISTORY while looking exactly like a
question about the CORPUS. Measured cost of skipping that: a distribution
published in an issue AND in a commit message overstated the scored population by
ten definitions and listed two names as weak scorers whose live objects score
100% — their low numbers belonged to objects nothing resolves to. Written in the
same session as this rule, by someone reciting it.

**AND SAY WHETHER THE STATISTIC IS PER-OBJECT OR PER-NAME BEFORE JOINING**, since
the two differ in both directions and the join differs with them. A verdict is a
fact about the HASH — so a distribution of mutation scores is per-OBJECT, and the
right universe is the objects some live name reaches. A statistic about what the
corpus OFFERS is per-NAME, and must be built by resolving every name and keeping
duplicate resolutions: names alias (`Interval`/`Run`, `rot`/`rot-f` each share
one object today), so a set intersection silently collapses them.

**THE SAME ERROR RECURS ONE LEVEL UP, WHERE THE MISTAKEN UNIVERSE IS THE CORPUS
ITSELF.** Everything above concerns getting the corpus right. This concerns
mistaking the corpus for the phenomenon. **A corpus is an IMPLEMENTATION CHOICE
FOR A MEASUREMENT; the phenomenon is the CLAIM** — and `examples/` is not a
neutral sample of programs, it is the exhibits this project chose, weighted
toward provable arithmetic and structural recursion because that is what the
prover reaches. So a count over it supports

    "in the current Oath corpus, N definitions exhibit X"

and never

    "X is rare"

which quantifies over programs the corpus never claimed to represent. Saying
which population a figure describes is not hedging — it is the difference
between a result and an extrapolation, and only one of them survives a different
corpus.

**THE DISTINCTION HAS SURVIVED ITS FIRST REAL TEMPTATION, AND THAT IS WHY IT IS
STATED HERE AS A RULE RATHER THAN A CAUTION.** A prevalence measurement over
every proven definition in this corpus came back as one definition, which reads
irresistibly as "this is a rare pathology". The supportable sentence names the
corpus; the tempting one quantifies over programs nobody sampled. Both are one
word apart, and only the first is a result.

**AND WHEN THE CLAIM'S UNIVERSE HAS NO NAME, NAMING IT IS THE WORK** — the
property-shaped instance of *a new abstraction earns its place when it makes a
previously unaskable question expressible*, which is stated with its evidence
under the missing-artefact triggers below. Here it has a PROSPECTIVE test,
askable of any universal property before anything is run:

> *Could I write this property's guard without mentioning how the body works?*

If not, the set it quantifies over has no name yet, and the property is measuring
the implementation while looking like it measures the language. A property that
cannot SAY "every invalid input" will silently say "every input the
implementation rejects first" instead — not through carelessness, but because the
implementation's vocabulary is the only one in scope. The repair is never a
stronger sentence; it is a new definition whose entire job is to BE the set.
`hex-valid` is seven lines carrying no logic the decoder did not already have,
and the property was unwritable without it. **Cost is not the signal — EXISTENCE
is.**

**A FAILURE-PATH TEST IS INCOMPLETE UNTIL THE SUITE PROVES IT CONTINUED PAST THAT
FAILURE.** Printing `FAIL` is not evidence. Under `set -e` a bare `kill` on an
already-exited PID, a `wait` that returns non-zero, or a background timer holding
an inherited pipe will each stop the harness before its own verdict — and the
run then LOOKS like it stopped at the first problem rather than like it died.
Four instances of this in one session, every one on a path that only runs when
something is wrong, every one found by RUNNING that path rather than reading it:
a bounded probe copied back into its unbounded form at two new call sites; a
timeout branch that returned nothing because the killer had already exited; a
timer subshell that made every SUCCESSFUL probe block for the full timeout; and a
setup-failure branch that printed its FAIL and then took the remaining 28 checks
with it, silently. So: assert the final summary line, count the checks that ran,
and make the harness fail LOUDLY when its own setup did not work — a check that
cannot tell its setup failed from the defect it hunts is worse than no check.

**TWO TRIGGERS SAY "AN ARTEFACT IS MISSING", AND THEY FIRE AT DIFFERENT TIMES.**
A design that keeps ACCUMULATING EXCEPTIONS is the early one. The late one, worth
more because it fires when you are already committed: **consecutive repairs to
one issue failing for UNRELATED reasons.** Stop patching and ask what artefact
would have made every failed repair unnecessary — the individual failures look
independent precisely because each is routing around the same absent structure,
and that is what makes the pattern hard to see from inside a repair.

    issue          the repairs that failed              the missing artefact
    -------------------------------------------------------------------------
    §14            prose → deeper dependency →          a transformation table
                   relocated ambiguity
    attempts.txt   under-specification → §10            an interchange format
                   contradiction → normative doubt
    "same shape?"  structural-walker edge cases         the canonical hash
    this file      move history → stale instructions    derivation from `gh`

Note what the artefacts have in common: none is a rule, and no amount of rule-
writing produces one. This is the same law as *asserting an obligation cannot
create the structure needed to satisfy it*, met from the other end — there you
notice the structure is presupposed, here you notice its absence only after
several repairs have failed in different directions.

**BOTH TRIGGERS SAY AN ARTEFACT IS MISSING. NEITHER SAYS WHICH ONE, AND THIS
DOES:**

> **A NEW ABSTRACTION EARNS ITS PLACE WHEN IT MAKES A PREVIOUSLY UNASKABLE
> QUESTION EXPRESSIBLE.**

Not when it removes duplication, not when it shortens the code, not when it feels
cleaner — those are all satisfiable by an abstraction that changes nothing about
what can be said. Three instances, in three different LAYERS, which is why this
is a parent and not an observation about one issue:

    layer          the question that could not be asked      the artefact
    ---------------------------------------------------------------------------
    specification  "what OPERATION produced this outcome?"   §14's table
    language       "does EVERY invalid string fail closed?"  `hex-valid`
    protocol       "should attempts.txt be NORMATIVE?"       an interchange format

In each case the intuition existed first and had nowhere to land. §14's readers
could describe results but not name the operation behind one; the old property
could only talk about the decoder's recursion, never about the set of invalid
strings; and #139 was undecidable as posed until the thing under discussion —
representation, as distinct from semantics — had a name.

**AND THE CAVEAT IS HALF THE PRINCIPLE, because the reverse is the tempting
misreading: naming the abstraction makes the question EXPRESSIBLE; it does not
ANSWER it.** `hex-valid` did not prove the decoder wrong. The transformation
table did not repair §14. The interchange format did not decide §10 — the
decision there was to DECLINE the obligation, which is an answer the artefact
made available rather than one it supplied. Each abstraction's whole value was
turning an intuition into a question an instrument could then answer.

Which fixes a causal chain that is easy to report backwards. Not
*property → prover → bug*, but:

    named domain → a meaningful property → one evaluation exposes the defect
                 → the prover confirms the REPAIR

On #121 the prover never adjudicated the broken decoder at all; it was still
searching when it was killed, and a single `eval` against the named domain
settled it immediately. Attributing that discovery to proof credits the
instrument instead of the abstraction that let the instrument be pointed
somewhere. **Proof confirmed the repair. It did not find the defect.**

**THE MISSING ARTEFACT IS OFTEN A TRANSFORMATION.** A static description usually
becomes simpler rewritten as a total transformation with named operations — the
pattern the whole project arrived at independently, each time replacing FACTS
with TRANSFORMATIONS:

    authority              → journal transitions over (authority, authority_rev)
    transfer               → an authority-state transition
    the compiler boundary  → Oath semantics → neutral requirements → backend
    capability provision   → a launch transformation that may fail
    the handler protocol   → transport → Request

Each time the winning design stopped saying WHAT EXISTS and started saying HOW
ONE STATE BECOMES ANOTHER. That is where the verbs come from, and a design with
no verbs is one whose operations the reader is supplying.

**WHEN REPEATED BLIND ROUNDS REPLACE ONE INFERENCE WITH ANOTHER, STOP REPAIRING
PROSE LOCALLY.** Normalize the transformation until every input distinction has
exactly one declared disposition owned by exactly one layer.

The signal is specific and worth recognising early: a round closes the ambiguity
you fixed and reports a NEW one at the boundary that fix touched. Three of those
in a row means the object model is DISTRIBUTED, not that the prose is missing a
sentence — a decision lives in one place and the rule applying it in another, and
the gap between them is invisible from either. The tell that confirms it: the
undetermined readings turn out to be cases whose DECISION was already agreed and
whose APPLYING RULE was absent. Nothing was wrong; it was scattered.

The descent this produced, each step reducing what a reader must combine mentally:

    distributed prose -> localized rules -> foundational definitions
                      -> a single transformation table

**THE PROSPECTIVE TELL, which is worth more than the retrospective one:** a
section that keeps saying what the RESULT should be without naming the OPERATION
that produced it. Outcomes scattered across paragraphs are the distributed model
before anyone has noticed. Look for verbs — preserve, canonicalize, discard,
lift, refuse — and if a section has none, the operations exist but are unnamed,
and a reader is inferring them. That is the shape #122 spent three rounds
eliminating, and it is visible before any round is dispatched.

Two things fall out that no amount of re-reading finds. Normalizing forces a
missing OPERATION into the open — a verb the old vocabulary never had, because
nothing in the scattered form had to name what kind of thing each rule did. And
asking one question per row, *where does this fact enter?*, finds IMPLEMENTATION
errors rather than wording ones: it caught a value stamped at the wrong moment
and a behaviour no supported stack could produce.

**AND THAT EFFECT IS NOT RESERVED FOR NORMATIVE TEXT OR FOR THE END OF A
NORMALIZATION ARC — WHICH IS THE READING THIS PARAGRAPH INVITES, AND IT IS TOO
NARROW.** The mechanism is only that a table forces every local statement to
become one row of a single model, and contradictions that hide easily across
paragraphs cannot hide across rows. So it works as a CHEAP AUDIT on ordinary
prose, applied deliberately, with no rounds and nothing under revision. Worked
example: a tutorial table of five survivor dispositions, written purely to
communicate, immediately exposed three stale facts in the surrounding
explanations — two of them claims already corrected elsewhere whose copies had
not been retired, and one an overstatement no one had re-read closely enough to
notice. None was found by re-reading; each was found by the row next to it.

Close such an issue on a STRUCTURAL criterion, not an empirical one. "Every
distinction has exactly one disposition" is checkable; "the last round found
fewer problems" is a judgement that gets easier to make each time. A later round
can still find a wrong disposition or a missing row — but it will no longer be
finding *"I could not tell where this rule lives."*

**DO NOT WRITE A SECOND STRUCTURAL-EQUIVALENCE ALGORITHM. CANONICAL IDENTITY
ALREADY ANSWERS THE QUESTION** — the sharpest instance of *derive, do not
duplicate* above, kept in full because the cost it names is specific. In a
content-addressed language, canonical
structural equality IS hash equality: a definition's hash is the canonical
encoding of its declaration, so two structurally identical declarations have one
hash by construction. Any later code asking whether two Oath declarations are
"the same shape" must first justify why hash equality is not the correct
relation — and that justification is usually not available.

The cost of ignoring this is not verbosity, it is INCOMPLETENESS. A hand-written
matcher compares the fields its author thought to compare and silently accepts
anything differing elsewhere; a hash compares every byte of the canonical form.
Reconstructing the declaration and hashing it is also self-maintaining, because
it stays aligned with artifact identity instead of drifting from it as a second,
hand-maintained notion of "same type".

Written after a structural walker was built, reviewed, found to compare a type
constructor's tag while ignoring surplus fields that change its identity, and
then deleted in favour of four lines that construct the declaration and hash it.

**BEFORE REQUIRING A TRANSPORT DISTINCTION TO BE PRESERVED, ESTABLISH THAT EVERY
SUPPORTED STACK CAN STILL OBSERVE IT AT THE ADAPTER BOUNDARY.** If the transport
has already erased it, the specification must CANONICALIZE it, REFUSE the input,
or OMIT the rule. **It cannot mandate preservation of information no
implementation receives.**

Three rules written in one sitting failed this and were withdrawn the same day,
each found by implementing against a real stack rather than by reading. The
instances are in `docs/milestones.md`, deliberately not here.

The two failure directions are the same axis and both are cheap to commit: a
blind round finds obligations too LOOSE to derive; review finds obligations too
STRONG to implement. A specification is wrong one way when a reader cannot
reconstruct the rule, and wrong the other when an implementer cannot obey it.
Only measuring against a real stack distinguishes "strict" from "unsatisfiable" —
reading cannot, and neither can taste.

**BUT THE AXIS IS NOT THE WHOLE SPACE, AND WHAT IS OFF IT IS INTRODUCED BY THE
REPAIR ITSELF.** One backed-out requirement produced three defects in three
successive attempts, each found by the NEXT question rather than by re-reading:

  required but unspecified          conformance demanded bytes no reader could
                                    derive — the vocabulary lived only in the
                                    reference implementation
  locally repaired, globally        two normative sections assigned incompatible
  contradictory                     obligations; each was fine alone
  author uncertainty made           "WHETHER THIS IS REQUIRED IS UNDECIDED" was
  normative                         written INTO the rule, handing every reader
                                    the open question

The parent: **a repair cannot validate a property that requires stepping outside
the repair's own perspective.** You cannot see the missing vocabulary because you
know it, cannot see the contradiction because you are reading one section, and
your own uncertainty feels like honesty rather than like text. So the three
checks are not a review checklist — they are the three perspectives an edit
cannot occupy, which is also why each already has an instrument here: another
SECTION (contradiction), another IMPLEMENTATION or mechanism (missing
vocabulary — what the second kernel and the blind rounds are for), another
AUTHOR or round (unstated assumptions). Could a reader who knows only this
document reconstruct it; does any OTHER section now disagree; and does the
sentence transmit a decision or transmit that one is pending. **Never resolve the third by
writing the uncertainty down** — a specification that records its author's open
questions makes every implementation inherit them. Put the question on the issue
and leave the text determinate, even if determinate means "not required".

**THE GATE IS THREE-WAY: `oath eval` is the reference.** Never compare one backend
against the other alone — two identically wrong lowerings agree. Writing the second
backend already found a real defect in the first (a type assertion on a concrete
type meant `match` on a directly-constructed value would not build at all), which
is the oathrs N-version argument arriving in the compiler.

**PROPERTIES AND REVIEW FIND DISJOINT DEFECT CLASSES.** Across the application,
Oath's own instruments found ZERO of the twelve defects — properties caught
ordinary semantic failures, review caught shared mistaken boundaries, vacuity,
and near-misses the properties had encoded ALONG WITH the implementation. A
property whose guard restates the implementation's own predicate is not
independent evidence, and mutation scoring cannot see it either, because
mutating the body mutates the guard with it.

## Before adding anything to the protocol

Ask which of four concerns a proposal belongs to — they now evolve
independently, and only the first changes what a conformant implementation must
do: PROTOCOL (normative; apply §13's guardrails), REGISTRY implementation,
AGENT WORKFLOW, UI/rendering. "The registry needs X" stopped being an argument
for changing the protocol.

For a new JOURNAL field, ask: WHO WAS THE ONLY PARTY CAPABLE OF KNOWING THIS AT
THE MOMENT IT HAPPENED? (DESIGN.md, four categories)
  - a participant signed it        → ASSERTION. Preserve verbatim.
  - nobody — it is computed        → DERIVED. Do not store; re-derive on every verification.
  - only the actor performing it   → OBSERVATION. Preserve, and LABEL it as an
    observation: it is authoritative about the observer and nothing else, and no
    verifier can check it (`time`, the authenticated principal).
  - it defines what counts as SAME → EQUIVALENCE. Pin it, explicitly, versioned.

## Roadmap / backlog

GitHub issues on miclip/oath-lang. **The queue's bucket table is the only place
this file introduces an issue as work, and `gh` is the only authority on any
issue's STATUS — never restate either here.** A roll-call of what is closed, or
of open projects with one-line descriptions, is a second enumeration competing
with the queue; both have sat here before, and both rotted.

Read closed issues + commit messages for the design reasoning;
`docs/milestones.md` for what each milestone established — including where a
milestone shipped a SUBSET of an issue that remains open.

## Working in this repo

- Toolchain: Go ≥1.25, `z3` on PATH (`brew install z3`). `make build`.
- `make verify` re-puts every example in dependency order; `make prove`
  is single-pass (apiProve reaches the §7.2 self-lemma fixpoint internally,
  with lemma-growth gating and relevance filtering).
- **The corpus is `examples/*.oath` PLUS `apps/*/*.oath`.** `make verify`,
  `oathrs/conformance.sh` and the `Makefile`'s `APPS` list must stay in step, or
  divergence reports become confidently wrong.
- The `codebase/` store IS COMMITTED (journal included — it's the audit
  trail and is not regenerable). Never edit it by hand; keep it in sync by
  committing after put/prove runs.
- **`make verify` APPENDS TO THE JOURNAL EVEN WHEN NOTHING CHANGES.** It re-puts
  every example into the DEFAULT store, and a re-put at an unchanged hash is
  still journalled `accepted` — so a documentation-only session that runs it
  leaves ~208 entries republishing the corpus at its existing hashes, with no
  object, meta or name moving. Check `git status codebase/` before committing,
  and `git checkout HEAD -- codebase/log.jsonl` if the entries record nothing
  (`HEAD` deliberately — see the index caveat below, which this line had wrong
  until review read the two together). The
  journal is append-only and tamper-evident, which is exactly why it should not
  advance for a change that did not touch identity.
  **THE INVERSE COSTS MORE AND HAS NO WARNING SIGN:** iterating on a definition
  re-puts it at each intermediate hash, and every draft is journalled `accepted`
  — the evidence layer asserting a publication that was never intended. The
  abandoned OBJECTS are inert (unnamed, reachable only by hash); the ENTRIES are
  not. So when a change lands over several attempts, rebuild in ONE pass before
  committing. The naming rules cover this hazard for names only, and a repointed
  name leaves no trace of the drafts it passed through.
  **TWO THINGS MAKE THE OBVIOUS RESET WRONG, and both were found by review after
  one of them had already bitten:**
    - `git checkout -- <path>` restores from the INDEX, not HEAD. After any
      `git add`, it silently restores the drafts it was meant to discard. Use
      `git checkout HEAD -- codebase/ fixtures/`, which resets both.
    - NOT EVERYTHING UNDER `codebase/` IS REGENERABLE. `oath waive` records a
      hand-written justification into meta; a blanket reset destroys it and a
      rebuild cannot bring it back. So READ `git diff HEAD -- codebase/` first
      and confirm every change is a re-put you made — if any is authored, save
      it before resetting or do not reset at all.
  Note that the SAME blindness appears in both commands, which is why the second
  bullet was written wrong first: plain `git diff` compares against the INDEX, so
  once anything is staged the inspection reports a clean tree and certifies the
  destructive reset as safe. `git diff HEAD` is the one that answers the question
  being asked. An instrument guarding a hazard can share the hazard's blind spot.
- Re-putting a definition MERGES metadata (the old wipe-wart is fixed):
  verdict fields (proofs, mutation score, waivers) are hash-keyed facts and
  survive; naming is per-alias — structurally identical defs are one object
  with several names (`aliases` in meta), and each name keeps its own
  constructor vocabulary. `oath waive` records judged-equivalent surviving
  mutants with justification; waivers report separately, never as kills.
- Known flake: proofs give Z3 15s per goal; under machine load a goal can
  time out and record fewer proven props. Re-running `oath prove <name>`
  converges (prior proven props persist as lemmas).
- Author attribution: pass `--author <principal>` or `OATH_AUTHOR`;
  convention so far: `claude-main` for this assistant, humans by GitHub
  handle. Unattributed puts are journaled as `unattributed`.
- Commit style: explain the design decision, not just the change; honest
  about limitations. Falsified/unproven results are features, not
  embarrassments — never hide them.
- **KEEP GITHUB'S CLOSING VERBS OUT OF THE BODY.** The parser is LEXICAL, not
  semantic: a commit message containing "would close #145 falsely" — inside a
  sentence arguing AGAINST closing it — closed #145. This repo writes long
  messages that discuss issues constantly, so the exposure is routine rather
  than exotic. Refer to issues as a bare `#N` in prose, and reserve
  `closes/fixes/resolves #N` for a dedicated final line when that is actually
  the intent. Narrow operational fact, earned once, at cost.

  **A NEGATED OR QUOTED VERB IS NOT INERT.** There is no sentence context, no
  quotation and no irony: the parser sees a verb adjacent to a number. A commit
  that DISCUSSES this hazard must spell the number differently or omit it — the
  belief that writing about the rule exempts you from it is how it recurs.

  **AND CHECK `stateReason`, NOT JUST `state`, AFTER ANY CLOSE THAT WAS NOT
  DELIBERATE.** A parser close records `COMPLETED`, so a DECLINED issue reads as
  done; `gh issue close --reason "not planned"` requires the issue OPEN, so
  correcting it means reopening and re-closing.

- The examples double as the conformance corpus (SPEC.md §10): treat
  hash changes in `codebase/names.json` as meaningful diffs.
- **EDITED A FILE UNDER `docs/`? RUN `make webdocs` AND COMMIT THE RESULT.**
  Several `docs/*.md` are mirrored verbatim into `website/content/docs/`
  (`website/lib/refdocs.ts` lists them), and `make check-web-docs` fails CI on
  any drift. It is a separate gate from `check-doc-numbers`, it is not part of
  `make verify`, and nothing local reminds you — this landed on `main` red for
  exactly that reason after SPEC §14 and `effects.md` were edited.
- **CHANGED `codebase/` IN A WAY YOU INTEND TO COMMIT? RUN `make
  playground-assets` AND COMMIT THE RESULT — but READ `git diff HEAD --
  codebase/` FIRST, because regenerating BAKES whatever the store currently
  holds into a committed asset.** A dirty store is not automatically a reason to
  regenerate: `make verify`'s no-op journal appends are meant to be RESTORED
  (see the reset rules above), and regenerating before restoring them publishes
  entries that were never intended. Clean first, then regenerate only what
  survives. The snapshot gate says exactly this in its own failure message.
  Order: inspect, restore what should not stand, THEN regenerate.

  `website/public/pgrt/corpus-snapshot.json` mirrors `codebase/` for the browser
  playground, and `make check-playground-snapshot` fails CI on any drift. Same
  shape as the rule above and a DIFFERENT trigger: that one fires on editing
  `docs/`, this one on the STORE's committed content, so a change touching no
  documentation at all can still red the build. Also pushed to `main` red for
  exactly this reason, after #161's guards rehashed four config definitions.

  **THIS TRIGGER READ "MOVED A DEFINITION'S HASH?" AND THAT WAS NARROWER THAN THE
  GATE IT GUARDS.** `buildSnapshot` serializes `names.json`, `log.jsonl` and
  EVERY file under `objects/` and `meta/`; the gate calls that generator and
  compares bytes. So the drift set is every store write, and a hash move is one
  member of it — banking a verdict moves no hash and drifts the snapshot through
  `meta/`, and `make verify` drifts it through the JOURNAL alone, at unchanged
  hashes, which is the case the old wording excluded most confidently.
  `gen-snapshot.mjs` is the authority on the surface; do not restate its file
  list here.

  **AND IT HAS A SECOND TRIGGER THAT NO GATE WATCHES: A KERNEL-SOURCE CHANGE.**
  `playground-assets` also rebuilds `oath.wasm`, the kernel the browser actually
  downloads, so a corpus write keeps it fresh transitively — but a change
  touching only `oath/*.go` moves the wasm with nothing to notice. The snapshot
  gate covers `corpus-snapshot.json` alone, and
  `check-playground-wasm.mjs` says in its own header that it is NOT a freshness
  check: it is green over a months-old binary that still agrees with the
  reference on what the corpus exercises. The build is deterministic
  (`-trimpath -buildvcs=false`), so a rebuild is the test. This is not theory —
  `4147d50` changed `oath/fixtures.go` and shipped a stale served kernel until
  the next corpus write regenerated it.

  **AND NOTE WHERE THE DEFECT WAS: THE CODE AVOIDED IT AND THE GUIDANCE POINTING
  AT THE CODE REPRODUCED IT.** The generator is exported precisely so the check
  cannot re-implement the comparison, and its comment says a hand-written
  checker would have compared "the fields its author remembered — here, that
  would have been names.json". The trigger above then named identity, which is
  that same remembered field wearing the claim's vocabulary. A gate derived from
  the structural owner does not protect a TRIGGER written from recall.

  **DO NOT ENUMERATE THE GATE SET FROM MEMORY OR BY GREP. RUN `make ci-local`.**
  It derives the gates from the workflow's `pull_request` triggers, classifies
  every step, and REFUSES on one it does not recognise — so a step added to CI
  cannot silently escape it.

  **IT RUNS A SUBSET AND SAYS SO IN ITS OWN OUTPUT.** Action steps (checkout,
  setup, upload), the nine-hour cold re-derivation, the PR-context steps and the
  one MUTATING step (`make verify`) are skipped with reasons. So "ci-local
  green" is not "CI green", and the honest claim after running it is the one the
  script itself prints — **read the count it reports rather than repeating a
  fraction from here**, which is the mistake the paragraph below documents five
  times over.

  **A SKIP THAT NAMES A PREREQUISITE MUST TEST FOR IT.** Several steps were
  skipped on assumptions — *"wasm32-wasip1 may not be installed"*, *"cloud build
  tag"* — that were FALSE on the machine that wrote them, so real gates had
  never run locally for no reason. They are probed now, and a probe that finds
  the prerequisite absent says PROBED and how to supply it. The Postgres
  integration step is DESTRUCTIVE — the cloud tests truncate their tables — so
  reachability is not consent: it also requires `OATH_CI_LOCAL_PG=1`, meaning
  the database at that DSN is disposable. Finding a server proves one EXISTS,
  never that anyone agreed to lose it.
  An untested reason ages into a fact nobody rechecks, and the sweep quietly
  covers less than it claims — a silent cap in the one script whose entire job
  is reporting what it did not do.

  This paragraph has now been wrong FIVE times, and the fifth is a different
  mode from the first four. It first named three gates from memory, then four,
  both by someone who had just been red on CI for exactly this. Replacing recall
  with a one-line grep then failed three more times for UNRELATED reasons — it
  matched commands inside prose comments (recommending `make fixtures`, which
  REWRITES THE COMMITTED FIXTURE TREE); it dropped the
  `OATHRS_CONFORMANCE_PROVE=oracle` prefix,
  turning the two-minute push gate into the NINE-HOUR scheduled job; and it saw
  only `make` lines, silently omitting the Go and Rust test steps. **A regex over
  YAML is not a parse, and each repair was correct about the previous defect and
  blind to the next one.**

  **THE FIFTH FAILURE IS THE ONE WORTH GENERALISING: THIS PARAGRAPH NAMED THE
  ARTEFACT THAT WOULD SETTLE IT, THE ARTEFACT WAS BUILT THE SAME DAY, AND THE
  PARAGRAPH WENT ON SAYING IT DID NOT EXIST.** It read *"there is no local target
  that runs what it runs"* and sent readers to parse the YAML by hand — which a
  session then did, faithfully, and missed `ci-local` because the file it trusted
  told it there was nothing to miss.

  > **WHEN GUIDANCE NAMES A MISSING ARTEFACT, BUILDING THAT ARTEFACT IS THE
  > TRIGGER TO RE-READ THE GUIDANCE.** Nothing else will fire: the prose is
  > untouched, no test covers it, and the sentence goes on parsing as sensible
  > advice. A stale instruction that describes a GAP is worse than one that
  > describes a fact, because it actively routes readers away from the fix.

  Two hazards a reader cannot discover by looking, which is why they are here and
  the list is not:

    - **Some CI steps MUTATE locally.** `make verify` appends to the append-only
      journal even when nothing changes; `make prove` writes verdicts back into
      `codebase/`, and `make check` is `verify prove` — not a sweep. `make
      fixtures` touches neither, but it REWRITES the committed `fixtures/` tree
      and `website/lib/outcomes.json`, so it is equally not a sweep step. CI runs
      these against an ephemeral checkout where all of that is harmless. Here it
      is not. The `check-*` targets are read-only and safe to run in bulk.
    - **Conformance mode is part of the command, not decoration.**
      `OATHRS_CONFORMANCE_PROVE=oracle ./oathrs/conformance.sh` is the push gate
      (~2 min); the bare invocation is the cold re-derivation (9+ hours).

- **DRIVE SUBSTANTIAL IMPLEMENTATION WORK THROUGH `conclave`, NOT SOLO.** It runs a
  multi-agent session — advisor `codex`, implementer `claude`, you as `--operator
  agent` — so the approach is pressure-tested by the advisor *as* it is built, which
  catches premise and boundary errors earlier than implementing alone and reviewing
  after. Start it with `conclave session --operator agent`; it needs a long-lived open
  stdin, so drive it from a FIFO with a writer held open (a plain `echo >fifo` per call
  sends EOF and ends the session). Give the goal as one message (frame multi-line input
  with `<<EOF … EOF`), then answer pauses (`/continue`, `/rotate <reason>`, `/allow`,
  `>advisor …`/`>implementer …`); `conclave --help` is the full driving protocol and
  `conclave status <id>` inspects a run. `--operator agent` tells the advisor a machine
  answers, so it escalates about premises and ambiguous criteria, not permission
  (`.conclave/config.json` bypasses permission prompts). This does NOT replace the line
  below: `codex` advises during the build, and a separate `codex review` still reads the
  final diff.
- Run `codex review --uncommitted` before committing, and iterate until clean.
  **NO REVIEW DEBT IS OPEN** (#150, closed). If the reviewer is ever unavailable
  again, say so IN THE COMMIT, keep the debt bounded to those commits, and
  discharge it in RISK order — kernel bounds first, because a deployment pipeline
  distributes whatever runtime behaviour those commits contain, faithfully and
  quickly.

  **AND DO NOT LET A GREEN SUITE STAND IN FOR IT.** The one time this debt
  accumulated, the eventual review found SEVEN defects in 31 commits, FOUR of
  them in code written to enforce safety — a cycle detector, a frame counter, an
  admission boundary, a store-identity guard — every one carrying two-way
  controls and injection controls that passed. A self-written control inherits
  its author's imagination of the failure mode, which is precisely the class a
  second reader catches and no local gate can.

  Two method notes, earned: `codex review --base` compares against HEAD, so a
  MIDDLE commit range needs a `git worktree` at the range's head with a branch at
  its base. And documentation and startup claims need a separate READING pass —
  code review will not ask whether a number is copied rather than derived,
  whether work-state prose has decayed into history, or whether a sentence
  claims more than its authority establishes.
  **WHEN REVIEW IS UNAVAILABLE — rate limit, outage — SAY SO IN THE COMMIT AND
  KEEP THE DEBT BOUNDED TO THOSE COMMITS.** Tests and mutation controls are strong
  evidence and they are not a substitute: what this review catches is a
  different class — plausible claims, and instruments that test something
  adjacent to what they assert. Both are invisible to a green suite by
  construction. So the honest move is to name the specific commits carrying no
  external review, not to let "the tests passed" quietly stand in for it, and to
  re-review them when it returns.

## The team store

`oath serve --http <addr> --tokens <file>` is the hosted layer: MCP over
HTTP, principals authenticated by bearer token (client `author` fields are
ignored), repoint policy in `<store>/policy.json` (authorship separation
via props/body lineage diffing, require_total, forbid_falsified,
min_mutation_score). Blocked submissions store the object and journal
`blocked`; the name doesn't move. docs/teamstore.md has the full model.
Never commit a tokens file.

## The second kernel

`oathrs/` is an independent Rust kernel, built BLIND from docs/SPEC.md +
fixtures/ only (never the Go source), passing all six conformance checks —
including byte-identical hashes, verify transcripts, analyses, and 189/189
proof outcomes. `oathrs/conformance.sh` is the cross-kernel gate; run it
after any change to the Go kernel that could touch semantics, and treat
any divergence as a spec bug or kernel bug to be filed. Preserve its
independence: never "fix" oathrs by copying from oath/ — fix the spec and
let a blind agent fix the Rust. `oathrs/DIVERGENCES.md` is the record of
every ambiguity found this way.

**RUN IT IN ORACLE MODE. The default is the nine-hour job.**

    OATHRS_CONFORMANCE_PROVE=oracle ./oathrs/conformance.sh    # ~2 min

This is the gate **every push runs in CI**, and it is the one that decides
whether a change is safe. It checks 1-4 live and settles 5-6 by byte oracle: an
outcome is a pure function of (script bytes, solver version, rlimit), so
byte-identical direct-attempt scripts under a pinned z3 DETERMINE identical
outcomes — including the ones that never prove. **The COUNT of those scripts is
derived, so it is not written here**: it moves with the corpus, and the copy
that used to sit in this sentence said 447 long after the ledger had passed 500.
`fixtures/prove/outcomes.json` is the authority, and `check-doc-numbers` holds
the prose that quotes it to that authority — which is precisely why the figure
belongs there and not in a sentence no gate reads.

The bare `./oathrs/conformance.sh` defaults to `full`, the cold empirical
re-derivation. CI runs that only on `schedule` / `workflow_dispatch` with a
350-minute timeout. **It took over nine hours locally**, because ~145 properties
do not prove and each burns the full 400M rlimit through every strategy,
serially. The instruction above used to omit the mode, which sent a session
straight into the scheduled job while believing it was running the push gate.

**WHAT FULL MODE STILL BUYS IS ENUMERATED IN `conformance.sh`'S OWN SCOPE
COMMENT. READ IT THERE.** It sits beside the code implementing it and moves with
it, and every attempt to summarise it here has been wrong — so this file states
no version of it, not even a count of its parts. `docs/milestones.md` carries
why.

The one thing that is a fact about THIS FILE rather than about the harness, and
so belongs here: **a spent PINNING instruction is not a spent WITNESS.** Do not
let a #139 scoping pass read "the scripts are pinned" or "§10 declined it" as
permission to delete the re-derivation — those sentences are about script bytes,
and verdict coverage is a separate claim.

**EVALUATING A CANDIDATE z3 IS TWO MEASUREMENTS, AND THE CHEAP ONE CANNOT
SUBSTITUTE FOR THE OTHER.** Proof outcomes are a pure function of (script bytes,
solver version, rlimit), so a version bump moves verdicts and the ledger is
settled under ONE pinned version. `.github/workflows/solver-upgrade-probe.yml`
is the dispatch-only probe; read its header for what it does and does not
establish. The ORDER is what a session needs here:

  0. **PROBE THE PROPERTIES PREVIOUS CANDIDATES LOST, BEFORE SWEEPING ANYTHING.**
     Every candidate so far has failed the same one at the normative budget, so
     this is the cheapest available REFUTATION of a pin flip — one probe job,
     no corpus sweep, and a confirmed loss there ends the evaluation. **THE
     PROBE WORKFLOW'S STORED `properties` DEFAULT IS THAT LIST** and is the one
     authority for it: dispatch it unchanged. The list is not copied here, and
     `docs/milestones.md` carries only the EVIDENCE behind each member — which
     candidate lost it and with what verdict. Appending to the register when a
     round confirms a loss is part of finishing that round.
  1. sweep the whole corpus at a SMALL budget under the candidate
     (`OATH_SWEEP_ALL=1` with an explicit `OATH_PROVE_RLIMIT`; read-only, writes
     no verdict), and
  2. dispatch the probe with the candidates THAT sweep derived — **the
     LEDGER-proven properties it did not prove, which is NOT the same set as the
     A/B diff against the current pin.** A property whose ledger verdict needed
     more than the sweep's budget is `unknown` under BOTH solvers and cancels out
     of any differential taken there — so a diff-derived list is blind to a
     regression in exactly the properties that cost the most to prove. The A/B
     control still runs: it is what disciplines the GAINS. It is simply not the
     authority on the candidate list.

**THE TWO DIRECTIONS HAVE DIFFERENT EPISTEMIC STANDING AND MUST NOT BE REPORTED
ALIKE.** A GAIN at a reduced budget is sound and conservative: the candidate
reached it with less than the ledger allowed. A LOSS at a reduced budget is a
CANDIDATE and nothing more, because that budget cannot distinguish *lost the
proof* from *ran out of budget* — only the normative `proveRlimit` can, which is
the probe's whole purpose. **And never let the workflow's stored default property
list stand in for the list step 1 DERIVES** — it is the step-0 register, the
properties previous candidates lost, so dispatching it in step 2's place
confirms the old set and silently misses the new one. The register is correct to
dispatch AS STEP 0 and wrong anywhere else; the workflow's own comment is the
authority on which is which.

**AND THE PROBE'S JOB CONCLUSION IS NOT ITS VERDICT — READ THE VERDICT LINE.** A
CONFIRMED REGRESSION leaves the job GREEN, deliberately: `exit 1` is reserved
for `refuted`, because failing a job on a regression would conflate *the
instrument broke* with *the measurement found something*. So a run whose jobs
all say `success` may carry any verdict at all, and the `::warning::` is the only
signal at run level. Read each job's `status=… caps=… pin_match=…` line and the
verdict beneath it; a summary built from conclusions reports a clean probe over
a confirmed loss, which has already nearly happened once.

**ONLY `unknown` IS A VALID NEGATIVE.** `invalidated` is SPEC §7.2's "no valid
negative verdict exists", a capHit is a host fact, a signal death is the runner,
and `refuted` on a ledger-proven property is a DISAGREEMENT ABOUT TRUTH rather
than a lost proof. Each maps to "not measured" or to something louder — never to
a regression. This is the general rule about implementation limits reported as
semantic facts, arriving where it costs a wrong upgrade decision.

**AND THE CHEAP SWEEP UNDERSTATES AN UPGRADE BY CONSTRUCTION**, because it proves
against the SETTLED lemma library while a real upgrade re-derives cold, where an
unproven lemma is simply absent downstream. Those are different claims; do not
report one as the other. `docs/milestones.md` carries what the 5.3.1 run found.

**AND THE DECISION ALL OF THAT FEEDS IS A LADDER OF REFUTATIONS, NOT A SCORE.**
Net gains are the statistic a reduced-budget sweep is best at producing and the
one it is least entitled to decide on, so a candidate never wins on count. Three
rungs, cheapest first, each one sufficient to END the evaluation:

    0. the probe's STORED property list, at the normative budget — the register
       of what previous candidates lost. One confirmed loss ends it.
    1. the set THIS candidate's sweep derived, at the normative budget. Same.
    2. a COLD re-derivation of the corpus under the candidate.

**RUNG 2 IS NOT OPTIONAL AND IS NOT A FORMALITY**, which is the half a clean
rung 0 and 1 makes easy to skip: those rungs prove against the lemma library the
LEDGER holds, while adopting a solver re-derives without it, so every gain they
measured is conditional on a lemma state the upgrade itself dissolves. Solver
search is not monotonic in its lemma set, so the direction of that effect is not
assumable either. It costs the full conformance mode — hours, and CI cannot
finish it (#193).

**SO "NO REGRESSION FOUND" IS NOT "FLIP THE PIN".** After a clean rung 0 and 1
the supportable verdict is *not refuted yet*, and the pinned solver keeps the
ledger until rung 2 runs. What the pin buys is that every recorded outcome was
settled under ONE version; a flip spends that and must buy something
commensurate. **The pinned version itself is NOT written here** — the authority
is `fixtures/prove/outcomes.json`'s `solver` field, which `oath/bridge.go`'s pin
is tested against, and a copy in this file is a duplicate that nothing checks.

**DO NOT PUT A `CLAUDE.md` (or any session guidance) INSIDE `oathrs/`.** The
§10.0a blind surface deliberately lifts the `oathrs/` prefix ban in order to ship
the Rust to a blind subject, so a nested guidance file gets EXPORTED — and
session guidance is the purest form of what the export exists to withhold: it
states the reference implementation's conclusions in prose, which is exactly what
the subject is supposed to derive from the specification. `blind-export.py` now
refuses these by BASENAME at any depth, but the cheaper rule is not to write one.
The same caution applies to any new file under an allowlisted tree: ask what a
blind subject would learn from it that the SPEC does not say.

## Doc map

- `docs/milestones.md` — **what each milestone established, and what it
  deliberately did not.** The history this file used to carry.
- `README.md` — tour + quickstart. `DESIGN.md` — rationale, spec-strength
  problem, prior art, split-agent experiment writeup, roadmap phases.
- `docs/SPEC.md` — normative kernel spec (conformance target).
- `docs/effects.md` — capability model RFC; all stages resolved except
  time/interleaving. `docs/teamstore.md` — hosted store + policy model.
- `docs/generics.md` — dictionary-passing convention (#33 B1): a type
  class is a capability record; generic combinators in
  examples/generic.oath, proven over ALL dictionaries; B2/B3 deferred.
- `docs/refinements.md` — refinement types (#69), DESIGN ONLY. Settles the
  load-bearing question: refinement identity is SYNTACTIC (semantic identity
  would make hashing undecidable and solver-dependent, and would break the
  blind-kernel experiment); logically-equal refinements are related by the
  DISCOVERY layer, as bodies already are. Obligations get the guarantee ladder
  rather than being a hard type error.
- `docs/floats.md` — the IEEE `Float` identity decision (bit-identity, `==` is
  Leibniz/SMT `=`, canonical NaN); `docs/native-containers.md` — `Set`/`Map`
  compiled to native Go maps, differential-gated (#13).
- `docs/publishing.md` — THE PRACTICAL GUIDE: keygen, reserve, publish, delegate,
  and how to propose a standard-library addition (membership modes, the PR flow,
  what gets accepted). The how; `authority.md` is the why.
- `docs/authority.md` — THE AUTHORITY MODEL as protocol, not as history: why
  authority is a principal, why revisions version authority state, why reservation
  is explicit while exact-name ownership is inferred, why retention beats denial,
  why protocol roots are `key`/`sys` only, and what a third party can check from
  the journal alone. Written for someone building a second registry; deliberately
  contains no methodology. SPEC §8.7 is the normative text.
- `docs/licensing.md` — licensing as an EVIDENCE DOMAIN: publisher asserts signed
  terms in the envelope, registry derives what a composition permits under a
  named versioned model. UNSTATED is never permission and is contagious.
  `oath license <name>` / the `license` MCP tool.
- `docs/discovery.md` — `oath find`: discovery by property content-hash, not
  name (spec-query, cross-type, proof-implication); the invariant that the
  discovery layer never touches identity; `docs/egraph.md` — semantic
  canonicalization (body-equivalence via AC-normalization; type-directed).
- `docs/tutorial/circle.md` — a worked compiled example (reads a radius, prints
  circle area over exact ℚ); `docs/tutorial/discovery.md` — the four `find`
  modes end to end (by example, fresh spec, proof-implication, e-graph).
- Registry (the #14 layer): `docs/deploy.md` — the GCP/CI deploy walkthrough;
  `docs/registry-auth.md` — signatures-as-principals decision; `docs/registry-verification.md`
  — the verification worker pool + async require_proven gate; `docs/store-drivers.md`
  — the backend seam, GCS/Postgres drivers, and the cutover runbook.
- SPEC §13 + `docs/implementability.json` — independent implementability. NOTE
  FOR FUTURE SESSIONS: this is a GUARDRAIL, not the project. It has done its job
  (generalised past §12, found a fifth defect class, documented its own
  boundary); do not spend cycles refining the measurement. Use it when changing
  normative text, and treat §8.6's unwitnessed obligations as ordinary evolution
  of that section. DESIGN.md carries the durable results: the three-layer model
  (historical assertions / derived facts / equivalence), their epistemic
  contracts and distinct failure modes, and the line the record model follows —
  *the journal preserves everything the publisher signed and nothing the registry
  merely computed*.
  The ledger asks: can an unseen implementer build a section from the published
  surface WITHOUT inference? Distinct from conformance; no run has reached PASS yet.
  `scripts/blind-export.py` builds the isolated dispatch root (preflight-verified,
  no `.git`); `docs/experiments/blind-license-evaluation.md` is the round record.
- `docs/experiments/` — split-agent, rematch, and flywheel writeups.
  `webhook-friction.md` is the ranked demand list from #120.
- `oathrs/DIVERGENCES.md` — 60+ entries; the N-version findings record.
- History of decisions lives in commit messages (deliberately detailed) and
  DESIGN.md; external review responses are summarized in DESIGN.md.
