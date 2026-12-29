# Add to Cart: test report

**What was tested.** Every way a book gets into the cart (catalog card, book page, wishlist "Move to cart", the API, the guest cart moving into the account at sign-in) and what uses the cart afterwards (cart page, badge, checkout and order), as guest, user and admin, on the local stand, in Chromium. Build: Next.js buildId `R5pFJta7nSTbqx8noF4sT` (the product names no version). That the stand runs the code in `../MyBooks` was taken from the request, not verified.

## Verdict: not ready for delivery

A returning customer who added books as a guest **loses them at sign-in** (BUG-01). Typing -1 or 1.5 on a book page **puts 11 or 15 copies in the cart** and reports success (BUG-02). Money is taken twice for one cart (BUG-04) or for a total never shown (BUG-21).

**29 bugs: 2 critical, 9 major, 10 minor, 8 low.**

**Requirements: 89. 48 hold (0 of them on an assumption), 41 broken, 0 blocked, 0 not proven, 0 not checked; none rests on an assumption now.** One of the 48 is counted as holding but does not: sending the sign-in merge twice at once sometimes deletes the books (BUG-26, found while writing this report). A second one does not either: after quick clicks on a catalog card the cart can hold fewer copies than were confirmed (BUG-10). So 46 can be relied on. Full list: `out/requirements.md`.

**How good it is.** What holds: a single add from the card, book page or wishlist; stock limits and input validation at the API for one request at a time; line subtotals and totals to the cent; a current price in the cart; each owner seeing only their own cart; a double click on the book page; a declined card keeping the cart. What is weak: sign-in with a guest cart, typing a quantity, anything that happens twice at once, a lost connection, and checkout. The risk is lost books, wrong quantities and wrong charges.

## Bugs

One file each in `out/bugs/`, with steps, expected result and its source, actual result and evidence.

| No | Severity | What is broken | Who meets it |
|---|---|---|---|
| BUG-01 | critical | Guest books are deleted at sign-in when the account cart already holds a book | every returning customer with something in the cart |
| BUG-02 | critical | Book page: -1 adds 11, 1.5 adds 15; 0, letters or empty add 1; retyping 3 gives 13 | anyone typing a quantity |
| BUG-03 | major | Cart page: the quantity field loses focus after one digit; 21 saves 2 | anyone typing a quantity |
| BUG-04 | major | Two orders sent at once from one cart are both paid (not tried by hand) | two tabs or a retried request |
| BUG-05 | major | A book added while an order is being placed disappears (not tried by hand) | second tab or device |
| BUG-06 | major | Book page: the "not enough stock" message vanishes in under a second | every stock refusal there |
| BUG-07 | major | An add interrupted by a lost connection is never completed; the wishlist says nothing | phone users |
| BUG-08 | major | After sign-out in another tab, Add still reports success and fills a guest cart | shared computers |
| BUG-09 | major | Checkout refusal names only one short book and no count | whenever stock drops |
| BUG-21 | major | Checkout charges a total it never showed after the cart or a price changed | change while checkout is open |
| BUG-26 | major | Two cart merges at once can delete the guest books (intermittent) | two tabs signing in, or a repeated request |
| BUG-10 | minor | Adds in the same instant lose copies or answer "Already exists" (not reproduced by hand) | quick clicks on a card on a slow network; scripted or retried requests |
| BUG-11 | minor | A cart line grows past 999 | stock above 999 |
| BUG-12 | minor | Adding from the catalog drops the category and returns to page 1 | every add there |
| BUG-13 | minor | A failed merge at sign-in still says "Successfully logged in!" | server failure at sign-in |
| BUG-14 | minor | A cart that fails to load says "Your cart is empty" | server or network failure |
| BUG-15 | minor | A wishlist that fails to load says "Nothing saved yet" | server or network failure |
| BUG-16 | minor | "Moved to cart" although removal from the wishlist failed | failed removal |
| BUG-17 | minor | After a refusal the checkout summary stays loading | every refused checkout |
| BUG-18 | minor | Checkout does not list the books being ordered | every checkout |
| BUG-25 | minor | Double click on "Move to cart" on a slow network adds 2 copies | slow network |
| BUG-19 | low | Sign-in lowers quantities or removes sold-out books silently | stock dropped before sign-in |
| BUG-20 | low | Cart page: typing 0 does nothing and says nothing | anyone |
| BUG-22 | low | Stale cart page keeps a line removed elsewhere after a refused action | two tabs |
| BUG-23 | low | On a phone the notice covers the Cart link and counter for about 3 s | every phone add |
| BUG-24 | low | Registering on the way to checkout ends on the catalog | new customers |
| BUG-27 | low | Book page: after a keyboard add the focus leaves the button | keyboard users |
| BUG-28 | low | Wishlist: after a keyboard "Move to cart" the focus falls out of the list | keyboard users |
| BUG-29 | low | A server failure shows the text "Internal server error" | any server failure |

## What was checked and what came out

Evidence paths are under `out/evidence/`. `run7` means `runs/run7.txt`; `run11` means `runs/run11.txt`, the latest full run of the cart tests, made after your answers.

| Checked | Result | Evidence |
|---|---|---|
| Add from the catalog card (guest, user, admin): 1 copy, badge, message, several books | clean | `part1/p1-ways-in.txt`, `run7` |
| Add from the book page with quantity 1 and 3, then again: line, subtotal, price, badge | clean | `part1/p1-ways-in.txt`, `run7` |
| Wishlist "Move to cart": one copy, leaves the wishlist, sold out, refusal | clean for one press; BUG-16, BUG-25 | `part2/r1.txt`, `part2/r2.txt`, `run7` |
| Sold-out book on card and book page: disabled "Out of Stock" | clean | `part1/p1-oos-page.png`, `run7` |
| API: stock limit, existing quantity counted, unknown, deleted or sold-out book, quantity 0, -1, 1.5, "abc", missing, 1000, update route | clean | `part1/p2-api-merge.txt`, `run7` |
| 999 per line by repeated adds, all three places | BUG-11 | `part1/p6-999-cart.png`, `run7` |
| Typed quantities on the book page | BUG-02; above stock and above 999 are refused | `part1/p6-more.txt`, `run7` |
| Refused and failed adds: reason shown and readable; server error; book deleted or zeroed under an open screen | clean except BUG-06 | `part1/p6-more.txt`, `part1/p1-qty6-1350ms.png`, `run7` |
| Quick and double clicks on card and book page, also with stock 1 | book page clean; card: 5 confirmations but 3 or 4 copies now and then (BUG-10) | `part1/p5a-clicks.txt`, `part1/p9-gaps.txt`, `run11`, `runs/run13-quick-clicks.txt`, `runs/run14-quick-clicks-load.txt` |
| Simultaneous adds | never above stock; BUG-10, BUG-11 | `part1/p2-api-merge.txt`, `run7` |
| Lost connection, page left open, reload, new tab, three places | BUG-07; a lost answer does not double copies (watched 30 s) | `part1/p3-wishlist-lost-cartpage.txt`, `part1/p6-more.txt`, `run7` |
| Sign-in merge: empty account, shared book, stock caps, repeat | higher quantity and caps right; BUG-01, BUG-13, BUG-19, BUG-26 | `part1/p2-api-merge.txt`, `part1/p5b-badge-merge-errors.txt`, `runs/run10-merge-repeat.txt` |
| Ways into sign-in: navigation, checkout and wishlist redirects, registration, unverified account | books kept; BUG-24 | `part1/p9-gaps.txt`, `part2/r1.txt`, `run7` |
| Sign-out, next sign-in, sign-out in another tab | cart hidden and restored; BUG-08 | `part1/p4-checkout-signout-state.txt`, `run7` |
| Another guest or user changing a line that is not theirs; admin | clean (404) | `part1/p2-api-merge.txt`, `second-look/sc-4.log` |
| Cart page: change, remove, empty, badge, exact sums, changed price (also by CSV import), deleted book | clean except BUG-03, BUG-20, BUG-22 | `part1/p4-money.png`, `part1/p9-csv.png`, `part2/r2.txt`, `run7` |
| Cart or wishlist that did not load | BUG-14, BUG-15 | `part1/p3-f-cart-500.png`, `part1/p3-f-wishlist-500.png`, `run7` |
| Checkout: quote, order, declined card, empty cart, order empties the cart | clean except as below | `part1/p4-checkout-signout-state.txt`, `part2/r2-checkout-empty.png`, `run7` |
| Checkout: short stock, listed books, double order, add in flight, changed total | BUG-04, 05, 09, 17, 18, 21; no order is made when stock is short | `part1/p4-checkout-short.png`, `part1/p8-double-order-and-build.txt`, `part2/r1.txt`, `runs/run5.txt`, `runs/run8.txt` |
| Phone width 375 px | BUG-23 | `part2/r1-375-notice.png` |
| Keyboard focus after an add (card, book page, wishlist) | card clean; BUG-27, BUG-28 | `part3/walk.txt`, `part3/walk-wishlist.txt`, `run11` |
| What the shopper reads when the server answers 500 (failure faked in the browser) | BUG-29; Remove on the cart page is plain; checkout stays loading (BUG-17) | `part3/walk.txt`, `run11`, `runs/run12.txt` |

## Tests

New tests are committed locally on `main` (3 commits, not pushed): `tests/api/cart/`, `tests/e2e/cart/`, with page objects, a fixture and a client in `core/`.

| Level | New: passed | New: failed | Existing run | Not run |
|---|---|---|---|---|
| API | 21 | 9 | 0 | 0 |
| e2e | 36 | 53 | 2 passed (before your answers) | 0 |

- One API test, "repeating the merge changes nothing", passed in the latest run and is counted as failed: its earlier failures stand (BUG-26). The runner itself printed 22 passed and 8 failed for the API.
- Source: `runs/run11.txt`; the six "plain words" tests were then changed to read the notice once and run again (`runs/run12.txt`, 6 failed). With plain words in the faked answer the same six pass (`runs/control-plain-words.txt`).
- After your answers: refused quantities now accept "valid quantity is required" (the cart-page "negative" row passes), the full-line tests no longer demand the number 999, the older server-error tests no longer demand the text "Internal server error", and the short-stock checkout test now demands the sum or a "could not be loaded" text.
- Nobody but their maker has seen the repairs made after the second reading, these changes or the 10 new tests. Of the 56 new tests that were green when they read them, they saw none fail on a broken product; the three they broke on purpose stayed green and were then tightened.
- Unstable, a single pass proves nothing: "a book added while the order is in flight" (BUG-05), "quantity field refuses: fraction" (BUG-03), "repeating the merge" (BUG-26; it passed in run11), "5 quick clicks on a card" (BUG-10; failed in run11 and 2 of 40 under load, passed 15 of 15 one at a time).
- Left as noted by the review: some cases in `out/cases.md` pack several actions into one step; a few page-object members are duplicated and some routes sit in the specs.
- When the tests were first written, the type check reported JSON-import errors in the validators (the existing one too) and lint three unused variables in the existing `BookManagementPage.ts`. The type errors are still there; lint was not re-run.

## Not checked, and left with you

**Blocked:** none. **Requirements not proven or not checked:** none. **Expected results not run:** none.

Parts that were not covered:

| Not covered | What it risks | What you can do |
|---|---|---|
| Lost connection with the network really switched off (only the browser's offline mode) | a phone behaves differently | try once on a phone, or accept |
| Two orders, add during an order, simultaneous adds (also the lost copy after quick card clicks), two merges: not reproduced by hand | real-world frequency unknown | accept the scripted proof |
| Whether a payment was attempted when a short cart was refused (no order and no payment record exist) | a charge with no order | check the payment provider's log |
| Real server failures (answers were simulated in the browser) | other failure shapes | accept, or test with a broken back end |
| A price lowered while checkout is open; a sold-out line that only the account held, at sign-in; whether a failed merge is retried at the next sign-in | the same faults in another shape | check after the fixes |
| Two different buyers ordering the last copy at once; carts with many lines (one look with 37 titles, no check) | overselling; slow or broken page | a separate check |
| Firefox, WebKit, a real phone, performance, accessibility, guest cart expiry, combinations of three conditions | unknown | decide whether needed |
| The 22 test issues linked to the old ticket (tracker unreachable), GitHub issues and history | expected results held only there | compare if you have access |

## Questions

Full text and all answers: `out/questions.md`.

- Answered: everything asked before, and the seven questions of this report (the charged sum, one order per cart, BUG-13 and BUG-17, keyboard focus, "Internal server error", the -1 message, the build name).
- Open, no decision yet: how long a guest cart must live (the cookie lasts 30 days). Does not move the verdict.

## Waiting for your word: how I read your answers

Nobody has confirmed these. None changes the verdict.

- BUG-28 ("After a book is added from the keyboard, the focus stays where the shopper was"): the pressed wishlist button leaves with its book, so I read it as: the focus goes to a neighbouring saved book. If leaving it on the page is fine, withdraw BUG-28.
- BUG-17 ("After checkout refuses the cart, the page shows the sum again or says it could not be loaded"): I counted a failed request for the total, not only a refusal, as the same fault.
- BUG-06 (the "not enough stock" message on the book page stays readable): I took "readable" as at least 3 seconds; the message lasted under 1 s.
- BUG-07 (an add interrupted by a lost connection is completed, also after a reload or on the next visit): I took "completed" as within 30 seconds after the connection returns or after the next page load. The add never happened.

## Sources and how the requirements grew

- 23 of the 89 requirements were added after your first confirmation of the list (from your later answers, from testing and from the second reading): 2 hold, 21 are broken.
- Used: the request; ticket XPANBFLFA-44; README, AUTH.md, openapi.json, the test-id reference; your answers. The code was used only to find places to test.
- Left out: tracker custom fields and a supplier link; catalog filters, invoices, admin, account, review and notification parts; deployment and migration notes. Not reached: linked test issues, GitHub.

## Looked at beyond the requirements (19 places)

Before the plan the product was not run. These suspicions came from reading the code (9), and each became a check: merge deletes books (BUG-01); short stock message (BUG-06); category reset (BUG-12); unlocked simultaneous adds (BUG-10); wishlist failures (BUG-07, BUG-16); cart quantity field (BUG-03); refusal text without a count (BUG-09); book page quantity rewriting (BUG-02); no retry after a lost connection (BUG-07).

After testing (10):

| Place | Answer |
|---|---|
| Author, price, search and sort filters across an add | kept |
| A second regular user on the first user's line | refused |
| Sign-in with a slowed merge | badge and cart right |
| Quantity field on moving to a related book | resets |
| A failing book request on the cart page | error with "Try again" |
| Cart emptied elsewhere, then Place Order | "Cart is empty", badge stays; not a bug by answer 9.4 |
| Double click with 1 copy in stock on the book page | 1 copy; the success message is removed (BUG-06) |
| Account-only line above stock at sign-in | not lowered; allowed by answer 9.1, checkout lacks the count (BUG-09) |
| Keyboard focus after an add on the book page | bug by your answer (BUG-27) |
| "Internal server error" shown to the shopper | bug by your answer (BUG-29) |

## Regression tests to run because of this task

The history holds one commit, so there is no diff: this is an estimate from what shares data with the cart.

| Place | How it may suffer | What checks it today | Needs |
|---|---|---|---|
| Sign-in | it runs the guest cart merge, the area of BUG-01 and BUG-26 | `tests/e2e/auth/login.spec.ts` (passed today) | a stand and the admin account |
| Admin book edit and delete | price, stock and deletion reach carts and wishlists | `tests/e2e/admin/admin_books_catalog.spec.ts` (passed today) | a stand and the admin account |
| Checkout, orders, stock | built from the cart | only the new tests | |
| Wishlist | "Move to cart" writes both lists | only the new tests | |
| Registration | keeps the guest cart | only the new tests | |
| Order history and invoices | show what the order took from the cart | nothing. By hand: order two books, compare the order and invoice with the cart | a stand with a signed-in user |
| CSV import of books | changes price and stock under carts | nothing. By hand: import a new price, open a cart holding the book | admin account |

Run: `npx playwright test tests/e2e/auth/login.spec.ts tests/e2e/admin/admin_books_catalog.spec.ts --project=chromium`

`profile.spec.ts` and `get-user.spec.ts` are not listed: they share nothing with the cart.

## State left behind

The stand was reset to its starting data. Nothing is left running. Nothing was pushed or filed anywhere; `../MyBooks` is unchanged. `out/` is not committed.
