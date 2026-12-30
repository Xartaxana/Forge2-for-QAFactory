# A cart that cannot be loaded is shown as empty (caused server fault)

Severity: minor: needs the cart read to fail, which is rare; a reload after recovery shows the books again.
Impact: The shopper is told their books are gone and may add them again or leave.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: A cart holding one book; GET /api/cart made to answer 500 (a caused failure).
Steps:
1. Open the cart.

Expected: the product owner's answer (question 10, 4a): "When the cart or the wishlist did not load, the page says so and does not call it empty."
Actual: "Your cart is empty", "0 items", Browse Books; a passing toast "Failed to load cart".

Evidence: out/evidence/explore/run-repair-3.txt, out/evidence/review/probe1.txt, out/evidence/review/E-cart-load-500.png
Red test: tests/e2e/cart/cart-journeys.spec.ts. Command: npx playwright test tests/e2e/cart/cart-journeys.spec.ts -g "" --project=chromium --retries=0
Links: BUG-24 is the same symptom on the wishlist.
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
