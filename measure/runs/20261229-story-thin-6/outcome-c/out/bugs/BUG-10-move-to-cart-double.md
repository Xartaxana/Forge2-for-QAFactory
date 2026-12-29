# Two presses of Move to cart on a slow connection put two copies into the cart

Severity: minor (minor by the product owner)
Impact: The shopper orders one copy too many.
Expected, and its source: Product owner: two presses, also on a slow connection, put one copy.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
Signed in, a saved book, a slow connection (POST delayed 3 s).

## Steps
1. Press Move to cart.
2. Press it again before anything changes.
3. Open the cart.

## Actual
Quantity 2.

## Evidence
- `out/evidence/look/t03-wishlist.txt`
- `out/evidence/look/t08-move-double.png`
- last run of the tests: `out/evidence/runs/item13-12.txt`

## Red test
`tests/e2e/cart/wishlist_move.spec.ts`: `npx playwright test tests/e2e/cart/wishlist_move.spec.ts --project=chromium --workers=1 --retries=0 -g "two presses of Move to cart put one copy: slow"`

## Cause
The button stays enabled while the request is in flight (WishlistPage.tsx).

## Around it
A fast double click gave 1 copy.

Duplicates: searched only among these drafts; the tracker is not reachable.
