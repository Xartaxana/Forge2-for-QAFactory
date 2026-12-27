# BUG-7. A guest who checks out from the cart page stays on the sign-in form after signing in

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: major: every guest who uses the main checkout button meets it; a workaround (opening /checkout by address) is not obvious
Impact: Guest buyers cannot proceed to checkout after signing in and may give up the purchase.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. As a guest add a book. 2. Open the cart, press Proceed to Checkout. 3. Sign in.

## Expected
The shopper lands on checkout with the items.
Source: docs/AUTH.md: "Checkout needs an account: guests are redirected to sign in and return to checkout."

## Actual
"Successfully logged in!", the header shows Logout, the sign-in form stays; no request for /checkout is sent (the router reuses the redirect it cached for the guest - inferred from the request log, not read in the router). Reload stays; typing /checkout works.

## Reproduction
Repeated: looks, suite, hand walk, probe. npx playwright test tests/e2e/cart/sign-in-cart.spec.ts -g "Proceed to Checkout on the cart page" --project chromium --workers=1 --retries=0
Evidence: out/evidence/look/f.log, out/evidence/look/f-redirect.png, out/evidence/run-final.txt, out/evidence/walk/w5.log, out/evidence/walk/chk44-cartbutton.png, out/evidence/reds/redirect.log, out/evidence/reds/redirect-stuck.png
Red test: tests/e2e/cart/sign-in-cart.spec.ts :: a guest sent to sign in by Proceed to Checkout on the cart page comes back to checkout with the items

## Manifestations
- Proceed to Checkout button

## Look around
Control: opening /checkout, /profile or /orders/1 by address returns correctly.
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
