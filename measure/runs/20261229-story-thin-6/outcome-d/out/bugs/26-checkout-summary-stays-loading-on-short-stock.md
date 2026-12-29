# Checkout's Order Summary stays loading for good when a book is short of stock

- Severity: minor: no order is made; the shopper gets only a passing notice.
- Impact: no total and no lasting reason on screen.
- Requirement: The Order Summary says why there is no total instead of staying loading.
- Expectation from: product owner's answer (question 6, item 4)
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: compared with this work's drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
Signed in; 3 copies in the cart; stock lowered to 1 or 0.

## Steps
1. Open /checkout

## Expected
The summary says which book is short.

## Actual
Three loading placeholders for good; a passing notice only.

## Breaks at
the refused quote.

## Cause (from reading the code)
CheckoutPage only shows a toast for a refused quote; with no quote the summary renders placeholders.

## Looked around
Same with stock 1 and 0. The order itself is refused and the cart kept.

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/cart_page.spec.ts --project=chromium --retries=0 -g "short cart"` (summary asserts)

## Evidence
- out/evidence/run-fix-1.txt
- out/evidence/p1-checkout-stock-short.png
