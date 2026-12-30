# Home catalogue: "Add to Cart" on a card sends the shopper back to All Books, page 1

Status: draft, not filed. Build: Next.js buildId alnxZD0cg8VnGQiJxBjwf.

## Steps
Start: guest on the home page.
1. Choose category Poetry (or go to page 2 of All Books).
2. Press "Add to Cart" on a card.
## Expected
The chosen category and page stay; only the cart changes. Source: the product owner's answer (question 5: "It is a defect. Adding a book to the cart must not change the shopper's place in the catalogue: the chosen category and the page stay.").
## Actual
The book is added (toast, badge 1) but the list jumps to All Books page 1 (category chip not pressed, no `category`/`page` in the URL, other books shown). Cause (code): HomePage.tsx handleAddToCart calls `go({ category: undefined })` when a category or page > 1 is set, on purpose. Search, sort, author and price states were not tested here (the search and sort tests passed in the same run).
## Evidence
`evidence/runs/run-all-2.txt` failures 11 and 12; screenshots `evidence/p/after-add-filter.png`, `evidence/manual/chk9-poetry-after.png`.
Red tests: tests/e2e/cart/add-to-cart-guest.spec.ts "add from a card in category Poetry keeps the category and the list" and "add from a card on page 2 keeps page 2 and the list".

## Record
Severity: low. No data is lost; the shopper loses place in the catalogue after every add in a filtered or paged list, which is annoying for someone adding several books.
Impact: card add only; the book page add and wishlist do not touch the list.
Origin: unknown: the merge history is not in the folders (one commit), so the introducing change is not known.
Reproduced: always; confirmed: repeated.
Manifestations: category Poetry reset; page 2 reset to page 1.
Duplicates: none: no bug is filed yet; the person files them.
Look around: Search text and sort order tests pass (kept). Code: HomePage handleAddToCart calls go({category: undefined}) on purpose.
Evidence copies (this report's folder): out/evidence/probes/after-add-filter.png, out/evidence/manual/chk9-poetry-after.png, out/evidence/runs/run-all-2.txt.

Nobody outside this run has read this draft; nothing is filed. The person files it.
