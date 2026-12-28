# Adding from a category or a later page sends the shopper back to the first page of all books

Requirement: A catalog add keeps the shopper on the same view (same category and page)
Source: an assumption, shown to the product owner at question 1 and left standing; no document says it. The quoted sentence is the tester's wording.
Severity: minor: nothing is lost, the shopper has to find the place again after every add
Impact: Shoppers buying several books from one category lose their place each time.
Origin: cannot be established (the history holds one commit; no earlier build to compare).
Build: Next.js buildId g7T7fB8PYsX26IFukU6uW; stand: local; browser: Chromium.
Start: The catalog.

Steps:
1. Choose a category chip, or go to page 2.
2. Press Add to Cart on a card.

Expected: The same category and page.
Actual: All Books, page 1.

Evidence: out/evidence/looks/a.log, a2-after-category-add.png, a3-after-page2-add.png; run2.txt.
Red test: PLAYWRIGHT_HTML_OPEN=never npx playwright test tests/e2e/cart/add-to-cart.spec.ts --project=chromium -g "card add on"
Manifestations: Category chip; page 2.
Look around: Search, sort and author/price filter are kept.
Duplicates: searched the bugs of this work only; the tracker is not reachable.
Reproduced: by the QA agent's scripted runs only, not yet by a person.
