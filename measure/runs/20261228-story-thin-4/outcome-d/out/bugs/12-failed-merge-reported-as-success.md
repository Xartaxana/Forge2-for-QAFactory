# If moving the guest cart fails at sign-in, the shopper sees success and an empty cart

Requirement: "An add that fails with a server error is not shown as success: an error is shown"
Source: plain logic (a failed action is not shown as success), shown to the product owner at question 1 and left standing; the merge itself is a written requirement (README.md). The quoted sentence is the tester's wording.
Severity: minor: needs a server or network failure at sign-in; the books return at a later sign-in
Impact: The shopper believes the chosen books are lost and is told nothing.
Origin: cannot be established (the history holds one commit; no earlier build to compare).
Build: Next.js buildId g7T7fB8PYsX26IFukU6uW; stand: local; browser: Chromium.
Start: A guest cart with 2 copies. The merge request was made to fail by a test tool (500 and aborted).

Steps:
1. Sign in.
2. Open the cart.

Expected: An error saying the books were not moved.
Actual: "Successfully logged in!", empty cart, also after reload; the books reappear after sign-out and move at the next sign-in.

Evidence: out/evidence/looks/c.log, e.log, c3-merge-500.png.
Red test: PLAYWRIGHT_HTML_OPEN=never npx playwright test tests/e2e/cart/cart-sign-in.spec.ts --project=chromium -g "failed move of the guest cart"
Run: out/evidence/runs/run9.txt (the failure is caused by a route double).
Manifestations: 500; aborted request.
Look around: Calling merge twice doubles nothing.
Duplicates: searched the bugs of this work only; the tracker is not reachable.
Reproduced: by the QA agent's scripted runs only, not yet by a person.
