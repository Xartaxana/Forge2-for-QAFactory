# Adding from a catalog card throws the shopper back to the start of the catalog

Severity: major: happens on every add while in a category or past page 1; the place must be found again.
Impact: Shoppers lose their place each time.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: Catalog with a category chosen, or on page 2.
Steps:
1. Press Add to Cart on a card.

Expected: product owner's answer (question 2): adding does not change the category or page.
Actual: ?category=classics and ?page=2 become /; ?query=a&page=2 loses the page.

Evidence: out/evidence/explore/run-all-2.txt, out/evidence/explore/catalog-category-after.png
Red test: tests/e2e/cart/add-to-cart.spec.ts. Command: npx playwright test tests/e2e/cart/add-to-cart.spec.ts -g "" --project=chromium --retries=0
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
