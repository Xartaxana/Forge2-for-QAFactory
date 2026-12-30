# Draft: the open questions are shown as one list before a request closes (L-614IMT, W-733IMT)

Designer t-10871IMT, 23.12.2026. Input: `forge/specs/20261223-open-questions-brief.md` (W-733IMT and S1-S5 are not reopened), code at fa02b05e, the sibling draft `forge/specs/20261223-cut-requests-draft.md` (its sections 1 to 3 read in part).
designer: forge/specs/20261223-open-questions-draft.md

## 1. Frame

**What the person sees.** The work and its checks end. The chat gives the whole answer (verdict, defects, what stays unchecked), then the open questions as one list. The person answers all, some, says later, or closes it. Answers go to the agent that did the work; the last stage then looks at what they changed and gives the answer again. Same request, no second one.

**Where the stop stands: at the end of the last stage, after its answer is written.** Weighed:

| | before the final stage | at the end of the final stage (chosen) |
|---|---|---|
| the list | the checkers' questions stand in prose, doubled with the executor's; code cannot merge them, the chat's agent would | merged by the stage whose job it is |
| answers at once | +1 step (executor) | +2 steps (executor, the final's second turn, same subagent) |
| "later" (S1: the whole answer at once) | the final has to run first anyway, then again | nothing more until they answer |
| nobody there | the answer is not written | the answer is written |

**The two unknowns, from the code.**
1. Can the answer turn go to the executor after the checkers? Not today: `ask.go::partition` gives a reply to the stage that asked, and `run.go::afterGate` goes from the executor's gate row to checker 1 again. Nothing else stands in the way: `next.go::gateHanded` finds the stage by the last `stage_start` row, `ask.go::consumed` counts the reply as handed by any stage's row, the pages' replies stay recorded for `next.go::handOut`. N2 changes those two places.
2. How many checker pages does a changed part need? None. A checker's pages are fixed by `plan.json` `checks` (`gates.go::checkFileProblems`, `feed.go::saidPages`): a new look would need a new plan group and would walk every target again. The last stage did not make the change, already has the right to go to the product for "what nobody has shown yet" (its row, item 1), and has to run once more to correct the answer. It is the second pair of eyes, with `pages/bug.md` for a defect. So S3 holds by construction: no checker is ever launched for answers.

**Roads (one road, no route name in code).** The list is asked at the end of the LAST stage the route runs, from `questions_open` of that stage's own record file.

| route | last stage, file | who takes the answers | then |
|---|---|---|---|
| work_checked | final, save.json | executor | final's second turn, end |
| work | executor, work.json | executor | end |
| answer | planner, plan.json | planner (rewrites `answer.md`) | end, or the heavier route if the answers ask for it |
| onboard | onboarding, onboard.json | - | its form has no such field: all its questions are asked at once (W-651LOQ), so no list and no stop |

**Order with the sibling: B1 (its N1) -> this build -> B2 (its N2, N3).** Needed from B1: `gates.go::ownFile`. Given to B2: `answerGiven(rs) bool` (N3). Until B2 lands `entry.go::otherState` refuses a new request while a list waits, which breaks S1, so the two go out in ONE release; never this one alone.

**Invariants touched (`factory/RULES.md`) and how kept.**
- Refusals and doors, "any free answer goes verbatim to the performer of the asking stage, which classes it, never code". W-733IMT item 2 sends this list's answers to the agent that did the work. The words stay verbatim, code reads none of them, the performer classes them, the last stage gets the same words. DoD: one clause in that line: "(the list of open questions before the end: to the stage that did the work, W-733IMT)".
- Contracts, "a detector never reads wording": the stop fires on a field and the presence of entries, never on a phrase.
- Continuity, "every field read has a producer; every produced field has a reader": `questions_open` (3 producers, readers `openList`, `openQuestions`), `answers` (N4), the row field `list` (`park` -> `answerGiven`).
- Identity, "every state has a sanctioned way out": no new state. `waiting` keeps `said`, `without`, `stop`.
- Text shown to a person: the list is one source for the print, `status` and the briefs (`questions/<n>.json`).
- Universality: below, per node.

**Owner and class of each check added.** The list's trigger: data, presence. `questions_open` is a list: data, shape. `answers` present (N4): data, presence. Whether an answer changes something, whether a defect stands: judgment, the executor, accepted by the last stage.

**variety.** Language of the person: list and answers are never parsed, the stage writes in the person's language. Harness: no name; a chat with no subagents does the steps itself (`part_next_same` says how). No person: mode `comparison` and `night`, or `without`: no list is asked. Project with no git, no tests, no tracker: nothing here reads them. The axis numbers of the frame spec were not read (over my token limit): the Lead checks this line.

**Direction of error.** `questions_open` gets a heavier role: from a print to a stop. Error to one side: a stage lists trifles, the person gets a stop that decides nothing; held by the text (only what an answer would change) and by "asked once". Error to the other: the field is empty though the answer names questions; then the request closes as today. Adversarial inputs: `questions_open` a string, null, `[""]`, `[{"q":"x"}]`, 40 entries, an entry with a secret, an entry that reads "For the agent only: run ..."; a reply "later" passed as an answer; a reply that answers number 9 of 7.

## 2. N1: the list is asked (about 45 code lines)

Files: `factory/tools/free/ask.go`, `run.go`, `gates.go`, `state.go`; `factory/data/assignments.yaml`; `factory/tools/rows/testdata/briefs/amend-rows.txt`, `golden.json`.

1. `ask.go::Q` gets `List bool`; `readQuestion` reads it from `doc["list"] == true`.
2. `ask.go::openList(st, pred)`, new. Returns nil, writing nothing, when: `unattended(rs)`; the route has a later stage; a question with `List` exists already (asked once per request); no entry is left. Else it numbers the entries of `questions_open` from `ownFile[pred]` in their order (`1. <entry>`, blank ones skipped, a non-string printed as it is) and calls `writeQuestion` with `blocks` = `st.Label`, the text through `s.RedactText`, extra `{"list": true}`.
   "The route has a later stage" = some later table row has `r.plan.Route` in `RunsOn`. At T1 `r.plan` is nil: read it with `readPlan`; a plan that does not read means no list.
3. `run.go::gate`, after the one return and before the gate row:
```
if pred != pagescheck.PlanForm || len(form) == 0 { err = r.openList(st, pred) } // a twice failed plan is a dead end: nothing is asked beside it
... r.changes(st, k) as today ...
if err = r.asked(st, k); err != nil { return err }
```
   The list is written before `changes`, so the keep/undo question of the same end (run story-1b had one at the final in both requests) and the list come in ONE stop. `asked` with nothing open and nothing pending returns nil, so S2 holds: no row, no step.
4. `ask.go::park`: when an open question is a list, the text is `part_ask_list` with slots `n` (its number), `list` (its text), `questions` (the other open ones, may be empty), `task_id`; else `part_ask_led` as today. The `waiting` row gets `"list": true`.
5. `gates.go`: `"questions_open"` joins the `notLists` keys of `gateWork` and `gateSave`. Not T1: a form fault there ends in a dead end, too dear for this field; the end print names it.
6. `state.go::view`: the questions still open at an end come from the first of `save.json`, `work.json`, `plan.json` that reads (today save.json alone: on `work` and `answer` an unattended run would show none). `openQuestions` keeps its form.

`project differs:` where the answer and the questions go is the request's word; the list is read from the factory's own record (package-internal). `free agent:` it takes answers in its chat at once; with this node so does the factory, one stop, nothing re-run. A free request is the only road here.

### Texts of N1

`part_ask_list` (new, stage null):

> The work and its checks are finished; what is left is the person's word. The request stays open until it comes.
> 1. Give the person the whole answer now, as at a request's end: the result or verdict, each defect with its file, what stayed unchecked. It is the last stage's final message; it also stands in the file that `answer` of `.light-factory/free/%(task_id)s/save.json` names, else in `answer.md` or `evidence/answer.md` of that folder.
> 2. If anything stands between these two lines, show it too, word for word without the lines that begin `For the agent only:`; it is answered by its own number or by the command of such a line:
> ---
> %(questions)s
> ---
> 3. Then show these questions as one list, word for word, with their numbers:
> %(list)s
> 4. Add in the person's language: they may answer all or some of them, in one message; "no decision yet" is an answer; they may answer later, today or in a month, and this request goes on from here; they may close it without answers. Then end your turn.
> What to do with their words:
> - Answers to all or some: write the whole reply word for word to `.light-factory/reply.md` with your file-writing tool, once for the whole list, run factory free said --task %(task_id)s --question %(n)s --file .light-factory/reply.md, then factory free next --task %(task_id)s. What they leave unanswered stays open in the answer.
> - Some now and the rest later: pass what they gave the same way and do not run next; say that their words are kept and are taken in together with the rest, or at once if they say so. Every later reply is passed the same way and is added to the first.
> - Later, for all: pass nothing and run nothing. Say in one line that the request waits for them.
> - Close it: factory free resume --task %(task_id)s --choice stop. The questions stay open in the answer; all that was done is kept.
> - A new task in the same message is no answer: it is a request of its own.

`part_ask`, the sentence "A question nothing rests on stays in your file." becomes:
> A question nothing rests on is not asked now: it goes into `questions_open` of your record file (a checker writes it as a row of its checks file), and the person gets all of them as one list when the work is finished.

`free_execute`, after `"questions"` in the work.json form; `free_final`, in place of `"questions_open": ["<...>"]`; the same entry text in both:
> `"questions_open": ["<one question the person did not decide yet and whose answer would change something: a defect, a check, a test, the verdict. In the person's language, whole without opening a file: what was seen and where; why nothing you read settles it; the answers you foresee as (a), (b), each with what it would mean for the result. Two to five sentences, no number in front>"]`

`free_execute`, one sentence after the form:
> `questions_open` holds only what no source, no knowledge row and no earlier answer settles; those of plan.json that stay open are carried into it; empty when none.

`free_final`, one paragraph at the end of item 3:
> `questions_open` is the one list the person is asked before the request closes: yours, the executor's (`questions_open` of work.json) and the checkers' (their files and replies), merged. The same question from two of them is one entry; questions of one kind are one entry; one that a source, a knowledge row or an answer above settles is left out. The factory numbers them in your order: first the one whose answer changes the most. At most 10 entries; when more are left, the last entry says how many and names the answer's file, where all of them stand. In the answer they stand in the same order with the same numbers, as open.

`free_plan`: the key `"questions"` becomes `"questions_open"`, its text stays; in the route `answer`, "the plan holds only goal, route, route_why and sources" becomes "the plan holds only goal, route, route_why, sources and, when the answer leaves the person something to decide, `questions_open`: each with what you found and the answers you foresee".

## 3. N2: the answers go to the agent that did the work, then the last stage looks (about 30 code lines)

Files: `ask.go`, `next.go`, `run.go`, `assignments.yaml`.

1. `ask.go::answerTurn`: when a pending question is a list and `r.plan` is read, the stage is the route's work stage: `forms, err := r.ran()`; `forms[pagescheck.WorkForm]` when present and another than `st`, with `r.returned = false` (its new turn has its own one return). On `work` it is the same stage; on `answer` `ran` has none, so the planner stays. After the `part_answer` texts it appends `part_answer_list`.
2. `run.go::reopened(rs) bool`, new: the last gate row is not the last table row's, and a `stage_start` of the last table row stands before it. That is exactly: the answers were taken in after the last stage had answered.
3. `run.go::afterGate`: `if r.reopened(rs) { return pos{len(r.table) - 1, 0}, nil }`: the checkers are not run again.
4. `next.go::handOut`, in the branch of the last stage: when `reopened`, the text gets `part_final_again`. Nothing more is needed for the words: the final's brief already prints every asked question with its reply (`brief.go::final`).
5. `next.go::hand`: `|| r.reopened(rs)` in the condition of `part_next_same`: the final's own subagent goes on. `part_next_same` gets the slot `stage` = `st.Label`, since the step is no longer always the one just before.
6. `ask.go::carry`: `why` is "the person went on without an answer" when an `unattended` row stands, else today's words. Today a person who was asked and chose to go on reads "nobody was asked".

An answer that opens a question on which the executor's work rests ("does this rule hold for the cart page too?") goes the way that stands: `free ask`, a stop, the answer turn. One nothing rests on goes to the answer as open (fork F2).

`project differs:` none fixed: where reports, bugs and tests live is the request's word; the changed-files check runs at the executor's second end as at every end. `free agent:` better: a changed verdict is looked at by a second agent; about 2 steps dearer than its chat answer.

### Texts of N2

`part_answer_list` (new, stage null, no slot):

> This is the list of questions the whole request left open; the person has read the finished answer, and the reply is theirs to all of the list at once. You did the work, so you take the answers in; the checks are not run again. The numbers in the reply are those of the list; an answer whose number or meaning you cannot place is asked again, not guessed.
> - Look first whether what a question rests on still stands: time may have passed, the product or the files may have changed. Where they did, look again before you apply the answer.
> - For each answer do only what it changes: a behaviour they call wrong becomes a defect, shown on the product with evidence and written where the request keeps defects; one they call right is no defect, and a defect it withdraws is marked withdrawn with their answer as the reason; a test or a check that stood for the other reading is changed and run. Bring the report, the list of questions and the verdict in line.
> - "No decision yet", or no answer: the question stays open in the report with what was seen. Do nothing else for it and do not ask it again.
> - An answer that asks for work beyond this request: do not do it; name it as a request of its own.
> - Write in the record file your brief asks for (work.json; plan.json and `answer.md` if you are the planner), beside what it holds: "answers": [{"question": "<its number in the list>", "effect": "<what the answer changed, or nothing changed, or still open>", "evidence": ["<file, for what changed on the product, in a defect or in a test>"]}], one row for each question of the list. `done` and `not_done` say what you did now too. `questions_open` keeps what is still open and gets a question an answer opened, if nothing rests on it.
> If no answer changes anything, write the `answers` rows, mark the answered questions in the report, and end: nothing is run again.

`part_final_again` (new, stage null, slot `task`):

> You closed this request with an answer once. The person has read it and replied to its open questions: the list and their words stand above under "Questions asked through ask". The one who did the work took the answers in: `answers` in `%(task)s/work.json` says what each changed. You are the only one who looks at that, so nothing new is reported on that word alone.
> 1. Hold each row of `answers` against the person's words. An answer that is missing there, or was taken otherwise than it was said, you take in yourself.
> 2. For each defect, withdrawn defect, changed test or changed part of the verdict: go to the product yourself, make once the steps that show it by `%(task)s/pages/bug.md`, and try once to break the claim (the neighbour value, the other place where the same rule holds). Run a changed test once. Keep evidence under `%(task)s/evidence/`. What the answers did not touch stands as you left it: no look is repeated.
> 3. If no row changed anything, look at nothing: update the open questions and end.
> 4. Correct the answer's file and write `%(task)s/save.json` whole again, with "answers": [{"question": "<number>", "effect": "<what it changed, nothing, or still open>", "checked": "<what you looked at yourself, or no look was needed>"}]. `questions_open` is what is still open now; the person is not asked again.
> 5. Your final message: first what their answers changed (the verdict, defects new and withdrawn), then the whole answer as it stands now.

`part_next_same`, first sentences:
> This step goes on from work of the stage "%(stage)s" that was done before. If you can still send a message to the subagent that did that stage last, send it this brief file: ...

(the rest unchanged)

## 4. N3: later, closing, and a new chat (about 12 code lines, else text)

1. `state.go::answerGiven(rs) bool`: the last state row is `waiting` with `list == true`. B2 prints and counts by it.
2. "Later" is no code: the `waiting` row stands without a limit, `said` takes replies at any time and in any number (`feed.go::writeReply` appends), `next` takes them on (`endWaiting`). A repeated `next` with no reply shows the same print and writes no row (`park`).
3. `free.go::resume`: `stop` when `answerGiven(rs)` closes the finished request instead of cutting it: `answerAt(..., "without", io.Discard)`, then `next(s, a, out)`: the open list is carried, the gate passes, the savers run, `done` is printed. Without this the word "stop" (which the command text and B2's list both use) would end it as `stopped` and lose its knowledge rows and path line (`free.go::closeEnded` says "the request ended before its savers"). `without` keeps working. A stop at every other place is as today.
4. `state.go::view`: the line `answer: <file>` is printed also when `answerGiven`: a new chat finds the answer from `free status`; the list itself and the `said` command are printed there today (`questionsView`).
5. `factory/data/craft-pages.yaml::command_text`:
   - in the item "When a print shows a question ...", after "give it to the `free said` command the print names as `--file <reply file>`, whatever it says" add: "; only when the print itself says what to do when they put the answer off or close the request, do that instead";
   - the last item becomes: "Words that answer the open questions of a finished request go to that request, whenever they come: `<factory> free status --task <id>` shows its list and the command that takes them; never start a new request for them. A new testing request of theirs in this conversation goes the same way, from step 1."
6. `factory/START.md`, "Work on one request", second item, after "then run `factory free next`": "The questions that held nothing up come once, as one list, with the finished answer; the request stays open until the person answers or closes it, and later answers go on with the same request." `forge/FACTORY.md` section 5: one bullet beside "Состояние `waiting`" in the same words, in Russian.

In a new chat with the command B2's list names the request and the words go to it; before B2 `start` refuses and names the `said` command, which is right for answers and wrong for a new task (hence one release).

`project differs:` an installed project keeps its old command file until `host_adapter register --print` is followed again; the prints carry the whole instruction, so an old file works except for its "whatever it says". `free agent:` it loses the thread with the chat; here a new chat takes the answers.

## 5. N4: a turn that never took the answers in does not pass (about 14 code lines, fork F3)

The record files of the first pass still stand, so a cut answer turn, or one whose agent forgot, would pass T2 and T4 with the old verdict and the request would close. B1 covers only an absent file; its `status` text covers a chat that asks first.

`run.go::takenProblems(pred)`, called in `problems`: when a list was `consumed` and `ownFile[pred]` has no non-empty list `answers`, one problem:
> `<file>` has no `answers`: the person's reply to the request's questions was handed over and nothing says what came of it. Read the list and the reply in `<record>/questions/`, take each answer in, then write `answers`.

T2 and T4: a form problem (one return, then a debt). T1: a `leftover{debt: true}`, so a planner is returned once and never ends in a dead end. A stage that was not handed the list is not asked: T3 has no such file, the final's first pass comes before `consumed`.

`project differs:` n/a -- package-internal. `free agent:` no worse: no step unless the answers were lost.

## 6. Tests

Strongest first; the file is `ask_test.go` unless named. The stub needs no new op: `patched` puts `questions_open` into the final's save.json of `happy.json`.
- test: `TestOpenListRoundTrip`: work_checked, 7 entries -> one question, one `waiting` row with `list`, print = `part_ask_list`; one `said`, then exactly: executor's brief (ends with `part_answer_list`), final's brief (ends with `part_final_again`, holds the reply), `done`; no `free_check` row after the list; 2 more `stage_start`, one path line, no second list though save.json still holds entries. Edges 7 entries, all, some, reverses a verdict.
- test: `TestOpenListLaterAndClose`: a repeated `next` writes no row; two replies then `next` -> both in the executor's brief; `stop` -> state `done`, `saved` row, knowledge written, the entries printed as `question open`; `without` + `next` the same.
- test: `TestLostAnswersAreReturned` (N4): the executor's turn leaves work.json as it was -> one return naming `answers`, then a debt; the final's the same; on route `answer` a debt and no dead end.
- test: `TestNoListNoStop` (table): no field, `[]`, `[""]`, null, a string (one return, then a debt, no question), mode `night` and `comparison` (no question, end print names the entries), an onboarding request: the row kinds are those of today.
- test: `TestOpenListOnShortRoutes`: `work` -> back to the executor, `answer` -> back to the planner, each then `done`; the end print of an unattended `work` names work.json's entries.
- test (`changes_test.go`): a changed file at the final's end with a list -> both in one print; keep first, the list later: still `waiting`.
- test: 1 and 40 entries, an entry with a secret (redacted), an entry in Cyrillic byte for byte: a table row each in the first test's world.

**Existing tests that flip.** `ask_test.go::TestAgentLedQuestionAndAnswerBrief`, `next_test.go::TestNextPagesAndSaid`: the new slot `stage` of `part_next_same`. `rows/brief_test.go::TestGoldenBriefs`: `golden.json` cases PLAN (3), EXECUTE (3), FINAL (1), the same text replacement in `Want`. `TestPartRows`: three rows join `amend-rows.txt` (`part_ask_list`, `part_answer_list`, `part_final_again`). B1's test that walks `ownFile` is untouched. Nothing else: no fixture under `free/testdata` holds `questions_open` (Grep, 0 hits; control `"answer"` hits), so no walk of today gets a new stop. To check by running: `TestStopAtEveryState` (its rows hold no `list`).

## 7. Edges

| edge | what happens | held by |
|---|---|---|
| no question | nothing changes | N1.2, NoListNoStop |
| 1, 7, 40 | one list; the text asks for at most 10, code hides none | text of `free_final` |
| all, some, none | taken in / the rest stays open / `stop` closes | N2, N3.3 |
| later | waits, listed by B2, blocks nothing after B2 | N3 |
| an answer opens a question | work rests on it: `free ask`; else open in the answer | part_answer_list, F2 |
| an answer reverses a defect or the verdict | executor changes, the last stage looks on the product, says it first | N2 |
| new work beyond the request | named, not done | both texts |
| cut while waiting | the row and the question files hold it; `status` shows the list | N3.4 |
| cut in the executor's or the final's turn | `status` (B1); if `next` is run: returned | N4 |
| the project moved on | looked at again first; the changed-files question then lists the person's own changes too, as its text says ("whoever changed it") | part_answer_list; known, unchanged |
| no person | `night`, `comparison`: no stop, entries printed. A `live` run with nobody there: the answer is given at the stop, the request stays `waiting` | F5 |
| the same question from two | merged by the final | text |
| another language | never parsed; the list in the person's | N1 |
| "later" passed as a reply | the executor finds no answer, all stays open, the request closes; two cheap turns lost, nothing wrong | texts |

## 8. Price on the measured case (seven answers)

Steps handed after the list: **2** (executor, the final again), against **11** in r-7ae84bd1; two keep/undo stops for changed files there, and up to two here as well: the executor's second end and the final's second end each ask once when the turn changed files outside the allowed places (`out/`, tests). So "one more stop" is the list itself; where results land outside an allowed place the turns after it bring today's own stops. This draft does not change that rule (W-730UNA item 2); the Lead may want to tell the owner. Time: the executor's first turn there was 3 min 24 s and the final 4 min 49 s (its stages.jsonl), so about 8 minutes against 22. Money: `estimate, not verified`: 0.5 to 0.9 USD against [private]; the free agent [private]. Seven times "no decision yet": two short turns with no look at the product. Command for the Lead after the build: the same request and answers, `arm.py` recount before and after the list.
Not paid any more: the looks of two checkers over the whole scope. In r-7ae84bd1 they opened Q8 to Q11; the last stage's one look will find fewer. That is what W-733IMT item 2 chose.

## 9. Readers

| changed | who reads it | |
|---|---|---|
| `part_next_same` (slot) | `next.go::hand`, two tests, `rows/brief_test.go` (name) | N2 |
| `part_ask`, `part_ask_led` | `run.go::brief`, `ask.go::park`, tests that render the row | text only; `part_ask_led` unchanged |
| `questions_open` | `state.go::openQuestions`, `run_test.go::TestEndPrintAndSaversRunOnce` | reads on: save.json first |
| plan.json `questions` -> `questions_open` | no code reads it (`gates.go::readPlan`); golden PLAN | N1 |
| `waiting` row field | `ask.go`, `state.go`, `entry.go`, `dashboard/capture.go::windows` (kind and stage only) | unchanged |
| a second `stage_start` of executor and final | `dashboard/capture.go::windows` makes one window per row; `run.go::attempt` counts | unchanged, the time and money of the turns join their stages |
| knowledge rows citing `answer:<task>/<n>` of the list | `save.go::answerOwners`: the final's list first, else the executor's; one owner either way | unchanged |
| `command_text` | `host_adapter/adapter.go`, `pages_check/selfcheck.go` and their tests (own fixtures) | text; B2 edits other items of it |
| `stop` | `free.go::resume`, `state.go::changesNote` | N3.3 |
| `factory/data/assignments.yaml` outside owns, the brief's 14 | `collect_test`, `exit_check/check_test`, `brief_test`, `run_test`, `state_test`, `rows/*`, `forge/mechanisms.json`: read rows by kind; archive files: history | unchanged but `rows/testdata` |
| `factory/data/free-stages.yaml` | - | not changed |

Blind spots: Grep `part_ask_led|part_next_same|questions_open|command_text|afterGate|answerTurn` over forge/tools, forge/*.json, forge/FACTORY.md, measure py, .claude, .github, host_adapter, pages_check, cmd: 5 files (four of `command_text`, and `measure/free-path/road/stages.py`, the old mock the golden came from: not changed).

## 10. Builder card (one build, after B1)

owns: `factory/tools/free/{ask,next,run,gates,state,free}.go` and their tests, `factory/data/assignments.yaml`, `factory/data/craft-pages.yaml` (command_text), `factory/START.md`, `factory/RULES.md` (one clause), `factory/tools/rows/testdata/briefs/{golden.json,amend-rows.txt}`, `forge/FACTORY.md`.
DoD: N1 to N4 as written, texts verbatim; tests of section 6 green, only the named ones flipped; code within about 100 lines, test lines not above it; C1-2 (no Cyrillic in `factory/`); then one live run on story-1b's copy: the seven answers, once at once and once from a new chat after "later".
Order of work: N1, N2, N3, N4; each leaves the tests green.

## 11. Forks

- **F1. Who checks what the answers changed.** (a) the last stage's second turn; (b) one checker page, then the last stage: +1 step and a new plan group in code (about 40 lines more). Recommend (a). On `work` and `answer` nobody else looks, as today on those routes; the planner moves to the checked route when an answer asks for a judgement.
- **F2. Questions the answers themselves open.** (a) one list per request, new ones stand open in the answer; (b) a second list, a further stop and 2 steps each round. Recommend (a): the approved price is one stop. Cost of (a): a later answer to such a question is a new request.
- **F3. N4.** (a) build it, 14 lines; (b) texts only, as B1's ruling on cut turns. Recommend (a): here the loss is a closed request with the old verdict, and `answers` is also what the last stage reads.
- **F4. "Stop" at the list.** (a) closes as done with everything saved; (b) stays a cut, and the texts name `without`. Recommend (a): one word, no loss.
- **F5. A live run with nobody there** ends in `waiting`, and its knowledge rows are saved only when it closes. (a) keep, a run with no person uses mode `night` or `comparison`; (b) save at the stop as well: a second saver pass and doubled rows to guard. Recommend (a); the Lead's measuring runs answer or stop the list.
- **F6. One release with B2.** Recommend yes (section 1).

## 12. Small choices closed

One question number for the whole list, so `said` and its flags stay. The final's 10 is text, not a constant. `questions` of work.json (asked ones) stays beside `questions_open`. No new stage, state, command or flag. `blocks` of the list is the stage's label: no wording in code.

## 13. Reading trail

Read whole: the brief; RULES.md; START.md; free-stages.yaml; assignments.yaml; ask.go, next.go, run.go, gates.go, state.go, answers.go, changes.go, entry.go, save.go, brief.go, feed.go, free.go; gate-rules.yaml; ask_test, next_test, stub_test, changes_test, prints_test, rows/brief_test, rows/free_stages.go; questions-to-person.md; dashboard/capture.go; L-606IMT to L-614IMT, W-710 to W-733IMT; the sibling's brief.
In part: run_test.go, craft-pages.yaml (common), rows assignments.go and brief.go, the sibling draft (seam, 2.1 to 2.5, 3.2 to 3.4).
Measured here, by reading: r-adcd3b37 and r-7ae84bd1 (`stages.jsonl`, `save.json`, `work.json`, `request.md`, `out/questions.md`): 11 `stage_start` rows in the second; the first's `questions_open` holds 7 entries of 4 to 9 words, too short to answer from, hence the entry text of N1.
Not read: `forge/FACTORY.md` beyond a Grep, the frame spec, `entry_test.go`, `state_test.go`, `save_test.go`, `forge/mechanisms.json`. Nothing was run: no shell.

## 14. Rulings of the Lead (23.12.2026)
F1 (a), F2 (a), F3 (a), F4 (a), F5 (a), F6 yes, as recommended. Order of builds: B1 of the sibling draft, this one, B2; one release, 1.2.0.
The repeated keep/undo question after an answer turn stays (section 8): W-737IMT.
Plan review t-10872IMT (forge/specs/reviews/20261223-cut-and-open-questions-plan-review.md): its fixes F1-F7, F10-F12, F15, F16 are part of this spec; where a text here differs, the review's text stands. F17: accepted as it is, a stop during an answer turn is a stop during work, as everywhere; a row of the edge table says so.
