# On a phone screen the "Book added to cart" notices hide the Cart link and its counter

Requirement and source: Product owner: "A notice must not hide the Cart link and its counter, on a phone screen too."
Severity: minor: the notices can be closed and go away after about 3.6 s
Impact: A phone shopper cannot see the counter or open the cart right after adding.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run only (automated test on fresh data); the steps have not been walked by hand.

## Start
A 375 x 812 screen, a book with stock of 3 or more.

## Steps
1. Open the catalog.
2. Press Add to Cart three times.

## Expected
The Cart link and counter stay visible.

## Actual
The three notices lie over the whole header.

## Evidence
out/evidence/runs/run10.log, out/evidence/answers/phone-notices.png; out/evidence/second-look/M-phone-2-four.png.

## Red test
`tests/e2e/cart/cart-page.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/e2e/cart/cart-page.spec.ts -g "notices do not hide"`; output: out/evidence/runs/run10.log

## Manifestations
Seen in a 375 px Chromium window.

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
At 1280 px nothing that matters to the cart is covered. A real phone was not tried.
