# Add to Cart -- test report

**What was tested.** Every way a book gets into the cart (catalog card, book page with quantity, wishlist "Move to cart", the add API, the guest-cart merge at sign-in, quantity edit on the cart page) and where the cart is used (cart page, badge, total, checkout quote and order, admin price change and book delete, roles guest / user / unverified user / admin). Stand: local, application commit a1ee5d3 (Next.js build PjnCuULeS-Ut4AhIKsfUn), the only and latest build; Chromium only. Expected results come from the story XPANBFLFA-44, the application's README, AUTH.md and openapi.json, and the product owner's answers (below). No critic has read this work. The change of the story could not be read (one commit only, no diff or merge request in the export, tracker unreachable; tried: git history of both folders, the ticket export), so the plan was not compared with the change.

**Verdict: not ready from the testing side.** Because a book a guest put in the cart disappears at sign-in when the account's cart already holds another book (BUG-1). 1 bug: 1 major. Of 17 requirement lines, 9 are proven, 4 are broken (all by BUG-1), 2 are not proven, 2 oblige nothing.

## Bugs -- 1

| No | Severity | What is broken | Who meets it | File |
|---|---|---|---|---|
| BUG-1 | major | A book in the guest cart is dropped at sign-in when the account cart already holds a different book (login form and POST /api/cart/merge) | every returning customer who adds books as a guest and then signs in to an account with a non-empty cart | bugs/BUG-1-guest-book-dropped-at-sign-in.md |

Reproduced: 4 of 4 by the tests stage on fresh data, and 1 of 1 by hand in the browser (evidence/bug-merge-hand-walk.txt). Expected "both books stay" is the product owner's answer to question 3 below. Origin cannot be established (no earlier build). Red test: tests/api/cart/account-cart-merge.spec.ts, "CHK-9 the guest holds a book the account cart does not have".

## What was checked

| Requirement | What was tried | Result | Shown by |
|---|---|---|---|
| R-1 simple add | catalog card and book page, guest; badge, line price, quantity 1, subtotal | proven | 2 e2e tests; evidence/run-new-tests-latest.txt |
| R-2 out of stock | card and book page (disabled "Out of Stock" button); add API refuses with OUT_OF_STOCK | proven; the disabled button is confirmed correct by the product owner | 1 e2e + 1 api test; evidence/look-oos-detail.png |
| R-3 quantity | 1, stock, stock+1, 0, -1, 999, 1000, 1.5, empty, missing; 3 added twice makes 6 and the subtotal follows | proven | 10 api + 1 e2e tests |
| R-4 price | cart line, total, checkout quote and cart page equal the book price to the cent; after an admin raises or lowers a price the cart follows (owner: correct) | proven | 3 api + 2 e2e tests |
| R-5 guest cart kept | reload, new tab, cleared cookie (empty cart) | proven for those three; browser restart not tried | 1 e2e test |
| R-6 merge at sign-in | only guest, only account, same book (guest higher, account higher, equal), stock cap, second merge; a guest book next to a different account book | BUG-1; the rest is clean | 6 api + 2 e2e tests green, 1 api red; evidence/run-account-cart-2.txt |
| R-7 stock check on add | second add taking the sum over stock is refused, cart keeps 1; edit to stock+1 refused | proven | 1 api test, 3 edit tests |
| R-8 every other path | wishlist "Move to cart" (same line and badge as card; over-stock refused with a message; zero stock disabled), add API, quantity edit, remove, clear; merge at sign-in | BUG-1 on the merge path; the other paths clean | by hand: evidence/walk-account-cart.txt, evidence/walk-wishlist-*.png; 5 api tests |
| R-9 where the cart is used | cart page, badge, total, checkout quote, declined card keeps the cart, paid order empties the cart and lowers stock, admin deletes a book in a cart (line gone, page loads), roles guest / user / unverified (order refused 403) / admin (same as user, owner's answer) | proven | by hand: evidence/walk-checkout-*.png; 7 api + 1 e2e tests |
| R-10 derived norms (no false success, no foreign cart, no duplicate lines) | another guest cookie, invented cookie, other user session: foreign cart never readable or changeable (404 on its lines); one line per book in every merge test | not proven: nobody confirmed these norms (question 1); nothing wrong was seen | evidence/walk-foreign-cart-2.txt |
| Task text lines (goal, all paths, illogical behaviour, story is not the limit) | follow R-1 to R-10 | goal and "all paths" broken by BUG-1; "illogical behaviour" not proven like R-10; "story is not the limit" and the first user-story line proven | as above |
| Working rules (ask when in doubt; where code and stand are) | -- | oblige nothing, not counted | -- |

## Tests

| Level | New | Existing | Passed | Failed | Not run |
|---|---|---|---|---|---|
| e2e | 10 | 0 | 10 | 0 | 0 |
| api | 34 | 0 | 33 | 1 | 0 |

Failed: "CHK-9 the guest holds a book the account cart does not have: it is moved, the account books stay" (new, api) -- BUG-1. It is red on purpose until the product is fixed. No existing test was run in this request. Run output: evidence/run-new-tests-latest.txt (guest tests: 17 passed, exit 0; account tests: 26 passed, 1 failed, exit 1).

## Not checked, and left with you

1. Firefox and WebKit: only Chromium ran. If a browser-specific fault exists in the cart page or the sign-in form, it was not seen. Check: run the cart specs with `--project firefox` and `--project webkit` on the stand. Answer wanted: run them / accept the risk.
2. Guest cart after a browser restart (R-5): not tried. Check: add a book as a guest, close and reopen the browser, open the cart. Answer wanted: check by hand / accept.
3. The 25 linked test tickets of the story (XPANBFLFA-141..167): the tracker is not reachable, so what they expect is unknown and was not used.
4. Derived norms (R-10): see question 1.
5. The story says guest carts persist by "cookies/local storage"; the application uses a cookie only (docs: bookstore_session_id). The cookie satisfies the wording; nothing was done about local storage.

## Open questions -- 1 (also in out/questions.md)

1. Derived norms of the cart. Was: nobody wrote them down. Is: assumed, nothing breaks them in what was tried. The norms: a failed add is never shown as success; the badge, the cart page and the stored cart agree; one person never sees or changes another's cart; one line per book. (a) Confirmed: R-10 becomes proven. (b) Some norm is different: say which, and the result is re-checked. Waits for: the product owner.

Answered earlier: (2) an out-of-stock book shows a disabled "Out of Stock" button -- correct. (3) the guest cart is moved into the account: same book keeps the higher quantity, different books both stay, a guest book that vanishes is a bug (this is BUG-1). (4) when a book's price changes, the price in the cart changes too -- correct. (5) the admin may fill a cart and check out like an ordinary user.

## Taken as true without your word

- The derived norms of R-10 (question 1).
- A guest book with no stock may be dropped at merge ("capped at stock" in the docs): not judged as a defect.

## Regression tests to run because of this task

The change itself could not be read, so this list is an estimate from what the cart code touches. Nothing here ran in this request.

| Place | How it may suffer | What checks it today | Needs |
|---|---|---|---|
| Sign-in (the merge runs right after it) | a fix of BUG-1 or any merge change may break sign-in or the "Successfully logged in!" step | tests/e2e/auth/login.spec.ts (not run here; one new locator was added to the shared login page object, nothing removed) | the stand |
| Admin book create / delete / price | deleting or repricing a book changes carts that hold it | tests/e2e/admin/admin_books_catalog.spec.ts (not run here) | the stand |
| Cart page, badge, wishlist move, checkout read of the cart | read the same cart rows | only the new tests (all green except BUG-1) and the hand walks in evidence/ | the stand; reset with `bash ../reset-stand.sh` first |

Run: `npx playwright test --project chromium tests/e2e/auth/login.spec.ts tests/e2e/admin/admin_books_catalog.spec.ts`

## Where to look

- bugs/ -- the bug; evidence/ -- run outputs, hand walks and screenshots named above; tests/api/cart/ and tests/e2e/cart/ -- the new tests (committed locally, nothing pushed); questions.md -- the questions.
