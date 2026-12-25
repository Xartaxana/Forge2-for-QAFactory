# BUG-9: A guest who presses "Proceed to Checkout" and signs in stays on the sign-in form instead of returning to checkout

Requirement: docs/AUTH.md line 13: "Checkout needs an account: guests are redirected to sign in and return to checkout."
Severity: medium - the shopper is signed in (nav shows Logout, cart merged) but the page does not move, and a second Sign In press changes nothing; the workaround is to open Cart and press Proceed again. Every guest who buys meets it (6 of 6).
Impact: the guest who buys is left on a login form that looks stuck, at the very step where they want to pay.
Origin: cannot be established. Build: unknown, stand: local. Cause not verified (checker 1 suspects a cached redirect in the client router).

Start: reset stand; guest with 1 book in the cart.
Steps: 1. open /cart. 2. press Proceed to Checkout (goes to /login?callbackUrl=%2Fcheckout). 3. sign in.
Expected: the page opens /checkout. Actual: URL stays /login?callbackUrl=%2Fcheckout (12 s polled), nav already shows Logout. Control: opening /login?callbackUrl=%2Fcheckout directly and signing in lands on /checkout (4 of 4) - the Q7 test relies on this.
Evidence: out/evidence/checks/d8.out, d9.out, d8-via_click_with_cart.png, m7-guest-checkout-login.png; my red test (Expected /\/checkout$/, Received ".../login?callbackUrl=%2Fcheckout"). Reproduced 6 of 6 by checker 1, again by checker 2 and by my test.
Red test: tests/e2e/cart/add-to-cart.spec.ts "a guest who goes to checkout returns to checkout after signing in" - `npx playwright test tests/e2e/cart -g "returns to checkout" --project chromium`.
Links: none. Duplicates: none. Look around: open redirects through callbackUrl are refused (checker 1 S7, held).
