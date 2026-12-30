# BUG-20. Two sign-in merges running at once delete the guest books (not reproduced by hand)

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: minor: the loss is total (19 of 20 rounds) but the sign-in page sends one merge; only two calls at the same instant do it
Impact: A client that calls the merge twice at once empties the shopper cart.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. As a guest add two books. 2. Sign in. 3. Send POST /api/cart/merge twice at the same moment (a program step).

## Expected
Every guest book is in the account cart once.
Source: README: "Guest cart that follows you into your account at sign-in"; common practice for a repeated request

## Actual
Both answer 200 merged 2; the account cart is empty or lacks a book. Cause by code reading, not traced: cartService.ts:119-147 lets both transactions read the same guest rows; the second finds the moved row as "mine" and then deletes guest.id, which is that row.

## Reproduction
Repeated: 19 of 20 rounds; suite. npx playwright test tests/api/cart/cart-merge.spec.ts -g "two merges at once" --project chromium --workers=1 --retries=0
Evidence: out/evidence/look/c.log, out/evidence/look/i.log, out/evidence/run-final.txt
Red test: tests/api/cart/cart-merge.spec.ts :: two merges at once keep every guest item once

## Manifestations
- two parallel POST /api/cart/merge

## Look around
Sequential repeats merge nothing more; merge at once with an add lost nothing.
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
Related: BUG-1
