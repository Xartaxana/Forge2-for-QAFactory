# Switching "In stock only" keeps the current page instead of returning to page 1

**Requirement:** `task/MB-214.md`, rule 5: "Turning it on or off returns to the first page."

**Severity:** minor. Every shopper who ticks or unticks the box on page 2 or later meets it, every time; the way out is one click on page 1.

**Impact:** the shopper lands in the middle of the new list and misses its first books; from the last page they see a single book.

**Origin:** introduced by this change: the checkbox is new in the story (`git diff main..story/MB-214`, `src/components/pages/HomePage.tsx`).

**Build:** Next.js buildId FydYqXbpZKESfhOujHOfF (the product has no version route). **Stand:** local, http://localhost:3001, seeded data.

**Start:** seeded data (38 books, one sold out), a guest on the catalogue.

**Steps**
1. On the catalogue press page 2.
2. Tick "In stock only".

**Expected:** page 1 of the in-stock list, starting with "1984".

**Actual:** "Page 2 of 4", first book "Leaves of Grass", address `/?page=2&inStock=true`.

**Breaks at:** step 2. Changing the sort, a category or pressing Apply from page 2 returns to page 1, so only the box keeps the page.

**Where in the code:** `src/components/pages/HomePage.tsx`, the checkbox: `onChange={(e) => go({ inStock: e.target.checked ? 'true' : undefined }, true)}`; the second argument `true` means "keep the page".

**Ways it shows** (all three are checked by the test)
- Ticking on page 2: stays on page 2.
- Unticking on page 2 (`/?inStock=true&page=2`): stays on page 2 (`/?page=2`).
- Ticking on page 4, the last: "Page 4 of 4" with one book, "To Kill a Mockingbird".

**Evidence:** `out/evidence/10-after-on-p2.png`, `12-after-on-p4.png`, `09-on-from-p2.txt`, `11-off-p2-on-p4.txt`, `run-03.txt`, `32-neighbours-page-reset.txt`.

**Red test:** `tests/e2e/catalog/in_stock_filter.spec.ts`, "@regression switching "In stock only" returns to page 1":
`npx playwright test tests/e2e/catalog -g "returns to page 1" --project=chromium`

**Duplicates:** this story's other bug is a different cause; the project's tracker was not searched: it cannot be reached from the stand.
