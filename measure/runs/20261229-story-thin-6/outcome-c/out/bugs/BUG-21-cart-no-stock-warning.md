# The cart page does not warn when stock falls below the quantity in the cart

Severity: minor (minor by the product owner; checkout still refuses)
Impact: The shopper learns only at checkout.
Expected, and its source: Product owner: the cart page should warn the shopper.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
A cart line with 3 copies.

## Steps
1. Admin lowers the stock to 1 (or 0).
2. Reload the cart.

## Actual
No warning.

## Evidence
- `out/evidence/look/t12-price-stock.txt`
- `out/evidence/look/t12-stock0.png`
- last run of the tests: `out/evidence/runs/item13-12.txt`

## Red test
`tests/e2e/cart/stock_and_price.spec.ts`: `npx playwright test tests/e2e/cart/stock_and_price.spec.ts --project=chromium --workers=1 --retries=0 -g "cart page warns"`

## Cause
The cart page does not compare quantity with stock.

## Around it
Checkout refuses and the line can be lowered.

Duplicates: searched only among these drafts; the tracker is not reachable.
