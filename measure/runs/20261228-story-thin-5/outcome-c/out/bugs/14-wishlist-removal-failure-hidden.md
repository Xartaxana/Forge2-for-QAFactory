# Wishlist "Move to cart" shows success although the book stayed on the wishlist (caused server fault)

Severity: minor: needs the removal call to fail; a reload shows the truth.
Impact: The shopper is told something that is not true and may add it again.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: Signed-in user with a saved book.
Steps:
1. Make DELETE /api/wishlist/{id} answer 500.
2. Press Move to cart.
3. Reload.

Expected: Written requirement: a book moved to the cart leaves the wishlist; a failure is not shown as success.
Actual: when the removal answers 500: "Moved to cart", the book disappears, and is back after reload. When the removal request is dropped (connection cut): nothing at all is said, no success and no error (out/evidence/explore/ui-look4.txt, out/evidence/explore/wishlist-removal-abort.png).

Evidence: out/evidence/explore/run-all-2.txt, out/evidence/explore/wishlist-removal-500.png
Red test: tests/e2e/cart/cart-journeys.spec.ts. Command: npx playwright test tests/e2e/cart/cart-journeys.spec.ts -g "failed wishlist removal" --project=chromium --retries=0
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
