# Two order requests at once charge twice: two paid orders from one cart (not tried by hand; brought out by program timing)

- Severity: major: money is taken twice (grave), but it needs two submissions in the same instant; the button guards a double click in one tab, so it is taken one step down from critical.
- Impact: the shopper pays twice and receives a second order they did not choose; the shop loses the stock.
- Requirement: API, order operation: "Pay for the signed-in user cart and turn it into an order".
- Expectation from: written requirement (API description: pay for the cart and turn it into an order) and plain logic
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: searched this work's 19 drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
A confirmed account; a book with stock 10.

## Steps
1. Sign in with a confirmed account and put 2 copies of a book (stock 10) into the cart
2. Open /checkout in two tabs and fill the payment in both
3. Press Place Order in both tabs at the same time (or send two POST /api/orders at once)

By a person: press Place Order in two windows as close together as you can (not tried by hand). It comes out by two requests or two scripted presses at once.

## Expected
One order, one charge, stock 8, the other request refused.

## Actual
Both requests answer 201: two PAID orders of 2 copies each, stock 6.

## Breaks at
step 3 done at the same instant: one after the other the second order is refused.

## Cause (from reading the code)
Code reading (orderService.createOrder): the cart is read and charged outside any lock, and nothing ties the request to one cart.

## Looked around
Pressed one after the other the second is refused "Cart is empty". A double click on the button in one tab makes one order. With the cart holding the whole stock the second request is refused (400), so it needs stock for both.

## Red test
`NODE_ENV=prod npx playwright test tests/api/cart/cart_merge_orders.spec.ts --project=chromium --retries=0 -g "two order requests at once"` (tests/api/cart/cart_merge_orders.spec.ts "two order requests at once make one order")

## Evidence
- out/evidence/run-full.txt
- out/evidence/p3-orders.txt
- out/evidence/p1-two-tabs-pay.txt
- out/evidence/p1-two-tabs-pay.png
