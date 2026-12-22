# The rest of the factory's code judged by the owner's goal (the Architect, 22.12.2026)

The owner asked, after the hook line (forge/specs/20261222-safety-code-review.md, decision D-87IMT): what else in the factory's code breeds needless code and can go the same way. Her test (W-688IMT): less code, any harness, no code per known harness; code that breeds code and is not reliable is not needed. This file is the Architect's answer. Nothing here is decided; each removal is her word.

Carriers: four scout digests under forge/specs/recon/ (t-10765IMT rows, pages_check, exit_check; t-10766IMT install and the opening of a project; t-10767IMT the free-request package; t-10768IMT the cost page, the transcript reader, the launch). Code sizes are non-blank lines that are not comments, counted by one script over `factory/**/*.go` (19,489 in all) and per file by the scouts' Grep counts. One claim of each digest was checked by the Architect in the code.

## 1. A ceremony before every command that protects little (recommended: remove)
Every command that opens a project hashes the whole installed package and compares it with `FACTORY_TRUST_SHA256`, which the person must set by hand in a clean terminal (`factory/cmd/factory/project.go::openStore`, `factory/tools/install/state.go::Verify`). By the code (digest t-10766IMT): the value is only compared, never traced to a release; the receipt it is checked against is a plain file beside the package, so whoever can write the work folder can replace both. The install command itself takes the digest as a flag and checks it once, which is the place where it means something. Proposed: the digest is checked at install only; no variable, no hashing per command. Small in code (near 100 lines, estimate, not verified), large in what the person no longer does.
The probe receipt demanded before every command (`host_adapter::Checked`) goes with the hook line already.

## 2. Self-checks shipped in the program but run only by the build, or by nobody (recommended: move out of the shipped code)
- The verb `rows walk` (`factory/tools/rows/walk.go`, the walk-only half of `walk_data.go`, parts of `package.go`, `pages.go`, `due.go`; near 370 lines, estimate): it checks the package's own data tables. No instruction names it; its CI job `w1` is marked not built and names a script that does not exist. Go tests call `Walk` on the package, so the check itself is alive in tests only.
- The verb `pages_check` (`pages_check.go::Run` with its validators and the page renderer of `selfcheck.go`; near 360 lines, estimate): it validates the craft page index and regenerates a block in each page. Only the CI job `pages` runs it.
Both check the factory itself, not a project. Proposed: they become tests and build tooling; the readers the requests use (`ReadIndex`, `ReadGateRules`, the tables) stay. Near 730 lines leave the shipped program.

## 3. Code of the story flow that no request reaches today (her call; recommended: keep, do not grow)
`factory/tools/exit_check` (318), `factory/tools/record` (996) and the route loading of `rows/rows.go` (266): the verbs `exit_check` and `record` are named by no instruction and no forge tool; the one request path into them is `journal tickets`. They were built for the story flow, which is not built ("for now we do not build the story flow", W-656LOQ). Near 1,600 lines are idle until then. They are judged again when the story flow is designed; nothing is added to them before.

## 4. The cost page (her feature, W-557AMX, W-541PKP; her call per part)
2,794 lines, 14 percent of the code. What the map shows:
- `dashboard rate add` (140 lines): a verb for a project's own rates that no instruction tells anyone to run.
- `dashboard serve` (246 lines): a local web server whose only job is the Refresh button she asked for (W-560AMX); without it the page is rebuilt by one command and reloaded.
- Nine views and six cards; two tabs are placeholders for later phases. Each view is its own builder; a view she does not read is 30 to 60 lines.
- No harness name stands in the code; the form of a harness's transcript is one data row. A harness with no such row (the second one today) gets no figures.

## 5. The launched road (the largest block that serves one known harness; recommended: measure before deciding)
Code that starts a harness process for each stage: `free/run.go` (938), `host_adapter/launch.go` (455), `grant.go` (180) and parts of `free.go`, `feed.go`, `ask.go`, `state.go`: over 1,570 lines, working only where a host row carries launch arguments, today one harness. The other road, where the agent in the chat leads the stages itself or by its own subagents (`free/next.go`, 277 lines), works on any harness. The launched road is her provision 1 (code, not a model, starts the next stage) and her words W-621LOQ, and it is where the harness's own allow and deny lists are applied. It is not proposed for removal here: one run of the same request on both roads, by the yardstick, would show what the 1,570 lines buy.

## 6. Small
- Flags named by no instruction: `free start --mode`, `free said --checker`, `free said --page`.
- Twelve pairs of near-duplicate functions in `factory/tools/free` (digest t-10767IMT, its section 7).
- Install's staged swap with a kept previous copy, a lock folder and a receipt (240 lines) for what is a copy of a folder: judged with item 1.

## Not looked at
`knowledge` (1,461), `journal` (1,032), `collect` (371), `secret_rows` (345), `local` (472), `paths` (185): read only where the four maps crossed them; no finding, no clearance.

## The six packages not looked at before: map and verdict (scout t-10785IMT, the Architect, 22.12.2026)

The map is forge/specs/recon/20261222-t-10785IMT-six-packages-map.md: `local` 555, `record` 1,088, `opened` 259, `host_adapter` 2,046, `exit_check` 347, `testpkg` 71 nonblank non-test lines (the scout's Grep count of `\S`; 4,366 together). With it every package of factory/tools has been read for excess code. The scout did not check unexported functions one by one; the CI job go-dead covers unreachable functions and reported 0 findings on run 50941377477 (its quick-a log).

Spot check of the map: one claim is false. `Record.FileSHA256` of host_adapter/grant.go is read by free (free.go, run.go, state.go: the grant's identity in the running row); the scout searched host_adapter only. It stays. The other three claims checked hold (testpkg has no non-test importer; `Story.Sections` has no non-test caller; nothing sets the verdict "met").

Verdict by package:
- `local`: nothing leaves. Every exported name has a caller.
- `opened`: nothing leaves. `Row.Task` and `Row.At` are two fields of the record a person reads; no code serves them.
- `testpkg`: stays. It is the tests' shared helper; no shipped program imports it, so it is not in the binary.
- `record` and `exit_check`: the story flow's code, kept idle by the owner's word (W-691IMT item 3) until the trial operation. Its leftovers are listed here for that review and are not touched now: `Story.Sections`; the keys `group`, `approved_plan_seq`, `follows` and `local_checkpoints`, each refused unless empty; `goal.Status` and `goal.ID`, written and never read; the type `Provisional`, `Result.Group` and the branch for the verdict "met" in exit_check/result.go; the pattern `label`, equal to record's `storyID`; `record/fields.go::availablePath` with `storage.go::deviceID`, the same steps as `local.Component`.
- `host_adapter`: two things.
  1. Its two bounded readers (`adapter.go::readHost`, `launch.go::readCapped`) repeat the steps of `local.RegularFile` and `local.ReadBounded`. One small merge, built with node T or right after it (the same files), only where the result is the same on every input; otherwise left with the reason written.
  2. Names of one harness stand in code, against provision 8: in `transcript.go` the suffix `.meta.json` with the keys `toolUseId` and `spawnDepth`, the kind `cache_write_total`, and the launch scope measured on one harness version. They belong to reading a harness's session files. They are decided with the launched road after the measuring run (work-list record L-569IMT): they leave with that code or move into the host profile's data row.
  The flag `grant --replace` is named to the person by the refusal that needs it; no finding.

## The owner's answers (W-691IMT, decision D-88IMT) and the project knowledge code (W-692IMT)

Her answers by item: 1 removed; 2 not part of the factory, and a rule keeps it from returning; 3 stays until the trial operation; 4 the page stays, `dashboard rate add` and `dashboard serve` leave (done: task t-10770IMT, 1,057 lines with tests); 5 measured on money before any removal; the near-duplicate pairs are merged.

The project knowledge code was reviewed by a critic at her word: forge/specs/reviews/20261222-knowledge-code-review.md, twelve findings, four of them wrong behaviour against the idea:
- a permission the person gives is stored as a plain note and can be left out of a request, though the idea says rights rows always come (finding 1);
- the planner is refused a row id taken from the factory's own index (finding 2);
- a release that narrows a key makes every older project's knowledge unreadable, and the only door throws all answers away (finding 3);
- no stage can mark knowledge as outdated, though the idea says it is marked with a reason (finding 4).
Less code: 18 of the 28 keys of the key table have neither a reader in code nor an instruction that writes them; the project's own ticket prefix is read and never used; about 330 to 450 lines can go or merge.
The fourth map (forge/specs/recon/20261222-t-10773IMT-journal-collect-map.md) covers journal, collect, secret_rows and paths: a verb and two flags named by no instruction, and more near-duplicate pairs, one of them two patterns for one variable form that differ on a one-letter name.
