# Re-review t-10371LOQ: part B after its fix round (a9603e7 -> 1ea26be)

verdict: blocker -- failure_class: spec (3 blocking findings, each a text fix in B; 16 of 17 fixes applied as the verdict asked, 1 applied with a residual)
fix 1: fixed: N4b (`resume --choice`, refusal off `dead_end`, a row per choice, mode branch with test, `part_dead_end`/`part_without` in R1) -- class not closed, see N1
fix 2: fixed: R1 (order, `FreeLine*` 0-2, `assignments_test.go` pin), NE (drops the last four), Q2
fix 3: fixed: NB (empty-store text literal, reproduced against `ContextWithIDs`; "nothing yet" gone from B; sha256 in `brief_test.go`)
fix 4: fixed: R1, Q1 (six kinds named; B's own rows by id list; C's list and NP's `part_grant` on C's side)
fix 5: fixed: N4a (`state.go::appendRow`, `feed.go::writeSaid`, `state.go` moved), NS, N4b, N4c (`run.go` owned), shared-file list -- but see N2 (the lock it takes)
fix 6: fixed: R1 golden on `rows/testdata/briefs/record/` by the mock's code at fd35e9c; NB fragment slots; (b), (c) left to C as brief 5 seam 4 rules
fix 7: fixed: R1 (`walkLaunches(r)` -> `FreeStages(r)` on both paths; `rows.Routes` row)
fix 8: fixed: N4a `project differs:` and owns (no `knowledge-keys.yaml`, no E7)
fix 9: fixed: NL (no `Get`, owns and DoD trimmed), Readers
fix 10: fixed: N4a (test-binary stub, modes up front, `os.Executable` + `Start`), N4b (`beat` rows) -- see N3, N4
fix 11: fixed: Common Paths, N4a, NG (root-based T2/T4, subfolder row), NB (`Record.Rel`) -- see N8
fix 12: fixed: Common, R1, NL
fix 13: fixed: R1 (0 refused, absent ungrouped; seam 5)
fix 14: fixed: N7 (five times the free run's price, 760 s)
fix 15: fixed: NE (every row, `verbs_test.go` owned) -- see N6
fix 16: fixed: NC (`s.RedactText`), NS (`knowledge_written`/`knowledge_not_written` rows, `wait` print), NB (`Slots` signature); the TESTING rule 2 item is the Lead's (seam 7)
fix 17: fixed: NL (`Launch.Call` with cap, first reply, summed durations, largest cost), N4a calls it; NM named in C section 7
one road: fit -- one launch call, one writer per file, one stub helper; N4 is a seam gap, not a second road
VARIETY: fit -- unchanged by the diff
DUPLICATION AND CONSISTENCY: N7; none else found (grepped `func TestMain` 0, control `func TestNamedVerbsAreShipped` 1; `func.*Locked` 1 in `local/store.go`)
CODE QUALITY: n/a -- plan gate
class completeness: walked every `dead_end` site of B (two deaths, `plan_form` leftover, runner gone), every caller of `appendRow` in B and C, every writer of the `running` row, every later user of the stub helper, every reader of the reordered `lines`
probe: none -- plan gate

## Findings

**N1 (blocking) N4a, N4b: two of three `dead_end` sites still have no question and no mode branch (F1's class).** Fix 1 covers only "a stage that dies twice". N4a still writes "`plan_form` -> `dead_end`" for a T1 leftover, and N4b's `wait` writes `dead_end` "runner gone". At neither site is `part_dead_end` rendered or the mode read. RULES Refusals and doors says "every `dead_end` site ... the question carries the problem ... `retry` ... `stop`" and "at a dead end in comparison or night: stopped, named -- no question". It also says "a stop that neither asks her nor names its debts ... is never allowed". Failure: in a live run the planner's plan fails T1 twice, so the state is `dead_end`. `wait` then prints the answer place and debts but no question, so the person never learns that `resume` exists. In a comparison run the state is `dead_end` where it should be `stopped`. The new edge "`dead_end` by `resume`" also leaves `choices` and `why` undefined at these two sites. Fix: one dead-end step that all three sites call. It reads the mode, renders `part_dead_end` with `why` set to that site's problem, and computes `choices` from the stage (runner gone: the stage after the last gate row). Add one test row for each site and each mode class.

**N2 (blocking) N4a `appendRow` against seam 2 and C's NQ: a self-deadlock.** B's `appendRow` appends "under `s.Locked("free-<task>")`". Seam 2 and C's NQ run `said` and the runner's last check under that same lock, and they write the `running`, `waiting` and `carried` rows inside it through `appendRow` (C NQ edges: "`stages.jsonl` `state.go::appendRow`"). `local/store.go::Locked` is not reentrant: it does an exclusive create of `<name>.lock`, loops on `ErrExist` until `s.Wait` (10 s), then returns `ErrBusy`, and it never checks the owner's pid. Failure: every `said` on a `waiting` request, and every stage end with a blocking question, fails after 10 s with "lock ... is held". Fix: `appendRow` takes a lock of its own, e.g. `free-<task>-rows`, and never the request lock its callers hold. The order is always request lock first, then rows lock. Test: `appendRow` called inside `s.Locked("free-<task>")` returns at once.

**N3 (blocking) N4b `RunnerLive`: the window before the first beat, and C's `said` claim.** `RunnerLive` = "the last state row is `running` and the latest `beat` row is younger than 3 x `HEARTBEAT_S`". (a) A runner writes `running` and only then a `beat` every 30 s. Before the first beat there is no beat at all, so `wait` sees `RunnerLive` false and appends "runner gone" on a healthy run. (b) C's `said` writes a `running` row as the claim and spawns `free run`, and B's `free run` "refuses to start while `RunnerLive` holds". If the person answers within about 60 s of `waiting`, the old runner's last beat is still fresh, so the runner `said` spawned refuses itself. Later the beat ages out and `wait` writes "runner gone": a fast answer ends in `dead_end`. Fix: liveness reads the latest of the last `running` row and the `beat` rows after it. `free run` takes over a `running` claim that has no beat after it, and refuses only when a fresh beat follows the last `running` row. Test both cases.

**N4 N4a stub helper against later nodes (fix before N4a).** The helper's steps are read stdin, write files, print `result` lines, sleep, exit, and a counter. "Later nodes add scripts only", and only N4a owns `stub_test.go`. C's NQ tests need a stub stage that runs `factory free ask` and `free said` mid-stage, and C's N4a delta needs the stage environment dumped. Neither is a script step. Fix: N4a's helper gains a `run <argv>` step and an `env` step, or the shared-file list gives `stub_test.go` N4a -> NQ.

**N5 N4a test row "Grep `stages\.jsonl` / `said\.md` over `factory/tools/free/*.go` -> one file" (Q5: a pin on script source).** When a later message names the file, for example a `wait` error in NQ's `ask.go`, `run_test.go` turns red in a node that does not own it. Cut both greps and keep the 2 x 100-row concurrency row.

**N6 NE test line, stale against C at 1ea26be.** It says the shipped rows name "`factory knowledge show`, part C". C r2 dropped `show` (QC8 (a), brief 5 section 10), and K3 says no such command exists. Drop it.

**N7 NS against the new Readers line.** Readers now says "`cli.go` -- not touched in part B". NS still says "`runAdd` calls it" (`Add`), and `runAdd` is in `knowledge/cli.go:154`, where it calls the unexported `add`. NS does not own `cli.go`. Fix: either `Add` wraps `add` and `runAdd` stays unchanged, or NS owns `cli.go`.

**N8 NB `Record.Rel` when the work root is not under the project.** `paths.Rel` then returns `inside` false with an empty path. Tests across the repo build `Work: t.TempDir()` apart from `Project` (for example `collect_test.go:42`). The value for this case is not stated. Name it: refuse with the record place's door, or fall back to the absolute path and say so.

**N9 R1 `part_dead_end`: `%(stage)s` shows an internal id (`free_execute`) to the person.** RULES Text shown to a person forbids internal row ids that are not explained at first mention. Fill the slot with the id plus the stage's role word, or explain the id at first mention. The rest of the text meets the form: choices closed, a price for each, how to answer at the bottom.

**N10 Readers count.** B says "Grep `Lines\[|\.Lines` ... 5 hits in 4 files". The same grep gives 8 lines in the same 4 files (Trail). The files and their answers stand, but the number is wrong. Correct it.

## Seam and class notes

- C's N4b delta ("NQ's `said` writes the `running` row it reads") rests on N3's definition. Designer C's text needs no change once B's fix lands.
- NL `Call` runs with "cwd = the caller's", but C's NP hello launch needs `probe/<stamp>/`. NP owns `launch.go` after NL and should add a per-call `Dir` the same way as `ToolConfig`. This is for designer C, not part B.
- The sha256 in `brief_test.go` pins role text (guidance, `host_unproven`). The earlier verdict's fix 3 asked for it. Comparing against the composed render already proves byte identity, so the literal sha could go. This is the Lead's call; it does not block.

## Spot-checks

- `walkLaunches(r *os.Root, ...)` is reached from `Walk` (`walk.go:78`) and from `checkPlanData` (`rows.go:118`, called by `Routes` via `rows.go:75`).
- Empty store `ContextWithIDs` (`knowledge.go:400-441`): body "", fence of 3 backticks, `guidance` joined with a trailing "", then `knowledge_given: []`. This matches B NB's literal.
- `context_test.go:47-51` reads the order from the row; `arm.py::cut_block` cuts from the fence to the common line. Both premises reproduced.
- `paths.Rel(root, target) (string, bool, error)`; `Store.RedactText` exists; `Locked` is not reentrant (`store.go:231-258`).
- `verbPattern` over `assignments.yaml` gives 12 named verbs; over the mock at fd35e9c it gives 0, which is control-matched on the same pattern. Extending the test to every row adds no false red.
- Brief 5 section 10: `part_dead_end` and `part_without` read (N9); `Call(stdin, resume, cap)` with `ToolConfig` as a per-call field is consistent with C's `Launch.Granted`.

## Trail

Read whole: the fix diff `git diff a9603e7 1ea26be -- forge/specs/20261216-free-stages-plan-nodes.md` (370 lines, scratchpad copy); the verdict; brief 5 sections 9-10 (diff); part C at 1ea26be (`git show`, read whole).
Read in part: part A dead-end lines (grep); RULES Refusals and doors, Text shown to a person; `knowledge.go:393-470`; `cli.go:154-186`; `store.go:231-269`; `paths.go:78-110`; `context.go:118-135`; `context_test.go:40-70`; `arm.py:633-645`; `verbs_test.go`; `rows.go`/`walk.go`/`walk_data.go` call sites.
Commands: `grep -rnE 'Lines\[|\.Lines' --include=*.go factory measure/tools/arm.py | wc -l` -> 8 (4 files); Grep `func TestMain|func TestNamedVerbsAreShipped` -i over `factory` -> 1 (verbs_test only); `grep -oP '(?:^|[^/.\w-])factory [a-z_]+...' assignments.yaml` -> 12 distinct, mock 0; `grep -n 'nothing yet'` over A, B, C at 1ea26be -> B only in its revision and NB "no nothing yet" lines, C section 1 (old text quoted).
