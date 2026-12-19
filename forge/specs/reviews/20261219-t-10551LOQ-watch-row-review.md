# Code review t-10554LOQ: node Q1 (A47 K1, watch row `part_runner_watch`), builder t-10551LOQ

critic: t-10554LOQ, 19.12.2026. Reviewed: `git -C /home/user/wt/t-10551LOQ diff c83d9230~1 c83d9230` (8 files, +106 -11), against `forge/specs/20261219-free-request-quality-draft.md` node `### Q1` and the Lead's rulings (R9, R10), review t-10550LOQ (`20261219-t-10546LOQ-free-request-quality-rereview.md`), `factory/RULES.md`, frame spec section 1. Tree clean before and after every probe (`git status --porcelain` empty).

## Verdict lines

- verdict: fit_with_fixes -- 0 blocking; 4 fixes before merge (1-4), 2 for the Lead (5, 6), 1 request (7).
- `where` unchanged, `wait` waits on a fresh launched request: fit -- no hunk in `where` (`state.go:295-311`) or `wait` (`free.go:325-345`); probe M3 (door moved into `where`) killed by the `--cap 2` timing half.
- row rendered from data at every site: fit_with_fixes -- every code site renders the data row (no copy of the text in non-test Go); two render forms and a re-read of the data file where the caller already holds a maker (finding 1); copied fragments left in tests (findings 2, 3).
- refusal wording deviation: fit -- see spot-check S1: the row itself is `watch it: <cmd>`, so carrying it replaces `wait for it:` / `see`; the rest of each refusal is byte-unchanged; the old `runnable` door lacked the required `--cap` and was unusable.
- `agentLed` signature change: fit -- callers 2 (`next.go:34`, `next.go:298`), both updated; `said` on `launched` still refused with the door (`next_test.go:298`, rerun green).
- DoD grep (4) per R10: fit -- `factory free wait` in factory non-test Go: 1 hit (`ask.go:155`); `part_runner_watch` in `factory/data`: 1.
- tests: fit_with_fixes -- 3 of 3 mutants killed; duplicate sub-rows and an unchecked half of test (2) (findings 2, 3, 4).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- finding 1 (render twice, file read twice); `watchRow` helper used at 2 of 4 test sites (finding 3).
- CODE QUALITY: fit_with_fixes -- `watchDoor`'s comment claims `view` prints through it (false, finding 1); no function over 60 lines (`view` 54, `launch` 20), no nesting over 3, no dead branch.
- one road: fit_with_fixes -- every launched-road refusal and print goes through the one row, except a built form `ask.go:289` the spec's inventory missed (finding 5: fix of this round by widening owns, or a node, Lead's call).
- factory node: fit -- Q1 carries `project differs: n/a -- package-internal` and `free agent: not worse`; the diff adds no form a project holds.
- VARIETY: fit -- an unknown road gets no watch row and keeps its line (`state.go:408`, probe M2 killed); no block, no silent default, nothing handed to a person.
- architecture: fit_with_fixes -- touches AR-9 (a refusal names a usable door) and AR-25 (a `running`/`launched` state now prints its move); the commit names neither (finding 6).
- RULES pass: written below (the builder wrote none).
- class completeness: walked the watch door's sites by literal (`factory free wait`) and by built form (`continueDoor(..., "wait ...")`): `ask.go:289` found (finding 5); its readers in tests by literal (`next_test.go:292,298`, `entry_test.go:43`: copied, outside Q1's owns, finding 2); the row's twin `part_led_continue` unchanged and consistent.
- probe: M1 killed, M2 killed, M3 killed (trail).

## Findings

1. Two render forms of one row, and a second read of `assignments.yaml` (fix before merge, not blocking). `watchDoor` (`state.go:313-323`) reads the data file and renders; `launch` (`free.go:306-315`) already holds `m` over the same items and still calls `watchDoor`, which reads the file again; `otherState` (`entry.go:48`, `m *maker` is its parameter) does the same at `entry.go:65`; `view` (`state.go:408-410`) renders inline with `m.part`, so the "one render" is two code shapes. The comment `state.go:313` says "`view` and `launch` print it" -- `view` does not call it (a lying comment). Failure scenario: a later change to the row's slots (`task_id`) edited in `watchDoor` leaves `view`'s inline map behind; `TestWaitStatusRunAreReadOnly` would catch a missing row but not a slot that renders empty in only one form. Fix: one render over a maker, e.g. `func watchDoor(m *maker, id string) string` called by `view`, `launch`, `otherState`; `agentLed` and `runnable` build their maker from one read. The package's own convention passes the maker (`entry.go:22,48`, `free.go:147,181,209,232`).
2. Copied literals of the door left in tests at the same sites, and duplicate sub-rows (not blocking; spec-side). `next_test.go:292` (`next` on `launched`), `next_test.go:298` (`said` on `launched`) and `entry_test.go:43` (second start) assert the refusal by the copied text `factory free wait --task <id>`; Q1 (3) asks the rendered row, never copied. Q1's owns hold neither file, so the builder added `TestWatchRowOnALaunchedRequest`'s `next` and second-start sub-rows (`run_test.go:1455-1461`) instead -- duplicates of `next_test.go:292` and `entry_test.go:43`; its `status` half (`run_test.go:1446-1448`) duplicates the `fresh` row `run_test.go:794` read at `run_test.go:807`. Fix (Lead's widening): add `next_test.go`, `entry_test.go` to Q1's owns, convert the three asserts to the rendered row, cut the duplicate sub-rows (weakest first: `status`, then `next`, then second start); the new test keeps `wait --cap 2` timing and `run`.
3. A copied fragment and a helper at 2 of 4 sites in `run_test.go` (fix before merge, not blocking). `run_test.go:803` asserts `strings.Contains(out, "watch it:")` -- a fragment of the row's text; `watchRow` (`run_test.go:1433`) exists but `run_test.go:686` and `:794` call `render(..., "part_runner_watch", ...)` inline. Fix: use `watchRow(t, items, c.rec)` at 686, 794 and 803.
4. Test (2)'s `wait` half unchecked (fix before merge, not blocking). Q1 (2): "`status` and `wait --cap 1` on stale ... `led` ... neither the watch row". The absence check (`run_test.go:803-805`) is one extra `status` call per row; `wait` is never checked for absence (stale's and dead's `no` is `""`). Fix: drop the extra call and put the check inside the verb loop (`run_test.go:806-808`): `strings.Contains(out, watchRow(t, items, c.rec)) != (c.rec.ID == fresh.ID)`, which covers both verbs with one call each.
5. A built watch door the spec's site inventory missed (for the Lead; failure_class recon, spec side). `ask.go:289` (`askingStage`): `continue: factory free %s --task %s` with `continueDoor(rs, "wait --cap 60")` prints `factory free wait --cap 60 --task <id>` on road `launched` -- a third form of the same door (cap 60, argument order differs), not rendered from the row. The spec's grep (`factory free wait`, C2, F3) is literal and cannot see a built name; Q1's Stay line names `ask.go::news` only. Either render the row there (owns gain `ask.go::askingStage`, a row in `ask_test.go`) or name its stay with a reason (the performer's cap 60 may be deliberate). Proposed: fix in this round; else node `Q1b`, owner the Lead.
6. The commit names no invariant (not blocking). RULES Changing the factory and the critic's architecture line: the commit message names `axis 1` only, not AR-9 / AR-25 nor the RULES headings it touches. Fix: name them in the merge message or the builder's report (report not attached to this dispatch).
7. Request (mechanical layer, not executed by me): the builder's DoD run tails and red-before lines (R10: (3)'s behaviour reds at `entry.go:65` and `state.go:350`, (1)'s timing half by mutation) and the `similar:` / `friction:` lines are not attached; the commit message carries none. Probe M3 reproduces (1)'s named red; the rest is the Lead's to collect.

## RULES pass (by heading the diff touches)

- Minimal code: applies -- what gets worse without it: a resumed front agent reads `state: running` and no move (spec C2); one data row, two helpers, no tool.
- Refusals and doors: applies -- each refusal names `factory free wait --task <id> --cap 600`, in the front agent's command set (`command_text`); the old `runnable` door `see factory free wait --task <id>` omitted `--cap`, required at `free.go:37`, so it was unusable -- fixed. Doors opened in tests with `--cap 1` / `--cap 2`. On an unreadable row a refusal becomes the read error (`cmp.Or`): still a refusal, nothing written.
- Text shown to a person: n/a -- the row is read by the front agent; no wording checked by code.
- Contracts between code and roles: applies -- the state `running` on `launched` now has a printed move (status/wait).
- Identity and evidence: applies -- the state's way out is named (watch) beside the existing stop door (`entry.go:66`).
- Delivery and reporting: n/a -- no path, report or verdict touched.
- Measurement and money: n/a.
- Writing factory code: applies -- Go stdlib (`cmp`, `strings`); the row is a `part_` row with `stage: null`, printed by commands, never in a brief (no start-load change); functions under 60 lines; no CRLF (0 CR before and after in all 8 files).
- Universality: applies -- `launched` only; unknown road keeps its line (M2); Q1's `project differs:` / `free agent:` present.
- One action, one way: applies -- one data row; finding 1 (two render forms), finding 5 (a third built form).
- Continuity between stages: applies -- reworded producers' readers: tests updated (`run_test.go:686,794,845`); copied-literal readers left (finding 2); prose reader `forge/specs/20261217-entry-command-spec.md:123` (a landed spec, no edit owed).
- Changing the factory: applies -- producer (data row), readers and `amend-rows.txt` in one commit; invariants not named (finding 6).

## Spot-checks

- S1 wording deviation. Q1: refusals "carry it without its newline, wording otherwise unchanged"; the row text Q1 fixes is `watch it: factory free wait --task %(task_id)s --cap 600`. Keeping the old prefixes would read `wait for it: watch it: ...`; the remainder of each refusal (`free: request %s is running on this stand; ...; or stop it: ...` and `free: the request is already running; ...`) is unchanged. Judged within the spec. One cosmetic loss: `entry.go:66` now prints the watch command without backticks beside a backticked stop command; not a finding.
- S2 premise of the old door being unusable: `free.go:37` lists `cap` required for `wait`; `waitArgs` (`free.go:348-352`) refuses a missing cap.
- S3 negative "no other non-test site": Grep `factory free wait` over `factory --include=*.go` minus tests: 1 (`ask.go:155`), positive control is the hit itself; built forms: Grep `wait --cap|"wait"` in non-test Go: `ask.go:289`, `free.go:37` (finding 5).
- S4 `TestRetryBriefKeepsTheKnowledgePrefix` reads `briefs/3-free_plan.md`: brief n = stage_start count + 1 (`next.go:184`); two stage_starts before the dead end, so 3 is the retry's brief (matches `next_test.go:245`). It overlaps `next_test.go:245` (retry brief byte-equal to the first) plus `TestFreeRowPrintsKept`; it adds the pin `proven=false` after retry. Spec-asked (Q1 (5)); kept.
- S5 CI: `gh run list --branch w/t-10551LOQ` prints nothing (control `gh run list --limit 1`: one run); the branch has no remote head; ratchets and clone output unread -- the Lead reads them after push.

## Trail

- Read: the diff; draft lines of `## Lead's rulings` and `### Q1`; review t-10550LOQ Q1/R10 lines; `factory/RULES.md` whole; frame spec section 1; `state.go` 270-330, 380-440; `free.go` 290-364; `entry.go` 45-75; `brief.go` 38-47; `ask.go` 270-290; `next_test.go` 20-95, 200-300, 325-360; `entry_test.go` 15-48; `run_test.go` 735-800; `prints_test.go` 1-50; `COORDINATOR.md` Package changes.
- Control run (tree): `go test -count=1 -run '^(TestWatchRowOnALaunchedRequest|TestWaitStatusRunAreReadOnly|TestResumeRetryAndRefusals|TestTakeoverRelaunchesTheStageInFlight|TestRetryBriefKeepsTheKnowledgePrefix|TestFreeRowPrintsKept)$'` -> all PASS, `ok factory/tools/free 7.567s`; siblings `TestNextTakesOverARunnersRequest|TestSecondStartRefusedWithItsDoor|TestNextReturnsOnceThenDeadEndsDebtsAndDrops` -> PASS, `ok 3.335s`.
- Probe (runner `python -B forge/tools/mutate_once.py --root /home/user/wt/t-10551LOQ --target factory/tools/free/state.go --package tools/free`; control green in each run):
  - M1 `view` drops `door == ""` (watch row on a stale runner), test `TestWaitStatusRunAreReadOnly`: control PASS 1.16s; mutant `run_test.go:804: the watch row belongs to a fresh launched runner only` -> `outcome: killed`.
  - M2 `view` drops `lastRoad(rs) == "launched"` (any road), same test: control PASS 1.20s; mutant FAIL at `run_test.go:804` on the `weird` road -> `outcome: killed`.
  - M3 `where` returns `part_runner_watch` for `running` on `launched`, test `TestWatchRowOnALaunchedRequest`: control PASS 2.05s; mutant `run_test.go:1451: wait --cap 2 after 1.427268ms` -> `outcome: killed`.
- `git status --porcelain` empty before M1 and after M3.
