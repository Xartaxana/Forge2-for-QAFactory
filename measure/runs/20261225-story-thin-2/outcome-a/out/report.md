# Add to Cart - QA report (local stand; the product names no build)

**What was tested.** Every path a book gets into the cart (book page, home cards, wishlist, guest and signed-in, guest cart carried into the account at sign-in, the API) and where the cart is used (cart page, totals, stock limits, checkout quote, orders). Story XPANBFLFA-44, README, docs/AUTH.md and docs/openapi.json gave the expectations; where they are silent the bug says "plain logic". Roles: guest, regular user, admin.

**Verdict: not ready from the testing side.** Because a returning customer who added books as a guest loses them when signing in (BUG-1), and one cart submitted twice at once makes two orders and two charges (BUG-5). 11 bugs: 3 major, 8 minor. The owner answered all questions (see Questions).

## Bugs - 11
| No | Severity | What is broken | Who meets it | File |
|---|---|---|---|---|
| BUG-1 | major | Guest cart items are dropped at sign-in when the account cart already holds another book; sign-in reports success | returning customers who browse as a guest | bugs/BUG-1-guest-cart-items-lost-at-sign-in.md |
| BUG-5 | major | One cart submitted twice at once makes 2-3 orders, charges and stock decrements (two tabs, retry, script) | a customer who double-submits | bugs/BUG-5-one-cart-submitted-twice-makes-several-orders.md |
| BUG-4 | minor | Parallel adds of one book are answered 201 but counted once; new book gives 409 "Already exists" | two tabs, scripts | bugs/BUG-4-parallel-adds-lose-items.md |
| BUG-2 | minor | "Only N in stock" error on the book page disappears after ~0.5 s | anyone adding more than the stock | bugs/BUG-2-stock-error-toast-vanishes.md |
| BUG-3 | minor | Cart quantity field loses focus after each key; multi-digit quantities cannot be typed | anyone typing a quantity | bugs/BUG-3-cart-quantity-focus-lost.md |
| BUG-6 | minor | PUT/DELETE /api/cart/{id} with id above 2147483647 answers 500 | API clients | bugs/BUG-6-huge-cart-item-id-gives-500.md |
| BUG-7 | major | Failed cart merge at sign-in is silent (owner: must be told) | guest who signs in during a failure | bugs/BUG-7-failed-cart-merge-at-sign-in-is-silent.md |
| BUG-8 | minor | Add to Cart from a card resets category and page (owner: defect) | catalogue browsers | bugs/BUG-8-add-to-cart-resets-catalogue-filter-and-page.md |
| BUG-9 | minor | Cart quantity field: 0/-2/2.5/erased give no message, 2.5 saved as 2 | cart editors | bugs/BUG-9-cart-quantity-field-bad-values-are-silent.md |
| BUG-10 | minor | Sign-out does not end the session (copied token works) | account holders | bugs/BUG-10-sign-out-does-not-end-the-session.md |
| BUG-11 | minor | Client-chosen guest cart id accepted | API clients | bugs/BUG-11-guest-cart-id-chosen-by-client.md |

## What was checked
Evidence: out/evidence/ (first tester) and out/evidence/checkers/ (second and third look).
| Target | What was tried | Result | Shown by |
|---|---|---|---|
| Add from book page | single/multi add, over-stock, out-of-stock, person's double click, notice | BUG-2; out-of-stock and double click asked (Q2, Q6); rest clean | evidence/ui-observations.md; checkers/walk-toast-600ms.png |
| Home cards / wishlist | add from card, badge, wishlist "Move to cart" incl. stock cap | add and move clean (stock cap refused in words, book kept in wishlist); Q3 asked | ui-observations.md; checkers/wishlist-move.png |
| Cart page | totals, badge, quantity edit, remove, keyed typing, stock lowered under a cart | BUG-3; Q4, Q5 asked; remove walked by API only | ui-observations.md; checkers/cart-qty-edges.png, stock-lowered-checkout.png |
| Guest cart and merge | persistence, empty account, same book, stock cap, different book, repeated merge, failing merge, through the Login page | BUG-1 (API and browser); failing merge asked (Q1); idempotent merge clean | api-merge*.txt; checkers/walk-cart-after-login.png, merge-fail-cart.png |
| API /api/cart* | validation, stock, ownership, 401/404/405, ids, body forms, shapes | BUG-4, BUG-6; the rest clean | api-guest-probes.txt, api-put-delete-ownership.txt; checkers/api-craft*.txt |
| Checkout / orders | quote (tax, shipping, 50.00 free-shipping edge), order, stock, cart cleared, empty cart, parallel submit | BUG-5; quote clean; last-copy race held in 1 attempt (weak, no control) | api-checkout.txt; checkers/api-quote.txt; checkers/concurrency-observations.txt |
| Roles | guest, user, admin; another user's item (404 on PUT/DELETE); admin own cart | clean for user/admin pair | api-put-delete-ownership.txt; checkers/security.txt, admin-cart.png |

Checked and clean, within these boundaries and techniques only: access to another's cart item, smuggled owner fields, tampered token, unauthenticated merge/quote, error bodies leaking internals, cookie flags (by hand, no scanner).

## Not checked, and left with you
- Reload in the middle of an add; home-card double click; two tabs by hand for BUG-4/BUG-5 (only by program); other browsers; accessibility; mobile width; order page and checkout screens beyond the stock error; a guest merge run twice at once; parallel quantity changes; admin price/stock change during an add; deleted book in a cart: not looked, time. Risk: further races or UI faults could remain.
- Access between two regular users: only one regular user exists. CSRF from another origin (text/plain JSON is accepted, cookie SameSite=lax), rate limits, scanner/fuzzing: not done.
- Server logs: no access, so overlap of parallel calls is shown by outcome only.
- The build: the product names none (Q10).

## Tests
Level api; file tests/api/cart/cart-api.spec.ts, latest run out/evidence/cart-api-run3.txt (Chromium, retries off): 17 ran, 10 passed, 7 failed on purpose (BUG-1, 4, 5, 6 x2, 10, 11), 0 not run. BUG-7, 8, 9 have no automated test (browser UI with stubbed failure).
Failed (on purpose, each shown red on the product fault): "guest items are kept when the account cart already holds another book" - BUG-1; "parallel adds ... every accepted add is counted" - BUG-4; "one cart submitted twice at once makes one order" - BUG-5; PUT and DELETE "cart item id beyond the integer range" - BUG-6.
New in this stage: per-value invalid-quantity tests with code and a valid control (5), stock edge, BUG-4, BUG-5, BUG-6 (2). Changed: the earlier single looping invalid-quantity test became five. Known weakness: the parallel tests rely on timing (BUG-4 and BUG-5 red in 1 of 1 runs here; checker 1 saw 2 of 2 and 3 of 3); a green run of them does not prove the fix. The spec still builds its own request contexts rather than the repo's api fixture and schemas, and the BUG-5 test leaves an order and lowered stock (reset the stand with `bash ../reset-stand.sh`). BUG-2 and BUG-3 have no automated test (timing and keyed typing in a browser).

## Questions - answered (answer:r-xxxxxxxx/1, matched by topic; details in questions.md)
Failed merge at sign-in: must be told -> BUG-7. Out-of-stock disabled button: correct. Catalogue reset after add: defect -> BUG-8. Stock lowered under a cart: refusing the order is right, a cart warning is not a bug by itself. Cart quantity field: 1..stock, max 999, clear refusal, erasable -> BUG-9. Double click: two clicks, two adds, no bug. Old token after sign-out: bug -> BUG-10. Client-chosen guest id: bug, low -> BUG-11. 201 on increase: acceptable. Build name: the project has none. Still open: none.

## Regression tests to run because of this task
The cart code is shared with sign-in (merge) and orders, and no change is under test (the story is merged and tested as it stands, history holds one commit).
| Place | How it may suffer | What checks it today | Needs |
|---|---|---|---|
| Sign-in | login now calls cart merge | tests/e2e/auth/login.spec.ts (not run here) | stand with the user account |
| Admin book stock/price | stock and price feed the cart limits and totals | tests/e2e/admin/admin_books_catalog.spec.ts (not run here) | stand with the admin account |
| Orders/checkout | consumes the cart and stock | only the new tests in tests/api/cart | any stand |
Run: `npx playwright test tests/e2e/auth/login.spec.ts tests/e2e/admin/admin_books_catalog.spec.ts`

## Left behind
Stand data is changed by the last run (orders, stock, carts): `bash ../reset-stand.sh` restores it. Local commit "Extend cart API tests ..." on main; nothing pushed; ../MyBooks unchanged.
