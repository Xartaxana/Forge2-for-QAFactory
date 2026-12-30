# A cart that could not be loaded is shown as "Your cart is empty"

- Severity: minor: a reload brings the cart back once the server answers.
- Impact: the shopper believes the cart was lost.
- Requirement: When the cart did not load, the page says so and does not call it empty.
- Expectation from: product owner's answer (question 6, item 2)
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: compared with this work's drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
Guest with a filled cart; GET /api/cart answers 500.

## Steps
1. Open /cart

## Expected
The page says the cart could not be loaded.

## Actual
"Your cart is empty", 0 items, beside a passing "Failed to load cart" notice.

## Breaks at
the failed GET.

## Cause (from reading the code)
The cart page treats a failed load as an empty list.

## Looked around
Nothing is lost on the server.

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/refusals_and_failures.spec.ts --project=chromium --retries=0 -g "cannot be loaded"`

## Evidence
- out/evidence/run-fix-1.txt
- out/evidence/p1-cart-get-500.png
