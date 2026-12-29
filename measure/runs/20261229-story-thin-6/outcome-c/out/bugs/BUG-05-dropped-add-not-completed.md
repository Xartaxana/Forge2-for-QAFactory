# An add interrupted by a lost connection is never completed, and the screen does not match the cart

Severity: major (a main function lost whenever the connection drops during an add; the shopper can press again)
Impact: The book is not bought; or it is in the cart while the shopper is told it failed and adds it again.
Expected, and its source: Product owner: "If the connection drops while a product is being added, the system must complete the action... also after a reload or on the next visit."
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
Signed in; a catalog card, a book page or the wishlist open.

## Steps
1. Cut the connection as Add to Cart / Move to cart is pressed (request cut in the browser).
2. Restore it; wait, reload, or leave and come back.

## Actual
Manifestations:
- request not sent: the book never reaches the cart, at all three places, at once, after reload and on the next visit;
- answer lost after the server accepted it: the card and book page say "Failed to add book to cart" although it is in the cart, and the icon keeps the old number;
- at the wishlist that book also stays saved.

## Evidence
- `out/evidence/look/t06-lost.txt`
- `out/evidence/runs/item13-13.txt`
- last run of the tests: `out/evidence/runs/item13-13.txt`

## Red test
`tests/e2e/cart/connection_and_session.spec.ts`: `npx playwright test tests/e2e/cart/connection_and_session.spec.ts --project=chromium --workers=1 --retries=0 -g "dropped add completes|answer is lost"`

## Cause
None of the three add handlers retries or reconciles after a network error.

## Around it
Nothing further tried.

Duplicates: searched only among these drafts; the tracker is not reachable.
