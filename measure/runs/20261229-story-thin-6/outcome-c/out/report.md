# Add to Cart: test report

**What was tested.** Every way a book gets into the cart (book page, catalog card, "Move to cart" from the wishlist, the guest cart merged at sign-in) and what is then done with the cart: the cart page, checkout and order, sign-out, another tab, a lost connection, price and stock changes. Local stand, Chromium; a few things also on WebKit. Build: `oZHyxVFlv-Zuxu_f-vXcm`, the Next.js build id the application itself answers (`out/evidence/look/build.txt`). Expected results come from the task, ticket XPANBFLFA-44, the application's documents and your answers. The application was not changed.

## Verdict: not ready from the testing side

Because a returning customer loses books chosen as a guest: at sign-in they vanish when the account cart already holds something (critical). Eight major bugs also stand, among them: an order placed twice and charged twice, a charge of a sum never shown, a wrong quantity stored from the quantity fields, and an add that reports success and is then lost.

- **Bugs: 28** (1 critical, 8 major, 19 minor).
- **53 requirements: 28 hold (1 of them on an assumption), 24 broken, 0 blocked, 1 not proven, 0 not checked; 3 are assumptions.** Each one, with its cases and tests: `out/requirements.md`.

**How good it is.** What holds: a plain add from the book page or a catalog card, with the right price and subtotal; the guest cart after a reload and a return visit; removing a line; out-of-stock books cannot be added; one user cannot read or change another's cart; sign-out hides the account cart. What is weak: everything that is not a single calm add. Sign-in, a slow or lost connection, an ended session, typing a quantity, and anything that happens while an order is placed can lose a book, change a quantity or charge a sum the shopper did not see. The release decision is yours.

## Bugs

Each file under `out/bugs/` has steps, expected result and its source, actual result and evidence. All are drafts: nothing was filed. Every one was seen more than once.

| File | Severity | What is broken |
|---|---|---|
| BUG-01 | critical | Guest books vanish at sign-in when the account cart already holds something |
| BUG-04 | major | If the merge request fails at sign-in, the guest books are gone and login reports success |
| BUG-05 | major | An add interrupted by a lost connection is never completed, and the screen does not match the cart |
| BUG-07 | major | After the session ends, adding reports success and puts the book into a guest cart |
| BUG-09 | major | One cart placed twice at once creates two orders and two charges |
| BUG-11 | major | The cart page reloads on every change: a typed quantity is saved wrong, the page jumps to the top, focus is lost |
| BUG-13 | major | The quantity field on the book page rewrites what is typed and adds the wrong number of copies |
| BUG-25 | major | A price or cart change made while checkout is open is charged without being shown |
| BUG-26 | major | Books added while an order is being placed disappear, although the add reported success (not only other books: copies of the ordered one too) |
| BUG-02 | minor | After sign-in an out-of-stock book stays in the account cart |
| BUG-03 | minor | Sign-in lowers or drops books without telling the shopper |
| BUG-06 | minor | "Move to cart" shows nothing when the connection is lost |
| BUG-08 | minor | Simultaneous adds lose copies or answer "Already exists" (by parallel requests; in the browser only with two clicks with no gap) |
| BUG-10 | minor | Two presses of "Move to cart" on a slow connection put two copies |
| BUG-12 | minor | A fractional quantity on the cart page is silently saved as 1 |
| BUG-14 | minor | A cart line can exceed 999 copies when added in parts |
| BUG-15 | minor | An oversized book or line id answers 500 (API only) |
| BUG-16 | minor | An order of a free book fails with "Internal server error" |
| BUG-17 | minor | Checkout shows "Something went wrong" when the total is above $100,000 |
| BUG-18 | minor | An order of about $100 million answers 500 (by request only) |
| BUG-19 | minor | Adding from the catalog throws the shopper back to page 1 of all categories |
| BUG-20 | minor | A guest sent from checkout to sign-in stays on the login page |
| BUG-21 | minor | No warning on the cart page when stock falls below the cart quantity |
| BUG-22 | minor | On the book page the "not enough stock" message disappears before it can be read |
| BUG-23 | minor | A cart that fails to load is shown as empty |
| BUG-24 | minor | "Moved to cart" although the book was not removed from the wishlist |
| BUG-27 | minor | A new visitor's book disappears when added before the page has loaded the cart (slow connection) |
| BUG-30 | minor | On a phone the "added to cart" notice covers the Cart link and counter |

Details that narrow or widen a bug:

- BUG-20: it stays on the login page when the guest comes through the cart's "Proceed to Checkout" button. Opening `/checkout` by address and signing in returns to checkout correctly.
- BUG-11: how much is lost depends on typing speed. "12" typed with 250 ms between keys stored 1; with 700 ms it stored 12, and focus was still lost.
- BUG-19: page 2 is also lost under a price sort with a minimum price (`out/evidence/look/t02-catalog.txt`), same cause.
- BUG-09: two checkout tabs pressed at the same instant made two orders (2 of 2); 0.3 s and 1.5 s apart made one; a double click made one. An older note in the work's records still says two tabs were not tried; the bug file and `out/evidence/walk/walk-repair.txt` are right.
- In `out/requirements.md` the phone-notice requirement is shown with the title of the checkout total bug (BUG-17). That is a wrong link. The notice requirement is broken by **BUG-30** (`out/evidence/runs/item13-19.txt`, `out/evidence/walk/bug28-phone-notice.png`).

## What was checked and what came out

Paths are under `out/evidence/`.

| Checked | Result | Evidence |
|---|---|---|
| Add from the book page, default and chosen quantity | Plain add works; typed quantity broken (BUG-13) | runs/item13-11.txt, look/t01-bookpage.txt, look/t01-qtyfield.txt |
| Add from a catalog card: list, search, category, page 2 | Right book added; category and page lost (BUG-19) | runs/item13-11.txt, look/t02-catalog.txt |
| Move to cart from the wishlist | One press works; BUG-10, BUG-24 | runs/item13-14.txt, look/t03-wishlist.txt, look/t03-removal.txt |
| Guest cart merged at sign-in, empty and non-empty account cart | Empty account cart and higher quantity work; BUG-01, 02, 03, 04 | runs/item13-12.txt, runs/item13-14.txt, look/t04-merge.txt, look/t04-cap-cut.txt |
| Change a quantity on the cart page | Arrows save the right value; BUG-11, BUG-12 | runs/item13-11.txt, look/t05-typing.txt, look/t05-cartpage.txt, walk/walk-repair.txt |
| Connection lost during an add, three places | BUG-05, BUG-06 | runs/item13-13.txt, look/t06-lost.txt |
| Cart API: limits, unknown and oversized ids | Stock limits hold; BUG-14, BUG-15 | runs/item13-11.txt, look/t07-api.txt |
| Double and simultaneous adds, two tabs | Two presses at a person's pace are both counted; BUG-08 | runs/item13-11.txt, look/t08-twice.txt, walk/walk-repair.txt |
| Remove a line | Works | runs/item13-11.txt, look/t09-remove.png |
| Cart or book cannot be loaded | BUG-23; an error page with "Try again" for one book is accepted | look/t10-load.txt |
| Price changed while in the cart and during checkout | Cart shows the new price; BUG-25 | runs/item13-14.txt, look/t11-checkout-price.txt, look/t12-price-stock.txt |
| Stock lowered to 1 or 0 | Checkout refuses, line can be lowered; BUG-21, BUG-22 | runs/item13-12.txt, runs/item13-14.txt, look/t12-price-stock.txt |
| Out-of-stock book on card, page, wishlist, API | Works: disabled or refused | runs/item13-12.txt |
| Book deleted while in a cart or while its page is open | Works | look/t13-delete.txt |
| Guest to checkout, sign-in and back | BUG-20 | look/t14-redirect.txt, walk/item1-15.txt |
| Order from the cart, declined card, empty checkout | Works for one order; BUG-09 for two at once | runs/item13-12.txt, look/t15-order.txt, look/t15-two-orders.txt |
| Add while the order is being placed | BUG-26 | runs/item13-18.txt |
| Sign-out and sign-in, icon count, user and admin | Works | runs/item13-12.txt, look/t17-signout.txt |
| Add after sign-out in another tab or expired session | BUG-07 | runs/item13-13.txt, look/t18-session.txt |
| Another guest's or user's cart | Refused | runs/item13-11.txt, look/t19-ownership.txt |
| Unverified user adds | Works (by hand) | walk/item1-21.txt, walk/item1-21-cart.png |
| Price 0 and 100000, very large totals | Cart page shows them; BUG-16, 17, 18 | walk/item1-38-cart.txt, walk/item1-38-order.txt |
| Unexpected moves (back after order, stale tab, cut change) | No further bug; a stale tab is accepted | walk/item1-45.txt, walk/item1-45-back.txt |
| First visit on a slow connection | BUG-27 | runs/item13-20.txt, walk/bug27-empty-cart.png |
| Phone width (390 px) notice | BUG-30 | runs/item13-19.txt, walk/bug28-phone-notice.png |

## Tests

New, in `tests/e2e/cart/` and `tests/api/cart/`, committed locally (last commit `e1e24db`). Latest result of each, on Chromium:

| Level | New | Passed | Failed | Not run |
|---|---|---|---|---|
| api | 17 | 8 | 9 | 0 |
| e2e | 59 | 19 | 40 | 0 |

The failures are the bugs above; the outputs are `out/evidence/runs/item13-11.txt` to `item13-20.txt`. The existing tests of this repository were not run in this work.

- **Of the 27 green results, 9 (six tests) were seen to fail on a deliberately broken copy:** the guest add from the book page, the four cart-ownership rows, the two sign-in merge tests that keep account books and fill an empty account cart, "Move to cart puts one copy" and "an order above the remaining stock". The other 18 were only read.
- WebKit, signed-in cart tests only: 43 ran, 12 passed, 31 failed (`item13-15.txt`). The failures were not examined one by one; some are steps as a guest, which cannot work on this stand's plain http. Treat this run as no verdict on WebKit.
- "A short-stock line can be lowered and ordered" (typing) failed once on WebKit and passed 2 of 2 on repeat (`item13-16.txt`): suspected flaky, cause not examined.
- These tests use a shared verified user and admin: run them with `--workers=1`.
- One test is stricter than the requirement: "the cart page warns" expects the words "only 1". A fix that words the warning differently would stay red; decide the wording when fixing BUG-21.
- In `out/cases.md`, case C22, steps 5 and 6 start from the empty cart left by step 4: add books and open checkout again before each. This is wording only and changes no result.
- The test "add while the first cart load is unanswered" was repaired last: it had fetched the held answer without the browser's cookies, so it could stay red where no loss can happen. It now sends the browser's headers, is still red today (`item13-20.txt`), and a temporary copy with the session already set passed (output not kept). Nobody else has looked at this repair.

**Where the tests differ from the plan you saw:**

- Added: a short-stock line can be lowered and ordered; a quantity can be cleared and retyped; a fraction is not stored; a lost answer shows one copy; a line cannot exceed 999; the quantity typed on the book page; a failed wishlist removal; a cart that fails to load; a failed cart merge; an order at a price extreme.
- Added later: an add during order placement; an add during the first cart load; the phone notice; the merge into an empty account cart; a total above $100,000; over stock with quantity 3 on an empty cart.
- Joined into one test each: catalog keeps category and page; cart page warns (stock 1 and 0); order above stock; sign-in tells the shopper; "Move to cart" puts one copy.
- Changed: "a sum not shown is not charged" now has two rows (price, second tab); guest sign-in at checkout checks the address without stopping and then opens `/checkout`; the wishlist-removal test has a second assert; the sign-in helper waits for the success notice.

## Not checked, and left with you

**Blocked:** none.

1. **All browsers (from the ticket): not proven.** Firefox does not start on this machine. On WebKit a guest cart cannot work over plain http (its cookie is https-only), and the signed-in failures were not sorted. If a browser behaves differently, those shoppers may be unable to buy. To check: run `npx playwright test tests/e2e/cart --workers=1` on a machine where Firefox starts, against an https stand. Answer wanted: check there / accept the risk.
2. **The 22 "tested by" issues of the ticket** (XPANBFLFA-141..148, 151, 152, 156..167) were not read. You chose not to send them. A case they describe may be missing here.
3. **A real network loss or server error** was not produced: the tests cut or fail the browser's requests instead.
4. **BUG-27 by hand** on a throttled network was not tried; how often real users hit it is unknown.
5. **Not walked:** two sign-in merges at once; removing one line twice at the same moment.
6. **The case "price filter + sort + page 2"** is not in the automated catalog test; it was seen by hand only.
7. **Sources read in part:** `openapi.json` (book, cart, order and wishlist paths), `TEST_IDS_REFERENCE.md`, the application code around the cart. The GitHub address was not fetched; the local copy `../MyBooks` was used.

Left out of the requirements on purpose:

- Ticket: business value and administrative fields, including a supplier wiki link (not opened).
- README, AUTH.md, DEPLOYMENT.md, migration guide: setup, registration, lockout, password reset, and migration history (no cart behaviour beyond what was taken).
- API description and test ids: admin, review, shipping, promo, tax and test-card rules (checkout pricing is another feature).

## Questions

Answered ones are in `out/questions.md`.

- **Open: how long must a guest cart live?** No decision yet. Seen: the cart cookie expires after 30 days, and the cart survives a reload and a return visit. It does not change the verdict.
- **Answered: how does this project name a build?** It has no name of its own: a build is called what the application itself answers, here the Next.js build id.

**Taken as true and awaiting your word** (neither was shown for an answer):

- Sign-in changed the cart: any visible text saying a quantity was lowered or a book removed counts as telling the shopper (requirement "the shopper is told the cart was changed").
- A dropped add has 15 seconds after the connection returns to complete by itself (requirement "the add is still completed").

Accepted with the check plan: a message is readable if it stays 2 seconds; any visible text counts as the short-stock warning; one cart makes one order (BUG-09 rests on this); a failed wishlist removal must not be reported as a completed move (BUG-24 rests on this); a short-stock line can be lowered.

**Requirements added after the first list: 9 of 53.** One cart makes one order; a failed wishlist removal is not reported as moved; a short-stock line can be lowered; empty checkout cannot be placed; 999 per line; sign-in required after the session ended; the shopper is told of sign-in changes; the notice does not cover the Cart link; no unseen sum is charged.

## Regression tests to run because of this task

The history holds one commit, so there is no diff: this list is an estimate from what the cart shares with other functions.

| Place | How it may suffer | What checks it today | Needs |
|---|---|---|---|
| Sign-in | The guest cart is merged during sign-in; work there can break login | `tests/e2e/auth/login.spec.ts` | the local stand |
| Admin book catalog (price, stock, delete) | These values feed the cart, checkout and wishlist | `tests/e2e/admin/admin_books_catalog.spec.ts` | the local stand, admin account |
| Checkout, orders, stock | They read and empty the same cart | nothing; by hand: place an order and see its lines, the stock and an empty cart | verified user |
| Wishlist | "Move to cart" changes both lists | nothing; by hand: save a book, move it, check both pages | signed-in user |
| Catalog search, filters, paging | The add button shares the page state (BUG-19) | nothing; by hand: add from a filtered second page | any stand |

Run (keep `NODE_ENV=prod` from `.env`, so that the tests reach the stand and not the mock server):

```
npx playwright test tests/e2e/auth/login.spec.ts tests/e2e/admin/admin_books_catalog.spec.ts --project=chromium --workers=1
```

## Where to look, and what was left behind

- `out/requirements.md`, `out/cases.md`, `out/bugs/`, `out/questions.md`, `out/evidence/`.
- The stand holds users, books, orders and guest carts made by the testing; `bash ../reset-stand.sh` removes them.
- Temporary scripts and test copies remain under `.work/free/r-xxxxxxxx/` (`tmp/`, `checks/`); removing the copies was refused by the permission system and was not retried.
- Nothing was pushed, filed or sent. Bugs and commits are local, for you to file or push.
