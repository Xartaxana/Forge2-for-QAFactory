# BUG-18. Adding from a catalog card drops the category filter and sends a later page back to page 1

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: minor: the shopper loses their place on every such add (certain), but can choose the category or page again
Impact: Every shopper who buys from a category or from page 2 and later has to find their place again after each add; a second quick press on page 2 is lost.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. Open the home page. 2. Choose a category chip, or go to page 2. 3. Press Add to Cart on any in-stock card.

## Expected
The list stays as it was: same category, page, search and sort.
Source: README: "sorting and pages; the state is in the URL"; plain logic under the task text (the add action must not change what is browsed)

## Actual
The book is added, then the category leaves the URL (?category=fantasy -> /) and the page parameter is dropped (/?page=2 -> /); search, author, price and sort are kept. HomePage.tsx:129 does go({category: undefined}) when a category is set or page > 1.

## Reproduction
Repeated: looks, suite, hand walk. npx playwright test tests/e2e/cart/catalog-add.spec.ts -g "keeps the" --project chromium --workers=1 --retries=0
Evidence: out/evidence/look/a.log, out/evidence/run-final.txt, out/evidence/walk/w1.log, out/evidence/walk/w9.log, out/evidence/walk/w9-card-page2-before.png, out/evidence/walk/w9-card-page2-after-1.png
Red test: tests/e2e/cart/catalog-add.spec.ts :: adding from a list with a category adds that book and keeps the list

## Manifestations
- category alone (catalog-add.spec.ts, "adding from a list with a category adds that book and keeps the list")
- category with search and sort
- page 2 plain ("adding from page 2 (plain) keeps the shopper on page 2")
- page 2 with price filter and sort
- scrolled page 2: the shopper lands at the top of page 1 (hand walk)
- double click with a human pause on a page 2 card: one press of two is taken, the second lands on the search field ("a double click with a human pause on a card of page 2 loses no press")

## Look around
Search, author, price and sort alone are kept; the book page and the wishlist keep their view.
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
