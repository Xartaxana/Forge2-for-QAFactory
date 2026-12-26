# Add to Cart -- test report

**What was tested.** Every way a book gets into the cart (catalogue card, book page with a chosen quantity, wishlist "Move to cart", the API, the guest cart that follows the shopper into an account at sign-in) and where the added item is used afterwards (cart badge, cart page and total, checkout and stock, admin changes under an open cart). Stand: the local one (http://localhost:3001). The product names no version: the only build marker is the page's internal build id `alnxZD0cg8VnGQiJxBjwf` (read from the home page, unchanged by every reseed; every result below was seen on this one build). Browser: Chromium only. Expected results come from the ticket XPANBFLFA-44, the app's README, AUTH.md and openapi.json, and the product owner's nine answers (listed below); where all of them are silent, the line says so. The ticket's 22 linked test tickets could not be read (the tracker is not reachable), so what they expect is not covered.

**Verdict: not ready from the testing side.** Because a returning shopper who signs in with a saved account cart loses every book they picked as a guest, silently (BUG-4, major). 7 bugs: 1 major, 3 medium, 3 low. Of 18 targets, 12 are clean within the boundaries below, 6 have a bug, none could not be checked at all (the gaps inside targets are listed under "Not checked"). The delivery word speaks for the testing only; the release decision stays with you. No critic has read this work.

The plain add paths work: a book added from its page, from a card, from the wishlist or through the API lands in the cart with the right price and quantity, the badge shows the number of copies, the stock limit holds (also against ten parallel adds of the last copy), carts of different owners stay apart, the guest cart survives a reload and a new tab, and an order made from the cart lowers the stock and empties the cart. What is broken sits at the edges: sign-in with a non-empty account cart, the typed quantity fields, the catalogue place after an add, and two messages.

## Bugs -- 7

| No | Severity | What is broken | Who meets it | File |
|---|---|---|---|---|
| BUG-4 | major | Sign-in: guest cart books are lost when the account cart already holds other books | every returning shopper with a saved cart who picked books as a guest | out/bugs/BUG-4-merge-drops-guest-books-when-account-cart-not-empty.md |
| BUG-1 | medium | Book page: the quantity field rewrites what is typed, so 0, empty and abc add one copy and -2 adds 12 | anyone typing the quantity | out/bugs/BUG-1-detail-quantity-field-rewrites-typed-value.md |
| BUG-2 | medium | Catalogue: Add to Cart on a card in a category or on page 2+ sends the shopper back to All Books page 1 | anyone adding from a category or a later page | out/bugs/BUG-2-catalogue-add-loses-category-and-page.md |
| BUG-3 | medium | Cart page: typing a quantity of two digits ends at 1 because the page reloads after every key | anyone who types a quantity above 9 in the cart | out/bugs/BUG-3-cart-page-quantity-field-loses-focus.md |
| BUG-5 | low | Sign-in: "Successfully logged in!" is shown and the guest cart is lost when the cart merge call fails (the failure was injected in the browser) | a shopper at the moment the server fails | out/bugs/BUG-5-login-says-success-when-cart-merge-fails.md |
| BUG-6 | low | Book page: the "Only N in stock" refusal disappears after 0.5 s, too short to read | anyone asking for more than the stock | out/bugs/BUG-6-stock-refusal-toast-vanishes-after-half-a-second.md |
| BUG-7 | low | Checkout: after the stock fell under a cart line the refusal names the book but not how many remain, over an empty Order Summary | a shopper whose cart line exceeds a reduced stock | out/bugs/BUG-7-checkout-stock-refusal-does-not-say-how-many-remain.md |

Each file holds steps from a stated start, the expectation with its source, the fact, the evidence and the red test. All seven are drafts: nothing is filed, you file them. Origin of each: cannot be established, both repositories hold a single commit, so there is no older build to compare. Each was seen on this stand only (same stand, repeated; nobody else has reproduced it). BUG-6 has no automated test: no source gives a minimum time on screen. BUG-5 depends on a failing merge call, which was injected in the browser, not made by a real server fault.

## What was checked

| Requirement | What was tried | Result | Shown by |
|---|---|---|---|
| Add from the book page: right price, quantity 1 (ticket scenario 1) | guest, signed-in user and admin; card and book page | proven | tests/e2e/cart/add-from-detail.spec.ts, tests/e2e/cart/account-cart.spec.ts, tests/api/cart/add-to-cart.spec.ts; out/evidence/manual/chk9-16-walk.txt |
| Out of stock is not added (ticket scenario 2) | card, book page, API, and a book that falls to 0 while in a cart | proven against the product owner's answer 1 (a disabled "Out of Stock" button is correct; the ticket's click-then-message cannot happen); the API answers 400 OUT_OF_STOCK | tests/e2e/cart/add-from-card.spec.ts, add-from-detail.spec.ts, tests/api/cart/add-to-cart.spec.ts |
| Quantity 3 gives 3 and the subtotal (ticket scenario 3) | keyed on the page, read on the cart page and in the API total | proven | tests/e2e/cart/add-from-detail.spec.ts |
| Cart price follows the book's current price | admin changes the price under an open cart; cart, total and checkout quote read | proven against answer 2 | tests/api/cart/account-cart.spec.ts; out/evidence/manual-g2/chk50-55-walk.txt |
| Guest cart persists | reload, new tab, cookie removed (empty), second browser (empty) | proven; closing the whole browser and reopening was not walked | tests/e2e/cart/guest-cart.spec.ts; out/evidence/manual/chk5-18-31-39-45-27-29-48-43-53-walk.txt |
| Adding the same book again adds to its line, not above stock | card, page, wishlist, API; sum at the stock limit | proven | tests/api/cart/add-to-cart.spec.ts, tests/e2e/cart/add-from-card.spec.ts |
| Two adds at once do not oversell or double a line | 10 parallel calls on the last copy (the test repeated 10 times, 20 of 20 green), 6 parallel on stock 7; by hand a double click and two tabs | proven; the second tab's badge stays stale after a refused add (see open observations) | tests/api/cart/add-to-cart.spec.ts; out/evidence/run-api-race-repeat.txt |
| Quantity must be a whole number from 1 to the stock, at most 999 | API: 0, -1, 1.5, "2", null, 1000; page: 0, empty, -2, 1.5, abc, stock, stock+1, 999, 1000 | broken on the page: BUG-1 (typed values rewritten) and BUG-6 (refusal unreadable); API clean | out/evidence/run-g1-full-1.txt; out/evidence/manual/chk4-walk.txt |
| A book that does not exist is refused | bookId 0, -1, 1.5, "abc", missing, 99999 | proven | tests/api/cart/add-to-cart.spec.ts |
| All ways in give the same result | card, page, wishlist "Move to cart" (also for a book already in the cart: one more copy, answer 9), API; the related-books block has no add control | proven | tests/e2e/cart/account-cart.spec.ts, add-from-detail.spec.ts; out/evidence/manual-g2/chk33-56-walk.txt |
| The badge shows the total number of copies (answer 8) | after add, reload, sign-in, sign-out | proven | tests/e2e/cart/guest-cart.spec.ts; out/evidence/manual/chk45-1-guest.png |
| Guest cart follows the shopper at sign-in | empty account cart; same book in both (larger wins, both directions); quantity above stock (capped); stock 0 (dropped); account cart with other books; the merge call failing | broken: BUG-4 (other books in the account cart), BUG-5 (merge call fails); the other four branches are clean | tests/e2e/cart/account-cart.spec.ts; out/evidence/run-g2-e2e-2.txt |
| Guest, user, admin and unconfirmed-email account can fill a cart | each role added; the unconfirmed account fills a cart and is refused an order (403, checkout page banner) | proven | tests/api/cart/account-cart.spec.ts; out/evidence/manual-g2/chk41-walk.txt |
| A cart belongs to one owner | another guest's and the user's line id used with PUT and DELETE; each role's cart and total | proven: refused, nothing changed | tests/api/cart/cart-owner.spec.ts, tests/api/cart/account-cart.spec.ts |
| A failed add is not shown as success; cart and badge stay | add answered 500 on the page, card and wishlist; bad JSON, wrong content type | proven for adds (the wording is the server's raw "Internal server error"); broken for the merge at sign-in: BUG-5 | out/evidence/manual/chk5-18-31-39-45-27-29-48-43-53-walk.txt; out/evidence/manual-g2/chk33-56-walk.txt |
| Cart page, quantity edit and checkout use the cart as it is | subtotals and total against the API total; PUT limits; order lowers stock and empties the cart; stock cut under a cart line | broken: BUG-3 (typing two digits), BUG-7 (refusal lacks the remaining count); the rest is clean | tests/e2e/cart/guest-cart.spec.ts, account-cart.spec.ts; out/evidence/manual-g2/chk50-55-walk.txt |
| After an add the shopper keeps the catalogue place (answer 4) | add from a category, a search, a sort, page 2, page 2 of a sorted list | broken: BUG-2 for category, page 2 and page 2 of a sorted list; search and sort-only keep their place | tests/e2e/cart/add-from-card.spec.ts; out/evidence/run-e2e-card-guest-1.txt |
| What the 22 linked test tickets expect | not read: the tracker is not reachable from the stand | not proven | -- |

## Tests

All 72 tests are new, written in this request, committed locally on `main` (three commits, nothing pushed). No existing test was changed. All runs finished; none was cut. Nothing was run on Firefox or WebKit.

| Level | New | Existing | Passed | Failed | Not run |
|---|---|---|---|---|---|
| api | 33 | 0 | 33 | 0 | 0 |
| e2e | 39 | 0 | 29 | 10 | 0 |

The 10 failed tests are new tests that fail because the product is wrong; none is marked as a known fault:
- book page quantity 0, -1, 1.5 typed is refused with a message and nothing is added (3 tests) -- BUG-1
- adding from a category, from page 2 and from page 2 of a sorted list keeps the URL and the listed books (3 tests) -- BUG-2
- typing 12 key by key into a cart line ends with quantity 12 (1 test) -- BUG-3
- an account cart that holds other books keeps them and also receives the guest books (1 test) -- BUG-4
- when the merge fails at sign-in the guest books are not lost without a word (1 test) -- BUG-5
- checkout after the stock fell below the cart quantity names the short book and how many copies remain (1 test) -- BUG-7

The passing tests were shown to catch a failure: the same specs go red on exactly these defects while their neighbours (the API refusing 0 and -1, the search and sort-only lists, the other merge branches) stay green in the same files. Run outputs: out/evidence/run-api-1.txt, run-api-owner-1.txt, run-g1-full-1.txt (51 tests: 45 passed, 6 failed), run-g2-api-2.txt (6 passed), run-g2-e2e-2.txt (11 tests: 10 passed, 1 failed), run-reds-chk33-1.txt (2 passed), run-reds-chk36-50-1.txt (2 failed). Totals are counted from the test list of the seven spec files (72) and the latest result of each test. Hand-walked checks, with screenshots and measured values, are under out/evidence/manual and out/evidence/manual-g2; their steps are in out/evidence/g1-manual-cases.md and g2-manual-cases.md.

## Not checked, and left with you

The plan was not compared with the change: the developers' change could not be read. Tried: the history of the application and of this repository (one commit each, no second end to compare), no review tool or branch for the merge, the tracker is not reachable. The checks come from the sources and the product as it stands.

1. The 22 linked test tickets of the story (XPANBFLFA-141..167): not read, so any expectation only they hold is unchecked. To check: open them in the tracker and compare. Answer wanted: send me their expected results / accept the risk.
2. Other browsers: only Chromium was run. A different behaviour of the quantity fields or toasts in Firefox or WebKit would be missed. Answer wanted: run the new specs there (`npx playwright test tests/e2e/cart tests/api/cart`) / accept the risk.
3. Parts of targets not walked: closing the whole browser and reopening for the guest cart; two tabs of one signed-in account; the admin's own catalogue form (price and stock edits were made by API calls); a wishlist delete failing after a successful add (the page would drop the item from the list while the server keeps it); a real server fault at the merge call (only injected). By hand: for the last one, make the merge call fail on a stand where that can be done and sign in with a guest cart. Answer wanted: check now / accept the risk.
4. A mobile browser and a real phone: not tried; the product has no separate mobile surface.

What the plan chose not to check and you approved: nothing was waived.

## Open observations and assumptions

- A book that falls to stock 0 stays in the cart with no warning on the cart page, and a line above the stock shows no warning and an enabled checkout button; the product owner's answer 7 says that is no bug by itself when checkout shows the reason clearly. Checkout does show the refusal, but incompletely (BUG-7).
- After a refused add in a second tab, that tab's badge stays at "none" while the cart holds the copy placed in the first tab; it refreshes on a reload. Not judged a bug, asked below.
- Errors from the server are shown as its own words ("Internal server error"), readable for 4 s but not written for a shopper. Not judged a bug.
- The cart page has no "Clear cart" control; clearing exists only in the API.
- BUG-3 rests on plain logic (a number field keeps what is typed), and BUG-5 and BUG-6 on the rules confirmed in answer 5 plus plain logic; for these three no written source names the exact behaviour. BUG-6 is the one most open to being called acceptable, so it is asked below.
- Taken as true without your word: nothing else.
- Left on the stand: test accounts named e2e-g2-*, their orders, and changed carts, prices and stocks stay until a reseed (`bash ../reset-stand.sh`); no delete call exists for them. The stand was reseeded before the runs and the product was never changed.

## Questions for the product owner

Answered (the questions are kept in out/questions.md):
1. Out of stock: the disabled "Out of Stock" button is correct. 2. A changed book price changes the price in carts. 3. At sign-in both books stay; the same book takes the larger quantity; a vanishing guest book is a bug. 4. Adding must not change the catalogue category and page. 5. Four norms confirmed: no oversell or doubled line on parallel adds; each owner sees only their own cart; a failed add is never shown as success; a failed "Move to cart" leaves the book in the wishlist. 6. Quantity 0, -1, 1.5 or "abc" on the book page must be refused with a clear message; the limit is 1 to the stock, at most 999. 7. At checkout the shopper must clearly see which book is short and how many remain. 8. The badge shows the total number of copies. 9. "Move to cart" is an ordinary add of one copy under the same stock rule, so a book already in the cart grows by one.

Still open:
1. The refusal "Only 15 in stock" on the book page stays on screen 0.5 s (3 s for a success, 4 s for the 999 refusal). Was: nothing says how long. Is: 0.5 s. (a) Fine, nothing changes: BUG-6 is dropped. (b) It must stay readable: BUG-6 stays as a low bug. Waits for: the product owner.
2. A second tab of the same guest keeps showing the badge "none" after a refused add until it is reloaded. Was: not described. Is: stale until reload. (a) Acceptable: nothing changes. (b) The badge must follow the cart: a new low bug. Waits for: the product owner.
3. How does your project name a build under test (a version, a commit, a tag)? The stand shows only an internal build id. Until you say, reports cite that id. Waits for: the product owner.

## Regression tests to run because of this task

No change was under test that could be read, so these are the working places that share data or code with what was tested. None of the existing tests below was run in this request, so their present state is unknown.

| Place | How it may suffer | What checks it today | Needs |
|---|---|---|---|
| Sign-in and the guest-cart merge (the login page calls the merge) | the same code path as BUG-4 and BUG-5; a change to it can lose a cart | tests/e2e/auth/login.spec.ts signs in but looks at no cart, so a lost cart is not caught; the new cart specs are the real guard | the local stand |
| Admin edits of book price and stock | they reach carts, the cart total and the checkout quote | tests/e2e/admin/admin_books_catalog.spec.ts edits a book but looks at no cart; the new tests are the guard | the local stand |
| Cart rules, prices and request validation of the app | the rules the add path calls | the app's own unit tests ../MyBooks/src/lib/cartRules.test.ts, ../MyBooks/src/lib/pricing.test.ts, ../MyBooks/src/lib/routes.test.ts, ../MyBooks/src/lib/openapi/spec.test.ts, ../MyBooks/src/lib/validation/schemas.test.ts | no stand |
| Cart badge on every page | one component read by every page | nothing existing; by hand: add a book, open three pages, read the badge | the local stand |
| Checkout, orders and stock reduction | they read the cart as added | nothing existing; only the new tests | the local stand |

Run: `npx playwright test tests/e2e/auth/login.spec.ts tests/e2e/admin/admin_books_catalog.spec.ts --project chromium`; in `../MyBooks`: `npx vitest run src/lib`.

## Where to look

- out/bugs/ -- the seven bug files; out/evidence/ -- run outputs, hand-walk records, screenshots, the hand-walk case files; out/questions.md -- the questions, answered and open.
- tests/api/cart/ and tests/e2e/cart/ -- the 72 new tests, with the page objects, fixtures and helpers they added under core/.
