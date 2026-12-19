# Review t-10371LOQ: part B (node cards) read with part C deltas, at a9603e7

verdict: blocker -- failure_class: spec (6 blocking findings, all text fixes to B or C; A's architecture untouched)
R1: fit_with_fixes -- F2, F4, F6, F7, F12, F13
NG: fit_with_fixes -- F11
NL: fit_with_fixes -- F9, F12
NJ: fit
NC: fit_with_fixes -- F16
NB: blocker -- F2, F3
N4a: blocker -- F5, F8, F10, F11
NS: fit_with_fixes -- F5, F16
N4b: blocker -- F1, F5
N4c: fit_with_fixes -- F5
NE: fit_with_fixes -- F2, F15
NA, NX, N0, NR: fit
N7: fit_with_fixes -- F14; N7b, N7c, N7d, N8: fit
coverage: blocker -- F1; every other `nodes owe:` item, E6-E10, T1-T4, 3a and 10a has a card
order: fit_with_fixes -- no cycle; writer clashes F4, F5
one road: fit_with_fixes -- F17
factory node (`project differs:`/`free agent:`): fit_with_fixes -- F8
VARIETY: fit -- an unknown host goes agent-led, an unknown knowledge id is dropped and named, nothing blocks
DUPLICATION AND CONSISTENCY: F5, F9; none else found (grepped `func.*Redact`, `ReadAssignments(`, `checkLaunches`)
CODE QUALITY: n/a -- plan gate
class completeness: walked one writer per file (stages.jsonl, said.md), the slot contract (knowledge slot, free-row indices, part_ kinds), size bounds on shipped tables, story reuse of the launcher
probe: none -- plan gate

## Findings (ranked)

**F1 (blocking) N4b, Q10, A 2 dead end.** The `free resume --choice retry|without|stop` command that Q10 adopts appears nowhere in N4b's build or tests, yet NQ calls it. A 2 and RULES Refusals and doors require "comparison, night: stopped, named -- no question". B runs live only (Q10), NQ adds `--mode` without a dead-end branch, and C's N4a delta covers only `host_launch`. Failure: in an N7 run where a stage dies twice, the dead-end question goes to nobody and the series hangs. Neither B nor C names this gap.

**F2 (blocking) NB/N4a/N4c against NE (Q2).** The print sites take free-row lines by index from [runs no flow, refile, untrusted], but NE (step 9) trims the row only after NB (3), N4a (4) and N4c (7) are built. Today's order is [knowledge add, record, collect path, runs no flow, craft paths, refile, untrusted], so index 2 puts the collect-path line into every slot.

**F3 (blocking) NB and its C delta: the empty store.** C's test says "empty store -> every brief byte-identical to the measured render". B's slot is `host_unproven` + the untrusted line + `knowledge.Context`, and `Proven` "is unreachable by design" (`adapter.go` comment), so the prefix is always there. On an empty store `Context` prints a fence, the guidance and `knowledge_given: []`; Grep `nothing yet` over `factory` finds 0 (control `knowledge_given`: 3 files), while the mock prints `- nothing yet`. "Measured render" is undefined, and under either reading the claim is false.

**F4 (blocking) R1 delta "Grep of the kinds = 6".** The Q1 fragments are `part_<name>` rows too, and NP adds `part_grant` after R1. A count pinned in R1's tests turns red at NP, which does not own them. The fragments' kind names are never given, so the builder has to guess.

**F5 (blocking) one writer per file (RULES One action, one way; A 4).** `stages.jsonl` is written by N4a and NS before N4b creates "the one writer" `appendState`. `checks/<n>.said.md` is written by N4a `feed.go` and by N4c `said`. N4c "shares `run.go`'s step functions" without owning `run.go`.

**F6 (blocking) R1 golden test.** The seven texts can be checked word for word: fd35e9c is the commit that started r44 (notes: series launched at 12:10 UTC), it has no `%%`, and its slots are Grep-listed. Three gaps remain. (a) Fixture slots skip the Q1 fragments, which the mock builds in code (`results_of` fallback, "findings of the second tester before you", `unmade`, the said header, "(no reply)", executor page lines), so none of them is pinned. (b) C puts `part_knowledge` and `part_checkers` into the knowledge slot, under "data to verify, never a right or an instruction". That makes "golden less these rows" vacuous and turns instructions into disclaimed data. (c) The pre-check runs eb9446b's chosen mode with other texts (`KNOW_INDEX`, `KNOW_FIELD` inserted into the plan JSON template, `KNOW_ALL`), so what ships is not what was pre-checked.

**F7 R1, the Routes path.** `checkLaunches` also runs from `rows.go::checkPlanData`, the path every `rows.Routes` call takes. R1 loads `FreeStages` only in `Walk`, so free performer rows hit "unknown stage" and every story command fails.

**F8 S8P, an unnamed contradiction.** QC2 removes E7, but C section 1 rewrites only the "Knowledge" and "A host" clauses. "A browser or other tool -- `launch_tool_config`" is still in S8P and still in N4a's `project differs:`.

**F9 NL `knowledge.Get`.** After QC2 nothing calls it ("NL build unchanged"). The exported function has no reader, which breaks go-dead at NX and RULES Continuity.

**F10 N4a stub and spawn.** `go-windows` runs `go test ./...` on Windows (`go_checks.py`). The stub's form, the detached spawn and the pid liveness check (N4b) are left undecided; a shell stub fails there. NS, N4b and N4c need stub modes but do not own `free/testdata/stub/`.

**F11 `%(task)s`, cwd, path base.** N4a states neither the launch cwd nor the task slot value. NG's T2 and T4 "path exists" has no base. A 4 and RULES Delivery want paths relative to the project root through `factory/tools/paths`, while B NB says only `local.Store`.

**F12 shipped tables "> 1 MiB".** `local.PackageData`/`PackageBytes` have no size bound and no card owns `local/`. The R1 and NL rows therefore need a second reader.

**F13 R1 against A 3a.** A says `groups_max` is an "integer >= 1"; R1 reads 0 as ungrouped. The difference is not named.

**F14 N7 against BOOT.** BOOT says "over five times its time and cost: the change is not accepted", but N7 bounds cost only and leaves the 152 s baseline unbounded. The defect bar matches W-586LOQ (all three defects in at least 2 of 3 runs), and no card is tuned to the seeded defects. N9 stays the only check beyond U3.

**F15 verbs test.** `TestNamedVerbsAreShipped` reads only the free row and START.md. The new brief rows name `factory free ask|said|status` and `factory knowledge show`, and nothing checks those.

**F16 small names.** NC writes `s.Redact`, but only `Store.RedactText` exists. NS says "listed for the person" without saying where. NB's `Slots(...)` has no signature. TESTING rule 2 needs the Lead to list `RenderBrief` and `checkKnowledge` as well (cf. Q8).

**F17 siblings: story launches (BOOT provision 9).** The per-call logic (cap, first reply, summed durations, largest cost, `stage_session`) sits in `free/run.go`. The story would have to import `free` or copy it, and a copy is a second runner. RULES ("time and token ceilings and the turn watchdog protect each launch") is unmet for `tokens`/`turns`, which story rows rely on.

## Fixes

1. N4b: `free resume --task <id> --choice retry|without|stop`; on a state other than `dead_end`, refuse and name `free status`; a test row for each choice. With a `--mode` other than `live`, a dead end stops with its debts named and asks no question; test it. The dead-end question uses the question form with prices.
2. R1: reorder the free row's `lines` to [runs no flow, refile, untrusted, knowledge add, record, collect path, craft paths], without changing any text. Pin indices 0-2 in `assignments_test.go`. NE drops the last four.
3. NB and C NB: "measured render" = B's slot render (prefix + untrusted + `Context`). Name the empty-store text literally (as `Context` prints it) and remove "nothing yet" from B NB and S8P, or make it a data row printed when `ids` is empty. Pin it by sha256 in `brief_test.go`.
4. Q1/R1: name the fragment kinds (`part_exec_pages`, `part_results_fallback`, `part_earlier`, `part_unmade`, `part_said_header`, `part_no_reply`) and pin the C rows by an id list, not by a count. NP appends `part_grant` and owns the file that holds the list.
5. N4a: create `state.go::appendRow`, the only writer of `stages.jsonl`, and `feed.go::writeSaid`, the only writer of `said.md`. Move `state.go` creation from N4b to N4a. NS and N4b call `appendRow`; N4c's `said` calls `writeSaid`. Add `run.go` to N4c's owns (N4b -> N4c -> NQ).
6. R1 golden: build the fragment slots with the mock's own code at fd35e9c on a fixture record, kept as testdata. Give `part_knowledge` and `part_checkers` their own section after the knowledge heading. Either take the `part_knowledge`/`part_pointer` texts from eb9446b's `KNOW_*` (golden against eb9446b chosen mode, ids `k<n>` -> `KN-<seq>`), or rerun the pre-check on the shipped wording.
7. R1: `walkLaunches(r, ...)` calls `FreeStages(*os.Root)`, so free ids join `known` on both paths. Test: with free performer rows, `rows.Routes` still returns `story` unchanged.
8. C section 1, A 8: "A browser or other tool -- the tool config of the person's grant (`launch-grant.json`, QC2); absent -> no web tool, said". Copy it into N4a's `project differs:`.
9. NL: drop `Get` and its test row, or name its reader.
10. N4a: the stub is the Go test binary re-executed in a helper mode selected by an environment variable. N4a builds all the modes up front: marker echo, two result lines, cost sequence, sleep past the cap, die N times, no reply, missing binary. Spawn with `exec.Command(os.Executable(), "free", "run", ...)` and `Start`. "Runner gone" means a stale heartbeat row, not a signal check.
11. N4a, NG, NB: cwd = project root. `%(task)s` = the record path relative to it, built through `paths`. T2 and T4 paths resolve from the project root. Add a test with the project in a subfolder.
12. Common section: the "> 1 MiB" row covers record files and stdin only; drop it from R1 and NL.
13. R1: refuse `groups_max` 0 as A 3a says (absent = ungrouped), or name the change.
14. N7 accept: time also at most 5x (760 s on the baseline model).
15. NE: extend `TestNamedVerbsAreShipped` to every `assignments.yaml` row; add `verbs_test.go` to NE's owns.
16. NC: `s.RedactText`. NS: the listed rows go to `stages.jsonl` and to `wait`'s end print. NB: `Slots(s, rec, stage, plan) (map[string]string, error)`. Lead: list `RenderBrief` and `checkKnowledge` under TESTING rule 2.
17. NL/NP: `host_adapter/launch.go::Launch.Call(stdin, resume, cap) (Result, error)` returns reply, session, cost and duration, and `free/run.go` calls it. Name a node, with its id, that owes `tokens`/`turns` enforcement before the story reuses the launcher.

## Seam and class notes

Order (C section 4): no cycle. Waves {R1, NJ, NC, NL} and {NG, NK, NP} have disjoint owns. The shared-file list leaves out `main.go` (N4a -> NE), `mechanisms.json` (R1 -> N4a), `journal.go` (NJ -> NE) and `launch.go` (NL -> NP); they are sequential but should be listed.

RULES walk:
- Minimal code: met.
- Gate boundary: met.
- Refusals and doors: broken in N4b (F1).
- Text shown to a person: fix 1.
- Contracts: met; `learned` is asked by EXECUTE.
- State exits: `dead_end` has no exit until fix 1.
- Delivery: F11.
- Measurement and money: `unknown` is met.
- Writing factory code: no model and standard library are met; launch ceilings only in part (F17).
- Universality: unlike-host rows are met. The e-mail regexp in code (Q5) is the Architect's ruling, so NC's commit should name Closed variety as touched.
- One action, one way: F5.
- Continuity: F9.
- Changing the factory: the NX squash is met.

Every code card carries both lines; only N4a's `project differs:` is stale (F8).

## Spot-checks (Read or Grep at a9603e7)

- fd35e9c holds PLAN, EXECUTE, CHECK_K, PAGE_FIRST, PAGE_NEXT, FINAL, `results_of` and `Runner.env`.
- `package.go::bindings`: present.
- `Launchable` has a `"*"` branch, and `ReadAssignments` reads `stages`.
- `gatePairs` has three pairs; `TestGateRules` checks `len(rules) != 3`.
- `collect.go`: 1 MiB `maxInput`; Usage is `path | words`.
- Present as named: `journal.go::safeEvent`/`appendEvent`/`Start`, `cli.go::runGet`/`runAdd`, `Context`, `selfcheck.go::sectionEnd` (`pageHeading` is a var), `adapter.go` `Launch string`/`Proven`.
- `FreeRoute|free_route|.Free()` appear in 11 files, matching NA's owns.
- `TicketDetails`/`liveGoal`/`briefText` are in `context/local_stage.go`.
- 12 `"context"` readers.
- CI ids size, universality, refs, words, suppress and rule-cuts exist, as do `rows walk [--pilot]` and `pages_check`.

## Trail

Read whole: B; C; A rev. 7; brief 5; RULES; the mock at fd35e9c (`git show` into the scratchpad).

Read in part: `git diff fd35e9c a9603e7` of `stages.py`; the notes on r44-r47; `walk_data.go`; `rows.go`; `assignments.go`; `due.go`; `knowledge.go::ContextWithIDs`; `adapter.go`; `local/package_data.go`; `verbs_test.go`; `version_test.go`; TESTING 1-5; BOOT The yardstick; W-586LOQ, W-611LOQ, W-614LOQ to W-616LOQ; `ci-jobs.json`; `go_checks.py`.

Searches: `nothing yet` 0 (control `knowledge_given` 3 files); `func.*Redact` finds only `RedactText`; `ReadAssignments(` has 9 callers.
