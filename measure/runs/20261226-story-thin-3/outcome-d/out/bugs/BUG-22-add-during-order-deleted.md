# BUG-22. A book added while an order is being placed is deleted without being ordered (not reproduced by hand)

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work, by script (out/evidence/replay-check.txt). Stand: the same one local stand throughout.

Severity: minor: the add must land within the few milliseconds of the order request, from another tab or a client; 2 of 60 rounds
Impact: The shopper loses a book that was confirmed as added.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. Have book X in the cart. 2. Send POST /api/orders and POST /api/cart for book Y at the same moment (a program step). 3. Read the order and the cart.

## Expected
Y is in the order or still in the cart.
Source: docs/openapi.json: checkout creates an order from the cart; plain logic under the task text (only what was ordered leaves the cart)

## Actual
Y answered 201 and is in neither. orderService.ts:205 clearCart(owner) deletes every line, not only the ordered ones.

## Reproduction
2 of 60 rounds. node out/evidence/reds/p1.cjs during (replayed again from a copy under out/: 3 of 60 rounds; the walk script w8.cjs also lost 1 of 20). Run from the repository with its packages installed, the .env of the stand and ../reset-stand.sh. It WIPES the stand's data when it starts and again when it ends.
Evidence: out/evidence/reds/during.log, out/evidence/replay-check.txt
Red test: none: the window is a few milliseconds (2 of 60 rounds), so a fixed test would pass most runs and guard nothing

## Manifestations
- add of another book at the moment of the order

## Look around
An earlier box of 20 rounds lost nothing because no add fell in the window.
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
Related: BUG-3
