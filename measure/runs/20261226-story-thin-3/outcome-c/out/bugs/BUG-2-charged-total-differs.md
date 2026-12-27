# BUG-2: Order is charged at a new price the shopper was never shown

- Requirement / expectation: Story QA note "Validate price sync with backend"; plain logic: the total next to Place Order is what is charged.
- Severity: major: the shopper pays money they did not accept; one step down from critical because it needs a second tab or an admin price change while checkout is open
- Impact: The shopper pays more (or less) than the total they accepted.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: shopper signed in, one book in the cart; an admin able to edit that book.

## Steps
1. Shopper opens Checkout and reads Total.
2. Admin raises the book price.
3. Shopper, without reloading, fills the form and presses Place Order.

A second way, with no admin: with Checkout open, add a book in another tab, then press Place Order in the first. Shown $20.10, charged $36.29, order CONFIRMED and PAID with two books, no message (control without the second tab: 20.10). Evidence: out/evidence/look2.txt, out/evidence/l1-before-place.png. Changing the shipping method on such a page refreshes the total (out/evidence/probe-final2.txt).

## Expected
The order is not charged silently: the shopper is shown the new total and confirms it.

## Actual
Order CONFIRMED and PAID at the new price. Test run: shown 26.59, charged 97.20. Manual run: shown $78.30, charged $618.30. No message.

## Evidence
out/evidence/run3.txt, out/evidence/walk2.txt, out/evidence/checkout-price-before.png

## Red test
`tests/e2e/cart/checkout-from-cart.spec.ts` — `npx playwright test tests/e2e/cart/checkout-from-cart.spec.ts -g "not charged a total" --project chromium`

## Duplicates and links
Duplicates: the other bugs of this run have different causes; the project's tracker was not searched (not reachable).

## Look around
The cart page itself shows the current price after reload (API test 'total follows a price change' passes).

A third way: delete one of two books while Checkout is open, then press Place Order. Shown $26.59, the order is placed for $15.79 with one book and only "Order placed successfully!" (out/evidence/check-look.txt, check-deleted-checkout-open.png). See also BUG-21.

Status: draft, not filed; seen only by this run.
