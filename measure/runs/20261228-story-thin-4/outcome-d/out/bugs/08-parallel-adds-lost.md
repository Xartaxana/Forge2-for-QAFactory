# Simultaneous adds of one book are lost or refused with 'Already exists' (not reproduced by hand)

Requirement: "each accepted add is counted once, no duplicate line, stock limit not exceeded, no server error"
Source: plain logic (no accepted add lost, no error for a valid add); the stock limit part is a written requirement (README.md, 'stock is checked when you add items'; docs/openapi.json INSUFFICIENT_STOCK). The quoted sentence is the tester's wording.
Severity: minor: copies are lost or an add fails, but only when requests arrive in the same instant, which was brought out by a script, not by hand
Impact: A shopper with two devices or a slow connection ends up with fewer copies than the screen confirmed.
Origin: cannot be established (the history holds one commit; no earlier build to compare).
Build: Next.js buildId g7T7fB8PYsX26IFukU6uW; stand: local; browser: Chromium.
Start: An account cart with 3 copies of a book with stock 5.

Steps:
1. Send 6 POST /api/cart requests adding 1 copy, all at once (only a program does this). By hand: not tried beyond a double click and two tabs, which both counted correctly.

Expected: 2 accepted and 4 refused for stock; 5 in the cart.
Actual: 5 or 6 of the 6 answer 201 although only 2 copies remain, and the cart holds fewer than was confirmed (never above 5 in the run). On an empty line, parallel adds answer 409 {"error":"Already exists","code":"CONFLICT"}.

Evidence: out/evidence/looks/d.log, f.log; run9.txt, run2.txt.
Red test: PLAYWRIGHT_HTML_OPEN=never npx playwright test tests/api/cart/cart-api.spec.ts --project=chromium -g "parallel adds"
Manifestations: Existing line: accepted adds lost. New line: all but one or a few refused with 409.
Look around: Parallel merges held in 5 rounds (overlap not shown).
Duplicates: searched the bugs of this work only; the tracker is not reachable.
Reproduced: by the QA agent's scripted runs only, not yet by a person.
