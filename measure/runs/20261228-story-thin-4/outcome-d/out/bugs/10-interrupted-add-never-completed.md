# An add interrupted by a lost connection is never completed, and a completed one is shown as failed

Requirement: Product owner: "If the connection drops while a product is being added, the system must complete the action." Also after reload or closing the page.
Source: the product owner's answers (question 1; reload and closed page: question 3).
Severity: major: books chosen on an unstable connection (common on phones) are missing from the order
Impact: The shopper loses the book, or is told it failed and adds it a second time.
Origin: cannot be established (the history holds one commit; no earlier build to compare).
Build: Next.js buildId g7T7fB8PYsX26IFukU6uW; stand: local; browser: Chromium.
Start: Signed in; a book in stock. The connection was cut by a test tool at the add request (not by hand).

Steps:
1. Press Add to Cart (card, book page) or Move to cart (wishlist) with the connection down.
2. Restore the connection, wait 30 s, reload.

Expected: The book is in the cart once, with no second press.
Actual: Cart empty. If only the answer was lost, the cart holds 1 copy but the screen says "Failed to add book to cart" and the badge does not change. Wishlist shows no message at all ("Failed to fetch" script error).

Evidence: out/evidence/looks/d.log, d3-*.png; run9.txt.
Red test: PLAYWRIGHT_HTML_OPEN=never npx playwright test tests/e2e/cart/cart-network-checkout.spec.ts --project=chromium -g "never reached|answer is lost|interrupted add"
Manifestations: Catalog card, book page, wishlist (request never reached the server); lost answer, reload and closed page, the last three by test on the book page only (lost answer on card and wishlist was looked at once by hand-script, d.log).
Look around: A server error 500 is shown correctly on all three.
Duplicates: searched the bugs of this work only; the tracker is not reachable.
Reproduced: by the QA agent's scripted runs only, not yet by a person.
