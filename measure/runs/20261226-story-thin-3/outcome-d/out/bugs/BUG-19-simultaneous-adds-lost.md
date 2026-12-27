# BUG-19. Adds of one book sent at the same time are lost or answer "Already exists" (not reproduced by hand)

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: minor: needs overlapping requests (an API client or an instant double click); with a human pause the double click did not show it
Impact: Accepted adds are not counted and the shopper may see an error next to "Book added to cart".
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. Have a book in the cart. 2. Send 5 adds of it at the same moment (a program step; or a browser tool's instant double click on a card of a book not yet in the cart).

## Expected
Each accepted add is counted once and none fails.
Source: docs/openapi.json: "Add a book. Quantity is added to what is already in the cart."

## Actual
5 answers of 201, quantity 4; for a new line some answer 409 CONFLICT "Already exists". cartService.ts:39-66 reads the line, then writes read+quantity, with nothing atomic.

## Reproduction
Repeated. npx playwright test tests/api/cart/cart-add.spec.ts -g "parallel adds" --project chromium --workers=1 --retries=0
Evidence: out/evidence/look/c.log, out/evidence/look/e.log, out/evidence/look/g.log, out/evidence/run-final.txt
Red test: tests/api/cart/cart-add.spec.ts :: parallel adds are all counted: user, existing line

## Manifestations
- new line, guest and user
- existing line, guest and user
- adds that together pass the stock: accepted ones are lost, stock never exceeded
- instant double click on a card and on wishlist Move to cart: "Already exists" beside the success message

## Look around
The book page button is disabled while adding and sends one request.
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
