# BUG-05: Book page quantity field refills with 1 when erased, so typing 3 gives 13

**Severity:** Medium - the shopper can add ten more copies than meant.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. Open /books/1.
2. In Quantity press End, Backspace, then type 3.

## Expected
The field shows 3. Plain logic.

## Actual
Backspace puts 1 back at once; typing 3 gives 13. Add to Cart then asks for 13 (above the stock of 10 it is refused with the short-lived message of BUG-02; with stock 13 or more, 13 copies are added).

## Evidence
`out/evidence/ui-1.txt` (detail), `out/evidence/detail-erase-type3.png`; test `BUG-05`.

## Also (found by the checkers)
Keying 2.5 puts 15 in the field and 15 copies go into the cart; -3 gives 13 (`out/evidence/probe1.txt`, `detail-key-2.5.png`).
