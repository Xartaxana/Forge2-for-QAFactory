# Re-review: the Testing page fix round 1 (t-10913IMT, L-625IMT, L-627IMT, L-353JGZ)

Diff `a218f2be..237d3e0c`. No blocker. The first verdict's blocking findings 1 and 2 are closed, each by a test that turns red. Nine fixes for this round, none blocks the merge.

Q1 first verdict's findings: fit -- 1-10 closed in code (7c stays by the spec); the mutants of 1 and 2 are killed.
Q2 the form check: fit_with_fixes -- it never loops and never blocks; it returns some correct records (1), and its severity message mends one place of three (2).
Q3 the pass rate: fit_with_fixes -- two odd values (4).
Q4 the language sentence: fit_with_fixes -- once in every working brief, the answers' round included; three texts elsewhere contradict it (5).
Q5 the report's sample: fit_with_fixes -- it clashes with the brief on the verdict, on where bugs and questions stand, and with two rules of its own page (6, 7); a few items are lost (8).
START.md: fit_with_fixes -- clear on any harness; one case has no road (9).
Tests: fit_with_fixes -- the call of the form check has no test (3).
ONE ROAD: fit -- the sentence has one row and one slot; the scales have one home; no language, project or harness name in code.
FACTORY NODE: fit_with_fixes -- a project's own level name gets a debt line (1); the record keeps the name, nothing is refused. English files until the person says otherwise is the owner's word (W-381, W-453JGZ, W-754IMT).
VARIETY: fit -- a word of no scale is no problem; an unread `save.json` stays the gate's own problem.
DUPLICATION AND CONSISTENCY: fit -- none found: `FieldsFunc|IsLetter`, `questions_open`, `dashboard.yaml"`; `journal.Steps` and `journal.Question` each replaced a second reader.
CODE QUALITY: fit -- no new function over 60 lines or 3 nesting levels; no dead branch seen.
RATCHET: fit -- no raise; `forge/universality-names.json` is untouched. `mechanisms.json` says 59830 bytes, `wc -c` says the same.
class completeness: walked separators (space, hyphen, slash, underscore, colon, brackets, comma, plus), case, Cyrillic, null, wrong type, zero, huge, both ends of the rate, list against counts, first pass, return and answers' round; neighbours: every reader of `save.json` severity, level, list, questions_open.

G = `factory/tools/free/gates.go`, T = `factory/tools/dashboard/testing.go`, B = `factory/data/assignments.yaml`, R = `factory/craft/report.md`.

## Findings (none blocking, all for this round)

**1. A project's one level is taken for two (G:704-713, `twoLevels`).** Driven through the code: "API integration" and "integration-api" pass, but `api_integration` (a usual marker or tag), `integration (api)`, `Component (unit)`, `api:integration` and the folder `tests/integration/api` are returned with "split it by where each test lies". There is nothing to split. The price, seen in a full run of the stub with `api_integration`: one extra launch of the last stage in the first pass, one more in the answers' round, then `debt: the final answer: ... one row per level` shown to the person. The other way round, "e2e api" (two levels, a space) passes.
Fix: ask what joins the two words. Two levels only when a joining word or sign stands between them ("and", "&", "+", ",", or a "/" between just the two words); underscore, colon, brackets and a longer path are a name. Rows: `api_integration`, `integration (api)`.

**2. The severity message mends the record only (G:722).** `gate_return` says "Repair only what is named below", and the message names `save.json` alone. The agent changes "low to medium" there; the bug's file and the answer keep the range, though `severity` is "the word the bug gives". The page and the bug then disagree.
Fix: end the message with "; the same word in the bug and in the answer".

**3. Nothing tests that the check is called (`run.go:442-445`).** `TestWordProblems` calls `wordProblems` itself. Its three messages stand in no other test, and the stub's `new` row has no `list`, so no run test meets the check. With the call gone every test would stay green (by reading; my mutant did not compile, see Probe). The call works today: my run shows it.
Fix: one row in an existing run test: a last stage that writes a range gets one `gate_return`, then one `debt`, and ends `done`.

**4. The rate at its other end, and against the list (T:486-494).** (a) 1 passed of 100000 reads "0 %", 4 of 100003 too; 100 % got its guard, 0 % did not. (b) `passed 3, failed 0` with a listed failed test reads "100 %, 3 of 3 tests", while the block below says "the list and the counts differ".
Fix: (a) when `n[0] > 0`, never under 0.01. (b) "not recorded" when a level's list holds more failed or not run than its count; the condition is already in `unlisted`.
Right: no tests, all 0, null, a row that is no object, a count over 1e9 ("not recorded"); 99999 of 100000 and 2000000000 of 2000000001 (99.99 %); 66.67 %, 91.49 %.

**5. Three texts contradict the language sentence.**
- `factory/craft/questions-to-person.md:3`: "documents stay in the repository's language". Fix: "documents are in English until the person asks for another".
- `factory/craft/test-case.md:14`: write a case in the project's "title style and language". For a suite kept in another language the brief says English and the page says that language. W-381 speaks of documents the factory writes, not of a case added to an existing suite, so the Lead reads it one way and one of the two texts changes.
- B `free_execute` item 4: "The same text stands in a file". The message is in the person's language, the file in English. On route `work` that message is what the person reads. Fix: "What it says stands in a file too".
Also: "a questions file" is listed as English, but the file handed to `factory free ask` is shown word for word. The exception covers it only on a careful reading. And "a knowledge row" may be read as a found one ("the documents here are in Russian"), while W-381 says a found text never sets the language: "a knowledge row of their answer".

**6. The sample gives a verdict nobody asked for (R:82, 89).** B says "A verdict, where the request asks for one" and "Leave `verdict` out when the request asks for none". R says a section "is never dropped" and has the verdict in it. Request: "test the cancel page, write the bugs down". The report says "not ready from the testing side"; the Testing page says "no verdict asked or recorded". Also, R:38 knows three delivery words, the record four: "not decided" has no words in the report.
Fix, in the paragraph before the sample: "The verdict line stands when the request asks for a verdict; else that line gives the counts alone. When it cannot be given: not decided, and what decides it."

**7. The sample against the brief and its own page.**
- B: where the request names no place, "the defect stands in the answer". The sample has one table line and a file under `bugs/`; without files the steps and the expectation have no place. Fix: "a bug with no file of its own stands whole under the table".
- B: questions stand in the place the request names. The sample always has them whole, and a section is never dropped. Fix: "one the request keeps in a file of its own is one line that names the file".
- R:17 "never 'see item 2'"; the sample writes "is question 1" and "see below". R:23 asks for "was -> is" in every expectation question; the sample's question has none. Fix: say the fact in the two cells; write the question as was -> is.

**8. Lost with the 22 items.** Said nowhere in R now (search `unfixed|explained by|outward`: 0 hits; control `by hand`: 4): what was found and left unfixed; reds explained by bugs already filed (key, why it is the same cause); what goes outward. The second is ordinary for a free request that runs existing tests: the sample's "Failed:" line knows only a new bug. The other items stand in the sample, the last paragraph, R:37 or `bug.md`.
Fix: one clause for the three in the last paragraph, and "or the key of the bug already filed" in the "Failed" line.

**9. START.md:8.** The order is clear and names no harness. Not covered: nobody can answer (an unattended run).
Fix: "When they choose the second, or nobody can answer, ...".

## To weigh, not a finding

A test run over 300 data rows is 300 in a runner's output. Item 12 and the check then ask for 300 entries in `list`, or give a debt. `save.json` has a read bound of 1 MiB; at about 200 bytes an entry that is some 5000 entries (estimate, not measured). If this is not wanted: "a test counts once, however many data rows it runs over".

## Seam and class notes

- What the record shows when the agent did not mend it: the `gate_return` row holds the problems. The value stays as written, on the page too. While the request waits for the person's answers no debt row exists, but `status` names it (`gateFinds`). At the end there is one debt row and one printed line for each problem, state `done`. Each pass has one return of its own, so there is no loop.
- An old waiting request whose severity is a range now shows that debt in `status` and at its end (by reading `state.go::gateFinds`). It still closes.
- Correct records that pass: null counts in a `new` row; a `list` that is absent or null; "P1", "S2 major", "Critical/Blocker"; Cyrillic words; "medium, medium". "Medium-low" as one step of a project's scale is returned once; the spec's rule asks for that.
- Default rows that stay: the two `scales` of `dashboard.yaml`, `entry:team_rules`.
- CI: the branch is not on origin and has no pull request, so the ratchets have no run. Request: a draft PR before the merge.

## Spot-checks

- Closed at: 1 `fold`; 2 the row with `ui`; 3 `journal.Steps`; 4 `step`; 5 `severities`; 6 `unlisted`; 7 `questions`; 8, 9 in B; 10 `col_level` gone (0 hits; control `not_checked`: 3 test rows), stub, comments, "0", 8 px a digit.
- The language sentence: counted in each brief of a driven run: plan, execute, two checkers, final, the return, execute after the answers, final after the answers, its return: 1 each. `part_final_again` is appended to the whole brief, so it needs no copy; that answers the builder's open point.
- `pages/report.md` is in the record of the driven run.
- The sample's numbers agree: 5 targets are 2 clean, 2 with a bug, 1 not checked; e2e 2 + 6 = 7 + 1; api 3 + 11 = 14.
- Builder's `similar:` and `friction:` agree with the diff. His "99999 of 100000 reads 100 %" was true of `fc7d7876`; `237d3e0c` mended it.
- `universality.py`: exit 0, no `new` line. No added line has CRLF.

## Probe

In a clone of the branch (`tree` below), never the worktree; clean before and after.
- T `fold`, ` || l.n[1]+l.n[2] > 0` removed, `TestTestingRecords`: control PASS, `outcome: killed` (row "1 beside 50000", lacks the open `ui`).
- T `fold`, `case !l.known[i] && n > 0` turned to `n < 0`, `TestTestingRecords`: control PASS, `outcome: killed` (row "a count nobody recorded", lacks "1 failed, the rest not recorded").
- `run.go`, the call of `wordProblems` dropped, `TestWordProblems`: `outcome: invalid` (an unused variable, no build). The limit of 3 is used; finding 3 rests on reading.

## Trail

Read: `forge/specs/20261224-testing-page-2-spec.md` from N1 to the end, `forge/specs/reviews/20261224-testing-page-2-review.md`, `forge/specs/reviews/20261224-testing-page-2-fix1-report.md`; the whole diff; `run.go` 210-620, `next.go` 100-285, `state.go` 335-395, `brief.go` 60-330, `gates.go` 655-770; the free rows of `assignments.yaml`; `report.md`, `bug.md` 1-60, `START.md` 1-14, `factory/RULES.md` 60-130; the owner's words named above.

Run in the clone:
- `go test ./tools/dashboard -run TestTesting -count=1`: `ok factory/tools/dashboard 2.603s`
- `go test ./tools/free -run 'TestWordProblems|TestGates|TestQuestionEntriesReadAsText' -count=1`: `ok factory/tools/free 5.978s`
- `go test ./tools/rows ./tools/journal -count=1`: `ok 1.537s`, `ok 4.552s`
- `python -B forge/tools/mutate_once.py --root <clone> --target ...`: killed, killed, invalid
- my own files `zz_crit_test.go` in `tools/free` and `tools/dashboard` (the values of findings 1 and 4, the run with a return and an answers' round): PASS

Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10913IMT-crit2/tree`. The worktree is clean; `page2` was not touched.
