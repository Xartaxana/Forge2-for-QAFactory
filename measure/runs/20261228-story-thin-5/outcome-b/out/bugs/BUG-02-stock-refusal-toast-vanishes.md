# BUG-02: On the book page the "not enough stock" message disappears after about half a second

**Severity:** Medium - the only explanation why nothing was added cannot be read.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. Open /books/1 (stock 10).
2. Set Quantity 20, press Add to Cart.

## Expected
The refusal stays long enough to read, as other error messages do (4 s, and as the same refusal does on the catalog card). Plain logic; story: the shopper should see a message when nothing is added.

## Actual
"Only 10 in stock and 3 already in your cart" is on screen at 0.2 s and gone at 1.0 s. The field keeps 20; nothing else on the page says the add failed. The same happens for a second add of Last Copy.

## Evidence
`out/evidence/ui-1.txt` (detail), `out/evidence/detail-overstock-0.2s.png`, `out/evidence/detail-overstock-1s.png`; test `BUG-02`.
