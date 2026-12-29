# BUG-09: Move to cart on the wishlist does not handle failed requests

**Severity:** Low - needs a network or server failure.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
A. Block POST /api/cart (program), press Move to cart.
B. Make DELETE /api/wishlist/{bookId} answer 500 (program), press Move to cart, reload.

## Expected
A failure is told in words; "Moved to cart" only if the book really left the wishlist. Plain logic.

## Actual
A: nothing happens, no message (unhandled "Failed to fetch"). B: "Moved to cart", book disappears from the list, after reload it is back.

## Evidence
`out/evidence/ui-2.txt` (wishlist), `out/evidence/wishlist-abort.png`; test `BUG-09` (case A).
