# BUG-11: A cart line can grow past 999 copies

- Severity: minor: needs more than 999 copies in stock and in one cart, which few shoppers reach.
- Impact: a cart holds a quantity the cart page itself refuses to save; a very large order can be placed.
- Expected, and where it comes from: Product owner: "A cart line holds at most 999. A quantity outside the allowed range is refused with a clear message and the line does not change."
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
A book with stock 2000; 999 copies of it in the cart.

## Steps
1. Press Add to Cart on its card (or its page, or Move to cart in the wishlist).
2. Open Cart.

## Expected
A clear refusal; the line stays 999.

## Actual
"Book added to cart"; the line is 1000, then 1001, 1002.

Reproduced: Fails in every full run of the suite (run4) and in the scripted look.

## Manifestations
- Card, book page, wishlist: each answers success.
- POST /api/cart 999 then 1 answers 201; two adds at once on 998 give 1000.

## Evidence
- `out/evidence/part1/p6-999-cart.png`
- `out/evidence/part1/p6-more.txt`
- `out/evidence/runs/run4.txt`

## Red tests
- `npx playwright test tests/api/cart/cart-add.spec.ts --project=chromium --retries=0 -g "a cart line never passes 999 copies"`
- `npx playwright test tests/e2e/cart/add-refused.spec.ts --project=chromium --retries=0 -g "an add on a full line of 999 is refused with a message"`
- `npx playwright test tests/api/cart/cart-concurrency.spec.ts --project=chromium --retries=0 -g "two simultaneous adds on a line at 998 leave 999"`

## Looked around
A single add of 1000 and an update to 1000 are refused.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
