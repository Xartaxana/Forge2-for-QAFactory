# Checkout shows "Something went wrong" when the total is above $100,000

Severity: minor (purchase blocked (major), one step down: such a total is very unlikely in a bookstore)
Impact: The shopper cannot check out such a cart.
Expected, and its source: Cart and checkout show the same sums (the cart page shows them correctly).
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
Verified user; one book priced 100000 (the highest allowed price) in the cart.

## Steps
1. Open checkout.

## Actual
Error page; console: "RangeError: Amount is too large". The quote endpoint answers 200.

## Evidence
- `out/evidence/walk/item1-38-page.txt`
- `out/evidence/walk/item1-38-checkout-q1.png`

## Red test
`tests/e2e/cart/checkout_and_account.spec.ts`: `npx playwright test tests/e2e/cart/checkout_and_account.spec.ts --project=chromium --workers=1 --retries=0 -g "total above"` (red in `out/evidence/runs/item13-14.txt`)

## Cause
src/lib/money.ts toCents refuses amounts above the highest single price (100,000.00) and the checkout page uses it for totals (inferred from the error text).

## Around it
The cart page shows the same sums correctly.

Duplicates: searched only among these drafts; the tracker is not reachable.
