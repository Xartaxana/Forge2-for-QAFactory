# BUG-04: Cart quantity is saved and the page reloaded on every keystroke: a two-digit number cannot be typed

**Severity:** High - ordinary typing stores a wrong quantity that can go to checkout.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. Add The Hobbit (stock 20), 5 copies.
2. Open Cart, select the quantity, type 1 then 2 at normal speed.
3. Also: put the cursor in the field and press Backspace.

## Expected
Quantity 12; erasing a field while editing raises no error. Plain logic (story: "the cart should show quantity = 3 and the correct subtotal" - the chosen quantity).

## Actual
Quantity is 1: the first key is saved, the list is replaced by a loading skeleton, focus is lost and the 2 goes nowhere. Erasing shows "Valid quantity is required". Typing 0 after 1 works only because it is a single key. The arrows also lose focus after each step.

## Evidence
`out/evidence/ui-2.txt` (cart-type-12), `out/evidence/cart-type12.png`, `out/evidence/ui-1.txt` (cartpage), `out/evidence/cart-erase.png`; test `BUG-04`.

Keys were sent by Playwright one at a time (300 ms apart).

## Also (found by the checkers)
Every quantity change or removal also jumps the page to the top, so the changed row goes off screen (`out/evidence/w08-before-arrow.png`, `w09-after-arrow.png`).
