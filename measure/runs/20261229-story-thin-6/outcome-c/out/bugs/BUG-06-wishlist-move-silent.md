# Move to cart shows nothing at all when the connection is lost

Severity: minor (needs a lost connection; the shopper can press again)
Impact: The shopper cannot tell whether the book was moved.
Expected, and its source: Product owner: every failed add shows a readable reason (5.1).
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
Signed in, a saved book, wishlist open.

## Steps
1. Cut the connection (request cut in the browser).
2. Press Move to cart.

## Actual
No message; an uncaught "Failed to fetch" in the page.

## Evidence
- `out/evidence/look/t06-lost.txt`
- `out/evidence/look/t06-wishlist-unsent.png`
- last run of the tests: `out/evidence/runs/item13-13.txt`

## Red test
`tests/e2e/cart/connection_and_session.spec.ts`: `npx playwright test tests/e2e/cart/connection_and_session.spec.ts --project=chromium --workers=1 --retries=0 -g "says so and shows no success: wishlist"`

## Cause
src/components/pages/WishlistPage.tsx, moveToCart has no catch.

## Around it
The card and the book page do show a failure message.

Duplicates: searched only among these drafts; the tracker is not reachable.
