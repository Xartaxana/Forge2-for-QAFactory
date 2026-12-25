# Emergency stop, phase 1: brief for the revision r4 of the spec (two designers)

Card L-589NRG. The spec `forge/specs/20261223-emergency-stop-spec.md` is r3, re-read on main a1a643a1. The build starts today on main c6b645a, and the readers re-check found that today's code contradicts r3 in the places listed below. A contradicted passage goes back to a designer as a spec fix; it never goes to a builder as a guess.

## Goal

Bring the three nodes of the spec to the code as it stands on main c6b645a, so that a builder on a weaker model writes them with no question. The behaviour the owner and the Architect ruled does not change: the plan `forge/specs/20261223-emergency-stop-plan.md`, r3 sections 1 (frame), 2 (contracts), 6, 9, 10 and 11 (forks F1 to F4 and the small choices) stand as written and are NOT redrafted. What is redrafted: section 3 (N1), section 4 (N2), section 5 (N3), and the rows of sections 7 (readers) and 8 (shared functions) that belong to each node.

## Two parts, one file each

- Part A, designer 1: node N1, the stop flag. File `forge/specs/20261224-emergency-stop-spec-r4-n1.md`.
- Part B, designer 2: nodes N2 and N3, the ceiling. File `forge/specs/20261224-emergency-stop-spec-r4-n23.md`.

Each file replaces its sections of r3 whole: a builder reads r3 sections 1, 2, 9, 10, 11 and then the r4 file of its node, and never the r3 text of sections 3, 4, 5, 7, 8. So each file is complete for its node: Where (file::symbol as they stand today), Behaviour by numbered items, the texts, the test table strongest first, the Limits said in the hand-back, `estimate:` per node, the readers of every touched file, the shared-functions table as landed on c6b645a, the `otherwise:` table (factory/RULES.md, Every choice has an otherwise), `project differs:` and `free agent:` (they may cite r3 section 1 where nothing changed), the forks as questions with a recommendation, the small choices closed, the trail. Keep the item numbers and the test row numbers of r3 where the item survives, so that the review of r3 still maps; a new item gets a new number; a dropped one keeps its number with `dropped: <why>`. Cap 40,000 bytes per file; a part that does not fit is returned as `decomposable:`.

## Facts measured on c6b645a (the carriers)

- The scouts' digests, verbatim, with the Lead's spot checks: `forge/specs/recon/20261224-emergency-stop-readers-digests.md` (lists A, B, C; item ids A1..A18, B1..B13, C1..C19). The questions: `forge/specs/recon/20261224-emergency-stop-readers-brief.md`.
- The probe of fork F4, run on copies of a record: `forge/specs/recon/20261224-emergency-stop-repeat-next.md`.
- Readers of every touched file today, `python -B forge/tools/dispatch.py context --all --owns <files>` (the Lead, 24.12.2026), counted outside the owns: `cmd/factory/main.go` 6 (three forge tests, three archive files); `project.go` 3 (archive); `free/free.go` 1 (`knowledge/knowledge.go`); `free/next.go` 0; `free/run.go` 3 (`free/gates.go`, `free/onboard_test.go`, one archive file); `free/state.go` 0; `free/ask.go` 0; `rows/free_stages.go` 0; `rows/rows.go` 1 (archive); `opened/opened.go` 0; `install/swap.go` 2 (archive); `journal/commands.go` 1 (archive); `data/free-stages.yaml` 4 (`free/onboard_test.go`, `free/run_test.go`, `rows/free_stages_test.go`, `rows/walk_check_test.go`); `data/assignments.yaml` 11; `START.md` 57; `RULES.md` 242; `rows/testdata/briefs/amend-rows.txt` 2 (`rows/brief_test.go`, one archive file); `forge/mechanisms.json` 54; `forge/FACTORY.md` 46. A designer has no shell: quote these, answer each, and add what your own Grep finds.

## What today's code contradicts in r3 (each must be settled in the r4 file of its part)

Part A (N1):
1. A5, A4: the command `exit_check` and its package are gone. The commands today: `version`, `install`, `host_adapter`, `knowledge`, `journal`, `collect`, `free`, `dashboard`. `host_adapter` opens the store by `openStore`, the five others through `project`. Ruled (K1): no field `stoppedExit`; a refused command exits 1.
2. A10: `journal` has a third verb, `remind`, which writes an event. Ruled (K3): refused under the flag, like `refile`; `journal.ReadOnly` stays true for `tickets` alone.
3. A12: a lost request id is found today by `factory free status` with no `--task` (START.md, Recover the assignment), and `journal tickets` takes no part in it. Ruled (K2): `free status` works under the flag with and without `--task`; `journal tickets` keeps working too (it only reads). Every text of N1 that names the way to a lost id (the standing line, the lift print, the START.md item, the table "works while the flag stands") is rewritten to today's commands. Verify by reading that `free status` with no `--task` writes nothing; if it writes, that is a fork.
4. A9: `free status` prints no line that starts `continue: factory free next`; the words come through `state.go::view` and `state.go::doorLine` from the row `part_led_continue`, and other door lines exist (`waitingNotes`, `ask.go::listNext`). Item 7 and test rows 9 and 13 of r3 are restated against this: say exactly which printed part `status` leaves out while a flag stands, and where the condition sits.
5. A18: the detached build of the cost page is the child command `dashboard page --end`. Ruled (K4): `dashboard` is refused under the flag like any command, so that child does nothing; say what its refusal prints and to whom (nobody reads a detached child's stderr), and that the person's own `factory dashboard` is refused with the standing line.
6. A11, A14: the written `.gitignore` text is longer today (`/request.md`, `/reply.md`); the new line `/stopped.json*` is added to that text.
7. A13: `TestUsageBeforeStore` walks `commands()` with its own fixed list of argument shapes; test row 1 of r3 (every command under the flag) names where its argument lists come from.

Part B (N2, N3):
8. B3: `rows.go::table` is generic, `table[T any](r, name) ([]T, error)`, and decodes into an inline struct of `schema` and `rows`; the refusal of an unknown key is in `local.DecodeJSON` (`DisallowUnknownFields`). N2 item 1 is restated: how `FreeStages` and `Ceilings` both read a file that now has the key `ceilings`, with one decode and no second reader of the same bytes, and the other tables still refusing that key.
9. B4, B5: `rows/package.go` is gone; the readers row of `free-stages.yaml` is rewritten from B5.
10. B6: the line reader of `opened.go::Read` is still inline. The split into one exported helper stands as r3 says; name it and its signature.
11. B8: `refuseRunnerLed` refuses by the shape of the rows, not by a version value; the words of N2 item 3 and test 7 follow.
12. C1: `next.go::hand` returns `errHanded` on its hand-out path and has five callers: `handCut`, `handOut`, `sendBack`, `handPage` (all in `next.go`) and `ask.go::answerTurn`. The choice between `part_next_led` and `part_next_same` already stands in `next.go::door`. N3 item 5 is restated: where in `hand` the look at the ceiling stands, what it returns, and what each of the five callers and their callers print then. `answerTurn` is reached from `free said`: say what `said` prints and writes when the answer turn meets a ceiling (the answer itself must be kept).
13. The probe of F4 and C1: a step that left no record file is handed out once more with `cut: true` (`next.go::handCut`, W-732IMT) before the one return. So the list of N3 item 9 (the step `lead` was about to take) gains the cut hand-out, and `pastCeilings` must keep that road right: a ceiling met at a cut hand-out, and a cut hand-out met right after `go_on`. A test row for it.
14. C8: the line a dead end prints after `said` is in `ask.go::saidNext`, not in `saidQuestion`.
15. C9: `resumed` rows are also written with the choices `answered` (`ask.go::endWaiting`) and `without` (`free.go::closeList`). The portion starts only at a `resumed` row whose choice is `go_on`; say so and give it a test row.
16. C10: `entry.go::otherState` is gone; `entry.go::openOthers` reads the open requests and `free.go` refuses a start while any is open unless the person passes the door. Limits (4) of N3 and the readers row "a night request standing at dead_end" are restated from the code read today.
17. C11: `changes.go::openPlaces` is gone; the work folder is left out of the change check in `changes.go::exitChanges`. The readers row of `stopped.json` and `ceilings.jsonl` follows.
18. C12: `data/assignments.yaml` has no `common.command_text`. Find by reading where the leading agent is told today to end its turn with the question, to leave out the `For the agent only:` line and never to choose (the command text of the entry, a `part_` row, `craft-pages.yaml`), and restate the last paragraph of N3's texts; if nothing says it today, that is a fork. Rows with `lines` exist (`part_ask`, `part_ask_list`, `part_open_request`, `part_remind`): `part_why_ceiling` follows their shape, quoted.
19. C16, C6: the state words are `journal.StateKinds` (`running`, `done`, `dead_end`, `stopped`, `resumed`, `waiting`), read in `free` as `stateKinds`; rows of other kinds exist (`debt`, `carried`, `unattended`, `save_note`, `knowledge_*`). N3 items 3 and 4 are restated in those names: which rows are state rows for the clock, and what an untimed or unknown row does.
20. C3, C4: `deadEnd` writes `stopped` whenever `modeOf(rs) != "live"`; the runner holds `live`, `returned`, `cut`. N3 item 6 is restated against the body as it stands (quoted in the digest, C3): comparison ends `stopped`; night and an empty or unknown mode keep the `dead_end` question for a row with `ceiling`; an ordinary dead end keeps today's rule in every mode.
21. C17: the complexity limit 15 is the row `go_cognitive` of `forge/budgets.json`, counted on CI by `forge/tools/go_checks.py cognitive`; no builder counts it locally.
22. The base of section 8 and the trail (section 12) move to c6b645a; the branch `w/free-tests-parallel` has landed (PR 142): the test rows name the helpers as they stand (`stub_test.go::host(t, mode)`, `::walk`, the stub file `testdata/stub/happy.json`).

## Seams between the two parts (one writer per shared passage)

- `free/free.go::status`: part A writes what `status` prints and leaves out while a flag stands; part B writes the counter lines (r3 N3 item 12). Order of the print: the standing line first (A), then the present print, the counter lines where B places them. Part B does not restate A's lines.
- `free/free.go::Usage` and `::subcommands`: part B alone (the `ceiling` verb, `go_on`). Part A adds `free.ReadOnly` in a NEW file of package `free` (`factory/tools/free/readonly.go`), so that the two builders never write one file except `status`.
- `START.md`: part A writes the emergency item, part B the ceiling item that follows it; each quotes its own item whole.
- `factory/RULES.md` (one clause) and `data/assignments.yaml`: part B alone. `forge/mechanisms.json`: part A the row of package `stop`; part B the changed text of an existing row, if any.
- The stop flag and the ceiling meet in one place only: the time under the flag is one gap for the clock (r3 F3). Part B says it; part A does not.

## The build split the files must allow (the Lead's decomposition)

One builder dispatch has a wall cap of 60 minutes, so the build goes in four dispatches with disjoint owns: X = N1 whole (part A); Y = the package half of N2 (`free-stages.yaml`, `rows`, the `opened` helper, FACTORY.md rows), beside X; then Z1 = the rest of N2 (`free ceiling`, the words reader), then Z2 = N3. Part B marks every item and every test row with its dispatch (`Y`, `Z1`, `Z2`) and says where a file is written by two of them in turn (`ceiling.go`, `free.go`), so that each dispatch compiles and its tests pass by itself.

## Forks ruled before the drafts (decided by the Lead, until the owner's word)

K1 to K4 above. K5: `host_adapter` is refused under the flag (the default). K6: the text of F4 in r3 section 11 is brought to the probe by the Lead; the drafts cite the probe file. K7 (ruled after draft A returned its fork F5, 24.12.2026): `free status` leaves nothing out while a flag stands; the standing line and one line saying that every other command named below works only after the lift stand first (option (a) of F5); `state.go` is not touched by N1. K8 (ruled after draft B returned, 24.12.2026): the dashboard reader that breaks after a ceiling stop between two checkers (`dashboard/factory.go::overruled`) is NOT fixed in this track: the dashboard is outside it by the owner's task text and its files are held by another session; the fix and its test row stand in work-list record L-641XKW. K9: the fork of draft B on how the package half of N2 lands (its F6) is ruled (a): the dispatches Y, Z1, Z2 land from one branch, in one pull request with N1. Any other fork a draft meets is returned as a question with the options and a recommendation; the node is drafted on the recommendation.

## Unknowns

- Whether `free status` with no `--task` writes anything (part A).
- Where the rule "end your turn with the question, never choose" stands today (part B, item 18).
- What `free said` does when its answer turn meets a ceiling (part B, item 12).
- Whether any reader of `stages.jsonl` outside package `free` (dashboard, collect, journal) breaks on the new row kind `ceiling`, the new field `ceiling` of a `dead_end` row, or the choice `go_on` (part B): answer each reader.
