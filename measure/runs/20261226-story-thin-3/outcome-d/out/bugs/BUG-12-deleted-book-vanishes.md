# BUG-12. A book the admin deleted vanishes from the cart without a word

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: minor: needs an admin to delete a book that sits in a cart
Impact: The shopper may order the rest without noticing a book is missing.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. Have two books in the cart. 2. Admin deletes one. 3. Open the cart.

## Expected
The shopper is told the line was removed.
Source: the product owner's answer: "покупатель должен узнать, что позиция убрана из корзины"

## Actual
The line and the header count just disappear. prisma schema: CartItem is deleted by cascade and nothing records it.

## Reproduction
Repeated: suite, hand walk. npx playwright test tests/e2e/cart/checkout-cart.spec.ts -g "told as removed on the cart page" --project chromium --workers=1 --retries=0
Evidence: out/evidence/run-final.txt, out/evidence/walk/chk82-cart.png
Red test: tests/e2e/cart/checkout-cart.spec.ts :: a book the admin deleted is told as removed on the cart page

## Manifestations
- cart page opened after the deletion

## Look around
With checkout already open the rest is ordered at once: that is BUG-2.
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
Related: BUG-2
