# The short-stock refusal at checkout does not say how many copies are left

- Severity: minor: the shopper has to go to the book page to learn what can be ordered.
- Impact: the shopper cannot correct the cart from what is told.
- Requirement: The person sees clearly which book is short and how many are left.
- Expectation from: product owner's answer (question 6, item 4)
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: compared with this work's drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
Signed in; 3 copies in the cart; stock lowered to 1 or 0.

## Steps
1. Open /checkout

## Expected
The book and the number left.

## Actual
"Insufficient stock for book: <title>", no number.

## Breaks at
the refusal text.

## Cause (from reading the code)
The server's ORDER_REJECTED message carries the title only.

## Looked around
Same with stock 1 and 0.

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/cart_page.spec.ts --project=chromium --retries=0 -g "short cart"` ('says how many are left')

## Evidence
- out/evidence/run-fix-1.txt
- out/evidence/p1-checkout.txt
