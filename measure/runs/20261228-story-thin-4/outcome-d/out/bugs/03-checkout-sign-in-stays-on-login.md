# Signing in from 'Proceed to Checkout' leaves the shopper on the sign-in page

Requirement: "guests are redirected to sign in and return to checkout" (docs/AUTH.md)
Source: written requirement (the application's docs/AUTH.md).
Severity: major: the common guest path to buying is blocked; Proceed to Checkout keeps returning the signed-in shopper to the sign-in form, and the only way out (a full page load of the cart or checkout address) is one a shopper has no reason to know
Impact: A guest who signs in to buy cannot get to checkout with the buttons of the page: the header shows them signed in, the page asks them to sign in, and Cart then Proceed to Checkout brings the same form again. The sale is lost unless the shopper loads the page anew.
Origin: cannot be established (the history holds one commit; no earlier build to compare).
Build: Next.js buildId g7T7fB8PYsX26IFukU6uW; stand: local; browser: Chromium.
Start: A guest cart with two books.

Steps:
1. Open the cart and press Proceed to Checkout.
2. Sign in on the page that opens.

Expected: The checkout page.
Actual: The address stays /login?callbackUrl=%2Fcheckout with the sign-in form, while the header shows Logout and the badge shows the cart. Pressing Cart and Proceed to Checkout again lands on the same form (3 of 3). Reloading that page keeps the form. After the cart is opened by its address, Proceed to Checkout opens checkout.

Evidence: run9.txt; out/evidence/looks/g.log, g4-proceed-again.png, c.log.
Red test: PLAYWRIGHT_HTML_OPEN=never npx playwright test tests/e2e/cart/cart-sign-in.spec.ts --project=chromium -g "via proceed to checkout"
Manifestations: The Proceed to Checkout redirect; also after registering from that sign-in page: Cart, then Proceed to Checkout brings the sign-in form again (out/evidence/answers/r.log, r3-proceed-again.png).
Look around: Sign-in from "Save for later" and after registration keeps the cart. Signing in from the header first, then Proceed to Checkout, opens checkout (second reader's control).
Duplicates: searched the bugs of this work only; the tracker is not reachable.
Reproduced: by the QA agent's scripted runs only, not yet by a person.
