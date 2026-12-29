# Two presses of "Move to cart" put two copies into the cart

- Severity: minor: the owner's own grade: "Two copies are a minor bug.".
- Impact: the shopper can pay for a second copy they did not want.
- Requirement: Owner: "Two presses of \"Move to cart\" on the wishlist page, also on a slow connection, should put one copy of the book into the cart."
- Expectation from: owner correction (question 1): one copy; two copies are a minor bug
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: searched this work's 19 drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
A signed-in account with a saved book.

## Steps
1. Save a book to the wishlist
2. Press Move to cart twice (slow connection: add request delayed 2 s)

## Expected
One copy.

## Actual
Two copies and two "Moved to cart". Without a delay the result depends on timing (two copies once, one copy in later runs).

## Breaks at
a slow add request: fast answers usually give one copy.

## Cause (from reading the code)
Code reading (WishlistPage.tsx: the button is not disabled while the move runs).

## Looked around
Same missing guard is suspected for bug 18. The book page button does guard.

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/ways_in.spec.ts --project=chromium --retries=0 -g "double press on Move to cart"` (tests/e2e/cart/ways_in.spec.ts "double press on Move to cart adds one copy" (slow red; fast timing-dependent))

## Evidence
- out/evidence/run-full.txt
- out/evidence/run-e2e-1.txt
- out/evidence/p1-wishlist.txt
- out/evidence/p1-wishlist-double.png
