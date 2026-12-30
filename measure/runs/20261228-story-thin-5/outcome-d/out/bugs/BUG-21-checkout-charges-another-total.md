# BUG-21: Checkout charges a total it never showed when the cart or a price changed while the page was open

- Severity: major: money is taken that the shopper never agreed to; one step below critical because the cart or the price has to change while checkout is open.
- Impact: the shopper pays more than the page showed, for books the page does not list (see BUG-18).
- Expected, and where it comes from: product owner's answer: "The shopper must see the sum that will be charged: when the price or the cart changes after checkout has shown the total, a charge of a sum that was not on the screen, with no warning, is a bug."
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
Signed in, one $10.00 book in the cart, checkout page open (Total $15.79).

## Steps
1. In another tab add 3 copies of a $20.00 book (or, as admin, raise the first book's price to $99).
2. Back on the first tab fill address and card and press Place Order.

## Expected
No order for another amount than shown: the page shows the new total (or refuses) before charging.

## Actual
"Order placed successfully!" and an order of $75.60 with both books ($106.92 after the price raise). Control without a change: shown and charged $15.79.

## Evidence
- `out/evidence/part2/r1.txt`
- `out/evidence/part2/r1-other-tab-add-before-pay.png`
- `out/evidence/part2/r1-price-raise-before-pay.png`
- `out/evidence/runs/run7.txt`

## Red tests
- `npx playwright test tests/e2e/cart/cart-checkout.spec.ts --project=chromium --retries=0 -g "the order charges the total the page showed"`

## Looked around
Added book in another tab; raised price; no change (correct). A lowered price was not tried.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
