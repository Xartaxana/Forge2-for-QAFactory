# The order is charged a sum that was never on the screen

- Severity: major: money is charged that was never shown (grave); it needs the price or the cart to change while checkout is open, so one step down from critical.
- Impact: the shopper pays a sum they never agreed to.
- Requirement: Owner: "when the price changes after checkout has shown the total, a charge of a sum that was not on the screen, with no warning, is a bug."
- Expectation from: owner answer (question 3, 5): no unseen sum without a warning
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: searched this work's 19 drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
A confirmed account; a book priced 20.00 in the cart.

## Steps
1. Signed-in account with a book priced 20.00 in the cart; open /checkout (total 26.59)
2. As admin change the price to 25.00 (or to 12.00)
3. Press Place Order

## Expected
The shopper sees the new total before any charge.

## Actual
Charged 31.99 (lowered case 17.95) with "Order placed successfully"; the screen showed 26.59.

## Breaks at
step 2: with no change the charge equals the shown total.

## Cause (from reading the code)
Code reading (orderService.createOrder): totals are recomputed from the current cart and prices and never compared with what was shown.

## Looked around
Same cause, ordinary use: 4 more copies added in another tab while checkout is open: shown 15.79, charged 54.00.

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/cart_page.spec.ts --project=chromium --retries=0 -g "price changed after checkout"` (tests/e2e/cart/cart_page.spec.ts "a price changed after checkout showed the total is not charged unseen" (raised, lowered))

## Evidence
- out/evidence/run-full.txt
- out/evidence/p3-checkout-changed.txt
- out/evidence/p1-price-before.png
- out/evidence/p3-changed-after.png
