# Spec draft: a rule from one answer is stored once (L-509LOQ, t-10509LOQ, 19.12.2026)

designer: this file (draft for Lead acceptance; no dispatch uses it before).
manifest-skip: test -- the brief says `test: none -- draft`; each node below carries its own test lines.
manifest-skip: carry -- `L-509LOQ -- skipped: designer draft` (brief).
Intent brief: `scratchpad/pk-1/dz1.brief.md` (task t-10509LOQ). Non-goals kept: no semantic dedupe by a model or by text similarity in code; no change to the onboarding route (L-512LOQ in flight: the onboarding runs its executor stage only).
Nodes: N1 (the fix: one writing stage per row) -> N2 (a cut final keeps what the stages wrote) -> N3 (every asking stage writes its own answer rows). Serial: all three write `factory/tools/free/save.go` and `factory/data/assignments.yaml` (S6). N1 alone makes the duplicate impossible; N2 and N3 answer the brief's cut edge (forks F2, F3).
Proof run (all nodes): an R1 rerun on MyBooks, `measure/free-path/R1/card-pk.yaml` (the onboarding store, `factory_mode: live`), `arm.py prepare --arm free+factory`, `launch`, `answer` rounds; success = 0 duplicate pairs among the rows the run adds (the Lead reads each added row against the others: a judgment, no code dedupe), and mechanically 0 rows citing one `answer:<req>/<n>` written from two stages' lists (a python read of `stages.jsonl` `knowledge_written` rows, `questions/<n>.json` `stage`, `work.json`, `save.json`). Cost estimate 19.4 USD (pk-r1-1, notes.md); the reply files `R1/answers/reply-pk-<n>.md` were written for pk-r1-1's questions, so a rerun's questions may need new replies (estimate, not verified).

## 0. What happened (measured)

- Store `measure/free-path/R1/knowledge-after-pk.yaml`: 8 rows cite `answer:r-ee5eae6c/1` (KN-78, 79, 80, 81, 82, 85, 86, 87; Grep content of the file, 8 lines) -- the brief's fact holds.
- Who wrote them: `stages.jsonl` of `/home/user/mybooks-runs/pk-r1-1/.../free/r-ee5eae6c/` has every `knowledge_written` row after `free_final`'s gate row (one saver pass, lines 68-90). The saver's list is work.json `learned` (9 rows: KN-76..83 and the `area:returns` refusal, row 8) then save.json `knowledge` (rows 9-22: KN-84..91, two exact repeats refused "the same text", five `area:returns` refusals). So in each pair the first row is the executor's (work.json `learned`), the second the final stage's (save.json `knowledge`): 76/84 (a FOUND pair, `found:out/sources/graphql-attempt.txt`), 78/85, 79+80/86, 81/87 (answer 1), 83/88 (answer 2).
- Who asked: `questions/1.json`, `2.json` `"stage":"free_execute"`; `3.json`..`5.json` `"stage":"free_check"` (Grep -o over the record).
- Why: `save.go::save` stores both lists by the N4 code review's F1 ruling (a) (`forge/specs/reviews/20261219-t-10477LOQ-n4-code-review.md` F1: "the saver also reads `learned` on every route where T2 ran ... the duplicate check holds"); the duplicate check is `factReason`'s exact text only. `free_final`'s text asks a row for each answered question that "has no row yet", but the executor's rows are not in the store while the final runs (one saver pass after the last gate), and the final restated the executor's found and answer rows in its own words.

## 1. Frame

### Variety walk (frame spec section 1, axes 1-13)
- axis 1 (language, commands): variety: none -- no language or command is read.
- axis 2 (surface), 3 (tests), 4 (readiness), 5 (sources), 6 (result place), 7 (stands), 10 (doc language), 12 (craft pages): variety: none -- a row's source, scope and text are stored as today; only which stage's list a row is taken from changes.
- axis 8 (host): launched, led and solo roads reach the one saver; N2 makes `without` on the last stage one path on every road (today the launched road ends the request without the saver and the led road reaches `goneWithout`'s "only a checker is gone without" -- read from `free.go::answerAt` and `run.go::goneWithout`, estimate, not run).
- axis 9 (stops, questions): the owner of an answer's rows is the stage that asked it, read from `questions/<n>.json` `stage` (written by `ask` from the open `stage_start` row).
- axis 11 (check groups): N3 gives each checker group a list; one answer's rows are taken from the first list, in table and group order, of the asking stage that cites it.
- axis 13 (onboarding): unchanged; the onboarding route keeps its one list (`onboard.json`), `saveOnboard` is not touched; one text clause of `part_answer` that named the final stage to the onboarding stage is corrected (N1 item 4).
narrows: none.

### Invariants touched and the change check each demands
- FACTORY 7 "Новое знание из запроса сохраняется ... без дублей" and "его пишет этап, который спрашивал": one writing stage per row (N1), the asking stage for its answer (N1, N3). Check: N1 test `TestOneWriterPerRow`; the proof run.
- RULES "One artifact, one writer" and siblings axis 1 ("a writer and a second writer of one store"): every stored row has one writing stage. Check: N1 test.
- RULES "A change finds its twins": twin `existing` (work.json and save.json) already has one owner: `state.go::existingNotes` reads save.json's list when that file carries the key, else work.json's; N1 gives found rows the same rule. Walked: plan.json (one writer, the planner; the executor reports plan changes in work.json `changed_in_plan`, it does not edit plan.json), work.json (the executor), `checks/<k>.md` (its checker group), save.json (the final), onboard.json (the onboarding stage), the collect path line (the runner). No other field of two stages reaches a store.
- RULES Continuity "Every field read has a producer": plan.json `learned` and the checker's ```learned block (N3) are produced by the `part_answer` text; "Every required list declares its empty outcome": both optional, absent = empty = none.
- RULES Contracts "A detector never reads ... wording": code reads sources, question numbers and stage ids only; no text is compared beyond today's exact-text check.
- RULES Universality "Closed variety lives in data": the lists are found by the exit predicates of `factory/data/free-stages.yaml` rows (`ran`'s way), never by a stage name.
- RULES Identity "Every state ... has a sanctioned way out": N2 gives `without` at the last stage's dead end one working road on led and solo (check: N2 led-road test).
- RULES "Every fix goes to the root cause, with a case that fails without it": N1's first test replays R1's two pair classes and fails on the base.
- RULES Changing the factory: the builder names these lines in each commit.

### Owners and classes of the checks added or altered
| check | node | owner | class |
|---|---|---|---|
| a row citing `answer:<this request>/<n>` is taken only from the first list of the stage that asked n that cites n, else from the last list | N1 | data (code) | xref |
| any other row (found, another request's answer) is taken only from the last list | N1 | judgment: the last stage keeps what lasts (P27), accepted by the Lead's proof run | judgment |
| the last stage's list counts only after its gate passed | N2 | data | presence |
| plan.json `learned`, the checker's ```learned block: rows of the closing-file row form | N3 | data | shape |

### Direction of error (functions that take a more consequential role)
- `questions/<n>.json` `stage` (advice for the answer turn, now a gate on whose rows are kept). Wrong owner -> the asking stage's rows refused while another's are kept; cost: one meaning read by a second stage, still shown in the last print ("kept from your answer n"). Adversarial inputs: a hand-edited question file (the record is the agent's to break; it only moves which stage's reading is kept); an old question file with no `stage` -> no list matches, the last list owns (declared default, S7); a row citing a question that does not exist -> treated as a non-answer row, so the writer's "no question n" refusal still names it when the last list holds it.
- The last list as the one writer of found rows (today both lists write). Wrong drop -> a lasting fact the executor found and the final left out is not stored; cost: a later request finds it again; nothing of hers is lost (her answers follow the asker rule). Wrong keep -> as today. Adversarial: a final that writes an empty `knowledge` -> every found candidate dropped, every answer row of the executor still kept. Chosen bias: the last stage judges what lasts (the knowledge spec's owners table: "lasting, not a result of this request" is the final stage's judgment).
- The T4 gate row as the switch between lists (N2). A gate row that cannot be read counts as not passed (overGate's reading: a gate never passes on an unknown) -> the earlier list is kept; cost: rows the final would have judged, kept unjudged.

### project differs / free agent (whole spec)
- project differs: n/a -- package-internal: the files and fields (`work.json` `learned`, `save.json` `knowledge`, `plan.json` `learned`, the ```learned block, `onboard.json` `knowledge`) and the row form are the factory's own record; nothing of the project is read or fixed; a row's text, source and scope stay the stage's reading of the project and of her words.
- free agent: not worse. A free agent keeps no memory between sessions; one that kept notes would write a rule once in one place. Here each row has one writing stage, so a later request reads each rule once. Outside a flow: the same saver runs for the free request's launched road and its agent-led road (led, solo); N2 makes the agent-led `without` reach it.

## 2. Nodes

### N1: one writing stage per row
owns: `factory/tools/free/save.go`, `factory/tools/free/save_test.go`, `factory/tools/free/run_test.go` (`TestStartRunsStages` pin only), `factory/tools/knowledge/knowledge.go` (`Cited`, `answerCited`), `factory/tools/knowledge/knowledge_test.go` (one test), `factory/data/assignments.yaml` rows `free_final` and `part_answer`, `factory/craft/questions-to-person.md` (the "Her words stay word for word" line), `factory/tools/rows/testdata/briefs/golden.json` (the rendered `free_final` row).
Behaviour:
1. `knowledge.go`: `func Cited(source string) (task string, n int, ok bool)`, the one parser of `answerRe` (`answer:<task>/<n>`, n >= 1); `answerCited` calls it; `fromAnswer` stays the one yes/no test.
2. `save.go`: the knowledge rows become lists, not one list. `ran()`'s walk yields, in table order, each list the route ran: the WorkForm row's work.json `learned`, the SaveForm row's save.json `knowledge` (read as today: `workFacts`, `saveFile`); each fact carries its list's index and stage id (the table row's id). The last list is the SaveForm list when save.json was read after its gate and carries the key `knowledge`, else the WorkForm list (the `existing` rule of `existingNotes`). The onboarding branch (`saveOnboard`) is unchanged: one list.
3. `save.go`, one function (name the builder's) chooses the rows to write, before `knowledge(facts)`: `asked` = question number -> stage, from `questionsOf` (the one reader). For each row: `Cited(source)` with task = this request and n in `asked` -> its owner list is the first list, in list order, whose stage is `asked[n]` and which holds a row citing n; when none, the last list. Every other row's owner is the last list. A row in its owner list goes on to `knowledge` as today (keys first, then facts; `factReason`'s checks; `Add`/`Set`). A row of the last list that is not its owner's -> `knowledge_not_written` {reason "answer <n> is written by <the asking stage's label>, the stage that asked it; its rows are kept as that stage wrote them", row: its index}. A row of an earlier list that is not its owner's is a candidate for the last stage: not written, no row (S3). The `row` index stays the index in the lists taken in order (work.json rows, then save.json rows), as today.
4. Texts (`assignments.yaml`):
   - `free_final`: the sentence "Each question under Questions asked through ask whose reply settles something lasting and has no row yet becomes a row citing answer:%(task_id)s/<n>, n being its number." becomes: "`knowledge` is what this request keeps besides the rows the asking stages wrote from her answers. The rows of `learned` in work.json are the executor's: one that cites an answer of this request is kept as it stands, so you write no row for that answer; every other one is a candidate: carry each lasting one over once, in its words or better ones, and leave out the rest. Each question under Questions asked through ask whose reply settles something lasting and that no row of `learned` cites becomes rows citing answer:%(task_id)s/<n>, n being its number: one rule, one row."
   - `part_answer`: "in work.json `learned` if you are the executor, in save.json `knowledge` if you are the final stage;" becomes "in work.json `learned` if you are the executor, in save.json `knowledge` if you are the final stage, in onboard.json `knowledge` if you are getting to know the project;" (the onboarding stage today reads that the final stage writes its row; it has none). The rest of the row stays.
   - `questions-to-person.md`, the line "Her words stay word for word ...": "the executor in work.json `learned`, the final stage in save.json `knowledge`" gains ", the onboarding in onboard.json `knowledge`"; "The runner stores it after the gate" becomes "Only the stage that asked writes the rows of her answer, once; a later stage does not write them again. The runner stores them after the last gate".
edges:
- R1's answer pair (executor and final both cite answer 1) -> the executor's rows kept, each final row citing 1 refused with the line naming "doing the work".
- R1's found pair (76/84) -> only the final's row; the executor's found row is a candidate, not written.
- two different rules from one answer in the owner's list -> two rows (no merge by source; the exact-text check alone stays).
- the executor cited no row of answer 1 it asked -> the final's rows of answer 1 are kept (owner: the last list); never both.
- an answer the planner or a checker asked (no list before N3) -> the final writes its rows, as today.
- route `work` -> work.json is the last list: every row written as today (`TestWorkLearnedAndAnswerRoute` green unchanged).
- route `answer` -> no list, `closeAnswer` as today.
- save.json unreadable after its gate -> its note as today; work.json is the last list.
- save.json read without the key `knowledge` -> work.json is the last list (the `existing` rule).
- onboarding -> `saveOnboard` unchanged; one list.
- a question file without `stage`, or n with no question -> owner the last list (S7); `Add` refuses a missing question as today.
- another request's answer cited (`answer:<other>/<n>`) -> a non-answer row of this request: the last list owns it.
- a takeover after the saver -> the `saved` row as today (`saveOnce`).
project differs: n/a -- package-internal (above). free agent: as section 1.
test (strongest first):
- `save_test.go::TestOneWriterPerRow`: route work_checked; question 1 asked by the WorkForm row's stage, question 2 by the CheckForm row's stage (stage ids read from `shipped(t)` by predicate, not by name); work.json `learned`: A (answer 1), B (another rule of answer 1), F (found README.md); save.json `knowledge`: A' (A reworded, answer 1), F' (F reworded, same place), C (answer 2), G (found, new) -> written A, B, F', C, G (5); one `knowledge_not_written` naming the WorkForm row's label for A'; no row for F. On the base it writes 7 (the duplicates) and fails.
- `TestAnsweredFactSaved` rewritten on the rule: question 1 asked by the planner's row (`answered`): work.json rows citing 1 and 9 are candidates (not written, no row); save.json rows citing 1 -> written, citing 9 -> "no question 9".
- `save.json` without `knowledge` beside work.json `learned` holding a found row and an answer row -> both written.
- `run_test.go::TestStartRunsStages`: the pinned count of `knowledge_written` becomes 1 (the happy fixture's executor row is a found candidate).
- `knowledge_test.go::TestCited`: `answer:T1/1` -> (T1, 1, true); `answer:T1/0`, `answer:T1`, `found:a` -> false.
DoD: `cd factory && go test ./tools/free/ ./tools/knowledge/ ./tools/rows/ && go run ./cmd/factory rows && go run ./cmd/factory pages_check`; Grep `has no row yet` over `factory/` = 0 (positive control: the same Grep finds `Questions asked through ask`); the commit names the invariants of section 1; the Lead runs the four Go CI jobs.
estimate: about 45 nonblank code lines (save.go about 40, knowledge.go about 5), tests about 90.

### N2: a final gone `without` keeps what the stages wrote
owns: `factory/tools/free/free.go` (`answerAt`, `endRow`), `factory/tools/free/state.go` (`ended` removed), `factory/tools/free/run.go` (`goneWithout`, the gate reading of `overGate`), `factory/tools/free/save.go` (the last-list condition), `factory/data/assignments.yaml` row `part_without` stage `free_final`, tests `factory/tools/free/run_test.go`, `factory/tools/free/next_test.go`.
Behaviour:
1. `run.go`: the reading "null and [] are a passed gate; absent, a string or a non-string element are unread" moves out of `overGate` into one function over a gate row; `overGate` calls it (S9).
2. `save.go`: the SaveForm list is the last list only when that stage's last `gate` row passed by that function; else the WorkForm list (a half save.json of a dead final is never read as the request's list).
3. `free.go::answerAt`: `without` at a dead end claims and continues on every road whatever the stage (the `!ended(s, stage)` clause goes); `state.go::ended` loses its only reader and is removed; `endRow` keeps only the stop's `stopped` (its `done` branch loses its reader).
4. `run.go::goneWithout`: for the SaveForm row (k = 0) it returns the position after the last table row, so `stages` runs no stage, then `saveOnce` (N1's rule with item 2: the WorkForm list is the last), then `done` with its debts, as the runner ends every request. A checker's `without` is unchanged. The led and solo roads reach it through `next.go::lead` -> `afterDeadEnd` (unchanged code).
5. `part_without` `free_final`: "(without) End without the last stage. The factory: it keeps as knowledge what the stages before it wrote, unjudged by the last stage. You: the record paths and debts are printed. The result: in the record, not in its final form."
edges:
- `without` at the final's dead end, launched road -> one runner, no `free_final` stage_start after the claim, the executor's rows written, `saved`, `done`.
- the same on the led road -> `next` ends the request `done` with the rows written (today: the error "only a checker is gone without", estimate from the code; the test proves it either way).
- a half-written save.json with rows beside a final that never passed its gate -> not read for knowledge.
- `stop` at any state -> `stopped`, nothing written (F2 option a; `saveOnce`'s rule "a stopped request writes no knowledge row" stands).
- `without` on a `waiting` final (it asked) -> unchanged: the final runs unattended and its gate decides.
- comparison and night modes stop at a dead end with no question (RULES Refusals) -> unchanged.
project differs: n/a -- package-internal. free agent: the agent-led road gets the same end as the launched one.
test (strongest first):
- `next_test.go`: led road, the final's dead end, `resume --choice without`, `next` -> `done`, the work.json rows written, no error.
- `run_test.go`: launched road, the same -> `saved` before `done`, rows written, a save.json row present in the folder not written, no `free_final` stage_start after the claim.
- `run_test.go`: the dead-end question of the final renders the new `part_without`; `stop` there -> `stopped`, no `knowledge_written`.
DoD: `cd factory && go test ./tools/free/ ./tools/rows/ && go run ./cmd/factory rows`; Grep `func ended\(` over `factory/tools/free` = 0 (positive control: the same Grep shape finds `func endRow\(`); Grep `nothing is saved as knowledge` over `factory/` = 0 (positive control: `nothing more` finds `part_dead_end`); the Lead runs the four Go CI jobs.
estimate: about 20 nonblank code lines, tests about 60.

### N3: every asking stage writes its own answer rows (fork F3)
owns: `factory/tools/free/gates.go` (T1 `learned`, T3 block, the block reader), `factory/tools/free/save.go` (two more lists), `factory/data/assignments.yaml` rows `part_answer` and `free_plan` (one form line), `factory/craft/questions-to-person.md` (the same line as N1), `factory/tools/rows/testdata/briefs/golden.json`, tests `gates_test.go`, `save_test.go`.
Behaviour:
1. plan.json gains an optional `learned`: rows of the closing-file form citing answers to the planner's own questions (absent or empty = none). T1 checks it with `knowledgeRowProblems(root, list(doc["learned"]), name, "learned")` (the one row check of T2 and T4).
2. A checker's file `checks/<k>.md` may hold one ```learned block, a JSON list of the same rows, closed by a ``` line. `blockAccount` becomes one reader of the last ```<name> block (`targets` and `learned`); T3 checks a present block with the same function; an unclosed or non-list block is a problem ("a ```learned block holds a JSON list of rows and ends with a ``` line"); absent is none.
3. `save.go`: the lists in order become plan.json `learned` (PlanForm row), work.json `learned`, each checker group's block in group order (CheckForm row), save.json `knowledge`. N1's owner rule is unchanged; the last list stays the SaveForm or WorkForm list (on route `answer`, the PlanForm list is the last: the planner's answer rows are stored there, today they are lost).
4. Texts: `part_answer`'s "any other stage names the answer and its meaning in its reply, and the final stage writes the row" becomes "the planner in plan.json `learned`, a checker in a ```learned block of its checks file (a JSON list of such rows, closed by a ``` line)"; `free_plan`'s plan form gains the line ` "learned": [<rows from her answers to your own questions, as the answer turn says; empty when none>],`; `free_final`'s N1 sentence names "the rows of `learned` in work.json and plan.json and of the checkers' ```learned blocks"; the craft line drops "any other stage names ... writes the row".
edges: the checker cites its answer 3 and the final too -> the checker's row kept, the final's refused; a checker group 2 citing group 1's answer -> group 1's list owns it (first in order); `without` at the final (N2) -> the planner's, executor's and checkers' answer rows written, found rows from work.json only (checker and planner lists hold answer rows of their own questions by text; a found row in them is a candidate, never written: the last list owns found rows); a block written before this node (none) -> as N1.
project differs: n/a -- package-internal. free agent: every stage that asked keeps its own reading of her answer, as a free agent's notes would.
test (strongest first):
- `save_test.go`: checked route, question 3 asked by the CheckForm row, checker 1's block cites 3, save.json cites 3 -> the checker's row written, the final's refused naming "checking"; with the final gone `without` (N2) the block's row is still written.
- `gates_test.go` rows: T1 `learned` row without scope -> the row problem; T3 block unclosed, not a list, valid.
- route `answer`: plan.json `learned` citing the planner's answer -> written.
DoD: `cd factory && go test ./tools/free/ ./tools/rows/ && go run ./cmd/factory rows && go run ./cmd/factory pages_check`; Grep `any other stage names` over `factory/` = 0 (positive control: the same Grep finds `if you are the executor`); the Lead runs the four Go CI jobs.
estimate: about 40 nonblank code lines, tests about 60.

## 3. Readers of every touched file

The brief carries no readers list (forge/COORDINATOR.md, Delegation and roles: the Lead attaches it); the lines below are the designer's Grep.
- `factory/tools/free/save.go` (N1, N2, N3): `run.go::saveOnce` -- unchanged; `onboard_test.go` (`saveOnboard`) -- unchanged; `save_test.go` -- changes in N1, N3; `run_test.go::TestStartRunsStages` pinned count 2 -- changes in N1; `state.go::endNotes` reads `knowledge_written`/`knowledge_not_written` (`reason`, `answer`, `line`) -- unchanged (no new field).
- `factory/tools/knowledge/knowledge.go` (N1): `answerCited` -- changes in N1; `free/save.go` new reader of `Cited` -- N1; `cli.go`, `keys.go` -- unchanged; `knowledge_test.go` -- one test added in N1.
- `factory/data/assignments.yaml` rows `free_final`, `part_answer` (N1, N3), `part_without` free_final (N2), `free_plan` (N3): `free/brief.go` and `ask.go::partAnswer` render them -- unchanged (no slot added or removed); `run.go` dead-end question (`part_without`) -- unchanged code; `rows/testdata/briefs/golden.json` (line of `free_final`, 1 hit of "has no row yet") -- changes in N1, N3; `go run ./cmd/factory rows` -- unchanged; records quoting the old texts (`forge/specs/*project-knowledge*`, reviews) -- records, unchanged.
- `factory/craft/questions-to-person.md` (N1, N3): `factory/data/craft-pages.yaml` row (id, file, read_when; no hash) -- unchanged; the copy into each request's `pages/` -- unchanged; `pages_check` -- runs in the DoD; tests pin none of the line (Grep of `questions-to-person|in its reply|work.json \`learned\`` over `*_test.go`: 0; positive control: `"free_final"` over `*_test.go` finds 9).
- `factory/tools/free/free.go`, `state.go`, `run.go` (N2): `next.go::lead` -> `afterDeadEnd` -> `goneWithout` -- unchanged code, new behaviour on the SaveForm row; `ended` has one reader (`answerAt`) -- removed with it; `endRow` one reader -- trimmed; `overGate` -- calls the extracted reading.
- `factory/tools/free/gates.go` (N3): `blockAccount` readers T3 and `state.go::leftNotes` -- unchanged through the one block reader; `gates_test.go` -- changes in N3.
Blind spots (critic.md, Review form and plan gate):
- Search over `dispatch.py::READER_ROOTS` less `RECORDS`: pattern `has no row yet|nothing is saved as knowledge|any other stage names|knowledge_written|blockAccount|goneWithout|endRow|answerCited|existingNotes`, 102 hits in 20 files (103 in 21 with `forge/worklist.yaml`, a record); every file is one of the readers above or a test of them; `endRow` also matches `appendRow` (short stem, owes nothing).
- transitive readers: `measure/tools/arm.py` reads `stages.jsonl` (`stage_session` cost), not the knowledge rows (Grep `knowledge_(not_)?written|learned` over `measure/tools`: 0; positive control `stage_session|knowledge`: 26); `forge/tools`: 0; `.claude`: 0.
- built names: `questions/%d.json` (read only through `questionsOf`), `checks/%d.md` (through `readRecord`), unchanged.
- pinned values the draft changes: "has no row yet" 2 hits (assignments, golden), "nothing is saved as knowledge" 1 (assignments), "any other stage names" 2 (assignments, craft), the `knowledge_written` count 2 in `run_test.go` 1 hit.
- prose out of scope: `forge/specs/20261218-project-knowledge-spec-part2.md` N4 and the t-10477LOQ reviews describe the both-lists saver: records, not edited; the Lead's ruling F1 (a) is the carrier this draft revises (section 6 item 7).
- stale base: environment check is outside this role's tools -- a tier with Bash is needed (`base <sha8> is origin/main` not measured).

## 4. Forks (questions to the Lead, each with a recommendation)

F1. Which stage writes a row. (a) RECOMMENDED: a row of an answer of this request by the stage that asked it (its first list citing the answer), every other row by the last list (N1). Keeps FACTORY 7 "его пишет этап, который спрашивал", keeps the F1 ruling's point (the executor's answer row survives without the final carrying it), duplicates impossible for both answer and found rows. Found and answer rows are judged differently, and why: an answer has one asker recorded by code, a found fact has no recorded finder, and what lasts is the last stage's judgment. (b) The last list alone writes everything (the `existing` rule for every row); earlier lists are candidates; a candidate answer row the final drops gets a printed line. About 20 code lines; but the executor's reading of her answer becomes the final's restatement, and the row survives only if the final carries it -- the failure the N4 review's F1 found (dropped without a word). (c) The saver refuses a later list's row whose source an earlier stored row cites: no ownership, but a restatement under another source passes and a second different fact from one file is lost: not by construction.

F2. A `stop` after the executor asked. (a) RECOMMENDED: unchanged, a stopped request writes nothing (`run.go::saveOnce` "a stopped request writes no knowledge row ... (F2)"; `part_dead_end` stop price "The factory: nothing more"); her words stay in the request record. (b) A stop also runs the saver over the lists read so far: the stop texts change ("You: the rows the stages wrote from your answers are kept"), `resume`'s ending runs the saver inside its claim before `stopped`; about 25 code lines and a change of what her stop means, so the owner's word.

F3. N3 now or later. (a) RECOMMENDED: N3 after N2: every stage that asks writes its own answer rows (one road with the executor and FACTORY 7), so a cut final loses no answer of the planner or a checker. (b) Defer N3: the final writes those rows as today; at a final gone `without` they are not stored (her words stay in the record; the last print's "kept from your answer" lines show what was kept). (c) One file per answer, `questions/<n>.rows.json`, for every asking stage: one road without per-stage forms, but the onboarding's answer rows would move out of `onboard.json` -- against the brief's non-goal (onboarding unchanged).

## 5. Small choices closed by the designer
- S1 The owner of an answer is read from `questions/<n>.json` `stage` through `questionsOf`; no new field.
- S2 Lists are found by the exit predicates of the table rows, as `ran` does (AR-1); no stage name in code.
- S3 A row of an earlier list that is not its owner's is a candidate: not written and no row (the last stage's judgment); a row of the last list that another stage owns gets a `knowledge_not_written` row (the last stage wrote it, the print says why).
- S4 `knowledge.Cited` is exported and `answerCited` uses it: one parser of the answer form (RULES "A fact with a reader function is read only through it").
- S5 No shared helper with `existingNotes`: different fields; the rule is the same and named as the twin.
- S6 Order N1 -> N2 -> N3: shared `save.go`, `assignments.yaml`, `run_test.go`.
- S7 A row citing a question that does not exist, or an old question file without `stage`, is a non-answer row: owned by the last list, where `Add` refuses a missing question as today.
- S8 `factReason`'s exact-text check stays (a row equal to a live row of an earlier request).
- S9 One reading of a gate row's `problems`, extracted from `overGate`, for the runner and the saver.

## 6. Contradictions found in the brief
1. `measure/runs/20261219-onboarding/notes.md` says the 20 questions were asked by the "planner and checkers"; the record's question files say questions 1-2 `free_execute`, 3-5 `free_check`.
2. The card's title "a rule from one answer" is narrower than its data: pair 76/84 is a found pair (`found:out/sources/graphql-attempt.txt`); the draft covers both.
3. The brief's second option ("superseded only by the same stage"): closing-file rows carry no `supersedes` (knowledge spec S13) and a fact row is superseded only by the CLI's `--supersedes`; the draft prevents the second write instead.
4. No readers list is attached to the brief (section 3 is the designer's Grep).
5. FACTORY 7 says the asking stage writes the meaning of her answer; `part_answer` and the craft page make the final write it for every other stage (N4 r4 F1 ruling). N1 keeps it for the executor, N3 for all (F3).
6. `part_answer` tells the onboarding stage that the final stage writes its row; the onboarding has no final stage (N1 item 4, text only).
7. The N4 code review t-10477LOQ F1 ruling (a) made the saver keep both lists; the duplicates are its consequence; this draft replaces that ruling with F1.
8. `without` at the final's dead end on the led road reaches `goneWithout`'s refusal for a non-checker (code read, estimate); N2 fixes it.

## 7. Reading trail and measured facts
- Read whole: the brief; `factory/RULES.md`; `measure/runs/20261219-onboarding/notes.md`; `factory/data/free-stages.yaml`; `factory/data/assignments.yaml`; `factory/tools/knowledge/knowledge.go`; `forge/specs/20261218-project-knowledge-spec.md`; `factory/tools/free/save.go`; `factory/tools/free/ask.go`.
- Read in part: `forge/FACTORY.md` section 7; `measure/free-path/R1/knowledge-after-pk.yaml` events 75-91; pk-r1-1 `stages.jsonl` (all 92 rows), `work.json` and `save.json` (Grep of their rows); `free/run.go` (stages, saveOnce, overGate, afterDeadEnd, goneWithout); `free/free.go` (offeredAt..answerAt); `free/state.go` (mayWrite, ended, endNotes, leftNotes, existingNotes); `free/next.go::lead`; `free/brief.go` (final slots); `free/gates.go` (T4, knowledgeRowProblems, blockAccount); `free/save_test.go`, `run_test.go` (TestStartRunsStages); `forge/specs/reviews/20261219-t-10477LOQ-n4-code-review.md` F1; `factory/craft/questions-to-person.md`; `factory/data/craft-pages.yaml`; `forge/siblings.md`; `.claude/agents/critic.md` readers lines; `forge/tools/dispatch.py` READER_ROOTS.
- Measured (Grep): 8 rows cite `answer:r-ee5eae6c/1` in the R1 store; questions 1-2 `free_execute`, 3-5 `free_check`; `knowledge_written` rows 68-90 after `free_final`'s gate in one pass; the readers counts of section 3.
- Not measured: whether the led-road `without` at the final errs today (code read; N2's test proves it); the R1 rerun's cost and replies (estimates).
