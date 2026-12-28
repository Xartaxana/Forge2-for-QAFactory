# Adding from a chosen category or from page 2 throws the shopper back to the first page of all books

Requirement and source: Product owner confirmed: adding does not change the catalog view.
Severity: minor: the shopper can navigate back; happens on every such add
Impact: A shopper loses their place after each add.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run only (automated test and scripted browser on fresh data); no person has repeated it by hand.

## Start
The catalog on a category, or on page 2.

## Steps
1. Press Add to Cart on any card.

## Expected
Same category and page.

## Actual
The book is added and the view becomes all books, page 1.

## Evidence
out/evidence/look1/t1-category.png, out/evidence/look1/t1-page2.png; out/evidence/runs/run8.log.

## Red test
`tests/e2e/cart/add-ways.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/e2e/cart/add-ways.spec.ts -g "keeps the view"`; output: out/evidence/runs/run8.log

## Manifestations
Category; page 2 (separate rows: two conditions).

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
Search, price filter and sort are kept.
