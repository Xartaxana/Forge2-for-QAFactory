# BUG-2. Place Order charges the cart as it is now, not the total shown on screen

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work (the price rise only: $36.31 on screen, $86.40 charged; out/evidence/replay-check.txt, out/evidence/walk/replay/chk101-after.png). Stand: the same one local stand throughout.

Severity: major: money: the shopper pays an amount never shown; needs a price or cart change while checkout is open
Impact: The customer is charged more (or for other books) than they agreed to.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. Open checkout with a book in the cart; note the total. 2. Admin raises the price (or another tab adds or an admin deletes a book). 3. Press Place Order.

## Expected
The new total is shown, or a warning, before any charge.
Source: the product owner's answer: "списание суммы, которой не было на экране, без предупреждения — баг"; and, for the deleted book, the product owner's answer: the shopper must learn that the line was removed

## Actual
Screen showed $36.31, charged $86.40, only "Order placed successfully!". CheckoutPage.tsx:155-160 sends no shown total; orderService.ts:101 prices the cart again.

## Reproduction
Repeated: suite, hand walk. npx playwright test tests/e2e/cart/checkout-cart.spec.ts -g "not charged an unseen total|rest is not ordered" --project chromium --workers=1 --retries=0
Evidence: out/evidence/run-final.txt, out/evidence/walk/chk101-before.png, out/evidence/walk/chk101-after.png, out/evidence/walk/chk82-placed.png
Red test: tests/e2e/cart/checkout-cart.spec.ts :: when the price rises after the total was shown, the shopper is not charged an unseen total

## Manifestations
- price raised
- another tab adds a book
- a book deleted while checkout is open: the rest is ordered before the shopper is told

## Look around
A price change before checkout is opened reaches cart, checkout and order correctly.
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
Related: BUG-12
