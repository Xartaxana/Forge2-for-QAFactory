# A second cart tab keeps a removed line after the refused Remove or quantity change

Severity: minor: the product owner's severity (question 9: low).
Impact: The shopper sees a line and a total that are not their cart and cannot act on it until they reload.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: Cart with two books, open in two tabs.
Steps:
1. In tab 1 remove a line.
2. In tab 2 press Remove on that line, or change its quantity.

Expected: product owner's answer (question 9): after the refused action the page shows the cart as it is now.
Actual: "Failed to remove item" / "Cart item not found"; the dead line and the old total stay until reload.

Evidence: out/evidence/explore/run-repair-3.txt, out/evidence/review/probe2.txt, out/evidence/review/T-stale-line.png
Red test: tests/e2e/cart/cart-journeys.spec.ts. Command: npx playwright test tests/e2e/cart/cart-journeys.spec.ts -g "" --project=chromium --retries=0
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
