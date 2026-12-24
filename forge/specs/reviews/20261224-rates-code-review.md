# Review: prices of the latest models, work older than its price (t-10946IMT)

Diff: `fe442c6a..d8e2ba71`, tree C:/QAFactory/forge2-wt/rates. Spec: forge/specs/20261224-rates-spec.md.

VERDICT: blocker -- one blocking finding (F1, a test row lost behind a comment; one-line fix). failure_class: capability. No wrong price was found on the dashboard with the shipped rows.

- factory/data/rates.yaml, measure/rates.yaml: fit -- the rows equal a replay of the rows script, byte for byte
- factory/tools/dashboard/price.go: fit_with_fixes -- F4
- factory/tools/dashboard/page.go (reader of the range, not in the diff): fit_with_fixes -- F5
- measure/tools/price.py: fit_with_fixes -- F3
- forge/tests/test_score.py: blocker -- F1
- factory/tools/dashboard/price_test.go, testdata/price_cases.json: fit_with_fixes -- F2
- forge/specs/20261224-rates-rows.sh: fit -- 36 commands, all exit 0 on the base list
- Tests: blocker -- F1 (lost row), F2 (surviving mutant)
- One road: fit -- the price by the hour is a data row (`off_peak`) read by one key; no model, vendor or harness name in the code
- Factory node: fit -- the spec carries `project differs:`, `harness:`, `free agent:`; a project row with `off_peak` works (2.25 to 6)
- VARIETY: fit -- an unknown (no row, no price of a kind, bad `off_peak`) stays named; no stage is stopped
- DUPLICATION AND CONSISTENCY: none found: grepped `pick(`, `off_peak`, `numberMask`, `NUMBER`, `Amount(` over factory, forge/tools, measure; the Go/Python pair is the known twin, `offPeak` reuses `numberMask`
- CODE QUALITY: fit -- no function over 60 lines, no dead branch in the diff (the dead text is F1)
- Ratchet raises: none in the diff
- class completeness: walked: tier at/below/above, cache with and without a 1h price, no cache price, off_peak forms, days before/between/after, row order, unknown day, both readers, every caller of `pick`/`compute` (capture.go, page.go, arm.py twice, band.py, `price.py --run`; measure/tools has no score.py, its rows are in test_score.py). Leftovers are F3 to F6.

## Findings

F1. BLOCKS. forge/tests/test_score.py:224. The new comment `# no cache price: rates spec section 1` was put in the middle of the line, so the old row after it, `(ADD[:4] + ["-3"] + ADD[5:], False, 2, "refused: --in '-3'")`, is now comment text. It was the only row that checks a refusal at the command door (printed `refused:`, exit 2).
Reproduction: collection lists 8 cases, none with `-3`. Probe P3 (refusal returns 0 instead of 2) survived.
Fix: move the comment to the end of the line, or put the row on its own line.

F2. Fix this round, not blocking. testdata/price_cases.json, case "the day before the first date takes the earliest row". Its two rows stand in date order, so "the first row in the file" passes as "the earliest row". Probe P1 survived. A hand-written project file may have any order; the code is right today, nothing holds it.
Fix: swap the two `extra` rows of that case. It covers both readers.

F3. Fix this round, not blocking. measure/tools/price.py `compute`/`pick` with no day. `at=None` means "no limit", so a row dated in the future wins. This diff ships the first five such models (gemini-4-carbon, -neon, -hydrogen, 3.8-flash, 3.6-flash).
Reproduction, today: `price.py --run <folder>` with 1 000 000 `in` of gemini-3.8-flash gives `1.5 USD (tariff 2027-01-01)`; with `--at 2026-12-24` it gives `0.75 USD (tariff 2026-12-24)`. Double the real price, against section 3 "a row dated later than the work never wins". The date is printed, so it is not hidden.
band.py calls `compute` the same way; it reads Claude transcripts, and no Claude row is dated ahead, so it is right today. arm.py always passes the run's day. The page never asks with an empty day (capture.go `priced` says `no date`).
Fix: in `compute`, `at = at_day(at) or datetime.date.today()`; one place covers band.py and `--run`.

F4. Fix this round, not blocking. price.go `Price`: `From: lo.Low, To: up.Price` assumes a 1h write costs more than a 5m write. Section 2 asks for "the lowest and the highest".
Reproduction: project row in 2, cache_write 4, cache_write_1h 3, off_peak 0.9; 1M `in`, 1M writes with no split. Result: 5.4 to 5. By hand: 6 or 5 at peak, 5.4 or 4.5 off peak, so 4.5 to 6. Without `off_peak` the reversed order is older than this diff. No shipped row has a 1h price below the 5m one.
Fix: From = the smaller of `lo.Low`, `up.Low`; To = the larger of `lo.Price`, `up.Price`.

F5. Fix this round, not blocking. page.go `money`: both ends of a small range can round to one text. The price by the hour makes this common.
Reproduction: deepseek-flash, 40 000 `in`: the cell shows `$0.01 to $0.01` (its title: `$0.006 to $0.012`).
Fix: when the two shown texts are equal, show one; the title keeps both.

F6. Fix this round, not blocking. forge/specs/20261213-dashboard-cost-capture-spec.md, PRICE per request: "row by `pick` (latest)" is no longer the whole rule.
Fix: add "(or the earliest when none is on or before the day: 20261224-rates-spec section 3)".

## Seam and class notes

- The fallback in arm.py: a run older than the first row now gets a price instead of `unmeasured`. `rate_rows` keeps the row's date and `agree` still compares with the harness's figure. Two arms of one comparison use the same rule. No misleading place found.
- A tier whose first date is later than its model's base row would price earlier long prompts at the later tier price. Section 3 asks for this; no shipped model has such dates.
- Old project file: works as before, plus section 3. A project row dated 2027-05-01 prices work of 24.12.2026, with 2027-05-01 shown; as the spec says. A new project row with `off_peak` read by an older package would show the peak price as exact (unknown keys are ignored there); not fixable in this diff.
- A bad `off_peak` in a project file: the page names the file as unreadable and uses the package list; Python refuses.
- Page texts: only the `tariff` line speaks of dates (dashboard.yaml), and it is written on the other branch: until that branch is merged, the page does not say that work before the first date is priced by it. No text on the page names a cause of a range, so none became untrue.
- `Amount`, 30 places: 12 + 12 + 6 digits is the exact maximum and a sum adds no digits. Checked with a rate of 12 decimals and an `off_peak` of 12: 0.000000000000000000000003000003, exact.
- The 34 failures: the same 34 names on the base and on the diff (diff of the sorted lists is empty). None is about prices, none is in test_band.py; all are the `arm.py prepare` and `launch` tests. Most: the tests' fake factory is a bash script, which Windows cannot start (`cannot start ... Win32` printed, or the refusal's exit 2). Symlink rights (WinError 1314). The launch and leak rows: the fake harness exits 1 here, or the expected path has forward slashes; the exact cause of that exit 1 was not traced.

## Spot-checks

Controls worked by hand from the row, both readers:

| Case | Expected and got |
|---|---|
| gpt-6.3-astra, out 1M, `in` 271 999 / 272 000 / 272 001 | 42.175992 / 42.176 / 64.352016 |
| the same on 23.12.2026 | the same, date 2026-12-24 |
| gemini-3.8-flash, 1M in, 23.12 / 24.12 / 31.12 / 01.01 / 01.06.2027 | 0.75 / 0.75 / 0.75 / 1.5 / 1.5 |
| gemini-4-carbon with writes, 24.12 / 12.01.2027 | no rate (cache_write) / 9 |
| gpt-6.3-astra with 1 token of 1h write | no rate (cache_write_1h) |
| claude-opus-5-6 fast on 22.12, 1M in + 1M 1h | 24, date 2026-12-24 |
| claude-sonnet-5-6 fast | no rate |
| deepseek-v4-pro, 1M of in, out, cache read | 2.662 to 5.324; Python: "no single rate" |
| off_peak 0, 1, 1.5, "half", null, "0.5", 5e-1, true, 0.0, 1.0, -0.5 | refused by both |

- All 47 shipped rows were priced once by both readers with 1M of each kind they have (prompt kinds 1000 for a base row under a tier). All match, except that Python says "no single rate" for the three DeepSeek rows, as specified.
- Probes (3, in a scratch copy committed to its own git; price.go and price.py byte-identical to the diff; control green each time):
  - P1 `pick`: first row in the file instead of the earliest: survived (F2)
  - P2 `Compute`: the off-peak share ignored: killed by both hour cases of TestPriceCases
  - P3 `main`: a refusal exits 0: survived (F1)

Requests: the branch is not on origin and has no pull request, so there is no CI run to read; the ratchets are open. The builder's hand-back was not in the dispatch: its `similar:` and `friction:` lines were not checked.

## Trail

- Read: the spec, rows script, price.go, the whole diff; price.py; arm.py `rate_why`, `price_fields`, `session_money`; band.py `money`, `report`; capture.go `priced`, `priceRequest`; page.go `money`, `shownAmount`, `summary`, `tariff`; dashboard.yaml labels; EXAMS.md Price fields.
- `go test -count=1 ./tools/dashboard`: `ok factory/tools/dashboard 7.912s`
- `price.py ship --check`: `rates: factory/data/rates.yaml matches`; `price.py check --base fe442c6a`: `rates: append-only holds`
- Replay of the script: `commands 36 rows equal True 47`, `ship equal True`
- pytest test_score.py + test_band.py: base `34 failed, 259 passed`; diff `34 failed, 265 passed`
- `git status --porcelain` in the reviewed tree is empty after the runs.
- Scratch: C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10946IMT-1 (x/gen.py: the controls, x/rows.py: the replay).
