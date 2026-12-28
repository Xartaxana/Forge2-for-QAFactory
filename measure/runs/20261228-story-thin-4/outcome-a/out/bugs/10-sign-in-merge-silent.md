# Sign-in lowers quantities and drops out-of-stock books without telling the shopper

Requirement and source: Product owner: "the quantity must not be changed silently. The shopper must be told which book was lowered and to how many copies, or which book was left out because it is out of stock."
Severity: major: the order can go out with fewer books than chosen and no notice; needs stock to fall between adding and signing in
Impact: A shopper buys less than they chose without knowing.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run only (automated test and scripted browser on fresh data); no person has repeated it by hand.

## Start
A guest cart with 4 copies; stock then drops to 2 (or 0).

## Steps
1. Sign in.
2. Open the cart.

## Expected
A message naming the book and the new quantity, or why it was left out.

## Actual
Only "Successfully logged in!"; the cart holds 2, or the book is gone.

## Evidence
out/evidence/look1/t12-after-login.png, out/evidence/look1/t12-cart.png, out/evidence/look1/look2.log; out/evidence/runs/run8.log.

## Red test
`tests/e2e/cart/sign-in-and-checkout.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/e2e/cart/sign-in-and-checkout.spec.ts -g "sign-in after a l"`; output: out/evidence/runs/run8.log

## Manifestations
Lowered guest quantity; lowered account line (account 4, guest 1, stock 2: cart holds 2, nothing said); left-out book while another guest book merges (separate rows, run9).

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
With nothing to change, the quantity is kept.
