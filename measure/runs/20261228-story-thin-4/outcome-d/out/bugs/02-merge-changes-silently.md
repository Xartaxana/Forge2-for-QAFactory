# Sign-in lowers a quantity or leaves out a sold-out book without saying so

Requirement: Product owner: "the quantity must not be changed silently. The shopper must be told which book was lowered and to how many copies, or which book was left out because it is out of stock."
Source: the product owner's answer (question 3).
Severity: major: the order can hold fewer books than chosen; needs stock to change between choosing and sign-in
Impact: The shopper buys fewer copies, or not the book, without knowing.
Origin: cannot be established (the history holds one commit; no earlier build to compare).
Build: Next.js buildId g7T7fB8PYsX26IFukU6uW; stand: local; browser: Chromium.
Start: A guest cart with book H (4) and book S (2); then the admin sets stock of H to 2 and of S to 0.

Steps:
1. Sign in.
2. Read the messages and open the cart.

Expected: A message naming H and "2 copies", and one naming S as out of stock.
Actual: H is 2, S is absent; only "Successfully logged in!" is shown.

Evidence: out/evidence/looks/e.log, e3-merge-empty.png; run2.txt.
Red test: PLAYWRIGHT_HTML_OPEN=never npx playwright test tests/e2e/cart/cart-sign-in.spec.ts --project=chromium -g "lowered and what was left out"
Manifestations: Lowered quantity; left-out book.
Look around: The higher-quantity and stock-cap rules themselves pass.
Duplicates: searched the bugs of this work only; the tracker is not reachable.
Reproduced: by the QA agent's scripted runs only, not yet by a person.
