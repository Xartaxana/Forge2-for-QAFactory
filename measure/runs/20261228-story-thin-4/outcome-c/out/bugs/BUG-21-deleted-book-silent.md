# BUG-21: A deleted book disappears from the cart without telling the shopper

- Requirement / expectation: Product owner: the deleted book must not stay in the cart or be ordered, but the shopper must learn the line was removed.
- Severity: minor: needs an admin to delete a book that sits in a cart; less is charged, not more
- Impact: The shopper orders the rest without knowing a chosen book is missing.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: signed in, two books in the cart; an admin able to delete one.

## Steps
1. Open Cart.
2. Admin deletes one of the books.
3. Open Cart again, then Checkout, and place the order.

## Expected
The shopper is told a book was removed.

## Actual
The line is gone, count and total are lower, no message on the cart or checkout; the order is placed for the remaining book.

## Evidence
out/evidence/answers-probe.txt, out/evidence/a2-cart-after-delete.png, out/evidence/a2-checkout-after-delete.png, out/evidence/a2-order-placed.png

## Red test
`tests/e2e/cart/cart-rules.spec.ts` — `npx playwright test tests/e2e/cart/cart-rules.spec.ts -g "deleted book" --project chromium`

## Duplicates and links
Duplicates: compared with the other bugs of this report; the project's tracker was not searched (not reachable).

## Look around
The deleted book is not ordered, which is right.

Also: with Checkout already open when the book is deleted, Place Order places the order for the rest, at $15.79 instead of the $26.59 on screen, with no word of it (out/evidence/check-deleted-checkout-open.png); a guest whose only book is deleted just sees "Your cart is empty" (check-deleted-guest.png). The unshown total has the same cause as BUG-2.

Status: draft, not filed.
