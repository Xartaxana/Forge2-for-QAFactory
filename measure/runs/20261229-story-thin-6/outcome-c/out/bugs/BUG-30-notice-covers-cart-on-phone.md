# On a phone the "Book added to cart" notice covers the Cart link and its counter

Severity: minor (cosmetic and passing: the notice goes away after about 3 seconds or can be closed)
Impact: For about 3 seconds after each add the shopper on a phone cannot see the counter or open the cart.
Expected, and its source: Product owner (question 7, point 3): a notice must not hide the Cart link and its counter, on a phone screen too.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
Window 390 x 844, a guest, an in-stock book.

## Steps
1. Open the book page and press Add to Cart.
2. Look at the top bar while the notice is shown.

## Actual
The notice lies over the top bar, Cart button and counter included.

## Evidence
- `out/evidence/walk/bug28-phone-notice.png`
- `out/evidence/runs/item13-19.txt`

## Red test
`tests/e2e/cart/guest_cart.spec.ts`: `npx playwright test tests/e2e/cart/guest_cart.spec.ts --project=chromium --workers=1 --retries=0 -g "on a phone"`

## Cause
Not looked for in the code.

## Around it
At 1366 px the notice does not touch the Cart button (independent check).

Duplicates: searched only among these drafts; the tracker is not reachable.
