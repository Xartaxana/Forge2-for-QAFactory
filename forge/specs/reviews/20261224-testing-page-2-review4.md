# Re-review 4: three commits of the Testing page (t-10913IMT)

`6e9ef5bc`, `80a948bb`, `4f45aa7d` at `e22764d5`. No blocker; four fixes.

LOGIC: fit_with_fixes -- the counts are right; findings 1, 2, 3
TEXTS: fit_with_fixes -- the fields say what is meant; finding 4
Tests: fit -- three mutants, three killed
ONE ROAD: fit -- the joining word left the code
FACTORY NODE: fit -- a project's own level word passes
VARIETY: fit_with_fixes -- an unknown result word costs one return, never a stop (2)
DUPLICATION AND CONSISTENCY: fit -- none found: grepped `"failed"`, `twoLevels`, `Count(`
CODE QUALITY: fit -- none found
RATCHET: fit -- `assignments.yaml` row 59858 to 59938 bytes, the added wording; `wc -c` agrees
class completeness: walked null, type, zero, surplus, case, language, joins, brackets, the not-run twin

## Review 3's findings

- 5: fixed as prescribed.
- A: fixed another way, by what stands between the words; all seven names are returned. Side effect: 1.
- B: fixed; the sample's counts agree.

## Findings, none blocking

1. **One level returned as two** (`gates.go:710`, `twoLevels`). `integration tests of the api`, `component tests with api mocks` and `unit [api]` passed before `6e9ef5bc` and are returned now; an agent may split a correct row.
   Fix: drop `[...]` like `(...)`; add to the message "or, if it is one level, put the second word in brackets".
2. **The message hides the cause** (`gates.go:759`). `{"failed":1,"list":[{"result":"Failed"}]}`, `"failed "` and a Russian word get "list every test that failed", though it is listed.
   Fix: "... with `result` \"failed\" and its why"; trim the word.
3. **The not-run twin** (`gates.go:754-761`). `{"not_run":5,"list":[]}` passes, pinned by `TestWordProblems`. The brief lists "every test that did not pass (tests not run for one reason are one entry)", so five tests are named nowhere.
   Fix: return a row with `not_run` over 0 and no "not run" entry; turn that test row; extend item 19.
4. **Flat "in English"** (`assignments.yaml:7` `title`; `:27` `title`, `waits_for`). The same brief's Language part lets the person's words choose another language. With a knowledge row "documents in Russian" the two disagree.
   Fix: "in the language of files (see Language)".

## Edges

- Not returned: `list` null or absent; failed 0; more failed listed than counted; a list longer than the counts; failed `"2"`, 1.5, -1 (`countProblems` returns these three).
- Correct record returned: by 1, or a result word in another language (2).
- Loop: none; `TestWordProblemsAreReturnedOnce` passes.
- The chat prints only a question's `text` (`openQuestions`), still in the person's language.

## Probe

`mutate_once.py`, own clone, control green, tree clean after; `gates.go`, `TestWordProblems`:
- `red < failed` flipped: `outcome: killed`
- null-list skip off: `outcome: killed`
- "/" no longer parts levels: `outcome: killed`

## Trail

Read: review 3, the diffs, items 15 and 19, `gates.go`, `testing.go`, `report.md`, briefs 7, 27, 205.
Run: `./tools/free -run TestWordProblems`, `./tools/rows` ok; `universality.py` exit 0; scratch tests of 29 level names and 19 rows, 9 names against `81d283b2`.
PR 159 at `e22764d5`: no red; `crap`, `go-race`, `go-windows`, `tests` pending when read.
