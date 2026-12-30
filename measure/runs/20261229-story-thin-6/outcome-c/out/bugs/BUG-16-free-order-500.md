# An order of a free book fails with "Internal server error"

Severity: minor (a flow blocked (major), one step down: a cart worth nothing is rare)
Impact: The shopper cannot get the free book.
Expected, and its source: openapi allows price 0; plain logic: it can be ordered or is refused with a reason.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
Verified user; a book priced 0 alone in the cart.

## Steps
1. Open checkout (total $0.00).
2. Fill in the form, press Place Order.

## Actual
"Internal server error"; POST /api/orders answers 500.

## Evidence
- `out/evidence/walk/item1-38-order.txt`
- `out/evidence/walk/item1-38-free-after.png`
- last run of the tests: `out/evidence/runs/item13-11.txt`

## Red test
`tests/api/cart/cart_api.spec.ts`: `npx playwright test tests/api/cart/cart_api.spec.ts --project=chromium --workers=1 --retries=0 -g "price extreme never ends in a server error: a free book"`

## Cause
payments/mockProvider.ts throws for an amount of 0; the order service charges it anyway (a real provider integration must be checked too).

## Around it
Nothing further tried.

Duplicates: searched only among these drafts; the tracker is not reachable.
