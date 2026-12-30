# Checkout charges more than it shows when the cart or a price changes while the page is open

Severity: major: money is charged at a sum never shown; it needs a second tab or device adding a book, or the admin changing a price, while checkout is open, which lowers it from critical.
Impact: The shopper pays for a book and a sum they did not see on the order page.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: A verified shopper with one book in the cart.
Steps:
1. Open checkout and read the Order Summary.
2. In a second tab add another book.
3. Back in the first tab enter the address and card and press Place Order.

Second way (a price change): 1. Open checkout and read the Order Summary. 2. As admin raise the price of the book in the cart. 3. Enter the address and card and press Place Order.

Expected: the product owner's answer (question 10, 1a): "The shopper must see the sum that will be charged: when the price or the cart changes after checkout has shown the total, a charge of a sum that was not on the screen, with no warning, is a bug."
Actual: The summary still shows $20.10; the order is placed for $35.21 with both books and "Order placed successfully", with no warning. A second walk: shown $35.21, charged $50.32. Price raised from $10 to $30 while checkout was open: the screen shows $15.79 at the press, the order is $37.39, and the only notice is "Order placed successfully! Order ID: 3".

Evidence: out/evidence/explore/run-repair-3.txt, out/evidence/review/probe3.txt, out/evidence/review/walk2.txt, out/evidence/review/O-checkout-before-order.png, out/evidence/review/O-checkout-after-order.png
Evidence of the price change: out/evidence/answers/probe.txt, out/evidence/answers/price-before-press.png, out/evidence/answers/price-after-press.png, out/evidence/answers/run-answers-1.txt
Manifestations: a book added from elsewhere (test row "a book is added"); a price raised (test row "the price is raised"; stays broken if only the books are compared).
Red test: tests/e2e/cart/cart-journeys.spec.ts. Command: npx playwright test tests/e2e/cart/cart-journeys.spec.ts -g "" --project=chromium --retries=0
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
