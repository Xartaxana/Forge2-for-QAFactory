# Guest cart books vanish at sign-in when the account cart already holds another book

Requirement and source: README: "Guest cart that follows you into your account at sign-in".
Severity: critical: the chosen books are deleted without a word on an everyday path (any returning customer with something in the cart)
Impact: A returning customer loses every book chosen before signing in, if the account does not already hold that book.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run only (automated test and scripted browser on fresh data); no person has repeated it by hand.

## Start
An account whose cart holds book B. A visitor who is not signed in.

## Steps
1. As a visitor add book A to the cart.
2. Sign in to the account.
3. Open the cart.

## Expected
Cart holds A and B.

## Actual
Cart holds only B; the guest line is gone. With an empty account cart A is kept.

## Evidence
out/evidence/look1/t4-account-has-other-after-login.png, out/evidence/look1/look.log; out/evidence/runs/run8.log. Reproduced in the look and every run.

## Red test
`tests/api/cart/cart.api.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/api/cart/cart.api.spec.ts -g "holds only another book"`; output: out/evidence/runs/run8.log

## Manifestations
Through the login page and the merge call alike. The screen road is red too: `tests/e2e/cart/sign-in-and-checkout.spec.ts -g "through login page"` (out/evidence/runs/run9.log).

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
Same book in both carts keeps the higher quantity; an empty account cart keeps the guest book.
