# BUG-8: Adding from a filtered or later catalog page throws the shopper back and drops the category

- Requirement / expectation: Plain logic: adding to the cart does not change what the shopper is browsing.
- Severity: minor: easy to restore, but happens on every such add
- Impact: The shopper loses their category and page and must find them again.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: catalog.

## Steps
1. Choose category Classics (or go to page 2).
2. Press Add to Cart on a card.

## Expected
The same list stays.

## Actual
URL /?category=classics becomes /; page 2 becomes page 1. Search text and sort are kept.

## Evidence
out/evidence/walk.txt, out/evidence/filter-before.png, out/evidence/filter-after.png

## Red test
`tests/e2e/cart/add-to-cart.spec.ts` — `npx playwright test tests/e2e/cart/add-to-cart.spec.ts -g "keeps the filter" --project chromium`

## Duplicates and links
Duplicates: the other bugs of this run have different causes; the project's tracker was not searched (not reachable).

## Look around
Code: src/components/pages/HomePage.tsx: `if (current.category || current.page > 1) go({ category: undefined })`.

Status: draft, not filed; seen only by this run.
