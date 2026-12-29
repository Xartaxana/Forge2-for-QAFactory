# BUG-04: Two orders sent at the same moment from one cart are both paid (not tried by hand)

- Severity: major: money is charged twice (a grave harm), but it needs two requests within the same instant: two tabs or a retried request; one double click on Place Order made one order, so one step below critical.
- Impact: the shopper pays twice and the shop takes stock twice for one cart.
- Expected, and where it comes from: product owner's answer: "One cart makes one order: stock is taken once and payment is taken once."
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
Signed in, one book x4 in the cart, stock 10.

## Steps
1. Open the checkout page in two tabs and fill both.
2. Press Place Order in both at the same instant (not tried by hand: the two requests were sent by a test as POST /api/orders twice at once).

## Expected
One order; the second request is refused.

## Actual
Both answer 201: two orders of 4 copies, both payments PAID, stock 10 to 2.

Reproduced: 10 of 10 repeats.

## Manifestations
- Three requests at once make three orders.

## Evidence
- `out/evidence/part1/p8-double-order-and-build.txt`
- `out/evidence/runs/run5.txt`

## Red tests
- `npx playwright test tests/api/cart/cart-checkout.spec.ts --project=chromium --retries=0 -g "two orders sent at once from one cart make one order"`

## Looked around
10 of 10 repeats (run5). A double click on the button makes one order.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
