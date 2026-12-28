# BUG-13: "Move to cart" from the wishlist does not notice that removal from the wishlist failed

- Requirement / expectation: Plain logic: an action reports what really happened.
- Severity: minor: needs a sign-out in another tab, or a failed request between the two steps
- Impact: The shopper reads "Moved to cart" while the book is still wishlisted and, after a sign-out, sits in a guest cart instead of their account cart; with a cut connection they get no message and may add a second copy.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: signed in, a book in the wishlist, Wishlist open.

## Steps
1. Open a second tab and sign out there.
2. In the first tab press Move to cart.

## Expected
The shopper is told to sign in; nothing is reported as moved.

## Actual
"Moved to cart", the row leaves the list; the book is in the guest cart, the wishlist still holds it, the account cart is empty.
Other triggers (caused by the test): the removal answering 500 gives the same false "Moved to cart" (out/evidence/probe-final2.txt); a cut connection gives no message and the row stays (out/evidence/walk.txt).

## Evidence
out/evidence/ui11.txt, out/evidence/wish-after.txt, out/evidence/u11-wish.png, out/evidence/probe-final.txt, out/evidence/wishlist-move-signed-out.png

## Red test
`tests/e2e/cart/cart-session.spec.ts` — `npx playwright test tests/e2e/cart/cart-session.spec.ts -g "does not report success" --project chromium`

## Duplicates and links
Duplicates: compared with the other bugs of this report; the project's tracker was not searched (not reachable). The guest copy is then exposed to BUG-1.

## Look around
A successful move and the disabled button for an out-of-stock book work; an add that fails keeps the book in the wishlist.

Status: draft, not filed.
