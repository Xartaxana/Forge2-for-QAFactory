# BUG-10: If moving the guest cart fails at sign-in, the shopper is told only 'Successfully logged in!'

- Requirement / expectation: README: the guest cart follows you into your account; plain logic: a failed step is told.
- Severity: minor: only on a server or network failure at that moment
- Impact: Guest books are missing from the cart with no word of it.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: a guest with a book in the cart; POST /api/cart/merge answers 500 (caused by the test).

## Steps
1. Sign in.

## Expected
The shopper is told their cart was not carried over, or it is retried.

## Actual
'Successfully logged in!'; the account cart lacks the guest book.

## Evidence
out/evidence/walk.txt ('merge request fails'), out/evidence/merge-fail.png

## Red test
no red test: what the shopper should be shown is not specified

## Duplicates and links
Duplicates: the other bugs of this run have different causes; the project's tracker was not searched (not reachable).

## Look around
With BUG-1, a later successful sign-in deletes these items if the account cart is not empty.

Status: draft, not filed; seen only by this run.
