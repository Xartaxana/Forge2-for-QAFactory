# Plan re-review: fixes after the outside review of 1.0.0, revision r1 (t-10836NRG)

Verdict: blocker
failure_class: spec (one blocking finding, closed by rewording one clause in three places; the design stands)

Reviewed: `forge/specs/20261223-review-fixes-spec.md` at 4e811b63 against the first review, the sixteen rulings and the code under `factory/`.

- G1: blocker -- the door sends a done action to `not_done`, and the same brief says `not_done` is only for what was not done (1)
- G2: fit -- finding 4 of the first review is closed; the only row that breaks is the one the spec names
- S1: fit_with_fixes -- the command text can lead the agent to join `--file` and `--option`, which the spec now refuses (2)
- S2: fit -- the reader with no executable is given no command it cannot run
- Tests: fit_with_fixes -- one existing check would pass for the wrong reason (4)
- One road: fit -- no language, project or harness branch
- Factory node: fit -- `project differs:`, `free agent:` and the harness line are all present
- Variety: fit -- a second failure is a debt line at T2 to T5; `route_doubt` ends like every other T1 form problem
- Duplication and consistency: fit -- one reader in `local`; `RegularFile` there reads inside a root, so it is no substitute for a path given by the person
- Code quality: fit_with_fixes -- functions at the complexity limit are not named (3)
- class completeness: walked every line in the briefs and prints that speaks of `not_done`, evidence, `--option` or a return; every existing test row that reaches the changed gates. Leftovers: none.

## The three questions

1. **Can a weaker builder build it without guessing?** Mostly. It would guess in three places: how to split functions already at the limit (3), what the absent-redactor check becomes (4), and how a problem names a `not_done` or `path` row that has no name (5).
2. **Does a new refusal leave a stage with no honest door?** Yes, one: an action that was done, but whose result can no longer be seen (1). The refusal of `--option` with `--file` has a door (drop `--file`), though the command text can lead into it (2).
3. **Does a changed text contradict its own brief?** Yes: item 9 against the door, both in the returned executor's brief (1). The command text, which is no brief, also disagrees with `part_ask_led` on option questions (2). The new `gate_return` text does not: it stands last and says outright that the stage has already run.

## Findings

1. **[blocks] G1 items 3, 8 and 9: a done action with nothing left to look at has no honest row.** Spec lines 71, 80 and 81.
   - The door: "an action whose result is not there moves to `not_done` with `why`". Item 9, in the executor's brief: "`not_done` is only for what was not done." `next.go::sendBack` puts the whole brief and the problems in one file, so the returned subagent reads both.
   - Input: a done row "reset the stand" or "sent the test e-mail", with no evidence; the stand has been used since. The fresh subagent finds nothing to save. The door tells it to use `not_done`; the brief forbids that. If it obeys the door, `state.go::leftNotes` may print "not done: reset the stand" to the person, although it was done. If it obeys the brief, it can only invent a file or redo the work, which ruling 16 wants to prevent.
   - This is finding 1 of the first review in a smaller form. It comes from ruling 16's wording.
   - Fix, the same meaning in all three places. Door (items 3 and 8): "an action whose result can no longer be seen moves to `not_done`, and its `why` says that the record calls it done and nothing shows it now". Item 9: "`not_done` is for what was not done, and for an action whose result nothing can show any more; its `why` says which." Add an edge row: such a row is accepted.

2. **[fix before build] S1 item 4 against the fourth line of `common.command_text`.** Spec lines 209 and 226.
   - The ban and changes questions print `factory free said --task <id> --question <n> --option keep` (or their own option). The command text makes an exception only for `free resume ... --choice`; every other reply goes "to the `free said` command the print names as `--file <reply file>`, whatever it says". `part_ask_led`, printed with the question, does say that such a question is answered with its own command, so the agent holds two instructions that disagree.
   - Input: the changes question, and the person says "keep". An agent that joins both runs `... --option keep --file .light-factory/reply.md`. Today the redirected form works, because `saidWrite` ignores standard input when there is an option; after the change it is a usage refusal. It costs one turn, since the refusal can name the way out.
   - Fix: extend the exception in the command text to both forms: "If the question's answer line is `free resume ... --choice <...>` or `free said ... --option <...>`, run that command with the one offered word their reply names". The register golden follows. Keep the refusal.

3. **[fix before build] Functions at the complexity limit.** Spec, S1 item 3, G1 items 6, 7 and 13.
   - `forge/budgets.json` allows 15 (`go_cyclomatic`). Measured with the repository's own counter: `next.go::said` 15, `ask.go::saidQuestion` 15, `state.go::view` 14, `gates.go::gateSave` 13. One new branch in `said` is over. So is item 13 written inside `view`, since it tests for present, not null and not a list. My own one-function draft of the `gateWork` rows scored 17.
   - The check runs on CI only, so the builder would learn it late.
   - Fix: one sentence saying that the flag checks of `said`, the `questions_open` line, and the row checks of T2 and T4 each go into a helper.

4. **[fix before build] S1 tests: the absent-redactor check goes empty.** `factory/tools/collect/collect_test.go:120` runs `Run(s, []string{"words"}, ...)` with no redactor and expects any error. Once `words` alone is a usage refusal, the check passes without reaching the redactor. The spec names `TestRunUsage`, but only its table.
   - Fix: say that this call passes `--file` with an existing file and asserts "secret redaction is unavailable".

5. **[fix before build] G1 items 4 and 7: how a row is named.** Item 2 says "its action, or its number when it has none". Items 4 and 7 say only "names the row". A `not_done` row with no `what` has no name, and a row with neither field may give one problem or two.
   - Fix: "named by `what` (a `path` row by `action`), or by its number from 1; one problem per missing field".

## The first review's findings and the rulings

| # | in the spec | judged against the code |
|---|---|---|
| 1 | items 2, 3, 8, 9 | the file door and the copy from outside are right; the last clause is finding 1 |
| 2 | items 6, 10 | right; the answer file always exists by then or is itself refused |
| 3 | item 1, sweep | right; the sweep table matches the reads I walked in `gates.go`, `state.go` and `save.go` |
| 4 | G2 item 4, edges | right; I computed all four shares, and 2 main with 3 ordinary also holds (a quarter against a sixth) |
| 5 | S1 edges | right; `writeReply` bounds the whole file, and the "less the head line" rule matches its arithmetic |
| 6, 11 | S1 item 1 | right; `local` is imported by both sides, and `local.Cause` drops the repeated path |
| 7 | Shared | present and true |
| 8 | G1 and G2 tests | right and complete, by a run (see spot-checks) |
| 9 | S1 table | complete against my own search; for the command text see finding 2 |
| 10 | S1, not owned | right |
| 12 | G1 edges | right; `Place` cuts `#`, `::` and a trailing line number |
| 13 | item 13 | right; the key stands in `save.json`, read only by `view` |
| 14 | item 12 | right; the brief does show the quoted form, and an object is read as today |
| 15 | S2 item 1 | right |
| 16 | item 11, live proof | the text is right; the door's wording is finding 1 |

## What the edit added

- **Item 7 (pages of a `path` row): fit.** A string there is dropped by `saveSteps` today. `pathSteps` still lists the page under "across the request", so only its tie to the action is lost. The door is plain: write a list.
- **The shared reader: fit.** No import cycle. Its refusals fit each noun, and the request's texts stay where tests look for them.
- **`gate_return`: fit.** It works for a planner, a checker and an onboarding stage as well as the executor. It covers a stage that died before writing, and keeps the words `stub_test.go` searches for.
- **Estimate of 120 lines: plausible.** My draft of the gate part alone added 47 non-blank lines and removed 16, with a shortened door.
- **Witness: right set of packages.** `./tools/free` with my draft took 229 s here.

## Spot-checks

- I drafted the gate changes of G1 (items 1 to 4, 6 and 12; not 7 or 13) and G2 item 1 as a Go overlay and ran the whole of `./tools/free`. Exactly three rows failed: "26 two main", "T2 not_done only" and "T2 plan before the update". These are the three the spec names.
- Goldens: a search of `golden.json` for each changed sentence finds exactly the cases the spec lists: three PLAN, three EXECUTE, FINAL, "gate return", two scope cases.
- Commands and standard input: my search over `factory/` found no printed place missing from the S1 table.
- `--option` in `craft-pages.yaml` and START.md: no line; the same search for `--choice` finds two in `craft-pages.yaml` (control).

## Trail

- Read whole: the spec, the first review, the rulings, `next.go`, `free.go`, `collect.go`, `package_data.go`, START.md. In part: `gates.go`, `state.go`, `run.go`, `ask.go`, `feed.go`, `save.go`, `brief.go`, `entry.go`, `paths.go`, `assignments.yaml` (the free rows and parts), `gate-rules.yaml` T1 to T5, `craft-pages.yaml` command text, `go_metrics/main.go`, `forge/budgets.json`, the test files named above. `factory/RULES.md` and the frame spec: searched lines only (universality, AR-1, AR-2).
- Run: `go test -overlay <scratch>/overlay.json -count=1 ./tools/free` from `factory/`: FAIL with the three rows above, 229.392 s. The complexity counter of `forge/tools/go_metrics`, copied to scratch, over five files.
- Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/222684005768/scratchpad/t-10836NRG-1`. `git status --porcelain factory` prints nothing afterwards.
- probe: none -- plan gate, no built behaviour to break yet.

## Not looked at

- What a live stage does with the new texts: only the walk of 1.1.0 shows that.
- S1 and S2 were judged by reading, not by a draft; `./tools/collect`, `./tools/rows`, `./tools/host_adapter` and `./cmd/factory` were not run.
