# A cart line can exceed 999 copies by repeated adds

Severity: minor: needs stock above 999 and nearly a thousand copies.
Impact: The shop accepts an order line above its own limit.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: A book with stock 2000.
Steps:
1. Add 999 copies.
2. Add 1 more.

Expected: product owner's answer (question 5, 1b): a cart line holds at most 999; a passing add is refused and the line does not change.
Actual: 201; the line holds 1000.

Evidence: out/evidence/explore/run-all-2.txt, out/evidence/explore/api-look.txt
Red test: tests/api/cart/cart-api.spec.ts (-g "holds 999": 999+1 and 500+500). Command: npx playwright test tests/api/cart/cart-api.spec.ts -g "holds 999" --project=chromium --retries=0
Manifestations: also from the product page, a catalog card and wishlist Move to cart onto a line of 999 (tests/e2e/cart/add-to-cart.spec.ts, -g "holding 999", three rows red; out/evidence/explore/run-repair-3.txt).
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
