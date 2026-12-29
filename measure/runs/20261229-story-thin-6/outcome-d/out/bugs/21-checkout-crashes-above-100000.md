# Checkout shows only "Something went wrong" when the sum is above $100,000

- Severity: minor: needs a very large total; the cart is kept, and the order API accepts the same cart.
- Impact: such a cart cannot be paid from the screen.
- Requirement: A cart the product lets a shopper fill can be checked out, or is refused with a clear reason.
- Expectation from: product owner's answer (question 7)
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: compared with this work's drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
Signed-in verified account; a book priced 100000 (the largest price the product accepts) in the cart.

## Steps
1. Open /checkout

## Expected
The order summary with its total, or a refusal that says why.

## Actual
The whole page is the error screen (RangeError: Amount is too large).

## Breaks at
rendering the summary.

## Cause (from reading the code)
CheckoutPage formats sums with toCents (src/lib/money.ts), which throws above the largest price of ONE book.

## Looked around
Control: price 9999 renders. POST /api/checkout/quote answers 200 (total 108000) and POST /api/orders answers 201, PAID, for the same cart, so only the screen fails.

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/cart_page.spec.ts --project=chromium --retries=0 -g "checkout opens"` (100000 red, 9999 green)

## Evidence
- out/evidence/run-answer-7.txt
- out/evidence/run-fix-1.txt
- out/evidence/second-checkout-extreme.png
- out/evidence/probe-large-order.txt
