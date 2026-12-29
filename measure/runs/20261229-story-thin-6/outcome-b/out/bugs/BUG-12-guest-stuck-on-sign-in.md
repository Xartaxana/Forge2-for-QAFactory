# BUG-12: Guest who signs in from "Proceed to Checkout" stays on the sign-in page

Severity: major: every guest who takes the normal way to checkout is stopped; reloading the cart page gets through, but nothing tells the shopper to do that
Expected, source: plain logic: the address says callbackUrl=/checkout (docs/AUTH.md uses callbackUrl for return after sign-in), so sign-in should land on checkout.
Impact: the shopper sees an empty sign-in form after a successful sign-in and can give up the purchase.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local (http://localhost:3001), seeded data, Chromium, 2026-12-29.
Origin: cannot be established (one commit of history, no earlier build). Duplicates: searched this run's bug files by area and symptom, none with the same cause; tracker not searched (unreachable).

Start: signed out, any book in stock.

Steps:
1. Press Add to Cart on a book, open the cart.
2. Press Proceed to Checkout.
3. Sign in with a valid account.
4. Open the cart, press Proceed to Checkout again.

Expected: checkout opens after step 3.
Fact: "Successfully logged in!", header shows Logout, the page stays on /login?callbackUrl=%2Fcheckout with an empty form; step 4 shows the sign-in page again. After a full reload of /cart, Proceed reaches /checkout; typing /checkout or signing in with the header Login button also works. Registering from this page lands on Home and leaves the same stuck state.
Breaks at: step 2: reaching sign-in through Proceed to Checkout; through the header Login button it works.
Evidence: out/evidence/login-return.txt, login-return-via-proceed-button.png, m06-cart.png to m10-proceed-again.png, m19-after-register.png, m20-after-login-new.png, final-looks.txt
Red test: tests/e2e/cart/add-to-cart.spec.ts "a guest sent to sign in from the cart lands on checkout"
Look around: header Login and a direct load of /checkout work. Cause not proven; likely the app reuses the earlier guest redirect.
