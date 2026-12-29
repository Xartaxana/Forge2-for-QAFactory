# Add to Cart: test report (2026-12-29)

**What was tested.** Every way a book gets into the cart (catalog card, book page, wishlist "Move to cart", guest cart merge at sign-in, API), and what then uses the cart (cart page, checkout, order). Expected results come from the story XPANBFLFA-44, the application docs and plain logic; each bug file says which.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only; the owner asked to name it this way). Stand: local (http://localhost:3001). Browser: Chromium, driven by Playwright (scripts, tests, and a step-by-step walk), not by a human hand.

**Verdict: not ready from the testing side.** A returning customer who shops before signing in loses the books they chose: sign-in deletes them when the account cart already has something (BUG-01). 30 bugs: 1 critical, 11 major, 18 minor. The product owner answered all ten questions; none is open.

**How good it is.** The basics hold: adding from a card, a book page or the wishlist, stock limits on the server, one shopper's cart being closed to others, a declined card keeping the cart. Weak: moving the cart through sign-in (books lost, checkout stuck), typing quantities, several requests at once, and the total at checkout, which can differ from what is charged.

## Bugs -- 30 (files in out/bugs/)

| No | Severity | What is broken | Who meets it |
|---|---|---|---|
| BUG-01 | critical | Sign-in deletes guest cart books when the account cart is not empty | returning customers |
| BUG-12 | major | Signing in from "Proceed to Checkout" leaves the shopper on the sign-in page | every guest on that path; reloading the cart page gets through |
| BUG-15 | major | The order is charged a total the screen never showed | cart or price changed while checkout is open |
| BUG-04 | major | Cart quantity saves each keystroke; typing 20 gives 2 | anyone typing a two-digit quantity |
| BUG-03 | major | Book page quantity cannot be erased; Backspace then 3 gives 13 | anyone retyping the quantity |
| BUG-05 | major | "Not enough stock" on the book page disappears in under 1 s | shoppers at the stock limit |
| BUG-10 | major | Checkout with more copies than stock never shows the order summary | when stock drops after adding |
| BUG-02 | major | Adds sent at once report success and lose quantity | two tabs, retrying clients (not tried by hand) |
| BUG-14 | major | One cart ordered twice: two charges | requests in the same instant only |
| BUG-13 | major | Merge sent twice at once removes the book from both carts | retries, API clients only |
| BUG-21 | major | Session gone: card, book page and wishlist say success, the account cart gets nothing | expired sessions (cookie removed) |
| BUG-22 | major | Saving a title or price in admin puts sold copies back on sale | admin editing while orders arrive |
| BUG-06 | minor | Adding from a category or page 2 jumps to the unfiltered list | every such add |
| BUG-07 | minor | A failed cart load says "Your cart is empty"; one failed book request blanks the page | during server failures |
| BUG-08 | minor | A failed or interrupted merge still says sign-in succeeded and shows no guest books | during failures |
| BUG-09 | minor | Wishlist "Move to cart" is silent on failure, or says "Moved" when half done | during failures |
| BUG-11 | minor | Very large ids answer 500 | hand-made requests |
| BUG-16 | minor | A book added while an order is being placed disappears | a fraction-of-a-second window |
| BUG-17 | minor | An order of only free books answers 500 | price $0 books |
| BUG-18 | minor | An order above about $21 million answers 500 | extreme data |
| BUG-19 | minor | Two buyers ordering the same two books at once: one gets 500 | same-instant orders |
| BUG-20 | minor | A first-time guest on a slow connection loses one of two quick adds | first visit (latency emulated) |
| BUG-23 | minor | Cart does not warn that stock is below the quantity | stock drops |
| BUG-24 | minor | Two presses on "Move to cart" add two copies | slow network |
| BUG-25 | minor | A deleted book leaves the cart without saying which | admin deletions |
| BUG-26 | minor | Sign-in cuts or drops books without a word | stock drops before sign-in |
| BUG-27 | minor | On phone and tablet widths the pop-up covers the cart link | every add up to 768 px wide |
| BUG-28 | minor | Registering on the way to checkout does not return there | new customers |
| BUG-29 | minor | A line can exceed 999 copies | very large adds |
| BUG-30 | minor | Label says "over $50.00", $50.00 is already free | checkout |

## What was checked

Evidence is under out/evidence/.

| Target | What was tried | Result | Shown by |
|---|---|---|---|
| Book page | add, quantity typing, stock limit, sold out, related books, keyboard only | BUG-03, 05, 21, 27 | ui-walk-1.txt, p3.txt, final-looks.txt |
| Catalog cards | add, search, sort, author, category, pages, double click, keyboard | BUG-06, 20 | ui-walk-1.txt, first-visit-ui.txt |
| Server add call | bad values, stock, parallel adds, other owner, extra fields, huge ids | BUG-02, 11, 29; rest clean | api-probe.txt, api-contract.txt, concurrency.txt |
| Wishlist move | success, stock limit, sold out, double click, failures | BUG-09, 24 | ui-walk-2.txt, p3.txt |
| Guest cart and sign-in | reload, new tab, merge combinations, failed/slow/double merge, register, sign out, another tab | BUG-01, 08, 12, 13, 26, 28 | merge-account-cart-after.png, login-return.txt, api-merge-twice.txt |
| Cart page | quantity, removal, totals, price and stock change, deleted book, failures, 375 px, keyboard | BUG-04, 07, 23, 25 | ui-walk-2.txt, final-looks.txt |
| Checkout and order | totals, declined cards, cancel, stale or parallel requests, two tabs | BUG-10, 14-19, 30 | p4.txt, td-api.txt, concurrency.txt |
| Other places and roles | edited and deleted books, orders, guest, user, admin, unverified | clean for the cart; BUG-22 (admin save) | p4.txt, final-looks.txt |

## Checked and passed

- Repeated adds of one book make one line with the sum (API description) -- test "repeated adds of one book sum into one line"
- Adds over stock, sold out or with quantity 0, -1, 1.5 are refused and change nothing (README) -- test "adds beyond stock or with a wrong quantity are refused and change nothing"
- Another guest cannot see, change or delete my cart lines (plain logic) -- test "one guest cannot see another guest cart", td-api.txt
- A guest's card add shows a message and badge and survives reload (story) -- test "guest adds from a catalog card and the cart survives a reload"
- Three copies from the book page give the right subtotal and total (story) -- test "three copies added on the book page show in the cart with their subtotal"
- A sold-out book cannot be added (the disabled button is accepted by the owner) -- test "a sold-out book cannot be added"
- For a book in both carts the higher quantity wins, either way round (docs/AUTH.md) -- tests "the higher quantity wins: account 2, guest 4" and "account 6, guest 4"
- A saved book moves to the cart and leaves the wishlist, read back from both (plain logic) -- test "a saved book moves to the cart and leaves the wishlist"
- The cart shows the price as it is now after an admin changes it (story "price sync") -- test "the cart shows the price as it is now"
- A press on a card that sold out after the page loaded is refused in words and adds nothing; a freshly loaded card is disabled (owner) -- test "a press on a card that sold out meanwhile is refused and a fresh card is disabled"
- A guest's books are carried into an empty account cart (README) -- api-merge-stock.txt
- Declined, expired-funds and timed-out cards keep the cart and stock; cancelling an order restores stock once (README) -- api-contract.txt (A10, A11), p3.txt
- Six buyers for three copies give exactly three orders (stock limit) -- concurrency.txt (C2)
- Shipping is charged at $49.99 and free from $50.00 after discount, also on a placed order (owner, docs) -- owner-rules-looks.txt
- A one-use promo code taken by someone else between the quote and the order: the order is refused in words (plain logic) -- owner-rules-looks.txt
- The cart and checkout work with the keyboard alone up to the Proceed button (plain logic) -- final-looks.txt

## Tests

tests/api/cart and tests/e2e/cart, committed locally (c65065f, 0840c3e, addcb39, 829fc23), not pushed. Latest runs: tests-item13-5-chromium.txt (the first 21 cart tests), tests-item13-8-owner-rules.txt (10 tests for the owner's rules), tests-item13-9-line-limit.txt (the line limit test), tests-item13-3-regression.txt (2 existing). The first 21 were not run again after the owner's rules: their files gained one test, and page objects and the fixture only gained members.

| Level | New | Existing | Passed | Failed | Not run |
|---|---|---|---|---|---|
| api | 10 | 0 | 5 | 5 | 0 |
| e2e | 22 | 2 | 7 | 17 | 0 |

- The 21 failing cart tests each stop on their own bug: BUG-01, 02, 03, 04, 05, 06, 07, 12, 13, 14, 15 and 21, 22, 23, 24, 25, 26, 27, 28, 29, 30.
- The existing admin catalog test fails on a missing "Admin Dashboard" text before it touches a book (tests-item13-3-regression.txt); cause not investigated. The existing login test passes.
- The tests of BUG-23, 25 and 26 accept any wording about stock, the book's name or the change; a fix that says it in other words may need the pattern widened.
- The test of BUG-22 leaves its ordered book on the stand (an ordered book cannot be deleted); reset the stand to remove it.
Seen to fail on a broken product: 11 of 11 green tests written here (probe-run.txt, tests-probe-final.txt, probe-sold-out-card.txt; the breakage was simulated inside a copy of the test).
- No test for BUG-08, 09, 10 (what should be shown is not specified), BUG-11, 17, 18 (extreme or hand-made data), BUG-16, 19, 20 (timing-dependent).
- A first full three-browser run of the first 15 tests: 18 passed, 27 failed (tests-item13-1.txt). Browser tests do not start in Firefox on this machine; in WebKit guest-cart tests fail because the guest cookie is Secure and the stand is plain HTTP (not a defect: the shop is for HTTPS only). Later tests ran in Chromium only.
- The line limit test was changed at the end: it now accepts a refused add as well as a line held at 999, since the owner's rule names only the limit.
- Registration is limited to 20 an hour per address; one Chromium run of all cart tests uses about 15, so a three-browser run will hit the limit.

## Not checked, and what that risks

- Firefox (does not start: spawn UNKNOWN) and Safari (the guest cart needs HTTPS, the stand is plain HTTP): cart faults specific to them are unknown.
- HTTPS deployment, real phones, screen readers: not available on this machine.
- Session expiry over real time and the 30-day guest cookie: needs control of the clock. BUG-21 was made by removing the session cookie, which is what a browser does when it expires.
- Load and rate limits of cart calls: no requirement, not tried.
- Whether money is taken and refunded in BUG-18 and BUG-19: not observed. Payments are a mock.
- The story's linked test issues (XPANBFLFA-141..167) are not in the export; the tracker is unreachable.

## Questions to the product owner -- all answered (answer r-xxxxxxxx/1)

| No | Answer | Effect |
|---|---|---|
| 1 plain HTTP | HTTPS only | no defect |
| 2 session lost | must ask to sign in | BUG-21 |
| 3 admin save | a defect | BUG-22 |
| 4 stock drop | cart must warn, minor | BUG-23 |
| 5 double click | Add to Cart: two clicks, two copies; Move to cart: one copy | BUG-24 |
| 6 silent changes | new price fine; deleted book and trimming must be told | BUG-25, BUG-26 |
| 7 out of stock | disabled button is right | no defect |
| 8 screen behaviour | stale tabs and short order message fine; pop-up over cart link and no return after registering are bugs; a card is a bug only if active on a page loaded after the sell-out (not seen) | BUG-27, BUG-28 |
| 9 limits | at most 999 per line; free shipping from $50.00 right, label wrong | BUG-29, BUG-30 |
| 10 build | named as the application answers | report updated |

## Regression tests to run because of this task

| Place | How it may suffer | What checks it today | Needs |
|---|---|---|---|
| Sign-in | it runs the guest cart merge | tests/e2e/auth/login.spec.ts (ran here, passed) | any stand |
| Admin book management | price, stock and deletion feed the cart | tests/e2e/admin/admin_books_catalog.spec.ts (fails here before reaching a book; by hand: edit price and stock, delete a book, open a cart holding it) | admin account |
| Orders: history, cancel, invoice | built from the cart; cancel returns stock | nothing. By hand: order, cancel, compare stock and invoice total | a verified user |
| Wishlist save and remove | shares the move-to-cart screen | only the new tests | any stand |

Run: `npx playwright test tests/e2e/auth/login.spec.ts tests/e2e/admin/admin_books_catalog.spec.ts`

The regression list is an estimate from the story and the code; the change itself is not in the repository history.

## Left behind

Stand reset to its seed data. node_modules installed in this repository (npm ci). Four local commits made with a one-off author name (QA tool), no git config changed. core/config/index.ts gained a TEST_SECRET setting (the owner chose to keep it). The stand was reset after the last run. Temporary scripts removed.
