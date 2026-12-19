# Re-review t-10576LOQ: node N3 PRICE fix round (w/t-10572LOQ, diff 08a7dab8..61c3041b)

Critic, money gate. Judged against review t-10574LOQ (forge/specs/reviews/20261219-t-10572LOQ-dashboard-price-review.md) F1-F9; spec 1b section 2 PRICE / SUM RULE and N3; card draft-b N3; twin measure/tools/price.py; hand-back n3r.handback.md.

## Verdict lines

- verdict: blocker -- 1 blocking finding (N1: a dead check, fix before merge); failure_class: capability. The money code is fit: every control figure equals price.py or the hand sum.
- empirics (price.py vs live Go, 24 bucket + 14 sum controls, plus the 9 bucket rows of price_cases.json): fit -- all equal; S11 `7.4`, S12 `6.6` + `cache_write_1h unknown`, S3 `7.7` (was `8.7..7.7`).
- F1: fit -- an absent write is named unless a total settles it (one absent = exact rest, two = range, negative = named); P1 killed.
- F2: fit -- `decode` gone; `local.DecodeJSON` and `local.RegularFile` used; ctl2 refuses repeated key, null and 0 `prompt_over`, trailing text.
- F3: fit -- three bucket rows, each equal to price.py (tdcases.py).
- F4: fit -- mask first, `maps.Clone` in `Price` and `cacheSplit`.
- F5: fit_with_fixes -- `prompt tier unknown`, no known part; two edges unkilled (N2).
- F6: fit -- null refused.
- F7: fit_with_fixes -- AR-27, AR-28 named; divergences updated; N5.
- F8: fit -- `no rate list: absent`; a folder gives its base name only (ctl3).
- F9: fit -- `extra` field.
- builder finding (1), `"cache_write_1h": 0` added to 7 sum cases: fit -- keeps 1b's meaning and does not hide F1 (Spot-checks).
- builder finding (2), S11 exact rest: fit -- `cache_write` is 5-minute ONLY (1b section 2 READ) and the total is 5m + 1h, measured on real data (8346 of 8346 records); hand sum 4 + 2 + 0.1 + 0.5 + 0.8 = 7.4.
- tests (Q5): fit_with_fixes -- N1, N2; 28 cases, one world each, 0.016 s.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- no removed copy returns; `readRegular` wraps `local.RegularFile` (N3).
- CODE QUALITY: blocker -- N1; no function over 60 lines or 3 nesting levels (longest `cacheSplit`, about 28 lines).
- size 326 -> 360 nonblank lines (`grep -c .`): fit -- the +34 is `readRegular` (17), `fill` (17) and the wider `cacheSplit`, less `decode` (6) and the `own` map; no duplicate block found.
- architecture: fit -- AR-27, AR-28 named; capture (missing -> unknown) <-> `fill`/`cacheSplit` walked on all five kinds.
- VARIETY: fit -- every unknown is named, none blocks, no silent default left.
- one road: fit -- rates only via list and correction rows.
- factory node: fit -- unchanged.
- seams: fit_with_fixes -- N4 (N7b reader of the new case fields; top-level `rows` only).
- ratchet rows: none added or raised.
- probe: 3 mutant runs: 1 killed, 1 survived, 1 invalid (Trail).
- class completeness: surface = token-kind presence -> figure; walked in/out/cache_read, each write absent with and without a total, both absent, total below the known write, the guard from both sides (N2), row strictness (dup, null, 0, trailing, top-level key).

## Findings

**N1 (blocking, fix before merge: code quality/tests) -- a check that can never fail hides a behaviour change.** price_test.go:138 `if l := Load(list, ""); l.Why != "" && !strings.Contains(l.Why, "no rate list")`. `Why` is set only at price.go `Load` as `"no rate list: " + ...`, so the condition is never true and the row is dead. What it skips: `Load(list, "")` now gives `Notes: [correction unreadable, the list alone: .: expected a regular file]` (control ctl3). `readRegular("")` opens `.` and Lstats `.`, a folder. Before the fix, `os.ReadFile("")` was ENOENT, so the list came back alone with no note. Failure: a caller (N4) that passes `""` when it has no correction file puts a false "correction unreadable" note on every price, and this row stays green. Fix (price_test.go:138, plus price.go `readRegular` or `withCorrection`): treat an empty path as absent, or refuse it by name; the row then asserts `len(l.Notes) == 0 && len(l.Rates) == 1` on an absent correction.

**N2 (non-blocking, tests) -- two edges of the new tier guard have no killing row.** (a) The probe changed price.go:302 `x.PromptOver >= prompt` to `>` and it survived. Input: Haiku {cache_read 100000, out 1000, cache_write 0, cache_write_1h 0}, `in` unknown. With the mutant, the known prompt equals the tier edge, so the mutant prices a known part at the short tier, but any `in` token crosses the edge. The live code gives no money and `[in unknown, prompt tier unknown]` (ctl3). (b) A trace says dropping the write side `|| len(why) > n` (price.go `fill`) survives too. The only tier case left (`unknown in under a tier`) opens through `in`, and every write-unknown row is Opus, which has no tier rows. The control `total < 5m` shows the live guard firing on the write side. P3 was invalid (build error), so this is by trace, not by a run. Fix: two sum rows, expected values from the SUM RULE: (a) above, and Haiku {in 1000, out 0, cache_read 0, cache_write 5000} with no total -> `[cache_write_1h unknown, prompt tier unknown]`, money `{}`.

**N3 (non-blocking, seam) -- the confinement is the file's own folder.** price.go:155-170 `os.OpenRoot(filepath.Dir(path))` then `RegularFile(root, Base)`. That refuses a link in the last component only: a linked `dashboard/` folder is followed. The repo's form opens the package or work root once (`local.PackageData(r, name, into)`, package_data.go:17; host_adapter/adapter.go:282). Failure: `<work_root>/dashboard` linked elsewhere -> that file is read as her correction. Proposed for N4, which owns the caller: `Load` takes the package and work roots (`*os.Root`). The Lead decides.

**N4 (seam note) -- what N7b and the shipper must keep.** (a) The case form gained `extra` (rows appended to `list`) and per-case `at`. N7b's Python side must apply both, or the three F3 rows fail there; tdcases.py shows price.py agrees once they are applied. (b) `local.DecodeJSON` refuses an unknown top-level key. If `price.py ship` writes any key besides `rows` in factory/data/rates.yaml, every price becomes `no rate list`.

**N5 (non-blocking) -- F7 remnant.** The hand-back as the Lead saved it has no `similar:` / `friction:` lines. Whether the builder wrote them is not checked.

## Spot-checks

- Builder (1): 1b N3's sum cases (unknown model in a mix, mixed currency, a non-neutral request, project Haiku row; plus server tools) price a 200000 write at the 5m rate (`7.1`), so their 1h count is 0. 1b section 2 says "A named field missing -> that kind `unknown`", and N1's test says "a record lacking `cache_write_1h` -> `unknown`, never 0". Under that rule the old token dicts described incomplete requests while expecting exact figures. The explicit 0 states what the cases' figures already assume. F1 stays covered: three rows still omit 1h (7.4, 6.6 + why, 7.7), and P1, the mutant that silently prices an absent 1h as 0, is killed by two rows. Python is unaffected: price.py's `token_why` treats an absent 1h as optional, and an explicit 0 gives the same compute.
- Builder (2): the first verdict's own S11/S3 text already calls the total-settled value exact (`the total proves them`, `5m = total - 1h = 0`). Only its fix sentence ("range over the rest") said otherwise. With one kind absent the rest has exactly one owner, so a range would understate a known figure.
- Negative "no second path-to-root reader": grep `os.OpenRoot(filepath.Dir` over factory/ -> 1 hit, price.go:156 itself (positive control). `local.RegularFile(` -> 6 callers, all inline.

## Trail

- Read: c76.raw brief; n3r.handback.md; first verdict whole; 1b section 2 READ/PRICE, N3, N1 test line; card N3; price.py lines 45-160; the diff whole; price.go lines 20-66, 206-391; local/json.go, local/package_data.go; host_adapter/adapter.go:280-296; commit 61c3041b message.
- Controls in scratchpad/t-10576-1: gomod (module `ctl`, `replace factory => /home/user/wt/t-10572LOQ/factory`, so the live price.go runs, not a copy); ctl (cases.json of t-10574-1), ctl2 (row strictness), ctl3 (Load edges, guard boundary); ctl.py (price.py); tdcases.py (the worktree's bucket rows through price.py). Outputs: S11 `from=7.4 to=7.4 why=[]`; S12 `6.6 why=["cache_write_1h unknown"]`; S3 `7.7..7.7`; ctl2 `ERR line 1: not a rate row (duplicate or invalid JSON key)`, `ERR row 1: prompt_over null ...`, `ERR row 1: prompt_over 0 ...`, `ERR expected one JSON object`; ctl3 `empty corr: [correction unreadable, the list alone: .: expected a regular file]`, `known prompt 100000, in unknown: from=<nil> why=["in unknown" "prompt tier unknown"]`.
- Real-data premise: ~/.claude/projects transcripts, `cache_creation_input_tokens == ephemeral_5m + ephemeral_1h` -> `records 8346 total==5m+1h 8346 differs 0`.
- Control run: `git status --porcelain` empty at 61c3041b; `go -C factory test ./tools/dashboard -count=1` -> `ok factory/tools/dashboard 0.016s`.
- Probes (`python -B forge/tools/mutate_once.py --root /home/user/wt/t-10572LOQ --target factory/tools/dashboard/price.go --package tools/dashboard --test TestPriceCases`):
  - P1 `*why = append(*why, gap[0]+" unknown")` -> `*why = *why`: `outcome: killed` (`5m known, 1h absent, no total: 1h unknown: got ... []`)
  - P2 `x.PromptOver >= prompt` -> `>`: `outcome: survived`
  - P3 `open || len(why) > n` -> `open`: `outcome: invalid` (`declared and not used: n`)
  - after: status empty; price.go sha256 1a56458b... equal to `git show HEAD:` (by sha256sum).
- CI: the branch is not pushed (`git ls-remote origin w/t-10572LOQ` empty), so there is no run to read.
