# A connection drop during an add loses the add; on the wishlist nothing is said at all

- Severity: minor: the shopper can press again (an easy way round); how often connections drop in real use is not known.
- Impact: the chosen book is not in the cart; on the wishlist and at sign-in the shopper is not even told.
- Requirement: Owner: "If the connection drops while a product is being added, the system must complete the action."
- Expectation from: owner correction (question 1): the system must complete the action, a message alone is not enough
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: searched this work's 19 drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
A book in stock.

## Steps
1. Press Add to Cart (card or book page), Move to cart, or sign in with a guest cart
2. Cut the connection so the request does not reach the server, then restore it and wait 15 s

## Expected
The book is in the cart once, without adding again.

## Actual
Nothing is added and nothing retries. Card and book page show "Failed to add book to cart"; the wishlist and the sign-in show no failure at all.

## Breaks at
the dropped request: with the connection up the add works.

## Cause (from reading the code)
Code reading: no page retries the add or the merge.

## Looked around
When only the reply is lost the book is added once, but card and book page say the add failed, which invites a second add.

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/refusals_and_failures.spec.ts --project=chromium --retries=0 -g "dropped connection"` (tests/e2e/cart/refusals_and_failures.spec.ts "an add completes after a dropped connection" (4 request-lost rows red))

## Evidence
- out/evidence/run-full.txt
- out/evidence/p1-interrupted.txt
- out/evidence/p1-merge-connection.txt
- out/evidence/p1-interrupted-wishlist-abort.png
