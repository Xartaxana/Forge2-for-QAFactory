# A failed cart merge at sign-in is reported as a successful login with an empty cart

- Severity: minor: needs a server failure at the moment of sign-in; the books come back at the next sign-in.
- Impact: the shopper believes their guest cart is gone.
- Requirement: Common logic, an assumption: an add that fails is reported as failed; no written source names the merge.
- Expectation from: plain logic (assumption: a failed add is reported); the guest books are not lost
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: searched this work's 19 drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
A guest with a book in the cart; an existing account. Step 2 uses a failure made on purpose (the merge answered 500).

## Steps
1. As a guest add 2 copies of a book
2. Sign in while POST /api/cart/merge answers 500

## Expected
The shopper is told the guest books were not moved.

## Actual
"Successfully logged in!", no badge, empty cart. The books arrive only after another sign-out and sign-in.

## Breaks at
the 500 answer on the merge.

## Cause (from reading the code)
Code reading (LoginPage.tsx): the merge answer is never checked.

## Looked around
The 500 case keeps the guest cart (that part passes).

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/signin_merge.spec.ts --project=chromium --retries=0 -g "failed merge"` (tests/e2e/cart/signin_merge.spec.ts "a failed merge at sign-in is reported and loses nothing")

## Evidence
- out/evidence/run-full.txt
- out/evidence/p1-merge-fail.txt
- out/evidence/p1-merge-fail.png
