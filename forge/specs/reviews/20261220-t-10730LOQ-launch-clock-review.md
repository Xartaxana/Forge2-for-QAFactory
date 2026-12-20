# Review t-10732LOQ: t-10730LOQ, launch clock (L-556LOQ)

Critic of `git -C /home/user/wt/t-10730LOQ diff ed391c78..69bdbffc` (commit 69bdbffc, branch w/t-10730LOQ). Card L-556LOQ, dispatch edges and DoD as given; factory/RULES.md read whole.

## Verdict lines

- edge 1, own monotonic clock from just before cmd.Start to process end, every harness, killed launches included: fit -- launch.go:454 `t0 := time.Now()` before `cmd.Start`, launch.go:480 `res.DurationS = time.Since(t0)` after `cmd.Wait`, so the clock is monotonic. The killed branch (cap and cancel share it) returns the duration, launch.go:483. No harness field is read.
- edge 2, duration_ms gone from both profiles and its reading removed: fit -- claude-code.yaml and codex.yaml lose the key, and the summing loop in `results` is gone. A grep of factory/ finds no reader left (Spot-checks).
- edge 3, an old profile carrying duration_ms still loads: fit as the edge is written. Finding F2 is against the edge itself (failure_class spec).
- edge 4, no reader shows 0s for a launch that ran: fit_with_fixes -- the host_adapter side holds. Two roads outside host_adapter still give a launch that ran no time (F4, proposed node).
- tests (Q5): fit_with_fixes -- 3 of 3 probe mutants killed. The rows are own clock (nap), cap and the old-profile decode. The `nap.Result.DurationMS = ""` line at launch_test.go:134 sets a field nothing reads, so it is dead setup (F2).
- siblings, free/run.go own t0: blocker -- F1. It must read `res.DurationS` in this round.
- one road: blocker -- F1. One launch now has two clocks and two writers of its duration.
- DUPLICATION AND CONSISTENCY: blocker -- F1, the second clock at free/run.go:922/927. Beyond that, none found: I grepped `time.Since(t0)`, `DurationS` and `duration_s` over factory/tools.
- CODE QUALITY: blocker -- F1, an unread result at launch.go:481-487 (`killedRes` has no reader). F2 is a dead schema field at launch.go:65-67. There is no function over 60 lines and no nesting over 3 in the diff.
- factory node (project differs / free agent / harness): fit -- the commit carries `project differs: n/a -- package-internal`, `free agent:` and `harness: any harness; duration needs no harness field`. Profiles are package data (adapter.go `hostFile`, digest-pinned). The new road works on a harness no package file names, because no field is needed.
- VARIETY: fit -- on an unknown harness the duration is measured, not defaulted to 0. Nothing blocks and nothing is handed to a person.
- architecture (AR-n naming): fit_with_fixes -- F3. AR-27 is touched, and named only in a code comment, not in the commit.
- seams: fit -- the profile files lose one line, nothing is reordered, and the `Result` shape is unchanged.
- overall: blocker -- failure_class spec. The dispatch's owns left out free/run.go, the only reader of the new killed-path duration, and edge 3 asks for a dead field. 2 blocking findings (F1, F2).
- class completeness: F1 and F4 cover the axes "a launch that ran gets its time" (cap, cancel, no-session, input not written, lost) and "one clock per launch". Neighbours walked in the same artifact: every return of CallCancel (pre-Start errors: no launch ran, correct), plus the stale comment twin free/state.go:695 ("summed result durations"). Readers walked: free/run.go:937/1001, free/state.go:699, dashboard/page.go:795-834, dashboard/capture.go:507, journal.go:48/564.
- probe: 3 mutants on launch.go through mutate_once.py --root /home/user/wt/t-10730LOQ, control green, 3 killed (Trail).

## Findings

F1 (blocks merge; failure_class spec; files free/run.go:922-927, host_adapter/launch.go:481-487). The diff adds `killedRes := Result{DurationS: res.DurationS}` with the comment "so the caller gets it with the reason". The only `CallCancel` caller is free/run.go:923 (grep of `CallCancel|\.Call(` over tools: run.go:923 and adapter.go:567, the hello probe, which reads no duration). That caller ignores it: run.go:922 starts its own `t0` and passes `time.Since(t0).Seconds()` to `killedLaunch` at run.go:927, on cap, cancel and no-session alike. So the new killed-path value is read by nothing, and one launch's duration comes from two clocks. The commit's own axis-1 line says "kept -- one duration road" and "free/run.go keeps its own killedLaunch clock" in one breath, and the two halves contradict each other. Concrete failure: the next change to the launch clock in CallCancel (say, excluding the version check) leaves killed launches on the old clock while measured launches move, and the stage table then mixes two methods silently (RULES Measurement and money: two records of the same quantity). Fix: run.go:927 passes `res.DurationS`, and run.go:922 `t0` goes. CallCancel sets `res.DurationS` on every road that reaches that condition (cap and cancel through `killedRes`, err nil with no session through `res`). Also correct the stale comment at free/state.go:695 ("summed result durations", now the launch's own wall time). free/ is outside this task's owns, so the Lead widens the round to free/run.go and free/state.go. Doing it as a separate node would ship launch.go:481-487 as dead code until that node lands.

F2 (blocks merge; failure_class spec; launch.go:65-67, launch_test.go:105/134/143-147, free/stub_test.go:215). Edge 3 keeps `DurationMS` as "an ignored key: an old profile copy may still carry it". That premise has no carrier. A profile is read only from the package's own `data/hosts/<id>.yaml` (adapter.go `hostFile`, `readHost`, `load`, with the comment "The shipped data is digest-pinned: a bad file here is a bad release or a dev build"). It ships with the binary under one package digest, and no project-side or drafted profile road exists (grep `draft.*profile` over factory .go/.md: 0 hits; control `probe receipt`: 3 files). The only copies that still carry the key are the two test fixtures named above. Concrete failure with the field kept: a profile written `"result": {"duration_ms": "elapsed"}`, expecting a cross-check, loads without a word and `elapsed` is never read. With the field gone, the strict decoder refuses it as `data/hosts/<id>.yaml: not a profile`, which is the right message for a bad release. Keeping it breaks RULES Continuity ("every field produced has a reader ... or declared terminal"; a comment is no terminal declaration a profile author can see) and defeats the strict decoder this package chose. Fix: delete the field and its comment, drop `DurationMS` from the stub at launch_test.go:105, the dead line at launch_test.go:134 and the decode row at launch_test.go:143-147 (its behaviour is removed by the spec). Also drop `"duration_ms"` from free/stub_test.go:215, which is outside owns and widened with F1. If the Lead keeps edge 3, it should state the carrier of an old copy. The decision stays the Lead's.

F3 (does not block; commit message of the fix round). AR-27 (an unknown never shown as a fact) is the invariant this change serves. The commit names only "axis 1", and AR-27 appears only in a code comment (launch.go:66). The fix-round commit names AR-27 and how it is kept. It also corrects the axis-1 line once F1 lands.

F4 (does not block this diff; a proposed node for the Lead's tier to open, owner the Lead; files free/run.go:983-996, host_adapter/launch.go:489-492). These are two roads where a launch that ran still records no time, both older than this diff:
(a) `writeOwed` writes a lost launch (runner gone mid-launch) with `killedLaunch(..., 0)`, so the dashboard shows 0s for it.
(b) The "input could not be written" return at launch.go:491 drops the measured `res.DurationS`, and run.go writes no journal event for that launch at all, because only cap, cancel and no-session reach `killedLaunch`.
Proposed node: "a launch that ran always gets a journal event with a known-or-named duration (lost: the stage_start time to the takeover as an upper bound marked as such, or `unknown`; input not delivered: the killed event)". This touches owner W-672LOQ (no `unknown` word on the dashboard), so the node's spec reads that word first.

## Seam and class notes

- Meaning change of `duration_s`: older events hold the harness's own figure, new ones the factory's wall time (process start and exit included). A request journalled across the upgrade sums two methods once. Transient, no fix owed; the dashboard label "Harness duration" still reads true.
- The card's fix text said "the harness figure, where read, is a cross-check". The dispatch dropped it (edge 2), so the diff follows the dispatch. This note is for the Lead, not a builder finding.
- Profile digest change: removing a line changes claude-code.yaml's sha256, so a probe receipt goes stale ("profile changed", adapter.go:599). Every release already changes the package digest (adapter.go:468), so this costs nothing extra.
- No ratchet row and no universality allow row is added or raised. CRLF: the diff carries 0 CR bytes, and the files are LF (`file`). There is no Cyrillic in the diff.

## Spot-checks

- No validator or doc in factory/ names duration_ms: `grep -rIn "duration_ms|DurationMS"` over the worktree shows factory hits only in launch.go:65/67 and the test fixtures launch_test.go:42/105/134/143/145 and free/stub_test.go:130/215 (positive control: the same grep finds those lines; `total_cost_usd` gives 8 hits in factory/). The forge/specs hits (plan-amend:232, plan-nodes:121, recon t-10558LOQ:10) are historical records. measure/ reads the raw harness transcript, not the profile.
- free tests do not pin a duration from the stub's `Ms`: grep `duration|Ms` in free/*_test.go shows only sleeps and literal `duration_s` rows.
- CI: `gh run list --branch w/t-10730LOQ` printed nothing. Ratchets are the batch canon's, and I did not rerun them.
- The builder's report (similar:/friction:) was not attached. I judged from the commit text instead.

## Trail

- Read: the diff in full; launch.go:425-510; launch_test.go:1-57, 95-150; local/json.go:17-60 (DisallowUnknownFields); adapter.go:135-175, 201-227, 286-298, 460-475, 592-606, 650-690; free/run.go:905-1005; free/state.go:692-705; free/stub_test.go:205-222; dashboard/page.go:790-815; journal.go:555-575; factory/RULES.md whole.
- `git status --porcelain` printed nothing before the probes and after them.
- DoD and control: `cd factory && go test ./tools/host_adapter/ -count=1` gave `ok  factory/tools/host_adapter 1.205s`.
- Mutant 1: `res.DurationS = time.Since(t0).Seconds()` became `0 * ...`. Control `--- PASS: TestCall (0.62s)`; mutant failed with `two/costs/none: DurationS:0`, `own clock: ... DurationS:0`, `cap: ... DurationS:0`. outcome: killed.
- Mutant 2: `killedRes := Result{DurationS: res.DurationS}` became `Result{}`. Control `ok 0.624s`; mutant failed with `cap: {... DurationS:0 ...} the launch ran past its cap`. outcome: killed.
- Mutant 3: `t0 := time.Now()` became `time.Now().Add(time.Second)`. Mutant failed with `own clock: ... DurationS:-0.69`, `cap: ... DurationS:-0.69`. outcome: killed.
