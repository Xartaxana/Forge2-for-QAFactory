# An oversized book or line id answers 500 instead of a refusal (API only)

Severity: minor (only a hand-made request reaches it)
Impact: An API client gets a server error for bad input.
Expected, and its source: openapi: unknown book answers 404; plain logic: bad input is not a server error.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
Any session.

## Steps
1. POST /api/cart {"bookId": 99999999999, "quantity": 1} (also PUT or DELETE /api/cart/99999999999).

## Actual
500 INTERNAL_ERROR.

## Evidence
- `out/evidence/look/t07-api.txt`
- last run of the tests: `out/evidence/runs/item13-11.txt`

## Red test
`tests/api/cart/cart_api.spec.ts`: `npx playwright test tests/api/cart/cart_api.spec.ts --project=chromium --workers=1 --retries=0 -g "unknown book is refused: 99999999999"`

## Cause
The id is not limited to the database integer range (cause not verified in a server log).

## Around it
999999 answers 404.

Duplicates: searched only among these drafts; the tracker is not reachable.
