# Add to Cart after the session has ended says success and fills a guest cart instead of asking to sign in

Requirement: "If the session has expired when a product is added, the application must ask the user to sign in. This also holds when the session ended because the shopper signed out in another tab. For a deactivated account: the shopper must be signed out or told that the account is blocked. The application must not go on as if they were still signed in."
Source: the product owner's answer (question 5, point 1). For the deactivated account also docs/AUTH.md, which says such a session stops working.
Severity: major: the shopper is told the book is in the cart when it is not in their account cart, and a blocked account goes on looking signed in; an expired session and a second tab are everyday events.
Impact: The shopper believes the book is saved to their account. It sits in a guest cart of that browser, and at the next sign-in it is deleted if the account cart already holds a book (bug 1).
Origin: cannot be established (the history holds one commit; no earlier build to compare).
Build: Next.js buildId g7T7fB8PYsX26IFukU6uW; stand: local; browser: Chromium.
Start: A signed-in shopper with an in-stock book open (book page, catalog card or wishlist).

Steps, by manifestation:
A. Signed out in another tab: open the shop in a second tab, press Logout there, return to the first tab, press Add to Cart (or Move to cart).
B. Session expired: the browser no longer sends the session (done by removing the session cookie, a step only a tool makes; by hand it is waiting for expiry, not tried), then press Add to Cart.
C. Account deactivated: an admin deactivates the account, then the shopper presses Add to Cart.

Expected: A: asked to sign in. B: asked to sign in. C: signed out, or told the account is blocked.
Actual: "Book added to cart" ("Moved to cart" on the wishlist), badge 1; the line is stored with no user (a guest cart). In A the header already shows Login and still nothing asks. In B and C the header keeps Wishlist, Profile and Logout, in C also after a reload.
Seen: all nine combinations of A, B, C with book page, catalog card and wishlist, once each by script, and again by the tests.

Evidence: out/evidence/answers/p.log, s-*.png; out/evidence/runs/run10.txt.
Red test: PLAYWRIGHT_HTML_OPEN=never npx playwright test tests/e2e/cart/cart-sign-in.spec.ts --project=chromium -g "an add "
Manifestations: A on each of the three buttons (one test row each); B (test on the book page); C (test on the book page).
Look around: the wishlist "Move to cart" behaves like the other two buttons.
Duplicates: searched the bugs of this work only; the tracker is not reachable.
Reproduced: by the QA agent's scripted runs only, not yet by a person.
