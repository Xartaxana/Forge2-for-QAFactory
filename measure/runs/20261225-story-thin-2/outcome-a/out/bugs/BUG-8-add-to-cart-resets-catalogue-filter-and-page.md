# BUG-8: Adding a book from a catalogue card resets the chosen category and page
Severity: minor - nothing is lost, the person must find their place again.
Expectation (product owner, answer:r-xxxxxxxx/1, reply 3): "Adding a book to the cart must not change the shopper's place in the catalogue: the chosen category and the page stay."
Start: guest, home page.
Steps: 1. Open /?category=classics&page=1 (or page 2 of the list). 2. Press Add to Cart on a card.
Expected: same URL and list. Actual: URL becomes http://localhost:3001/ (all books, page 1); toast and badge 1 are right. Reproduced 1/1 by hand-timed script click, and the code line is deliberate: HomePage.tsx `if (current.category || current.page > 1) go({ category: undefined })`.
Evidence: out/evidence/ui-observations.md (item 2). Red test: none (UI walk). Origin: cannot be established. Duplicates: none.
