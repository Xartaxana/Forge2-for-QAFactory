# After sign-out, session expiry or deactivation the page says "Book added to cart" and puts the book in a guest cart

- Severity: major: the shopper is told of success for a cart that is not theirs, and the book can be lost; it needs the session to end while a page stays open.
- Impact: a signed-out, expired or blocked person is told the book is in their cart; after signing in again it can be gone.
- Requirement: Owner: "If the session has expired when a product is added, the application must ask the user to sign in. A deactivated account must not act as signed in".
- Expectation from: owner answer (question 3, 2): the application must ask to sign in; a deactivated account must not get success
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: searched this work's 19 drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
A signed-in account with a book page open.

## Steps
1. Sign in and leave a book page open (same on the catalog card and the wishlist)
2. Sign out in another tab, or clear the session, or have an admin deactivate the account
3. Press Add to Cart on the open page

## Expected
The shopper is asked to sign in (deactivated: signed out or refused), no success message.

## Actual
"Book added to cart"; the book is in a guest cart. A direct POST /api/cart with a deactivated session answers 201.

## Breaks at
the session ended before step 3: with a live session the add goes to the account cart.

## Cause (from reading the code)
Code reading (session.ts, guards.ts): a request with no valid session is served as a guest; the page does not check that it is still signed in.

## Looked around
Worst effect shown: after the shopper signs in again, the added book is gone when the account cart already had a line (together with bug 04). The deactivated session cannot change the account cart (that test passes).

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/refusals_and_failures.spec.ts --project=chromium --retries=0 -g "add after the session ended|deactivated account"` (tests/e2e/cart/refusals_and_failures.spec.ts "an add after the session ended asks to sign in" (6 rows), "a deactivated account's add does not succeed as a guest" (3 rows); tests/api/cart/cart_access.spec.ts "a deactivated session add is refused")

## Evidence
- out/evidence/run-full.txt
- out/evidence/p3-session-worst.txt
- out/evidence/p1-session.txt
- out/evidence/p3-session-added.png
- out/evidence/p3-session-after-signin.png
