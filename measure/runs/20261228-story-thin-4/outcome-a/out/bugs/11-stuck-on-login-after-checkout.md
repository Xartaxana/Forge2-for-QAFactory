# After Proceed to Checkout a guest who signs in stays on the login page

Requirement and source: AUTH.md: "guests are redirected to sign in and return to checkout".
Severity: major: it happens on the normal way to buy as a guest; the way round (click Cart again) is not said on screen
Impact: A guest trying to pay sees the sign-in form again although signed in, and may give up.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run only (automated test and scripted browser on fresh data); no person has repeated it by hand.

## Start
A visitor with a book in the cart and an existing account.

## Steps
1. Open the cart.
2. Press Proceed to Checkout.
3. Sign in.

## Expected
The checkout page with the same books.

## Actual
The header shows Logout; the page stays on /login?callbackUrl=%2Fcheckout with the sign-in form.

## Evidence
out/evidence/look1/t9-after-login.png, out/evidence/look1/look5.log, out/evidence/look1/look6.log; out/evidence/runs/run8.log. Reproduced in every run.

## Red test
`tests/e2e/cart/sign-in-and-checkout.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/e2e/cart/sign-in-and-checkout.spec.ts -g "returns to checkout with the books"`; output: out/evidence/runs/run8.log

## Manifestations
Through the cart button.

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
Opening /checkout directly by address as a guest and signing in does return.
