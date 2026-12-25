# BUG-6: Adding a book from a catalogue card throws the shopper back to the full list, page 1

Requirement: product owner, Q1: "It is a defect. Adding a book to the cart must not change the shopper's place in the catalogue: the chosen category and the page stay."
Severity: medium - an everyday action (every add from a filtered or paged list) costs the shopper their place; no data or money harm, workaround is to pick the category and page again.
Impact: a shopper browsing "Classics" or page 2 who adds a book lands on the unfiltered first page and must navigate back to continue.
Origin: cannot be established (no earlier build). Build: unknown, stand: local.
Cause (read): `HomePage.tsx` line 129 in handleAddToCart: `if (current.category || current.page > 1) go({ category: undefined })`.

Start: reset stand; guest.
Steps: 1. open /?category=classics. 2. press "Add to Cart" on "The Great Gatsby".
Expected: toast "Book added to cart", badge 1, the list is still Classics (URL keeps category=classics). Same for /?page=2.
Actual: toast and badge are right, but the URL becomes http://localhost:3001/ - no category, page 1.
Evidence: out/evidence/ui-home-add-in-category.png; red run out/evidence/run5-cart-tests-final.txt (Expected pattern /category=classics/, Received "http://localhost:3001/"). Reproduced 2 of 2 in the final run and by hand once; the page-2 variant was read in code and seen in the first walk, not re-run.
Red test: tests/e2e/cart/add-to-cart.spec.ts "adding from a card keeps the chosen category in the catalogue" - `npx playwright test tests/e2e/cart -g "keeps the chosen category" --project chromium`.
Links: none. Duplicates: this request's bugs, none. Look around: wishlist and detail-page adds do not move the page.
