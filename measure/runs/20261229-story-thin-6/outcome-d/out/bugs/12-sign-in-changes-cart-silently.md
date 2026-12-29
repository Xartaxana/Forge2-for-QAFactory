# Sign-in lowers quantities and removes sold-out books without telling the shopper

- Severity: low: the owner's own grade: "a silent change is a bug of low severity".
- Impact: the shopper pays for fewer copies or misses a book without noticing.
- Requirement: Owner: "the shopper must learn that the cart was changed: a silent change is a bug of low severity."
- Expectation from: owner answer (question 1, 6): a silent change is a bug of low severity
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: searched this work's 19 drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
A guest cart A x5, B x2; an existing account.

## Steps
1. As a guest add A x5 and B x2
2. As admin set stock of A to 3 and of B to 0
3. Sign in

## Expected
A message says A was lowered and B removed.

## Actual
Only "Successfully logged in!". A is 3, B is gone.

## Breaks at
stock lowered before sign-in.

## Cause (from reading the code)
Code reading: the merge answers only a count and the login page shows nothing about it.

## Looked around
The lowering itself is correct.

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/signin_merge.spec.ts --project=chromium --retries=0 -g "cuts to stock"` (tests/e2e/cart/signin_merge.spec.ts "sign-in cuts to stock, drops sold-out books and says so" (2 rows))

## Evidence
- out/evidence/run-full.txt
- out/evidence/p1-merge-stock.txt
- out/evidence/p1-merge-stock.png
