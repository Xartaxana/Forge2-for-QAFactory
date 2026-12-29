# BUG-08: A cart that failed to load is shown as "Your cart is empty"

**Severity:** Medium - the shopper believes the cart is lost.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. Add Dune.
2. Make GET /api/cart answer 500 (program: request interception).
3. Open /cart.

## Expected
An error with a way to retry; not a statement that the cart is empty. Plain logic.

## Actual
"Failed to load cart" toast for a few seconds over a page saying "Your cart is empty" with Browse Books.

## Evidence
`out/evidence/ui-2.txt` (cart-load-fail), `out/evidence/cart-get-500.png`; test `BUG-08`.

## Also (found by the checkers)
If one book's details fail to load (interception), the whole cart page becomes "Something went wrong" (`out/evidence/cart-one-book-500.png`).
