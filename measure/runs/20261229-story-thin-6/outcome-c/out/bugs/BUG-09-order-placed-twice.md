# Two simultaneous order requests for one cart create two orders and two charges (by requests, or two checkout tabs pressed at the same instant)

Severity: major (money charged twice (critical), one step down: the Place Order button blocks a double click)
Impact: The shopper pays twice and gets two parcels; stock falls twice.
Expected, and its source: Plain logic (assumption): one cart is ordered and charged once.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
Verified user, a book with stock 10, 1 copy in the cart.

## Steps
1. Send two POST /api/orders at the same time (by program; two checkout tabs pressed together by a script did the same). A double click on Place Order made one order.
2. Read GET /api/orders and the stock.

## Actual
Two 201 answers, two orders, stock 8.

Two checkout tabs, walked by script: Place Order 1500 ms and 300 ms apart gave one order (201, 400), pressed together gave two orders, 2 of 2 (`out/evidence/walk/walk-repair.txt`).

## Evidence
- `out/evidence/look/t15-two-orders.txt`
- `out/evidence/runs/item13-11.txt`
- last run of the tests: `out/evidence/runs/item13-11.txt`

## Red test
`tests/api/cart/cart_api.spec.ts`: `npx playwright test tests/api/cart/cart_api.spec.ts --project=chromium --workers=1 --retries=0 -g "placed twice"`

## Cause
orderService.createOrder reads the cart before the transaction and the transaction does not check the cart is still there.

## Around it
Two tabs pressed 0.3 s or more apart made one order.

Duplicates: searched only among these drafts; the tracker is not reachable.
