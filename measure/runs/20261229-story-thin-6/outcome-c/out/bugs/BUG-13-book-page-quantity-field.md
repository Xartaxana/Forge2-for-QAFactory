# The quantity field on the book page rewrites what is typed and adds the wrong number of copies

Severity: major (clearing the field and typing a number is ordinary; a wrong quantity is added with a success message)
Impact: The shopper gets 13 copies instead of 3.
Expected, and its source: Ticket XPANBFLFA-44: with quantity 3 selected the cart shows quantity 3; openapi: integer 1..999.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
An in-stock book page (stock 15).

## Steps
1. Delete the content of the quantity field (it jumps back to 1).
2. Type 3.
3. Press Add to Cart.

## Actual
13 copies added. Same cause: typing -2 adds 12, 1.5 adds 15, 0 adds 1.

## Evidence
- `out/evidence/look/t01-qtyfield.txt`
- `out/evidence/look/t01-qty--2.png`
- last run of the tests: `out/evidence/runs/item13-11.txt`

## Red test
`tests/e2e/cart/cart_quantity.spec.ts`: `npx playwright test tests/e2e/cart/cart_quantity.spec.ts --project=chromium --workers=1 --retries=0 -g "typed on the book page"`

## Cause
BookDetailPage.tsx onChange: Math.max(1, parseInt(value) || 1) on every keystroke.

## Around it
20 over stock 15 is refused with a message.

Duplicates: searched only among these drafts; the tracker is not reachable.
