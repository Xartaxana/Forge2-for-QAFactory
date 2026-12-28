# Book page: the "not enough stock" message disappears before it can be read

Requirement and source: Product owner confirmed: messages about adding stay readable and name the reason.
Severity: minor: the reason is lost but nothing wrong is stored; happens on every such refusal
Impact: A shopper sees a flash and does not learn why the book was not added.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run only (automated test and scripted browser on fresh data); no person has repeated it by hand.

## Start
A book with stock 3, 2 of them already in the cart.

## Steps
1. Open the book page.
2. Set quantity 2.
3. Press Add to Cart and wait 2 seconds.

## Expected
The message is still readable.

## Actual
It is dismissed after about half a second.

## Evidence
out/evidence/look1/t2-overstock-150ms.png, out/evidence/look1/t2-overstock-2s.png; out/evidence/runs/run8.log.

## Red test
`tests/e2e/cart/quantity-and-messages.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/e2e/cart/quantity-and-messages.spec.ts -g "stays readable"`; output: out/evidence/runs/run8.log

## Manifestations
With and without copies already in the cart.

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
The same refusal from a catalog card stays on screen.
