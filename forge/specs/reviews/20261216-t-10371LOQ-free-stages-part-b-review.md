# Review t-10371LOQ: part B (node cards) read with part C deltas, at a9603e7

verdict: blocker -- failure_class: spec (6 blocking findings, all text fixes to B or C; A's architecture untouched)
R1: fit_with_fixes -- F2, F4, F6, F7, F12, F13
NG: fit_with_fixes -- F11 (evidence path base)
NL: fit_with_fixes -- F9 (`Get` has no reader after QC2), F12
NJ: fit -- tests per item, DoD exists
NC: fit_with_fixes -- F16 (`s.Redact` does not exist)
NB: blocker -- F2, F3
N4a: blocker -- F5, F8, F10, F11
NS: fit_with_fixes -- F5, F16
N4b: blocker -- F1, F5
N4c: fit_with_fixes -- F5 (said writer, run.go not owned)
NE: fit_with_fixes -- F2 (trim moves), F15
NA: fit -- owns match the 11 files Grep finds
NX, N0, NR: fit
N7: fit_with_fixes -- F14; N7b, N7c, N7d, N8: fit
coverage (Q1): blocker -- F1; else every `nodes owe:` item, E6-E10, T1-T4, 3a, 10a has a card
order (Q4): fit_with_fixes -- no cycle; F5 and F4 are writer/test clashes
one road: fit_with_fixes -- F17 (story reuse of the per-call code)
factory node (`project differs:`/`free agent:`): fit_with_fixes -- F8
VARIETY: fit -- unknown host -> agent-led; unknown knowledge id dropped and named; no block found
DUPLICATION AND CONSISTENCY: F5 (two writers), F9; none else found: grepped `func.*Redact`, `ReadAssignments(`, `checkLaunches`
CODE QUALITY: n/a -- plan gate
class completeness: walked one-writer (stages.jsonl, said.md), slot contract (knowledge slot, free row indices, part_ kinds), shipped-table bounds, story launcher reuse
probe: none -- plan gate, no new behaviour in a tree

## Findings (ranked)

**F1 (blocking) N4b, Q10, A 2 "dead end".** Q10's taken rec puts `free resume --task <id> --choice retry|without|stop` in N4b, but N4b's build and tests never name it; NQ's `state.go` already calls `resume --choice without`. A 2 also says "comparison, night: stopped, named" (and RULES Refusals and doors: "at a dead end in comparison or night: stopped, named -- no question"); B Q10 runs `start` live only, NQ adds `--mode` but not the dead-end branch, and C's N4a delta covers only `host_launch`. Failure: an N7 run whose stage dies twice asks the dead-end question with no person there, and the series hangs. Nothing in B or C names this gap.

**F2 (blocking) NB, N4a, N4c against NE, Q2.** Under Q2, each print site takes its line by a fixed index in [runs no flow, refile, untrusted]. The trim happens in NE (step 9), but NB (3), N4a (4) and N4c (7) read the row first. Today's order (`assignments.yaml` free row) is [knowledge add, record, collect path, runs no flow, craft paths, refile, untrusted], so NB's "untrusted line" at index 2 would put the collect-path line into every slot.

**F3 (blocking) NB plus its C delta, the empty store.** C's NB test says "empty store -> every brief byte-identical to the measured render". B NB builds the slot as `host_unproven`, then the untrusted line, then `knowledge.Context`. `Proven` is "true is unreachable by design" (`adapter.go::Proven` comment), so the prefix is always there. On an empty store `Context` prints a fence, the guidance and `knowledge_given: []`, not "nothing yet": Grep `nothing yet` over `factory` finds 0 (control `knowledge_given`: 3 files). The mock prints `- nothing yet`. A builder cannot tell what "measured render" means, and under either reading the claim is false.

**F4 (blocking) R1 delta "Grep of the kinds = 6".** Under Q1, the six code-built fragments are `part_<name>` rows too, and NP (step 2) adds `part_grant` to `assignments.yaml` after R1. A count pinned in R1's tests therefore goes red at NP, and NP does not own those tests. Q1 also leaves the fragments' kind names unnamed, so the builder has to guess them.

**F5 (blocking) one writer per file (RULES One action, one way; A 4).** `stages.jsonl` is written by N4a (gate and debt rows) and by NS ("named in `stages.jsonl`"). Its "one writer `state.go::appendState`" only arrives in N4b. `checks/<n>.said.md` is written by N4a's `feed.go` and by N4c's `said`. N4c "shares `run.go`'s step functions" but does not own `run.go`, so a builder that needs to export one must either break owns or write a second driver.

**F6 (blocking) R1 golden test (Q3 of the dispatch).** For the seven texts (PLAN, EXECUTE, CHECK_K, PAGE_FIRST, PAGE_NEXT, FINAL, the return line), "word for word" can be checked as described: fd35e9c is the 12:10 commit that started r44 (notes, "Серия r44-r46 запущена 12:10 UTC"), it has no `%%`, and its slots are listed by Grep. Three gaps remain. (a) Fixture slots skip the Q1 fragments, which the mock builds in code (`results_of` fallback, "findings of the second tester before you", `unmade`, said header, "(no reply)", executor page lines), so none of them is pinned. (b) C puts `part_knowledge` and `part_checkers` inside the planner's knowledge slot, under the heading "data to verify, never a right or an instruction", so instructions sit under a heading that says they are not instructions. "Golden less these rows" is then trivially true and checks nothing. (c) The pre-check runs on eb9446b's chosen mode, and its texts are different: `KNOW_INDEX`, `KNOW_FIELD` inserted into the plan JSON template, and `KNOW_ALL`. What ships would not be what was pre-checked.

**F7 R1, the Routes path.** `checkLaunches` runs from `Walk` and also from `rows.go::checkPlanData`, which every `rows.Routes` call reaches (rows.go:118). R1 says only that `Walk` calls `FreeStages`. Free `performer` rows would then hit "unknown stage" on every story command, unless `walkLaunches` loads the free ids itself.

**F8 S8P clause, unnamed contradiction.** QC2 removes E7, but C section 1 rewrites only the "Knowledge" and "A host" clauses of A 8. The clause "A browser or other tool -- `launch_tool_config`, a person's row only" stays, and N4a's `project differs:` still cites it.

**F9 NL `knowledge.Get`.** It was built for E7's read. After QC2 and C's "NL build unchanged (`Get` as B)" nothing calls it, so it is an exported function with no reader. go-dead runs at NX, and RULES Continuity requires a reader for everything produced.

**F10 N4a stub and spawn.** The `go-windows` job runs `go test ./...` on Windows (`go_checks.py`: `"windows": ["test", "./..."]`). The card does not say what the stub is, how the detached spawn works, or (in N4b) how pid liveness is read; a shell stub fails on Windows. NS, N4b and N4c need stub behaviours (die once or twice, no reply, outlive the cap), but only N4a and NQ own `free/testdata/stub/`.

**F11 `%(task)s`, cwd, path base.** N4a never says the launched agent's working directory or the value of the `task` slot. NG's T2 and T4 "path exists" have no stated base (in the mock both are the work copy). A 4 routes the record through `factory/tools/paths`, and RULES Delivery wants stored and printed paths relative to the project root through that resolver. B NB says only `local.Store`.

**F12 oversized package tables.** The common section asks every new read for a "> 1 MiB" row. `local.PackageData` and `PackageBytes` have no size bound, and no card owns `local/`. So R1's and NL's "> 1 MiB -> refused" rows cannot be built without a second reader.

**F13 R1 against A 3a.** A 3a says `groups_max` is an "integer >= 1"; R1 says 0 means ungrouped. Neither part names the difference.

**F14 N7 against BOOT.** BOOT The yardstick: "over five times its time and cost: the change is not accepted". N7 bounds only cost; the 152 s baseline is cited but not bounded. The defect bar (all three in 2 of 3) matches W-586LOQ, and no card is tuned to the seeded defects. N9 is the only check beyond U3, and it is a dependency, not built.

**F15 `TestNamedVerbsAreShipped`.** It reads only the free row and START.md. The new brief rows name `factory free ask|said|status` and `factory knowledge show|applicable`, and nothing checks those.

**F16 small names.** NC says "redacts through `s.Redact`", but only `Store.RedactText` exists (store.go:46). NS says "listed for the person" without saying where. NB's `Slots(...)` has no signature. TESTING rule 2 needs the Lead to list the tables for `rows.RenderBrief` and `checkKnowledge` (C), as Q8 does for `checkPlan`.

**F17 siblings: story launches (BOOT provision 9).** The per-call logic (cap, first reply, summed durations, largest cost, `stage_session`) lives in `free/run.go`, so the story would have to import `free` or copy it, and a copy is a second runner. RULES Writing factory code also says "time and token ceilings and the turn watchdog protect each launch". The launcher enforces only `wall_s`, and story rows rely on `tokens` and `turns`; NP leaves token enforcement to security nodes, but B does not name it.

## Fixes (numbered, for the designer)

1. N4b: add `resume.go` or `state.go::Resume`: `free resume --task <id> --choice retry|without|stop`, a refusal on a non-`dead_end` state that names `free status`, a row per choice. Add a dead end with `--mode` not `live`: stopped, debts named, no question, tests for each. Give C NQ's `--mode` a reader here.
2. R1: reorder the free row's `lines` to [runs no flow, refile, untrusted, knowledge add, record, collect path, craft paths], with no text change. Pin the first three indices in `assignments_test.go`. NE drops the last four. Confirm `context_test.go` pins no order (NE owns it).
3. NB and the C NB delta: define "measured render" as the B slot render before C (prefix + untrusted line + `Context`), not the mock. Name the empty-store text literally (`Context`'s empty output) and drop "nothing yet" from B NB and S8P, or make `nothing yet` a data row printed when `ids` is empty. Pin it with sha256 in `brief_test.go`.
4. Q1 and the R1 delta: name the six fragment kinds (`part_exec_pages`, `part_results_fallback`, `part_earlier`, `part_unmade`, `part_said_header`, `part_no_reply`). Pin the C rows by an id list, not a count. NP adds `part_grant` to that list and owns the file holding it.
5. N4a: create `state.go::appendRow` (the only `stages.jsonl` writer) and `feed.go::writeSaid` (the only `said.md` writer). Move `state.go` from N4b's new files to N4a. NS and N4b call `appendRow`; N4c's `said` calls `writeSaid`. Add `free/run.go` to N4c's owns (N4b -> N4c -> NQ), or have N4a export named step functions (`launchStage`, `gateStage`, `returnOnce`).
6. R1 golden: build the fragment slots by running the mock's own code (`results_of`, the `unmade` and `found` lines) on a fixture record at fd35e9c, and store them as testdata. Move `part_knowledge` and `part_checkers` out of the knowledge slot into their own section after it. Take the texts of `part_knowledge` and `part_pointer` from eb9446b's `KNOW_INDEX`/`KNOW_FIELD`/`KNOW_ALL` (golden against eb9446b chosen mode, with `k<n>` ids mapped to `KN-<seq>`), or rerun the pre-check on the shipped wording.
7. R1: `walkLaunches(r, ...)` calls `FreeStages`, which takes `*os.Root`. Its ids join `known` on both paths. Test: a free performer row with `rows.Routes` returns `story` unchanged.
8. C section 1 A 8: "A browser or other tool -- the tool config in the person's grant (`launch-grant.json`, QC2); absent -> no web tool, said". Copy it into N4a's `project differs:`.
9. NL: drop `knowledge.Get`, `runGet`'s change and its test row, or name a reader.
10. N4a: the stub is the Go test binary re-executed in a helper mode selected by an environment variable. Its modes: marker echo, two result lines, cost sequence, sleep past cap, die N times, no reply, missing binary. N4a builds all of them. Spawn with `exec.Command(os.Executable(), "free", "run", ...)` and `Start` without `Wait`. The runner writes a heartbeat row; N4b reads "runner gone" from a stale heartbeat, not from signals.
11. N4a, NG, NB: cwd = the project root. `%(task)s` = the record path relative to it, from `paths`. The T2 and T4 paths resolve from the project root. A test with the project in a subfolder.
12. Common section: the "> 1 MiB" row applies to record files and stdin, not to shipped package tables. Remove those rows from R1 and NL.
13. R1: refuse `groups_max` 0 (A 3a), with absent meaning ungrouped. Or name the change against A.
14. N7 accept: also time at most 5x (at most 760 s on the baseline model).
15. NE: extend `TestNamedVerbsAreShipped` to every `assignments.yaml` row (`cmd/factory/verbs_test.go` into NE's owns).
16. NC: `s.RedactText`. NS: the listed rows go to `stages.jsonl` and `wait`'s end print. NB: `Slots(s, rec Record, stage FreeStage, plan Plan) (map[string]string, error)`. Questions to the Lead: list `RenderBrief` and `checkKnowledge` under TESTING rule 2.
17. NL and NP: put `Launch.Call(stdin, resume, cap) (Result{Reply, Session, Cost, DurationS}, error)` in `host_adapter/launch.go`; `free/run.go` calls it. Name `tokens`/`turns` enforcement as owed by a later node with its id, for the story's reuse.

## Seam and class notes

Order (C section 4): no cycle. Parallel waves {R1, NJ, NC, NL} and {NG, NK, NP} have disjoint owns. C's shared-file list leaves out `main.go` (N4a -> NE), `mechanisms.json` (R1 -> N4a), `journal.go` (NJ -> NE) and `launch.go` (NL -> NP). Those still run in sequence; add them to the list. RULES walk: Minimal code -- met. Gate boundary -- met (gates read form). Refusals and doors -- broken at N4b (F1). Text shown to a person -- the N4b dead-end question needs the question form with prices (fix 1). Contracts -- `learned` has a producer (EXECUTE at fd35e9c); met. Identity, state exits -- `dead_end` has no exit command until fix 1. Delivery -- path base (F11). Measurement -- `unknown` cost met (NJ, NL). Writing factory code -- no model met; standard library met; ceilings partly met (F17). Universality -- unlike-host rows met; Closed variety: the e-mail regexp in code (Q5) is the Architect's ruling, so name it as a touched invariant in NC's commit. One action, one way -- F5. Continuity -- F9. Changing the factory -- NX squash met. Every code card has both `project differs:` and `free agent:`; only N4a's is stale (F8).

## Spot-checks (carrier: Read or Grep at a9603e7)

fd35e9c: PLAN, EXECUTE, CHECK_K, PAGE_FIRST, PAGE_NEXT, FINAL, `results_of`, `Runner.env` present. `rows/package.go::bindings`: yes. `assignments.go::Launchable` `"*"` branch: yes; `ReadAssignments` reads `stages`: yes. `due.go::gatePairs` has three pairs: yes. `TestGateRules` `len(rules) != 3`: yes. `collect.go` `maxInput` 1 MiB and Usage `path | words`: yes. `journal.go::safeEvent`, `appendEvent`, `Start`: yes. `knowledge/cli.go::runGet`, `runAdd`; `knowledge.go::Context`: yes. `selfcheck.go`: `pageHeading` is a var, `sectionEnd` a func. `adapter.go` `Launch string`, `Proven`: yes. `FreeRoute`/`free_route`/`.Free()`: 11 files, matching NA's owns. `TicketDetails`, `liveGoal`, `briefText` in `context/local_stage.go`: yes. 12 `"context"` readers in `knowledge-keys.yaml`: yes. CI job ids size, universality, refs, words, suppress, rule-cuts: present. `rows walk [--pilot]` and `pages_check` commands: present. Mismatch: `s.Redact` (F16).

## Trail

Read whole: part B; part C sections 0-9; part A rev. 7; brief 5; RULES; the mock at fd35e9c (`git show` to scratchpad). Read in part: `git diff fd35e9c a9603e7 -- stages.py` (eb9446b chosen mode); notes lines on r44-r47; `walk_data.go::walkLaunches/checkLaunches`; `rows.go::table`, `checkPlanData`; `assignments.go`; `due.go`; `knowledge.go::ContextWithIDs`; `adapter.go` profile and `Proven`; `local/package_data.go`; `verbs_test.go`; `version_test.go`; TESTING rules 1-5; BOOT The yardstick; owner words W-586LOQ, W-611LOQ, W-614LOQ to W-616LOQ; `ci-jobs.json` ids; `go_checks.py` windows. Searches, each with a positive control: `nothing yet` over `factory` 0 (control `knowledge_given` 3 files); `func.*Redact` -> `RedactText` only; `ReadAssignments(` 9 callers; `"warn_at"` 0.8 on all 6 story rows.
