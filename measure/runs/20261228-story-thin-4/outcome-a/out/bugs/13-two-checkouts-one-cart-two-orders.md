# Submitting the checkout from two tabs at once charges one cart twice (not reproduced by hand)

Requirement and source: README: checkout "creates an order ... and reduces stock"; API description: "Pay for the signed-in user cart and turn it into an order" (plain logic: one cart is paid once).
Severity: major: the shopper pays twice and stock drops twice; lowered one step from critical because it takes two submits in the same instant (a second submit 3 s later is refused)
Impact: A shopper is charged twice for one cart and the shop reserves twice the stock.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run and an independent reader of it (scripted browser and API on fresh data); no person has repeated it by hand.

## Start
A signed-in shopper with 1 copy of a book in the cart, /checkout open and filled in two tabs.

## Steps
1. Press Place Order in both tabs at the same moment (done by a script; two hands cannot time it).

## Expected
One paid order; the other submit is refused.

## Actual
Two orders, both PAID, stock reduced by 2. 2 of 2 browser rounds; two simultaneous POST /api/orders both answer 201. Control: the second tab pressed 3 s later shows "Cart is empty" and 1 order is made.

## Evidence
out/evidence/repair/look.log, out/evidence/repair/A-tab1-1.png, out/evidence/repair/A-tab2-1.png; out/evidence/runs/run9.log.

## Red test
`tests/api/cart/cart.api.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/api/cart/cart.api.spec.ts -g "two checkouts"`; output: out/evidence/runs/run9.log

## Manifestations
Two tabs; two parallel API calls.

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
A double click on the button of one tab was not tried.
