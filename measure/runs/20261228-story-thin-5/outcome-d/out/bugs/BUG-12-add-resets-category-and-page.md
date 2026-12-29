# BUG-12: Adding from the catalog drops the chosen category and returns to page 1

- Severity: minor: happens on every add in a category or past page 1; the shopper can choose it again.
- Impact: the shopper loses their place after each add.
- Expected, and where it comes from: Product owner: adding to the cart does not reset what the shopper was looking at: filters, category, sort and catalog page.
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
The catalog with a category chosen.

## Steps
1. Press Add to Cart on any card.

## Expected
The same category, sort, filters and page.

## Actual
The category is removed (Classics 14 books becomes All Books); on page 2 the list jumps to page 1.

Reproduced: Fails in every full run of the suite (run4) and in the scripted look.

## Manifestations
- Category.
- Page 2.

## Evidence
- `out/evidence/part1/p1-category-after-add.png`
- `out/evidence/part1/p1-page2-after-add.png`
- `out/evidence/runs/run4.txt`

## Red tests
- `npx playwright test tests/e2e/cart/add-from-card.spec.ts --project=chromium --retries=0 -g "card add keeps the category, sort and filters"`

## Looked around
Search text stays.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
