# A dropped connection loses the add, or reports failure after it succeeded (caused network fault)

Severity: major: on unstable networks the book is missing or added twice on retry; the wishlist says nothing at all.
Impact: Shoppers lose the add or add it twice.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: Signed-in user; product page, card or wishlist.
Steps:
1. Cut the connection during the add (before or after the server receives it).
2. Restore it and wait.

Expected: product owner's answer (question 6): if the connection drops while adding, the system completes the add.
Actual: Never retried: cart stays empty. When the server had it, product page and card say "Failed to add book to cart"; the wishlist shows no message and keeps the book.

Evidence: out/evidence/explore/run-all-2.txt, out/evidence/explore/ui-look4.txt, out/evidence/explore/fail-wishlist-abort-after.png
Red test: tests/e2e/cart/cart-journeys.spec.ts. Command: npx playwright test tests/e2e/cart/cart-journeys.spec.ts -g "dropped connection" --project=chromium --retries=0
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
