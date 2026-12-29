# Wishlist "Move to cart" pressed twice on a slow connection adds two copies

Severity: minor: a double click on a slow connection is ordinary; the extra copy is visible in the cart and can be removed before ordering.
Impact: The shopper gets two copies of a book they moved once and can buy both.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: A saved in-stock book (stock 2 or more), not in the cart; a slow connection (400 ms added to the add request).
Steps:
1. Open the wishlist.
2. Press Move to cart twice with a short pause.

Expected: the product owner's answer on this bug: "Move to cart" is an ordinary add of one copy, after which the book leaves the wishlist. So one saved book moves once, as one copy, even when the button is pressed twice. "Two clicks are two adds" is about "Add to Cart" and does not apply here.
Actual: Two copies and two "Moved to cart" toasts (4 of 4). Without the delay on the local stand one copy (8 of 8): the button stays enabled while the request runs.

Evidence: out/evidence/explore/run-repair-3.txt, out/evidence/review/walk2.txt, out/evidence/review/M-wishlist-slow-dblclick.png
Red test: tests/e2e/cart/add-to-cart.spec.ts. Command: npx playwright test tests/e2e/cart/add-to-cart.spec.ts -g "double click on a slow connection" --project=chromium --retries=0
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
