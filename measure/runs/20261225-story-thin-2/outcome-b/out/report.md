# Add to Cart -- test report

**What was tested.** Every way a book gets into the cart (catalogue card, book page with quantity, wishlist "Move to cart", the guest cart merged at sign-in, direct API call) and the places where the cart is used afterwards (badge, cart page, price, checkout quote, order). Checked on the local stand as a guest, a regular user and an admin, by hand in the browser, by API calls and by 75 new automated tests. The expected results come from the ticket XPANBFLFA-44 (an export, not the thing under test), the application's README, AUTH.md and openapi, plain logic, and the product owner's six answers; where nothing says, the line says so.

**Build.** The product names no build: no version page (`/api/version`, `/version` give 404), no version header. The only identifier is the Next.js build id `alnxZD0cg8VnGQiJxBjwf` read from the home page; it was the same at the start and the end of every stage, so every result below stands on that one build. How the project names a build is asked (question 5).

**Not read by anyone else.** No critic has read this work. Nobody outside this run has reproduced any bug; the person files them.

**The change could not be read.** The plan was not compared with the change: the folders hold one commit each ("prepared copy"), no branches or tags, and the ticket export names no commit or merge request. So where each bug came from (this story or earlier) is not known, and the regression list below is an estimate from the story's words.

**Verdict: not ready from the testing side.** Because a shopper who fills a cart as a guest and then signs in to an account that already holds another book loses the guest's book silently (BUG-3, major). 6 bugs: 1 major, 2 medium, 3 low. Of the 24 requirements: 6 proven, 6 broken (each with a bug), 12 not proven. Of the 18 targets: 10 clean, 7 with a bug, 1 not fully proven.

## Bugs -- 6

| No | Severity | What is broken | Who meets it | File |
|---|---|---|---|---|
| BUG-3 | major | Sign-in: the guest cart is dropped when the account already has a cart with another book (the guest's book is deleted; same-book merge works) | every returning customer who browses as a guest and then signs in | out/bugs/BUG-3-merge-drops-guest-book.md |
| BUG-1 | medium | Adds made at the same moment answer "added" (201) but are not counted (5 parallel adds: cart held 3 or 2, expected 6); two parallel first adds can give 409 or one copy. Not reproduced by hand: a double click was counted; it comes out by requests at the same instant | a shopper with two tabs or very fast clicks | out/bugs/BUG-1-parallel-adds-lost.md |
| BUG-4 | medium | Book page: quantity 0, -1, 1.5, abc or empty is silently turned into 1 and one copy is added, no message (the product owner said it must be rejected with a clear message) | every shopper who types a wrong quantity | out/bugs/BUG-4-book-page-invalid-quantity-becomes-1.md |
| BUG-2 | low | A cart line can grow past 999 copies by repeated adds (999 + 1 = 1000 accepted; one call of 1000 is refused) | only a shopper with more than 999 copies of one book in the cart, stock above 999 | out/bugs/BUG-2-line-limit-999-exceeded.md |
| BUG-5 | low | Home catalogue: Add to Cart on a card resets the category and the page to All Books page 1 (the product owner: "it is a defect") | everyone who adds from a filtered or paged list | out/bugs/BUG-5-card-add-resets-category-and-page.md |
| BUG-6 | low | Wishlist "Move to cart": nothing is shown when the request cannot reach the server (the failure was caused by aborting the request, not a real outage) | a shopper on a cut connection | out/bugs/BUG-6-wishlist-move-no-error-when-server-unreachable.md |

Each bug file holds start, steps, expectation with its source, actual, severity with its reason, origin ("unknown": no history), the red test and its command, and copies of the evidence. Every bug was seen by its finder in more than one run (record: "repeated"); BUG-1 comes out only by simultaneous requests. The root causes differ, so there are six bugs; BUG-4 shows 5 values of one cause and BUG-1 two paths of one cause.

## What was checked

Targets are the story's list of 18. Evidence is under `out/evidence/` (`runs/` run outputs, `manual/` walk log and screenshots, `probes/` first-look probes).

| Target | What was tried | Result | Shown by |
|---|---|---|---|
| 1 Card add, guest, default list | one click, double click; toast, badge, cart page, price | clean | test "a click on a catalogue card puts one copy in the cart"; manual/walk-logs.txt walk 1, probes/guest-cart.png |
| 2 Card add, signed-in user (and admin) | second click, badge follows the account cart; admin card and book page | clean | tests in add-to-cart-signed-in.spec.ts; manual/chk4-user-signed-out.png |
| 3 Book page quantity | 1, 3, stock, over stock; 0, -1, 1.5, abc, empty | BUG-4; the rest clean; refusal message stays only 0.9 s (question 2); keyed typing garbles the box (same control as BUG-4) | 5 red tests; manual/chk19-keyed.png, chk20-toast-300ms.png |
| 4 Card add in a filtered, searched, sorted list, page 2 | Poetry, page 2, search, sort | BUG-5 for category and page; search and sort keep their state; author and price filters not looked | 2 red tests, 2 green; manual/chk9-poetry-after.png |
| 5 Out-of-stock book | card and book page buttons, forced click, API, stock going to 0 after page load | clean (a disabled "Out of Stock" button is correct, product owner's answer 1) | API and e2e tests; manual/chk10-detail.png |
| 6 Same book twice | card, book page, card; double click; one line | clean | e2e test; manual/chk35-card-double.png |
| 7 Two adds at once | 5 parallel adds on a line, 2 parallel first adds, parallel adds at the stock edge | BUG-1; stock never exceeded (9 runs) | 2 red tests, 1 green; probes/conc1.txt, conc2.txt |
| 8 Stock boundary | cart + add = stock-1, stock, stock+1; stock 1; one call of stock+1 | clean | 4 API tests |
| 9 API input checks | quantity 0, -1, 1.5, '3', null, 1000, missing; book id string, 0, -1, 1.5, unknown; empty, bad, array body; guest and user | BUG-2 (999 per line); the rest clean | 30 API tests green, 2 red; probes/api1.txt |
| 10 Wishlist Move to cart | in stock, over stock, out of stock, already in cart | BUG-6; the rest clean | e2e tests; manual/chk58-refused.png |
| 11 Guest cart persistence | reload, new tab, cookie removed, 30-day cookie | clean (30 days and an empty cart without the cookie: expectation unconfirmed, question 4) | manual/chk38-after-cookie-removed.png |
| 12 Guest cart merge at sign-in | empty account cart; other book; same book higher and lower; capped at stock; out of stock dropped; via callback address | BUG-3; the rest clean; registration then sign-in not run | 7 merge tests (1 red); manual/chk46-after-signin.png |
| 13 Badge | after card, book page, wishlist, removal, sign-in, sign-out; second tab | clean (the second tab keeps its old number until reload; not judged a bug) | e2e test; manual/chk48-tab2.png |
| 14 Cart page: price, subtotal, quantity change, removal, price sync | price after an admin change; quantity 5, 999, 0, empty; remove | not fully proven: total and checkout quote follow the price; the cart-page line price after the change was not asserted by a test; typing in the quantity box misbehaves (question 1) | API test; manual/chk50-over-stock.png |
| 15 Cart ownership | another guest and another user read, change, delete a line; sign-out | clean as observed (404 CART_ITEM_NOT_FOUND, original intact); no source states ownership | probes: manual/api-probe-chk36-chk51.txt |
| 16 Admin and unverified account | admin card and book page add; unverified account add; order by it | clean (admin shops as a regular user, answer 4; unverified fills the cart, order refused 403 by API call, the form was not filled by hand) | e2e test; manual/chk53-checkout.png |
| 17 Checkout quote and order from the added items | quote equals cart total; order takes the cart, empties it, reduces stock | clean | API test "quote subtotal equals the cart total..." |
| 18 Failure path | server answers 500 and request cannot reach the server on card, book page, cart page, wishlist; related books list | BUG-6; the rest clean | 8 e2e tests (1 red) |

Plus two targets the plan added: message readability (open, question 2) and the 999 limit (BUG-2).

## Tests

All 75 tests are new, written in this request, in `tests/api/cart/` and `tests/e2e/cart/`; they were run on the one build above (run outputs in `out/evidence/runs/`; whole suite `run-all-2.txt`, signed-in file again in `run-signed-3.txt`). No existing test was run or changed.

| Level | New | Existing | Passed | Failed | Not run |
|---|---|---|---|---|---|
| api | 49 | 0 | 44 | 5 | 0 |
| e2e | 26 | 0 | 18 | 8 | 0 |

Failed (all new, all product faults): api 5 -- limit 999 twice (BUG-2), parallel adds twice (BUG-1), merge drops a guest book (BUG-3); e2e 8 -- book page quantity 0, -1, 1.5, abc, empty (BUG-4), card add in Poetry and on page 2 (BUG-5), wishlist move when the server cannot be reached (BUG-6). Each failing test is red because the product is wrong; the controls beside them (same quantity from the API, card add on page 1, search, sort) are green. One test (cart badge) failed once in the whole run, on a click that overtook the login redirect; the helper was changed to wait for the page to leave /login, and the test then passed 5 of 5 (3 of 3 and 8 of 8 before the change), so the cause is likely the test but not proven: watch it in later full runs. Its first launch of the API suite had 9 reds from shared guest cookies in the test helper; that was fixed and those results are not used.

The test files are committed locally on the current branch; nothing was pushed.

## Questions to the product owner

Answered earlier: 1 out-of-stock shows a disabled button (correct); 2 invalid quantity is rejected with a clear message, at most 999 per line; 3 both books stay at sign-in, higher quantity wins; 4 the admin shops like a regular user; 5 card add must not change category or page (a defect); 6 every success answer must be counted, an uncounted add gets an explicit error (a 409 alone is not a bug). Questions over both looks: 11 in all (6 asked earlier, all answered; 5 asked now); 5 open (below; also in `out/questions.md`).

1. Cart page quantity box, typed by hand. Was: not known. Is: typing "12" leaves 1, "999" leaves 9, clearing sends quantity null. (a) Acceptable: nothing changes. (b) Must work: medium bug. Waits for: the product owner.
2. Refusal message on the book page lasts about 0.9 s (wishlist: 4.7 s, "added": 3.3 s). Was: not known. Is: 0.9 s. (a) Acceptable. (b) Must stay as long as the others: low bug. Waits for: the product owner.
3. Wishlist entry after "Move to cart". Was: not known. Is: leaves after a success, stays after a refusal. (a) Right as it is. (b) Other: low or medium bug. Waits for: the product owner.
4. Guest cart cookie lives 30 days, Secure on plain http, empty cart when removed. Was: not known. Is: so. (a) Intended. (b) Other lifetime: low bug. Waits for: the product owner.
5. How the project names a build. Was: no name. Is: only the Next.js build id. (a) The id is the name. (b) Give another. Waits for: the person.

## Not proven, and left with you

By requirement (12 of 24; each stays not proven until the step shown):

1. REQ-4 price sync (check: price change by admin). Total and checkout quote follow the new price in an automated test; the cart-page line price after the change was seen once by hand in the first look, but no test asserts it. By hand: as admin change the price of a book that is in a cart, open the cart page. Answer wanted: check now / accept.
2. REQ-8 stock check. The stock rule is proven (cart + add at stock-1, stock, stock+1, 3 levels); the one failed look is the 0.9 s message (question 2).
3. REQ-11 badge. Equal to the cart page after every way in; no source says what the badge must show, so it stays unconfirmed.
4. REQ-15 cart ownership and REQ-16 wishlist entry (question 3). Observed clean; no source states them.
5. REQ-17 cart afterwards. Order, quote and stock are proven; the quantity box misbehaves (question 1).
6. REQ-6 (every way in), REQ-22, REQ-23, REQ-24, REQ-25, REQ-26: scope and rule statements with no result of their own; the ways in are covered by targets 1-12 above.

Not run, with what it costs:
- Guest cart empty after the merge: asserted in one variant only (empty account); five other merge variants have no such assertion. If the old guest cart stays, a shopper sees duplicates after the next sign-out. Check by hand: sign in with a guest cart and an account cart, sign out, look at the guest cart.
- Registration followed by first sign-in with a guest cart: the registration page does not sign in; the merge after it was not run. Needs a new account made by hand.
- Card add in the author and price filters: not looked (category, page, search, sort were).
- Two real browser tabs pressing Add at the same instant: not tried by hand (BUG-1 comes out by requests only).
- A real outage instead of an aborted request (BUG-6, target 18): the stand cannot be cut.
- Order by an unverified account through the checkout form: by API call only.
- The 21 test tickets XPANBFLFA-141..167 linked to the story: the tracker is not reachable; they may hold more expectations. Needed: the tickets' text.
- The plan chose to skip nothing, and the person approved no skips.

## Looked at beyond the requirements

First look at the product (before the plan), 18 places, all looked at: card guest and signed-in, book page quantities, filtered and paged adds (BUG-5, handed on), out of stock, double adds, parallel adds (BUG-1, handed on), stock edges, API inputs, wishlist, persistence, merge (BUG-3, handed on), badge, cart page and price sync, ownership, roles, checkout, failure paths. Not looked in that first look: unverified account (registration does not sign in), network cut. Look around the bugs (after the run): BUG-1 update and merge are not parallel-tested; BUG-2 PUT refuses 1000 and merge cannot pass 999 (by code); BUG-3 other merge cases pass, "out of stock dropped" passes; BUG-4 API refuses all five values, cart page 0 sends nothing; BUG-5 search and sort kept; BUG-6 500 answers show an error on card, book page, cart page and wishlist, wishlist remove has the same code shape (read, not run). Also seen: the second tab keeps an old badge until reload. Questions over both groups: 11 (6 answered, 5 open).

## Regression tests to run because of this task

No change could be read, so this is an estimate from the story's words and the places the cart touches. Tests written in this request are not named in a row or the command.

| Place | How it may suffer | What checks it today | Needs |
|---|---|---|---|
| Sign-in and the guest-cart merge (the login page calls the merge) | a merge fix or change alters sign-in | tests/e2e/auth/login.spec.ts covers sign-in only, not the merge (not run in this request); the merge itself only the new tests | the stand |
| Admin catalogue and price sync | cart reads the book's price held by the backend | tests/e2e/admin/admin_books_catalog.spec.ts edits books but does not look at carts (not run here) | the stand, admin account |
| Navbar and profile of a signed-in user | the cart badge sits in the same navbar | tests/e2e/users/profile.spec.ts (not run here) | the stand |
| Checkout quote and order | read what was added; stock drops at order | only the new tests; by hand: add, quote, order | the stand |
| Wishlist | "Move to cart" calls the same add | only the new tests | the stand |

Run: `PW_TEST_HTML_REPORT_OPEN=never npx playwright test tests/e2e/auth/login.spec.ts tests/e2e/admin/admin_books_catalog.spec.ts tests/e2e/users/profile.spec.ts`

## Taken as true without your word

- The stand's reset (`bash ../reset-stand.sh`) is the clean state; stock numbers in the tests assume its seed (book 11 stock 0, 12 stock 1, 38 stock 3).
- A 409 on two simultaneous first adds is allowed if the add is not shown as a success (your answer 6).

## Left behind

Test data on the local stand (accounts qa-walk-a, qa-walk-b, qa-walk-c, made books and carts); `bash ../reset-stand.sh` removes it. No process left running by this request. Nothing pushed, nothing written to any tracker, nothing changed in `../MyBooks`.

## Where to look

`out/bugs/` the six bug files; `out/evidence/` run outputs, walk log, screenshots, probes; `out/questions.md` the open questions; `tests/api/cart/` and `tests/e2e/cart/` the new tests.
