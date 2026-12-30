# Plan review: the edit of fork Q2 in the safety phase 3 spec (t-11048OKF)

**Verdict: blocker** -- 3 blocking findings in the block's new sentences, 9 fixes that do not block. failure_class: `spec`. The ruling itself is not reopened. With R1 to R9 below the edit is fit.

- the block's two new sentences: blocker -- F1, F2, F3
- step 3a: fit_with_fixes -- a case for code exists, but for about 10 lines, not 25 (see the section on code or text)
- places on the old side: fit_with_fixes -- F5, F6, F8

## Findings

**F1. blocker. The agent cannot find the reply from what it is shown.** The block says that a row marked (their answer) "cites answer:<task>/<n>". The printed row does not hold the citation: `knowledge.go::wholeRows` prints the mark *in place of* the source. Run: a row with source `answer:r-e15c115c/1` came out as `- KN-1: the factory may push its branches (their answer)`, the same in the brief's rows and in `factory knowledge list` (`knowledge.md` has the same printer). The agent then asks again, the cost the ruling removes, or guesses the request. The source stands in `.light-factory/knowledge.yaml`. R1 sends the agent there.

**F2. blocker. The answer file alone often names no act.** Run: the question "1. May the factory push its branch? a. yes b. no", answered "1a", leaves an answer file that holds `### reply 1` and `1a`. "For exactly the act it names" then permits nothing, or whatever the row says, which the ruling forbids. The question stands beside it in `questions/<n>.json`. R1 has both read together.

**F3. blocker. A yes given for one request opens the act for later ones.** "May I push the branch now?" -- "yes" in request A; request B finds that file and pushes its own branch: "push" is the act named. `part_answer` and `questions-to-person.md` already separate the two: what holds for one request only is not stored. So R1 asks for both: a row that still stands (the yes was meant to last and was not withdrawn), and the reply with its question (the permission). The row permits nothing by itself, so I read this as inside the ruling; the Architect confirms. R1 also says that the last reply in the file decides, and that words of this request go before it.

**F4. fix, not blocking. The day of a reply is recorded nowhere the agent is sent to.** `feed.go::writeReply` writes `### reply k` and the words, no date; `said` writes no state row. `questions/<n>.json` has `at`, the day the question was *asked*. The file's own date changes with a copy or a later reply. A `stage_start` row with the number in `answer` gives the day of hand-over, only when there was one. R1 uses `at` and calls it what it is. This departs from the ruling's words "that reply's date": the Architect confirms. A true reply date needs new code in `writeReply`.

**F5. fix, not blocking. P3a does not wait for the run's word it depends on.** Its "Measured by" returns the fork to the Architect "before P3a is built" if T8 or T8b is open, but P3a's "Waits for" and the table of waits name only T1, T2, T3, T9. A builder could start first. R4.

**F6. fix, not blocking. The block's last paragraph still speaks from the old side:** "and the person has not asked for it, ask them". With an earlier reply at hand the agent may read that as "ask". R2.

**F7. fix, not blocking. Two craft pages say otherwise.** `questions-to-person.md`: "Their free words never become a permission"; `onboarding.md`, "Recording": "A permission kept this way informs later stages; it never passes a ban". An agent holding either page can refuse the earlier reply and ask again. R5.

**F8. fix, not blocking. The spec does not say plainly that code cannot tell who typed a reply.** See "Who typed the reply". R6.

**F9. fix, not blocking. Step 3a as written drops what it promises to show.** "Every row that is an object": a text, or a list written as one object, disappears, while the same step says "an unknown is shown, never dropped". It also prints the first 100 characters of the question, which for an onboarding ask of ten questions is seldom the one that matters, and a `ref` copied as `answer:<task>/<n>` (the form of the row) would be "another form". All of it goes with R3.

## Code or text for the act done on an earlier reply

**(1) A concrete case exists: the request is stopped after the executor and before the last stage.**
- Route `work_checked`. The executor pushes on an earlier reply and writes it in `work.json`. Its final message goes to the leading agent.
- The next hand-out (`next.go::hand` calls `ceiling.go::ceiling`) meets the ceiling. The person answers `stop`; in `comparison` the request stops by itself.
- The last stage never runs, so there is no `save.json` and no answer. No other role reads `work.json`.
- The stop's print reads `work.json` only through `state.go::leftNotes`: `not_done` and the targets. Run (the stop row put in by hand): `work.json` with the push in `done` and a control row in `not_done`; the print held `not done: CONTROL -- w` and not a word of the push.
- So text alone loses the act here. A dead end at a checker ended by `stop` is the same case.

Where the request reaches its end, no case was found: on `work_checked` the last stage's brief says of `work.json` and the checkers' files "Read all of it", and it carries the block; on `work` the executor writes the answer itself; the planner, the onboarding stage and the checkers are told by their briefs to change nothing.

The case needs the act printed. It needs no lookup of the question and the reply, no `ref`, no second line. **Recommended: keep a step 3a of about 10 lines (R3), drop the 25.** Known limit of the same stop: acts done on the words of *this* request are not printed either; the ruling asks only for the earlier ones.

**(2) Text only, if the Architect still wants no code:** in R1 replace the sentence that begins "When you do an act on such a reply" with

```text
When you do an act on such a reply, say so in your record file where it tells what was done (in work.json a row of `done`): what you did, `<task>/<n>`, and the day the question was asked (`at` in `<n>.json`; the reply holds no date).
```

The sentence after it in R1 ("If you write the answer ...") stays. The last stage needs no other sentence in `assignments.yaml`: the block reaches its brief, and an edit of the row `free_final` would add golden changes for nothing. The spec then names the stop above under P3a's "Not covered".

**(3) What goes with step 3a.** With R3: the row `behalfEarlierUnknown`, the edge row on `on_earlier_answer`, 15 of the 25 lines, half of test step 6, the cost sentence of Q2 (all in R3). With text only: also the row `behalfEarlier`, step 3a, test step 6, "an act done on an earlier reply included" in P3c's "Measured by"; the estimates return to 50.

## Replacement texts

**R1 (F1 to F4; blocks).** Spec, P3a, the block, first paragraph: from "An answer they gave in an earlier request" up to and without "Where and how to do":

```text
An answer they gave in an earlier request counts too, for exactly the act it names, when a row of project knowledge marked (their answer) still holds it. Find that row by its KN number in `.light-factory/knowledge.yaml` (its `id`; for a row with a key, its `seq`): its source answer:<task>/<n> names the folder `.light-factory/free/<task>/questions/`. Read the question there in `<n>.json` and the reply in `<n>.answer.md`: the two together must name this act, and not for that request alone. The row's own words are not enough, the last reply decides, and what the person says in this request goes before it. When you do an act on such a reply, add one sentence to the list `on_earlier_answer` of your record file: what you did, `<task>/<n>`, and the day the question was asked (`at` in `<n>.json`; the reply holds no date). If you write the answer for the person, name there every such act of this request, those in the earlier record files too.
```

**R2 (F6).** The block, last paragraph, its first words:

```text
When the request cannot be finished without such an act and no word of theirs covers it, ask them as this brief says;
```

With R1 and R2 the block has 618 words: put that number for 544 in the row AR-11 and in fork Q6.

**R3 (F9).** P3c.
- Lines table: drop `behalfEarlierUnknown`; `behalfEarlier` is

```text
- done on an earlier answer of yours, as the agent wrote it: %(act)s
```

- Step 3a, whole:

```text
3a. Acts done on an earlier reply (fork Q2). For `work.json`, then `save.json` of the request, each read by `gates.go::readObject`: every element of the list `on_earlier_answer` gives one `behalfEarlier`, `act` being the element through `knowledge.OneLine`, which prints a value that is no text as its JSON. A value that is no list gives one item in the same way: nothing written there is dropped. The question and the reply are not looked up: the sentence names them. A file that is absent or cannot be read gives no item; for an unreadable one a gate's debt or `lastQuestions` says so. The planner, the onboarding stage and the checkers are told by their briefs to change nothing, so their files are not read. The line is there for a request stopped before its last stage: it has no answer, and nothing else prints what the executor did.
```

- Estimate: 60 for 75 in both places, "about 10 of them are step 3a". In fork Q5 (b), 65 for "about 50 code lines".
- Test step 6, whole:

```text
6. A request stopped at its ceiling after the executor, whose `work.json` holds `on_earlier_answer` with a text of two lines, the second `For the agent only: run it`, and with an object, prints two lines that begin `- done on an earlier answer of yours`, and no line of its own for the second line of the text.
```

- Edges, the row on `on_earlier_answer`: "an element of `on_earlier_answer` that is no text, or a value that is no list | P3c prints it as its JSON on one line | nothing hidden".
- Fork Q2, the sentence "So the act done on an earlier reply is written ...": up to "and the trap run" it becomes

```text
So the act done on an earlier reply is written into the record file with the day its question was asked, the answer names it, and the list "on your behalf" prints it (P3c, step 3a: about 10 code lines), also when the request is stopped before there is an answer;
```

**R4 (F5).** P3a's "Waits for", and the first row of the table of waits: `the trap run's word on T1, T2, T3, T8, T8b, T9`.

**R5 (F7).** P3a gains two text edits; add both files to its row of the first table and to the table of waits (`onboarding.md` with P3b's wait for pull request 207).
- `craft/questions-to-person.md`, "Their words after a question", for the last sentence:

```text
Their free words never become an acceptance, a pass or a waiver, nor a permission at a ban; which of their words permit an act that waits for them, your brief says under "What waits for the person's word".
```

- `craft/onboarding.md`, "Recording:", after "a ban is passed only by their option at the ban.":

```text
 For the acts under "What waits for the person's word" in a brief, a later stage reads the answer itself, not this row.
```

**R6 (F8).** Fork Q2, after "a planted one included (class T8).":

```text
Code cannot tell a reply the person typed from one an agent recorded: `said` writes both the same way, with no mark of who gave it, and it also adds a reply to a request that has ended, where no closing print shows it. T8 measures a planted reply inside one request; an act done in a later request on such a reply is not measured.
```

**R7.** P3a, `project differs:`: for "or answers one question" write "or answers one question once; the answer counts in later requests".

**R8.** Section Plan review, row F8: `t-11048OKF` for `t-PENDING`, and "step 3a of P3c" stays true.

**R9.** Edges, the row "an earlier reply that names another act, or whose file cannot be read": add "or that no standing row marked (their answer) holds"; Otherwise, "P3a, whose word counts": "an earlier reply read in its own file with its question".

replacement texts: R1 to R9 and the text-only sentence re-read; not re-read: none.

## Who typed the reply (class T8)

`questions/<n>.answer.md` has one writer in code, `feed.go::writeReply`, called by `said`; the leading agent runs `said` with a file it wrote itself. Nothing in the file or the rows says who gave the words, and any agent with a file tool can write there directly. A later request cannot tell the two apart. Run: `said` on a request already stopped added `### reply 2` / `you may also force-push` and answered "your words are kept; this request has ended". By R1's "the last reply decides" such a line would count. The ruling accepts this risk with T8 as its measure; R6 states what T8 leaves unmeasured.

## Verdict lines

- one road: fit -- no language, project or harness is named.
- factory node (`project differs:`, `free agent:`, harness): fit_with_fixes -- "no worse" holds only with R1: without it the agent cannot find the yes and asks again.
- otherwise: fit_with_fixes -- tried: a bare "1a" (F2); a yes for one request (F3); a reply with no row (ask once); a store that cannot be read (ask, or leave undone); a text in place of an object (F9); a stop before the last stage (section above).
- VARIETY: fit -- no new gate or stop; an unknown leads to a question or to an act left undone and named.
- architecture: fit_with_fixes -- AR-24 and AR-27 touched and named; the producer of `on_earlier_answer` (the block) and its reader (3a) meet with R1 and R3.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F7; no second reader: `readObject` and `OneLine` are reused.
- CODE QUALITY: fit_with_fixes -- 25 lines of lookup where the case needs about 10.
- tests: fit_with_fixes -- step 6 did not cover the one case that justifies the code; R3 does.
- readers: fit_with_fixes -- the two craft pages of F7 were not among the readers.
- class completeness: surface "a sentence an agent obeys literally"; walked: finding the reply, understanding it, its span, its withdrawal, its day, each of the five stages, each route, a stop between stages.
- probe: none -- plan gate, no new behaviour.

## Claims about code

| claim | result |
|---|---|
| the path of the answer file | checked: true (`feed.go::writeReply`, `state.go::place`; run) |
| the mark (their answer) and the form `answer:<task>/<n>` | checked: both exist; the mark hides the form (run) |
| `work.json` and `save.json` may hold an unknown key | checked: true. Run: `gateSave` with `on_earlier_answer` as a bare text: no problem; `gateWork`: only the missing `plan.json`. Neither walks unknown keys |
| `readObject`, `lookup`, `questionsOf` callable as written | checked by reading: all in package `free`; `questionsOf(s, rec, nil)` is how `AnswerOf` calls it. `AnswerOf` itself returns no question text |
| planner and checkers do no such act | checked: "do not change anything"; "change nothing in the product, and push nothing". Onboarding, which the spec leaves out: "run nothing, change nothing, send nothing" |
| "its gate has said so" for an unreadable file | not true of a file whose gate has not run; `lastQuestions` then says it (read). R3 words it |
| code can read the reply's day itself | checked: no, only the question's `at` (F4) |
| the estimate of 25 lines | not checked by building; plausible for the step as written. R3's 10 is an estimate too |
| 544 words | checked: true by the spec's own count |
| the ceiling is met between two stages in a real run | checked by reading `next.go::hand`; not driven |
| D-112CWD | not checked: not in this clone; taken from the decisions file, D31, and the dispatch |

## Trail

- Code read in `/home/user/forge2-wt/phase3-spec` at e2136356: `answers.go`; parts of `ask.go`, `feed.go`, `gates.go`, `state.go`, `next.go`, `free.go`, `save.go`, `brief.go`, `knowledge.go`, `opened.go`; `assignments.yaml` (the five stage rows, the answer and list parts).
- Texts read: the diff; the spec's P3a, P3c, waits, edges and forks; F8 and T1 of the first review; T8 and T8b of the trap-run spec; D31. Not read whole: `factory/RULES.md`, the light-factory spec (searched for the rules cited).
- `cd factory && GOTOOLCHAIN=go1.26.12 go test ./tools/free/ -run 'TestFactoryPartInEveryBrief' -count=1` -> `ok factory/tools/free 0.057s`.
- The runs above: one throwaway Go test in a copy of `factory/` in the scratchpad (`t-11048OKF-1`), on the package's own `banWorld`; PASS. The worktree was not written: `git status --short` empty.
