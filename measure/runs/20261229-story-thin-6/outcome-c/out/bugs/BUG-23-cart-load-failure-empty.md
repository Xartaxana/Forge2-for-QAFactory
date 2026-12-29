# When the cart fails to load it is shown as empty

Severity: minor (needs a failed request; reload recovers)
Impact: The shopper believes the books are gone and adds them again.
Expected, and its source: Product owner 5.1: a failure is shown; plain logic: a failed load is not an empty cart.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
A cart with a book.

## Steps
1. Make GET /api/cart answer 500 (failure caused on purpose).
2. Open the cart.

## Actual
"Your cart is empty" (with a short "Failed to load cart" notice).

## Evidence
- `out/evidence/look/t10-load.txt`
- `out/evidence/look/t10-cart500.png`
- last run of the tests: `out/evidence/runs/item13-12.txt`

## Red test
`tests/e2e/cart/checkout_and_account.spec.ts`: `npx playwright test tests/e2e/cart/checkout_and_account.spec.ts --project=chromium --workers=1 --retries=0 -g "fails to load"`

## Cause
CartPage.tsx renders the empty state when loading failed.

## Around it
A failed single book request shows a whole-page error with Try again: that is normal behaviour (product owner, question 7), not a bug.

Duplicates: searched only among these drafts; the tracker is not reachable.
