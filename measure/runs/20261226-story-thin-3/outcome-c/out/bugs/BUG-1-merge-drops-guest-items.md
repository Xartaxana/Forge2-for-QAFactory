# BUG-1: Guest cart items are deleted at sign-in when the account cart already has a book

- Requirement / expectation: README: "Guest cart that follows you into your account at sign-in". docs/AUTH.md: "the higher quantity wins when both carts hold the same book, capped at stock" (nothing allows dropping other books).
- Severity: critical: cart contents are lost without a message; any returning shopper with something left in the cart who adds as a guest hits it, by everyday actions
- Impact: A returning shopper loses every book added before signing in; they may order without it.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: a registered account; signed out.

## Steps
1. Sign in, add book A (The Great Gatsby / any), sign out.
2. As a guest, open another book B and press Add to Cart (badge 1).
3. Sign in to the same account.
4. Open Cart.

## Expected
Both A and B are in the cart.

## Actual
Only A is in the cart, the message says "Successfully logged in!". B is gone, also from the guest cart. Control: with an empty account cart both guest books are moved. Reproduced by API and in the browser.

## Evidence
out/evidence/api-probe2.txt (merge and control), out/evidence/walk.txt, out/evidence/merge-guest-cart-before.png, out/evidence/merge-account-cart-after.png

## Red test
`tests/e2e/cart/add-to-cart.spec.ts` — `npx playwright test tests/e2e/cart/add-to-cart.spec.ts -g "added to an account cart" --project chromium`

## Duplicates and links
Duplicates: the other bugs of this run have different causes; the project's tracker was not searched (not reachable).

## Look around
Registration followed by first sign-in keeps the guest cart. Code: src/lib/services/cartService.ts, mergeGuestCart: `else if (wanted > 0 && !accountHasCart)` ... otherwise the guest item is deleted.

More ways to it: sign out in one tab and press Add in another that was opened signed in (out/evidence/look1.txt); the session cookie is gone while a book page is open (cookie removed by the test) and Add says "Book added to cart" with the page still looking signed in (out/evidence/probe-final2.txt). In both the book goes to the guest cart and is dropped at the next sign-in if the account cart holds anything. The same-book merge was walked: the higher quantity wins and is capped at stock (out/evidence/look1.txt, probe-final2.txt).

Status: draft, not filed; seen only by this run.
