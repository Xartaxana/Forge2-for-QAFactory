# Add to Cart -- test report

**What was tested.** Every way a book gets into the cart (product page, catalog card, wishlist "Move to cart", the cart API, the guest cart moving into the account at sign-in) and everything that then uses the cart (cart page, counter, persistence, sign-in and sign-out, checkout and order). Local stand. Build: Next.js build id R5pFJta7nSTbqx8noF4sT, as the product's page answers it. Expected results come from the ticket XPANBFLFA-44, the application's docs and your answers; where none of them speaks, the line says it is logic.

**Verdict: not ready from the testing side.** A returning shopper loses the books they chose as a guest when they sign in (BUG-1), and checkout can charge a sum it never showed (BUG-18). 24 bugs: 1 critical, 7 major, 16 minor. Of 73 requirements, 43 hold (12 of them on an assumption), 29 broken, 0 blocked, 0 not proven, 1 not checked; 17 are assumptions.

**How good it is.** What holds: a plain add by every way; the API's stock and quantity refusals (except the 999 limit on a line); one owner's cart closed to others; the cart surviving reload and restart; sums to the cent; an order taking the cart, reducing stock and emptying it; a declined card changing nothing. What is weak: sign-in (books lost, silent changes, stuck on the sign-in form), typing a quantity (product page and cart page), what the shopper is told when something is refused or fails, and checkout when the cart or a price changes under it. The risk is lost sales and shoppers paying for, or receiving, other quantities than they meant.

## Bugs -- 24

| No | Severity | What is broken | Who meets it | Expectation comes from | File |
|---|---|---|---|---|---|
| BUG-1 | critical | Books added as a guest vanish at sign-in when the account cart already has books | every returning shopper with a non-empty account cart | written requirement | out/bugs/01-merge-drops-guest-books.md |
| BUG-6 | major | Product page quantity field changes what is typed: erase and type 3 gives 13; 0 or "abc" add 1 copy with a success message | anyone who types a quantity | your answer | out/bugs/06-quantity-field-rewrites-input.md |
| BUG-7 | major | The "Only N in stock" message on the product page is gone in under two seconds | every over-stock attempt | agreed assumption | out/bugs/07-over-stock-message-vanishes.md |
| BUG-8 | major | Adding from a catalog card throws the shopper back to the start of the catalog | every add from a category or page 2+ | your answer | out/bugs/08-card-add-resets-catalog.md |
| BUG-9 | major | Cart page reloads on every change, so a two-digit quantity cannot be typed | anyone editing a quantity by typing | written API/UI reference + agreed assumption | out/bugs/09-cart-quantity-cannot-be-typed.md |
| BUG-11 | major | Signing in from "Proceed to Checkout" leaves the shopper on the sign-in form | every guest who checks out from the cart | written requirement | out/bugs/11-checkout-signin-stays.md |
| BUG-13 | major | A dropped connection loses the add, or reports failure after it succeeded (caused network fault) | shoppers on unstable networks | your answer | out/bugs/13-dropped-connection-add.md |
| BUG-18 | major | Checkout charges more than it shows when the cart or a price changes while the page is open | a shopper with a second tab or device, or one whose book is repriced during checkout | your answer | out/bugs/18-checkout-charges-unshown-sum.md |
| BUG-2 | minor | Two cart merges at once lose a book (by requests only) | shown by program only | written requirement | out/bugs/02-simultaneous-merges-lose-line.md |
| BUG-3 | minor | Adds sent at the same moment are confirmed but not counted (by requests only) | shown by program only | agreed assumption | out/bugs/03-simultaneous-adds-lost.md |
| BUG-4 | minor | A first add sent twice at once is refused with "Already exists" (by requests only) | shown by program only | agreed assumption | out/bugs/04-simultaneous-first-add-already-exists.md |
| BUG-5 | minor | A cart line can exceed 999 copies by repeated adds | stock above 999 | your answer | out/bugs/05-line-exceeds-999.md |
| BUG-10 | minor | Cart page ignores 0 and turns 1.5 into 1 without a message | unusual quantities | your answer | out/bugs/10-cart-quantity-silent-reject.md |
| BUG-12 | minor | Sign-in lowers or removes cart books without telling the shopper | guests whose stock changed | your answer | out/bugs/12-merge-changes-silently.md |
| BUG-14 | minor | Wishlist "Move to cart" shows success although the book stayed on the wishlist (caused server fault) | when the removal call fails | written requirement | out/bugs/14-wishlist-removal-failure-hidden.md |
| BUG-15 | minor | Checkout does not say how many copies are left when stock is short | short stock at checkout | your answer | out/bugs/15-short-stock-no-count.md |
| BUG-16 | minor | A deleted book disappears from the cart without a word | after an admin deletes a book | your answer | out/bugs/16-deleted-book-silent.md |
| BUG-17 | minor | A cart that cannot be loaded is shown as empty (caused server fault) | when the cart read fails | your answer | out/bugs/17-cart-read-failure-shows-empty.md |
| BUG-19 | minor | Wishlist "Move to cart" pressed twice on a slow connection adds two copies | slow connections | your answer | out/bugs/19-wishlist-double-click-two-copies.md |
| BUG-20 | minor | A second cart tab keeps a removed line after the refused action | two open tabs | your answer | out/bugs/20-stale-tab-not-refreshed.md |
| BUG-21 | minor | A failed merge at sign-in shows only "Successfully logged in!" (caused server fault) | when the merge call fails | your answer | out/bugs/21-failed-merge-silent.md |
| BUG-22 | minor | Adding by keyboard drops the focus (product page, wishlist) | keyboard and screen-reader users | your answer | out/bugs/22-keyboard-focus-lost.md |
| BUG-23 | minor | On a phone screen the add notice covers the Cart link and counter | every add at 390 px | your answer | out/bugs/23-notice-covers-cart-counter.md |
| BUG-24 | minor | A wishlist that cannot be loaded is shown as empty (caused fault) | when the wishlist read fails | your answer | out/bugs/24-wishlist-read-failure-shows-empty.md |

"Agreed assumption" = a rule no document states, which you saw when confirming the scope or the checks and let stand. BUG-2, 3 and 4 were not reproduced by hand. BUG-13, 14, 17, 21 and 24 need a fault that was caused on purpose. None has been filed anywhere.

## What was checked

| Area | What was tried | Result | Evidence |
|---|---|---|---|
| Add from the product page | default and typed quantity; 0, -1, 1.5, abc, empty; erase and type; 11 of 10; stale sold-out page; server error; dropped connection; keyboard | BUG-6, 7, 13, 22; the plain add is clean | out/evidence/explore/run-repair-3.txt, out/evidence/explore/ui-look.txt, out/evidence/explore/ui-look4.txt, out/evidence/manual/walk.txt |
| Add from a catalog card | one copy of its own book; category and page 2+; sold out; server error; dropped connection; double click | BUG-8, 13; one copy, the right book: clean. Double click adds 2: correct by your answer | out/evidence/explore/run-repair-3.txt, out/evidence/explore/ui-look3.txt, out/evidence/review/walk2.txt |
| Wishlist "Move to cart" | 0 or 1 already in cart; refused; double click fast and slow; server error on add and on removal; dropped connection; keyboard; the list failing to load | BUG-13, 14, 19, 22, 24; the plain move is clean | out/evidence/explore/run-repair-3.txt, out/evidence/explore/ui-look4.txt, out/evidence/review/walk2.txt, out/evidence/answers/probe.txt |
| Cart API: who may add | guest, user, administrator, unverified user; accumulation; several books | clean | out/evidence/explore/run-repair-3.txt, out/evidence/explore/api-look.txt |
| Cart API: refusals and limits | 0, 1.5, "abc", 1000, missing, unknown book, sold out, over stock, up to stock, 999+1, 500+500 | BUG-5; the other refusals are clean | out/evidence/explore/run-repair-3.txt |
| Simultaneous adds and merges | six adds at once; two merges at once | BUG-2, 3, 4; stock was never exceeded | out/evidence/explore/run-repair-3.txt, out/evidence/explore/merge-look.txt |
| Guest cart merge at sign-in | empty and non-empty account cart; same book; over stock; sold out; repeated; failed merge | BUG-1, 2, 12, 21; higher quantity and stock cap are clean | out/evidence/explore/run-repair-3.txt, out/evidence/explore/ui-look2.txt, out/evidence/explore/ui-look5.txt |
| Sign-in routes | nav, checkout button, /wishlist redirect, register (mail confirmed and not), password reset | BUG-11; BUG-1 applies on every route | out/evidence/manual/walk.txt, out/evidence/review/probe4.txt, out/evidence/explore/ui-look5.txt |
| Cart page | prices, subtotals and total to the cent; total API; typing a quantity; 0, 1.5, 21, emptied, 999/1000; remove; empty; load failure; two tabs | BUG-9, 10, 17, 20; sums and removal are clean | out/evidence/explore/run-repair-3.txt, out/evidence/explore/ui-look3.txt, out/evidence/manual/cap.txt, out/evidence/review/probe2.txt |
| Cart counter and notices | counter on catalog, product, cart, wishlist, orders, profile; add right after load; 1280 and 390 px | BUG-23; counter clean apart from the lost books of BUG-1 | out/evidence/manual/walk.txt, out/evidence/explore/run-repair-3.txt, out/evidence/review/M-390-toast.png |
| Ownership and session | another user or guest reads, changes, empties; sign-out on a shared browser; signed out in another tab; deactivated account | clean | out/evidence/explore/run-repair-3.txt, out/evidence/explore/api-look.txt, out/evidence/review/walk2.txt |
| Persistence | reload, new tab, saved cookies, real browser restart, sign-out and in, second device | clean | out/evidence/explore/run-repair-3.txt, out/evidence/review/probe4.txt, out/evidence/explore/ui-look4.txt |
| Checkout and order from the cart | quote, order contents, stock reduced, cart emptied, price change, declined card, empty cart, second tab adds a book, price raised while checkout is open | BUG-18; the rest is clean | out/evidence/explore/run-repair-3.txt, out/evidence/review/probe3.txt, out/evidence/answers/probe.txt |
| Stock drops or book deleted after adding | stock to 2 and to 0; admin deletes the book | BUG-15, 16; no order is made and the cart keeps working (checked by hand only) | out/evidence/manual/walk2.txt, out/evidence/manual/item1-36-order-2.png, out/evidence/manual/item1-37-cart.png |
| Refund of a charge for an order that cannot be completed | not reached | not checked (see below) | -- |

Each requirement with its source, cases and result: out/requirements.md (there the title of BUG-7 still says "after half a second"; that was not measured, and "within two seconds" is right). Cases: out/cases.md.

## Tests

| Level | New | Existing run | Passed | Failed | Not run |
|---|---|---|---|---|---|
| api | 21 | 0 | 17 | 4 | 0 |
| e2e | 59 | 0 | 23 | 36 | 0 |

Last run of the new tests: out/evidence/explore/run-repair-3.txt (77 tests, 40 passed, 37 failed, no retries, after a stand reset). After your answers, 5 tests were run again or for the first time (out/evidence/answers/run-answers-1.txt, all 5 failed, after a reset): the cart load test, the two checkout sum rows and the two wishlist load rows. That makes 80 tests: 40 passed, 40 failed. Every failure is a product bug:

- BUG-1 (1): account cart already has other books
- BUG-2 (1): two merges at once lose no line
- BUG-3, BUG-4 (1): adds sent at once, first add of a book
- BUG-3 (1): adds sent at once, book already in the cart
- BUG-5 (4): a line holds 999 and no more; one more from the product page onto a line holding 999 is refused; one more from the card onto a line holding 999 is refused; one more from the wishlist onto a line holding 999 is refused
- BUG-6 (5): product page rejects quantity "0"; product page rejects quantity "-1"; product page rejects quantity "1.5"; product page rejects quantity "abc"; a quantity erased and typed anew is the quantity added
- BUG-7 (2): over stock on the product page is refused and the reason stays readable; one more from the product page onto a line holding the whole stock is refused
- BUG-8 (2): adding from a card keeps ?category=classics; adding from a card keeps ?page=2
- BUG-9 (1): a two-digit quantity can be typed on the cart page
- BUG-10 (2): cart page refuses quantity 0 with a message; cart page refuses quantity 1.5 with a message
- BUG-11 (1): sign-in from the cart checkout button returns to checkout
- BUG-12 (2): the shopper is told when the merge changed a lowered quantity; the shopper is told when the merge changed a sold-out book
- BUG-13 (4): connection dropped before the server while adding from the product page; connection dropped before the server while adding from the card; connection dropped before the server while adding from the wishlist; connection dropped after the server while adding from the wishlist
- BUG-14 (1): a failed wishlist removal does not show the book as gone
- BUG-17 (1): a cart that cannot be read is not shown as empty
- BUG-18 (2): an order is not placed at a sum the shopper was not shown, after a book is added; after the price is raised
- BUG-19 (1): a double click on a slow connection moves one copy
- BUG-20 (2): a stale cart tab shows the cart as it is after Remove is refused; a stale cart tab shows the cart as it is after a quantity change is refused
- BUG-21 (1): a failed merge at sign-in is told to the shopper
- BUG-22 (2): focus stays after adding by keyboard from the product page; focus stays after adding by keyboard from the wishlist
- BUG-23 (1): the add notice leaves the Cart link and counter uncovered at 390 px
- BUG-24 (2): a wishlist that cannot be read is not shown as empty (server error; connection lost)

Of the 40 green tests, 2 (a card adds one copy; cart sums are exact) were seen to fail on a deliberately broken copy, before later edits to the tests; the other 38 were only read. The tests and bug drafts were reworked after the independent review and again after your answers, and nobody but their maker has seen that rework. BUG-15 and BUG-16 have no automated test, and neither has the passing rule "no order when stock is short". The dropped-connection tests check the cart and wishlist, not the false "Failed to add book to cart" message of BUG-13. Card and product page adds are automated as a guest only (signed-in adds by those ways were walked by hand).

## Not checked, and left with you

Blocked by a bug: nothing.

1. **A charge for an order that cannot be completed is refunded** (stated in the app's UI reference): not checked. The mock payment gives no way to make an order fail between charge and completion, and a race of two buyers for the last copy was not forced. If it fails, a shopper pays and gets nothing. To check: on a stand where that failure can be caused, place such an order and look for the refund. No automated test. Answer wanted: check it / give such a stand / accept the risk.

Also not covered, with the risk:
- The line limit of 999, the stock dropping or a book being deleted while it is in a cart, and a price changing in the cart were walked by the tester only; the second reviewer did not repeat them.
- Only Chromium, at desktop width and 390 px; no other browser, no real phone. A fault specific to Safari or Firefox would be missed.
- Whether error and wishlist notices also cover the Cart link on a phone was not measured (only the add notice).
- Real payment (the stand's payment is a mock) and faults between server and database.
- The 22 test cases linked to XPANBFLFA-44 could not be read (no tracker). Rules only they hold are not in this list; an export of them would close it.
- The story's change could not be read as a diff (the repositories hold one "prepared copy" commit), so what it touched was taken from the built code.
- "The same books are listed after a card add" is asserted only through the page address.
- Left out of the requirements from the sources: the ticket's business-value line, workflow and estimate fields and an unrelated office-supplies list; in the docs, the parts about other features (admin, reviews, addresses, returns, invoices, cancellation, account and mail, deployment).

## Taken as true without your word

Awaiting your word (1):
- Erasing a quantity and typing a new one is as ordinary as typing over a selection. It touches the requirement "On the product page, an empty quantity or one above stock is never turned into a different quantity without the shopper seeing it" (one way BUG-6 shows; the bug stands without it on your answer about 0, -1, 1.5 and "abc"). Added during testing; you were not asked.

The other assumptions, 14 of 15:

| Assumption | Why it was made | What became of it |
|---|---|---|
| A successful add is confirmed and the counter updates without a reload | common shop behaviour | confirmed when you confirmed the scope |
| A refused or failed add is told in a message that stays long enough to read, never shown as success | no silent failure | confirmed with the scope |
| Repeating an add keeps one line, loses no confirmed add, never exceeds stock | a quantity is kept, stock is a limit | confirmed with the scope |
| A saved cart survives reload, new tab and browser restart | a saved thing is still there | confirmed with the scope |
| One person's cart is never seen or changed by another | no access beyond the owner | confirmed with the scope |
| The cart page lets the owner change quantity and remove a line | common cart behaviour | confirmed with the scope |
| An order holds exactly the cart and empties it | common shop behaviour | confirmed with the scope |
| Administrators use the cart like any shopper | nothing restricts it by role | confirmed with the scope |
| An empty or over-stock quantity is refused or visibly corrected | the shopper gets what they chose | confirmed with the scope; replaced the next line |
| Any quantity the shop cannot accept is refused or visibly corrected | the same | corrected by you: 0, -1, 1.5 and "abc" must be rejected |
| Adding keeps the shopper on the same view | common behaviour | replaced by your answer (category and page stay) |
| A line whose stock or book changed is shown as such and cannot be ordered | a shop decision | replaced by your answer on short stock and deleted books |
| A cart that cannot be loaded is not shown as empty | no silent loss | replaced by your answer on lists that did not load |
| No order is placed at a sum not shown | money | replaced by your answer on the unshown sum |

The 12 holding requirements that rest on an assumption rest on confirmed ones.

20 current requirements were added or restated after you first confirmed the scope:
- quantity on the product page: 0, -1, 1.5, "abc" are rejected; an empty or over-stock one is never silently changed;
- refusals and failures: a dropped connection still completes the add; a server error is never shown as success; a line holds at most 999; a cart quantity change out of range is refused with a message;
- stock and deletion: short stock stops the order and says which book and how many; a deleted book breaks nothing; the shopper is told which book was removed;
- sign-in: a sold-out book does not stay; a lowered or removed book is told; a failed merge is told;
- screens: a stale tab shows the current cart after a refused change; keyboard focus stays; a notice does not hide the Cart link; an empty cart cannot be ordered; a wishlist or cart that did not load is not called empty;
- money: no unshown sum is charged without a warning; a charge for an order that cannot be completed is refunded.

## Open questions -- none

Your latest answers are taken in (out/questions.md, 10-15): BUG-18 and BUG-17 stand on your rules; a double click on a card adding 2 is correct; a whole-page error when one book fails to load is acceptable; the build is named by the id the application answers. Your rule on lists that did not load also covered the wishlist, which was then checked: BUG-24. BUG-19 stays a bug on your answer: "Move to cart" is an ordinary add of one copy, so one saved book moves once even when the button is pressed twice.

Also seen and not filed, with no action needed: after an account is deactivated, its open session adds into a new guest cart and the account's cart stays unchanged, as the docs' "session is lost" suggests.

## Looked at beyond the written requirements

- Cart load failure: BUG-17; wishlist load failure: BUG-24. Single book load failure: acceptable by your answer.
- Stale second tab: BUG-20. Signed out in another tab, then add: goes to the guest cart, nothing wrong.
- Second tab adds, or a price changes, during checkout: BUG-18.
- Slow-connection double click: wishlist BUG-19; card correct by your answer.
- Keyboard add: BUG-22. Phone width: BUG-23.
- Failed merge at sign-in: BUG-21.
- Backspace in the cart quantity shows "Valid quantity is required" at once: part of BUG-9.
- Guest cart through the /wishlist redirect and after a real browser restart: nothing wrong.

## Regression tests to run because of this task

The change is the story's add-to-cart code; with no diff to read, this list is an estimate.

| Place | How it may suffer | What checks it today | Needs |
|---|---|---|---|
| Sign-in | it now moves the guest cart into the account | tests/e2e/auth/login.spec.ts (not run here) | the stand |
| Checkout and orders | price, stock and contents are taken from the cart | only the new tests | the stand, mock payment |
| Admin price, stock change, deletion | acts on books sitting in carts | tests/e2e/admin/admin_books_catalog.spec.ts (not run here; checks the admin side only) | the stand, admin account |
| Wishlist | "Move to cart" removes entries | only the new tests | the stand |
| Catalog search, filter, paging | a card add reloads the catalog | only the new tests | the stand |

Run: `npx playwright test tests/e2e/auth/login.spec.ts tests/e2e/admin/admin_books_catalog.spec.ts --project=chromium` (with `.env` pointing at the stand).

## What was left behind

Tests are committed locally on `main` (4 commits), nothing pushed. The stand was reset to its starting set after the last run. `npm ci` added `node_modules` to this folder. Nothing was filed or sent anywhere.

## Where to look

out/bugs/ (one file per bug), out/evidence/, out/questions.md, out/requirements.md, out/cases.md, tests/e2e/cart/, tests/api/cart/.
