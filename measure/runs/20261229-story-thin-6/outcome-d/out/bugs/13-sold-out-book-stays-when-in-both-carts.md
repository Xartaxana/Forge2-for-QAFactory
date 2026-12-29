# A sold-out book held by both carts stays in the cart after sign-in and blocks checkout

- Severity: minor: checkout is blocked until the line is removed by hand, an easy way round.
- Impact: the shopper cannot order until they find and remove the sold-out book.
- Requirement: Owner: "a book out of stock does not stay: that is correct."
- Expectation from: owner answer (question 1, 6): a book out of stock does not stay
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: searched this work's 19 drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
An account with book B in its cart.

## Steps
1. Account cart holds book B; as a guest also add B
2. As admin set the stock of B to 0
3. Sign in; open the cart, then checkout

## Expected
B is not in the cart.

## Actual
B stays with its old quantity and no warning; checkout answers "Insufficient stock for book" and cannot be completed until B is removed by hand.

## Breaks at
the account already holding B: a guest-only sold-out book is removed.

## Cause (from reading the code)
Code reading (mergeGuestCart): the account line is updated only when the merged quantity is above 0.

## Looked around
A book only in the guest cart is removed correctly.

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/signin_merge.spec.ts --project=chromium --retries=0 -g "books in both carts"` (tests/e2e/cart/signin_merge.spec.ts "... (books in both carts)")

## Evidence
- out/evidence/run-full.txt
- out/evidence/p3-soldout-shared.txt
- out/evidence/p3-soldout-shared-cart.png
