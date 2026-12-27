# BUG-17: Two cart merges at once lose guest books (not reproduced by hand)

- Requirement / expectation: README: "Guest cart that follows you into your account at sign-in".
- Severity: minor: cart lines are lost (no money), but the sign-in form sends one merge and disables its button, so only a program or two sign-ins in the same instant reach it; not reproduced by hand
- Impact: The shopper loses one or all of the books collected as a guest.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: a new account with an empty cart; a guest with two books; signed in without the merge yet.

## Steps
1. Send POST /api/cart/merge twice at once (program only; two tabs signing in at the same instant were not tried).
2. GET /api/cart.

## Expected
Both books are in the account cart.

## Actual
Both calls answer 200. Usually one book is left (19 of 20), and in two test runs none. Control, one after the other: both books.

## Evidence
out/evidence/race9.txt, out/evidence/probe-final2.txt, out/evidence/probe-final.txt, out/evidence/run5.txt, out/evidence/run7.txt, out/evidence/run10.txt

## Red test
`tests/api/cart/cart-consumers.spec.ts` — `npx playwright test tests/api/cart/cart-consumers.spec.ts -g "two merges at once" --project chromium`

## Duplicates and links
Duplicates: compared with the other bugs of this report; the project's tracker was not searched (not reachable).

## Look around
A cause separate from BUG-1: it happens with an empty account cart. Probable cause, read in code: the second merge treats the rows the first one moved as an account cart and deletes them.

Status: draft, not filed.
