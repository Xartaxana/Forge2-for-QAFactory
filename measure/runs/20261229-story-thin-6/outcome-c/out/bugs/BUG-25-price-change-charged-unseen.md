# A price or cart change made while checkout is open is charged without being shown

Severity: major (money taken that the shopper never saw (critical), one step down: needs a change during checkout)
Impact: The shopper pays more than shown ($15.79 shown, $37.39 charged after a price change; $15.79 shown, $19.03 charged after an add in another tab).
Expected, and its source: Product owner: when the price or the cart changes after checkout has shown the total, a charge of a sum that was not on the screen, with no warning, is a bug .
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
Verified user, a book at $10.00 in the cart.

## Steps
1. Open checkout; note the total.
2. Admin changes the price to $30.
3. Press Place Order.

## Second way: the cart changes
1. Open checkout; note the total.
2. In another tab press Add to Cart on a second book.
3. In the first tab press Place Order.

## Actual
The order is created at the new price, or with the added book, no warning.

## Evidence
- `out/evidence/look/t11-checkout-price.txt`
- `out/evidence/look/t11-checkout-before.png`
- `out/evidence/look/t15-order.txt`
- last run of the tests: `out/evidence/runs/item13-14.txt` (both rows red)

## Red test
`tests/e2e/cart/stock_and_price.spec.ts`: `npx playwright test tests/e2e/cart/stock_and_price.spec.ts --project=chromium --workers=1 --retries=0 -g "sum not shown at checkout"`

## Cause
The order re-prices the cart and the request carries no expected total.

## Around it
Nothing further tried.

Duplicates: searched only among these drafts; the tracker is not reachable.
