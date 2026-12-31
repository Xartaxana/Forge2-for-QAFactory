# A39 N1, builder report (t-11814ZAK)

Code commit b8636a38 on w/t-11814ZAK. Not pushed.

## dispatch check: clean
1. Claims. Holds: the script found every old text (only `ROW <name> 0` lines, no COUNT or MISS); five callers of
   knowledgeRowProblems; four of answerRule; six AnsweredQuestion fakes; golden.json 4 places; the name `denied` free in
   factory/data (0 hits; control `stops` 1). Not checked: "the only red test is ask_test.go" (tests first ran after test row 6 was in).
2. Fit: fit. No silent edge needs a decision.
3. Outside owns: none for N1. factory/craft/onboarding.md still says "a permission included" (N3, spec 3a).
4. Mechanism: factory/data/knowledge-keys.yaml (MECH), factory/data/assignments.yaml (MECH), both in b8636a38; no other.

## Items
- 1a keys, table in docs: DONE (knowledge-keys.yaml, docs/knowledge.md).
- 1b rows of the block: DONE (knowledge.go).
- 1c guard, Open: DONE (keys.go, answers.go, knowledge.go).
- 1d print: DONE (knowledge.go, state.go).
- 1e block and last look: DONE (run.go).
- 1f list rows refused: DONE (gates.go, save.go).
- 1g assignments rows: DONE (assignments.yaml, amend-rows.txt, golden.json).
- 1h changes_question: DONE (assignments.yaml).
- Tests 1 to 6: DONE (knowledge_test, save_test, brief_test, answers_test, ask_test). tests not written: none.

The code is the spec's fragments as applied by the script. My own edits: two comments (state.go writtenNotes, save.go ending).

## Lines
- Code (the ROLES command, against 4c15e4f5, after the fix round): 198 nonblank added, 22 removed; estimate 77 (the scratch copy said 202).
- Test: 195 nonblank added, 4 removed (spec estimate about 120). numstat, origin/main...HEAD, factory Go: code 210, test 200.
- Unneeded spec lines: none found. One branch is reached only by a hand-edited store: `endedBy` for a source that is no
  answer (answerRule refuses such an end of a row of theirs). Not cut.

## Choices (otherwise)
- key family -> a key that is neither `denied` nor `allowed` is kept as today.
- request open -> rows unreadable or unknown: not open; the words are stored, nothing is ended.
- places outside the live mode -> only `deny` rows are listed; an allow is no ban.
- knowledge or opened store -> cannot be read whole: the "Not known in full" block.
- a no of an unforeseen kind, an unclear reply, a refusal the text does not name -> as the dispatch's `otherwise:`.

## factory/RULES.md
- Refusals and doors: the new refusal names both commands with an `answer:` source; a person's answer passes it.
- Text shown to a person, Contracts: the new prints go through writtenNotes and endedNote (redacted, fenced).
- Identity and evidence: the new row families are left by `factory knowledge stale`.
- One action, one way: Cited, writtenNotes, Outside, wholeRows, standing, testPlaces reused; no new store.
- Universality: names and text after the dot are free; no list of acts in code. Unreadable is never "nothing forbidden".
- Changing the factory, Continuity: producers and readers in one commit; factory/ has no Cyrillic in the touched files.
- Invariants: P13 (tests 1, 3), AR-2 (test 3), AR-16 and FR-6..10 (test 2), AR-29 and P27, P8 (the block is only read), D-87IMT (no hook).

## Siblings, similar, friction
- part_answer and part_said_midwork both carry part_lasting; all five callers of knowledgeRowProblems gain the refusal;
  of answerRule's callers only Stale changed (moved, keyedRow, canSupersede keep the rule).
- similar: `grep StateClosed(` -> journal + free; reused. `grep opened.Read(` -> run, changes, ask, free; differs: acts needs
  the error and the skipped count. `grep strings.Cut(..".")` -> keys.go x2, brief.go; differs: they split a field, ActKey
  folds case on the family. secretPatternKey (found by name) is one literal family; differs. `grep rowText(|wholeRows(` ->
  reused. Controls: each search found its known site.
- friction: not measured: no live run. In tests, `knowledge stale` of a row of theirs on an open answer was refused before, passes now.
- cli-args battery: not applicable to all kinds (quotes, spaces, non-ASCII, empty, flag twice, `$` or `|`, wildcard): N1 adds no
  argument, flag or parsing; cli.go is unchanged.

## Runs
- red-before, test row 1 (on a temp copy with knowledge.go of 4c15e4f5; the row was written after the code):
  `--- FAIL: TestCommandEndsHerRowOnAnOpenAnswer ... KN-1 is from the person's answer (answer:T1/1) and stays`
- `gofmt -l .` no path; `go vet ./...` clean; `go test -count=1 ./free ./knowledge ./rows ../cmd/factory`:
  ok free 24.4s, ok knowledge 11.0s, ok rows 0.2s, ok cmd/factory 0.9s.
- `go_checks.py staticcheck`: `staticcheck: 0 findings`. `cyclomatic`: `factory: go-cyclomatic: 0 findings; 1415 functions`.
- `ci.py --local --head HEAD` at b8636a38: exit 0; `not judged: tests row is local: false`, `not judged here: crap`.
  go-dead, go-crap, go-cognitive, go-errcheck, go-clone: not run, CI only.

## Unproven
A model's behaviour over the new texts (spec section 9); the two-stages lock order was not run as a concurrent test.

## Fix round
Code commit 653472e1: F1 to F5 of forge/specs/reviews/20261231-access-denials-n1-code-review.md, as its texts give them.
dispatch check: clean -- F3's old lines match 4c15e4f5; `answerOpen(` has one caller, after `sessionSource`; all five fixes lie
in owns; no mechanism path (`mechanism:` not printed).

- F1 DONE: row 2 of TestActsInEveryBrief is a no kept as text behind an unknown place (brief_test.go).
- F2 DONE: the 24.12.2026 source line stands over TestFactoryPartInEveryBrief again (brief_test.go).
- F3 DONE: `seen` and its comment cut; `live` has the base's lines; `Changes` keeps `*v` (knowledge.go). This drops the
  "Unneeded spec lines: none found" above for `seen`.
- F4 DONE: `answerOpen` tests `!ok` alone (knowledge.go).
- F5 DONE: the comment of `writtenNotes` is wrapped (state.go).

Runs, after the last code edit: `gofmt -l .` no path; `go vet ./...` clean; `go test -count=1 ./tools/free ./tools/knowledge`:
ok free 25.5s, ok knowledge 11.7s; `go_checks.py staticcheck`: `staticcheck: 0 findings`.
F1 can fail: `mutate_once.py`, the first alternative of `actRow` removed, TestActsInEveryBrief: `outcome: killed`.
similar: n/a -- no new function; one helper removed. friction: n/a -- no tool a role calls.
Unproven: CI-only jobs (go-dead, go-crap, go-cognitive, go-errcheck, go-clone) not run; not pushed.
