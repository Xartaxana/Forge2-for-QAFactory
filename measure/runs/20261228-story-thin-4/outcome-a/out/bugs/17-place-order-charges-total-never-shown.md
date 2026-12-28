# Place Order charges a total the shopper never saw when price or cart changed during checkout

Requirement and source: Product owner: "the shopper must not be charged a total they have not seen: if the price or the contents of the cart change after checkout has shown the total, \"Place Order\" must tell the shopper, show the new total and charge only after they confirm it."
Severity: major: money is charged without consent; lowered one step from critical because the change has to fall inside one open checkout
Impact: A shopper pays more than the amount they agreed to.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run only (automated test on fresh data); the steps have not been walked by hand.

## Start
A signed-in verified shopper with 1 copy of a $10 book in the cart.

## Steps
1. Open /checkout and note the total.
2. Elsewhere, raise the price to $20 (admin), or add 3 more copies to the same cart (another tab).
3. On the first screen fill the form and press Place Order.

## Expected
The shopper is told of the change and shown the new total; nothing is charged until they confirm.

## Actual
The order is paid at once: $26.59 after the price rose (items total shown before: $10.00, 1 copy); $48.19 for 4 copies after the copies were added. The message says only "Order placed successfully!".

## Evidence
out/evidence/runs/run10.log, out/evidence/answers/checkout-price-rose.png, out/evidence/answers/checkout-copies-added.png; earlier out/evidence/repair/look.log.

## Red test
`tests/e2e/cart/sign-in-and-checkout.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/e2e/cart/sign-in-and-checkout.spec.ts -g "Place Order after"`; output: out/evidence/runs/run10.log

## Manifestations
Price rise; copies added to the cart.

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
A price drop and a removed or reduced line were not tried.
