# After sign-in an out-of-stock book stays in the account cart

Severity: minor (needs a book that sold out while being in both carts; checkout still refuses it)
Impact: The shopper reaches checkout with a line that cannot be ordered.
Expected, and its source: AUTH.md: quantities are "capped at stock" and a book out of stock is dropped; product owner: a book out of stock does not stay.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
Account cart holds N x1; a signed-out browser.

## Steps
1. As a guest add N x1.
2. Admin sets N stock to 0.
3. Sign in, open the cart.

## Actual
N is still in the cart with quantity 1.

## Evidence
- `out/evidence/look/t04-cap-cut.txt`
- `out/evidence/look/t04-cap.png`
- last run of the tests: `out/evidence/runs/item13-12.txt`

## Red test
`tests/e2e/cart/merge_sign_in.spec.ts`: `npx playwright test tests/e2e/cart/merge_sign_in.spec.ts --project=chromium --workers=1 --retries=0 -g "caps books held by both carts"`

## Cause
mergeGuestCart updates the account line only when the wanted quantity is above 0; at stock 0 the old line is left.

## Around it
Lines of books with stock left are capped correctly.

Duplicates: searched only among these drafts; the tracker is not reachable.
