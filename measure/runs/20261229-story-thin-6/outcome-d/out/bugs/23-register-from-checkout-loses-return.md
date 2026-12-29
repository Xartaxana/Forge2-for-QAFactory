# A new customer sent from checkout to sign in is not brought back after registering

- Severity: minor: the cart is kept and checkout can be opened again.
- Impact: an extra step for a new buyer in the middle of buying.
- Requirement: AUTH.md: guests are redirected to sign in and return to checkout.
- Expectation from: written requirement
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: compared with this work's drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
Guest with a book in the cart.

## Steps
1. Open /checkout (or Cart > Proceed to Checkout)
2. Follow Register on the sign-in form and register
3. Sign in on the form shown

## Expected
Checkout opens.

## Actual
The home page opens.

## Breaks at
the Register link: the return address is dropped there.

## Cause (from reading the code)
The register route goes to 'login' without the callbackUrl (src/app/register/page.tsx).

## Looked around
Control: an existing account returns to checkout.

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/signin_merge.spec.ts --project=chromium --retries=0 -g "returns to checkout"`

## Evidence
- out/evidence/run-fix-1.txt
- out/evidence/walk-14-register-from-checkout-address.png
- out/evidence/walk-14-register-from-checkout-button.png
