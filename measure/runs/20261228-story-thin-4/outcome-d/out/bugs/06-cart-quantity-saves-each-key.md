# Cart page saves each keystroke of the quantity, so typing 12 orders 1

Requirement: The quantity change "sets that line to the entered value (1..stock)"
Source: plain logic on a written requirement: docs/openapi.json says 'Set the quantity of a cart item (must not exceed stock)'; 'the entered value' is the tester's reading of it.
Severity: major: the order quantity is silently wrong whenever a two-digit number or a minus sign is typed
Impact: The shopper orders 1 copy instead of 12, or 11 instead of the previous quantity.
Origin: cannot be established (the history holds one commit; no earlier build to compare).
Build: Next.js buildId g7T7fB8PYsX26IFukU6uW; stand: local; browser: Chromium.
Start: A cart with 2 copies of a book with stock 14.

Steps:
1. Open the cart.
2. Select the quantity and type 12 as a person types.

Expected: 12, and focus stays in the field.
Actual: The first key saves 1 and reloads the list; the 2 is lost. 1 is stored.

Evidence: out/evidence/looks/b.log, g.log, b2-cart-12.png, b2-cart-neg1.png; run9.txt.
Red test: PLAYWRIGHT_HTML_OPEN=never npx playwright test tests/e2e/cart/cart-page.spec.ts --project=chromium -g "two-digit|typed key by key"
Manifestations: 12 gives 1; -1 gives 11; 1.5 gives 1; 99 gives 9 with no message and no refusal (red row "above stock typed key by key"); on a line short of stock (3 held, stock 1), erasing with Backspace and typing 1 shows 'Valid quantity is required', then 'Only 1 in stock', and stays 3 (out/evidence/looks/g.log).
Look around: 0 changes nothing; a value set at once above stock (99, as a paste) is refused with a message. A short line can be lowered by selecting the value and typing 1, or with the arrow-down key.
Duplicates: searched the bugs of this work only; the tracker is not reachable.
Reproduced: by the QA agent's scripted runs only, not yet by a person.
