# Books added during checkout are ordered and charged although the summary did not show them

Requirement: Product owner: "only the ordered books leave the cart. A book that was not part of the order must stay in it."
Source: the product owner's answer (question 3).
Severity: critical: money is charged for books and at a total the buyer never saw; needs a second tab or device during checkout
Impact: The buyer pays more (31.99 instead of 26.59 shown) and receives books they did not confirm.
Origin: cannot be established (the history holds one commit; no earlier build to compare).
Build: Next.js buildId g7T7fB8PYsX26IFukU6uW; stand: local; browser: Chromium.
Start: A confirmed account with 2 copies of book K (10.00) in the cart.

Steps:
1. Open checkout and fill the form; the summary shows 26.59.
2. In a second tab add book O (5.00).
3. Press Place Order in the first tab.

Expected: Order of K x2 for 26.59; O stays in the cart.
Actual: Order holds K x2 and O x1, total 31.99; the cart is empty.

Evidence: out/evidence/looks/f.log, f1-checkout-before-pay.png, f1-order-detail.png; run5.txt.
Red test: PLAYWRIGHT_HTML_OPEN=never npx playwright test tests/e2e/cart/cart-network-checkout.spec.ts --project=chromium -g "added after the quote"
Manifestations: Another book; an extra copy of an ordered book.
Look around: Declined payment and stock gone keep the cart and make no order.
Duplicates: searched the bugs of this work only; the tracker is not reachable.
Reproduced: by the QA agent's scripted runs only, not yet by a person.
