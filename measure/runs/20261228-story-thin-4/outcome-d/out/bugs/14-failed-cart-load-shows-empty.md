# The cart page says the cart is empty when loading it fails

Requirement: The cart page lists each added book (ticket XPANBFLFA-44: the item "should appear in my cart"); a failed load must not be shown as an empty cart.
Source: plain logic (a failed action is not shown as something else); no document says what a failed load shows.
Severity: minor: needs a server or network failure while the cart loads; the cart is intact and shows again on a later load
Impact: The shopper reads that the chosen books are gone, and may pick them again or leave.
Origin: cannot be established (the history holds one commit; no earlier build to compare).
Build: Next.js buildId g7T7fB8PYsX26IFukU6uW; stand: local; browser: Chromium.
Start: A cart with 2 copies of a book. The cart read (GET /api/cart) was made to fail by a test tool (500, and a cut connection).

Steps:
1. Press Cart in the header.
2. Wait a few seconds.

Expected: A message that the cart could not be loaded, staying on screen; never "Your cart is empty".
Actual: A toast "Failed to load cart" that is gone within seconds, and the page "Your cart is empty. 0 items" with Browse Books; the badge still says 2 and the server keeps 2 copies.

Evidence: out/evidence/looks/g.log, g2-load-500.png, g2-load-cut.png; out/evidence/runs/run9.txt.
Red test: PLAYWRIGHT_HTML_OPEN=never npx playwright test tests/e2e/cart/cart-page.spec.ts --project=chromium -g "fails to load"
Manifestations: Server answers 500; connection cut.
Look around: A 500 on the single-book request replaces the whole page with "Something went wrong" (second reader, look3; not reproduced here).
Duplicates: searched the bugs of this work only; the tracker is not reachable.
Reproduced: by the QA agents' scripted runs only, not yet by a person.
