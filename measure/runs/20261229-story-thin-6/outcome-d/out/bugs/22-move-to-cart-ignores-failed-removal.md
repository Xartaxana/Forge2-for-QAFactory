# Move to cart does not notice that the book was not removed from the wishlist

- Severity: minor: needs a failure of the second request only.
- Impact: with a server error the shopper is told the book was moved, and it is back on the wishlist after a reload; with a dropped connection nothing is said.
- Requirement: A move removes the book from the wishlist after the add; success is not reported for a move half done (assumption ).
- Expectation from: plain logic
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: compared with this work's drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
Signed in, a book saved on the wishlist page.

## Steps
1. Make DELETE /api/wishlist/<book> answer 500 (or drop it)
2. Press Move to cart
3. Reload

## Expected
The failure is told and no success is shown (or the removal is completed).

## Actual
500: "Moved to cart", the book leaves the page and is back after reload. Drop: the book is in the cart, no message, an uncaught "Failed to fetch".

## Breaks at
the DELETE; the add itself works.

## Cause (from reading the code)
WishlistPage.moveToCart ignores the DELETE answer. Separate from bug 10 (no retry of an add).

## Looked around
Control without a fault: cart +1, wishlist empty.

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/refusals_and_failures.spec.ts --project=chromium --retries=0 -g "half-done"` (both rows red)

## Evidence
- out/evidence/run-fix-1.txt
- out/evidence/second-wishlist-delete-500.png
- out/evidence/second-wishlist-delete-abort.png
