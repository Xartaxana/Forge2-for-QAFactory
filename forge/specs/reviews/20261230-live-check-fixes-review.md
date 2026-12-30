# Review of the live check's fixes, f327d8af2 against origin/main, and talk.py of c0d648d47 (t-11689CWD)

live check's fixes (f327d8af2): blocker -- after a late word that goes against an older requirement the record and the report hold both as true (F1); the added requirements can be counted twice (F2). Both are mended by words, no code. failure_class: capability
bug's one number (L-747CWD, in the same diff): fit_with_fixes -- the report's author, who now writes bugs more often, is not told (F8)
talk.py and test_talk.py (c0d648d47): fit -- all ticks of the real run match the new condition, nothing else does

Each fence below is a fragment inside one long line, not an applicable hunk: `-` is text that stands once in the file at f327d8af2, `+` takes its place. All 16 were applied together in a scratch copy; what was run on it is in the trail.

## Findings

**F1. A late requirement that goes against an older one leaves both standing. Blocks.** `assignments.yaml`, story_report step 1. Input: the live run's record, and the word "the counter must count sold-out books too, not as rule 3 says". The author may not touch the old row (the refusal: `REQ-42 is a row of story_test; story_report only adds here`). After his own rows `--chain` prints "the number of books found equals the number of listed books with copies ... holds, 1 of 1" and "The counter counts sold-out books too ... holds, 1 of 1", and counts both. Step 3 binds the report to that print's words and counts, so the report calls a withdrawn requirement held, or calls the story not ready by a bug the person has just withdrawn. The text also says "adds" only, so a changed requirement has no order at all.
R1, `factory/data/assignments.yaml`:
```diff
-A requirement the person adds when the testing is over (in a reply above no row holds yet, or in words that reach you at work) is yours,
+A requirement the person adds or changes when the testing is over (said in a reply above or in words that reach you at work, and in no `requirements` row yet) is yours,
```
R3, `factory/data/assignments.yaml`:
```diff
-What one look cannot settle is `not run` with why. The report counts it beside the number this brief's end gives, and says that it came after the testing, that you alone looked, and that no test holds it;
+What one look cannot settle is `not run` with why. An older requirement that yours goes against keeps its row, which you may not end: say in the report, and under the print of step 2, that the person's later word took its place, though that print still counts it; neither it nor a bug that rests on it alone weighs in the verdict. The report counts yours among the requirements added after the first list, once, also where this brief's end does not name it yet, and says that it came after the testing, that you alone looked, and that no test holds it;
```
R1 mends F3 too, R3 mends F2 too.

**F2. The author's own row is counted twice. Blocks.** Step 1: "counts it beside the number this brief's end gives". That number is made anew with each brief (`back.go`, `addedLine`: every live requirement). Tried: after the author's two rows a second word brought a second brief, whose end says `7 of 44 (REQ-38 ... REQ-43, REQ-45)`: both are in it, and "beside" makes 9. The report made again after the closing list meets the same. Step 3 says at the same time "you count no other", against step 1. R3 and:
R5, `factory/data/assignments.yaml`:
```diff
-are given at the end of this brief, and you count no other.
+are given at the end of this brief, and you count no other but your own of step 1.
```

**F3. "In a reply above no row holds yet" lets a word fall.** Fix before merge. A word said during the critic's last reading, with no return left, becomes a `findings` row of the critic's: a row holds it, so the author passes it over, and no requirement and no look follow. This is loss 2 by another door. R1 asks for a `requirements` row.

**F4. The closing list offers a full test, and the tester's brief for that reply has no order for it.** Fix before merge. `part_answer_list` of `story_test` says "The testing is done; do not do it again" and "do only what each answer changes"; it knows a requirement whose words change, not one added or one to be tested in full. The second report's part (`part_final_again`) says of what the tester missed "named as not taken in", against the new step 1.
R8, `factory/data/assignments.yaml`:
```diff
-with the tests that use a shared part you changed, not the whole set. A test added,
+with the tests that use a shared part you changed, not the whole set. A requirement they add, or want tested in full after the report's author alone looked at it, gets what every requirement here has: its checks, its tests by the page on automation, its cases, runs and results; revise the author's rows, do not write them twice. A test added,
```
R7, `factory/data/assignments.yaml`:
```diff
-One missing there is named in the report as not taken in. Open the evidence
+One missing there is named in the report as not taken in; a requirement among them you take by step 1. Open the evidence
```

**F5. Loss 1 can come back by three words.** Fix before merge.
- The second reader is asked for a place with no check "though nobody told the plan to skip it": the ticket did tell it. In the live run CHK-3 was a `not_checked` with that very reason, and such a row is a row of `checks`, so "has no check" passes it.
- The planner: SRC-1 of the live run reads "left out: ... the admin's pages (the ticket puts them out of scope)". It is shown at the first stop, and a `go_on` there reads as the person's word.
- "or a try that failed": the planner tests nothing (his step 1), so no try is his. The tester has `not run` for it. It can go.
R9, `factory/data/assignments.yaml`:
```diff
-also where a source puts them out of scope: the change reached them, so only the person's word, or a try that failed, leaves one `not_checked`.
+also where a source, or a `left out:` agreed to at a stop, puts them out of scope: the change reached them, so only the person's word on those very places leaves one `not_checked`. Many alike are one requirement and one check, which names one place of each kind to open and how many it stands for.
```
R10, `factory/data/assignments.yaml`:
```diff
-or a place that uses a reworked piece and has no check though nobody told the plan to skip it?
+or a place that uses a reworked piece and has no check, or only a `not_checked`, without the person's word on that place?
```

**F6. A piece a hundred places use has no bound.** Fix before merge. Step 3 now asks a check for each place and takes away the `not_checked` that step 5 gave; one check may name many places (step 5), but the critic then asks for each place it names. Only the tester's question on what comes first is left, and with nobody asked not even that. R9's last sentence bounds it and keeps the number seen.

**F7. "A verdict is given first" is printed for every request.** Fix before merge. `part_done_led` ends an onboarding and a request that only writes tests as well (`next.go`, `ask.go::askText`), where no verdict exists; the sentence reads as an order to give one.
R11, `factory/data/assignments.yaml`:
```diff
-A verdict is given first and in its own word, the one the finished answer holds; advice of yours that differs comes after it, named as yours, with why.
+When the finished answer holds a verdict, give it first, in its word; advice of yours that differs comes after it, named as yours, with why.
```

**F8. The report's author may still number a bug file himself.** Fix before merge. The rule stands in the tester's last part alone. The third file of the live run, BUG-03, was made during the report.
R6, `factory/data/assignments.yaml`:
```diff
-write its file by %(task)s/pages/bug.md, add its row to bugs,
+write its file by %(task)s/pages/bug.md, with no number of your own, add its row to bugs,
```

**F9. A harness that runs in the background but does not wake its chat.** Fix before merge. The chat ends its turn, the step ends, nobody runs `next` until the person writes.
R12, `factory/START.md`:
```diff
-(in the background, where your harness can);
+(in the background, where your harness can and tells you when it ends);
```

**F10. Loss 1 in the free request is left.** Fix before merge, in this round. The judge says "yes, and sooner"; the report says the free request "gains 3 and 5", and the commit's `axes:` calls it covered. By reading: no brief of `free_plan` or `free_execute` speaks of the users of a changed piece. The page both roads read for this is the place, and no brief grows:
R15, `factory/craft/impact-analysis.md`:
```diff
-because the ticket's text does not show who else uses it.
+because the ticket's text does not show who else uses it. A ticket that puts such a place out of scope does not know that the change reached it: look there all the same, unless the person says to skip it.
```

**F11. What can go, and one clause worth its tokens.** Fix before merge.
- `links` at the report step: the gate asks none of a check by hand (`story_gate.go`, `askLinks`), and `--chain` without it prints "by hand; <file>". Tried. The form of the seven sections adds 3,511 characters to every story's report brief, 333 of them for `links`.
- The brief's general line "A section you have nothing for gets one row with `none`" now covers the new sections in each story with no late word. The live author wrote no such rows for `reds`, so it is a cost, not a loss.
R2, `factory/data/assignments.yaml`:
```diff
-then its `evidence`, its `cases` and `links` rows with `why`, and its `results` row;
+then its `evidence`, its `cases` row with `why`, and its `results` row;
```
R13, `factory/data/record-schema.yaml`:
```diff
-"links": {"prefix": "LNK", "steps": ["story_test", "story_report"], "add_only": ["story_report"],
+"links": {"prefix": "LNK", "steps": ["story_test"],
```
R14, `factory/tools/record/record_test.go`:
```diff
-		row("links", f{"expected": chk + ".1", "why": "after the testing"}), row("cases",
+		row("cases",
```
R4, `factory/data/assignments.yaml`:
```diff
-for the reply to that list goes to the tester.\n2. Write the two results
+for the reply to that list goes to the tester. With no such requirement these sections get no row from you, not even a `none`.\n2. Write the two results
```

**F12. The page.** Fix before merge, with F1.
R16, `factory/docs/story.md`:
```diff
-A requirement you add while the report is written gets one look by the report's author; the list
+A requirement you add while the report is written gets one look by the report's author, and one that goes against an older requirement is said to stand in its place; the list
```

**F13. Hand-back.** Fix before merge: neither the report nor the commit names the AR-n invariants touched, and there is no `otherwise:` answer. One line each in the report.

## Edges

| Edge | Holds | Shown by |
|---|---|---|
| a word on the report's form alone | yes | the text speaks of "a requirement the person adds" only; no order fits a wish on form |
| already proved by the record | yes | "when no row shows it already"; the result may name older evidence |
| changes or contradicts an earlier one | no | F1 |
| no product to reach | yes | tried: `not run` with why gives "not proven, 0 of 1 ...: the stand did not come up"; no evidence row was asked |
| comparison, night | yes | nobody speaks, so the order has no input; an offer in `questions_open` is carried (`ask.go`, `carry`) |
| the closing list adds a requirement | in part | `takerOf` sends it to the tester; his brief lacks the order (F4); not taken twice, for his row then stands |
| the record's own checks | yes | tried: `--open` "nothing is open", `--trace` `REQ-43 CHK-21.1 manual failed RES-16 LNK-27 - BUG-3`, `--chain` broken with its evidence; the same with no link |
| no late requirement, no none-rows | in part | F11 |
| the count with the author's own row | no | F2 |
| out of scope by the ticket, stops lifted | in part | the planner's order holds; the second reader's words and a `left out:` open it again (F5) |
| a hundred places | no | F6 |
| no background run; a headless run | yes | "when the person can write to you meanwhile" leaves such a run as it was; a harness that does not wake its chat: F9 |
| next step only when the subagent has ended | yes | the sentence stands right before the new one, unchanged |
| no verdict in the request | no | F7 |
| the project numbers its bugs | yes | "a number the project's practice or its tracker gives stays" |
| slots | yes | the scratch run made a report brief with no slot left out; `./tools/rows` ok |
| the brief's length | yes | the second report brief of that run is 38,820 bytes, the live run's 34,233; the plan's was 86,670 and the tester's 113,154 |

## Seam and class notes

- fit to the spec (Q1): the losses are the spec; 3 and 5 mended but for F9 and F7, 1 and 2 in part.
- silent points (Q2): `add_only` for all seven sections is the safe way.
- seams (Q3): additive; the tester may revise the author's rows (`edit.go`, `own`), so the full test has its road in the code.
- class completeness (Q4): walked: the word's moment (last reading, report, closing list), who may write, the way of running, the free request beside the story; left open: F3, F4, F10. Losses 2 to 5 in the free request: its last step may go to the product for "something you add yourself"; 3 and 5 are one text for both; 4 is rightly dropped.
- tests (Q5): `TestReportOnlyAdds` gained one row block in a world already built; it kills the mutant; `tests` stays closed to the step. No duplicate found.
- DUPLICATION AND CONSISTENCY (Q6): `story.md` says the author's one look twice (table and stops); it may stay. Else none found: grep of `story_report`, "report step", "report's author" over `factory/docs`, `factory/craft`, `forge/FACTORY.md`; hits only in the two docs pages.
- CODE QUALITY (Q7): none found: no code but the test; talk.py is one condition.
- hygiene (Q8): LF kept, `diff --check` clean. Ratchets (Q9): no row in the diff.
- architecture (Q10): schema and its readers (gate, trace, chain, count) walked with the live record; F2 is the reader not walked. VARIETY: nothing blocks or stops on an unknown value.
- roles and code (Q11): judgement stays with the author, code judges form. Fit.
- one road (Q12): fit after F10; no language or project name enters; the `default:` rows printed by `universality.py` are older than this diff.
- factory node: `project differs:` and `free agent:` answered and true; harness answer true after F9.
- otherwise: tried: a word that changes and does not add (F1); a harness that cannot wake its chat (F9); a request with no verdict (F7); a bug number from the project's practice (kept).
- hosts data and the prints of `free next`: no word on how to start a subagent; `START.md` alone is enough.
- `similar:` and `friction:` checked: `reds` and `bugs` did hold the form.

## Spot-checks

- talk.py: `stamped-1.txt` has 27,489 ticks among 27,927 lines, `stamped-2.txt` 1,631 of 1,930; a `ui_invalidate` line the condition misses: 0 in all three files. After 23:45:06 only ticks came, until 05:38:43. The longest silence without ticks while a background subagent worked is 154 s, against a CAP of 1,800 s: the new `START.md` words do not make the tool cut a run. A line that only quotes the word has escaped quotes and does not match.
- Claude Code's own page on subagents (read today): a background subagent's permission prompts come up in the main session and its end arrives as a notification. So the background costs no step there. For other harnesses: not measured.
- probe: `mutate_once.py`, `factory/tools/record/edit.go`, the add-only refusal kept for `bugs` alone, `--test TestReportOnlyAdds`: control PASS, `outcome: killed` at `record_test.go:351`. A first try on the schema file: `outcome: invalid` (the tool takes .go and .py only). talk.py was not probed: the main checkout is not clean; the test's exit code 3 against 0 was read.

replacement texts: R1 to R16 re-read in place; not re-read: none. Traced on one input of each kind: an added, a changed and an unreachable late requirement, and a story with none.

## Trail

- Read whole: the judging, both reports, `START.md`, `story.md`, `record-schema.yaml`, `trace.go`, `edit.go`, `story_gate.go`, talk.py; from `assignments.yaml` the briefs of the plan, the second reader, the tester, the critic, the report, `free_plan`, `free_execute`, `free_final` and their list, midwork and count parts. In part: `ask.go`, `back.go`, `RULES.md`, `manual-pass.md`, `impact-analysis.md`.
- Scratch: a copy of the live run's project (its `stages.jsonl` cut to the first 24 rows, so that the report is at work) with the package of f327d8af2; `record add`, `revise`, `--open`, `--trace`, `--chain`, `free said`, `free next`.
- In the worktree: `go test ./tools/record ./tools/rows` ok, ok. Main checkout: `pytest measure/tests/test_talk.py`, 3 passed.
- With R1 to R16, scratch copy: `ok factory/tools/record 3.975s`, `ok factory/tools/rows 1.729s`, `ok factory/tools/free 43.653s` (`-run 'Story|Report|Answer|List|Midwork|Said'`).
- Not done: the whole test set, a story run, CI and its ratchets (R15 and R16 may meet a page-size row there).
