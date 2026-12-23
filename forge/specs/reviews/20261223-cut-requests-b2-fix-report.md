# t-10897IMT: fix round, cut requests B2

Commit `bfe354c3` on `w/t-10897IMT` (parent `9f1ed945`), not pushed.

## dispatch check:
1. "nothing reads `words` back": holds (Grep of `.Words`, `"words"`, `maxWords`: only the journal's own check and unrelated row data).
2. Fit: fit.
3. Outside owns: `factory/tools/host_adapter/testdata/register-claude-code.golden`, regenerated with `UPDATE_GOLDEN=1` on your ruling for F4; owns does not list it.
4. Mechanism, all in `bfe354c3`: `factory/data/assignments.yaml`, `factory/data/craft-pages.yaml`, `forge/mechanisms.json`.

## Findings, all DONE
- F1: `free/entry.go::openOthers, look`: sorted by last row, unreadable last.
- F2: `part_open_list`: run `go on` of each waiting request first.
- F3: `part_remind_waiting`: "question or choice"; `said` command, or at a dead end the offered word's command.
- F4: `command_text`, question item; golden.
- F5: `part_remind` names `factory journal remind --days <n or never>`.
- F6: row "unreadable question"; `TestReminderAtADeadEnd`; the reminder test runs `said` and the term command.
- S1: `unfinished` gone. S2: `onboard.go`. S3: "days between two ..., at least: N"; "Other requests not finished ...: N". S4: `protects` extended; AR line in the commit.
- Cuts and ruling 1: `words`, `--file`, `maxWords` and the words checks gone.

## Differs from the review
F5(a)'s sentence is in `part_remind_waiting`: without waiting requests there are no "three ways".

## Red before
On old code: `TestOpenListNewestActivityFirst` (order), `TestReminderAtADeadEnd`, `TestReminderNamesTheWaiting`, `TestReminder`, `TestRemind` red. The F3 red is a phrase assert: status alone cannot show what the reminder names. The unreadable-question row passes on old code; red under `err == nil && len(nums) > 0` (byte copy restored).

## Lines (nonblank Go)
Round: code +55 -59, tests +85 -37. Branch from `596df84a`: before +344 -86 / tests +247 -62; after +339 -85 / tests +294 -61. estimate: none in this dispatch (120 in the build). Command: the build report's `git diff -U0 ... | grep` count.

## Final run
`go vet` clean; ok: free, pages_check, rows, cmd/factory; FAIL only `TestStoriesAndUnwritable` (symlink privilege). `go_checks` cognitive, errcheck, dead: 0; universality exit 0; `gofmt -l` empty; commit gates ok. host_adapter tests not run.

similar: grep `SortStableFunc|sort\.Slice` over `factory/tools` (control: hits) -> `journal.Requests` differs (event order, other reader), `dashboard` differs (its own rows).
friction: `journal remind`: before a file write plus the call, after one call; not measured live.
carry: L-612IMT -- none.
New config keys: none; the `remind` event now holds `remind` only.

## Hygiene
- Test edits with backslashes went through a quoted heredoc script, against the rule: `entry_test.go` 156, 158, 160, 276, 277, 304, 307; `journal_test.go:868`. They compile and run as meant.
- A temporary `free/zz_probe_test.go` was created and removed.

snag: at an unreadable question `resume --choice stop` records the stop, then exits 1 naming the file -> an agent may think it did not stop -> print the state despite the unreadable file. Not changed (the review asked none).
