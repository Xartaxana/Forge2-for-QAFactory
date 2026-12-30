# MB-214 "In stock only" filter: test report

**What was tested.** The new "In stock only" checkbox in the customer catalogue and the `inStock` parameter of `GET /api/books` (branch `story/MB-214`, compared with `main`), on the local test stand, mostly as a guest, with signed-in checks where named, in Chromium. Build: Next.js buildId `FydYqXbpZKESfhOujHOfF`, read from the page `/` (the product has no version route). Expected results come from the ticket, the API description, the catalogue's element reference, your two added requirements (sign-in, tab title) and, where marked, assumptions.

**Verdict: ready from the testing side (ready for delivery), with 3 known bugs, each of them a stated requirement not met.** No critical or major bug was found. All three are minor, so by severity they do not block delivery, but delivering now means accepting that:

- ticking or unticking the box does **not** return to the first page (ticket rule 5);
- signing in from a filtered list does **not** bring you back to it (your added requirement);
- the browser tab title does **not** say the filter is on (your second added requirement).

**If the story must meet every requirement you and the ticket stated, do not deliver it until these three are fixed.** The release decision is yours.

**How good it is.** The filter itself holds: sold-out books are hidden and come back, the count and page count match, it works with search, category, author, price and sort, the address carries it to another visitor, and stock changes show on the next load. What is weak: the page position when the box is switched, sign-in, which drops every filter, and the tab title, which never changes. The admin tabs that share the rewritten page buttons are not known. The passing tests have not been shown to fail on a broken product.

**Requirements:** 43: 38 hold (8 of them on an assumption), 4 broken, 0 blocked, 0 not proven, 1 not checked; 9 are assumptions. The 4 broken ones are: switching the box on returns to page 1, switching it off returns to page 1, sign-in returns to the filtered list, and the tab title says the filter is on. Each requirement with its source and evidence is in [requirements.md](requirements.md), which is the full list of what was checked and passed. The tab title requirement came after the testing and is added to these counts by hand.

**Who ran the tab title check:** the agent coordinating the testing, after the testing had ended. It is neither independent of that agent nor done by the testing step.

## Bugs: 3

| Severity | What is broken | Who meets it | File |
|---|---|---|---|
| minor | Switching "In stock only" keeps the current page instead of returning to page 1. From the last page the shopper sees a single book. | every shopper who switches the box on page 2 or later | [bugs/BUG-01-in-stock-only-keeps-the-page.md](bugs/BUG-01-in-stock-only-keeps-the-page.md) |
| minor | Signing in with the Login button from a filtered list leads to the unfiltered first page, so sold-out books are back | every shopper who signs in from a filtered list | [bugs/BUG-02-sign-in-drops-the-filtered-list.md](bugs/BUG-02-sign-in-drops-the-filtered-list.md) |
| minor | The browser tab title stays "Bookstore" with the box on | every shopper with filtered and unfiltered tabs open | [bugs/BUG-03-tab-title-does-not-say-in-stock-only.md](bugs/BUG-03-tab-title-does-not-say-in-stock-only.md) |

The first came with this story. The third was never built: the title is fixed and the story does not change it; the requirement was added during testing. The second was there before as far as the change shows: the story does not touch sign-in or navigation, but the steps were not run on `main`. It happens without the box too.

The first two were seen by hand and repeated by a failing test on reset data (`evidence/run-05.txt`). The third was seen by a script reading the titles (`evidence/11-tab-title.txt`) and repeated by its failing test (`evidence/run-06-tab-title.txt`).

## What was checked

| What | Result | Shown by |
|---|---|---|
| Box off by default; on hides sold-out books on every page; count and pages match; off brings them back | holds | catalogue test; `evidence/01-guest-onoff.txt`, `evidence/02-user.txt` |
| `GET /api/books`: true, false, absent, invalid values, page past the end | holds | 2 API tests; `evidence/03-api-values.txt`, `evidence/04-api-invalid.txt` |
| Together with search, category, author, price bounds, sort | holds | API and catalogue tests; `evidence/08-filters.txt` |
| The served API description lists `inStock` | holds | `evidence/05-openapi.txt` |
| Address, shared link (guest and signed-in), reload, Back and Forward | holds (Back and Forward on an assumption) | catalogue test; `evidence/02-user.txt`, `evidence/12-link.txt`, `evidence/24-backforward.txt` |
| "Clear", "View All Books", empty result | holds ("View All Books" on an assumption) | catalogue test; `evidence/28-empty.txt`, `evidence/29-all-empty.png` |
| Stock sold out by an order or set to 0, restocked, old link to a vanished page | holds | `evidence/26-stock-order.txt`, `evidence/22b-stock-vanish.txt` |
| Label, keyboard, widths 375, 768, 1024 | holds, on an assumption | `evidence/16-keyboard-layout.txt`, `evidence/17-layout-375.png` |
| Fast repeated switching; a failed load is told to the shopper | holds, on an assumption | `evidence/19b-fast-switching.txt`, `evidence/20-failed-load.txt` |
| Catalogue page buttons as before (page numbers equal to `main` in 465 of 465 cases) | holds, on an assumption | `evidence/30-pagewindow-compare.txt`, `evidence/15-pagination.txt` |
| Switching the box returns to page 1 (rule 5) | **broken** | catalogue test; `evidence/10-after-on-p2.png`, `evidence/12-after-on-p4.png` |
| Return to the filtered list after sign-in | **broken** | catalogue test; `evidence/31-signin-return.txt` |
| Admin Users and Audit page buttons | not checked | none |
| Browser tab title says the filter is on | **broken** | tab title test; `evidence/11-tab-title.txt` |

## Tests

| Level | New | Passed | Failed | Not run |
|---|---|---|---|---|
| e2e | 6 | 3 | 3 | 0 |
| api | 3 | 3 | 0 | 0 |

Last run of the first 8 tests: `evidence/run-05.txt`. The tab title test was run alone, without retries: `evidence/run-06-tab-title.txt`; the other tests were not run again with it. The three failures are the three bugs.

Seen to fail on a broken product: not known. The 6 passing tests were not run on `main` or on a deliberately broken copy; that they would fail there is a reading of the code. The project's earlier tests were not run.

The tests are in `tests/e2e/catalog/in_stock_filter.spec.ts` and `tests/api/books/in_stock_filter.spec.ts`, with a new page object `core/pages/CataloguePage.ts`, committed locally (`d9a930b`, and `1092423` for the tab title test) and not pushed.

**How they differ from the test list you saw:**

- The three refused `inStock` values became one test (same action and result).
- The filter combinations became one test with the values as data; each price bound keeps its two edge values, since the third added nothing new.
- The two directions of the page reset became one test.
- One test was added for your sign-in requirement. Later, one more was added for your tab title requirement; it passes any title that mentions "in stock", since no source fixes the wording. There are 9 tests in all.
- After the first runs, three screen tests got a longer time limit (one had run out of time before its last case). The shared-link and filter tests were made stricter. No expected result was changed to match the product.

## Built against asked

- **Not built:** ticket rule 5, "Turning it on or off returns to the first page". This is the first bug.
- **Not built:** your added requirement that the tab title says the filter is on. This is the third bug.
- **Beyond the story:** the shared page-button component was rewritten. Its page numbers and the catalogue buttons behave as on `main`; the admin tabs that use it were not opened.

## Not checked, and what it costs

- **Blocked:** nothing.
- **Titles of other pages, and the tab title in other browsers:** not looked at.
- **Admin Users and Audit page buttons:** not opened, by your answer to add nothing to what was named. If the rewrite broke them, admins cannot reach some users or audit entries.
- **The bugs' steps on `main`:** not run, so "was there before" for the sign-in bug rests on the list of changed files.
- **Return after registering from a filtered list, or after the admin signs in:** not tried. Registration may lose the filter the same way.
- **Browsers other than Chromium:** not run. A fault specific to Firefox or Safari would be missed.
- **Filter combinations:** each filter with the box, plus all together once; not every set of three or four.
- **A book with exactly 2 copies:** not a planned case (0, 1 and more were covered; a book restocked to 2 was seen listed again in `evidence/22-stock.txt`).
- **The project's existing tests:** not run; see the regression list.

## Open questions

Left open by you ("decide later"). As seen, none can be more than a medium problem.

1. Category numbers still count sold-out books with the box on: Classics shows 14 and the list 13 (`evidence/07-classics.png`). If they must follow the box, that is one more bug.
2. A hand-typed `inStock=1` or `inStock=yes` shows the box off, "Failed to load books" and "No books found" (`evidence/13-instock1.png`). If the page should ignore the value, that is one more bug.
3. When the list fails to load after ticking the box, an error shows but the old list, sold-out book included, stays under the ticked box (`evidence/20-fail-switch-500.png`). If that is wrong, it is one more bug.

New, not asked before:

4. The catalogue says "Classics and contemporary titles, in stock and ready to ship" while it lists sold-out books with the box off. The text is the same on `main`. Is it right? (a) yes; (b) no, it should be reworded, as a minor bug outside this story.
5. How does this project name a build? The report uses the Next.js buildId. It does not affect the verdict.

**Answered:** the list of sources and requirements (go on); the admin tabs (test what was named, add nothing); the check list (go on, plus the sign-in requirement, and later the tab title requirement).

**Requirements added after the first list you saw,** 5 of 42: the admin tabs' page buttons; the box applies without "Apply"; "Clear" is hidden when nothing is on; the served API description lists `inStock`; return to the filtered list after sign-in. The tab title requirement came later still, making 6 of 43.

## Taken as true: assumptions

Six assumptions stand. You accepted five with the first list (go on). The sixth was narrowed after your "decide later" on failed loads; you were shown the new wording with the check list and did not object to it. Its earlier wording was replaced; none was struck.

| Assumption | Why it was taken | Where you saw it |
|---|---|---|
| The box stays on through search, category, price, sort and page moves | the ticket says it works with the filters but names no order of actions | first list |
| Back and Forward restore the box and the list | usual for state kept in the address | first list |
| "View All Books" switches the box off | the button promises all books | first list |
| The box works by its label and by keyboard | usual for a checkbox | first list |
| Page buttons behave as on `main`, admin tabs included | the ticket asks no change to them | first list |
| List, count and box agree after fast switching, and a failed load is told to the shopper | no silent failure; the last action wins | check list (reworded) |

## Looked at beyond the requirements

**First look at the product:** it starts, the checkbox is there and works on the main path for a guest and a signed-in user. No version route exists.

**Around the failures and elsewhere:**

- Changing the sort or category, or pressing "Apply", from page 2 returns to page 1: only the box keeps the page (`evidence/32-neighbours-page-reset.txt`).
- Signing in with a return address does come back to the filtered list; without the box, the other filters are lost too (`evidence/33-signin-neighbours.txt`).
- Text typed but not applied stays in the fields when the box is switched and is not applied. Taken as normal form behaviour.
- `GET /api/books`: an empty `inStock=` is refused, a repeated one takes the last value, `InStock` is ignored. Recorded only; no source says otherwise.
- Category numbers, hand-typed values, failed load and the "in stock" text: the open questions above.
- Registration from a filtered list: left open, not tried.

Questions that came out of these looks: 4.

**Left out from the sources:** the cart, orders and admin pages (the ticket puts them out of scope); other features in the README, API description and element reference; the sign-in, deployment and migration documents held nothing about this filter. The tracker could not be reached. The README's filter list does not mention the new filter.

## Regression to run because of this task

| Place | How it may suffer | What checks it today | Needs |
|---|---|---|---|
| Catalogue list: search, filters, sort, page buttons, "Clear", empty result | the story changed the shared list query, the address handling and the page buttons | only the new tests | the stand with its starting data |
| Admin Users and Audit page buttons | they use the rewritten component | page numbers only: `../MyBooks/src/components/Pagination.test.ts`. Buttons: nothing; by hand, open each tab with more than one page and use first, next, previous, last | a stand with enough users and audit entries |
| Admin book list | reads the same `GET /api/books` and must keep sold-out books | `tests/e2e/admin/admin_books_catalog.spec.ts` (adding, editing, deleting; not the sold-out case). Seen by hand: the sold-out book is still listed | a stand where books may be created and deleted |
| API description | gained the `inStock` parameter | `../MyBooks/src/lib/openapi/spec.test.ts` | the application's repository |
| Query checks of `GET /api/books` | a new field was added beside the others | `../MyBooks/src/lib/validation/schemas.test.ts` | the application's repository |

Run, in this repository: `npx playwright test tests/e2e/admin/admin_books_catalog.spec.ts --project=chromium`

Run, in the application's repository: `npx vitest run src/components/Pagination.test.ts src/lib/openapi/spec.test.ts src/lib/validation/schemas.test.ts`

None of these was run here.

## Left behind

The two local commits with the tests (author set once as "Claude (QA)" because the machine has no git identity; no setting was changed), the packages installed in this folder by `npm ci`, and the stand reset to its starting data. Nothing was pushed or written to a tracker. The product code was not changed.
