# BUG-10. Book page: erasing the quantity and typing 3 gives 31

Severity: minor - the shopper gets a stock refusal or an unwanted larger quantity if they do not look; one retry fixes it; hit by anyone who erases the digit instead of selecting it.
Status: draft. Found by checker 1; not repeated by the last stage (the evidence shows the values). Reproduced as keyed by a program, 1 run.
Build: the product names no build. Stand: local.

## Expected and source
Plain logic: the typed digit is the value (the select-all-then-type route gives it); a clamp to 1 on an empty field should not leave a stray 1 in front. Product owner, question 10: "A quantity field must let the person clear it and type another number: typing 3 in place of 1 must give 3" (how the field does it is not prescribed). Confirmed as a bug by the owner (answer:r-xxxxxxxx/1).

## Steps (start: reset stand; guest)
1. Open book 3 "1984", click the quantity field showing 1.
2. Press Backspace, then 3.

## Actual
After Backspace the field shows 1; after 3 it shows 31. Controls: filling "12" gives 12; select-all then keys 1, 2 gives 12.

## Evidence
out/evidence/checks/looks1.txt (L).
Red test: no red test written (the cart-page twin is in tests/e2e/cart/add-to-cart.spec.ts for BUG-7). Origin: cannot be established. Duplicates: not searched: tracker unreachable; related to BUG-7/BUG-8 but other code (BookDetailPage).
