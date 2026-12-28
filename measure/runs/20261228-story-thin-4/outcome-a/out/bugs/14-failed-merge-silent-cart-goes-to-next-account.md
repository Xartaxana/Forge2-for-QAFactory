# When moving the guest cart fails at sign-in, sign-in reports success, the books are missing and the next account on the browser gets them

Requirement and source: README: "Guest cart that follows you into your account at sign-in"; the guest cart is not applied to the next account on the same browser; product owner: a server error is never shown as success.
Severity: major: another person receives the shopper's books and the shopper is told nothing; it needs a server error on one call, which lowers it from critical
Impact: A shopper finds an empty cart after "Successfully logged in!"; whoever signs in next on the same browser gets their books.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run and an independent reader of it (scripted browser and API on fresh data); no person has repeated it by hand.

## Start
A visitor with 2 copies of a book in the cart. The merge call POST /api/cart/merge is made to answer 500 (a caused failure).

## Steps
1. Sign in. 2. Open the cart. 3. Log out. 4. Sign in to another account on the same browser and open the cart.

## Expected
The shopper is told the cart could not be moved (or it is moved later); the other account never gets the books.

## Actual
Only "Successfully logged in!"; the first account says "Your cart is empty"; the second account holds the 2 copies.

## Evidence
out/evidence/repair/look.log, out/evidence/repair/I-signed-in.png, out/evidence/repair/I-first-cart.png, out/evidence/repair/I-second-cart.png; out/evidence/runs/run9.log.

## Red test
`tests/e2e/cart/sign-in-and-checkout.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/e2e/cart/sign-in-and-checkout.spec.ts -g "a failed merge"`; output: out/evidence/runs/run9.log

## Manifestations
Silence at sign-in; the handover to the next account.

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
Only the 500 answer was tried; a dropped connection on the merge call was not.
