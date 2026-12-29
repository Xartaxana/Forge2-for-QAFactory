# Cart page ignores 0 and turns 1.5 into 1 without a message

Severity: minor: unusual values; the result is visible on the line.
Impact: A shopper can lose four copies without noticing why.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: Cart line with 5 copies.
Steps:
1. Enter 0 (nothing happens).
2. Enter 1.5 (the line becomes 1).

Expected: product owner's answer (question 5, 1b) and requirement: a quantity outside the range is refused with a clear message and the line keeps the previous value.
Actual: No message; 1.5 changes 5 to 1.

Evidence: out/evidence/explore/run-all-2.txt, out/evidence/explore/ui-look4.txt
Red test: tests/e2e/cart/cart-page.spec.ts. Command: npx playwright test tests/e2e/cart/cart-page.spec.ts -g "refuses quantity" --project=chromium --retries=0
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
