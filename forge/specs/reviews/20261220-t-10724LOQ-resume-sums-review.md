# Review t-10725LOQ of builder t-10724LOQ: sums over a resumed session's launches (L-548LOQ, W-673LOQ, W-674LOQ)

Diff `d77b588e..1744790d` in /home/user/wt/t-10724LOQ, 5 files, +68/-30.

verdict: blocker -- 4 findings block (F1, F2, F3, F4); failure_class: spec (F1, F4: the dispatch says nothing about the prompt tier of a summed session or about a harness row) and capability (F2, F3)

capture.go verdict (second sum): blocker -- the sum agrees on the measured session (control M1), but money is priced in the wrong tier (F1), the every-launch rule has no killing row and the kind it drops is not named (F2), and the code duplicates the journal's (F3)
journal.go Spend: fit_with_fixes -- the sum per kind is right, one launch is unchanged and probe 1 is killed; the duplication in F3 applies here too
launch.go comment: fit_with_fixes -- F6 (the comment claims more than the code does)
tests: blocker -- probe 2 survived (F2); row S15 duplicates S4's behaviour (F2); the DoD world is equivalent to S13 plus the loop (spot-check 1)
DUPLICATION AND CONSISTENCY: blocker -- F3: sessionCounts re-implements journal launchSums, and eventCounts re-implements Tokens.byKind
CODE QUALITY: fit -- none found: sessionCounts has 15 lines at nesting 3, noCounts has 12 lines; no dead branch and no unread result (read capture.go noCounts..eventCounts and journal.go Spend..sumKind)
one road: fit -- one counting rule applies to every session and launch; no language, project or case has its own branch
factory node (project differs / free agent / harness): blocker -- F4: the commit has no harness answer, and the measured rule is hard-coded for every harness
VARIETY: blocker -- F4: on a harness whose resumed usage is a running total, the code sums silently, where before capture said `not measured: resumed session`
architecture: fit_with_fixes -- F7: the code comments cite AR-27 and AR-28, the commit names no AR-n; no reader is starved
ratchets: none touched; CRLF: none before or after in all 5 files (all LF)
class completeness: walked every reader of stage_session tokens (journal.Spend, capture verdict via journal.Stage, free/run.go writer, page.go reads stage times only, free/state.go prints Used.String); the neighbours are the money in the same verdict (F1) and launch.go results (F6, note N1)
probe: 3 runs on /home/user/wt/t-10724LOQ by mutate_once.py, each with its control green: 1 killed, 2 survived, 3 killed; tree clean before and after

## Findings

F1 (blocks; capture.go:841-859 `money`). Both sides are priced with one `Price` call on a summed token map, so `Bucket` picks the prompt tier from the SUM of the session's prompts, not from each request. rates.yaml gives claude-haiku-5-5 a row with `prompt_over: 100000`. Input: the README's four requests. Output: the sum priced as one request is USD 0.012037, the four requests priced one by one sum to USD 0.0024074 (scratch TestCriticHaikuTier, real rates.yaml), five times too high. Second witness, in a scratch world with a tier row at 10x: M3 (off by one `out`) prints `money from USD 3.18024 to USD 3.18022`; the flat rates give `USD 0.318024 to USD 0.318022`. M4 crosses the tier on one side only and prints `from USD 3.18022 to USD 0.241023`. That gap comes from the tier, not from the tokens. The class existed before the diff for a single launch with many requests (`t.whole`). Today the diff sends every resumed session into it, and W-674LOQ says resumed sessions are the normal case. Fix this round:
- Price the transcript side per request and sum (the launch rows are already priced that way: `Sum(parts)` in capture.go).
- On the launch side, a summed prompt at or under the model's lowest `prompt_over` is exact, because no request in it can be over the threshold. Over it, print `unmeasured: prompt tier of a summed session`, never a guessed tier (AR-27).
The DoD question gets this answer: with flat rates the money still reads right when counts are summed; with a tiered model it does not.

F2 (blocks; capture.go:731-745, reconcile_test.go S15 row). The rule "a kind counts only if every launch gave it" (`delete(sum, k)`) has no row that kills it. Probe 2 replaced it with `sum[k] += 0`, which keeps the kind with the other launches' figure (the edge forbids exactly this), and TestReconcile stayed green. The dropped kind is also not named. In scratch world M2, launch 3 of 3 gives no `cache_write_1h`, and the verdict is a bare `agree`. That breaks the edge "an unknown kind is named" and lets an unknown become a pass. A single launch cannot hit this case, so naming it keeps edge 1. Fix: rework row S15 into a resumed session where one launch lacks one kind. S15 duplicates S4's behaviour (summed counts differ; S4 already kills probe 3), so no row is added. Name the kind in the verdict, for example `; not compared: cache_write_1h (launch 3 of 3 gave none)`. The wording is the builder's; whether it must be named is the Lead's call, and naming it is the safe direction.

F3 (blocks; capture.go:731-745 and 864-872 against journal.go:268-290 and 301). `sessionCounts` is a second copy of `launchSums`: a sum per kind over a session's launches, and a kind lacking in one launch becomes unknown. `eventCounts` re-derives `Tokens.byKind` through a JSON round trip. The rule is now written twice, and the next change to it (for example the harness row in F4) has to be made in two places. Fix: one exported journal helper over `[]*journal.Tokens` returning the sums and the kinds some launch lacked, called by Spend's per-session pass and by `verdict`.

F4 (blocks; launch.go:514 comment, capture.go sessionCounts, journal.go launchSums; data/hosts/claude-code.yaml `result` block). The rule that a resumed launch's usage counts only that launch's own requests was measured on Claude Code 2.1.353 only (README). The code applies it to every harness. The profile has no row for it. On a harness whose resumed result usage is a running total (its cost already is on this one), Spend prints a doubled sum as fact and capture prints `differs`. Before the diff, capture said `not measured: resumed session` here. The commit answers `project differs:` and `free agent:` but has no harness answer (W-662LOQ). Fix: a profile row for the usage scope of a resumed launch (value `launch`, carrier the measurement), read by the profile's one reader. When the row is absent or unknown, a multi-launch session is `not measured` in capture and its kinds are named unknown in Spend; one launch stays unchanged. Add the harness answer to the commit. If data/hosts and the profile reader are outside this dispatch's owns, this is a proposed node: owner the Lead, executor a builder, waiting on nothing.

F5 (does not block). The builder's report (similar:, friction:, siblings:, red-before line, DoD tails) is not in the dispatch. I ran the DoD command as the control. Request: attach the report to the round.

F6 (fix before merge; launch.go:514). The new comment says "the counts are the launch's". The code keeps the counts of the highest-cost result line. `Call`'s doc and launch_test `usage-last` allow two result lines in one launch, and then the two differ. Fix: say "that line's counts; a launch with two result lines is not measured" (N1).

F7 (does not block; commit 1744790d). AR-27 and AR-28 are touched and cited in comments, but the commit names no AR-n. Fix: name them in the land commit.

## Seam and class notes

- free/state.go `spend:` line: no text change is needed. It prints `journal.Used.String()`, and neither it, the `Used` doc nor `priceLine` mentions a maximum or `estimate` (grep -i `largest|running total|estimate, not verified` over factory/tools; the positive control hit transcript.go `largest out`). F4 still applies to the figure it prints.
- N1: within one launch, launch.go `results` keeps one line's tokens. That is a choice of one line, not a sum taking a maximum, so it meets the edge. Whether a second result line's usage is its own is `estimate, not verified`, and needs one measurement if two-line launches occur.
- page.go and the stage table read stage times, not tokens (grep `Tokens` in page.go: only transcript rows). The non-goal holds.
- L-551LOQ waits for capture.go; F1 changes `money`, which is that node's input.

## Spot-checks

1. DoD world (scratch zz_critic_test.go): launches 2/11490/13939/3, 2/41/25428/3 and 4/161/50993/77 against the four README requests. M1 gives `agree`. S13 is the same path with two launches and one request; the third launch only runs the loop once more. Taken as equivalent.
2. One launch is unchanged: the loop in `sessionCounts` is empty; `noCounts` with len 1 and nil gives `not measured` (S3 green); Spend `0 + v` equals the old max of one value (rows "all kinds", "killed" green).
3. No sum takes a maximum: the same-shape grep `+= v$` over factory/tools hits exactly journal.go:283 and capture.go:738 (both are sums). transcript.go `keep` drops duplicates of one request key and is not a sum.
4. Magnitude: each count is at most 10^12 (MaxTokens), so an int64 sum overflows only after about 9 million launches. Launch order is the sort by At in capture.go, so "launch i of n" is chronological (S14 gives `launch 2 of 2`).

## Trail

- Read: the diff; capture.go 500-545, 690-872; price.go 300-370; journal.go 232-332; launch.go 415-541; state.go 420-500; capture_test.go 1-130; reconcile_test.go; README of 20261220-resume-usage; RULES.md Measurement and money, Universality; worklist L-548LOQ, L-551LOQ; rates.yaml; hosts/claude-code.yaml 10-40.
- Control (DoD command): `ok factory/tools/dashboard 2.560s`, `ok factory/tools/journal 1.650s`, `ok factory/tools/host_adapter 0.217s`, `errcheck: 0 findings`.
- Scratch copy /tmp/claude-0/s/381213511738/scratchpad/t-10725LOQ-1/factory: TestCriticMeasured, flat `M1 => agree`, `M2 => agree`, `M3 => differs: out from 84 to 83; money from USD 0.318024 to USD 0.318022`; tier `M3 => ... money from USD 3.18024 to USD 3.18022`, `M4 => ... money from USD 3.18022 to USD 0.241023`. TestCriticHaikuTier: `sum priced as one request: USD 0.012037; per-request sum: 0.0024074`.
- Probe 1: journal.go `sums[e.Session][k] += v` -> `= max(...)`, TestStageSessionSpend: control PASS, mutant `resumed, three launches add: "in 9, ..."` FAIL, `outcome: killed`.
- Probe 2: capture.go `delete(sum, k)` -> `sum[k] += 0`, TestReconcile: control PASS, mutant PASS, `outcome: survived`.
- Probe 3: capture.go `sum[k] += v` -> `sum[k] = max(sum[k], v)`, TestReconcile: mutant FAIL on S4, S13, S15, `outcome: killed`. `git status --porcelain` printed nothing before and after each probe.
- universality.py `--base d77b588e`: `not judged here: python 3.13, basis 3.12 ... CI judges it on push`. The branch is not on a remote, so there is no CI run to read.
