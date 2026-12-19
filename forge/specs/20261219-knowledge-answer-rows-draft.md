# Spec draft: a rule from one answer is stored once (L-509LOQ, t-10509LOQ, r2, 19.12.2026)

designer: this file (draft r2 for Lead acceptance; no dispatch uses it before).
manifest-skip: test -- the brief says `test: none -- spec`; each node below carries its own test lines.
manifest-skip: carry -- `L-509LOQ -- skipped: draft r2 after critic t-10517LOQ` (brief d26).
Intent brief: `scratchpad/pk-1/dz1.brief.md` (r1); fix brief `scratchpad/pk-1/d26.brief.md` (r2). Review: `forge/specs/reviews/20261219-t-10509LOQ-knowledge-answer-rows-review.md` (critic t-10517LOQ). Non-goals kept: no semantic dedupe by a model or by text similarity in code; onboarding behaviour unchanged (W-651LOQ..W-654LOQ; L-512LOQ in work: the onboarding runs only its executor stage); no code in this task.

## Revision r2

`<finding> -> change -> section`; r2 touches section 1, so it is a full rewrite.
- 1 -> owner rule = Lead's call (a): the asking stage's list when it cites the answer, else the first list citing it; S7 folded in; the refusal names the owning stage; finding 1's input is an edge and a test row -> N1 items 3-4, edges, test; section 1; S1, S3, S7; F1.
- 2, 3, 4 -> N2 leaves the spec (Lead's call): section H carries the behaviour change, its price and the critic's three fixes; S9 dropped; axis 8 and N2's invariant and direction-of-error lines move to H -> 1, 2, H, 5.
- 5 -> plan.json `learned` problems are T1 leftovers written as `debt` rows, never a dead end, also on a takeover -> N3 item 1, edges, owns (`run.go`), test.
- 6 -> the onboard-route planner named as a seam; closed by L-512LOQ (W-653LOQ); no node -> axis 13, N3 edges.
- 7 -> readers of save.json, work.json, onboard.json, plan.json, `checks/<k>.md` listed; arm.py premise removed -> 3.
- 8 (a) -> proposed FACTORY 7 sentence -> 1, 6 item 9; (b) -> FACTORY 5's line goes into H; (c) -> `part_answer` is the one home, the craft line points to it, N3 drops the craft page -> N1 item 4, N3.
- 9 -> `TestCited` cut (`knowledge_test.go` leaves owns); N1's third row folded into `TestAbsoluteSourceStoredRelative`; the render row goes with H -> N1 test, H.

Nodes: N1 (one writing list per row) -> N3 (every asking stage writes its own answer rows). Serial: both write `save.go` and `assignments.yaml` (S6). N1 alone makes the duplicate impossible. H is not a node.
Proof run (both nodes): an R1 rerun on MyBooks (`measure/free-path/R1/card-pk.yaml`, `arm.py prepare --arm free+factory`, `launch`, `answer` rounds); success = 0 duplicate pairs among the rows it adds (the Lead's reading, no code dedupe) and 0 rows citing one `answer:<req>/<n>` written from two lists (a python read of `stages.jsonl` `knowledge_written`, `questions/<n>.json` `stage`, the closing files). Cost estimate 19.4 USD (pk-r1-1, notes.md); a rerun's questions may need new reply files (estimate, not verified).

## 0. What happened (measured, r1; the critic replayed it)

- `measure/free-path/R1/knowledge-after-pk.yaml`: 8 rows cite `answer:r-ee5eae6c/1` (KN-78..82, 85..87; Grep).
- pk-r1-1 `stages.jsonl` (`/home/user/mybooks-runs/pk-r1-1/.../r-ee5eae6c/`): every `knowledge_written` row comes after `free_final`'s gate row in one saver pass (rows 68-90), work.json `learned` first (KN-76..83), then save.json `knowledge` (KN-84..91, two exact repeats refused). Pairs, executor first: 76/84 (FOUND, `found:out/sources/graphql-attempt.txt`), 78/85, 79+80/86, 81/87 (answer 1), 83/88 (answer 2).
- Askers: `questions/1.json`, `2.json` `free_execute`; `3.json`..`5.json` `free_check`.
- Why: `save.go::save` stores both lists (N4 code review t-10477LOQ F1 ruling (a)); the duplicate check is `factReason`'s exact text; the final restated the executor's rows, which are not in the store while it runs.

## 1. Frame

### Variety walk (frame spec section 1, axes 1-13)
- axis 1 (language, commands): variety: none -- no language or command is read.
- axis 2 (surface), 3 (tests), 4 (readiness), 5 (sources), 6 (result place), 7 (stands), 10 (doc language), 12 (craft pages): variety: none -- a row's source, scope and text are stored as today; only which list a row is taken from changes.
- axis 8 (host): launched, led and solo roads reach the one saver (`run.go::saveOnce`) and the one T1 gate (`runner.gate`, which `next.go` also calls); N1 and N3 change only what the saver takes and what T1 leaves. The led road's `without` at the final's dead end errs today (critic's witness: `free: only a checker is gone without`); not changed here: section H and question Q1.
- axis 9 (stops, questions): an answer's asker is read from `questions/<n>.json` `stage` (written by `ask` from the open `stage_start` row); it decides which list owns the answer's rows when several cite it.
- axis 11 (check groups): N3 gives each checker group a list; group order is list order; the asking group's list owns its answer when it cites it.
- axis 13 (onboarding): unchanged; `saveOnboard` keeps its one list (`onboard.json`); N1 corrects the `part_answer` clause that names the final stage to the onboarding stage. Seam (finding 6): `ask.go::questionCap` lets `free_plan` ask on route onboard today; after N3 its text says plan.json `learned`, which `saveOnboard` does not read (today those rows are lost too: no final there). After L-512LOQ the planner does not run on route onboard (W-653LOQ); no node here.
narrows: none.

### Invariants touched and the change check each demands
- FACTORY 7 "... сохраняется с областью ... и без дублей" (bullet "Знания в свободном запросе") and "его пишет этап, который спрашивал" (bullet "Чужой текст", said of a permission). The spec generalizes the second to every row from her answer: proposed sentence for the Lead in section 6 item 9. Under rule (a) an asker with no list (before N3) or with no row leaves the answer to the first list citing it. Check: N1's first test; the proof run.
- RULES "One artifact, one writer" and siblings axis 1 ("a writer and a second writer of one store"): every stored row has one writing list. Check: N1's first test.
- RULES "A change finds its twins": twin `existing` already has one owner (`state.go::existingNotes`: save.json's list when it carries the key, else work.json's); N1 gives found rows the same rule. Walked: plan.json, work.json, `checks/<k>.md`, save.json, onboard.json, the collect path line: one writer each; no other field of two stages reaches a store. Analog outside this zone: section 6 item 10.
- RULES Continuity "Every field read has a producer": plan.json `learned` and the checker's ```learned block (N3) are produced by the `part_answer` text (its producer: N3's text, owned); "Every required list declares its empty outcome": both optional, absent = empty = none.
- RULES Contracts "A detector never reads ... wording": code reads sources, question numbers and stage ids only; no text is compared beyond today's exact-text check.
- RULES Universality "Closed variety lives in data": lists are found by the exit predicates of `factory/data/free-stages.yaml` rows (`ran`'s way), never by a stage name.
- RULES "Every fix goes to the root cause, with a case that fails without it": N1's first test replays R1's two pair classes and finding 1's case and fails on the base.
- RULES Changing the factory: the builder names these lines in each commit.

### Owners and classes of the checks added or altered
| check | node | owner | class |
|---|---|---|---|
| a row citing `answer:<this request>/<n>` is taken from the asking stage's list when it cites n, else from the first list in order citing n | N1, N3 | data (code) | xref |
| any other row (found, another request's answer) is taken only from the last list | N1 | judgment: the last stage keeps what lasts (P27), accepted by the Lead's proof run | judgment |
| plan.json `learned`, the checker's ```learned block: rows of the closing-file row form | N3 | data | shape |
| a bad plan.json `learned` row is a T1 leftover (`debt`), not a form problem | N3 | data | shape |

### Direction of error (functions that take a more consequential role)
- `questions/<n>.json` `stage` (advice for the answer turn, now a tie-break when two lists cite n). Wrong asker -> another citing list's rows kept; cost: her answer read by another stage that also cited it, shown in the last print ("kept from your answer n"). Adversarial: a hand-edited file (moves only which citing list wins); no `stage`, or no such question -> the first list citing n owns, and `Add` refuses "no question n" from there.
- The last list as the one writer of found rows (today both write). Wrong drop -> a lasting fact the executor found and the final left out is not stored; a later request finds it again; nothing of hers is lost. Wrong keep -> as today. Adversarial: an empty `knowledge` -> every found candidate dropped, every answer row still kept. Bias: the last stage judges what lasts (knowledge spec owners table).
- T1 over plan.json `learned` (N3, new). Wrong refusal -> one row not written, a debt line, planning goes on. Wrong pass -> the writer refuses the row alone, as at T2/T4. Never a dead end (finding 5).

### project differs / free agent (whole spec)
- project differs: n/a -- package-internal: the files, fields and row form are the factory's own record; nothing of the project is read or fixed; a row's text, source and scope stay the stage's reading.
- free agent: not worse. A free agent with notes would write a rule once in one place; here each row has one writing list. Outside a flow: the same saver and T1 run on the launched and agent-led roads.

## 2. Nodes

### N1: one writing list per row
owns: `factory/tools/free/save.go`, `factory/tools/free/save_test.go`, `factory/tools/free/run_test.go` (`TestStartRunsStages` pin only), `factory/tools/knowledge/knowledge.go` (`Cited`, `answerCited`), `factory/data/assignments.yaml` rows `free_final` and `part_answer`, `factory/craft/questions-to-person.md` (the "Her words stay word for word" line), `factory/tools/rows/testdata/briefs/golden.json` (the rendered `free_final` row).
Behaviour:
1. `knowledge.go`: `func Cited(source string) (task string, n int, ok bool)`, the one parser of `answerRe` (`answer:<task>/<n>`, n >= 1); `answerCited` calls it; `fromAnswer` stays the one yes/no test.
2. `save.go`: the knowledge rows become lists in order. `ran()`'s walk yields each list the route ran, in table order: the WorkForm row's work.json `learned`, the SaveForm row's save.json `knowledge` (read as today: `workFacts`, `saveFile`); each fact carries its list's index and stage id (the table row's id). The last list: the SaveForm list when save.json was read after its gate and carries the key `knowledge`; else the WorkForm list when the route ran T2 (the `existing` rule of `existingNotes`). The onboarding branch (`saveOnboard`) is unchanged: one list.
3. `save.go`, one function (name the builder's), before `knowledge(facts)`: `asked` = question number -> stage, from `questionsOf` (the one reader). A row whose source `Cited` reads with task = this request is an answer row of n; its owner list is the list of stage `asked[n]` when that list holds a row citing n, else the first list in order holding a row citing n (n not in `asked`, or a file without `stage`: the second clause). Every other row is owned by the last list. A row in its owner list goes on to `knowledge` as today (keys first, then facts; `factReason`; `Add`/`Set`; `Add` refuses a missing question as today). A row of the last list that it does not own (always an answer row) -> `knowledge_not_written` {reason "answer <n> already has its rows from <the owner list's stage label>; they are kept as that stage wrote them", row: its index}. A row of an earlier list that it does not own is a candidate for the last stage: not written, no row (S3). The `row` index stays the index in the lists taken in order (work.json rows, then save.json rows), as today.
4. Texts. `part_answer` becomes the one home of "who writes where" (finding 8 c).
   - `free_final`: the sentence "Each question under Questions asked through ask whose reply settles something lasting and has no row yet becomes a row citing answer:%(task_id)s/<n>, n being its number." becomes: "`knowledge` is what this request keeps besides the rows already written from her answers. The rows of `learned` in work.json are the executor's: an answer of this request that one of them cites has its rows, so you write no row for that answer; every other row there is a candidate: carry each lasting one over once, in its words or better ones, and leave out the rest. Each question under Questions asked through ask whose reply settles something lasting and that no row of `learned` cites becomes rows citing answer:%(task_id)s/<n>, n being its number: one rule, one row."
   - `part_answer`: "in work.json `learned` if you are the executor, in save.json `knowledge` if you are the final stage;" becomes "in work.json `learned` if you are the executor, in save.json `knowledge` if you are the final stage, in onboard.json `knowledge` if you are getting to know the project;" and the sentence "Only you write the rows of this answer, once; a later stage does not write them again." follows the list. The rest of the row stays.
   - `questions-to-person.md`, the line "Her words stay word for word ...": the clause from ": the executor in work.json `learned`" through "and the final stage writes the row." becomes ": the turn that hands you her answer names the file and field; only the stage that asked writes it, once." and "The runner stores it after the gate" becomes "The runner stores it after the last gate". The rest of the line stays.
edges:
- R1's answer pair (executor and final both cite answer 1, the executor asked) -> the executor's rows kept, each final row citing 1 refused with the line naming the executor's label.
- R1's found pair (76/84) -> only the final's row; the executor's found row is a candidate, not written, no row.
- finding 1: the planner asked q1 (no list in N1), the executor's `learned` cites 1, the final writes none (its text) -> the executor's row written; if the final writes one anyway -> refused naming the executor.
- two different rules from one answer in the owner list -> two rows (no merge by source; the exact-text check alone stays).
- the asker wrote no row of its answer -> the first list citing it owns (the final's rows kept); never both.
- an answer a checker asked (no list before N3), cited only by the final -> the final's rows, as today.
- a row citing an unasked n (or an old question file with no `stage`) -> the first list citing n owns it; `Add` refuses "no question n" from that list.
- another request's answer cited (`answer:<other>/<n>`) -> not an answer row of this request: the last list owns it.
- route `work` -> work.json is the only and last list: every row written as today (`TestWorkLearnedAndAnswerRoute` green unchanged).
- route `answer` -> no list, `closeAnswer` as today.
- save.json unreadable after its gate -> its note as today; work.json is the last list.
- save.json read without the key `knowledge` -> work.json is the last list.
- onboarding -> `saveOnboard` unchanged; one list.
- a takeover after the saver -> the `saved` row as today (`saveOnce`).
project differs: n/a -- package-internal (section 1). free agent: as section 1.
test (strongest first):
- `save_test.go::TestOneWriterPerRow`: route work_checked; question 1 asked by the WorkForm row's stage, question 2 by the CheckForm row's stage, question 3 by the PlanForm row's stage (stage ids read from `shipped(t)` by predicate); work.json `learned`: A (answer 1), B (another rule of answer 1), D (answer 3), F (found README.md); save.json `knowledge`: A' (A reworded, answer 1), F' (F reworded, same place), C (answer 2), G (found, new) -> written A, B, D, F', C, G (6); one `knowledge_not_written` naming the WorkForm row's label for A'; no row for F. On the base it writes 8 and fails.
- `TestAnsweredFactSaved` on the rule (question 1 asked by the planner, `answered`): work.json rows citing 1 -> written, citing 9 -> "no question 9"; save.json's row citing 1 -> refused with the owner line naming the executor (today "the same text"); counts unchanged (1 written, 2 refused).
- `TestAbsoluteSourceStoredRelative` extended (save.json without `knowledge`): `answered`, and work.json `learned` gains a row citing answer 1 -> it is written beside the two found rows.
- `run_test.go::TestStartRunsStages`: the pinned count of `knowledge_written` becomes 1 (the happy fixture's executor row is a found candidate; the critic reproduced 2 -> 1).
DoD: `cd factory && go test ./tools/free/ ./tools/knowledge/ ./tools/rows/ && go run ./cmd/factory rows && go run ./cmd/factory pages_check`; Grep `has no row yet` over `factory/` = 0 (positive control: the same Grep finds `Questions asked through ask`); Grep `the executor in work.json` over `factory/craft` = 0 (positive control: the same Grep finds `Her words stay word for word`); the commit names the invariants of section 1; the Lead runs the four Go CI jobs.
estimate: about 45 nonblank code lines (save.go about 40, knowledge.go about 5), tests about 80.

### N3: every asking stage writes its own answer rows (F3)
owns: `factory/tools/free/gates.go` (T3 block, the block reader, the T1 `learned` leftovers), `factory/tools/free/run.go` (`problems`, `left`, `planLeft`), `factory/tools/free/save.go` (two more lists), `factory/data/assignments.yaml` rows `part_answer`, `free_plan` (one form line) and `free_final` (N1's sentence), `factory/tools/rows/testdata/briefs/golden.json`, tests `gates_test.go`, `save_test.go`, `run_test.go` (one row of the T1 leftover table), one new stub and plan file under `factory/tools/free/testdata/` (names the builder's).
Behaviour:
1. plan.json gains an optional `learned`: rows of the closing-file form citing answers to the planner's own questions (absent or empty = none; `readPlan` reads named keys and ignores it). Its problems are T1 leftovers, never form problems (finding 5): `runner.problems` for the PlanForm row computes `knowledgeRowProblems(root, list(doc["learned"]), name, "learned")` once the plan is read, before the store reads (an unreadable store does not hide them), and returns each as a leftover flagged debt (S10) beside `droppedKnowledge`'s. They join the one gate return (`texts`); after it `planLeft` writes a `debt` row {stage, group, problem, line: label + ": " + problem} per flagged leftover (the row `left` writes for T2-T4) and a `knowledge_dropped` row per dropped id; form problems alone make the dead end. `left`'s takeover skip for PlanForm counts the rows of both kinds after the gate row (written in `know` order), and `split` keeps them leftovers (recomputed by `problems`).
2. A checker's file `checks/<k>.md` may hold one ```learned block, a JSON list of the same rows, closed by a ``` line, above its ```targets block. `blockAccount` becomes one reader of the last ```<name> block (`targets` and `learned`); T3 checks a present block with `knowledgeRowProblems`; an unclosed or non-list block is a problem ("a ```learned block holds a JSON list of rows and ends with a ``` line"), a T3 debt as every T3 problem; absent is none.
3. `save.go`: the lists in order become plan.json `learned` (PlanForm row), work.json `learned`, each checker group's block in group order (CheckForm row), save.json `knowledge`. N1's owner rule is unchanged. The last list: the SaveForm list (N1's condition), else the WorkForm list when T2 ran, else the PlanForm list (route `answer`: the planner's answer rows are written before `closeAnswer`; today they are lost).
4. Texts (`part_answer` stays the one home): its "any other stage names the answer and its meaning in its reply, and the final stage writes the row" becomes "in plan.json `learned` if you are the planner, in a ```learned block of your checks file, above its ```targets block, if you are a checker (a JSON list of such rows, closed by a ``` line)"; `free_plan`'s plan form gains the line ` "learned": [<rows from her answers to your own questions, as the answer turn says; empty when none>],`; `free_final`'s N1 sentence names "the rows of `learned` in plan.json and work.json and of the checkers' ```learned blocks". The craft line is not touched (it points to the answer turn since N1).
edges:
- the checker cites its answer 3 and the final too -> the checker's row kept, the final's refused naming the checker's label.
- checker group 2 citing group 1's answer, group 1 cites it too -> group 1's list owns it (the asker).
- an executor in rework cites a checker's answer the checker also cites -> the checker's list owns; the executor's row is a candidate (the answer keeps its rows).
- the planner asked q1 and wrote no `learned` row, the executor cites 1 -> the executor's row (first list citing).
- a found row in a planner or checker list -> owned by the last list: a candidate, never written from there.
- plan.json `learned` with a bad row -> one `debt` row, planning goes on, the row is refused again alone by the writer at the saver; `learned` not a list -> one debt ("`learned` must be a list of rows"), never a dead end; a takeover over that gate row writes no second debt and no dead end.
- route `answer` with plan.json `learned` citing the planner's answer -> written, then `closeAnswer`.
- `without` at the final's dead end -> as today (section H): the launched road ends `done` without the saver.
- route onboard: `saveOnboard` does not read plan.json `learned` (seam, axis 13; closed by L-512LOQ, W-653LOQ).
- a ```learned block before ```targets or after it -> both read by name; two ```learned blocks -> the last one, as `targets`.
project differs: n/a -- package-internal. free agent: every stage that asked keeps its own reading of her answer, as a free agent's notes would.
test (strongest first):
- `save_test.go`: checked route, question 3 asked by the CheckForm row, checker 1's block cites 3, save.json cites 3 -> the checker's row written, the final's refused naming the checker's label.
- `run_test.go`, the T1 leftover table (`knowledge_dropped` rows, part B N4a): a stub plan whose `learned` row has no scope -> one `debt` row, the request `done`, no `dead_end`.
- `gates_test.go` rows: T3 block unclosed, not a list, valid.
- route `answer`: plan.json `learned` citing the planner's answer -> written.
DoD: `cd factory && go test ./tools/free/ ./tools/rows/ && go run ./cmd/factory rows && go run ./cmd/factory pages_check`; Grep `any other stage names` over `factory/` = 0 (positive control: the same Grep finds `if you are the executor`); the Lead runs the four Go CI jobs.
estimate: about 50 nonblank code lines, tests about 70.

## H. Held for the owner: `without` at the final's dead end (r1's N2)

Not a node of this spec (Lead's call on findings 2-4 and 8 b): it changes what `without` at the final means for her, so the Lead takes it to the owner. N1 and N3 stand without it.
- Today, measured from the carriers: FACTORY 5 ("Один перезапуск"): "для сохранения -- выводятся пути записи и долги"; `part_without` `free_final`: "(without) End without the last stage. The factory: nothing more. You: the record paths and debts are printed; nothing is saved as knowledge. The result: in the record, not in its final form." Launched road: `free.go::answerAt` with `ended` true ends through `endRow`'s `done`, no saver (critic, code traced). Led road: an error, `free: only a checker is gone without` (critic's witness run, review Trail): a state with no working way out on that road.
- Proposed change: `without` there runs the saver over the lists the earlier stages wrote (N1's rule with work.json, after N3 also plan.json and the checkers' blocks, as the last list), then `done`, on every road; the text becomes "The factory: it keeps as knowledge what the stages before it wrote, unjudged by the last stage. You: the record paths and debts are printed." and FACTORY 5's line gains "и сохраняются знания, записанные прежними этапами".
- Price: about 25 code lines, tests about 60; owns `free.go` (`answerAt`, `endRow`), `state.go` (`ended` removed, `view`), `run.go::goneWithout`, `save.go`, `part_without` `free_final`, `save_test.go`, `state_test.go`, `run_test.go`, `next_test.go`; FACTORY 5's text is the owner's. The critic's fixes are part of it: the switch is "the SaveForm stage was gone `without`" (a claim row with choice `without` on that stage after its last `stage_start`), never "its gate passed" (a T4 debt would drop the final's whole list; the `saver` fixture writes no gate row); with no save.json the saver takes `planSteps` and never `saveFile` (no false note, the request closed); `state.go::view` takes the same predicate (no dead final's half answer in the end print); the render row goes into `TestRetryOnceThenDeadEnd`'s table.
- Options: (a) the owner agrees -> the node above, after N3. (b) the owner keeps "nothing is saved" -> no meaning change; the led-road error stays a defect either way (Q1).
- Owner's answer 19.12.2026 (W-659LOQ), option (c) of the Architect (`forge/specs/reviews/20261219-architect-queue-2.md`, L-509LOQ): at `without` on the last stage the saver writes only the rows that cite her answers of this request (`fromAnswer` with this request's id), on every road; found rows are not saved and the end print names them as not saved; the proposed change above is narrowed to that. The node is built after N3, with the critic's three fixes of this section, and it fixes the led road's error (Q1) in the same move. The `without` text of the last stage becomes: "The factory: it keeps as knowledge the rows written from your answers in this request; what the stages found is not saved. You: the record paths and debts are printed." FACTORY 5's line gains the same meaning (the Lead's edit of FACTORY.md under W-659LOQ).

## 3. Readers of every touched file

The brief's readers line: `forge/specs/20261219-knowledge-answer-rows-draft.md: 0 outside owns` -- answered: this draft is a record, read by the Lead and the builders. The lines below are the designer's Grep for the files the nodes change and the record files whose rows they take.
Code and data files:
- `factory/tools/free/save.go` (N1, N3): `run.go::saveOnce` -- unchanged; `onboard_test.go` (`saveOnboard`) -- unchanged; `save_test.go` -- changes in N1, N3; `run_test.go::TestStartRunsStages` pinned count 2 -- changes in N1; `state.go::endNotes` reads `knowledge_written`/`knowledge_not_written` (`reason`, `answer`, `line`) -- unchanged (no new field).
- `factory/tools/knowledge/knowledge.go` (N1): `answerCited` -- changes in N1; `free/answers.go` (a comment naming `answerCited`) -- unchanged; `free/save.go` new reader of `Cited` -- N1; `cli.go`, `keys.go` -- unchanged; `knowledge_test.go` -- unchanged (finding 9).
- `factory/tools/free/run.go` (N3: `problems`, `left`, `planLeft`): `runner.gate` (launched road and `next.go`) and `overGate`/`split` (takeover) -- the one path, changes in N3; `onboard_test.go` and `run_test.go` call `problems` -- the onboard branch unchanged, the T1 table row added in N3; `state.go` reads `knowledge_dropped` (the "dropped:" print) -- unchanged, `debt` rows print as every debt.
- `factory/tools/free/gates.go` (N3): `blockAccount` readers T3 and `state.go::leftNotes` -- unchanged through the one block reader; `knowledgeRowProblems` readers T2, T4, `onboard.go::gateOnboard` -- unchanged; `gates_test.go` -- changes in N3.
- `factory/data/assignments.yaml` rows `free_final`, `part_answer` (N1, N3), `free_plan` (N3): `free/brief.go` and `ask.go::partAnswer` render them -- unchanged (no slot added or removed); `rows/testdata/briefs/golden.json` (`free_final`, 1 hit of "has no row yet") -- changes in N1, N3; `go run ./cmd/factory rows` -- unchanged; records quoting the old texts (`forge/specs/*project-knowledge*`, reviews) -- records, unchanged.
- `factory/craft/questions-to-person.md` (N1): `factory/data/craft-pages.yaml` row (id, file, read_when; no hash) -- unchanged; the copy into each request's `pages/` -- unchanged; `pages_check` -- in the DoD; no test pins the line (r1 Grep of `questions-to-person|in its reply|work.json \`learned\`` over `*_test.go`: 0; positive control `"free_final"`: 9).
Record files (finding 7; Grep `save\.json|work\.json|onboard\.json` over `factory/tools` non-test, plus `plan\.json` and `checks/` over `factory/tools/**/*.go`):
- save.json (form unchanged): `gates.go::gateSave` (T4) -- unchanged; `save.go::saveFile`/`saveSteps` -- N1 (lists); `state.go::view` (`answer`, `questions_open`, by presence) and `existingNotes` -- unchanged; `factory/data/gate-rules.yaml` (T4 row `over: save.json`) -- unchanged.
- work.json (form unchanged): `gates.go::gateWork` (T2) -- unchanged; `save.go::workFacts` -- N1; `state.go::leftNotes`, `existingNotes` -- unchanged; `brief.go::results` (top folders) -- unchanged; `gate-rules.yaml` T2 row -- unchanged; the final agent, a new reader of `learned` by text -- N1 item 4 (the final's brief already names work.json: golden.json "in `targets` of `work.json`").
- onboard.json: `onboard.go::gateOnboard`, `runner.onboardRefs`, `save.go::saveOnboard`, `gate-rules.yaml` T5 row -- unchanged; `part_answer` names it to the onboarding stage -- N1 (text; the stage already writes there).
- plan.json (gains optional `learned`, N3): `gates.go::readPlan` (named keys; ignores the new one) and `gatePlan` -- unchanged; `runner.problems` -- N3; `save.go` -- N3; `rows/testdata/briefs/record/plan.json` -- unchanged (no `learned` = none).
- `checks/<k>.md` (may gain a ```learned block, N3): `gateCheck` (T3) -- N3; `blockAccount` -- N3; `state.go::leftNotes` -- unchanged (reads `targets` by name); `brief.go` names the path only (it reads `checks/<k>.said.md`, another file) -- unchanged; the final agent reads each checker file's end by text -- the block sits above ```targets (N3 item 2).
- `stages.jsonl` rows `knowledge_written`, `knowledge_not_written` (new reason text), `debt` at T1 (N3): `state.go::endNotes` and the debt print -- unchanged code.
Blind spots (critic.md, Review form and plan gate):
- Search over `dispatch.py::READER_ROOTS` less `RECORDS` (roots `forge/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`): pattern `has no row yet|any other stage names|knowledge_written|knowledge_dropped|blockAccount|planLeft|answerCited|existingNotes|Her words stay word for word`, 48 hits in 15 files, all under `factory/` (forge less specs, owner-words and worklist: 0, positive control `knowledge|free_final` same glob: 1254 in 225 files; `measure/tools`: 0; `.claude`: 0); every file is a reader above or a test of one.
- transitive readers: `measure/tools/arm.py` names no record file (Grep `save\.json|work\.json|onboard\.json` over `measure/tools`: 0; positive control `stage_session|knowledge`: 26 in arm.py); `forge/tools`: 0; `.claude`: 0; `.github`: 0; `forge/calibration.md` and `forge/mechanisms.json` name work.json/onboard.json in prose (a measuring recipe, a cost line) -- unchanged.
- built names: `questions/%d.json` (read only through `questionsOf`), `checks/%d.md` (through `readRecord`) -- unchanged.
- pinned values the draft changes: "has no row yet" 2 hits (assignments, golden), "any other stage names" 2 (assignments, craft), the `knowledge_written` count 2 in `run_test.go` 1 hit.
- prose out of scope: `forge/specs/20261218-project-knowledge-spec-part2.md` N4 and the t-10477LOQ reviews describe the both-lists saver: records, not edited; the F1 ruling (a) is the carrier this draft revises (section 6 item 7).
- stale base: environment check is outside this role's tools -- a tier with Bash is needed (the critic: b4a17251 is origin/main not measured either).

## 4. Forks (questions to the Lead, each with a recommendation)

F1. Which list writes a row -- the Lead's call (a) as finding 1 refined it: an answer row of this request from the asking stage's list when it cites the answer, else from the first list in order that cites it; every other row from the last list (N1). Recorded options: (b) the last list alone writes everything, earlier lists are candidates: the executor's reading of her answer survives only if the final carries it (the N4 review's F1 failure); (c) the saver refuses a later list's row whose source an earlier stored row cites: a restatement under another source passes, a second fact from one file is lost.

F2. A `stop` after a stage asked. (a) RECOMMENDED (critic: fit): unchanged, a stopped request writes nothing (`saveOnce`; FACTORY 5 "дальше ничего не гейтится и не пишется"); her words stay in the record. (b) A stop runs the saver over the lists read so far: a change of what her stop means, the owner's word.

F3. N3 in this spec -- the Lead's call: N3 stands (a), after N1. Recorded options: (b) defer N3: the final writes the planner's and checkers' answer rows as today, and on routes `work` and `answer` (no final) those rows are lost as today; (c) one file per answer, `questions/<n>.rows.json`, for every asking stage: one road without per-stage forms, but the onboarding's answer rows would leave `onboard.json`, against the non-goal.

Q1 (open after the Lead's calls). The led road's `without` at the final's dead end errs today (critic's witness), whatever the owner says on H. (a) RECOMMENDED: hold it with H, since the owner's answer decides what that road's end does (saver or not) and one node then fixes both roads; cost: the led road keeps its error until the owner answers. (b) A parity node now: the led road ends `done` as the launched road does (nothing saved, no meaning change; `goneWithout` for the SaveForm row, about 5 lines and one `next_test.go` row); cost: if the owner says (a) on H, the same lines change again.

## 5. Small choices closed by the designer
- S1 The asker of an answer is read from `questions/<n>.json` `stage` through `questionsOf`; no new field.
- S2 Lists are found by the exit predicates of the table rows, as `ran` does (AR-1); no stage name in code.
- S3 A row of an earlier list that is not its owner's is a candidate: not written, no row (the last stage's judgment); a row of the last list that another list owns gets a `knowledge_not_written` row naming the owner's label.
- S4 `knowledge.Cited` is exported and `answerCited` uses it: one parser of the answer form (RULES "A fact with a reader function is read only through it").
- S5 No shared helper with `existingNotes`: different fields; the rule is the same and named as the twin.
- S6 Order N1 -> N3: shared `save.go`, `assignments.yaml`, `golden.json`.
- S7 A row citing a question that does not exist, or an old question file without `stage`: no asking list; the first list citing n owns it and `Add` refuses "no question n" there.
- S8 `factReason`'s exact-text check stays (a row equal to a live row of an earlier request).
- S9 dropped in r2 (its reader was N2).
- S10 `leftover` gains a flag telling a debt (T1 `learned`) from a dropped id, so `planLeft` picks the row kind by the flag, never by `what`'s text.
- S11 The checker's ```learned block sits above its ```targets block (the final reads the file's end for the looks unmade).

## 6. Contradictions found in the brief
1. notes.md says the questions were asked by the "planner and checkers"; the question files say 1-2 `free_execute`, 3-5 `free_check`.
2. The title "a rule from one answer" is narrower than the data: 76/84 is a found pair; both are covered.
3. The brief's "superseded only by the same stage": closing-file rows carry no `supersedes` (knowledge spec S13); the draft prevents the second write.
4. r1 had no readers list; r2's carries one line for this draft (section 3).
5. FACTORY 7 has the asker write her answer's meaning; `part_answer` and the craft page give it to the final for every stage but the executor (N4 r4 F1). N1 keeps the executor, N3 all.
6. `part_answer` tells the onboarding stage the final writes its row; it has no final (N1 item 4).
7. The t-10477LOQ F1 ruling (a) (both lists) caused the duplicates; F1 replaces it.
8. The led road's `without` at the final errs (critic's witness): H, Q1.
9. FACTORY 7 one home (finding 8 a), proposed text for the Lead (the owner's document): bullet "Знания в свободном запросе", after "...с областью (слово самого проекта) и без дублей.": "Каждую строку из вашего ответа пишет один раз этап, который спрашивал." Builders do not edit FACTORY.md.
10. Analog, not widened (Fix the class: another zone): FACTORY 7 "Ваши новые указания агент записывает сам ... обычным инструментом" lets a stage write a row through the knowledge CLI while it runs; a row written there and again in its closing file is caught only by the exact-text check. Whether any stage text sends a stage to the CLI for her answer was not measured (estimate, not verified: Grep `factory knowledge add` over `factory/data/assignments.yaml` and `factory/craft`).

## 7. Reading trail and measured facts
- r1, read whole: the brief; `factory/RULES.md`; notes.md; `factory/data/free-stages.yaml`; `factory/data/assignments.yaml`; `knowledge.go`; `forge/specs/20261218-project-knowledge-spec.md`; `free/save.go`; `free/ask.go`. Read in part: FACTORY 7; the R1 store events 75-91; pk-r1-1 `stages.jsonl`, `work.json`, `save.json`; `run.go`, `free.go`, `state.go`, `next.go::lead`, `brief.go`, `gates.go`, `save_test.go`, `run_test.go`; the N4 code review F1; the craft page; `craft-pages.yaml`; `forge/siblings.md`; critic.md readers lines; dispatch.py READER_ROOTS.
- r2, read: the fix brief d26; the review whole; `save.go` `save`..`saveSteps`; `run.go` `overGate`, `split`, `problems`, `unknownScopes`, `texts`, `gate`, `left`, `planLeft`; `gates.go` `leftover`, `droppedKnowledge`, `gatePlan`, `readPlan` (head), `blockAccount`; `state.go` `knowledge handed` lines; `save_test.go` `saver`..`TestWorkLearnedAndAnswerRoute`; the craft line; `part_answer`, `part_without` `free_final`; FACTORY 5 "Один перезапуск" and FACTORY 7 bullets.
- r2, measured (Grep): the `free_final` sentence (1 hit, assignments); record-file readers over `factory/tools` non-test (gates, save, state, brief, onboard); `gate-rules.yaml` over-lists (work.json+plan.json, save.json, onboard.json); `plan.json` over code roots (50 hits in 11 files; worklist.py names another plan.json); `checks/` readers (gates, state, brief, feed: `.said.md`); the blind-spot pattern (48 hits, 15 files); `runner.gate` shared by `next.go`; `questionCap` lets `free_plan` ask on route onboard.
- Not measured: the R1 rerun's cost and replies (estimates); the stale base; section 6 item 10. `run.go`'s line numbers moved between two of my reads (another session edits the tree); references here are by name.
