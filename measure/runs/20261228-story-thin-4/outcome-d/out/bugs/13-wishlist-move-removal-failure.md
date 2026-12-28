# 'Moved to cart' is shown although the book was not removed from the wishlist

Requirement: Move to cart "adds 1 copy of the saved book to the cart and removes it from the wishlist"; a failed action is not shown as success
Source: plain logic (a failed action is not shown as success); 'removes it from the wishlist' is read from the control's name 'Move to cart', not from a document.
Severity: minor: only when the removal request fails; the book is still in the cart
Impact: The shopper finds the book in the wishlist again and can buy it twice.
Origin: cannot be established (the history holds one commit; no earlier build to compare).
Build: Next.js buildId g7T7fB8PYsX26IFukU6uW; stand: local; browser: Chromium.
Start: Signed in with a saved book. The removal request was made to answer 500 by a test tool.

Steps:
1. Press Move to cart.
2. Reload the wishlist.

Expected: An error, or the book stays listed.
Actual: "Moved to cart", the book disappears from the screen but the server keeps it saved.

Evidence: out/evidence/looks/d.log.
Red test: PLAYWRIGHT_HTML_OPEN=never npx playwright test tests/e2e/cart/add-to-cart.spec.ts --project=chromium -g "wishlist removal fails"
Run: out/evidence/runs/run9.txt (the failure is caused by a route double).
Manifestations: One path.
Look around: A refused add keeps the entry and says why.
Duplicates: searched the bugs of this work only; the tracker is not reachable.
Reproduced: by the QA agent's scripted runs only, not yet by a person.
