# Books added as a guest vanish at sign-in when the account cart already holds something

Severity: critical (chosen books are silently lost; an everyday path for any returning customer)
Impact: A returning customer loses every book chosen before signing in and is told "Successfully logged in!".
Expected, and its source: README: "Guest cart that follows you into your account at sign-in" (written requirement).
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
A user whose account cart holds book C; a signed-out browser.

## Steps
1. As a guest, add book A (2 copies).
2. Sign in on the login page.
3. Open the cart.

## Actual
Only C is there. A is gone.

## Evidence
- `out/evidence/look/t04-merge.txt`
- `out/evidence/look/t04-merged-nonempty.png`
- last run of the tests: `out/evidence/runs/item13-12.txt`

## Red test
`tests/e2e/cart/merge_sign_in.spec.ts`: `npx playwright test tests/e2e/cart/merge_sign_in.spec.ts --project=chromium --workers=1 --retries=0 -g "keeps a guest-only book"`

## Cause
src/lib/services/cartService.ts, mergeGuestCart: a guest line that the account lacks is kept only when `!accountHasCart`, otherwise deleted.

## Around it
With an empty account cart the guest books are kept.

Duplicates: searched only among these drafts; the tracker is not reachable.
