# BUG-3. A book added to the cart, or a quantity raised, while an order is being placed is accepted and then silently deleted

Severity: minor - one item or quantity vanishes from the cart with no message and is neither ordered nor charged (the shopper is charged only for what was ordered); the window is tens of milliseconds (4 of 28 and 3 of 12 forced trials), reached only by a second tab or device acting at the moment of Place Order; the shopper can add the book again. Lowest harm of its kind, so the lowest step.
Status: draft. Found by checker 2 (conc1.py, 3 runs); not repeated by the last stage (the evidence shows the claimed rows). Not reproduced by hand: the overlap was made by a program sending both requests together with a 0-36 ms delay.
Build: the product names no build. Stand: local.

## Expected and source
Plain logic: an answer 201/200 means the change is kept: it either goes into the order or stays in the cart. Code read: `src/lib/services/orderService.ts` createOrder reads the cart (quote), charges, writes the order from that read, then `CartService.clearCart(owner)` deletes every line of the owner, not only the ordered ones. Control: an add after the order is finished stays in the cart.

## Steps (start: reset stand; user@bookstore.com with 1 copy of book 3 in the cart)
1. In tab A open checkout and fill it.
2. In tab B (or on a second device) open book 6 and keep the Add to Cart button ready.
3. Press Place Order in A and Add to Cart in B within a few milliseconds (a program: POST /api/orders and POST /api/cart {bookId 6} together, the add delayed 0-36 ms).
Not tried by hand at a person's pace.

## Actual
Add: in 4 of 28 trials the add answered 201 and book 6 is in neither the order (only book 3) nor the cart (empty). Quantity: PUT 1->3 answered 200 in 3 of 12 trials; the order holds 1 copy, the cart ends empty.

## Evidence
out/evidence/checks/conc1-add.txt (trials 2, 10), conc1-add-repeat.txt, conc1-upd.txt, conc1.py.
Red test: no red test: it needs two requests inside a window of tens of ms; not written. Origin: cannot be established. 
Duplicates: not searched: tracker unreachable; BUG-2 is another cause (two orders). Look around: last-copy race held; overlap not seen in a server log (no log access).
