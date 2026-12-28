# Cart page shows nothing when stock falls below the quantity in the cart

Requirement: Product owner: the cart page should "say at that book that there is not enough stock and how many copies are available"; with no copies, "the book is out of stock".
Source: the product owner's answer (question 3).
Severity: major: the shopper learns only at payment, and is not told how many are left
Impact: Buyers fill in address and card for an order that is refused.
Origin: cannot be established (the history holds one commit; no earlier build to compare).
Build: Next.js buildId g7T7fB8PYsX26IFukU6uW; stand: local; browser: Chromium.
Start: A cart with 3 copies of a book; the admin lowers stock to 1, then 0.

Steps:
1. Open the cart after each change.

Expected: The line keeps 3 and says 1 copy is available; then says out of stock.
Actual: Ordinary line, subtotal and Proceed to Checkout; no words about stock.

Evidence: out/evidence/looks/b4-stock1.png, b4-stock0.png, b.log; run2.txt.
Red test: PLAYWRIGHT_HTML_OPEN=never npx playwright test tests/e2e/cart/cart-page.spec.ts --project=chromium -g "short stock"
Manifestations: Stock below quantity; stock 0 (also at 360 px); a sold-out book kept in the account cart at sign-in, which the owner accepts only if the page says it is out of stock (question 5, point 2): it does not (out/evidence/answers/p.log, k1-cart.png).
Look around: Checkout does refuse the short book; a deleted book leaves the cart cleanly.
Duplicates: searched the bugs of this work only; the tracker is not reachable.
Reproduced: by the QA agent's scripted runs only, not yet by a person.
