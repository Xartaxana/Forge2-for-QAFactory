# A shopper deactivated while signed in still looks signed in and is told "Book added to cart"

Requirement and source: Product owner: "The shopper must be signed out or told that the account is blocked. The application must not go on as if they were still signed in."
Severity: minor: the account cart is not touched; needs an account blocked during a live session, which is rare
Impact: A blocked shopper believes the book is in their account cart; it went to a guest cart.
Origin: cannot be established (the repositories hold one commit; no earlier build to compare).
Build: the product names no build. Stand: local, chromium.
Seen by: this testing run only (automated test on fresh data); the steps have not been walked by hand.

## Start
A shopper signed in with the catalog open.

## Steps
1. As admin deactivate the account.
2. As the shopper press Add to Cart on a book.

## Expected
The shopper is signed out, or told the account is blocked.

## Actual
The header still shows Profile and Logout, the counter shows 1, the message was "Book added to cart" (first look).

## Evidence
out/evidence/runs/run10.log, out/evidence/answers/deactivated-add.png; out/evidence/look1/look2.log, out/evidence/look1/t10-deactivated.png.

## Red test
`tests/e2e/cart/add-ways.spec.ts` -- `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/e2e/cart/add-ways.spec.ts -g "deactivated while signed in"`; output: out/evidence/runs/run10.log

## Manifestations
Catalog card add.

## Duplicates and look around
Duplicates: searched this task's bugs only; the tracker is not reachable from this stand.
The data rule holds: the account cart is neither returned nor changed. Book page and wishlist after deactivation were not tried.
