# BUG-16: Move to cart says "Moved to cart" although removing from the wishlist failed

- Severity: minor: needs the removal request to fail right after the add succeeded.
- Impact: the book reappears in the wishlist later and can be bought twice.
- Expected, and where it comes from: Product owner: Move to cart removes the book from the list only if it really was added; after success the book is gone from the wishlist.
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
A book in the wishlist.

## Steps
1. Make the wishlist removal answer 500 (done by a test).
2. Press Move to cart.
3. Reload.

## Expected
No "Moved to cart" while the book stays saved.

## Actual
"Moved to cart", the row disappears, and after reload the book is still saved.

Reproduced: Fails in every full run of the suite (run4) and in the scripted look.

## Manifestations
- The removal answers 500: "Moved to cart" although the book is still saved.
- The connection is cut on the removal: no message at all, the row stays, the Cart badge is not updated although the cart holds 1 copy, unhandled "Failed to fetch".

## Evidence
- `out/evidence/part2/r2.txt`
- `out/evidence/part2/r2-wishlist-delete-cut.png`
- `out/evidence/part1/p3-w5.png`
- `out/evidence/runs/run4.txt`

## Red tests
- `npx playwright test tests/e2e/cart/wishlist-move.spec.ts --project=chromium --retries=0 -g "a failed removal is not reported"`

## Looked around
A refused or failed add keeps the book and shows the reason.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
