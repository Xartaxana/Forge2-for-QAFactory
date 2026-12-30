# BUG-3. Two order requests sent at once make two orders from one cart (not tried by hand)

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: major: money is taken twice and stock reduced twice; the button is disabled while sending, so it needs two tabs or a client within a few milliseconds
Impact: The customer is charged twice for one cart.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. Fill a cart. 2. Send POST /api/orders twice at the same moment (a program step; two tabs by hand: not tried).

## Expected
One order; the second request is refused.
Source: docs/openapi.json checkout creates an order from the cart; common practice

## Actual
Both answer 201, two orders, stock taken twice (5 of 5). orderService.ts:101-205: the cart is read before the transaction and cleared after it; nothing claims it.

## Reproduction
Repeated: 5 of 5, suite. npx playwright test tests/api/cart/cart-add.spec.ts -g "two parallel orders" --project chromium --workers=1 --retries=0
Evidence: out/evidence/look/g.log, out/evidence/look/i.log, out/evidence/run-final.txt
Red test: tests/api/cart/cart-add.spec.ts :: two parallel orders of one cart make one order

## Manifestations
- two parallel POST /api/orders

## Look around
A double click on Place Order makes one order.
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
Related: BUG-22
