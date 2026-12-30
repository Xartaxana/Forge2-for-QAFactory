# A book added while an order is being placed disappears, although the add reported success

Severity: major (a confirmed book silently vanishes (critical), one step down: the add must fall inside the moment the order is being processed)
Impact: The shopper is told the book is in the cart; it is neither bought nor left in the cart.
Expected, and its source: Product owner 5.3 : adds made at the same time are not silently lost. The book is ordered or stays in the cart.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
Verified user with one book in the cart, checkout open. A second tab open on the catalog.

## Steps
1. In the first tab press Place Order.
2. At once, in the second tab, press Add to Cart on another book (or on the ordered one).
3. After the order is confirmed, open the cart and the order.

By hand the moment is short: 1 of 4 browser tries of the independent check lost a book (it pressed 8 cards). By requests it comes out almost every time.

## Actual
The add answers 201, the book is in neither the order nor the cart. Copies of the ordered book are lost the same way (for example added 11, ordered or in the cart 10).

## Evidence
- `out/evidence/runs/item13-18.txt` (4 of 4 launches, 5 orders each, losses listed)
- `out/evidence/runs/item13-17.txt` (one order per launch: lost in 2 of 4)
- `.work/free/r-xxxxxxxx/checks/evidence/p5.txt` (browser, independent check)

## Red test
`tests/api/cart/cart_api.spec.ts`: `npx playwright test tests/api/cart/cart_api.spec.ts --project=chromium --workers=1 --retries=0 -g "while an order is being placed"`

## Cause
Read from the code: OrderService.createOrder (src/lib/services/orderService.ts) ends with CartService.clearCart(owner), which deletes every line of the owner, not only the lines and quantities that went into the order.

## Around it
An add made before Place Order goes into the order (that case is BUG-25: the charge is above the shown sum). Adds of the ordered book, one after another with no race between them, are lost too.

Duplicates: searched only among these drafts; the tracker is not reachable.
