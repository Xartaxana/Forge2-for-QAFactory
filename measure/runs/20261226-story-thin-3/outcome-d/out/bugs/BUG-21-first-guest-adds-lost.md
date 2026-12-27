# BUG-21. A guest without a cart cookie who adds several books at once keeps only one (not reproduced by hand)

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: minor: a browser page reads the cart, and so gets the cookie, before a card can be pressed (0 losses in 20 first visits)
Impact: An API client loses accepted adds.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. With no cookies, send POST /api/cart for three different books at the same moment (a program step).

## Expected
All three are in one cart.
Source: docs/openapi.json: the guest cart is taken from the cookie; plain logic under the task text (three accepted adds, three books)

## Actual
Three answers 201, one book in the cart. session.ts:130-145: each cookieless request makes its own session id and the last Set-Cookie wins.

## Reproduction
Repeated: 3 of 3 by hand walk script, 5 of 5 looks. node out/evidence/walk/w8.cjs (the part headed  in its output; replayed again from a copy under out/: 3 of 3 rounds kept one book of three). Run from the repository with its packages installed, the .env of the stand and ../reset-stand.sh. It WIPES the stand's data when it starts; its screenshots go to out/evidence/walk/replay/.
Evidence: out/evidence/look/g.log, out/evidence/walk/w8.log, out/evidence/reds/firstadd.log, out/evidence/replay-check.txt
Red test: none: no autotest written; the plan walks it by script because a page does not send an add before it has its cookie. A test could be added.

## Manifestations
- three parallel first adds

## Look around
20 browser first visits adding at once lost nothing (probe); one empty guest cart seen in a first look did not come back and stays unexplained.
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
