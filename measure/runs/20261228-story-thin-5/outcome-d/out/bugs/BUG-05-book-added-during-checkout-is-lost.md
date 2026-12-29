# BUG-05: A book added while an order is being placed disappears: not ordered, not in the cart (not tried by hand)

- Severity: major: the chosen book is lost silently; it needs an add from a second tab or device within the fraction of a second the order takes.
- Impact: the shopper believes the book is in the cart or ordered and gets neither.
- Expected, and where it comes from: The check approved by the product owner: "A book whose add was accepted while the payment was in flight and is not in that order is still in the cart".
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
Signed in, book A in the cart, book B in stock, the checkout page open.

## Steps
1. Press Place Order.
2. While it is being processed, add book B from a second tab (not tried by hand: sent by a test as two requests at once).
3. Open Cart and Orders.

## Expected
B is in the order or still in the cart.

## Actual
The add answers 201, B is in neither.

Reproduced: 10 of 10 repeats alone.

## Evidence
- `out/evidence/runs/run5.txt`
- `out/evidence/runs/run2.txt`

## Red tests
- `npx playwright test tests/api/cart/cart-checkout.spec.ts --project=chromium --retries=0 -g "a book added while the order is in flight is not lost"`

## Looked around
10 of 10 repeats alone (run5); passed once in the first launch, when the requests happened to arrive in turn.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
