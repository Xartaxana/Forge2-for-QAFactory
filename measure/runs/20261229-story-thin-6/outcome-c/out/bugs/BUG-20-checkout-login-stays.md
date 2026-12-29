# A guest sent from checkout to sign-in stays on the login page after signing in

Severity: minor (easy workaround (open the cart again), but it sits in the purchase path of every guest)
Impact: The guest thinks sign-in failed and may give up the purchase.
Expected, and its source: AUTH.md: guests are redirected to sign in and return to checkout.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
Guest with a book in the cart.

## Steps
1. Cart, Proceed to Checkout.
2. Sign in.

## Actual
The navigation shows Profile and Logout; the page stays on /login?callbackUrl=%2Fcheckout with the form.

## Evidence
- `out/evidence/look/t14-redirect.txt`
- `out/evidence/look/t14-after-signin-0.png`
- last run of the tests: `out/evidence/runs/item13-12.txt`

## Red test
`tests/e2e/cart/checkout_and_account.spec.ts`: `npx playwright test tests/e2e/cart/checkout_and_account.spec.ts --project=chromium --workers=1 --retries=0 -g "guest signs in at checkout"`

## Cause
Not established: src/app/login/page.tsx does call router.push(callbackUrl).

## Around it
Nothing further tried.

Duplicates: searched only among these drafts; the tracker is not reachable.
