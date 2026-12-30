# A cart line can hold more than 999 copies when added in parts

Severity: minor (unrealistic case by the product owner; needs stock above 999)
Impact: An order the shop does not intend to accept.
Expected, and its source: Product owner: a line holds at most 999 copies, also added in parts.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
A book with stock 2000.

## Steps
1. Add 999 copies.
2. Add 1 more.

## Actual
201; the line holds 1000.

## Evidence
- `out/evidence/walk/item1-43.txt`
- `out/evidence/walk/item1-43-over999.png`
- last run of the tests: `out/evidence/runs/item13-11.txt`

## Red test
`tests/api/cart/cart_api.spec.ts`: `npx playwright test tests/api/cart/cart_api.spec.ts --project=chromium --workers=1 --retries=0 -g "exceed 999"`

## Cause
cartService.addToCart checks the sum only against stock.

## Around it
Nothing further tried.

Duplicates: searched only among these drafts; the tracker is not reachable.
