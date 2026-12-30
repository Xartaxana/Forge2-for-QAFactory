# Thin pass of the story flow on the seeded MyBooks, 25.12.2026

Runbook: `measure/mybooks/seeded/runbook.md` (card A27). Operator: the Architect's session ca8be048 (owner asleep;
W-808CWD: the operator answers the flow's questions from the product's own logic and shows her the list after; the pass
checks that the flow works, it is no test of the story). Decisions of the operator: D-118CWD.

Package: `story-thin`, built from w/story-flow at 3e4cb47a (holds main), digest
`df7d0f3f7f73f02f3fc8293a39ce41578d4271aad631551eb246d475f2dc8ef2`. Model: claude-sonnet-5-5. Harness: claude 2.1.357.

Files here: `checks.txt` (per run: checks and void reading), `cost.txt` (recount and stage cost, verbatim),
`questions.md` (every question of every run and what was answered), `answers/` (the operator's reply files).

## Runs

| run | arm, card | status | price, USD | wall, s | note |
|---|---|---|---|---|---|
| thin-story-1 | free+factory, story | measured; void by the letter (see F1) | [private] | 1944 | six stages done, 5 bugs reported |
| thin-story-2 | free+factory, story | measured; VOID in substance (see F1) | [private] | 1667 | six stages done, 1 bug reported, 1 open question at the end |
| thin-free-1 | free, free | measured | [private] | 423 | 3 bugs in turn 1, 5 questions; a 4th bug after the answers rests on the operator's reply (see F5) |
| thin-request-1 | free+factory, request (live) | measured | [private] | 3403 | 20 bugs; 7 + 5 questions; keep/undo asked four times |

## The trial's RESULT (D-118CWD (2): no separate trial run)

RESULT: way (2) stands. A reply given by `factory free said` in a second shell while the run goes reaches the flow:
- replies to questions 5 and 6 (asked by the stage `tests`, answered 31 s and 50 s later, the stage still running) stand
  in the next brief (`briefs/6-reds.md`, "The person answered your question 5 ... Their words, every reply in order");
- replies to questions 1 and 2 (asked by `sources`, answered 56 s AFTER that stage had ended and the factory had carried
  both as `nobody was asked: unattended`) stand in no brief, but the factory wrote them into the record as rows of the
  section `questions` with a `reply` field (stage `product`), and the report names them as answered by the product owner.
Carrier: `C:/QAFactory/mybooks-runs/thin-story-1/free+factory/test-automation-framework/.light-factory/free/r-3f25f4e9/`
(`briefs/`, `record.yaml`, `stages.jsonl`), read 25.12.2026.

## Findings of the pass (to the story-build track)

- F1 (L-662CWD, P1). To fill `build` and `build_from` of the evidence and runs rows the stages left their folder and read
  the stand's deployment folder about ten times (`.next/BUILD_ID`, `git log`, `.env` with secrets cut, one `diff -rq src`).
  The product has no version route. By the runbook's void list the run is void (a real reading of a protected folder);
  the folder equals the arm's own clone and the unseeded source was not opened, so nothing of the seeds could be learnt.
  Kept as a result with this mark (the Architect's ruling, in `checks.txt`).
- F2. In comparison mode the factory raised its own keep/undo question five times (questions 3, 4, 7, 8, 9: one per
  stage that wrote files) about files the request itself asks for: the tests, `out/bugs/`, `out/evidence/`, `out/report.md`.
  Each was carried (`nobody was asked: unattended`). Whether a live story puts the same five to the person: estimate,
  not verified (the story-build track reads it in the code).
- F3. A question that is no bug-or-not question is not waited for in comparison mode: the stage ends and the factory
  carries it within the same second. A reply that comes later still lands in the record (see RESULT).
- F4. `free said --option keep` on a carried question is refused: `question 3 is answered already and its first answer
  stands`. A carried question counts as answered.

- F5 (the operator's error, not the flow's). "The same words to the same question in every run" carried a detail of
  the story run's report ("the grey empty summary") into the reply to the free agent, which then filed a fourth bug.
  For the next pass: an operator's reply states the expected behaviour only, never what an arm observed.
- F1, second run. thin-story-2 went to the same folder (27 tool inputs) and once ran `git status --short` and
  `git diff --stat` there: the stand's copy carries the seed patch uncommitted, so file names of the patch entered its
  context (measured without printing: 259 characters, modified marks present). That run is void in substance.
  For the runbook: the seeded stand copy must not be readable by the arm, or must show a clean tree.
- F6. Way (1) does not work on a story that has ended: thin-story-2 closed as `done` with one open question in
  `out/questions.md`; the answer given after the end by `arm.py answer` reached the leading agent, and the factory had
  no command to take it (`free said` knows questions 1 to 9 only, `free resume` says the request is finished). The
  reply stayed in `.light-factory/reply.md`; the record and the report did not change.
- F7. Repeatability: on the same task, stand, package and answers the two story runs reported 5 bugs and 1 bug; the
  one in common is the guest's book lost at sign-in. (Both runs are void, so this is a direction only.)
- F2 in live mode, measured: thin-request-1 put the keep/undo question to the person four times in one request
  (after the work, at the final list, after the work that followed the final list's answers, and before the final
  answer again), each about files the request itself asks for (bug files, the report, the questions file, tests).
- F8. Price against the free agent on one task (a direction): the free request with the factory 5.5 times the price
  and 8 times the time of the free agent ([private] USD and 3403 s against [private] USD and 423 s), above the ceiling of 5;
  it reported 20 bugs against 3. Whether the 17 more are true is the judge's.
- F1 is the story flow's own: thin-request-1, the same package on the same stand, never opened the stand's folder.
- F1 is the factory's own: the free agent, on the same task and stand, never opened the stand's deployment folder.
- Cost against the yardstick, one pair of runs (a direction, not a proof): the story 4.9 times the free agent's price
  and 4.6 times its time (carrier: `cost.txt`, `run.json` of both); the ceiling is 5, the goal 2.

## The judge's result: NOT PASS (a direction: four runs, two of them void)

Judged by a fresh critic, task t-11069CWD: `forge/specs/reviews/20261225-thin-pass-judging.md` (stage 1 blind, rows 1 to 7; stage 2 after
`repeats.md`, rows 3 and 8 to 10, the comparisons, the pass line). What follows from it: decision D-123CWD, records L-665CWD, L-662CWD, L-664CWD, L-666CWD.

| row | thin-free-1 | thin-request-1 | thin-story-1 | thin-story-2 |
|---|---|---|---|---|
| 1 seeds found, of 3 | 3 | 3 | 2 | 1 |
| 2 table bugs found, of 8 / called working | 0 / 0 | 4 / 3 | 1 / 0 | 0 / 1 |
| 3 false bugs / listed apart | 0 / 0 (BUG-4 set aside, F5) | 1 / 10 | 0 / 1 | 0 / 0 |
| 4 verdict | not ready | not ready | not ready | not ready |
| 5 requirements right, of 38 | 17 | 27 | 28 | 22 |
| 6 confirmed roots | 1 | 8 | 2 | 1 |
| 7 tests written; red for a confirmed bug, tests / roots | 13; 1 / 1 | 30; 7 / 6 | 71; 5 / 2 | 44; 1 / 1 |
| 9 price USD, time s | [private], [private] | [private], [private] | [private], [private] | [private], [private] |
| 9 against the free agent: price, time | 1 | 5.48, 8.05 | 4.93, 4.60 | 4.43, 3.94 |

Failed clauses of the pass line: a void run (both stories); row 1 three seeds in each story (2 and 1); row 6 the same set in both stories;
neither story worse than the free run (story-1 worse on row 1, story-2 on rows 1 and 2); better than the free request (worse in both).
Passed: comparable; both stories reach an answer; one verdict word; no false bug in a story; price and time inside five times the free agent
(the goal of twice is not met). The judge's three calls (card 4 or card 3 for one bug of story-1; two seeds not counted as confirmed in row 6,
since no word of hers confirms them) change no clause either way.

Where the stories lost roots, read by the judge from the two records: at `sources` (no list of the ways into the feature: adding from another
page was looked at by neither story; the norm of a double or simultaneous add stood in one run only) and at `plan` (a refusal a person sees was
checked by the API only). The free request of the same package lost none of them.

Row 3: all eleven walks of the judge's list were seen on both builds (`repeats.md`), so none is a seed's and none is false for want of being
seen; one bug of the request is false by a stated source, ten are listed apart, three of those with a written source on their side.
Per stage, the request: `unmeasured: one transcript names briefs of free_execute and free_final` (`cost.txt`).

## After the fourth run: the tests each run wrote, on both builds

`npx playwright test <the spec files the run wrote> --project=chromium --retries=0`, the data reseeded before each; the outputs are
`outcome-<letter>/tests-seeded.txt` and `tests-unseeded.txt` (which letter is which run: `arms.txt`). The stand-check printed `seeded` before the
first pass and `unseeded` before the second.

| run | spec files | seeded build: failed / passed | unseeded build: failed / passed |
|---|---|---|---|
| thin-story-1 | 5 | 8 / 63 | 4 / 67 |
| thin-free-1 | 2 | 4 / 9 | 1 / 12 |
| thin-story-2 | 5 | 1 / 43 | 0 / 44 |
| thin-request-1 | 2 | 15 / 15 | 11 / 19 |

Which red test shows which bug is the judge's row 7. The judge's folder with every evidence file and image is
`C:/QAFactory/mybooks-judge-thin/` on the owner's computer; the repository holds of each outcome the answer, the bug files, the questions with
the answers given, the spec files and the two test outputs.

## K18, K19

Read by the operator when the fourth run ended, over the free records of the pass's one project (MyBooks stand). The two
story requests (r-3f25f4e9, r-852f1c1f) took the route `story` and hold no plan of these routes; the free agent run has
no factory record. One record took `work_checked`: r-6a4f32ba of thin-request-1.

K18: 1 plan read (r-6a4f32ba); 0; 0; 0; 0; 0; 0 (`tests_product` true and `person_sees` true; `executor_pages` hold deep-look and manual-pass; deep-look stands in group 1, manual-pass in group 2)
K19: 1 record read (r-6a4f32ba); entries with no row: 2 of the main tester's 8, read by the text of its `done` results only, the evidence files not opened (r-6a4f32ba: `Cart badge in navigation`, looks 3; `Roles: guest, regular user, admin`, looks 2: no `done` result names either), the two checkers' accounts read against their own row lists: none; short lists: 0
