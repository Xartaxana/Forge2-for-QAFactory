# t-10900IMT: builder report, Testing page N0 and N1 (L-608IMT)

Commits on `w/t-10900IMT`, not pushed: `51bd1ea2` (N0), `4b27898f` (N1).

dispatch check: conflict, resolved inside owns -- ruling 1 moves `stateKinds`, but `free.go` and `next.go` (not mine) use the name; `state.go` keeps `var stateKinds = journal.StateKinds`, one list. (1) claims hold (`dashboard` cannot import `free`; `tbl`, `donut`, `card` exist). (3) outside owns: none. (4) mechanism: `factory/data/dashboard.yaml (MECH)`, commit `4b27898f`; others: none.

## Plan
- N0 DONE: `tools/journal/account.go` (`SameTarget`, `AccountEntries`, `Looked`, `NamedBlock`, `StateKinds`); `free/gates.go`, `save.go`, `state.go`.
- N1 DONE: `dashboard/testing.go`, `page.go`, `data/dashboard.yaml`; tests `testing_test.go`, `page_test.go`, `cmd_test.go`.

Rules: All tab `testing`, `requestTab`; join of bugs `bugList.add`, `bugTable`, `fileGone`; pictures `tests`, `draw`; checked `testers`, `targets`, `looks`, `checked`; state `state`; cells and redaction `full`, `say`; unreadable files `read`, `list`; markup `page.go` templates `tabs`, `parts`.

## Decided beyond or unlike the spec
- A `not_looked` reason is shown also beside a look count: real records have both.
- Pictures are not drawn when any count is missing, negative or fractional: a drawing would show it as 0.
- A file named by several requests: `found by` is the oldest request's finder(s), joined when it had several.
- Questions come from `save.json`, else `work.json`, `plan.json` only when the earlier file is absent.
- No request and a journal warning: the warnings stand instead of counts of 0.
- Page label is "Testing and cost".
- `account_test.go` not written: a move inside the program, covered by the free tests.

## Size
estimate: 230. `testing.go` 455 nonblank non-comment lines, `page.go` about 20 more; `account.go` 40, mostly moved. factory non-test Go: 568 nonblank added, 63 removed (`git diff 98e45cd2 -- factory/tools ':!*_test.go' | grep -c '^+[[:space:]]*[^[:space:]+]'`, same with `-`). Tests: 168 added. What made it: six parts per request tab, each with its own "not recorded / cannot be read" wording, the join over requests, and gofmt's line-per-statement form; the estimate assumed less.

## Verification
- Red before: new tests on the N0 tree, 3 of 3 FAIL `view testing absent`.
- DoD, last run: vet ok; `dashboard`, `free`, `cmd/factory` ok; `journal` FAIL only `TestStoriesAndUnwritable` (named red on any base).
- cognitive 0, errcheck 0, dead 0; universality no `new:`; size_ratchet asks for no row.
- crap not judged here: it stops on `secret_rows` `TestLoadNotRegular` (no symlink privilege). CI must run it.

## Pages (under `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10900IMT-1/`)
- `story-1b/.light-factory/dashboard/index.html`: 2 requests, LOCAL-1 and LOCAL-2, 6 bugs, "1 more: the file is gone", shared BUG-4..6 found by checker 1.
- `story-2/.light-factory/dashboard/index.html`: looks 34, 13, 8; found by executor 2, checkers 6.
- `hand/.light-factory/dashboard/index.html`: all new fields, traffic light and pyramid. `shot.png` beside is a headless view of its request tab.

project differs: level, severity and verdict words are shown as written, absent is "not recorded"; bug files anywhere in the project; a file outside it is listed by itself.
free agent: leaves prose only; the page reads records and asks nothing more of a run.
similar: `grep -rnE "func (\([^)]*\) )?(obj|str|list|field)\(" factory/tools` -> `free` `str/obj/list` (differs: `dashboard` cannot import `free`), `host_adapter.str` (differs: transcript form), `record.field` (differs: schema check). Block and account readers: reused from `journal`.
friction: n/a -- no tool a role calls.
carry: L-608IMT -- none.

## Unproven
- The pages in a person's browser; narrow screens not looked at.
- Not tested: 30 targets, an 80-character level, 1 and 3 checkers, a U+200B inside a secret, BOM and duplicate keys (left to `encoding/json` and the redactor).
- Nothing writes the new `save.json` fields yet (N2).

Read beyond `given`: `dashboard/page.go`, `capture.go`, their tests, `free` readers, `journal.go`, the two runs' records.
