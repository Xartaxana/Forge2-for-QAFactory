# Sign-in deletes the guest's books when the account cart already holds one

Requirement: "books the guest added follow into the account cart" (README: "Guest cart that follows you into your account at sign-in")
Source: written requirement (the application's README.md).
Severity: critical: chosen books are lost on an everyday path, every time the account cart is not empty
Impact: A returning shopper loses every book picked before signing in; they are not ordered.
Origin: cannot be established (the history holds one commit; no earlier build to compare).
Build: Next.js buildId g7T7fB8PYsX26IFukU6uW; stand: local; browser: Chromium.
Start: An account whose cart holds book A. A signed-out browser.

Steps:
1. Add book B (1) and book C (2) as a guest.
2. Sign in through the header.
3. Open the cart.

Expected: A (1), B (1), C (2).
Actual: Only A (1). B and C are gone; only "Successfully logged in!" is shown.

Evidence: out/evidence/looks/c.log, c1-navbar-cart.png; out/evidence/runs/run2.txt.
Red test: PLAYWRIGHT_HTML_OPEN=never npx playwright test tests/api/cart/cart-merge.spec.ts --project=chromium -g "holds another book"
Manifestations: Seen through the navbar, checkout redirect and wishlist redirect.
Look around: With an empty account cart all books move (same test, second row).
Duplicates: searched the bugs of this work only; the tracker is not reachable.
Reproduced: by the QA agent's scripted runs only, not yet by a person.
