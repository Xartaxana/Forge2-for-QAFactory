# If the cart merge request fails at sign-in, the guest books are gone and the login reports success

Severity: major (data lost silently; needs the merge request to fail, so one step below critical)
Impact: The shopper loses the cart they built and is not told.
Expected, and its source: README: the guest cart follows you into your account at sign-in; product owner: every failure is shown, and an interrupted add is completed.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
A signed-out browser; a new account.

## Steps
1. As a guest add a book x2.
2. Make POST /api/cart/merge fail (cut in the browser: a failure caused on purpose).
3. Sign in.
4. Restore the connection and open the cart.

## Actual
"Successfully logged in!"; the cart is empty, also after the connection is back.

## Evidence
- `out/evidence/look/t04-cap-cut.txt`
- `out/evidence/look/t04-cut-after.png`
- last run of the tests: `out/evidence/runs/item13-12.txt`

## Red test
`tests/e2e/cart/merge_sign_in.spec.ts`: `npx playwright test tests/e2e/cart/merge_sign_in.spec.ts --project=chromium --workers=1 --retries=0 -g "failed cart merge"`

## Cause
src/components/pages/LoginPage.tsx ignores a failed merge request and nothing retries it.

## Around it
Nothing further tried.

Duplicates: searched only among these drafts; the tracker is not reachable.
