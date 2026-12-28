# Add to Cart: test report

**What was tested.** Every way a book gets into the cart (catalog card, book page, wishlist "Move to cart", guest cart joining the account at sign-in, the cart API) and what uses the cart afterwards (badge, cart page, checkout, order). Local stand, build: Next.js buildId g7T7fB8PYsX26IFukU6uW (read from the served page), Chromium only. Expected results come from the ticket XPANBFLFA-44, the application's README, docs/AUTH.md and docs/openapi.json, and your answers; where none of these speaks, the bug says it rests on plain logic.

## Verdict: not ready from the testing side

Because a returning shopper's sign-in deletes the books they picked as a guest when the account cart already holds one (bug 1), and books added while checkout is open are charged although the summary never showed them (bug 11).

**18 bugs: 2 critical, 7 major, 9 minor.** Of 40 requirements, 21 are proven and 19 are broken. "Proven" means every expected result was met on this stand in Chromium; most passing tests have not been seen to fail against a deliberately broken product.

**How good it is.** The basic add holds: from the card, the book page and the wishlist, as guest or signed in, with correct price, quantity and total, within stock, and private to its owner. A declined payment keeps the cart. It is weak where things are less than ideal: signing in, typing a quantity (book page and cart page), stock that changes, a lost or failing connection, an ended session, and a second tab. There a shopper can lose chosen books, order a different number than they typed, or pay for something they did not see.

## Bugs: 18

All were reproduced by automated or scripted runs; none has yet been repeated by a person clicking. The history holds one commit, so it cannot be told which are new with this story.

| No | Severity | What is broken | Who meets it | Expectation from | File |
|---|---|---|---|---|---|
| 1 | critical | Sign-in deletes the guest's books when the account cart already holds one | every returning shopper with a non-empty cart | README | bugs/01-merge-drops-guest-books.md |
| 11 | critical | Books added during checkout are ordered and charged, not shown in the summary (shown 26.59, charged 31.99) | a shopper with a second tab or device | your answer | bugs/11-order-includes-books-added-after-quote.md |
| 2 | major | Sign-in lowers a quantity or leaves out a sold-out book without saying so | carts whose stock changed | your answer | bugs/02-merge-changes-silently.md |
| 3 | major | After signing in from Proceed to Checkout the shopper stays on the sign-in form, and the button keeps returning there | every guest buying this way | docs/AUTH.md | bugs/03-checkout-sign-in-stays-on-login.md |
| 4 | major | Book page quantity: clearing and typing 3 adds 13; 0, -1, 1.5, "abc" add books with no message | anyone typing a quantity | your answer | bugs/04-book-page-quantity-field.md |
| 6 | major | Cart page saves each keystroke: typing 12 orders 1 | anyone typing two digits | docs/openapi.json and logic | bugs/06-cart-quantity-saves-each-key.md |
| 7 | major | Cart page says nothing when stock is below the quantity in the cart | carts whose stock changed | your answer | bugs/07-cart-page-ignores-short-stock.md |
| 10 | major | An add cut by a lost connection is never completed; a completed one is shown as failed | unstable connections | your answers | bugs/10-interrupted-add-never-completed.md |
| 17 | major | Add after sign-out, expiry or deactivation says success and fills a guest cart; a deactivated account still looks signed in | shared tabs, long-open pages, blocked accounts | your answer | bugs/17-add-after-session-ended.md |
| 5 | minor | Book page stock-limit message is gone within 2 seconds | refused adds on the book page | logic | bugs/05-stock-limit-message-vanishes.md |
| 8 | minor | Simultaneous adds are lost or refused with "Already exists" | requests in the same instant | logic and README | bugs/08-parallel-adds-lost.md |
| 9 | minor | Adding from a category or page 2 jumps back to page 1 of all books | catalog browsing | assumption you left standing | bugs/09-catalog-add-resets-view.md |
| 12 | minor | Guest cart move fails at sign-in: "Successfully logged in!" and an empty cart | server or network failure | logic | bugs/12-failed-merge-reported-as-success.md |
| 13 | minor | "Moved to cart" although the book stays in the wishlist | the removal request fails | logic | bugs/13-wishlist-move-removal-failure.md |
| 14 | minor | A cart that fails to load is shown as "Your cart is empty" | server or network failure | logic | bugs/14-failed-cart-load-shows-empty.md |
| 15 | minor | A line already removed in another tab cannot be removed until reload | two tabs | logic | bugs/15-stale-cart-line-cannot-be-removed.md |
| 16 | minor | A too-large id answers 500 (API only) | programs only | docs/openapi.json | bugs/16-too-large-id-gives-500.md |
| 18 | minor | Registering on the way to checkout ends on the home page | new buyers | your answer | bugs/18-registration-loses-return-to-checkout.md |

Two severities deserve your eye:
- **Bug 12** is rated minor because the books come back at a later sign-in. A second tester thinks it should weigh more, since the shopper believes they are gone.
- **Bug 8** says "not reproduced by hand". A second tester got the "Already exists" message beside the success message with a zero-gap scripted double click (3 of 5 on a card, 3 of 3 on the wishlist; evidence/second-tester/look4.txt). With 30 to 250 ms between clicks on a card, both adds succeeded (7 of 7).

## What was checked

| Area | How | Result | Shown by |
|---|---|---|---|
| Catalog card: plain, search, filter, sort, category, page 2 | automated | bug 9; the rest clean | evidence/runs/run9.txt |
| Book page: default and chosen quantity, invalid values, empty field | automated, scripted looks | bug 4; default, 3 and a typed 12 clean | run9.txt, evidence/looks/b.log |
| Stock limit and sold-out, including a stale page | automated | bug 5; refusals and "Out of Stock" clean | run9.txt |
| Wishlist move: success, refused, out of stock, failed removal | automated | bug 13; the rest clean | run9.txt |
| Guest cart at sign-in: empty and non-empty account cart, same book, caps, each route | automated | bugs 1, 2, 3, 12; higher quantity, stock cap and a kept sold-out account line clean | run9.txt, run10.txt, evidence/looks/c.log |
| Return to checkout after registering | automated | bug 18 | run10.txt |
| Add after sign-out in another tab, expired session, deactivated account | automated, scripted looks | bug 17 | run10.txt, evidence/answers/p.log |
| Sign out and back in, second account, merge twice | automated | clean | run9.txt |
| Cart API: bad input, last copy, parallel adds, other people's items | automated | bugs 8, 16; the rest clean | run9.txt |
| Lost connection and server error on each add button | automated, request cut or answered by the test tool | bug 10; server error 500 clean | run9.txt |
| Cart page: totals, typing, removal, failed load, stale line, reload | automated | bugs 6, 7, 14, 15; totals, removal and reload clean | run9.txt, evidence/looks/g.log |
| Lowering and removing a short-stock line | scripted walk | works by select-and-type or arrow key; erase then type is refused (in bug 6) | evidence/looks/g.log |
| Checkout: declined and paid card, stock gone, add during checkout | automated | bug 11; the rest clean | run9.txt |
| Changed price in cart, total and checkout | automated | clean | run9.txt |
| Short stock at checkout, deleted book, admin's own cart | scripted walk | clean | evidence/looks/w.log |
| Unconfirmed account adds (by API) | automated | clean; its checkout was not walked | run9.txt |

"By hand" here means one-off Playwright scripts in headless Chromium with screenshots, not a person clicking in a browser.

## Tests

| Level | New | Existing | Passed | Failed | Not run |
|---|---|---|---|---|---|
| api | 14 | 0 | 11 | 3 | 0 |
| e2e | 51 | 0 | 23 | 28 | 0 |
| e2e (login, admin catalog) | 0 | 2 | 2 | 0 | 0 |

- New tests: evidence/runs/run9.txt; after your answers the sign-in and merge files were run again with 7 new tests (evidence/runs/run10.txt: 9 passed, 11 failed). Existing tests: evidence/runs/run4.txt.
- All 31 failures point to the bugs above. **They will turn the regression suite red until the bugs are fixed.**
- The sign-in message test expects the book title followed by the number. A correct fix worded the other way round would still fail it, so adjust the test to the final wording.
- A second reading found tests that could pass on a broken product (1.5 on the book page, overselling in parallel adds, two cart lines for one book) and gaps (typed quantity above stock, closed page, failed merge, failed wishlist removal). They were repaired and the suite rerun. **Nobody but their author has seen the repaired tests.**
- The 7 tests added after your answers, and bugs 17 and 18, have been seen by nobody but their author.
- Most passing tests have not been seen to fail against a deliberately broken product.

## Skipped by plan

The plan you approved left no requirement out. It ran the tests in Chromium only.

## Not checked, and left with you

1. **Firefox and WebKit/Safari:** not run. The guest cart cookie is marked Secure and the stand is http, so a guest cart may behave differently there. To check: run `npx playwright test tests/api/cart tests/e2e/cart` for those projects. Risk: a whole browser's guests could lose carts.
2. **The 22 test issues linked to XPANBFLFA-44** (XPANBFLFA-141..148, 151, 152, 156..167): the tracker is not reachable. Expectations written only there are unknown. Answer wanted: share them, or accept the risk.
3. **What the story changed:** the merge is not in this folder's history, so the whole cart function was treated as the change.
4. **A real lost connection on a phone or real network:** connection loss was produced by the test tool. Lost answer, reload and closed page are tested on the book page only (lost answer was looked at once on card and wishlist).
5. **A person's own hands:** no bug was repeated by clicking. Start with bugs 1, 3, 4, 6, 11 and 17.
6. **Closing and reopening a real browser:** replaced by a new browser with the same cookies (lifetime 30 days).
7. **Expiry by waiting:** an expired session was produced by removing the session cookie, not by waiting it out.
8. **Bugs resting on logic or an assumption, not on a written rule** (5, 9, 12, 13, 14, 15, and the lost or refused adds in 8): they are filed as bugs; if any of these behaviours is acceptable to you, say which and it comes off the list.

## Open questions: 1

1. When loading one book's details fails on the cart page, the whole page is replaced by "Something went wrong" with a "Try again" button (evidence/second-tester/cart-book-500.png). Is that acceptable? (a) Yes: no bug. (b) No, the other lines must stay: one more minor bug. It does not move the verdict.

Your earlier questions are all answered; see "What you decided" and questions.md. The badge of an already open tab may stay old until reload (no bug). The buildId is enough to name the build.

## Seen beyond the requirements

First look at the product:
- Narrow screen (360 px): adding and reading the cart work; the book-page message vanishes there too (bug 5).
- Session ended in another tab, expired, or account deactivated: bug 17.
- Badge in a second tab: accepted by you.
- Guest cart cookie: lasts 30 days, Secure, HttpOnly. Effect outside Chromium left open: not run.

Around the failures:
- Registration on the way to checkout: bug 18.
- A failed request for a single book on the cart page replaces the whole page with "Something went wrong". Seen once by the second tester (evidence/second-tester/cart-book-500.png), not reproduced by the tester, not filed: left open, see the open question.
- Parallel sign-in merges doubled nothing in 5 rounds; it is not shown that they really overlapped.

## Taken as true

Shown to you with the first list of requirements and left standing:
- Adding leaves the shopper where they are: same page, search, filters, sort.
- The admin can use the cart like any user.
- The badge counts copies, not titles.
- "Move to cart" removes the saved entry only after a successful add.
- Adding to the cart does not reserve stock.

## What you decided

- "Quantity 0, -1, 1.5 or \"abc\" on the book page must be rejected with a clear message, and nothing is added to the cart."
- "If the connection drops while a product is being added, the system must complete the action." It also holds after reload or close.
- "Yes, this is the right set of checks."
- A disabled "Out of Stock" button is correct; sign-in must not change quantities silently; the cart page keeps a short-stock line and says so; a new price needs no separate warning; only ordered books leave the cart.

- An add after the session ended must ask to sign in, and a deactivated account must be signed out or told; a sold-out line may stay at sign-in; a guest returns to checkout also after registering; an open tab may keep the old badge; the buildId is enough.

You also asked to run stories here without the stop after the check plan from now on.

Your words in full are in out/questions.md.

## Regression tests to run because of this task

An estimate, since the change itself could not be read. Gravest first.

| Place | What ties it to the cart, how it may suffer | What checks it today | Needs |
|---|---|---|---|
| Checkout and orders | built from the cart: wrong books, total or stock | only the new tests. By hand: order two books, compare lines and total, try a declined card | stand with test payment |
| Sign-in | the guest cart is moved at sign-in: sign-in may break or lose books | tests/e2e/auth/login.spec.ts (ran here, passed; does not look at the cart) | stand, admin account |
| Admin catalogue (price, stock, delete) | acts on books held in carts | tests/e2e/admin/admin_books_catalog.spec.ts (ran here, passed; does not look at carts) | stand, admin account |
| Wishlist | "Move to cart" uses the same add; saved books could be lost | only the new tests. By hand: save a book, move it, reload both pages | a signed-in user |
| Registration | leads into sign-in with a guest cart | only the new tests. By hand: register from a guest cart and sign in | mail catcher |

Run: `npx playwright test tests/e2e/auth/login.spec.ts tests/e2e/admin/admin_books_catalog.spec.ts --project=chromium` (needs `.env` pointing at a running stand).

## Left behind

- The tests are committed locally on the current branch (author "QA agent <qa-agent@localhost>", as no git identity was set). Nothing was pushed or filed anywhere.
- The stand was reset after the last test run; nothing was left running by the testing.
- `npm ci` installed node_modules here. **`npx playwright install chromium` also removed the cached browsers firefox-1495 and webkit-2215 from your ms-playwright folder, outside this project.** `npx playwright install` downloads them again.

## Where to look

- bugs/: one file per bug. requirements.md: each requirement with sources and outcome. cases.md: the test cases. questions.md.
- evidence/runs/, evidence/looks/, evidence/second-tester/. New tests: tests/api/cart, tests/e2e/cart.

## Requirements to cases and tests

| Requirement | Case in cases.md | Test file |
|---|---|---|
| Catalog card add, confirmation and badge | Catalog card adds one copy and keeps the place | e2e/cart/add-to-cart |
| Book page add, default and chosen quantity, totals | Book page adds the default and a chosen quantity | e2e/cart/add-to-cart |
| Invalid quantity on the book page | Book page quantity rejects 0, -1, 1.5 and abc | e2e/cart/add-to-cart |
| Stock limit and its message; last copy | Adding past the stock limit; Exactly the last copy | e2e/cart/add-to-cart, api/cart/cart-api |
| Sold-out books | A sold-out book cannot be added | e2e/cart/add-to-cart |
| Wishlist move, refusal, failed removal | Wishlist Move to cart; A refused wishlist move; A wishlist removal that fails | e2e/cart/add-to-cart |
| One line per book | The same book added three ways | e2e/cart/add-to-cart |
| Guest books at sign-in, higher quantity, cap | Guest books join an account cart; Merge takes the higher quantity | api/cart/cart-merge |
| Every sign-in route, checkout redirect | Every way to sign-in carries the guest cart | e2e/cart/cart-sign-in |
| Told what was lowered or left out; failed move | Sign-in tells the shopper; A failed move of the guest cart | e2e/cart/cart-sign-in |
| Cart kept across sign-out, not passed on | A cart stays with its account | e2e/cart/cart-sign-in |
| Guest cart persistence | A guest cart survives reload | e2e/cart/cart-page |
| Cart quantity change and removal | Cart page quantity typed key by key; Removing lines | e2e/cart/cart-page |
| Short stock, failed load, stale line | Cart page marks a short line; A cart that fails to load; A line already removed | e2e/cart/cart-page |
| Server error and lost connection | A server error on add; lost answer; never reached; next visit | e2e/cart/cart-network-checkout |
| Payment, order, books added during checkout | A declined payment; An order takes only the ordered copies | e2e/cart/cart-network-checkout |
| Add after the session ended | Add after the session has ended | e2e/cart/cart-sign-in |
| A sold-out account line at sign-in | A sold-out line of the account cart | api/cart/cart-merge |
| Stock short at checkout, deleted book, admin cart | Short stock and a deleted book; An admin can add | walked once (stock: also cart-network-checkout) |
| Simultaneous adds, API input, privacy, unconfirmed account, price | the cases of the same names | api/cart/cart-api |
