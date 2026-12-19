# Spec draft: a rule from one answer is stored once (L-509LOQ, t-10509LOQ, r3, 19.12.2026)

designer: this file (draft r3, fix round t-10584LOQ, for Lead acceptance; no dispatch uses it before).
manifest-skip: test -- brief d509 `test: n/a -- a draft`; each node carries its own test lines.
manifest-skip: carry -- brief d509 `L-509LOQ -- skipped: designer fix round of the draft of t-10509LOQ`.
Briefs `scratchpad/pk-1/` dz1 (r1), d26 (r2), d509 (r3). Reviews `forge/specs/reviews/20261219-t-10509LOQ-knowledge-answer-rows-review.md` (t-10517LOQ, 1-9) and `-rereview.md` (t-10530LOQ, A-I). Ruling `20261219-architect-queue-2.md` L-509LOQ. Owner's word W-659LOQ (H, option c). Non-goals: no semantic dedupe in code; onboarding unchanged (W-651LOQ..W-654LOQ, L-512LOQ); no code here; no node beyond N1, N3, NH.

## Revision r3

Full rewrite (section 1 axis 8 changes; every card touched); r2's list is in git (0d8c46da). `<id> -> change -> section`:
- A -> N1 owns `run_test.go` `TestStartRunsStages` and `TestEndPrintAndSaversRunOnce` (ids KN-2/KN-3); pinned values -> N1 owns, test; 3.
- B -> N1's appended sentence "The stage this list names writes ..."; craft line "the stage it names" -> N1 item 4.
- C -> `readPlan` gains `Learned`/`LearnedOK`; `problems` and the saver read the `Plan` -> N3 items 1, 3; 3 ("`readPlan` -- N3 (one field)").
- D -> owner "the first list of stage asked[n] that cites n"; the asking group not recorded -> N1 item 3, N3 item 3 and edge, axis 11.
- E -> `blockAccount(md)` keeps its signature over a named-block reader -> N3 item 2; 3.
- F -> edge: a checker gone `without`, its block read, each row judged alone -> N3 edges.
- G -> found-row edge "except on route `answer`" -> N3 edges.
- H -> one `TestTakeoverAtAKnowledgeOnlyGate` row -> N3 test, owns.
- I -> Q1 decided (a); W-659LOQ answered H; NH closes the led-road error; no parity node -> 4, NH.
- W-659LOQ -> H becomes node NH after N3 -> 1, NH, 3, 4 F4.
- N6 (t-10582LOQ) owns `knowledge.go`, `assignments.yaml`, `golden.json` -> N1, NH order lines.

Nodes: N6 (safety, not this spec) -> N1 (one writing list per row) -> N3 (every asking stage writes its own answer rows) -> NH (the last stage gone `without` keeps her answers' rows); serial by shared files (S6). N1 alone makes the duplicate impossible.
Proof run (N1, N3): an R1 rerun on MyBooks (`measure/free-path/R1/card-pk.yaml`, `arm.py prepare --arm free+factory`, `launch`, `answer` rounds); success = 0 duplicate pairs among its rows (the Lead's reading), 0 rows citing one `answer:<req>/<n>` from two lists (python read of `stages.jsonl`, `questions/<n>.json`, the closing files). Cost 19.4 USD (pk-r1-1 notes.md; estimate, not verified). NH: its tests (a dead final is not reproducible on demand).

## 0. What happened (r1, replayed by both critics)

- `measure/free-path/R1/knowledge-after-pk.yaml`: 8 rows cite `answer:r-ee5eae6c/1`. pk-r1-1 `stages.jsonl`: one saver pass wrote work.json `learned` (KN-76..83), then save.json `knowledge` (KN-84..91); pairs 76/84 (found), 78/85, 79+80/86, 81/87 (answer 1), 83/88 (answer 2). Askers q1, q2 `free_execute`; q3..q5 `free_check`.
- Why: `save.go::save` stores both lists (t-10477LOQ F1 ruling (a)); only `factReason`'s exact text dedupes. t-10530LOQ's replay of N1 on R1: 15 rows, 0 pairs.

## 1. Frame

### Variety walk (frame spec section 1, axes 1-13)
- axis 1 (language, commands): variety: none -- no language or command is read.
- axes 2-7, 10, 12: variety: none -- rows are stored as today; only which list a row comes from, and at a dead last stage which rows, change.
- axis 8 (host): launched, led and solo roads reach the one saver (`run.go::saveOnce`) and the one T1 gate (`runner.gate`, also from `next.go`). Today `without` at the last stage's dead end ends `done` with no saver (launched) or errs (led: `free: only a checker is gone without`); NH gives every road one path (`afterDeadEnd` -> `goneWithout` -> `saveOnce`).
- axis 9 (stops, questions): the asker is `questions/<n>.json` `stage`; it decides which list owns the answer's rows. Gone `without`: a checker (N3 edge), the last stage (NH). `stop` unchanged (F2).
- axis 11 (check groups): one list per group, in group order; the asking group is not recorded, so the first list of the asking stage citing n owns it (groups run serially, `stageGroups`).
- axis 13 (onboarding): unchanged; N1 corrects the `part_answer` clause for the onboarding stage. Seam (r2 finding 6): `ask.go::questionCap` lets `free_plan` ask on route onboard, and `saveOnboard` does not read plan.json `learned` (lost today too); closed by L-512LOQ (W-653LOQ).
narrows: none.

### Invariants touched and the change check each demands
- FACTORY 7 "... сохраняется с областью ... и без дублей" and "его пишет этап, который спрашивал" (said of a permission). N1/N3 generalize it to every row from her answer: sentence proposed for the Lead in section 6 item 9. Check: N1's first test; the proof run.
- FACTORY 5 "Один перезапуск" ("для сохранения -- выводятся пути записи и долги") and `part_without` `free_final` ("nothing is saved as knowledge"): NH changes the meaning under W-659LOQ; FACTORY 5's line is the Lead's edit. Check: NH's first two tests.
- RULES "One artifact, one writer" and siblings axis 1: every stored row has one writing list. Check: N1's first test.
- RULES "A change finds its twins": `existing` has one owner (`state.go::existingNotes`); N1 gives found rows the same rule. Walked: plan.json, work.json, `checks/<k>.md`, save.json, onboard.json, the path line. Analog outside: section 6 item 10.
- RULES Continuity "Every field read has a producer": plan.json `learned` and the ```learned block are produced by the `part_answer` text (N3, owned); "Every required list declares its empty outcome": both optional, absent = empty = none.
- RULES "A fact with a reader function is read only through it": plan.json through `readPlan` (finding C); questions through `questionsOf`; the answer form through `knowledge.Cited`.
- RULES Contracts "A detector never reads ... wording": code reads sources, question numbers, stage ids and claim choices only.
- RULES Universality "Closed variety lives in data": lists and the last stage are found by the exit predicates of `factory/data/free-stages.yaml` rows, never by a stage name.
- RULES "Every fix goes to the root cause, with a case that fails without it": each node's first test fails on its base (red-before lines).
- RULES "Every state the factory can record has a sanctioned way out" (the led road at the dead final has none): NH. RULES Changing the factory: each commit names these lines.

### Owners and classes of the checks added or altered
| check | node | owner | class |
|---|---|---|---|
| an `answer:<this request>/<n>` row from the first list of stage asked[n] citing n, else the first list citing n | N1, N3 | data (code) | xref |
| any other row only from the last list | N1 | judgment: the last stage keeps what lasts (P27), accepted by the Lead's proof run | judgment |
| plan.json `learned`, the ```learned block: closing-file rows; a bad one is a debt | N3 | data | shape |
| "the last stage gone `without`": a `without` claim on the SaveForm stage after its last `stage_start` | NH | data (code) | xref |
| then only her answers' rows of this request are written; the rest named not saved | NH | intent: the person (W-659LOQ) | safety (P13) |

### Direction of error (functions that take a more consequential role)
- `questions/<n>.json` `stage` (advice, now a tie-break). Wrong asker -> another citing list's rows kept, shown in the last print. Adversarial: a hand edit moves only which citing list wins; no `stage` or no question -> the first citing list owns, `Add` refuses "no question n".
- The last list as the one writer of found rows. Wrong drop -> an executor's lasting find is found again later; nothing of hers is lost. Adversarial: an empty `knowledge` -> every found candidate dropped, every answer row kept.
- T1 over plan.json `learned` (N3). Wrong refusal -> one row not written, a debt line; wrong pass -> the writer refuses it alone; never a dead end.
- NH's predicate (decides whether the last list is judged). Wrong true -> a live final's finds named not saved, her rows kept. Wrong false -> a dead final's unjudged finds saved; guarded by the claim row after the stage's last `stage_start`, never "its gate passed". Adversarial: a hand-edited `without` claim on another stage at k 0 -> the error.

### project differs / free agent (whole spec)
- project differs: n/a -- package-internal: files, fields and row form are the factory's own record; nothing of the project is read.
- free agent: not worse. A free agent writes a rule once in one place; here each row has one writing list, and a run cut before its summary keeps what she said.

## 2. Nodes

### N1: one writing list per row
order: after N6 (t-10582LOQ, also owns `knowledge.go`, `assignments.yaml`, `golden.json`); before N3.
owns: `factory/tools/free/save.go`, `save_test.go`, `run_test.go` (`TestStartRunsStages` and `TestEndPrintAndSaversRunOnce` pins only), `factory/tools/knowledge/knowledge.go` (`Cited`, `answerCited`), `factory/data/assignments.yaml` rows `free_final` and `part_answer`, `factory/craft/questions-to-person.md` (the "Her words stay word for word" line), `factory/tools/rows/testdata/briefs/golden.json` (the rendered `free_final` row).
Behaviour:
1. `knowledge.go`: `func Cited(source string) (task string, n int, ok bool)`, the one parser of `answerRe` (n >= 1); `answerCited` calls it; `fromAnswer` stays the one yes/no test.
2. `save.go`: the rows become lists in table order (`ran()`'s walk): the WorkForm row's work.json `learned`, the SaveForm row's save.json `knowledge` (read as today: `workFacts`, `saveFile`); each fact carries its list's index and stage id. The last list: the SaveForm list when save.json was read after its gate and carries `knowledge`; else the WorkForm list when T2 ran (`existingNotes`'s rule). `saveOnboard` unchanged.
3. `save.go`, one function before `knowledge(facts)`: `asked` = number -> stage, from `questionsOf`. A row whose source `Cited` reads with task = this request is an answer row of n; its owner is the first list of stage `asked[n]` holding a row citing n, else the first list in order holding one (n not in `asked`, or no `stage`). Every other row is owned by the last list. An owned row goes to `knowledge` as today (keys first; `factReason`; `Add`/`Set`). A last-list row it does not own -> `knowledge_not_written` {reason "answer <n> already has its rows from <the owner list's stage label>; they are kept as that stage wrote them", row}. An earlier list's unowned row is a candidate: no row (S3). `row` stays the index over the lists in order.
4. Texts; `part_answer` is the one home of "who writes where" (r2 finding 8 c).
   - `free_final`: the sentence "Each question under Questions asked through ask whose reply settles something lasting and has no row yet becomes a row citing answer:%(task_id)s/<n>, n being its number." becomes: "`knowledge` is what this request keeps besides the rows already written from her answers. The rows of `learned` in work.json are the executor's: an answer of this request that one of them cites has its rows, so you write no row for that answer; every other row there is a candidate: carry each lasting one over once, in its words or better ones, and leave out the rest. Each question under Questions asked through ask whose reply settles something lasting and that no row of `learned` cites becomes rows citing answer:%(task_id)s/<n>, n being its number: one rule, one row."
   - `part_answer`: "in work.json `learned` if you are the executor, in save.json `knowledge` if you are the final stage;" becomes "... if you are the final stage, in onboard.json `knowledge` if you are getting to know the project;" and after the list follows "The stage this list names writes the rows of this answer, once; a later stage does not write them again." (finding B). The rest stays.
   - `questions-to-person.md`, line "Her words stay word for word ...": the clause from ": the executor in work.json `learned`" through "and the final stage writes the row." becomes ": the turn that hands you her answer names the file and field; the stage it names writes it, once." and "The runner stores it after the gate" becomes "The runner stores it after the last gate".
edges:
- R1's answer pair (executor and final cite answer 1, the executor asked) -> the executor's rows kept; each final row citing 1 refused naming the executor's label.
- R1's found pair (76/84) -> only the final's row; the executor's is a candidate, no row.
- r2 finding 1: the planner asked q1 (no list in N1), the executor cites 1, the final writes none -> the executor's row written; a final row citing 1 anyway -> refused naming the executor.
- two rules from one answer in the owner list -> two rows (no merge by source).
- the asker wrote no row of its answer -> the first list citing it owns; never both.
- an answer a checker asked (no list before N3), cited only by the final -> the final's rows.
- an unasked n, or a question file with no `stage` -> the first list citing n owns; `Add` refuses "no question n" there.
- another request's answer -> the last list owns it.
- route `work` -> work.json is the only and last list (`TestWorkLearnedAndAnswerRoute` unchanged); route `answer` -> no list, `closeAnswer`.
- save.json unreadable after its gate, or read without `knowledge` -> work.json is the last list (the note as today).
- onboarding -> unchanged; a takeover after the saver -> the `saved` row.
project differs: n/a -- package-internal (section 1). free agent: as section 1.
test (strongest first):
- `save_test.go::TestOneWriterPerRow`: route work_checked; q1, q2, q3 asked by the WorkForm, CheckForm, PlanForm rows' stages (ids from `shipped(t)` by predicate); work.json: A (answer 1), B (another rule of 1), D (answer 3), F (found README.md); save.json: A' (A reworded), F' (F reworded), C (answer 2), G (found) -> written A, B, D, F', C, G (6); one refusal naming the WorkForm label for A'; no row for F. Red-before: the base writes 8.
- `TestAnsweredFactSaved` (planner asked q1): work.json rows citing 1 written, citing 9 "no question 9"; save.json's row citing 1 refused with the owner line (today "the same text"); counts 1 written, 2 refused.
- `TestAbsoluteSourceStoredRelative` (save.json without `knowledge`, `answered`): a work.json row citing 1 -> written beside the two found rows.
- `run_test.go` pins (finding A): `TestStartRunsStages`' `knowledge_written` count 2 -> 1; `TestEndPrintAndSaversRunOnce`'s hand-written ids KN-3 -> KN-2 and KN-4 -> KN-3 with their comments (the happy saver writes one row). Red-before: the critic's witness, `knowledge handed: 0 of 1 rows` / `0 of 2 rows; dropped: KN-999`.
DoD: `cd factory && go test ./tools/free/ ./tools/knowledge/ ./tools/rows/ && go run ./cmd/factory rows && go run ./cmd/factory pages_check`; Grep `has no row yet` over `factory/` = 0 (positive control: the same Grep finds `Questions asked through ask`); Grep `the executor in work.json` over `factory/craft` = 0 (positive control: `Her words stay word for word`); the commit names section 1's invariants; the Lead runs the four Go CI jobs.
estimate: about 45 nonblank code lines, tests about 80.

### N3: every asking stage writes its own answer rows (F3)
order: after N1 (shared `save.go`, `assignments.yaml`, `golden.json`, `save_test.go`, `run_test.go`).
owns: `factory/tools/free/gates.go` (`Plan`, `readPlan`, T3 block, the named-block reader, T1 `learned` leftovers), `run.go` (`problems`, `left`, `planLeft`), `save.go` (two more lists), `factory/data/assignments.yaml` rows `part_answer`, `free_plan` (one form line), `free_final` (N1's sentence), `factory/tools/rows/testdata/briefs/golden.json`, tests `gates_test.go`, `save_test.go`, `run_test.go` (one T1 leftover row, one `TestTakeoverAtAKnowledgeOnlyGate` row), one stub and plan file under `factory/tools/free/testdata/`.
Behaviour:
1. plan.json gains an optional `learned`: closing-file rows citing answers to the planner's own questions (absent or empty = none). `readPlan` reads it into `Plan.Learned []any` and `LearnedOK` (false when present and not a list), as `Knowledge`/`KnowledgeOK`: the one parsed form (finding C). Its problems are T1 leftovers, never form problems: `runner.problems` for the PlanForm row computes `knowledgeRowProblems(root, pl.Learned, name, "learned")` once the plan is read, before the store reads; `!LearnedOK` gives the one problem "`learned` must be a list of rows"; each is a leftover flagged debt (S10) beside `droppedKnowledge`'s, in the one gate return (`texts`). `planLeft` writes a `debt` row {stage, group, problem, line} per flagged leftover, a `knowledge_dropped` row per dropped id; form problems alone make the dead end. `left`'s takeover skip for PlanForm counts both kinds after the gate row (`know` order); `split` keeps them leftovers.
2. A checker's `checks/<k>.md` may hold one ```learned block, a JSON list of the same rows closed by a ``` line, above its ```targets block. A new reader of the last ```<name> block serves `targets` and `learned`; `blockAccount(md)` keeps its signature over it (finding E: `state.go::leftNotes` unchanged). T3 checks a present block with `knowledgeRowProblems`; an unclosed or non-list block is a T3 debt ("a ```learned block holds a JSON list of rows and ends with a ``` line"); absent is none.
3. `save.go`: the lists in order become plan.json `learned` (`r.plan.Learned`), work.json `learned`, each checker group's block in group order, save.json `knowledge`. N1's owner rule unchanged ("the first list of stage asked[n] that cites n": the asking group is not recorded). The last list: the SaveForm list (N1's condition), else the WorkForm list when T2 ran, else the PlanForm list (route `answer`: the planner's answer rows are written before `closeAnswer`; today they are lost).
4. Texts: `part_answer`'s "any other stage names the answer and its meaning in its reply, and the final stage writes the row" becomes "in plan.json `learned` if you are the planner, in a ```learned block of your checks file, above its ```targets block, if you are a checker (a JSON list of such rows, closed by a ``` line)"; `free_plan`'s form gains ` "learned": [<rows from her answers to your own questions, as the answer turn says; empty when none>],`; `free_final`'s N1 sentence names "the rows of `learned` in plan.json and work.json and of the checkers' ```learned blocks". The craft line is not touched.
edges:
- the checker cites its answer 3 and the final too -> the checker's row kept, the final's refused naming the checker's label.
- checker groups 1 and 2 both cite a checker's answer -> group 1's list (the first list of the asking stage citing it); which group asked is not recorded.
- an executor in rework cites a checker's answer the checker cites too -> the checker's list owns; the executor's row is a candidate.
- the planner asked q1 and wrote no `learned` row, the executor cites 1 -> the executor's row.
- a found row in a planner or checker list -> owned by the last list, a candidate never written from there, except on route `answer`, where plan.json is the last list (finding G).
- a checker gone `without` (finding F): `goneWithout` retires only the said files, so its `checks/<k>.md` may hold a ```learned block T3 never checked -> read, each row judged alone by the writer at the saver (as at T2/T4). Not taken: skip it -- her answer to that checker's question would be lost unless the final restates it.
- plan.json `learned` with a bad row -> one `debt`, planning goes on, the writer refuses the row again alone; `learned` not a list -> one debt, never a dead end; a takeover over that gate row writes no second debt.
- route `answer` with plan.json `learned` citing the planner's answer -> written, then `closeAnswer`.
- `without` at the final's dead end -> NH.
- route onboard: `saveOnboard` does not read plan.json `learned` (seam, axis 13).
- a ```learned block before or after ```targets -> both read by name; two ```learned blocks -> the last, as `targets`.
project differs: n/a -- package-internal. free agent: every stage that asked keeps its own reading of her answer.
test (strongest first):
- `save_test.go`: checked route, q3 asked by the CheckForm row, checker 1's block and save.json cite 3 -> the checker's row written, the final's refused naming the checker's label. Red-before: on N1's base the block is unread, the final's row written.
- `run_test.go`, the T1 leftover table (part B N4a): a stub plan whose `learned` row has no scope -> one `debt`, `done`, no `dead_end`.
- `run_test.go::TestTakeoverAtAKnowledgeOnlyGate`'s world, one row (finding H): a plan with a bad `learned` row and a dropped id, cut after the first row -> the takeover writes the dropped row, no second debt.
- `gates_test.go` rows: T3 block unclosed, not a list, valid; `readPlan` with `learned` not a list -> `LearnedOK` false.
- route `answer`: plan.json `learned` citing the planner's answer -> written.
DoD: `cd factory && go test ./tools/free/ ./tools/rows/ && go run ./cmd/factory rows && go run ./cmd/factory pages_check`; Grep `any other stage names` over `factory/` = 0 (positive control: `if you are the executor`); Grep `doc\["learned"\]` over `factory/tools/free/*.go` non-test = 0 (positive control: `doc\["knowledge"\]`); the Lead runs the four Go CI jobs.
estimate: about 55 nonblank code lines, tests about 75.

### NH: the last stage gone `without` keeps her answers' rows (W-659LOQ; Q1)
order: after N3 (shared `save.go`, `run_test.go`, `assignments.yaml`, `save_test.go`) and after N6 (t-10582LOQ: `assignments.yaml`).
owns: `factory/tools/free/free.go` (`answerAt`, `endRequest`, `endRow`), `state.go` (`ended` replaced by the predicate, `view`), `run.go` (`goneWithout`), `save.go` (`save`, the `closeEnded` comment), `factory/data/assignments.yaml` row `part_without` `free_final`, tests `save_test.go`, `run_test.go` (`TestEndingBeforeTheSavers`, `TestRetryOnceThenDeadEnd`'s table), `next_test.go` (one row).
Behaviour:
1. One predicate in `state.go` (name the builder's): the SaveForm row found by exit predicate (`ended`'s way, AR-1), and after its last `stage_start` a claim row (`running` or `resumed`) with `choice` `without` and that `stage`. Never "its gate passed" (r2 finding 2: a T4 debt; the `saver` fixture writes no gate row). Readers: the saver, `view`. `ended` goes (one caller, `answerAt`).
2. One road. `answerAt` on `launched`: `without` always claims `running` and launches (the `!ended(s, stage)` clause goes); `endRequest`/`endRow` keep the stop alone. `goneWithout(i, k)`, k < 1, on the SaveForm row (by predicate) returns the position past the table, no said file, so `stages` runs `saveOnce`, then `done`; any other row keeps the error, worded "free: only a checker or the last stage is gone without". Launched, takeover (`entry`, `carrier`), led and solo (`next.go::lead` -> `afterDeadEnd`) take this path: Q1's error is gone.
3. `save.go::save` under the predicate: N1/N3's lists, the dead stage's save.json `knowledge` last, read without `saveFile` (no "after its gate" note, no `path`; F4): absent -> empty, no note; not an object -> one `save_note` "the last stage was gone without and its save.json cannot be read, so none of its rows was saved: <problem>". An answer row of this request (`Cited` task = this request) goes through N1's owner rule unchanged (its refusal row included). Every other row (found, another request's answer) is not written: `knowledge_not_written` {reason "not saved: <list's stage label> found it, and the last stage, which judges what the stages found, was gone without", row} (S12). The path line takes `planSteps` (r2 finding 3), so the journal's request closes.
4. `state.go::view` under the predicate reads no save.json (no dead final's `answer`, `questions_open`; `leftNotes` printed; `existingNotes` falls to work.json by its own rule).
5. Text: `part_without` `free_final` becomes "(without) End without the last stage. The factory: it keeps as knowledge the rows written from your answers in this request; what the stages found is not saved. You: the record paths and debts are printed. The result: in the record, not in its final form.\n". FACTORY 5's line is the Lead's edit (W-659LOQ), not this node's.
edges:
- launched, dead final, `without` -> a `running` claim, the runner: her answers' rows written, each other row a "not saved" row, a path line, `saved`, `done`.
- led and solo roads -> the same rows (today: the error).
- a takeover after that claim and before `saved` -> the same path; after `saved` -> no second write.
- no list cites an answer -> nothing written, each found row named, `done`.
- the dead final's save.json holds rows of her answer to its own question -> written (the asker's list); its found rows -> not saved.
- the dead final cites an answer an earlier list owns -> N1's refusal row naming the owner.
- another request's answer (`answer:<other>/<n>`) -> not saved, named.
- a half save.json that is not an object -> one `save_note`, the other lists' answer rows written, the request closed.
- `stop` at the dead final -> unchanged (F2): nothing written, `closeEnded`.
- comparison and night modes -> `stopped`, no `without` offered (unchanged); the executor and planner offer no `without` (`choicesFor`, unchanged).
- a checker gone `without` -> unchanged (N3 edge F).
- a hand-edited `without` claim on a stage that is neither a checker nor the SaveForm row -> the error, nothing written.
project differs: n/a -- package-internal: which rows the factory's saver writes; nothing of the project is read.
free agent: not worse. A free agent cut off before its summary keeps its notes from her answers; here those rows are kept and each unjudged find is named not saved, for her to add by hand (`factory knowledge add`).
test (strongest first):
- `save_test.go` (one test): checked route, a SaveForm `dead_end` and a `running` claim `without` on it; work.json A (answer 1, WorkForm asked), F (found); checker 1's block C (answer 3, CheckForm asked); save.json S (answer 4, SaveForm asked), G (found), X (`answer:<other>/1`) -> written A, C, S; "not saved" rows F, G, X; no "after its gate" note; one path line; with no save.json -> A, C, no `save_note`. Red-before: on N3's base G and X are written, F silent.
- `run_test.go::TestEndingBeforeTheSavers`: the `{free_final, without, done}` row becomes a launched world settled through the runner -> `saved`, `done`, a `knowledge_written` answer row, no "ended before its savers" note, one journal end, no dead final's `answer:` line in status. Red-before: `done` after that note, no `saved`.
- `next_test.go`: led road, `resumed` with `without` at the dead final -> `next` ends `done` with `saved`. Red-before: "free: only a checker is gone without".
- `run_test.go::TestRetryOnceThenDeadEnd` table: a `free_final` live row ("retry, without, stop") rendering the new `part_without` (r2 finding 9).
DoD: `cd factory && go test ./tools/free/ && go run ./cmd/factory rows`; Grep `nothing is saved as knowledge` over `factory/` = 0 (positive control: `Go on without this checker`); Grep `ended\(s, stage\)` over `factory/tools/free` = 0 (positive control: `goneWithout\(`); the commit names section 1's invariants; the Lead runs the four Go CI jobs and edits FACTORY 5 (W-659LOQ).
estimate: about 30 nonblank code lines, tests about 70.

## 3. Readers of every touched file

Brief readers line (r2): `forge/specs/20261219-knowledge-answer-rows-draft.md: 0 outside owns` -- a record, read by the Lead and builders. Below, the designer's Greps.
Code and data:
- `save.go` (N1, N3, NH): `run.go::saveOnce` -- unchanged; `onboard_test.go` (`saveOnboard`) -- unchanged; `save_test.go` -- changes in N1, N3, NH; `state.go::endNotes` reads `knowledge_written`/`knowledge_not_written` (`reason`, `answer`, `line`) -- unchanged (no new field); `closeEnded` caller `endRequest` -- unchanged call, comment in NH.
- `knowledge.go` (N1): `answerCited` -- N1; `free/answers.go` (a comment) -- unchanged; `free/save.go` reads `Cited` -- N1; `cli.go`, `keys.go`, `knowledge_test.go` -- unchanged; N6 edits this file first.
- `run.go` (N3: `problems`, `left`, `planLeft`; NH: `goneWithout`): `runner.gate` (launched road and `next.go`), `overGate`/`split` -- N3; `onboard_test.go`, `run_test.go` call `problems` -- the onboard branch unchanged, rows added in N3; `goneWithout` <- `afterDeadEnd` <- `entry`/`afterClaim` (launched, takeover) and `next.go::lead` (led, solo) -- NH; `afterWaiting` (`without` at `waiting`, `run_test.go` row (d), `ask_test.go`) -- unchanged; `state.go` reads `knowledge_dropped` -- unchanged.
- `gates.go` (N3): `Plan`/`readPlan` readers `gatePlan`, `runner.readPlan` (launched, led), `brief.go`, `gates_test.go`, `brief_test.go` -- one field added, unchanged otherwise; `blockAccount` readers T3 and `state.go::leftNotes` -- signature kept; `knowledgeRowProblems` readers T2, T4, `onboard.go::gateOnboard` -- unchanged.
- `free.go` (NH): `answerAt` <- `resume`; `endRequest`, `endRow` (one caller each) -- NH; `TestResumeRetryAndRefusals` (checker `without`, stop) -- unchanged; `TestEndingBeforeTheSavers` stop rows -- unchanged, its `without` row -- NH.
- `state.go` (NH): `ended` (one caller, `answerAt`) -- removed; `view` <- `wait`, `status` -- NH (save.json skipped under the predicate); `TestEndPrintAndSaversRunOnce` (status print) -- N1 pins only.
- `assignments.yaml` rows `free_final`, `part_answer` (N1, N3), `free_plan` (N3), `part_without` `free_final` (NH): `free/brief.go`, `ask.go::partAnswer`, `run.go::deadEnd` render them -- unchanged (no slot added or removed); `golden.json` (`free_final`, 1 hit of "has no row yet"; 0 of "nothing is saved as knowledge") -- N1, N3; `go run ./cmd/factory rows` -- unchanged; records quoting old texts -- unchanged.
- `questions-to-person.md` (N1): `craft-pages.yaml` row (no hash), the copy into `pages/`, `pages_check` (in the DoD) -- unchanged; no test pins the line (r1 Grep over `*_test.go`: 0; positive control `"free_final"`: 9).
Record files (r2 Grep `save\.json|work\.json|onboard\.json` over `factory/tools` non-test, plus `plan\.json`, `checks/`):
- save.json: `gates.go::gateSave` (T4), `gate-rules.yaml` T4 row -- unchanged; `save.go::saveFile`/`saveSteps` -- N1 lists, NH skips them under the predicate; `state.go::view`, `existingNotes` -- NH (view only).
- work.json: `gateWork` (T2), `state.go::leftNotes`, `existingNotes`, `brief.go::results`, `gate-rules.yaml` T2 row -- unchanged; `save.go::workFacts` -- N1; the final agent reads `learned` by text -- N1 item 4.
- onboard.json: `gateOnboard`, `runner.onboardRefs`, `saveOnboard`, `gate-rules.yaml` T5 -- unchanged; `part_answer` names it -- N1 (text).
- plan.json (gains optional `learned`): `gates.go::readPlan` -- N3 (one field); `gatePlan` -- unchanged; `runner.problems`, `save.go` -- N3, through `Plan`; `rows/testdata/briefs/record/plan.json` -- unchanged (no `learned` = none).
- `checks/<k>.md` (may gain a ```learned block): `gateCheck` (T3) -- N3; `blockAccount` -- N3, signature kept; `state.go::leftNotes` -- unchanged; `brief.go` names the path only -- unchanged; the final agent reads each checker file's end by text -- the block sits above ```targets.
- `stages.jsonl` rows `knowledge_written`, `knowledge_not_written` (new reason texts, N1 and NH), `debt` at T1 (N3), `running`/`resumed` claims (NH reads `choice`, `stage`; written by `claim` as today): `state.go::endNotes` and the debt print -- unchanged code.
Blind spots (critic.md, Review form and plan gate):
- Search over `dispatch.py::READER_ROOTS` less `RECORDS` (`forge/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`), r2: pattern `has no row yet|any other stage names|knowledge_written|knowledge_dropped|blockAccount|planLeft|answerCited|existingNotes|Her words stay word for word`, 48 hits in 15 files, all under `factory/` (positive control `knowledge|free_final`: 1254 in 225 files); every file is a reader above or its test. r3, case-insensitive over the repo: `nothing is saved as knowledge|only a checker is gone without|ended before its savers|func ended`, 15 files: `factory/` state.go, run.go, save.go, run_test.go, assignments.yaml (readers above) and journal.go, knowledge.go (their own `ended`, other functions: unchanged); the rest are records (owner-words, this draft, the quality draft and its Q7 review, the two t-10509LOQ reviews, the free-stages and NQ specs and reviews) -- unchanged. The pattern's `func ended` hit in state.go is its positive control.
- transitive: `measure/tools/arm.py` names no record file (Grep: 0; positive control `stage_session|knowledge`: 26); `forge/tools`, `.claude`, `.github`: 0; `forge/calibration.md`, `forge/mechanisms.json` name work.json/onboard.json in prose -- unchanged.
- built names: `questions/%d.json` (through `questionsOf`), `checks/%d.md` (through `readRecord`) -- unchanged.
- pinned values: "has no row yet" 2 hits (assignments, golden); "any other stage names" 2 (assignments, craft); `knowledge_written` count 2 in `TestStartRunsStages` and the ids KN-3, KN-4 in `TestEndPrintAndSaversRunOnce` (finding A) -- N1; "nothing is saved as knowledge" 1 (assignments) and "ended before its savers" in `TestEndingBeforeTheSavers` -- NH.
- prose out of scope: `forge/specs/20261218-project-knowledge-spec-part2.md` N4 and the t-10477LOQ reviews describe the both-lists saver; FACTORY 5 and 7 (the owner's document: the Lead's edits) -- records, not edited.
- stale base: environment check is outside this role's tools -- a tier with Bash is needed.

## 4. Forks (each with a recommendation)

F1 (decided by the Lead, (a)): an answer row from the first list of the asking stage citing it, else the first list citing it; every other row from the last list. Not taken: (b) the last list writes everything (the executor's reading survives only if the final carries it); (c) refuse a later row whose source an earlier stored row cites (a second fact from one file is lost).
F2. A `stop` after a stage asked. (a) RECOMMENDED: unchanged, a stopped request writes nothing (FACTORY 5 "дальше ничего не гейтится и не пишется"). (b) a stop runs the saver as NH does: a change of what her stop means, the owner's word.
F3 (decided by the Lead, (a)): N3 stands, after N1. Not taken: (b) defer N3 (planner and checker answer rows stay with the final, lost on routes `work` and `answer`); (c) one file per answer (the onboarding's rows would leave onboard.json).
Q1 (decided by the Lead, (a): hold with H; finding I). The owner answered H (W-659LOQ); NH fixes the led road in the same move. The parity node of option (b) is not needed.
F4 (NH, the dead last stage's save.json). DECIDED by the Lead 19.12.2026: (a), as W-659LOQ names every row citing her answers. (a) RECOMMENDED, written in NH: read its `knowledge`, write only her answers' rows by N1's rule -- W-659LOQ names every row citing her answers of this request, and a dead checker's block is read the same way (finding F). (b) do not read it: her answers to the last stage's own questions are lost, her words stay in the record; NH loses the S row of its test and the `save_note` edge.

## 5. Small choices closed by the designer
S1 the asker from `questions/<n>.json` `stage` via `questionsOf`, no new field (so no group); S2 lists and the last stage by exit predicates (AR-1); S3 an earlier list's unowned row: no row, a last-list unowned row: a refusal naming the owner; S4 `knowledge.Cited` exported, one parser; S5 no helper shared with `existingNotes` (other fields; named twin); S6 order N1 -> N3 -> NH, N1 and NH after N6; S7 a missing question or no `stage`: the first citing list owns, `Add` refuses there; S8 `factReason`'s exact-text check stays; S10 `leftover` flags a debt vs a dropped id, `planLeft` picks the row kind by the flag; S11 the ```learned block above ```targets; S12 NH's not-saved rows are `knowledge_not_written` (existing print), named by list and index, never text; S13 `goneWithout` at the last stage returns the position past the table, no new state row; S14 NH's path line is `planSteps` (save.json's `path` was never gated).

## 6. Contradictions found in the briefs
1-6 (r1, r2; in git 0d8c46da, each closed by N1 or N3): notes.md's askers vs the question files; the title vs the found pair 76/84; "superseded" vs no `supersedes`; FACTORY 7 vs `part_answer`; the onboarding's "final"; the t-10477LOQ F1 ruling.
7. Brief d509 puts N1 and NH after N6; N3 shares N6's files too and follows N1, so it is after N6 as well.
8. Finding I's parity node under H (b) is moot: the owner chose (c); NH closes Q1.
9. FACTORY 7 one home (r2 finding 8 a), text for the Lead, bullet "Знания в свободном запросе", after "...с областью (слово самого проекта) и без дублей.": "Каждую строку из вашего ответа пишет один раз этап, который спрашивал." Builders do not edit FACTORY.md.
10. Analog, not widened (another zone): FACTORY 7 "Ваши новые указания агент записывает сам ... обычным инструментом" lets a stage write a row through the knowledge CLI while it runs; a row written there and again in its closing file is caught only by the exact-text check (estimate, not verified: Grep `factory knowledge add` over `factory/data/assignments.yaml` and `factory/craft`).
11. Analog after NH: `without` at the dead final keeps her rows, a `stop` keeps none: F2 (b), the owner's call.

## 7. Reading trail and measured facts
- r1, whole: the brief; `factory/RULES.md`; notes.md; `free-stages.yaml`; `assignments.yaml`; `knowledge.go`; the project-knowledge spec; `free/save.go`; `free/ask.go`; in part: FACTORY 7, the R1 store, pk-r1-1 files, `run.go`, `free.go`, `state.go`, `next.go::lead`, `brief.go`, `gates.go`, tests, the craft page, `forge/siblings.md`, critic.md, READER_ROOTS.
- r2: the fix brief, the review, `save.go`, `run.go` (`overGate`, `split`, `problems`, `gate`, `left`, `planLeft`), `gates.go` (`leftover`, `droppedKnowledge`, `readPlan`, `blockAccount`), `state.go`, `save_test.go`, `part_without`, FACTORY 5 and 7.
- r3, read: brief d509 whole; the re-review whole; the review's findings; the ruling L-509LOQ; W-659LOQ (Read of `forge/owner-words.yaml`); `save.go` 1-310; `free.go` `launch`..`endRequest`, `resume`, `offeredAt`; `state.go` `ended`, `view`, `endNotes`; `run.go` `newRunner`..`stageGroups`, `saveOnce`, `entry`, `afterGate`..`readPlan`, `choicesFor`, `deadEnd`; `next.go::lead`, `leadOn`; `run_test.go` `TestRetryOnceThenDeadEnd`..`TestEndingBeforeTheSavers`, `TestEndPrintAndSaversRunOnce`, `TestTakeoverAtAKnowledgeOnlyGate`, row (d) of the takeover test; `assignments.yaml` `part_without` rows; P13 in `forge/PRINCIPLES.md`.
- r3, measured (Grep; r3 size 39.6 kB by the same count): `ended(s` one caller (`free.go::answerAt`); `endRow(` and `closeEnded(` one caller each (`endRequest`); `afterDeadEnd(` callers `run.go::entry`, `next.go::lead`; `nothing is saved as knowledge` over `factory/`: 1 (assignments; golden 0); `"without"` in `*_test.go`: ask_test 3, run_test 6, next_test 0 for `free_final` dead ends; `Knowledge`/`KnowledgeOK` fields in `gates.go::Plan`; the r3 blind-spot pattern (15 files); the draft's size by a byte-level Grep count (`(?s-u).`, multiline: r2 39013 bytes), to be confirmed by the Lead's `wc -c`.
- Not measured: the R1 rerun's cost and replies; the stale base; section 6 item 10; whether `next` prints anything new after the saver on the led road (it ends as after any last stage).
