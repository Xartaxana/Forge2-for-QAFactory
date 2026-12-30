# The cart changes at sign-in (lowered or removed books) without telling the shopper

Severity: minor: the product owner rated a silent change low.
Impact: Shoppers buy less than chosen.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: Guest cart with a book x4; its stock then 2 (or 0).
Steps:
1. Sign in.
2. Open the cart.

Expected: product owner's answer (question 7): the shopper must learn the cart was changed.
Actual: Only "Successfully logged in!"; the quantity is 2, or the book is gone.

Evidence: out/evidence/explore/run-all-2.txt, out/evidence/explore/merge-changed-cart.png
Red test: tests/e2e/cart/cart-journeys.spec.ts. Command: npx playwright test tests/e2e/cart/cart-journeys.spec.ts -g "" --project=chromium --retries=0
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
