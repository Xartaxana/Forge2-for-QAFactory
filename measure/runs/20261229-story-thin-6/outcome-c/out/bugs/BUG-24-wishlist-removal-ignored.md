# Move to cart says "Moved to cart" although the book was not removed from the wishlist

Severity: minor (needs the removal request to fail)
Impact: The shopper moves it again and gets two copies.
Expected, and its source: Plain logic (assumption): a move is reported done only when the book left the wishlist.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
Signed in, a saved book.

## Steps
1. Make DELETE /api/wishlist/{id} fail (failure caused on purpose).
2. Press Move to cart.
3. Reload.

## Actual
"Moved to cart"; the book is in the cart and still saved.

## Evidence
- `out/evidence/look/t03-removal.txt`
- `out/evidence/look/t03-removal-500.png`
- last run of the tests: `out/evidence/runs/item13-12.txt`

## Red test
`tests/e2e/cart/wishlist_move.spec.ts`: `npx playwright test tests/e2e/cart/wishlist_move.spec.ts --project=chromium --workers=1 --retries=0 -g "failed wishlist removal"`

## Cause
WishlistPage.tsx does not read the answer of the removal.

## Around it
Nothing further tried.

Duplicates: searched only among these drafts; the tracker is not reachable.
