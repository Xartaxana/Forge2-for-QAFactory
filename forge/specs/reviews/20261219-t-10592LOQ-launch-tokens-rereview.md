# Re-review t-10606LOQ: N2b launch tokens, fix rounds (w/t-10592LOQ 0162c8db..5e6b63a0; first verdict t-10597LOQ)

verdict: fit_with_fixes
blocking findings: 0
failure_class: n/a (no blocker)

## Verdict lines

- F1 (tokens from two lines): fixed -- `best, have, res.Tokens = c, true, l.tokens(line)` (launch.go:514). The counts come from the line whose cost is kept, so a line with no usage leaves none (E2, E3, E7). The comment now marks F8 as `estimate, not verified (N8)`. Row TestCallTokensSameLine; probe M2 killed.
- F2 (duplication): fixed in part -- strictObject is reused, tokenKinds is derived from kindNames and joined to journal.Tokens by a test row, and maxTokens is one constant (journal.MaxTokens). Left open: R1 (checkUnknown took the looser of the two rules, and launch.status keeps a third form) and R3 (dashboard `kinds`, a fourth kind list).
- F3 (readCappedLine doc, cap boundary): fixed -- the over-cap test runs on the trimmed content (transcript.go:259-266), and the doc says the caller decides at EOF. Rows cover cap-1, cap and cap+1, CRLF at the cap, and an unterminated line at cap and cap+1.
- F4 (Why beside Main): fixed -- found returns `Found{Why}` alone (transcript.go:637), which matches Found's doc. Transcript.check refuses a bad children pattern at load (row "F4 children pattern").
- F5 (empty or absent usage row): fixed -- a launch profile (result.type set) with no usage row, `null`, `{}`, `""` or an empty path is refused naming `launch.result.usage` (V1, P2, P3). A status-only profile passes (V2, V3), and codex and the stub carry `unknown: <tried>`. The left-over is R1: `"unknown:"` with nothing tried now passes (V4, V5).
- F6 (`tokens:{}`): fixed -- rowTokens returns nil when no kind decodes (run.go:966, with a run_test row), and journal `Tokens.valid` refuses `{}` (probe M3 killed). Seam note S1 covers the read side.
- F7 (AR-n, downgrade line): fixed -- d5253321 and 5e6b63a0 both name AR-28, and d5253321 carries "Downgrade not supported: ... `unknown: <tried>`". The builder's mechanical layer (DoD tails, report) is still not attached to the brief: a request, not blocking.
- round-2 adds: fit -- `check(launches)` with launches = `l.Result.Type != ""` (launch.go:169); stub usage `unknown: stub` (stub_test.go:215; the free tests are green); price.go `const maxTokens = journal.MaxTokens`; the tokens-ride-the-cost-line comment matches E4, E5 and E10.
- border (new code): new functions are `checkUnknown` and `isTotal` (transcript.go), plus three test functions. New branches: `check` gets launches/empty-row/empty-path; Transcript.check gets a children-pattern Match; `found` returns early; readCappedLine gets a post-trim over check; journal `valid` refuses an empty Tokens; rowTokens refuses an empty Tokens. Every one serves F1-F6. The children-pattern refusal at load is the builder's route for F4, a typo check of the same kind as the kinds-key refusal. Nothing goes beyond the verdict's fixes.
- tests (Q5): fit_with_fixes -- the rows sit at doors, cite the first review as their source and are killed 3/3. R2: TestUsageRowRefused never reads its `want` text. No duplicate: TestReadCappedLineCap (readCappedLine at cap 10) and TestReadLineCap (readLine at maxResultLen) are different doors. No new file.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- R1 and R3. Grepped: `HasPrefix(...\"unknown:` (2 hits: launch.go:177, transcript.go:98); `MaxTokens|maxTokens|1_000_000_000_000|1e12` in Go (journal.go:63 is the only literal); `"cache_write_1h"` in Go (transcript.go:170, price.go:27).
- CODE QUALITY: fit_with_fixes -- no new function over 60 lines or 3 levels. The checkUnknown doc ("the one rule of a string row") is false while launch.go:177 keeps its own rule (R1). `isTotal` is a 1-line helper used once (low, no fix asked).
- one road: fit -- no host, language or project branch. The usage refusal keys on the data key `result.type`, not on a host name, and codex and the stub reach the same check with `unknown: <tried>`. No exclusion stays (universality tail: only the old `default: factory/data/record-schema.yaml:4`).
- factory node: fit -- N2b's `project differs:` and `free agent:` answers are unchanged (draft-b N2b).
- VARIETY: fit -- an unknown count is absent, never 0 (E3, E4, E6, E10). A profile without the row is refused at load with a door text naming the row and both forms, never a silent default.
- architecture: fit -- AR-28 is touched and named in both commits. Walked: launch.results -> Result.Tokens -> free putTokens/rowTokens -> journal.StageSession -> safeStageSession -> journal.read; both twins of `valid` (write and read) see the same rule (S1).
- ratchets: no row added or raised. The branch is not on origin (`git ls-remote --heads origin w/t-10592LOQ` was empty; the same command without a pattern lists other heads), so there is no CI run to read. Expected reds confirmed: errcheck is 1, price.go `defer root.Close()`; go-dead is 24, all in host_adapter/transcript.go.
- hygiene: 0 CR in the diff; no Cyrillic in the diff or in the 2 commit messages (positive control: 4 of 4).
- class completeness: I walked every string-row rule in host_adapter (checkUnknown, launch.status), every kind list (kindNames, tokenKinds, journal.Tokens, dashboard `kinds`), every bound (journal, transcript, dashboard, measure/tools/price.py), and every usage-row reader (below). R1 and R3 are the leftovers.

## Findings

R1 (fix in this round, does not block alone) transcript.go:96-102 and launch.go:177. F2 asked for one string-row rule. `checkUnknown` took the transcript's prefix form `unknown:`, which accepts nothing tried. Input: profile `launch.result.usage: "unknown:"` (or `"unknown: "`). At 0162c8db this was refused ("must be `unknown: <tried>`"); now it passes (V4, V5, P4). N2 would then read it as `second sum: not measured: ` with `<tried>` empty, against draft-b N2b ("none -> `unknown: <tried>`"). Pointing the old usage rule at the looser form goes the unsafe way on a point the review left open. Meanwhile launch.status (launch.go:177) still has its own strict form, so host_adapter still holds two forms of the rule and the checkUnknown doc lies. Fix: give checkUnknown the strict form (`unknown: ` followed by non-blank text, as launch.go:177 has). Put launch.status on it, keeping status's own "never empty". Add one row: `"unknown:"` is refused for both rows. The transcript row tightens by the same rule. Shipped data passes: both codex rows and the stub carry text.

R2 (fix in this round, test quality) launch_test.go:709. The condition is `err != nil && !Contains(err, "launch.result.usage: ") && !Contains(err, want)`. It fails only when the error lacks BOTH texts. Every error from `check` starts with `launch.result.usage: `, so `want` is never read. For example, `{"in":""}` refused as "an empty row" instead of "empty path" would pass. Fix: make it `||`, so both the row name and `want` are checked.

R3 (fix in this round, or the Lead moves it with an id) dashboard/price.go:27. `var kinds = []string{"in","out","cache_read","cache_write","cache_write_1h"}` is a fourth copy of the five token kinds. It sits in a file this diff touched for the F2 class, and nothing joins it to tokenKinds or journal.Tokens. A kind added to journal.Tokens and tokenKinds passes the new join row and is journaled, but the dashboard never prices it. Fix: a join row like TestUsageRowRefused's (price.go `kinds` against journal.Tokens' tags), or derive it. price.go is N3's file, so if it is not fixed here the Lead names the node.

## Seam and class notes

- S1: journal `Tokens.valid` is shared by write and read (journal.go:204, safeStageSession). A `stage_session` line holding `"tokens":{}` or `{"in":null}` is now skipped on read as an invalid line, and its cost is lost to Spend (unknown, the safe direction). Only 0162c8db wrote `{}`, and that commit is on no other branch (`git branch -a --contains 0162c8db` lists only `w/t-10592LOQ`), so no data on main is affected. Record it for N2.
- S2: host_adapter (transcript.go) and dashboard (price.go) now import journal for MaxTokens. That is a new package edge in production code, and it builds clean (DoD green). N2 and NM keep journal as the bound's owner.
- S3: when two result lines have equal cost, the first is kept, along with its tokens (E6: the second's usage is dropped and tokens are absent). This is the safe direction and no finding.
- S4: found's comment says check refuses a bad pattern at load, but `{stem}` is filled from the main path, so a `[` in it can still make Glob fail at request time. The result is a named `Why` and no partial count, which is safe. Whether host paths can carry `[` is an estimate, not verified.
- Siblings asked. Readers of journal.MaxTokens: journal.go:73 (valid), transcript.go:27 -> :166 (count), dashboard/price.go:30 -> :247. Analog in another language: measure/tools/price.py:25 MAX_TOKENS (read by measure/tools/arm.py:114, 380, 475), outside the Go reach. Readers of the usage row: launch.go:169 (valid -> check), launch.go:531 (tokens), data/hosts/claude-code.yaml:33, data/hosts/codex.yaml:21, free/stub_test.go:215, launch_test.go stub() and its rows. (claude-code.yaml:125 `usage` is the transcript row, a different row.)

## Spot-checks

Money empirics first (clone `emp` at 5e6b63a0, scratch test calling `results` and `check`, removed with the clone). Profile kinds: in and out.
- E1: one line, cost 0.5 with in 10, out 2 -> cost 0.5, {in:10 out:2}.
- E2: 0.9 with in 100, then 0.6 with in 10 -> 0.9, {in:100}.
- E3: 0.5 with in 100, then 0.9 with no usage -> 0.9, tokens absent.
- E4: usage with no cost -> unknown, absent.
- E5: 0.5 with in 1, then cost "x" with in 100 -> 0.5, {in:1}.
- E6: 0.9 with no usage, then 0.9 with in 7 -> 0.9, absent.
- E7: 0.1, 0.9 with in 9, 0.3 -> 0.9, {in:9}.
- E8: cost string "0.4", out 10^12+1 -> {in:4} (out absent).
- E9: a non-result line with usage -> absent.
- E10: a profile with no cost row -> unknown, absent.
- V1: type set, no usage row -> refused, naming launch.result.usage.
- V2: status-only -> nil. V3: status-only with `unknown: x` -> nil.
- V4: `unknown:` -> nil (R1). V5: `unknown: ` -> nil (R1).
- CheckProfile on the shipped claude-code: P1 shipped -> nil; P2 row deleted -> refused; P3 null -> refused; P4 `"unknown:"` -> nil (R1); P5 transcript `"unknown:"` -> nil.
- Negative claims with positive controls: the `unknown:` grep hit 2; the bound grep hit journal, transcript and price; go-dead outside transcript.go returned 0 lines, against 24 total.

## Probe

Runner `python3.12 -B forge/tools/mutate_once.py --root /tmp/claude-0/s/381213511738/scratchpad/t-10606-1/tree` on a clean clone at 5e6b63a0. `git status --porcelain` printed 0 before and after each run, and the control was green inside each run.
- M1: launch.go `(u.Set || launches) && len(u.Kinds) == 0` -> `u.Set && len(u.Kinds) == 0`, TestUsageRowRefused: killed (`missing row: <nil>`).
- M2: launch.go `best, have, res.Tokens = c, true, l.tokens(line)` -> `if t := l.tokens(line); t != nil { res.Tokens = t }; best, have = c, true` (the stale-counts road of F1), TestCallTokensSameLine: killed (`usage-first: ... Tokens:map[in:4]`).
- M3: journal.go `if *t == (Tokens{}) {` -> `if false && *t == (Tokens{}) {`, TestStageSessionTokens: killed (`an empty tokens object accepted`).
3 of 3 killed, no invalid run; the tree was clean after.

## Trail

- Read: brief; first review t-10597LOQ; draft-b N2b (spec lines matching `tried>`); `git diff 0162c8db..5e6b63a0 -- factory/` in full; commit bodies of d5253321 and 5e6b63a0; launch.go 155-182, 390-410, 480-560; transcript.go 80-102, 255-292; journal.go 190-225; launch_test.go 97-110, 655-725; transcript_test.go 94-108; codex.yaml 1-30.
- DoD run (worktree; my one verification run after the last probe): `ok factory/tools/host_adapter 1.116s`, `ok factory/tools/journal 2.713s`, `ok factory/tools/free 52.268s`, `ok factory/tools/dashboard 0.027s`; `errcheck: 1 findings` / `new: go-errcheck::1 factory: tools/dashboard/price.go:159:19: defer root.Close()`; universality `default: factory/data/record-schema.yaml:4 exploratory -> entry:project-test-levels` / `listed: 1 files not judged (binary): ...a.png`. Extra: `go_checks.py dead` printed 24 `new:` lines, all in host_adapter/transcript.go.
- The worktree /home/user/wt/t-10592LOQ printed 0 lines on `git status --porcelain` at the end.
