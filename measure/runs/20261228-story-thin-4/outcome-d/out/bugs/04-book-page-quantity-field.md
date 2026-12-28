# Book page quantity accepts invalid input, cannot be cleared and adds a different number than typed

Requirement: Product owner: "Quantity 0, -1, 1.5 or 'abc' on the book page must be rejected with a clear message, and nothing is added to the cart."
Source: the product owner's answer (question 1).
Severity: major: a wrong quantity is added by ordinary typing (clear the field and type a number)
Impact: A shopper who clears the field and types 3 gets 13 copies; invalid input silently adds books.
Origin: cannot be established (the history holds one commit; no earlier build to compare).
Build: Next.js buildId g7T7fB8PYsX26IFukU6uW; stand: local; browser: Chromium.
Start: A book with stock 20; its page open.

Steps:
1. Delete the content of the Quantity field (it jumps back to 1).
2. Type 3.
3. Press Add to Cart.
4. Separately: select the content, type 0, -1 or abc, press Add to Cart.

Expected: 3 in the field and 3 added; invalid values refused with a message.
Actual: The field shows 13. 0 adds 1, -1 adds 11, 1.5 adds 15 (stock above 15) and abc adds 1, with a success message. With stock below 15 the 1.5 entry is refused for stock only.

Evidence: out/evidence/looks/a.log, b.log, a6-qty-0.png, b1-selectall-neg1.png; run9.txt.
Red test: PLAYWRIGHT_HTML_OPEN=never npx playwright test tests/e2e/cart/add-to-cart.spec.ts --project=chromium -g "quantity field rejects"
Manifestations: 0 (also: clear then 0 adds 10); -1; 1.5; abc; e; empty; clear then type (3 gives 13, 99 gives 199).
Look around: Typing 12 over a selection adds 12; an emptied field adds what it shows (1).
Duplicates: searched the bugs of this work only; the tracker is not reachable.
Reproduced: by the QA agent's scripted runs only, not yet by a person.
