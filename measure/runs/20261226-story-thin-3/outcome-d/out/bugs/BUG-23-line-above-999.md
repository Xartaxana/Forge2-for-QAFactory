# BUG-23. Repeated adds take one cart line above 999 copies

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work (the book page add: line 1000; out/evidence/replay-check.txt, out/evidence/walk/replay/chk100-cart.png). Stand: the same one local stand throughout.

Severity: minor: needs more than 999 copies of one book in stock
Impact: A line the product cannot save again is created and can be ordered.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. Use a book with stock 2000. 2. Put 999 in the cart. 3. Add 1 more from the book page.

## Expected
Refused with a clear message; the line stays 999.
Source: the product owner's answer: "не больше 999 на строку. Количество вне этого отклоняется с понятным сообщением"

## Actual
201 "Book added to cart", line 1000. cartRules.ts fitsInStock checks only stock; the 999 limit is per request (schemas.ts).

## Reproduction
Repeated: 5 of 5, hand walk. npx playwright test tests/api/cart/cart-add.spec.ts -g "no more than 999" --project chromium --workers=1 --retries=0
Evidence: out/evidence/walk/chk100-after.png, out/evidence/walk/chk100-cart.png, out/evidence/run-t12.txt, out/evidence/run-t12-rep.txt
Red test: tests/api/cart/cart-add.spec.ts :: a line holds no more than 999 copies over several adds

## Manifestations
- API add of 1 to a line of 999
- book page add

## Look around
PUT refuses 1000.
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
