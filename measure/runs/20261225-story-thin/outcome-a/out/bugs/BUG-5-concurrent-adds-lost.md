# BUG-5: Two simultaneous "add" requests for the same book both answer 201 but only one is counted (not reproduced by hand)

Requirement: plain logic - every add answered "201 Created" must be in the cart; openapi: "Quantity is added to what is already in the cart."
Severity: low - needs two requests in the same instant; checker 2 double-clicked a card with a person's pause (75 ms) on 7 guests: 7 of 7 gave two copies, no loss. The loss showed only with program-made parallel requests or a pauseless tool double click; the cart stays within stock; the person ends with one copy fewer than told.
Impact: a client that sends two adds at once (a script, or a pauseless double click) is told 2 added and holds 1.
Origin: cannot be established. Build: unknown, stand: local.
Cause (read): `cartService.addToCart` reads `existing.quantity` then writes `inCart + quantity` (no atomic increment). First create of a row is protected (409 unique constraint; p5.out); on a card, that 409 shows as an error toast "Already exists" with one copy added (checker 1, pauseless double click: 10 of 10 first-time guests).

Start: guest session holding Dune (book 13, stock 14) x1.
Steps (program only): send 2 POST /api/cart {bookId:13, quantity:1} at once. Expected quantity 3. Actual: both 201, quantity 2 (5 of 5). 6 parallel adds of 3 on stock 8: all 201, quantity 7.
Not tried by hand with a human pause on the wishlist "Move to cart" button; a triple pauseless click adds 2 of 3.
Evidence: out/evidence/probes/p7_race3.py, p7.out, p6.out; out/evidence/checks/d2-multiclick.out, d3.out, m6-dblclick-fresh.png, m6-dblclick-existing.png, d13.out. Reproduced 5 of 5 by me; repeated by checker 1 and 2.
Red test: tests/api/cart/cart.spec.ts "simultaneous adds of one copy are all counted" - `npx playwright test tests/api/cart -g "simultaneous adds" --project chromium`.
Links: BUG-10 (orders, other code). Duplicates: this request's bugs, none.
