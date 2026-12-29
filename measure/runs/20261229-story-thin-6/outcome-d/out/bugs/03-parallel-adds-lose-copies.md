# Adds that arrive together are reported as successful but copies are lost (not tried by hand; brought out by program timing)

- Severity: minor: a copy is lost that the shopper can see and add again; it needs two requests in the same instant, which is not tried by hand.
- Impact: the shopper gets fewer copies than they were told were added.
- Requirement: Owner: "Two clicks are two adds; nothing is lost and nothing is added beyond the clicks made."
- Expectation from: plain logic (an accepted add is counted); owner answer: two clicks are two adds, nothing is lost
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: searched this work's 19 drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
Guest with 1 copy of a book in the cart; stock 50.

## Steps
1. Guest with 1 copy of a book in the cart (stock 50)
2. Send two POST /api/cart of 1 copy at the same time (two tabs or two ways in)
3. Read the cart

By a person: press Add to Cart for the same book in two windows in the same instant (not tried by hand).

## Expected
Both answer 201 and the line holds 3, or one is refused with a reason.

## Actual
Both answer 201 and the line holds 2: 9 of 10 rounds with just two requests. With five, 5 accepted adds store 2 or 3. With no line yet some requests get 409 "Already exists", which tells a shopper nothing.

## Breaks at
two adds at the same instant: one after the other both are counted.

## Cause (from reading the code)
Code reading (CartService.addToCart): reads the quantity, then writes quantity + n, with no lock or atomic increment.

## Looked around
Stock was never exceeded. A double click in one browser gave 2 copies on card and book page.

## Red test
`NODE_ENV=prod npx playwright test tests/api/cart/cart_rules.spec.ts --project=chromium --retries=0 -g "parallel adds are each counted once"` (tests/api/cart/cart_rules.spec.ts "parallel adds are each counted once or refused" (3 rows))

## Evidence
- out/evidence/run-full.txt
- out/evidence/p3-parallel-two.txt
