# BUG-14: A guest who signs in on the way from the cart to checkout stays on the sign-in form

- Requirement / expectation: docs/AUTH.md: "Checkout needs an account: guests are redirected to sign in and return to checkout."
- Severity: major: the main way from a guest cart to an order is blocked with no message, and every guest who goes this way meets it (a page reload gets past it, but nothing says so)
- Impact: A guest with books in the cart cannot go on to checkout and is likely to give up the order.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: a registered account; signed out; empty cart.

## Steps
1. Add a book to the cart.
2. Open Cart and press Proceed to Checkout.
3. Sign in on the page that opens.
4. (Second sign) open Cart and press Proceed to Checkout again.

## Expected
Checkout opens after sign-in.

## Actual
The sign-in works (Logout appears, the cart is kept) but the page stays on the sign-in form at /login?callbackUrl=%2Fcheckout; Proceed to Checkout lands there again. 3 of 3 attempts by script, and the automated test. A second way, walked by hand: Proceed to Checkout, Register here, register, sign in, Cart, Proceed to Checkout shows the Sign in page although signed in; a reload fixes it.
Controls: opening the same sign-in address directly, and opening /checkout directly, both work.

## Evidence
out/evidence/look3.txt, out/evidence/l2-stuck-1.png, out/evidence/m6-signed-in-still-login.png, out/evidence/run6.txt

## Red test
`tests/e2e/cart/cart-session.spec.ts` — `npx playwright test tests/e2e/cart/cart-session.spec.ts -g "lands on checkout" --project chromium`

## Duplicates and links
Duplicates: compared with the other bugs of this report; the project's tracker was not searched (not reachable).

## Look around
Plain sign-in from the navbar is fine. Probable cause, not verified: the client router reuses the earlier redirect for /checkout.

Status: draft, not filed.
