# A fractional quantity on the cart page is silently saved as 1

Severity: minor (needs a fraction typed or pasted; the field shows the result)
Impact: The line silently drops from 5 copies to 1.
Expected, and its source: openapi: quantity is an integer 1..999; product owner 5.1: a refusal is shown.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
A cart line with quantity 5.

## Steps
1. Paste 1.5 into the quantity field.

## Actual
Stored 1, no message.

## Evidence
- `out/evidence/walk/item1-30.txt`
- `out/evidence/walk/item1-30-from5-1_5.png`
- last run of the tests: `out/evidence/runs/item13-11.txt`

## Red test
`tests/e2e/cart/cart_quantity.spec.ts`: `npx playwright test tests/e2e/cart/cart_quantity.spec.ts --project=chromium --workers=1 --retries=0 -g "fractional quantity"`

## Cause
CartPage.tsx truncates the value to a whole number before sending.

## Around it
0 and -1 are not stored and the field returns to 5.

Duplicates: searched only among these drafts; the tracker is not reachable.
