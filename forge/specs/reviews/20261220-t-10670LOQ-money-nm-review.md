# Review t-10670LOQ: money node NM "one money road" (L-516LOQ), build t-10669LOQ

Diff: `git -C /home/user/wt/t-10669LOQ diff 5184425a..3e4f8da8` (6 files, owns only). Spec: draft-b section 4 NM; the Lead's ruling in nm.given.md (`price: unmeasured: model not recorded`; the model per launch is L-529LOQ, not NM).

## Verdict lines

- NM diff: blocker -- F1: inside one session an unknown launch is hidden by a known one, so `free status` shows a number for a partly unknown spend (failure_class: capability)
- tests (Q5): fit_with_fixes -- 2 of 2 valid mutants killed; the row for F1 is missing (F1 fix); TestPriceLine's priced rows exercise only the dead branch (F2)
- one road: fit_with_fixes -- the price goes through N3's `dashboard.Load`/`Price`, no second price; the kind table is a second copy (F3); her correction row never reaches the parked price branch (F2)
- factory node: fit -- project differs: her rate through N3 (spec line); free agent: no (0 tokens, display only); harness answer: a harness with no `usage` row gives `unknown (0 of n known)` and `price: unmeasured`, measured by the stub world (all launches no usage) in the DoD run
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F3 (`journal.TokenKinds` copies `dashboard/price.go:28 kinds`; its comment claims a join test that does not exist)
- CODE QUALITY: fit_with_fixes -- F2 (dead branch at the one caller, price.go-shaped for one model over a multi-session sum); functions within 60 lines / 3 levels (Spend about 37 lines, 3 levels)
- VARIETY: blocker -- F1 is a silent default on an unknown value (a launch with no counts inside a known session reads as known)
- architecture: fit_with_fixes -- AR-27, AR-28 (an unknown never passes) touched; the commit names them by text, not by key, and claims `free status prices through dashboard.Load/Price`, false in production after the ruling (F4)
- class completeness: walked -- siblings of "a cost written into a project file": `host_adapter/adapter.go` launchReceipt (F5); readers of old cost: `journal.Accounting` -> `dashboard/capture.go:80 Best` (F6); neighbours in Spend: across-session (fit), within-session (F1), per-kind max across events (N8 estimate, named)
- probe: 3 runs -- M1 invalid (compile), M1' killed, M3 killed; control green before each; tree clean after

## Findings

**F1 (blocks merge) -- journal.go Spend, the per-session max (lines of `per[e.Session][k]` loop and `u.Known++`).** Surface: a session's running total read from several events where one event has no count. Input (control run, scratch copy): session `a` event 1 `tokens {in 9, out 2, cache_read 1, cache_write 1, cache_write_1h 0}`, event 2 (a resumed launch whose result line gave no usage) `tokens nil` -> `Spend` = `in 9, out 2, cache_read 1, cache_write 1, cache_write_1h 0`, Known 1 of 1. Whether `usage` is per launch or cumulative (N8, unmeasured), the second launch's counts are unknown, so the session's sum is unknown; the output shows the first launch's figure as the whole. Same with event 2 lacking only `out`: `in 20, out 2` -- `out 2` is the known part standing in. The `Used` comment says "one part unknown makes the sum unknown, never the known part alone": true across sessions, false within one (a sentence claiming more than the body). The builder marked the battery row "comparison of two sums where one side has an unknown part" not applicable; the max IS that comparison. Reachable: `run.go` call writes `sr` with `res.Session` set and `putTokens(nil)` when the result line has no usage; a resume reuses the session id. The old cost rule had the same hole (keepBest ignored `unknown`); NM rewrote Spend, so it is this round's.
Fix: a kind is known for a session only when every event of that session carries it; a session with an event lacking all counts is not Known. Rows to add to TestStageSessionSpend: `resumed, one launch no counts -> unknown (0 of 1 known)`; `resumed, one launch lacks out -> in 20, out unknown, ...`. Battery row to add to forge/batteries.json `money.rows`: "a running total (largest of one session's reports) with one report unknown: unknown, never the known report".

**F2 (fix before merge; the decision is the Lead's) -- state.go priceLine, the branch after `case model == ""`.** The one caller (`view`) passes `""`, so `dashboard.Price`, the `incomplete` case and the priced `Sprintf` never run in the binary; only TestPriceLine reaches them. The parked branch is also shaped wrong for its future caller: it prices a request's whole `Sum` with ONE model, while a request's sessions can run different models (stage profiles), and it passes no correction path, while the spec's own `project differs:` sends her rate through N3's correction. Its comment still says "returned to the Lead" though the ruling named L-529LOQ. Proposed: drop the `model` parameter and the Price branch now (priceLine returns `no rate list` / `a launch has no token counts` / `model not recorded`), and let L-529LOQ's node price per session through `dashboard.Sum` with her correction path; or, if the Lead keeps it parked, the comment names L-529LOQ and the one-model and correction gaps as that node's work. TestPriceLine rows `priced`, `a model no row`, `a kind unknown` go with the branch.

**F3 (fix before merge) -- journal.go `TokenKinds` and `(*Tokens).byKind`.** A second copy of `dashboard/price.go:28 kinds` (and a third name table in byKind's map literal beside the struct's json tags; `host_adapter/transcript.go:172 kindNames` is a superset). The comment says "joined by a test": `grep -rn TokenKinds factory` hits only journal.go (positive control: the same grep finds the declaration), so no test joins them; a kind added to one side silently drops from the other. `dashboard` already imports `journal` (`maxTokens = journal.MaxTokens`, price.go:31), so the extension is one line: `var kinds = journal.TokenKinds` in price.go (N3's file: the Lead widens the round), or a join row in `dashboard/price_test.go`. Inside owns at least the false comment goes.

**F4 (not blocking; amend at re-submit) -- commit 3e4f8da8 message.** Names the invariants by text, not by key (AR-27, AR-28); says "free status prices through dashboard.Load/Price", which the ruling made false in production.

**F5 (not blocking NM; proposed node) -- sibling writer `factory/tools/host_adapter/adapter.go` launchReceipt (`Cost` json `cost`, set at :526 `unknownCost` and :571 `res.Cost`), written by `probe` into `<work_root>/host-probe.json`.** Same class as NM: a money value in a project file outside `dashboard/`, against W-658LOQ "(b) tokens in the files, prices on the dashboard page". Proposed node NM2 "probe receipt keeps tokens, no cost": owner, the Lead opens it; executor a builder on `adapter.go`, `adapter_test.go`; or the Architect rules that W-658LOQ's scope is the two request files only.

**F6 (not blocking NM; seam for N4) -- `journal.Accounting` -> `dashboard/capture.go:80` `res.Best`.** Old lines' cost rides to the page through `Captured.Best`. The brief's edge says "an old line's cost is never shown"; the spec's NM edge says N2's harness-cost column reads `not recorded` for NEW lines, silent on old ones. NM's own surface (`free status`) never shows it (verified by TestStageSessionSpend's old-line case). Proposed: N4's spec line states whether old lines' `Best` is shown; owner the Lead (N4 is escalated).

## Seam and class notes

- run.go: three local edits, nothing reordered; `StageSession` callers are run.go:921 and :967 only (grep `StageSession(` over factory, non-test).
- `journal` imports no `dashboard` (spec edge) -- held; pricing sits in `free`.
- `safeStageSession` now accepts a line with no `cost` (needed); an old malformed cost (`1/2`) still skips the line.
- N2b gap, not NM's: no test drives `call` with a result line that carries usage (stub profile `usage: "unknown: stub"`), so `putTokens(sr, res.Tokens)` with counts is covered only at row/event level (TestSessionEventTokens).
- Per-kind max mixing events (event 1 `in 10`, event 2 `out 7`) assumes cumulative `usage`: `estimate, not verified`, N8 measures it.
- Universality: the diff adds no branch on a language, runner, project or model name; scanner not read for that reason.

## Spot-checks (money battery, control values)

| row | where | result |
|---|---|---|
| absent kind unknown | journal "a kind one session lacks"; priceLine "a kind unknown" | held; but F1 within a session |
| tier edge | control: haiku-5-5 `in` 100000 (= prompt_over) -> `0.010000 USD`; 100001 -> `0.050001 USD` | held (N3's rule, NM delegates) |
| empty correction path | NM passes `""`; `Load` treats `""` as none (price.go:189) | held; her correction absent -> F2 |
| missing rate | `a model no row` -> `unmeasured: no rate for m-2` | held |
| sum, one part unknown | across sessions `unknown (1 of 2 known)` | held across, fails within (F1) |
| comparison with unknown side | per-session max | fails (F1) |

Opus control: 1M of each kind -> `37.200000 USD` = 4+20+0.2+5+8 per rates.yaml row (held). With the caller's `""`: `price: unmeasured: model not recorded` (the ruling, held). List is a folder -> `unmeasured: no rate list: rates.yaml: expected a regular file` (held). Builder's claims verified: red-before visible in the diff's minus lines (run.go `"cost": res.Cost`, journal `Cost: cost`) and by M3; "no model recorded per launch" accepted on the Lead's ruling.

## Probe

- control: DoD run green (below); mutate_once controls green.
- M1 invalid: journal.go `total, all = total+v, all && ok` -> `... all` (compile: `ok` unused).
- M1': same line -> `all && (ok || true)` (absent kind summed as 0): killed by TestStageSessionSpend (`resumed: "in 9, out 0, ..."`).
- M3: journal.go StageSession event gains `Cost: "0.1"` (only the grep can see it): killed by TestLaunchWritesNoMoney (`money in record files: .../requests/journal.jsonl`).
- `git -C /home/user/wt/t-10669LOQ status --porcelain`: empty before and after.

## Trail

- Read: draft-b section 4 NM and N2b/N3 lines; nm.given.md; nm.handback.md; crnm.brief.md; the full diff; dashboard/price.go (Load, Compute, Price, fill, cacheSplit); dashboard/capture.go Capture; journal.go Tokens, Accounting, keepBest; host_adapter/adapter.go receipt, probe, probeLaunch; install/swap.go ignoreFile; forge/batteries.json money.
- `go test -count=1 ./tools/journal/ ./tools/free/ ./tools/dashboard/ | tail -4` (worktree): `ok factory/tools/journal 2.099s` / `ok factory/tools/free 53.578s` / `ok factory/tools/dashboard 0.308s`.
- Control runs: scratch copy `git archive 3e4f8da8` in scratchpad/t-10670LOQ-1, tests `zz_critic_test.go` in journal and free; outputs quoted above.
- greps: `TokenKinds` (journal.go only); `"cache_write_1h"` (journal.go:234, :290, transcript.go:172, price.go:28); `StageSession(|Spend(` non-test (run.go:921, :967, state.go:480); `rates.yaml` (state.go:493 only in Go).
- CI: branch not pushed (`git ls-remote origin refs/heads/w/t-10669LOQ` empty, `gh run list` empty): ratchets, clone ratchet and go-crap not read.
- Commit message: no Cyrillic bytes (count 0).
