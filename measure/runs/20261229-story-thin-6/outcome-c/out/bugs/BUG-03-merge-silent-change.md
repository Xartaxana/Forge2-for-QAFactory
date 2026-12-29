# Sign-in changes the cart without telling the shopper

Severity: minor (low severity by the product owner)
Impact: The shopper orders fewer books than they think.
Expected, and its source: Product owner: "the shopper must learn that the cart was changed: a silent change is a bug of low severity".
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
A signed-out browser; a new account.

## Steps
1. As a guest add a book x3.
2. Admin sets its stock to 1 (or 0).
3. Sign in.

## Actual
The quantity is lowered to 1 (or the book removed); the only message is "Successfully logged in!".

## Evidence
- `out/evidence/look/t04-cap-cut.txt`
- last run of the tests: `out/evidence/runs/item13-12.txt`

## Red test
`tests/e2e/cart/merge_sign_in.spec.ts`: `npx playwright test tests/e2e/cart/merge_sign_in.spec.ts --project=chromium --workers=1 --retries=0 -g "tells the shopper"`

## Cause
The merge returns only the number of processed items and the login page shows nothing about it.

## Around it
Nothing further tried.

Duplicates: searched only among these drafts; the tracker is not reachable.
