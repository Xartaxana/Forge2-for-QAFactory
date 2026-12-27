# BUG-11. If the cart merge fails at sign-in, the shopper sees success and an empty cart with no warning

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: minor: needs the merge request to fail (server error or lost connection); the books stay under the guest cookie and are not destroyed
Impact: The shopper believes the chosen books are lost, or orders without them.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. As a guest add a book. 2. Make POST /api/cart/merge answer 500 or abort (caused in the browser). 3. Sign in.

## Expected
The shopper is told, or the books are in the cart.
Source: "всё что не работает или работает не логично может быть багом" (task: whatever does not work or works illogically may be a bug); README: the guest cart follows into the account

## Actual
"Successfully logged in!", the cart shows none of the guest books, no message. LoginPage.tsx:35-40 never checks the response and only logs a network error.

## Reproduction
Repeated. npx playwright test tests/e2e/cart/sign-in-cart.spec.ts -g "when the cart merge" --project chromium --workers=1 --retries=0
Evidence: out/evidence/look/g.log, out/evidence/look/g-merge-500.png, out/evidence/run-final.txt
Red test: tests/e2e/cart/sign-in-cart.spec.ts :: when the cart merge answers 500 the shopper is told or keeps the items

## Manifestations
- merge answers 500
- merge request aborted

## Look around
Not walked: whether a later sign-in merges the left-over guest cart.
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
