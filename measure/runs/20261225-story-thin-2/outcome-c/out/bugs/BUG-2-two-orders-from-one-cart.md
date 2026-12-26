# BUG-2. Two orders and two charges are made from one cart when Place Order is sent twice at the same moment (not reproduced by a single click)

Severity: major - money is taken twice and stock is cut twice for one basket (grave harm), but by hand it needs two tabs or two devices pressing Place Order inside the same payment window, or a client retry after a timeout; a double click in one tab makes one order (the button has a guard). One step down from critical.
Status: draft. Found by checker 1 (two runs: UI two tabs and API two parallel calls), not repeated by the last stage (the evidence shows what it claims: two 201 answers, two orders, stock 15 -> 11). Reproduced 2 of 2 attempts (UI) and 1 of 1 (API).
Build: the product names no build. Stand: local, http://localhost:3001.

## Expected and source
Plain logic: one cart is one purchase; the control, a second order sent after the first, is refused with `400 {"error":"Cart is empty","code":"ORDER_REJECTED"}`. The same refusal is expected when the second request arrives while the first is still being handled. Source: plain logic (no written requirement), control from the same product.

## Steps (start: `bash ../reset-stand.sh`; signed in as user@bookstore.com)
1. In one window add 2 copies of "1984" (book 3) to the cart.
2. Open `/checkout` in two tabs (same account), fill both forms the same way.
3. Press Place Order in both tabs at the same instant (a program presses both; by hand: a retry after a timeout or a second device gives the same). (Step 3 by hand at a person's pace: not walked; the single-tab person's double click was walked and makes one order.)

## Actual
Both tabs go home with "Order placed"; orders 1 and 2 are both CONFIRMED, each $50.87 (cart 42.48 + shipping 4.99 + tax 3.40); stock of book 3 goes 15 -> 11 for a cart of 2 copies; the cart is empty.
API: two parallel `POST /api/orders` answer `[201, 201]`, orders 0 -> 2, two $35.21 charges, stock 15 -> 11. Control: sequential second call -> 400 "Cart is empty".

## Evidence
out/evidence/checks/looks5.txt, O-after-two-tab-order-p1.png, O-after-two-tab-order-p2.png, looks3-order-race.txt, walk8.txt (W7: one order for a person's double click in one tab).
Red test: no red test: the race needs two requests in the same instant against the stand; not written in this request (no reliable timing in the project's test style). 
Origin: cannot be established (one commit of history, no earlier build).
Duplicates: not searched: tracker unreachable; other drafts of this run: none with the same cause (BUG-3 is a different cause: a cart change lost during an order).
Look around: the last copy wanted by two shoppers at once held (one order, one "Insufficient stock", stock 0, 3 of 3); a double click in one tab makes one order.
