# BUG-06: Simultaneous adds of one book are lost or refused with "Already exists"

**Severity:** Low - needs overlapping requests; only a program produced it here (5 quick hand-like clicks all counted, out/evidence/ui-4.txt).
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
Program only: from one guest session send 6 POST /api/cart {bookId: 8, quantity: 1} at the same moment (`node out/scripts/race.cjs`).

## Expected
Six copies (stock 20), or an honest refusal; a success answer means the copy is in the cart. Plain logic.

## Actual
Run A: six 201 answers, cart has 4. Run B: one 201, five 409 {"error":"Already exists"}, cart has 1. Stock was never exceeded.

## Evidence
`out/evidence/race.txt`, `out/evidence/api-probe.txt`; test `BUG-06` in tests/api/cart/cart.spec.ts.

## Also (found by the checkers)
A quantity set with PUT is also overwritten by a simultaneous add (12 of 30, `out/evidence/probe11.txt`). The 409 "Already exists" is not in the published description of POST /api/cart.
