# Catalogue: Add to Cart on a card in a category or on page 2+ sends the shopper back to All Books page 1

Status: draft for the person (nothing filed)
Severity: medium: every add made after choosing a category or going past page 1 loses the shopper's place (high probability), the harm is only lost place and extra clicks
Impact: A shopper who filtered to a category or paged to page 2 and adds a book is thrown back to the unfiltered first page and must find the category/page again before adding the next book.
Requirement and source: product owner's answer 4 (out/questions.md): "It is a defect. Adding a book to the cart must not change the shopper's place in the catalogue: the chosen category and the page stay."
Build and stand: Next.js buildId alnxZD0cg8VnGQiJxBjwf (home page payload; the product names no version), stand local http://localhost:3001
Origin: Cannot be established whether it is older than the story: both repositories hold one commit, so there is no older build to run.
Start: stand after `bash ../reset-stand.sh`, seeded data (38 books, '1984' id 3 stock 15), guest or the seeded regular user as the steps say.

Steps: 1. Open /?category=classics (or /?page=2, or /?page=2&sort=price_asc). 2. Click Add to Cart on a card. 3. Read the address and the listed books.

Expected: as the requirement says above.
Fact: Address goes to / (category and page dropped; page 2 of a sorted list goes to /?sort=price_asc, page 1); the list shows All Books (38) page 1. Search and sort-only lists keep their address.
Repro: By hand (out/evidence/manual/chk5-18-31-39-45-27-29-48-43-53-walk.txt, CHK-43 five cells before/after) and by test (out/evidence/run-e2e-card-guest-1.txt, out/evidence/run-g1-full-1.txt: CHK-42 category, page 2, page 2 sorted red; search and sort-only green as controls). Code place (read after): src/components/pages/HomePage.tsx:129 if (current.category || current.page > 1) go({ category: undefined }) - go() deletes page unless keepPage.
Evidence: out/evidence/run-e2e-card-guest-1.txt, out/evidence/run-g1-full-1.txt, out/evidence/manual/chk5-18-31-39-45-27-29-48-43-53-walk.txt
Red test: CHK-42 rows 'category', 'page 2', 'page 2 of a sorted list' in tests/e2e/cart/add-from-card.spec.ts (out/evidence/run-e2e-card-guest-1.txt, out/evidence/run-g1-full-1.txt). Command: npx playwright test tests/e2e/cart/add-from-card.spec.ts --project chromium --retries 0 --grep "CHK-42"
Manifestations: add from ?category=classics -> /; add from ?page=2 -> /; add from ?page=2&sort=price_asc -> /?sort=price_asc (page 1)
Looked around: Neighbours: search (?query=) and sort-only keep the place (green controls); the book page and wishlist have no catalogue place. One handler (HomePage.handleAddToCart).
Seen by: this run only (the same stand twice is not a second reading).
