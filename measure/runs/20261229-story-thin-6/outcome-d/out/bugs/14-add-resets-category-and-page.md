# Adding from a category or from page 2 throws the shopper back to the first page of all books

- Severity: minor: the shopper finds the place again; it happens on every add from a category or later page.
- Impact: the shopper loses their place in the catalogue.
- Requirement: Owner: "Adding a book does not change the shopper's place in the catalogue: the category and the page stay."
- Expectation from: owner answer (question 1, 2): category and page stay
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: searched this work's 19 drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
The seeded catalogue.

## Steps
1. Open a category, or page 2 of the catalog
2. Press Add to Cart on a card

## Expected
The same category and page.

## Actual
The address becomes "/": all books, page 1.

## Breaks at
a category or page above 1 selected.

## Cause (from reading the code)
Code reading (HomePage.tsx replaces the address after an add).

## Looked around
Search, filters and sort are kept.

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/ways_in.spec.ts --project=chromium --retries=0 -g "keeps the shopper"` (tests/e2e/cart/ways_in.spec.ts "adding keeps the shopper's place in the catalog" (category, page 2))

## Evidence
- out/evidence/run-full.txt
- out/evidence/p1-card.txt
- out/evidence/p1-card-category.png
