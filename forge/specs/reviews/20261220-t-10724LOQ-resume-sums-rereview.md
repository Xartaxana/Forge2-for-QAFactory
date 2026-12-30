# Re-review t-10727LOQ of the t-10724LOQ fix round: sums over a resumed session's launches (L-548LOQ)

Diff `1744790d..4ccc76e6` (commits 49654cec, 4ccc76e6) in /home/user/wt/t-10724LOQ, 9 files, +173/-86. Findings F1-F7 are from review t-10725LOQ (20261220-t-10724LOQ-resume-sums-review.md). The Lead's rulings are E2 over E5, and F6 wording "estimate, not verified" with no new mark.

verdict: fit_with_fixes -- 0 blocking; fixes R1-R4 (none blocks the merge, all are fixed before it)

F1 money tier: fit -- the transcript side is priced per request. A launch-side sum of several requests over the lowest prompt_over prints `unmeasured: prompt tier of a summed session`. A one-request launch is priced as before. The control value USD [private] reproduces (empirics 1).
F2 kind a launch lacks: fit -- S15 names `cache_write_1h (launch 2 of 2 gave none)`. Probe 1 is now killed by S15, which is the class probe 2 of t-10725LOQ left alive.
F3 duplication: fit -- journal.SumLaunches is the one sum, called by Spend and by capture `verdict`. sessionCounts, eventCounts, launchSums and sumKind are removed.
F4 harness row: fit_with_fixes -- the profile row `usage_scope`, its one reader (Launch.tokens), the carrier journal.Tokens.ScopeLaunch and the commit's harness answer are all there. R1 and R2 are open.
F5 builder report: fit_with_fixes -- the report (similar:, friction:, red-before line, DoD tails) is not attached to this dispatch either. R3 (request).
F6 launch.go comment: fit_with_fixes -- R4: one clause reads as a code behaviour that does not exist.
F7 AR-n in commit: fit -- both commits name AR-27 and AR-28.
tests: fit -- 3 probes, 3 killed. S15, S16, T1, T2 and the journal scope row each kill a mutant or a revert of their fix. The shipped-row check is a join check (see spot-check 4). No duplicate row.
DUPLICATION AND CONSISTENCY: fit -- none found: grepped `+= v$`, `byKind\(`, `json.Marshal\(t\)` and `priceRequest\(` over factory/tools. SumLaunches is the only per-launch sum. `money` reuses `priceRequest`, `Price`, `Sum` and `promptTokens`. It does not reuse `c.priced`, on purpose: both sides are priced on one day (spot-check 3).
CODE QUALITY: fit_with_fixes -- R5: journal.go SumLaunches (journal.go:287-313) reaches nesting 4 (`for` > `for` > `if` > `if lacked[k] == 0`, about journal.go:298-305). verdict (capture.go:798-839, 42 lines) and money (capture.go:844-879, 36 lines) are within limits. No dead branch, no unread result.
one road: fit -- the scope is a data row of the host profile with one reader. The code names no harness. An absent or unknown row takes the same road for every harness: one launch unchanged, several launches not measured or unknown.
factory node (project differs / free agent / harness): fit -- the commit answers `project differs: n/a -- package-internal`, `free agent: no`, and `harness:` (claude-code `launch` as measured; codex has no row and `resume_argv: []`). A harness no package file names gets no row, so a multi-launch session is `not measured: usage scope of launch i of n unknown` and never blocks.
VARIETY: fit -- an unknown scope is named, not blocked, with no silent default and no hand-off to a person (S16, H7). The one exception is R1, on input no writer produces.
architecture: fit -- AR-27 and AR-28 are named. The producer (host_adapter Launch.tokens) and its readers were walked both ways: free/run.go putTokens/rowTokens (JSON into journal.Tokens, tag kept), journal.Spend, capture verdict via journal.Stage, host-probe receipt (no reader, see R2).
siblings (free/state.go spend, two result lines): fit -- the direction is right, and a node is proposed for the two-line premise (Seam notes).
ratchets: none touched. CRLF: 0 in all 9 files. Cyrillic in the diff and commit text: 0 (control `проба` gives 5).
class completeness: walked the kind-missing axis (one launch, several launches, scope-only tokens, a nil launch), the tier axis (one request, one launch of several requests, several launches, under, at and over the tier), the scope-value axis (`launch`, absent, another word, 0) and every holder of the tokens map (free row, journal event, probe receipt). R1 and R2 are the neighbours found.
probe: 3 runs by forge/tools/mutate_once.py --root /home/user/wt/t-10724LOQ, each with its control green: killed, killed, killed. `git status --porcelain` printed nothing before and after each run.

## Findings

R1 (F4; fix before merge, not blocking; journal.go:68-81 `Tokens.valid`). The guard "`tokens:{}` says nothing" is `*t == (Tokens{})`. A Tokens holding only `usage_scope_launch` now passes it. Input: one launch whose journal event has `"tokens":{"usage_scope_launch":1}` and a transcript with one request. Output: `agree` with no kind compared (scratch Z1). Before the diff that line was skipped as invalid, so E4 ("one launch unchanged") does not hold for this input. A second case: `"usage_scope_launch":0` counts as scoped, because the reader checks presence only (Z2). No factory writer produces either line: Launch.tokens adds the marker only when `out != nil`. So this does not block, but it is the reader's half of the F6 invariant and the AR-27 direction. Fix: valid() refuses a Tokens with no kind (`len(t.byKind()) == 0`) and a ScopeLaunch other than 1, plus one row in the journal's validity table.
R2 (F4; fix before merge, not blocking; host_adapter/adapter.go:183). The receipt's `Tokens` doc says "the test launch's counts by kind", but the map now also carries `usage_scope_launch`, which is no kind. Nothing reads it (grep `Launch.Tokens` and `"tokens"` over factory/tools: only free/run.go). Fix: one clause in the doc naming the marker.
R3 (F5; request, not blocking). Attach the builder's hand-back for this round (similar:, friction:, red-before lines of S15, S16, T1, T2 and the journal scope row). I ran the DoD as the control.
R4 (F6; fix before merge, not blocking; launch.go:524). "(a launch with two result lines is not measured: ...)" reads as the code's behaviour, but the code keeps that line's counts, the readers add them, and there is no mark (the Lead ruled no new mark). The sentence claims more than the body does. Fix: "two result lines in one launch were not in the measurement; taking that line's counts as the launch's is `estimate, not verified`".
R5 (code quality; fix before merge, not blocking; journal.go:298-305). The nesting of 4 can be flattened by recording `lacked[k]` with `cmp.Or(lacked[k], max(unscoped, i+1))`, or by a `continue` on a known kind.

## Seam and class notes

- free/state.go `spend:`. An event written before this change has no ScopeLaunch, so its multi-launch session prints every kind `unknown`. This is the right direction under AR-27 and RULES Measurement ("An unknown is never reported as a fact"). An old event carries neither the harness nor its version, so no migration can make the scope known without guessing. On main, Spend still takes the largest count (1744790d has not landed), which undercounts a resumed session. Single-launch sessions are unchanged (journal rows "two", "all kinds", "killed" green; H8). Gap: the spend line says `unknown` without a reason, while capture names one. That is the existing form of `Used.String`, so I raise no finding. No node is needed for the direction.
- Two result lines in one launch, and the format the row was measured on. Proposed node (the Lead opens it and gives the id; owner the Lead; executor a scout with Bash and Claude Code; waits on nothing): one measurement of a resumed launch with a tool call under the profile's own argv (`--output-format stream-json --verbose`; the README measured `--output-format json`). Count the `type: result` lines per launch and compare their usage with the transcript. Why a node: capture checks each session against the transcript, so a wrong scope there prints `differs`, but Spend's sum has no such check and prints a figure. The row's carrier is the json format, so its holding for stream-json is `estimate, not verified`.
- L-551LOQ (2-decimal money) waits for capture.go. `money` now returns `unmeasured: prompt tier of a summed session`, a new word that node's formatter must pass through.
- Base: d77b588e is not on origin/main, whose tip 1cfd1426 is a separate squash line (main-only 4, branch-only 1385). Landing is the Lead's call.

## Spot-checks

1. Money empirics (scratch TestRRHaiku: claude-haiku-5-5, shipped rates.yaml, the README's 3 launches and 4 requests):
   - H1, exact: `agree`.
   - H2, launch 3 off by one `out`: `differs: out from [private] to [private]; money unmeasured: prompt tier of a summed session`. The launches' prompts sum to [private] > 100000.
   - H3, launch 3 with cache_read 40000 (sum [private], under the tier): `money from USD [private] to USD [private]`. The transcript side equals the per-request control USD [private], not the wrong summed-as-one USD [private].
   - H4, one launch carrying requests 3+4 (prompt [private]): `from USD [private] to USD [private]`, equal to q3 [private] + q4 [private].
   - H5, one launch of one request: `from USD [private] to USD [private]`, priced as before (E1, E5).
   - H6, one launch of 4 requests over the tier: `unmeasured: prompt tier of a summed session` (E2).
   - H7, the second launch unscoped: `not measured: usage scope of launch 2 of 2 unknown`.
   - H8, one unscoped launch: priced as H5 (E4).
2. Boundary: `Bucket` takes the high tier on `prompt > PromptOver`, and the new gate uses the same `>`. At the threshold every request in the sum is at or under it, so the low tier is exact. The gate checks every row of the model, which is the same as checking the lowest one.
3. Day: `money` prices each transcript request and the launch side on one day (`slices.Min(t.days)`, as before the diff). `c.priced` would use each request's own day and price the two sides on different tariffs. Not a finding.
4. The shipped-row check in TestCallTokens reads data/hosts/claude-code.yaml through `ResultFields`. A key misspelled in the yaml or a tag misspelled in Go would otherwise turn every claude-code resumed session into unknown without a sound. It is a join of tag to data, not a pin on role text.
5. The `kinds` filter in TestKindsJoinJournal and TestUsageRowRefused leaves out `usage_scope_launch` only. A new token kind still turns both red.
6. T1 kills a revert of the transcript side to one summed price: the two 60000 requests sum to 120000, over the tier, which would give USD 1.2004 instead of 0.12004.

## Trail

- Read: the verdict t-10725LOQ; the fix diff (all 9 files); RULES.md whole; the README of 20261220-resume-usage; rates.yaml haiku rows; hosts/claude-code.yaml (launch block); codex.yaml `resume_argv`; capture.go 565-600, 700-879; price.go 30-40, 220-235, 290-330; journal.go 55-81, 200-215, 244-327; launch.go 60-80, 515-553; adapter.go 176-186, 560-575; free/run.go 895-990; launch_test `usage-last`; worklist L-548LOQ, L-551LOQ; commit messages.
- Control, the DoD command from the worktree (`cd factory && go test ./tools/dashboard/ ./tools/journal/ ./tools/host_adapter/ -count=1`): `ok factory/tools/dashboard 2.575s`, `ok factory/tools/journal 3.261s`, `ok factory/tools/host_adapter 1.054s`.
- Scratch tree /tmp/claude-0/s/381213511738/scratchpad/t-10727LOQ-1/factory (git archive HEAD): TestRRHaiku (H1-H9 above; H9, two launches under the tier: `from USD 0.001838945 to USD 0.001838445`); TestRRScopeOnly: `Z1 => agree`, `Z2 => agree; not compared: out (launch 1 of 2 gave none), cache_read (...), cache_write (...), cache_write_1h (...)`.
- Probe 1, journal.SumLaunches: `delete(sum, k)` -> `_ = k`, TestReconcile (tools/dashboard). Control PASS. The mutant fails on S15: `got "differs: cache_write_1h from 3 to 5; money from USD 0.000045 to USD 0.000055; not compared: ..."`. `outcome: killed`.
- Probe 2, the scope check: `if unscoped == 0 && (t == nil || t.ScopeLaunch == nil) {` -> `if unscoped == 0 && t == nil {`, TestStageSessionSpend (tools/journal). Control PASS. Mutant: `resumed, a launch with no scope: "in 12, ..."`. `outcome: killed`.
- Probe 3, the E2 gate: `if launches > 1 || len(t.reqs) > 1 {` -> `if launches > 1 {`, TestReconcileTier. Control PASS. Mutant: T2 `money from USD 1.2002 to USD 0.12004`. `outcome: killed`.
- CI: the branch has no upstream (`git branch -vv`), so there is no run to read. Universality scan: not run (t-10725LOQ: not judged locally under python 3.13).
