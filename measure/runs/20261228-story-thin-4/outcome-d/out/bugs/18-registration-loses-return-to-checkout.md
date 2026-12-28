# A guest who registers on the way to checkout lands on the home page instead of checkout

Requirement: "A guest who was on the way to checkout must come back to checkout after signing in, also when they had to register first."
Source: the product owner's answer (question 5, point 3); docs/AUTH.md says guests return to checkout.
Severity: minor: the cart is kept and the shopper can head to checkout again (which today also runs into bug 3).
Impact: A new buyer is dropped on the home page in the middle of buying.
Origin: cannot be established (the history holds one commit; no earlier build to compare).
Build: Next.js buildId g7T7fB8PYsX26IFukU6uW; stand: local; browser: Chromium.
Start: A guest with a book in the cart; an email with no account.

Steps:
1. Open the cart, press Proceed to Checkout.
2. On the sign-in page choose "Register here" and register.
3. Sign in.

Expected: The checkout page.
Actual: The home page. The "return to checkout" part of the address is gone as soon as the registration page opens (/register). Pressing Cart, then Proceed to Checkout, then shows the sign-in form again although the header shows Logout (bug 3), 2 of 2.

Evidence: out/evidence/answers/p.log, r.log, r1-signin.png, r2-after-signin.png, r3-proceed-again.png; run10.txt.
Red test: PLAYWRIGHT_HTML_OPEN=never npx playwright test tests/e2e/cart/cart-sign-in.spec.ts --project=chromium -g "registers on the way"
Manifestations: One path: register from the checkout sign-in page.
Look around: The cart is kept and merged. Bug 3 is a separate cause: fixing it alone would not keep the return address through registration.
Duplicates: searched the bugs of this work (bug 3 is the nearest); the tracker is not reachable.
Reproduced: by the QA agent's scripted runs only, not yet by a person.
