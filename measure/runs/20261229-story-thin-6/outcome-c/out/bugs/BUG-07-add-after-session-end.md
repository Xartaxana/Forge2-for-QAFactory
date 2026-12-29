# After the session ends, adding reports success and puts the book into a guest cart

Severity: major (the shopper believes the book is in their account; signing out in another tab or an expired session are ordinary)
Impact: The book is missing from the account cart; on a shared computer it is left to the next person.
Expected, and its source: Product owner: the application must ask the user to sign in; no success answer with the book in a guest cart.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
Signed in, with a card, a book page or the wishlist open.

## Steps
1. Sign out in a second tab (or let the session expire).
2. In the first tab press Add to Cart / Move to cart.

## Actual
"Book added to cart" / "Moved to cart"; the book is in a new guest cart; no request to sign in. Changing a quantity on an open cart page says "Cart item not found".

## Evidence
- `out/evidence/look/t18-session.txt`
- `out/evidence/runs/item13-13.txt`
- last run of the tests: `out/evidence/runs/item13-13.txt`

## Red test
`tests/e2e/cart/connection_and_session.spec.ts`: `npx playwright test tests/e2e/cart/connection_and_session.spec.ts --project=chromium --workers=1 --retries=0 -g "after the session ended"`

## Cause
The cart API treats a request without a session as a guest (src/lib/session.ts, getCartOwner).

## Around it
Nothing further tried.

Duplicates: searched only among these drafts; the tracker is not reachable.
