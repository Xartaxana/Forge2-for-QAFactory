# Book page quantity field refills with 1, so a typed number turns into a different amount that is added

Requirement and source: Product owner: "Quantity 0, -1, 1.5 or \"abc\" on the book page must be rejected with a clear message, and nothing is added to the cart."
Severity: major: a wrong amount enters the cart with a success message on an ordinary edit of the field; the cart shows it before payment
Impact: A shopper gets an amount they did not choose (10 to 15 copies) and can pay for it.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run only (automated test and scripted browser on fresh data); no person has repeated it by hand.

## Start
The page of a book with stock 15.

## Steps
1. Delete the content of Quantity (it shows 1 again at once).
2. Type 0.
3. Press Add to Cart.

## Expected
A clear rejection; nothing added.

## Actual
The field shows 10 and "10 copies added to cart" appears.

## Evidence
out/evidence/look1/t2-zero-2s.png, out/evidence/look1/look.log, out/evidence/look1/look2.log; out/evidence/runs/run8.log.

## Red test
`tests/e2e/cart/quantity-and-messages.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/e2e/cart/quantity-and-messages.spec.ts -g "after deleting the content"`; output: out/evidence/runs/run9.log. The row "0" after deleting the content is these steps (10 copies); rows "5" (15 copies) and "12" (field shows 112) are the refill itself. Rows 0, -1, 1.5, abc typed over the old value are red too (1, 11, 15, 1 copies).

## Manifestations
After deleting: 0 adds 10, -1 adds 11, 1.5 adds 15, abc adds 1, 12 becomes 112 (refused as over stock). Over a selected value: 0 and abc add 1, -1 adds 11, 1.5 adds 15, with no rejection.

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
Empty adds 1 (visibly corrected); 16 is refused.
