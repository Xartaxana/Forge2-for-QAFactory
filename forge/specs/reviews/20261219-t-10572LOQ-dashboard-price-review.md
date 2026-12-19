# Review t-10574LOQ: node N3 PRICE (t-10572LOQ, w/t-10572LOQ at 08a7dab8, diff 8d2111bb..08a7dab8)

Critic, money gate. Card: forge/specs/20261219-dashboard-free-cut-draft-b.md section 4 N3; spec 1b section 2 PRICE / SUM RULE and N3; twin measure/tools/price.py.

## Verdict lines

- verdict: blocker -- 4 blocking findings (F1-F4); failure_class: capability
- empirics (price.py::compute vs Go Bucket/Compute/Price/Sum, 24 bucket + 14 sum controls): fit -- every per-bucket figure, bucket id and refusal reason equal on both sides; divergences only where named below
- test rows (13 cases verbatim from 1b N3): fit_with_fixes -- all 13 present, expected values reproduced; three load-bearing rules have no killing row (F3, blocking)
- red-before: fit -- four-kind mutant and the rows-walk red match the card's two lines; the walk text exists at factory/tools/rows/walk_data.go (case `built && card != ""`)
- edges (list absent/unreadable, correction unreadable, mixed currency, unknown model): fit -- TestLoadEdges and controls S6, S7, B11
- edge unknown never 0 (AR-28): blocker -- F1: an absent `cache_write_1h` (the producer's `unknown`) is priced as 0, exact
- divergences named by the builder: fit_with_fixes -- six acceptable, one is a defect (duplicate keys, F2), one is not a divergence (`prompt_over <= 0`, F7)
- knowledge-keys.yaml Q6 rename: fit -- `marathon_minutes` readers `["factory_tab"]`, pending `"factory_tab":"L-440AMX phase 3"`, `dashboard` gone (0 hits of `"dashboard"`, 2 of `"factory_tab"`)
- mechanisms.json row: fit -- `factory/tools/dashboard`, the journal row's seven fields, inserted right after it, origin C4-6
- DoD: fit -- builder tails (go test ok, walk exit 0, size_ratchet exit 0, windows vet 0); my control re-run of the package green
- size (326 nonblank vs 220, 1.48x, under 2x): fit -- no unneeded block; small dead/duplicate pieces in F4
- DUPLICATION AND CONSISTENCY: blocker -- F2: a second, non-strict JSON reader beside `local.DecodeJSON` / `local.RegularFile`
- CODE QUALITY: blocker -- F4 (dead condition, copy-pasted map clone); no function over 60 lines or 3 nesting levels (longest `Price`, price.go:283-311)
- tests (Q5): fit_with_fixes -- one table, one world per case, 0.016 s; F3 blocking; F9 duplicate data
- architecture / AR named: fit_with_fixes -- the diff touches AR-28 (unknown never 0) and AR-27 (unknown field never read as zero); the commit names neither (F7); producer N1/N2b <-> reader Price walked both ways: F1
- VARIETY: blocker -- unknown model, speed, token field, currency each named, never blocking; an unknown 1h write split is silently defaulted (F1)
- one road: fit -- rates only through the list file plus the person's correction (data rows), no model, currency or project name in code; `standard` is price.py's form default
- factory node (`project differs:` / `free agent:`): fit -- the card carries both (N3: currency and her rate -> correction row; a mix -> per currency; free agent: no)
- seams: fit -- knowledge-keys.yaml one row and one map entry changed in place, mechanisms.json one row added; nothing reordered; serial order N3 -> N4 kept
- RULES headings touched: Measurement and money (unknown never a fact: F1), One action one way (one reader: F2), Writing factory code (regex proved to match: the mask matches every case rate; stdlib only: yes)
- ratchet rows: none added or raised
- probe: 3 mutants, 2 survived, 1 killed (Trail)
- class completeness: surface = the token-kind presence contract between the capture (N1/N2b: absent = unknown) and Price; walked all five kinds (in, out, cache_read: named; cache_write: cacheSplit; cache_write_1h: F1), the total-with-partial-split neighbours (S3, S11), and the row-strictness neighbours of F2 (duplicate key, `prompt_over: null`, trailing text)

## Findings

**F1 (blocking) -- absent `cache_write_1h` priced as 0; partial split mis-ranged.** price.go:313-328 `cacheSplit` reads only whether `cache_write` is present; `tokenWhy` (price.go:231) accepts an absent `cache_write_1h` as 0. The card's producers say an absent kind is unknown: N1 "missing `cache_write_1h` -> `unknown`" (its red-before is "a mutant that defaults a missing kind to 0"), N2b "a kind missing -> absent, never 0". Concrete inputs (control script, Opus list row):
- S11 tokens {in 1,000,000, out 100,000, cache_read 500,000, cache_write 100,000}, `cache_write_total` 200,000 -> Go `USD 6.6..6.6`, `why=[]`: an exact figure, 100,000 1h writes (0.8 USD) silently dropped; the total proves them.
- S12 same with no total -> `6.6`, `why=[]`: should be `incomplete: cache_write_1h unknown`, known part 6.6.
- S3 tokens {..., cache_write_1h 200,000}, no `cache_write`, total 200,000 -> Go `from 8.7 to 7.7`, no gap: from > to, and the lower end prices the 200,000 writes twice (as 5m from the total and as 1h). True value 7.7 (5m = total - 1h = 0).
price.py prices an absent 1h as 0 because its own launch events default it (price.py `add_event`); that rule does not carry to a request whose producer marks absence as unknown, and 1b's SUM RULE says a kind `unknown` -> `incomplete`. Fix (price.go:313-328, blocks): in `Price`, an absent `cache_write_1h` is `cache_write_1h unknown` unless a total settles it; with a total, the unsplit rest is `total - known kinds` (negative -> unknown), priced as a range from all-5m to all-1h over the rest only. Rows: S11 and S3 into price_cases.json.

**F2 (blocking) -- a second JSON reader beside the factory's strict one.** price.go:146-150 `decode` and the two `os.ReadFile` calls (price.go:161, 172) re-implement what factory/tools/local/json.go `DecodeJSON` (line 17: duplicate keys, case aliases and trailing text refused) and factory/tools/local/package_data.go `RegularFile` (line 36: the one confined regular-file read, L-461PGG) already do. Failure: a hand-edited correction line `- {"model":"m","in":1,"in":100,...}` -> Go prices `in` at 100 (control: `OK ... in=100`); price.py refuses it (`ValueError duplicate key in`); `{"rows":[...]} trailing garbage` is accepted. The builder named "no duplicate-key strictness" as a divergence; it is a defect in the refusal direction 1b section 5 asks of an outside correction ("one writer, `row_why` validation"). The commit's `axis 1` grep searched rate words only (tariff_date|prompt_over), not the reading shape. Fix (reuse): call `local.DecodeJSON` at the list and per-line decode (the `UnmarshalJSON` keeps raw rate text), read both files through `local.RegularFile`.

**F3 (blocking) -- three price.py rules have no killing row.** Probes on 08a7dab8 (Trail): (a) price.go:257-258 a kind with tokens and no rate returning `continue` (the kind priced as 0, AR-28) survived; control B14 shows the live difference (`no rate for x-no1h (cache_write_1h)` vs a figure). (b) price.go:214 `pick` latest -> earliest survived; no case holds two dated rows of one bucket, and `at` is never set in a test (controls B15a-c). (c) the builder's own: dropping `r.PromptOver > hit` (price.go:203) survives; control B19 (rows `>200000` listed before `>100000`, prompt 300,000) would bucket at `>100000`, 0.6 instead of 0.9. Fix: three per-bucket rows in testdata/price_cases.json, expected values from price.py::compute (B14, B15b, B19 figures above), so N7b checks them on the Python side too; the card says "cases verbatim" -- adding rows is the Lead's call to amend.

**F4 (blocking, code quality) -- dead condition and copy-pasted clone.** price.go:100-101: `numberMask` admits only text `big.Rat.SetString` always parses, so `!good` is dead; check the mask first. price.go:285-287 and 322-325 hand-copy a map twice while `maps` is imported: `maps.Clone`.

**F5 (non-blocking) -- a tier guessed when a prompt kind is unknown.** price.go:288-301 sets an unknown `in` to 0 before `Bucket`. S13: Haiku {out 1,000, cache_read 60,000}, `in` unknown -> known part `0.0011` at the short tier; with `in` >= 40,001 the long tier holds and the same known kinds cost `0.0055`. Labelled `in unknown`, so not exact, but the "known part" is a rate guess. Fix: add `prompt tier unknown` to Why when a known prompt sum sits at or below a tier of the model, or show no known part.

**F6 (non-blocking) -- `prompt_over: null` accepted.** Go reads it as untiered (control `over=0`); price.py refuses `prompt_over None is not a positive integer`. A null on the long Haiku row makes a second `claude-haiku-5-5` row of the same date; `pick` keeps the first. Fix with F2: a present `prompt_over` key that is not a positive integer is refused.

**F7 (non-blocking) -- the hand-back's divergence list and naming.** "prompt_over <= 0 refused" is not a divergence (price.py `positive` refuses 0 too, control). Unnamed divergences: `prompt_over: null` (F6), trailing text (F2), empty `model`/`currency` refused by Go only (stricter, acceptable), `speed: ""` keys `m` in Go and `m@` in price.py (unreachable: add-rate never writes an empty speed). The commit names no AR-n (AR-27, AR-28 touched). The hand-back holds no `similar:` / `friction:` lines (asked by the builder's brief).

**F8 (seam note, non-blocking) -- Why carries an OS path.** price.go:168 `"no rate list: " + err.Error()` embeds the absolute path of the list; N4 shows it to a person (RULES Delivery and reporting: a printed path is relative). N4 must render it relative, or N3 cuts the path.

**F9 (non-blocking, tests) -- duplicate data.** price_cases.json line 14 repeats the three list rows inline to add one EUR Sonnet row; an `extra` rows field would carry the one row.

## Divergences from price.py named by the builder

1. Compute prices one bucket -- acceptable (1b: "money by `compute` on that one bucket").
2. Mixed currency summed per currency in Sum, not refused -- acceptable (SUM RULE); S7 -> `EUR 3.55`, `USD 7.1`, never added.
3. No agree/finding path -- acceptable (N2 reconcile).
4. No `mixed:` key -- acceptable: such a key finds no row -> `no rate for mixed:...`, still unmeasured.
5. No duplicate-key strictness -- defect (F2).
6. Bad `at` -> unmeasured instead of refusal -- acceptable (toward unmeasured, never 0).
7. `prompt_over <= 0` refused -- not a divergence (F7).
8. Tolerance digits not kept -- acceptable (no harness comparison here).
Also by the SUM RULE, not price.py: an unknown `in`/`out`/`cache_read`/`cache_write` keeps a known part (S2 `6.1` with `cache_write unknown`, price.py `unmeasured`) -- acceptable as written, F5 aside.

## Spot-checks

- 13 card cases: per-bucket expected values (7.1, 7.7, 0.0105, 0.0525005, fast no row, web_search) equal price.py::compute (control B1, B2, B4, B5, B9, B10); sums 7.1..7.7, 6.1, 3.55 EUR, 0.153 EUR reproduced by per-bucket compute (S1, S2, S7, S4).
- Tier edge: 100,000 -> short row, 100,001 -> `>100000`, also when the 100,001st token is `cache_read` (B6) or `cache_write_1h` (B8); 100,000 via 1h stays short (B7); fast + long -> `@fast>100000` no rate (B12, the rule price.py marks F4).
- Exactness: B18 rate 999999999999.999999999999 x 999,999,999,999 tokens -> Go exact `999999999998999999.999999`; price.py float `9.999999999989999e+17` (Go stricter). 10^12 priced, 10^12+1 named; negative named.
- Project row: replaces both Haiku list rows (S4); dated after `at` -> `no rate for claude-haiku-5-5`, list rows not used (S5), as 1b "whatever the dates".
- Negative claim "no other strict JSON reader": grep `UseNumber()|"2006-01-02"|TrimPrefix(line, "-")` over factory/*.go found only price.go (positive control: the price.go hits); `struct{ Rows` grep found 7 table readers, `local.PackageData`/`DecodeJSON` among them (F2).

## Trail

- Read: c74.raw brief, n3.handback.md, n3.brief.md; card N3 and N1/N2b lines of draft-b; 1b section 2 PRICE, N3, section 5; measure/tools/price.py whole; factory/RULES.md headings 1-95; price.go, price_test.go, price_cases.json whole; local/json.go, local/package_data.go, rows/rows.go table, rows/walk_data.go lines 60-73; commit 08a7dab8 message.
- Range: the dispatch names 8d2111bb (merge-base, branch cut); the brief's non-goals say 3084f1b0, which is not an ancestor of 08a7dab8 (`git merge-base --is-ancestor` false) -- reviewed 8d2111bb..08a7dab8, 5 files, +502 -2.
- Controls: scratchpad/t-10574-1/cases.json (11 list rows, 24 buckets, 14 sums), ctl.py (price.py bucket+compute), gomod/ctl/main.go over a byte copy of price.go (sha256 58a34846... equal to the worktree's), gomod/ctl2 (row strictness). All figures quoted above are from those runs.
- Control re-run in /home/user/wt/t-10572LOQ: `git status --porcelain` empty; `go -C factory test ./tools/dashboard -count=1` -> `ok factory/tools/dashboard 0.016s`; `-v -run TestPriceCases|TestLoadEdges` -> both PASS.
- Probes (`python -B forge/tools/mutate_once.py --root /home/user/wt/t-10572LOQ --target factory/tools/dashboard/price.go --package tools/dashboard --test TestPriceCases`):
  - P1 no-rate kind `return ...` -> `continue`: `outcome: survived`
  - P2 pick `r.TariffDate > best.TariffDate` -> `<`: `outcome: survived`
  - P3 cacheSplit `hi["cache_write"] = 0` -> `*total`: `outcome: killed` (`no split with cache_write_total: got map[USD:[7.1 8.7]]`)
  - after: status empty, price.go sha256 58a34846... unchanged.
- CI: branch not pushed, no run to read; the ratchets and the universality scan are the push's.
