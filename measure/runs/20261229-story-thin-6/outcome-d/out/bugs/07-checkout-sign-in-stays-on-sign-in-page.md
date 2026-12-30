# After "Proceed to Checkout" and sign-in the shopper stays on the sign-in form and the button keeps leading back to it

- Severity: major: every guest who goes to checkout by the button meets it; the flow is blocked and the way round is not shown to them.
- Impact: the shopper who has just signed in cannot get to payment by the buttons in front of them.
- Requirement: AUTH.md: "guests are redirected to sign in and return to checkout".
- Expectation from: written requirement (AUTH.md: guests are redirected to sign in and return to checkout)
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: searched this work's 19 drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
A guest; an existing account; a book in stock.

## Steps
1. As a guest add a book, open the cart, press Proceed to Checkout
2. Sign in on the form that opens
3. Look at the page; go to Cart and press Proceed to Checkout again

## Expected
The checkout page with the same items.

## Actual
"Successfully logged in" and the nav shows Logout, but the sign-in form stays at /login?callbackUrl=%2Fcheckout, also after reload; Cart, Proceed to Checkout leads to it again.

## Breaks at
the Proceed to Checkout button: opening /checkout from the address bar returns correctly.

## Cause (from reading the code)
Not established. Likely the client router keeps the redirect to /login it got as a guest; not verified.

## Looked around
Typing /checkout or /orders in the address as a guest returns there correctly after sign-in. After a full page load of /cart the button works. Seen 5 of 5 times by the button.

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/signin_merge.spec.ts --project=chromium --retries=0 -g "checkout redirect"` (tests/e2e/cart/signin_merge.spec.ts "guest cart follows the shopper through sign-in (checkout redirect)")

## Evidence
- out/evidence/run-full.txt
- out/evidence/p3-redirect-neighbours.txt
- out/evidence/p3-redirect-escape.txt
- out/evidence/p3-redirect-stuck.png
