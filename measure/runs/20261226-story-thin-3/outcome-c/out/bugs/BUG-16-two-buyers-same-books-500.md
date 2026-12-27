# BUG-16: Two buyers ordering the same two books at the same instant: one gets "Internal server error" (not reproduced by hand)

- Requirement / expectation: Plain logic: with enough stock both orders succeed.
- Severity: minor: needs the same instant and the two books added in opposite order; the failed buyer keeps the cart and can retry; not reproduced by hand
- Impact: One of the two buyers gets no order and an unexplained error.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: two verified shoppers; books X and Y, stock 1000; buyer 1 added X then Y, buyer 2 added Y then X.

## Steps
1. Both press Place Order at the same instant (two requests; not tried by hand).

## Expected
Two orders.

## Actual
One answers 500 "Internal server error" in 8 of 10 attempts. Control, same order of adding: 0 of 10.

## Evidence
out/evidence/race9.txt, out/evidence/race8.txt

## Red test
no red test: needs two verified shopper accounts, and the stand seeds one.

## Duplicates and links
Duplicates: compared with the other bugs of this report; the project's tracker was not searched (not reachable).

## Look around
Probably a database deadlock (stock rows updated in cart order); not confirmed from a server log. A refund of the charge on this path is read in code, not observed.

Status: draft, not filed.
