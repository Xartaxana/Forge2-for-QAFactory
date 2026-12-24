# Prices of the latest models, and work older than its price

Owner's words: W-770IMT (add the present API prices of the latest models of Claude, Codex and Gemini, and DeepSeek). Her picture: "unmeasured: no rate for gpt-6.3-astra" on requests of 23.12, whose rate rows are dated 24.12, the day the page was read.

project differs: a project's own `.light-factory/dashboard/rates.yaml` wins as today.
harness: none is named; a row is keyed by the model's id as a session file writes it.
free agent: no price table; the page is the factory's.

## 1. The rows

Written by `price.py add-rate` from the Lead's script (`forge/specs/20261224-rates-rows.sh`, every number read on the vendor's own page on 24.12.2026), then `ship`. No number is typed by the builder.

- `add-rate`: `--cache-read` and `--cache-write` stop being required. A row without one has no price for that kind; both readers already say "no rate for <model> (cache_write)" when such tokens exist. The two comment lines of `measure/rates.yaml` that list the keys say which are optional.

## 2. A price by the hour (DeepSeek)

DeepSeek charges half off peak; peak is 01:00-04:00 and 06:00-10:00 UTC, Monday to Friday, except Chinese public holidays, which no code here knows. So no clock is built: the row holds the peak price and an optional `off_peak` ("0.5", digits as a rate, above 0 and below 1): the share charged off peak.

- `price.go`: a request priced by such a row is a range, From = price * off_peak, To = price: the range the page already shows for a cache write with no split; both at once: the lowest and the highest.
- `price.py compute`: "unmeasured: no single rate for <key>: its price depends on the hour" (forge measures no such run).
- `add-rate --off-peak`; `row_why`/`rate()` refuse a value outside the form in both readers.

## 3. Work older than its first price

`pick` in both readers: the latest row not after the day, as today; when there is none, the earliest row of that key. The vendor's page shows no date, so a row's date is the day it was read, and work of the day before had no price at all. The date shown is the row's own, so the reader sees which tariff was used; `tariff` in data/dashboard.yaml says it: "%s (reference list price, not your subscription bill; work before the first date is priced by it)".

A key with no row at all stays "no rate". A row dated later than the work never wins over one that is not after it.

## Edges

- The day before, of and after a row's date; two rows of one key (Gemini 3.8 Flash changes on 2027-01-01): 24.12.2026 the first, 31.12. the first, 01.01.2027 the second, 23.12.2026 the first.
- A long prompt whose tier has its own first date; a fast request of a model with no fast row: "no rate", never the standard one.
- `off_peak` of 0, 1, 1.5, "half", null: refused in both readers. A project's row with `off_peak`.
- A row with no cache_write: 0 such tokens - priced; some - "no rate for ... (cache_write)".

## Tests

`testdata/price_cases.json` holds the cases both readers share: new rows there for sections 2 and 3 with hand-worked figures; cases that expect "no rate" for an earlier day change to the earliest row, each named in the hand-back. `ship` check green; every new row of the shipped file priced once by both readers with 1 000 000 tokens of each kind it has.
