# Factory defects, part B, nodes B5, B6, B7, B9, B10 -- build report (t-11609CWD)

Branch `w/t-11609CWD`, code commit `1313c15be`. Not pushed.

## dispatch check: clean

1. Claims checked, all hold: no Go code outside the key-table test read `default`; no test held the request's refusal (control: the same search found `local/store.go`); the tests of `free` and `cmd/factory` ask only for the first words of the knowledge door; each new test row was red on the old code.
2. One edge the spec is silent on, settled by its own edge 18 ("the line ... named"): with `--onboard --request-file` the checked text is the factory's onboarding text followed by the person's words, so the line counted there is not the file's. `free.go::start` checks the file's words first, then the whole text as before.
3. Needed outside owns: none.
4. `mechanism:` line not printed. Mechanism paths touched, all in `1313c15be`: `factory/data/craft-pages.yaml`, `factory/data/knowledge-keys.yaml`, `factory/data/secret-patterns.yaml`.

## Per node

| node | state | files | red on the old code |
|---|---|---|---|
| B5 | DONE | `knowledge.go`, `patterns.go`, knowledge.md | `TestFileDoors`: every row, the old sentence |
| B6 | DONE | `knowledge-keys.yaml`, `keys.go`, `patterns.go`, `knowledge_test.go` | none by the spec (a removed field) |
| B7 | DONE | `craft-pages.yaml`, `START.md` | none by the spec (words); `pages_check`, `host_adapter` green |
| B9 | DONE | `secret-patterns.yaml`, `secret_rows_test.go`, safety.md | `TestRedact` 3 rows (blank, `is`, 40 away), `TestRedactTextPairs` next line |
| B10 | DONE | `next.go`, `free.go`, `next_test.go`, safety.md | `TestReplyWithASecretIsRefused`, `start` and `start --onboard`: old words, no line |

Two of the B9 rows (41 characters away, a value of 39) are the far side of the limits and were green before.

## Witness (B9), a run, not a committed test

`factory collect words` then `collect pack` on a scratch project installed with `factory install`, seven forms (blank, tab, `is`, arrow, quote, table bar, next line), the value built at run time, input files outside the project; every file under the project read except the installed package.

- New table: install 0, pack 7 words, 12 files read, 0 hold the value.
- Control, the same script with the table of `HEAD` before the edit: the value in the pack (7 times) and in the words records.

Script in full: `C:\Users\i_mas\AppData\Local\Temp\claude\s\836300341564\scratchpad\t-11609CWD-witness.py` (scratch, not committed; the dispatch asks no key-presence witness).

## Verification

- `go test -count=1`: `knowledge`, `secret_rows`, `local`, `pages_check`, `host_adapter`, `install`, `cmd/factory` all ok.
- `./tools/free`, not whole: 22 tests named for the words they read (secret refusal, knowledge door, `--onboard`), ok.
- `forge/tests/test_hooks.py -k "secret or table or scan"`: 34 passed; `secret_scan.py --range HEAD~1..HEAD`: exit 0.
- `go vet ./...` clean; `go_checks.py` cyclomatic, cognitive, clone, errcheck: 0 findings; staticcheck tail: `staticcheck: 0 findings`.
- Cyrillic in `factory/`: 255 files read, none (control: the pattern matches a Cyrillic letter).

## Lines

Go without tests: +35 -19 nonblank (part of it is the refusal moved into `refuseSecret`); data and `START.md`: +9; tests: +22. Estimate: 17 without tests. Branch against `origin/main`: test 98, code 112 added lines. `tests not written:` none.

## Choices beyond `otherwise:`

- A project pattern that matches the onboarding's own text -> refused as before; the line named is of that composed text and "In that file" then points at no file of theirs.
- The request file changes between the two reads -> the composed text is still checked, nothing is stored; only the line may differ.
- A value after the AWS name that is shorter than 40, holds other characters, or stands further than 40 -> stays, the name is masked or the text refused, as the spec's edge 4.
- A long run of those characters that is no secret (a path) close after the name -> masked in collect; the text was refused already.

## RULES.md pass (read before the edit and again before this report)

- Minimal code: no new command, option or gate; one function split out of `readReply`.
- Refusals and doors: the request's refusal now names line and way on; the knowledge door says what goes with the file. See the finding below.
- Text shown to a person: the spec's words verbatim.
- Contracts, Identity and evidence, Delivery and reporting, Continuity: no field or state added; `default` had no reader and is gone, `since` and `absent_means` stay.
- Measurement and money: no measure changed; code friction on a live run not measured (a measured run holds this computer).
- Writing factory code: standard library, the regex is proved in `TestRedact`.
- Universality: no variety value read; `project differs:` and `free agent:` in the commit.
- One action, one way: one refusal for request and reply; the one request reader is reused.
- Changing the factory: producer and readers in one commit.

## Findings, not changed

- The refusal's advice "where it is no secret, drop the sign after the name" does not work for the AWS name, which matches with no sign. It stood for replies since part A and now stands for requests too.
- `knowledge add|set` still refuses a secret without a line or way on (`knowledge.go`); not in this node.

## similar

- `refuseSecret`: `grep -rn "\.Check(\|refuseSecret(" factory/tools factory/cmd` -> reply and request: reused; `knowledge.go`, `save.go`, `collect`, `hide.go`, `journal.go`, `adapter.go`, `record/fields.go`: differs, they check single values, not a person's file.
- The AWS row: the `(?i)` token rows of the table -> `key-assignment`, `bearer-token` take a value already; `aws-secret-name` alone names no value: changed by the new row.
- The knowledge door: `grep -rn "move knowledge.yaml aside" factory/tools` -> `knowledge.go`, `patterns.go`: changed both.

friction: n/a -- no tool a role calls changed its arguments or output shape, except the words of one refusal.

Needed beyond `given`: `free/onboard.go`, `forge/hooks/secret_scan.py`, `cmd/factory/main.go`.
