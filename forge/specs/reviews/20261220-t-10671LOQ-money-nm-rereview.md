# Re-review t-10671LOQ: money node NM, fix round 1 of t-10669LOQ (review t-10670LOQ F1-F5)

Diff: `git -C /home/user/wt/t-10669LOQ diff 3e4f8da8..94fc6083` (8 files: journal.go, journal_test.go, state.go, state_test.go, adapter.go, adapter_test.go, dashboard/price_test.go, forge/batteries.json; owns and given only). Against: review t-10670LOQ F1-F5 and the Lead's rulings nmr2.given.md. Non-goals respected: F6, the console line `test launch cost X`, price.go (untouched).

## Verdict lines

- NM fix round 1: fit_with_fixes -- F1-F5 closed as ruled; 0 blocking; two non-blocking fixes (R1 battery row wording, R2 a resumed no-count launch reports a weaker reason)
- F1 (Spend within a session): fit -- control values J1-J7 below: any launch of a session lacking a kind (or all counts), first or later, leaves that kind unknown; no known launch's figure stands in
- F2 (priceLine): fit -- no `model` parameter, no `Price` call; returns only `no rate list: <why>` / `a launch has no token counts` / `model not recorded`; comment names L-529LOQ (controls P1-P6)
- F3 (kinds join): fit -- `TestKindsJoinJournal` now asserts `journal.TokenKinds` equals dashboard `kinds`; the "joined by a test" comment is true; price.go untouched
- F4 (commit message): fit -- names AR-27 and AR-28 by key; the word "prices" absent; 0 Cyrillic characters
- F5 (probe receipt): fit -- `launchReceipt` writes `tokens` (omitempty), no `cost`; the kept `OldCost json.RawMessage json:"cost,omitempty"` judged below: fit
- OldCost (the builder's deviation): fit -- never written (the only production writer `probe` builds a fresh `receipt{}`, adapter.go `writeJSON(s, "host-probe.json", r)`; no reader names `OldCost`), so omitempty keeps the key out of every new file; without it `local.DecodeJSON` (DisallowUnknownFields) refuses every NP-era receipt and forces a paid re-probe (M3 shows exactly that refusal). Same form as journal.go's `event.Cost json:"cost,omitempty"` kept for old lines: one road, not a second. The edge "no money key outside dashboard/" holds for written keys; the tag is a reader of old bytes only
- tests (Q5): fit -- 2 of 2 valid mutants killed, 1 invalid (compile); red-before lines consistent (M2's FAIL text equals the builder's F1 red-before text); rows removed from TestPriceLine (`priced`, `a model no row`, `a kind unknown`) are behaviour the ruling removed; no duplicate row; TestLaunchReceiptHoldsNoCost builds one world in an existing file
- one road: fit -- no language, project or harness branch added; pricing stays N3's (`dashboard`), NM never prices; old-key tolerance is the journal's form
- factory node: fit -- project differs: her rate and correction reach the price only through L-529LOQ's node (comment says so); free agent: no (display text only, 0 tokens); harness answer: a harness with no `usage` row gives no `tokens` key in host-probe.json and `unknown`/`unmeasured` in `free status` (stub world, DoD run)
- DUPLICATION AND CONSISTENCY: fit -- `TokenKinds` copy of `dashboard/price.go` `kinds` now joined by a test (ruled); byKind's map literal is a fourth name table but a misname reads as unknown (safe) and the `all kinds` row of TestStageSessionSpend would fail; grepped `"cache_write_1h"` and `json:"cost` over factory non-test: journal.go:47 (old lines), launch.go:64 (profile field name, not money), adapter.go:186
- CODE QUALITY: fit_with_fixes -- Spend 45 lines, 3 levels (journal.go:248); priceLine 9 lines; no dead branch left in priceLine; R2's stale test comment (journal_test.go:874)
- VARIETY: fit -- an unknown kind, a nil launch, an old `cost` of any JSON type: reported unknown or read, never a block, never a silent 0
- architecture: fit -- AR-27, AR-28 named by key; twins walked: Spend -> `Used.String` and `priceLine` (both produce `unknown`/`unmeasured` on J1-J7); probeLaunch `Tokens` has no reader (ruled W-658LOQ option b), `cost` producer removed with no reader starved (`git grep Launch.Cost` at 3e4f8da8: none)
- class completeness: walked -- writers of a money value into a project file: journal stage_session (closed in NM), host-probe.json receipt (F5, closed), console line (non-goal, not a file); within-session neighbours: nil first/later, one kind absent, explicit 0 then absent (J4), equal repeats (J6), old cost line then tokens (J5)
- probe: 3 runs -- M1 invalid (compile), M2 killed, M3 killed; DoD control green before; tree clean after

## Findings

**R1 (not blocking; fix before merge or at the Lead's word) -- forge/batteries.json:6, the new money row.** It reads "a sum over launches of one session where a LATER launch lacks a kind or has no counts". The class is any launch: control J2 (first launch nil, second full) is the same defect surface (the old max would show the second launch's figure). A test written from the row as worded covers only the later order. Fix: "where any launch (first or later) lacks a kind or has no counts".

**R2 (not blocking; the decision is the Lead's) -- journal.go:274 `u.Known++` counts a session with any count, so a resumed session with one no-count launch is Known.** Control J1: status `in unknown, out unknown, cache_read unknown, cache_write unknown, cache_write_1h unknown` (Sessions 1, Known 1); P3: `priceLine` then says `price: unmeasured: model not recorded`, not `a launch has no token counts`. No figure is shown, so the ruling's row ("-> unknown") holds and AR-27/AR-28 hold; the cost is a weaker reason line and two spellings of one fact (a launch without counts reads `unknown (1 of 2 known)` in a fresh session, per-kind `unknown` in a resumed one). Review t-10670LOQ F1 proposed `unknown (0 of 1 known)`. Options: count Known only for sessions where no launch lacked every kind; or keep as is and fix the test header journal_test.go:874, which still says "a launch with no counts is `unknown (k of n known)`" (false for the resumed row). The comment fix is owed either way.

## Seam and class notes

- The `receipt` comment "holds what Checked and the probe readers read; probe writes nothing else" was already loose before the diff (`cost` was unread); `tokens` is likewise unread, by the ruling (W-658LOQ option b). Not this round's.
- TestOldReceiptRefused refuses an old receipt with the dropped `synthetic` key; `cost` is tolerated. Different reasons (a dropped claim of proof vs a harmless dropped figure whose refusal costs a paid launch); not a second road.
- launch.go `res.Tokens` comes from "the result line whose cost is kept" (launch.go:151): N2b/N8's selection rule, untouched here.
- Universality scanner not run: the diff adds no branch on a language, runner, project or model name.

## Spot-checks (money battery, control values)

Scratch copy `git archive 94fc6083` in scratchpad/t-10671LOQ-1, `zz_critic_test.go` in journal and free (full = in 5, out 3, cr 1, cw 1, cw1h 1):

| row | input | output | result |
|---|---|---|---|
| absent kind unknown | J4: out 0, then out absent | `in 7, out unknown, cache_read 1, ...` | held (0 and absent differ) |
| tier edge | NM no longer prices | -- | n/a: priceLine computes no figure (F2) |
| empty correction path | `dashboard.Load(path, "")` only for the list's why | P1 `no rate list: absent` | n/a for a figure; held for the reason |
| missing rate | no Price call | -- | n/a (F2) |
| sum, one part unknown | J3: a full; b full then lacks out | `in 14, out unknown, cache_read 2, ...` | held |
| comparison with an unknown side (per-session max) | J1 full then nil; J2 nil then full | all kinds unknown, both orders | held |
| new battery row | J5 old cost-only line then full | all kinds unknown | held (old line counts as no counts) |
| | J6 full twice; J7 b nil twice | `in 5, out 3, ...`; `unknown (1 of 2 known)` | held |
| priceLine | P2 list a folder; P4 killed; P5 all known; P6 none | `no rate list: rates.yaml: expected a regular file`; `a launch has no token counts`; `model not recorded`; `model not recorded` | held, never a figure |

J8 (another request's event) was my input error (request id refused by the writer), not a result.

Builder's claims verified: red-before F1 text reproduced by M2; F5 red-before consistent with the old unconditional `cost` tag; "fake host prints no usage, tokens key not exercised" accepted (the row asserts absence of `cost` only); "DecodeJSON is strict" read at local/json.go (DisallowUnknownFields) and shown by M3.

## Probe

- control: DoD run green in the worktree (Trail); `git status --porcelain` empty before.
- M1 invalid: journal.go `all && ok && !lacks[sess][k]` -> `all && ok` (compile: `sess` declared and not used); control line `ok factory/tools/journal 0.008s`.
- M2 killed: journal.go `if v, ok := got[k]; !ok {` -> `... !ok && len(got) > 0 {` (a nil launch marks nothing): TestStageSessionSpend `resumed, a launch with no counts: "in 5, out 3, cache_read 1, cache_write 1, cache_write_1h 1"`.
- M3 killed: adapter.go `json:"cost,omitempty"` -> `json:"old_cost,omitempty"`: TestLaunchReceiptHoldsNoCost `old receipt: "" invalid probe receipt; run factory host_adapter probe --profile <id> false`.
- `git -C /home/user/wt/t-10669LOQ status --porcelain` after: empty.

## Trail

- Read: crnm2.brief.md; nmr2.given.md; nmr2.handback.md; review t-10670LOQ; the full fix diff; journal.go Used/Spend/byKind/String/keepBest; adapter.go receipt, launchReceipt, selected, checkedReceipt, probe, probeLaunch, state; local/json.go DecodeJSON; launch.go ResultFields, unknownCost uses; adapter_test.go TestProbeWritesOnlyWhatIsRead, TestOldReceiptRefused; run_test.go TestLaunchWritesNoMoney; light-factory spec AR-27/AR-28 line.
- DoD (worktree, `go test -count=1 ./tools/journal/ ./tools/free/ ./tools/dashboard/ ./tools/host_adapter/ | tail -5`): `ok factory/tools/journal 3.089s` / `ok factory/tools/free 51.052s` / `ok factory/tools/dashboard 0.227s` / `ok factory/tools/host_adapter 0.973s`; `gofmt -l tools/` empty.
- greps: `host-probe` over factory/measure/forge/tools (host_adapter and free tests only); `json:"cost` non-test (journal.go:47, launch.go:64, adapter.go:186); `Launch\.(Cost|Tokens|...)` at 3e4f8da8 and `\.OldCost|\.Tokens` at 94fc6083 in adapter.go (no reader; positive control: the same grep finds `Tokens: res.Tokens` at :574 and `r.Launch.HarnessVersion` at launch.go:227).
- batteries.json: parses as JSON; CR count 0 at both 3e4f8da8 and 94fc6083 (no CRLF to keep).
- CI: `git ls-remote origin refs/heads/w/t-10669LOQ` empty (branch not pushed): ratchets and clone ratchet not read.
