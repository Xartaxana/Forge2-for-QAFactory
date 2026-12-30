# BUG-11: A book added while an order is being placed vanishes from both the order and the cart (not reproduced by hand)

Requirement: plain logic - an add answered "201 Created" must stay in the cart unless it was ordered.
Severity: low - needs an add and an order in the same instant (two tabs); the shopper loses a few copies they must add again; no money is taken for them.
Impact: a shopper who adds a book in one tab while pressing Place Order in another finds it missing afterwards.
Origin: cannot be established. Build: unknown, stand: local.
Cause (read): `orderService.ts` line 206 `CartService.clearCart(owner)` empties the owner's whole cart, not only the ordered lines (`cartService.ts` clearCart = deleteMany for the owner).

Start: reset stand; user with book A in the cart.
Steps (program only): at once, POST /api/orders and POST /api/cart {bookId: B, quantity: 3} on one account.
Expected: B is in the cart afterwards or in the order. Actual: in 5 of 12 trials the add answered 201 and B was in neither (stock of B unchanged).
Evidence: out/evidence/checks/c3.out, c3.py. Reproduced 5 of 12 by checker 1 only. Not tried by hand: needs two windows at one instant.
Red test: no red test: the outcome depends on request timing (5 of 12), so a test would be unstable.
Links: BUG-10. Duplicates: none.
