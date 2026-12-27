# BUG-15. Wishlist "Move to cart" with no connection shows no message at all

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: minor: needs a lost connection; nothing is changed, the shopper can press again
Impact: The shopper gets no word that the move failed.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. Sign in, open the wishlist with one book. 2. Go offline. 3. Press Move to cart.

## Expected
A message says the book was not added.
Source: "всё что не работает или работает не логично может быть багом" (task: whatever does not work or works illogically may be a bug)

## Actual
No message; the request failure is unhandled. WishlistPage.tsx:47-62 has no try/catch around fetch.

## Reproduction
Repeated. npx playwright test tests/e2e/cart/wishlist-move.spec.ts -g "no connection is told" --project chromium --workers=1 --retries=0
Evidence: out/evidence/look/e.log, out/evidence/look/e-wl-nonetwork.png, out/evidence/run-final.txt, out/evidence/walk/chk77-1-offline.png
Red test: tests/e2e/cart/wishlist-move.spec.ts :: a move with no connection is told and changes nothing

## Manifestations
- aborted POST /api/cart

## Look around
A 500 answer to the add is told. Card and book page tell a lost connection. Wishlist Remove has no catch either (not an add to cart; not walked).
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
