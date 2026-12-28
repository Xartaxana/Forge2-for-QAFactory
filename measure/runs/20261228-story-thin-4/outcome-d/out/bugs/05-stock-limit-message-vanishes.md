# The stock limit message on the book page disappears before it can be read

Requirement: "A refused add (stock limit) is told to the user in a message they can read, and the cart is unchanged"
Source: plain logic (no silent failure): the wording is the tester's own, shown to the product owner at question 1 and left standing; no document states it.
Severity: minor: the cart stays correct, the shopper misses why nothing was added; happens on every refusal on this page
Impact: The shopper believes the book was added.
Origin: cannot be established (the history holds one commit; no earlier build to compare).
Build: Next.js buildId g7T7fB8PYsX26IFukU6uW; stand: local; browser: Chromium.
Start: A book with stock 1, already in the cart.

Steps:
1. Open the book page.
2. Press Add to Cart and wait 2 seconds.

Expected: The message "Only 1 in stock and 1 already in your cart" is still there.
Actual: Visible at 0.2 s, gone by 1.7 to 2 s.

Evidence: out/evidence/looks/a5-detail-limit-0.2s.png, a5-detail-limit-2s.png, w.log; run2.txt.
Red test: PLAYWRIGHT_HTML_OPEN=never npx playwright test tests/e2e/cart/add-to-cart.spec.ts --project=chromium -g "on the book page stays readable"
Manifestations: Book page only, also at 360 px width.
Look around: The same message on a catalog card stays longer than 2.4 s.
Duplicates: searched the bugs of this work only; the tracker is not reachable.
Reproduced: by the QA agent's scripted runs only, not yet by a person.
