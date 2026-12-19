# Plan re-review: project-knowledge spec r1 (t-10461LOQ, 18.12.2026)

Reviewed: spec part A r1 and part B r1 at HEAD 19043d75 (`base 19043d75 is origin/main: unknown -- no origin/main ref in this clone`), against the first review (F1-F15), the goal plan (W-640LOQ..W-644LOQ), factory/RULES.md and the frame spec.

## Verdict lines
- spec r1 (A+B): blocker -- 2 blocking findings (R1, R2), both in the read-side person-row resolution that r1 added for F3; failure_class: spec
- N1: blocker -- R1 (an unresolved person row bricks the store on the slot's next write), R2 (the comparison input is undefined against the real answer file)
- K0: fit -- done, variant A, 1/12, carrier measure/runs/20261218-scope-probe/notes.md
- N2: fit_with_fixes -- R2 (`AnswerOf` must parse the reply sections; a second reply to one question)
- N4: fit_with_fixes -- R5 (`factReason` on key rows)
- N3: fit_with_fixes -- R3 (stale topic-list lines), R4 (the onboarding planner's questions are uncapped), R6 (`free_test.go` is new)
- one road (Q12): fit -- facts and found keys reach the store only from a gated closing file through the saver (runner or `next` process, never a launched stage); her keys only through `said` -> `SetAnswer`; the CLI is the operator's door. No exclusion stays.
- factory node (project differs / free agent): fit -- each node answers both, and N4's answer now holds for U3's sibling repository.
- judgment into code (Q11): fit -- whether a fact is lasting, the topic coverage and the scope stay with the role. Code checks form, source, membership and the count.
- VARIETY: fit -- axis 5 names a sibling repository; an unknown stand or area is refused with a door; an unreadable store lets the start go on, printed once. R1 is r1's one dead end.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- `paths.Place` one resolver, `Set` lifted out of `runSet`, `knowledgeRowProblems` for T2/T4/T5; R2's reply split must reuse `feed.go::replyHead`.
- CODE QUALITY: fit_with_fixes -- R5 (as written, `factReason`'s "no text" check refuses every key row)
- tests (Q5): fit_with_fixes -- a row per edge. Missing: a re-answer after an unresolved row (R1), and two replies to one keyed question (R2). The N1 fake `" true\n"` is not the shape `AnswerOf` returns, so it masks R2.
- probe: none -- plan gate, no code
- class completeness: walked every `set` writer (`add`, `Set`, `SetAnswer`, saver) against `validateHistory`'s slot chain and `live()`; every text telling a stage to record knowledge (assignments.yaml, craft/, START.md, guidance); every free-start caller (free and cmd/factory tests, forge/tests, measure/tools).

## First-review findings
- F1: fixed -- one road through closing files (N4 items 2-4, N3 items 7-9, S8). The answer source is checked once, in `validateNew` through `Answers`. Edge "answered fact on the launched road": `TestAnsweredFactSaved`. A person key in a key row is refused by `Set`.
- F2: fixed -- `PlaceProblem` accepts an existing place outside the root and refuses any `.light-factory` segment. `TestPlaceProblem` covers `../MyBooks/README.md` and `../MyBooks/.light-factory/x`.
- F3: fixed in intent, but the fix introduces R1 and R2 (blocking).
- F4: fixed -- an `Onboarding` row's brief is `ContextWithIDs`, tested by `TestRepeatOnboardingSeesAll`.
- F5: fixed -- the first review's location was wrong. `func (r *runner) answerTurn` is in ask.go (Grep: ask.go 1, next.go 0), and r1 names ask.go.
- F6: fixed -- one helper per package (S14), test files owned, measure scripts named as history. `"start"` in tests: run_test, entry_test, project_test, free_launch_test, version_test (record_cli_test is `record start`); forge/tests and measure/tools start no free request.
- F7: fixed -- the `gate:T5` row has the same seven fields as `gate:T4` (id, protects, origin, cost, pays, detector, skip), and the `size_ratchet.py` DoD is present.
- F8: fixed (`none` ignored, N1 items 4 and 11).
- F9: fixed (readers named, `onboarded` accepted and skipped, exact slot).
- F10: fixed (scope list, one `stand:`, ids filtered, membership in T1 `form`).
- F11: fixed (`byPerson` waives only the source rule, N1 item 6).
- F12: fixed (N2 items 1 and 3).
- F13: fixed (`paths.Place`).
- F14: fixed (`knowledge_store` required, window stated, cited records copied; ids are `randomID("r-")`, so no collision).
- F15: fixed (superseded lines, `gatePairs`, `Unavailable` once, `Answers` in `init`).

## Findings
R1 (blocking; N1 items 3-5; new in r1). Surface: the slot chain, read against the resolved live view. `parse` -> `validateHistory` checks every `set` event against `values[slot]`, the last set event of the slot in history. It does this before `checkKeys`, so before any resolution: `validateEntry` refuses "ambiguous value history" when `values[slot] != v.Supersedes`. `add` computes `Supersedes` from `selectValues`/`live()`, and r1 leaves unresolved rows out of `live()`.

Scenario: a hand-written person row KN-5 (`raise_permission=true answer:T9/1`) is skipped and printed. That matches the spec. She then answers through `said`. `SetAnswer` -> `add` takes the live value, which is the earlier KN-2 or none, as `Supersedes`, and writes KN-6. The next `read` fails in `parse` with `fileDoor(6, "ambiguous value history")`. Every knowledge command is then refused ("move knowledge.yaml aside") and briefs get no knowledge. The same follows "a removed request record" plus her re-answer, or a session `Set` over an unresolved person row. The spec's own printed door ("ask her") leads into the brick, against "never bricking the store".

Fix: one rule for the slot head. `add` and `SetAnswer` take `Supersedes` from the history's slot head (the rule `validateHistory` checks), resolved or not. Precedence checks read the resolved live value. `live()` lets an unresolved row pass its supersession through, so a row that supersedes it also ends what it superseded. Test row: a forged row over KN-2, then `SetAnswer` -> the store reads, `get` shows her new value, and the slot has one live value.

R2 (blocking; N1 item 3, N2 item 4; new in r1). Surface: the reply a person row is resolved against. `questionsOf` sets `Q.Reply` to the whole answer file, `"### reply 1\ntrue"` (ask.go `questionsOf`; feed.go `writeReply` appends `### reply k` sections because she may answer twice). N2 item 4 builds `AnswerOf` on `questionsOf` and does not say how to get "her last reply". Built as written, `TrimSpace(reply) != ev.Value` holds for every real answer, so every right she gives reverts to its default on the next read. N1's fake hides this.

Even with the last section parsed, a second reply "maybe" to the same keyed question is refused by `SetAnswer` ("<key> stays as it was"), yet on the next read the "true" row no longer matches the last reply and is skipped: the print lies. A superseded earlier answer would also print an unresolved line on every read.

Fix: `AnsweredQuestion` carries the reply bodies, split by `feed.go::replyHead`. A person row resolves when its value equals the trimmed body of the last reply that is one of the question's options. The unresolved print covers only rows that would otherwise be live. Test rows in `ask_test.go`: reply "true" then "maybe" -> `get` shows true. Reply "true" then "false" -> false, with no unresolved line.

R3 (non-blocking; prose, new in r1). Part A's brief line ("so this spec leaves it as it is") and part B's revision line ("the onboarding topic list stays as it is; the Lead extends it after a recon") contradict N3 item 9. Item 9 already carries the plan's 12-topic table under W-643LOQ and W-644LOQ. Fix: both lines say "N3 item 9 carries the plan's topic table (W-643LOQ, W-644LOQ)".

R4 (non-blocking; N3 item 5). The cap counts the `free_onboard` stage's questions only. Row 0 gains `runs_on: onboard` with `QuestionsMax` 0, so the onboarding planner can ask too, and plan criterion 1 counts per run ("не больше 10 вопросов"). Fix: on a request whose start row has `onboard: true`, the cap counts every question of the record. Test row: the planner asks 1 -> the stage's 10th ask is refused.

R5 (non-blocking; N4 item 4). `factReason` refuses `strings.TrimSpace(f.text) == ""` as "no text". S13 key rows have no text, so "keeps empty checks" as written refuses every key row before `Set`. Fix: state the check as empty text for a fact row and empty key or value for a key row. The secret check holds already, because `validateNew` -> `valid` -> `s.Check` runs on every value.

R6 (non-blocking; N3 owns). `factory/tools/free/free_test.go` does not exist. Mark it `(new)` in the owns and in the test row.

## Seam and class notes
Store writers after r1: `save.go` (`Add`, `Set`, `MarkOnboarded`), `ask.go` (`SetAnswer`), `cli.go` (operator), pinned by the N3 DoD Grep. No stage text holds `knowledge add|set` at HEAD; assignments.yaml rows 12 and 37 ("as project knowledge") are story-road rows, row 37 removed by N3.

## Also check
- S10 (`knowledge.Answers` in `free/answers.go::init`): fit. There is one binary (`factory/cmd/factory`). `free` imports `knowledge`, so the reverse import would be a cycle. `install` reads through `CheckWork` -> `parse` only, which never resolves. `knowledge`'s own tests set a fake.
- S13 (key row `{key, value, source, scope}` without `text`): fit. Nothing reads such a `text`. `Set` stores the value as `Entry.Text`, and `valid` checks it for secrets. Fix the saver's empty check (R5).
- N3 item 9: the 12 topics match the plan table row by row (about ... areas). The definition of done is left out (W-644LOQ). The old mechanism facts are named as not carried. Access facts go by variable name only, as "access facts by variable NAME only, never a value" and in `stands` ("account variable names by role"); the code backstop is the secret check on every write. At most 10 questions: true for the stage (`questions_max` 10, page "at most 10"), not for the request (R4).

## Spot-checks
- Launch boundary: `run.go` grants `FACTORY_KIND=performer`; `openStore` refuses it except `launchedFree`'s `ask`.
- `lookup` needs only the record folder (`place` + `stages.jsonl`), so arm's copy of cited folders is enough.
- `under`/`isFile` will accept `x:12` through `Place`: a harmless, unnamed loosening.
- `docs_place`/`evidence_place` have no Go reader in `free` (Grep 0; control: both rows in knowledge-keys.yaml), so the marker rule covers the agent's reports.

## Trail
Read whole: first review, part A, part B, plan. Read in part: `knowledge.go` (read, parse, validateHistory, valid, live, validateNew, add), `keys.go` (permits, checkKeys), `cli.go::runSet`, `free/ask.go` (questionsOf, saidQuestion, answerTurn), `feed.go::writeReply`, `state.go` (place, lookup), `gates.go` (under, gateWork, knowledgeRowProblems), `save.go` (knowledge, factReason), `brief.go::roleOf`, `free.go::startLocked`, `journal.go::Start`, `cmd/factory` project.go and main.go, `due.go::gatePairs`, free-stages.yaml, knowledge-keys.yaml, mechanisms.json, owner-words W-640LOQ..W-644LOQ, the frame spec's onboarding lines.
Commands (outputs): `grep -c answerTurn next.go ask.go` -> 0 / 1; `ls free/free_test.go` -> no such file; `grep -ln '"start"'` over the free and cmd/factory tests -> 6 files (above); `grep -rln 'free start'` over forge/tests and measure/tools -> none (control: `free` matches at least 3 files in forge/tests); `grep -rn docs_place|evidence_place` over the free Go code -> none (control: 2 rows in knowledge-keys.yaml); mechanisms T4 keys -> cost, detector, id, origin, pays, protects, skip; `git rev-parse origin/main` -> no such ref.
Traced: forged row then `SetAnswer` (R1); whole-file and second replies (R2); a key row through `factReason` (R5).
