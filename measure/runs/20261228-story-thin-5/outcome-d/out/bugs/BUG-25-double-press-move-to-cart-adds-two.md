# BUG-25: On a slow network a double click on "Move to cart" puts two copies in the cart

- Severity: minor: the shopper gets a copy they did not choose, visible in the cart and easy to remove; it needs a double click while the request is slow.
- Impact: one saved book becomes two copies to pay for.
- Expected, and where it comes from: Product owner: "one saved book moves once, as one copy, even when the button is pressed twice."
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
Signed in, one book in the wishlist, empty cart, slow network (the add request delayed 400 ms).

## Steps
1. Open Wishlist.
2. Double click "Move to cart" (100 to 200 ms between clicks).

## Expected
1 copy in the cart.

## Actual
2 copies and two "Moved to cart" messages (3 of 3 with the delay; 0 of 3 without it).

## Evidence
- `out/evidence/part2/r1.txt`
- `out/evidence/part2/r1-wishlist-double.png`
- `out/evidence/runs/run7.txt`

## Red tests
- `npx playwright test tests/e2e/cart/wishlist-move.spec.ts --project=chromium --retries=0 -g "double press on a slow network"`

## Looked around
Delays 400 ms and none, pauses 100, 150, 200 ms. The button is not disabled while the move is in flight.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
