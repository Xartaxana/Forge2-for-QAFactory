# An order of about $100 million answers 500 (only by request: the checkout page already fails)

Severity: minor (an extreme amount, reachable only by a direct request)
Impact: No order and no reason.
Expected, and its source: Plain logic: accepted or refused with a reason, never a server error.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
Verified user; 999 copies of a book priced 100000.

## Steps
1. POST /api/orders with a valid card.

## Actual
500 INTERNAL_ERROR.

## Evidence
- `out/evidence/walk/item1-38-order.txt`
- last run of the tests: `out/evidence/runs/item13-11.txt`

## Red test
`tests/api/cart/cart_api.spec.ts`: `npx playwright test tests/api/cart/cart_api.spec.ts --project=chromium --workers=1 --retries=0 -g "price extreme never ends in a server error: 999 copies"`

## Cause
Not verified; the sum in cents exceeds a 32-bit integer, which is the likely reason.

## Around it
Nothing further tried.

Duplicates: searched only among these drafts; the tracker is not reachable.
