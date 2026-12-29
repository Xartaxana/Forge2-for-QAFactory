# BUG-23: On a phone screen the "added to cart" notice covers the Cart link and its counter

- Severity: low (the product owner's severity).
- Impact: for about 3 s after each add the shopper can neither open the cart nor see the count.
- Expected, and where it comes from: Product owner: "A notice must not hide the Cart link and its counter, on a phone screen too. A bug of low severity."
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
Any book in stock, window 375 px wide, catalog open.

## Steps
1. Press Add to Cart.

## Expected
The Cart link and counter stay visible.

## Actual
The notice lies over both; uncovered after about 3.3 s.

## Evidence
- `out/evidence/part2/r1-375-notice.png`
- `out/evidence/part2/r1.txt`
- `out/evidence/runs/run7.txt`

## Red tests
- `npx playwright test tests/e2e/cart/add-from-card.spec.ts --project=chromium --retries=0 -g "does not hide the Cart link"`

## Looked around
Catalog card at 375 px. At 1280 px the Cart link is not covered. A real phone was not used.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
