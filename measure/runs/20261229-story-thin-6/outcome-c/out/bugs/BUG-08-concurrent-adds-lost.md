# Simultaneous adds lose copies or answer "Already exists" (comes out by parallel requests, not reproduced by hand)

Severity: minor (quantity silently lost (major), one step down: two presses at a person's pace were counted)
Impact: A customer adding from two places at the same instant gets fewer copies than confirmed.
Expected, and its source: Product owner 5.3: simultaneous adds are not silently lost and give no server error.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
A guest or user with a cart session; a book with stock 100.

## Steps
1. Send 10 POST /api/cart {bookId, quantity 1} at the same time (only a program does this; a double click by hand was counted as 2; two tabs pressed by a script 0 to 500 ms apart counted both, 5 of 5, out/evidence/walk/walk-repair.txt).
2. Read GET /api/cart.

## Actual
All 10 answer 201, the line holds 2-4. With no line yet some runs answer 409 "Already exists" to 7-8 of them.

## Evidence
- `out/evidence/look/t08-twice.txt`
- `out/evidence/runs/item13-11.txt`
- last run of the tests: `out/evidence/runs/item13-11.txt`

## Red test
`tests/api/cart/cart_api.spec.ts`: `npx playwright test tests/api/cart/cart_api.spec.ts --project=chromium --workers=1 --retries=0 -g "simultaneous adds"`

## Cause
cartService.addToCart reads the line and then writes it, with no lock or atomic increment.

## Around it
Never above stock.

Duplicates: searched only among these drafts; the tracker is not reachable.
