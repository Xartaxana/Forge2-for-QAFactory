# Books added as a guest vanish at sign-in when the account cart already has books

Severity: critical: chosen books are lost on an everyday sign-in, with no message.
Impact: Returning shoppers lose the books they just chose.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: An account whose cart holds A x1, B x3, D x1; signed out; books C and D in stock.
Steps:
1. As guest add B x1, C x2, D x3.
2. Sign in from the navigation.
3. Open the cart.

Expected: Written requirement (README, AUTH.md, openapi): books only in the guest cart move into the account cart, also when it has other books.
Actual: C is gone; the cart is A x1, B x3, D x3 and the counter shows 7 instead of 9.

Evidence: out/evidence/explore/run-all-2.txt, out/evidence/explore/ui-look2.txt, out/evidence/explore/signin-nav.png
Red test: tests/e2e/cart/cart-merge.spec.ts. Command: npx playwright test tests/e2e/cart/cart-merge.spec.ts -g "" --project=chromium --retries=0
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
