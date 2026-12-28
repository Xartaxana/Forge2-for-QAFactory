# BUG-15: A book added while an order is being placed disappears (not reproduced by hand)

- Requirement / expectation: Plain logic: a book the shop answered "added" is either in the order or still in the cart.
- Severity: minor: a cart line is lost (no money), and on this stand only an add landing within about a tenth of a second of Place Order reaches it; not reproduced by hand
- Impact: The shopper loses a book they added in a second tab or device and does not receive it.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: a verified shopper with 30 books in the cart (with 1 book: 1 loss in 8 tries).

## Steps
1. Press Place Order.
2. At once, add another book from a second tab (done by two requests 20 to 100 ms apart; not tried by hand).
3. Open the order and the cart.

## Expected
The new book is in the order or in the cart.

## Actual
The add answers 201; the book is in neither. 5 of 5 with a 30-line cart. Control: added after the order answered, it stays in the cart.

## Evidence
out/evidence/race8.txt, out/evidence/race9.txt, out/evidence/run6.txt

## Red test
`tests/api/cart/cart-consumers.spec.ts` — `npx playwright test tests/api/cart/cart-consumers.spec.ts -g "while the order is placed" --project chromium`

## Duplicates and links
Duplicates: compared with the other bugs of this report; the project's tracker was not searched (not reachable).

## Look around
Read in code: createOrder empties the whole cart of the owner, not only the ordered lines. The payment mock answers at once; with a real provider the window would probably be longer (inference).

Status: draft, not filed.
