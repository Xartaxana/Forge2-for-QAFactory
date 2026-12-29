# BUG-03: Adding from a category view or from page 2+ of the catalog throws the shopper back to page 1 / All Books

**Severity:** Medium - breaks browsing; the shopper has to find their place again after every add.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. Open the home page, choose the Fantasy chip, press Add to Cart on a card.
2. Separately: go to page 2, press Add to Cart.

## Expected
The view stays as it was (it does for search, sort and price filter). Plain logic and consistency within the product.

## Actual
Fantasy (5) becomes All Books (38), URL /?category=fantasy -> /. /?page=2 -> /.

## Evidence
`out/evidence/ui-1.txt` (home-views), `out/evidence/home-category-before.png`, `out/evidence/home-category-after.png`, `out/evidence/home-page2-before.png`, `out/evidence/home-page2-after.png`; test `BUG-03` (category).

## Also (checked again after the answers)
Adding by keyboard from a card in a category view also drops the focus to the page body, as the view resets (against answer 10; `out/evidence/answers-check.txt`).
