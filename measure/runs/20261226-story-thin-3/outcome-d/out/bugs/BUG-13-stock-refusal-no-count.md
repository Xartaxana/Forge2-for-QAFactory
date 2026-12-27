# BUG-13. Checkout refused for stock does not say how many are left

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: minor: the order is correctly refused; the shopper has to guess the quantity
Impact: The shopper cannot correct the cart without trial and error.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. Have 2 copies of a book in the cart. 2. Admin lowers its stock to 1 (or 0). 3. Open checkout; press Place Order.

## Expected
The message names the book and how many are left, and stays readable.
Source: the product owner's answer: "человек должен ясно видеть, какой книги не хватает и сколько осталось"

## Actual
"Insufficient stock for book: <title>" without a number, as a passing message; Order Summary stays a loading placeholder. orderService.ts:66-67; CheckoutPage.tsx:101-102.

## Reproduction
Repeated: looks, suite, hand walk. npx playwright test tests/e2e/cart/checkout-cart.spec.ts -g "checkout names the book and what is left" --project chromium --workers=1 --retries=0
Evidence: out/evidence/look/e2.log, out/evidence/look/e-stock-drop-place.png, out/evidence/run-final.txt, out/evidence/walk/chk79-place-1s.png, out/evidence/walk/chk79-place-6s.png
Red test: tests/e2e/cart/checkout-cart.spec.ts :: stock lowered to 1 under a cart of 2: no order, checkout names the book and what is left

## Manifestations
- stock lowered to 1
- stock lowered to 0
- Order Summary left as a placeholder

## Look around
No order is made and no money is taken (correct).
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
