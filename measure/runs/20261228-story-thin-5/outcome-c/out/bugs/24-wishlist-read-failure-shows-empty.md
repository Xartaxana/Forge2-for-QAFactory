# A wishlist that cannot be loaded is shown as empty (caused fault)

Severity: minor: needs the wishlist read to fail, which is rare; a reload after recovery shows the books again.
Impact: The shopper is told they have saved nothing; they cannot move the saved books to the cart and may save them again or leave.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: A signed-in shopper with one saved book; GET /api/wishlist made to answer 500, or the connection cut for that request (a caused failure).
Steps:
1. Open the wishlist.

Expected: the product owner's answer (question 10, 4a): "When the cart or the wishlist did not load, the page says so and does not call it empty."
Actual: "0 books", "Nothing saved yet", "Use Save for later on a book page to keep it here." With a 500 there is no message at all. With the connection cut a passing "Failed to load wishlist" shows over the same empty page. Read back without the fault, the book is still saved.

Manifestations: server error (test row "server error": no notice, empty page); connection lost (test row "connection lost": notice, empty page; stays broken if only the server error is handled).
Evidence: out/evidence/answers/probe.txt, out/evidence/answers/run-answers-1.txt, out/evidence/answers/wishlist-500-shown-empty.png, out/evidence/answers/wishlist-lost-shown-empty.png
Red test: tests/e2e/cart/cart-journeys.spec.ts. Command: npx playwright test tests/e2e/cart/cart-journeys.spec.ts -g "" --project=chromium --retries=0
Links: BUG-17 is the same symptom on the cart page, a separate page that can stay broken after this one is mended.
Duplicates: other drafts of this run compared; the tracker is unreachable and was not searched.
Look around: wishlist removal failure is BUG-14; adding from the wishlist under faults is BUG-13.
