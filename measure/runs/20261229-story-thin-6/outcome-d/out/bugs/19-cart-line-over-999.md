# A cart line can hold more than 999 copies

- Severity: minor: the owner: "It is not a realistic case and does not matter much.".
- Impact: a cart can hold a quantity above the limit; hardly anyone gets there.
- Requirement: Owner: "A line of the cart holds at most 999 copies of one book, also when they are added in parts."
- Expectation from: owner answer (question 1, 4): at most 999, also when added in parts; not a realistic case
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: searched this work's 19 drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
A book with stock 1500.

## Steps
1. Book with stock 1500
2. Add 998, then 1, then 1 (or 500 twice); or merge a guest cart into an account line of 999

## Expected
The line never exceeds 999.

## Actual
Every add is accepted (1000, 1500); after a merge the line is 999+999 capped by stock only.

## Breaks at
adding in parts: a single request of 1000 is refused.

## Cause (from reading the code)
Code reading: the 999 limit is checked per request, not per line.

## Looked around
Setting 1000 by the quantity change is refused.

## Red test
`NODE_ENV=prod npx playwright test tests/api/cart/cart_rules.spec.ts --project=chromium --retries=0 -g "999"` (tests/api/cart/cart_rules.spec.ts "a line never exceeds 999 copies added in parts", "999 holds on quantity change and merge")

## Evidence
- out/evidence/run-full.txt
- out/evidence/p1-api.txt
- out/evidence/p1-merge-999.txt
