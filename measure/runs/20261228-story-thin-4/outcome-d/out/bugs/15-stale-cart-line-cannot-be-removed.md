# A cart line already removed elsewhere stays on screen and cannot be removed

Requirement: Removing a line removes that book and updates the total (docs/openapi.json "Remove an item"); the page shows what the cart holds.
Source: plain logic; the document describes the removal, not a stale page.
Severity: minor: needs the cart open in two tabs or devices; a reload puts it right and nothing is ordered by it
Impact: The shopper sees a book and a total the cart does not hold, and Remove answers "Failed to remove item" every time.
Origin: cannot be established (the history holds one commit; no earlier build to compare).
Build: Next.js buildId g7T7fB8PYsX26IFukU6uW; stand: local; browser: Chromium.
Start: A cart with 2 copies of one book, open in two tabs.

Steps:
1. In the second tab press Remove.
2. In the first tab press Remove.
3. In the first tab press the arrow-up key in Quantity.

Expected: The first tab drops the line.
Actual: "Failed to remove item" (quantity change: "Cart item not found"); line, subtotal and total stay until a manual reload, which shows an empty cart.

Evidence: out/evidence/looks/g.log, g3-stale.png; out/evidence/runs/run9.txt.
Red test: PLAYWRIGHT_HTML_OPEN=never npx playwright test tests/e2e/cart/cart-page.spec.ts --project=chromium -g "already removed elsewhere"
Manifestations: Remove; quantity change.
Look around: Removal of a line that exists works.
Duplicates: searched the bugs of this work only; the tracker is not reachable.
Reproduced: by the QA agents' scripted runs only, not yet by a person.
