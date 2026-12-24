# Re-review 3: the nine fixes of the Testing page (t-10913IMT)

Diff `237d3e0c..81d283b2`. No blocker. Eight findings are fixed, one in part; two new small ones.

LOGIC: fit_with_fixes -- `twoLevels` now misses usual merged rows it caught before (A)
SAMPLE: fit_with_fixes -- agrees with the brief and its page; one instruction inside it (B)
LANGUAGE: fit_with_fixes -- one of five places left (5)
Tests: fit -- three mutants, three killed
ONE ROAD: fit_with_fixes -- the English "and" stands in code (A); not blocking, because files are English by the owner's word W-381 and a miss refuses nothing
FACTORY NODE: fit -- a project's own level name passes
VARIETY: fit -- so does an unknown one
DUPLICATION AND CONSISTENCY: fit -- none found: `differs` has one home and two callers
CODE QUALITY: fit -- none found
RATCHET: fit -- no raise; `mechanisms.json` 59858 bytes, `wc -c` the same
class completeness: walked joins (sign, word, language, slash, bracket, underscore, folder), empty text, both ends of the rate

## The nine

1. Fixed (`gates.go`, `twoLevels`): all five names of review 2 pass. The new rule misses others: A.
2. Fixed (`gates.go`, `wordProblems`).
3. Fixed (`TestWordProblemsAreReturnedOnce`): red without the check's result.
4. Fixed (`testing.go`, `percent`, `differs`): 1 of 100000 reads 0.01 %; a level whose list differs gives "not recorded".
5. Fixed in `questions-to-person.md:3`, `test-case.md:14`, `free_execute` item 4, "a knowledge row of their answer". Not fixed: `assignments.yaml:205` still lists "a questions file" as English, while line 162 has the agent write the file for `factory free ask` by the page that says "in the language the person chats in". Fix: "a questions file kept as a document". Not blocking.
6. Fixed (`report.md:82`), "not decided" included.
7. Fixed (`report.md:82, 103, 106, 123`).
8. Fixed (`report.md:115, 134`); its place: B.
9. Fixed (`START.md:8`).

## New

**A. Merged levels that pass now (`gates.go:704-722`, not blocking).** Driven through both functions: `api/integration tests`, `unit/api tests`, `api or unit`, `unit; api`, `e2e-and-api`, and `api и e2e`, `api et unit` were returned before and pass now. One more word in the field ("tests") switches the slash off; the page then shows one merged row. The other way, `integration (api, component)` (one level, its scope in brackets) is still returned.
Fix: drop a bracketed part first; "/" joins when the field has one slash, or only level words between slashes (`tests/integration/api` still passes); add ";" and "|"; keep the joining words in a data row beside `scales` in `dashboard.yaml`. Rows: `api/integration tests`, `integration (api, component)`.

**B. An instruction inside the sample (`report.md:115`, not blocking).** "For a fault already filed: its key and why this is the same cause." stands within the fenced report; an agent that follows the form copies it to the person.
Fix: move it to the paragraph at line 134, or make it an example line.

## Seam and class notes

- The joined section "Not checked, and left with you" keeps the reason, the cost and the answer wanted, as the brief asks.
- `git ls-remote` shows no branch on origin, so the ratchets have no CI run. Request: a draft PR before the merge.

## Probe

`mutate_once.py --root <clone>`, tree clean after, controls PASS:
- `run.go`, the result of `wordProblems` emptied, `TestWordProblemsAreReturnedOnce`: `outcome: killed`
- `testing.go`, the `differs` condition off, `TestTestingRecords`: `outcome: killed`
- `gates.go`, `parts = sides` off, `TestWordProblems`: `outcome: killed`

## Trail

Read: review 2; the diff; `report.md`; `testing.go` 330-520; `gates.go` 640-790; free rows of `assignments.yaml`.
Run in the clone: `go test ./tools/dashboard -run TestTesting`: ok; `./tools/free -run TestWordProblems`: ok; `./tools/rows`: ok; a scratch test of 36 level names. Worktree: `universality.py` exit 0.
