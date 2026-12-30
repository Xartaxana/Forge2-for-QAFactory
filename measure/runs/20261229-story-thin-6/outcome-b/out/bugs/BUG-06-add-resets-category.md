# BUG-06: Adding from a category or a later page throws the shopper back to the unfiltered first page

Severity: minor: nothing lost in the cart, the shopper can navigate back, but it happens on every such add
Expected, source: plain logic; search, sort and author filter are kept after the same action.
Impact: the shopper loses their place while collecting books.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local, seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no second person or stand).
Origin: not established (one commit of history, no earlier build).

Start: guest on the catalog.

Steps:
1. Choose the category chip Classics (and/or go to page 2).
2. Press Add to Cart on any card.

Expected: same list and page, book added.
Fact: the list becomes "All Books (38)" page 1.
Breaks at: step 2; without category and on page 1 nothing changes.
Evidence: out/evidence/ui-walk-1.txt (## homefilter), filter-before-add.png, filter-after-add.png
Red test: tests/e2e/cart/add-to-cart.spec.ts "adding from a category keeps the shopper in that category"
Links and look around: Checked: category, page 2, both, search, sort, author.
Code place: HomePage.tsx: `if (current.category || current.page > 1) go({ category: undefined })`
