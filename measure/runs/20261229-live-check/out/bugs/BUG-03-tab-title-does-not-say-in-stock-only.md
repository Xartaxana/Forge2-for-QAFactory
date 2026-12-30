# The browser tab title does not say that "In stock only" is on

**Requirement:** added by the product owner for this story: "when the filter is on, the title of the browser tab says so, so that I can tell two open tabs apart."

**Severity:** minor. Every shopper with the box on meets it; the way out is to open each tab and look at the box.

**Impact:** a shopper with a filtered and an unfiltered catalogue open sees the same title on both tabs and cannot tell them apart without opening each.

**Origin:** the behaviour was never built: the title is the fixed "Bookstore" set in `src/app/layout.tsx`, which the story does not change. The requirement was added during testing. The steps were not run on `main`.

**Build:** Next.js buildId FydYqXbpZKESfhOujHOfF (read earlier in this testing; the product has no version route). **Stand:** local, http://localhost:3001.

**Start:** a guest on the catalogue, Chromium.

**Steps**
1. Open `/` in one tab.
2. Open `/?inStock=true` in a second tab.
3. Compare the two tab titles.

**Expected:** the second tab's title says the filter is on; the first does not. No source fixes the wording.

**Actual:** both titles are "Bookstore".

**Breaks at:** step 2: with the box on, the title stays as it was.

**Ways it shows**
- Box ticked on an open catalogue: title stays "Bookstore".
- A filtered link opened: title "Bookstore".

**Evidence:** `out/evidence/11-tab-title.txt` (titles read by a script), `out/evidence/run-06-tab-title.txt`. No screenshot of the tab bar: the script runs headless and reads the title.

**Red test:** `tests/e2e/catalog/in_stock_filter.spec.ts`, "@regression the browser tab title says when "In stock only" is on":
`npx playwright test tests/e2e/catalog -g "browser tab title" --project=chromium`
The test accepts any title that mentions "in stock".

**Look around:** unticking the box and opening `/` give "Bookstore", which is right. Titles of other pages were not looked at.

**Duplicates:** the other two bugs of this story have different causes; the project's tracker was not searched: it cannot be reached from the stand.

**Who found it:** run by the agent coordinating the testing, after the testing step had ended.
