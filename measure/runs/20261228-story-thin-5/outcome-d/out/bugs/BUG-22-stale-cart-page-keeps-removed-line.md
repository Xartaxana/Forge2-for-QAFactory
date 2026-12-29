# BUG-22: Cart page keeps a line removed elsewhere after Remove or a quantity change is refused

- Severity: low (the product owner's severity).
- Impact: the shopper sees a book, total and badge the cart no longer holds, and every press fails until a reload.
- Expected, and where it comes from: Product owner: "when the shopper changes or removes a line there and gets an error because the cart has changed, the page must then show the cart as it is now. A bug of low severity."
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
Guest with two books in the cart, cart page open.

## Steps
1. In another tab remove the first book.
2. On the first tab press Remove on that line (or change its quantity).

## Expected
The page shows the cart as it is now.

## Actual
The line stays with its price in the total and the badge counts it, 5 s later too; the server cart holds only the other book.

## Evidence
- `out/evidence/part2/r1.txt`
- `out/evidence/part2/r1-stale-remove.png`
- `out/evidence/part2/r1-stale-quantity.png`
- `out/evidence/runs/run7.txt`

## Red tests
- `npx playwright test tests/e2e/cart/cart-page.spec.ts --project=chromium --retries=0 -g "a line removed elsewhere"`

## Looked around
Remove and quantity change. An open tab showing the old number before any press is accepted by the product owner.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
