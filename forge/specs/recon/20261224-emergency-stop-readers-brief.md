# Emergency stop, phase 1: re-check of the spec's readers on today's main (brief for three scouts)

Card L-589NRG. Spec under check: `forge/specs/20261223-emergency-stop-spec.md` (r3, re-read on origin/main a1a643a1). Today's main is c6b645a; between the two, 70 files of the area the spec names changed (`git diff --stat a1a643a1 origin/main`, the Lead, 24.12.2026): among them `cmd/factory/exit_cli.go` and `record_cli.go` are deleted, `rows/rows.go` lost about 250 lines, `rows/package.go` and `rows/schema.go` are deleted, `free/mode.go` and `journal/account.go` are new, and `free/ask.go`, `entry.go`, `free.go`, `gates.go`, `next.go`, `run.go`, `state.go`, `opened/opened.go`, `journal/commands.go`, `install/swap.go`, `data/assignments.yaml`, `START.md` changed.

Each list is a set of claims the spec makes about code that stands today. For EVERY claim answer one line:

`<id>: holds | differs: <what the code says today> | gone -- <file>::<symbol>, <the words or signature read there>`

Rules of the answer: read the carrier itself with Read (a Grep hit is not a reading); quote a signature or a text verbatim; a `gone` carries the search that found nothing and a positive control of the same form; judge nothing (whether a difference matters is not your question). All paths below are under `factory/` unless they start with `forge/`.

## List A: the flag (spec section 3, N1)

- A1. `cmd/factory/main.go` has a struct type `command`. Quote the type whole.
- A2. `main.go::commands()` returns the command table as positional literals of four values, like `{"version", "version", version, checkVersion}`. Quote one row, and list the verb of every row.
- A3. `main.go::run` is the one entry of every command: it calls the command's own argument check (`c.check`) and then `c.run`, and reads no project between them. Quote the function whole.
- A4. Commands `host_adapter` and `exit_check` are rows of `commands()`, and both open the project past `cmd/factory/project.go::project`. Say what `project.go::project` is and who calls it.
- A5. `tools/exit_check/result.go::ExitCode` exists; its code 1 means open debts and 2 means unreadable.
- A6. `tools/paths` has `Find`; quote its signature and the error text it gives when no project root is found.
- A7. `tools/local/store.go` has `type Store struct` with fields `Project` and `Work` and methods `Create` and `ReadBounded`. Quote the type and both signatures, and say what `Create` does when the file already exists.
- A8. `tools/local` has `DecodeJSON` and `ModelView`. Quote both signatures and each doc comment.
- A9. `tools/free/free.go` has `status`, `subcommands`, `Usage`; `status` prints a line that starts `continue: factory free next`. Quote the signature of `status`, the type of a `subcommands` row and one row, and the place where the `continue:` line is printed.
- A10. `tools/journal/commands.go` has a map named `allowed` whose keys are exactly `tickets` and `refile`. Quote it. Say what `journal/account.go` (new) adds to the package's commands, if anything.
- A11. `tools/install/swap.go` writes a `.gitignore` into the work folder; quote the text it writes and the lines that decide what happens when a `.gitignore` already exists there.
- A12. `START.md` has the headings "Work on one request" and "Recover the assignment"; the second names `factory journal tickets --ticket <ticket>`; the first names `free said` with `--file .light-factory/reply.md`. Quote the two headings and the two lines.
- A13. These tests exist under these names: `cmd/factory/verbs_test.go::TestShippedVerbsAreNamed`, `::TestNamedVerbsAreShipped`; `cmd/factory/project_test.go::TestUsageBeforeStore`; `tools/free/run_test.go::TestStatusWritesNothingAndNamesABigRowsFile`. For `TestUsageBeforeStore` say in one line how it walks the commands.
- A14. `tools/install/install_test.go` has a test that reads the written `.gitignore`; quote its assertion.
- A15. `forge/mechanisms.json`: quote the whole row of one factory tool package (for example the row whose id or path names `factory/tools/opened`), so that the keys of a row are seen.
- A16. Nothing named `stop` exists yet: no folder `tools/stop`, no verb `stop` in `commands()`, no text `stopped.json` anywhere under `factory/`.
- A17. The path `.light-factory/factory/bin/` (the installed program): where is it named (START.md, `tools/paths`, `tools/install`)?
- A18. Which row of `commands()` builds the cost page (dashboard) in the background, and from which function is that build started?

## List B: the numbers and the person's word (spec section 4, N2)

- B1. `data/free-stages.yaml`: its top-level keys are `schema` and `rows`; there is no key `ceilings`; a row carries `questions_max`, `groups_max` or `onboarding_version` where the spec says (FACTORY.md section 11). Quote the top of the file and the rows that hold those three keys.
- B2. `tools/rows/free_stages.go::FreeStages`: quote its signature, the struct it decodes into, and one error text of it (the spec says its words begin `free-stages.yaml (W-608LOQ):`).
- B3. `tools/rows/rows.go` has a function `table` that reads a package table and refuses unknown keys. Quote its signature and the lines that refuse an unknown key. If `table` is gone, say which function reads a package table today and how it refuses an unknown key.
- B4. `tools/rows/package.go` exists and names `free-stages.yaml`.
- B5. Who reads `data/free-stages.yaml` today: list every file under `factory/` that names `free-stages.yaml` or calls `FreeStages`, each with how it reads (through `rows.FreeStages`, or by editing text in a test).
- B6. `tools/opened/opened.go`: `Read` holds a line reader that drops a byte-order mark, takes CRLF and counts a torn last line as unread; there is a constant `Max`; `Add` appends one line under the store's lock; the file is `opened.jsonl`. Quote the signatures of `Read` and `Add`, the constant, and the lines of the line reader (or name the helper that holds them today).
- B7. `tools/free/free.go::Usage`: quote the lines that name `said` and `--choice`. The spec says: `said` takes `--file <file>` or `--option`; the choice list is `--choice <retry|without|stop>`.
- B8. `appendRow` and `refuseRunnerLed` in package `tools/free`: file, signature, and what each refuses (the spec: `appendRow` refuses an ended request; `refuseRunnerLed` refuses a request of version 1.0.0).
- B9. `forge/FACTORY.md` section 11 has table rows that name `free-stages.yaml`. Quote them.
- B10. Nothing named for the ceiling exists yet: no file `tools/free/ceiling.go`, no text `ceilings.jsonl` and no key `ceilings` anywhere under `factory/`.
- B11. Which method of `local.Store` does `opened.Add` call to take the lock? Quote the call.
- B12. `local.ReadText` and `paths.ReplyFile` exist. Quote both signatures.
- B13. `tools/rows/free_stages_test.go`: list its test function names.

## List C: the count, the question, the line (spec section 5, N3)

- C1. `tools/free/next.go::hand`: quote its signature; it is the only function that writes a brief file and a `stage_start` row; it chooses between the rows `part_next_led` and `part_next_same`; every caller passes `errStop` up. List its callers.
- C2. `next.go::lead` and `next.go::agentLed`: quote both signatures and say in one line each what it does.
- C3. `tools/free/run.go::deadEnd`: quote its signature (the spec: `deadEnd(s, rec, st, why)`) and its body whole; list its callers (the spec: one caller, in `run.go`, named `planLeft`); it is the only non-test code under `factory/tools` that writes a row with `"kind": "dead_end"`; in mode comparison or night it writes `stopped` instead.
- C4. `run.go` has the struct `runner` (quote it), and functions `returnKept` and `giveBack` (signatures).
- C5. `tools/free/state.go::refusal`: quote its signature (the spec: `refusal(word, id)`) and list its callers (the spec: `free.go::resume`, `next.go::agentLed`, `state.go::mayWrite`).
- C6. `state.go::timing`: quote it whole. The spec says it adds up the time of `waiting` rows only for the end print "waiting for the person" and says "unknown" on a backwards step of the clock.
- C7. `state.go::writeRow` stamps every row with a time field `at`; a function `modeOf` gives "" when the record has no `start` row (it may stand in `free/mode.go` or `record/mode.go`); `state.go::view` calls `openQuestions`. Quote the three places.
- C8. `tools/free/ask.go::saidQuestion`: quote its signature and the line it prints at a dead end (the spec: it names `--choice`); `saidWrite` exists.
- C9. `free.go::offeredAt`: quote its signature (the spec: `offeredAt(row, choice, id)`) and body; `free.go::resume` and `answerAt`: where the `resumed` row is written and which field holds the choice; the choices known today (the spec: `retry`, `without`, `stop`).
- C10. `tools/free/entry.go::otherState`: quote it; the spec says it prints a `dead_end` request as an open request and refuses a second request only while one is `waiting`.
- C11. `tools/free/changes.go::openPlaces` leaves the factory's work folder out of the change check; `changes.go::debt` and `gates.go::wayOut` exist. Quote `openPlaces`.
- C12. `data/assignments.yaml` has rows named `part_dead_end`, `part_next_led`, `part_next_same`, `gate_return`, `part_ask_led`, and a `common` block with `command_text`. Quote the row `part_dead_end` whole (every key), so that the shape of a `part_` row with `lines` is seen; say whether any row has a key `lines`.
- C13. `tools/rows/testdata/briefs/amend-rows.txt` lists row names; `tools/rows/brief_test.go::TestPartRows` reads it. Quote the file whole and the lines of the test that read it. `testdata/briefs/golden.json` holds no name that starts `part_ceiling`.
- C14. `tools/dashboard/capture.go::windows` reads the kinds of a variable `stageEnds`; `dead_end` is one of them. Quote `stageEnds`.
- C15. These tests exist under these names: `tools/free/next_test.go::TestRunnerLedRequestOnlyStops` (it wants the text `--choice <retry|stop>`), `::TestNextReturnsOnceThenDeadEndsDebtsAndDrops`; `tools/free/stub_test.go` has functions `host` and `walk` and a stub walk named `happy`. Quote the signatures of `host` and `walk` and the place `happy` is named.
- C16. The row kinds package `free` writes into `stages.jsonl` today: list every value of `"kind"` the non-test code writes, each with its writer function. The spec leans on `start`, `stage_start`, `gate`, `gate_return`, `waiting`, `dead_end`, `done`, `stopped`, `resumed`, and on the marks `doubted` and `saved`.
- C17. Where is the complexity limit of a Go function set (the spec says 15), and which tool counts it: search `.github/`, `forge/ci-jobs.json`, `factory/` for `gocognit`, `gocyclo`, `cognitive`, `cyclop`. Quote the line.
- C18. `tools/free/mode.go` (new since the spec's base): list its functions with signatures.
- C19. `tools/free/gates.go` holds a ceiling on the number of checkers read from the row key `groups_max`: quote the lines that read it.
