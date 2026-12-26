# BUG-14. Add to Cart on a home card sends the shopper back to "All Books" page 1

Severity: minor - the shopper loses their place in the catalogue after every add from a filtered or later page, nothing else is lost; every shopper who filters then adds meets it.
Status: draft; the product owner confirmed the expectation (answer:r-xxxxxxxx/1). Build: the product names no build (owner: name the build by what the app answers itself; its health answer is `{"status":"ok","db":"up"}`). Stand: local.
Origin: cannot be established (one commit of history, no earlier build). Duplicates: not searched: tracker unreachable; this run's other drafts: none with the same cause.
## Expected and source
Product owner, question 5: "Adding a book to the cart must not change the shopper's place in the catalogue: the chosen category and the page stay." Code: HomePage.tsx `if (current.category || current.page > 1) go({ category: undefined })`.

## Steps (start: reset stand; guest)
1. Open the home page, choose the category Fantasy (5). 2. Press Add to Cart on the first card.

## Actual
Badge goes up, the URL becomes http://localhost:3001/ and the heading shows "All Books (38)". The same from page 2.

## Evidence
out/evidence/ui-walk-transcript.txt (W7), ui-home-filter-after-add.png. Reproduced by hand 1 time (page 2 variant in code only).
Red test: no red test written yet (e2e on the home page, to be added with the fix).
