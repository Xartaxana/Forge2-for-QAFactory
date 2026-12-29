# Adding from the catalog throws the shopper back to page 1 of all categories

Severity: minor (annoyance with a workaround; happens on every add from a category or later page)
Impact: The shopper has to find their place again after each add.
Expected, and its source: Product owner: the category and the page stay.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
The catalog with a category chosen, or on page 2.

## Steps
1. Press Add to Cart on a card.

## Actual
The address becomes / (or loses the page) and other books are shown.

## Evidence
- `out/evidence/look/t02-catalog.txt`
- `out/evidence/look/t02-cat-page2.png`
- last run of the tests: `out/evidence/runs/item13-11.txt`

## Red test
`tests/e2e/cart/guest_cart.spec.ts`: `npx playwright test tests/e2e/cart/guest_cart.spec.ts --project=chromium --workers=1 --retries=0 -g "keeps the category and the page"`

## Cause
HomePage.tsx handleAddToCart calls go({category: undefined}) when a category or page > 1 is set.

## Around it
Search and the default first page keep their place.

Duplicates: searched only among these drafts; the tracker is not reachable.
