# t-10906IMT, L-623IMT: the story flow's code leaves (builder report)

History folded after the review: the removal is df0f884f (943cbf12 below), the texts ae41e7ff.

Branch w/t-10906IMT: 2e2d66c3 (prepare), 943cbf12 (removal). Not pushed. Token warning fired at [private] of 250k; all work is done.

dispatch check: clean, with two notes. The spec's `.qa-factory/stories` is `.light-factory/stories` in code. Spec and ruling 2 agree that readers decide.

## Plan items: all DONE
- Left: `tools/record`, `tools/exit_check`, `record_cli.go`, `exit_cli.go`, both command rows; in `tools/rows` routes, schema, due, pages, package, walk_data; stages, routes, record-schema, empty-outcomes yaml; 14 rows of assignments.yaml (deletions only; goldens pass); rules X1, X7, `implied`, `RuleFor`; `TicketDetails`, `mergeStory`, `storyFolders`; `checkStories`, `holdStories`; the idle allow rows.
- Also left, not in the table (go dead): `CheckProfile`, `Transcript.check`, `checkUnknown`, moved to `host_adapter/profile_check_test.go`.
- Stayed against the table: `rows.table` and `identifier` (free_stages, assignments). `tools/rows` itself stays for the free request.
- Lines, nonblank, 29264f90 -> 943cbf12 (python over `git ls-tree`): Go code 17545 -> 15148; Go tests 15733 -> 14226; data 1708 -> 1285 (134905 -> 108650 bytes). `git diff` of factory non-test Go: +31, -2428. estimate: minus 1900, plus 25.

## Package checks
The free request never ran `Routes` (its `ModeWord` read only schema and routes), so it loses no check. Still made: gate rules (run.go), assignments, free stages, secret table (openStore), host row shape (`load`). Now tests only: transcript row shape (`TestShippedProfiles`), registered reader per data table and table joins (`TestWalkRealTree`, `TestWalkFree`), craft index (pages_check). Gone with the story: stage, route and schema joins.

## Rulings
4. `install` replaces the whole `factory/` folder, so the four files are removed. `TestUpgradeLeavesNoDroppedFile`. No code added. A stories folder no longer holds an install.
5. Story folders are no longer read. A folder `LOCAL-7` with no journal line: the next start assigns LOCAL-1 and may later reach LOCAL-7. The factory issues numbers only through the journal, so no journal number repeats. The folder is left untouched. `journal tickets` no longer lists folder-only stories, and a name's spelling is matched against the journal only.
7. forge/tools and forge/tests read no removed file (grep; test_budgets and test_dispatch_paths use their own fixture strings).

## Decided differently
Commit 1 holds only the mode move and the upgrade test. Test rewrites off folders and story tables are in commit 2, so the revert restores the originals and `w/story-flow` keeps their coverage.

## Final run (after the last commit)
`go vet` clean; `go test ./tools/... ./cmd/...` all ok except `TestProfileNotRegular` and `TestLoadNotRegular` (symlink privilege, red on base). `TestStoriesAndUnwritable` left with the folders; its unwritable half is `TestUnwritable`. dead, errcheck, cognitive, clone: 0 findings. universality=0, size_ratchet=0.

Package built, installed in a throwaway project holding `stories/LOCAL-7`:
```
free start -> free: the factory gets to know a project once before its first request ... run factory free start --onboard --request-file req.md ... (exit=1)
free start --onboard -> ... ticket: LOCAL-1 (assigned); request r-2b186e77 started; record .light-factory/free/r-2b186e77
record -> usage: factory version / install / host_adapter / knowledge / journal / collect / free / dashboard (exit=2)
```

## Revert
In a clone, `git revert --no-edit 943cbf12` applied with no conflict; the index equals 2e2d66c3 exactly. The commit step failed (no git identity), and a retry was refused by the foreign_write hook, so it is left staged. `go vet ./... && go test ./tools/record ./tools/exit_check ./tools/rows ./cmd/factory`: all ok.

## For the Lead
- FACTORY.md line 309 still names `stages.yaml` (only the spec's one sentence was added).
- RULES.md still speaks of a "null-outcome table" (design, no file name).
- mechanisms.json assignments row's size figures were stale before and still are.
- mechanism paths, all in 943cbf12 (tools, data also 2e2d66c3): factory/tools, factory/data, factory/RULES.md, forge/FACTORY.md, forge/mechanisms.json. universality-names, ci-jobs, TESTING.md: no change needed. Also factory/cmd/factory.
- RULES invariants: minimal code (line 77 exception removed), one reader per table, closed variety (mode words now a code list, as the spec says).

project differs: the three mode words are fixed in code; another word is refused naming FACTORY_MODE, which the arm sets (package-internal). Story folders: left alone.
free agent: no worse; a free start reads four files fewer, and nothing it did is removed.
similar: grep `FACTORY_MODE|func readerFile|func edit\(` over factory -> one reader of each (control: the same grep hits tests) ; modeWord: moved; readerFile, edit: moved/reused.
friction: factory free start: not measured, same prints; record and exit_check: no role calls them.
carry: L-623IMT -- none.
Read beyond given: factory/tools, data, forge/TESTING.md, mechanisms.json, go_checks.py.
