# Cart page reloads on every change, so a two-digit quantity cannot be typed

Severity: major: typing is the ordinary way to change a quantity; arrows or retyping are the only way round.
Impact: The shopper ends up with 1 copy instead of 12.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: Cart with a book x3, stock 20.
Steps:
1. Select the quantity and type 1 then 2.

Expected: Requirement (openapi/README): the owner can change a line quantity within stock.
Actual: The page reloads after "1": the line is saved as 1 and focus is lost; 12 is never entered.

Evidence: out/evidence/explore/run-all-2.txt, out/evidence/explore/ui-look3.txt
Red test: tests/e2e/cart/cart-page.spec.ts. Command: npx playwright test tests/e2e/cart/cart-page.spec.ts -g "two-digit" --project=chromium --retries=0
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
