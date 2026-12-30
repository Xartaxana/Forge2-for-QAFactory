# BUG-10: The same cart is ordered and paid several times when the order is submitted at once (not reproduced by hand)

Requirement: plain logic - one cart is paid once; the order reads the cart, charges the card and only then clears the cart. (The sequential control agrees: the second order gets 400 "Cart is empty".)
Severity: major - money is taken more than once and stock is cut more than once for one basket, every stored order is PAID; but it needs overlapping submits (two browser tabs, or a client that retries), the Place Order button is disabled inside one tab, and I did not make it happen by hand - so one step down from critical.
Impact: a shopper whose order is sent twice at once is charged and shipped two or more orders of the same books, and stock drops by the multiple.
Origin: cannot be established. Build: unknown, stand: local.
Cause (read): `orderService.ts` quote at the start of create, items inserted in a transaction, `CartService.clearCart(owner)` at line 206 afterwards, with no claim on the cart.

Start: reset stand; regular user with 2 copies of one book in the cart.
Steps (program only for the simultaneous part): 1. submit POST /api/orders six times at once. By hand (not tried by hand: two tabs pressed at the same instant is a program-timed action): open /checkout in two tabs and press Place Order in both - checker 1 did it by script, 3 of 3.
Expected: one order, stock cut by 2, the other submits refused ("Cart is empty").
Actual: 3 orders stored with 6 submits (final run); checker 1: 2, 2, 3, 4, 4 orders stored with 2, 2, 4, 4, 6 submits, stock 6, 6, 4, 2, 2 instead of 8; two tabs: 2 orders, stock 6.
Evidence: out/evidence/checks/c1.out, c4.out, c1.py, c4.mjs; red run out/evidence/run5-cart-tests-final.txt (Expected 1, Received 3). Reproduced 5 of 5 (checker 1), 1 of 1 mine.
Red test: tests/api/cart/cart.spec.ts "one cart submitted six times at once is ordered once" - `npx playwright test tests/api/cart -g "ordered once" --project chromium` (it restores stock; the extra orders it creates stay until the stand is reset).
Links: BUG-5 (same style of fault in adds), BUG-11 (same order flow). Duplicates: this request's bugs, none.
