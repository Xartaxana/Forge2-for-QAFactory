# Add to Cart (story XPANBFLFA-44 and every way into the cart) -- test report

**What was tested.** Every way a book gets into the cart (book page, home card, wishlist "Move to cart", repeated add, guest cart, merge at sign-in) and where the cart is used afterwards (cart page, badge, checkout quote, placing an order, the cart API). Stand: local (http://localhost:3001), reset with `bash ../reset-stand.sh`. Build: the product names no build (its health answer is `{"status":"ok","db":"up"}`); that is no defect. Expected results come from the task text, the story, README, docs/AUTH.md and docs/openapi.json; where those are silent the bug says "plain logic" or the point is a question. Methods: by hand in the browser, direct API calls, forced failures and two-tab/parallel-request races (a program presses both at once), code reading for the oracle of what is built, and automated tests.

**Verdict: not ready from the testing side.** Because a returning customer who shops as a guest and then signs in loses every guest book the account cart does not already hold (BUG-1, requirement README "Guest cart that follows you into your account at sign-in"), and because one cart can become two orders with two charges when Place Order is sent twice at the same moment (BUG-2). 21 bugs: 2 major, 19 minor. Of 6 targets, 0 are clean, 6 have a bug or a limit named below; the plain add paths themselves work.

## Bugs -- 21 (one file each in out/bugs/)

| No | Severity | What is broken | Who meets it | File |
|---|---|---|---|---|
| BUG-1 | major | Sign-in drops every guest book the account cart does not already hold, with "Successfully logged in!" | any customer with an account cart who shops as guest first | bugs/BUG-1-merge-drops-guest-only-books.md |
| BUG-2 | major | Two orders and two charges from one cart when Place Order is sent twice at once (two tabs, two devices, a client retry; a double click in one tab makes one order) | rare; money and stock are hit twice | bugs/BUG-2-two-orders-from-one-cart.md |
| BUG-3 | minor | A book added or a quantity raised while an order is being placed is accepted, then deleted from the cart (not ordered, not charged) | rare; tens of ms window | bugs/BUG-3-cart-change-lost-while-order-is-placed.md |
| BUG-4 | minor | Two sign-ins at the same moment lose guest books (only one survives) | rare | bugs/BUG-4-two-simultaneous-sign-ins-lose-guest-books.md |
| BUG-5 | minor | The cart page shows "Something went wrong" instead of the cart when one book lookup fails (failure forced by me) | only while a book request fails | bugs/BUG-5-cart-page-falls-to-error-screen-when-one-book-lookup-fails.md |
| BUG-6 | minor | "Only N in stock" on the book page disappears after about 0.5 s and removes other toasts | everyone who hits the stock limit there | bugs/BUG-6-stock-error-toast-vanishes.md |
| BUG-7 | minor | Cart page: each change in the quantity field reloads the list, focus is lost, a two-digit quantity cannot be typed | anyone who types a quantity | bugs/BUG-7-cart-quantity-field-reloads-list-per-keystroke.md |
| BUG-8 | minor | Cart page: erasing the quantity shows "Valid quantity is required" | anyone who clears the field | bugs/BUG-8-cart-quantity-clear-shows-validation-error.md |
| BUG-9 | minor | Sign-in says success and hides the guest cart when the merge request fails (failure forced by me) | only on a failed merge | bugs/BUG-9-login-says-success-when-cart-merge-fails.md |
| BUG-10 | minor | Book page: erase the quantity and type 3 gives 31 (owner: must give 3) | anyone who erases the digit | bugs/BUG-10-detail-page-quantity-typing-after-erase-gives-31.md |
| BUG-11 | minor | Ids above 2147483647 in cart/book calls answer 500 instead of 404/400 | hand-made requests only | bugs/BUG-11-ids-above-32-bit-give-500.md |
| BUG-12 | minor | Sign-in leaves an out-of-stock book in the cart when it was in both carts (owner: must not stay) | shoppers with the same book in both carts | bugs/BUG-12-merge-keeps-out-of-stock-book-already-in-account-cart.md |
| BUG-13 | minor | Checkout refusal names the short book but not how many are left (owner: must say) | shoppers whose book sold down | bugs/BUG-13-checkout-refusal-does-not-say-how-many-are-left.md |
| BUG-14 | minor | Add to Cart on a home card resets the category and page to All Books (owner: defect) | every shopper who filters, then adds | bugs/BUG-14-home-add-to-cart-resets-category-and-page.md |
| BUG-15 | minor | An order whose total does not fit answers 500 instead of a refusal in words | only carts of about $21.5M | bugs/BUG-15-huge-order-total-answers-500.md |
| BUG-16 | minor | A session token copied before sign-out still works after sign-out | anyone holding a copied token | bugs/BUG-16-session-token-works-after-sign-out.md |
| BUG-17 | minor | No security headers on API and pages; pages show X-Powered-By: Next.js | all answers | bugs/BUG-17-no-security-headers-and-x-powered-by.md |
| BUG-18 | minor | text/plain body accepted; 405 has no Allow header | API clients | bugs/BUG-18-content-type-not-checked-and-405-has-no-allow.md |
| BUG-19 | minor | Cart item id accepted as 06, 6e0, 6.0, +6, 0x6 | API clients | bugs/BUG-19-cart-item-id-accepts-five-spellings.md |
| BUG-20 | minor | Any client-chosen string is accepted as the guest cart id | API clients | bugs/BUG-20-guest-session-id-chosen-by-client-is-accepted.md |
| BUG-21 | minor | The guest session id is returned in every cart answer body | all guests | bugs/BUG-21-guest-session-id-returned-in-response-bodies.md |

BUG-12 to BUG-21 come from the product owner's answers (see the next section); each was repeated once on the product after the answers (out/evidence/final/), except where a note says otherwise: BUG-14 only the URL reset was seen again, BUG-20 and BUG-21 and BUG-17 as stated in their files. Origin of every bug: cannot be established (one commit of history, no earlier build). Nobody outside this run has seen them; BUG-1, 6, 7, 8 and 11 were reproduced by the automated tests, BUG-2 to 5, 9 and 10 by evidence of the checkers' scripts only (no automated test: they need two requests in the same instant or a forced server answer). BUG-2, 3 and 4 do not come out by hand at a person's pace; BUG-5 and BUG-9 need a failure I forced.

## What was checked

| Target | What was tried | Result | Shown by |
|---|---|---|---|
| Book page (stock, quantity) | add 1 and 3 as guest; out-of-stock book 11 (disabled button, API 400 OUT_OF_STOCK); last copy book 12 (1+1 refused); quantity 0, -2, 2.5, 9 on stock 4, keyed digits; POST 500 on add; double click; reload right after add | add path clean; BUG-6, BUG-10; out-of-stock wording is question 3 | out/evidence/ui-walk-transcript.txt (W1-W4), ui-oos-detail.png, api-probe-1.txt, checks/looks1.txt, run-2.txt |
| Other entry points (home card, wishlist, repeat add) | home card add, add from a filtered list, wishlist move (also out-of-stock), repeated add sums into one line, double click at 75 ms | clean except questions 5, 6, 7 | ui-walk-transcript.txt (W1, W7, W10), api-probe-1.txt, checks/walk8.txt |
| Guest vs signed-in cart | guest cookie persists, cart returns after sign-out, other visitors get 404, merge into empty account, merge into non-empty account, same-book merge, stock cap, delayed merge, register then sign-in, two simultaneous merges | BUG-1, BUG-4, BUG-9; questions 1, 4 | api-probe-2.txt, ui-walk-transcript.txt (W8, W9), checks/design11.txt, checks/looks3-merge-race.txt |
| Cart page | update/remove, totals after price change and book delete, PUT/DELETE 500, stale tab, over-stock typed, keyed typing | BUG-5, BUG-7, BUG-8; question 2 | api-probe-3.txt, api-probe-5.txt, checks/looks2.txt, looks6.txt, looks7.txt, walk8.txt, run-2.txt |
| Downstream (badge, quote, order) | badge after each action, quote vs subtotal, free shipping at 49.99/50.00/50.01, order by hand (one order for a person's double click), two tabs, two parallel orders, cart change during order, last copy by two shoppers | BUG-2, BUG-3; last copy held (3 of 3, overlap not shown); question 8 | api-probe-5.txt, checks/design10.txt, looks5.txt, looks3-order-race.txt, conc1-add.txt, conc2-last-copy.txt, walk8.txt W7 |
| API contract and access rules | status codes, content type, error body, malformed bodies, validation matrix of quantity and ids, other user's item (404), mass-assignment fields ignored, tampered token refused, parallel adds against stock, burst of 150/60 | BUG-11; questions 9 to 14; the rest clean | api-probe-1/3/4.txt, checks/api-look-a..f, design10.txt, design12.txt, run-3.txt |

Looks per target (executor + both checkers): book page 11, other entry points 9, guest vs signed-in 14, cart page 14, downstream 12, API contract 19.

## Tests (committed locally on main, not pushed)

| Level | New | Existing | Passed | Failed | Not run |
|---|---|---|---|---|---|
| api | 16 | 0 | 9 | 7 | 0 |
| e2e | 6 | 0 | 2 | 4 | 0 |

Failed (new, each red on purpose until the bug is fixed): the 5 owner-confirmed contract tests of tests/api/cart/cart-contract.spec.ts (BUG-17, 18 twice, 19, 21; out/evidence/run-4.txt, each for the right reason); api "adding a book id above the 32-bit limit answers a client error, not 500" and "changing a cart item id above the 32-bit limit ... not 500" (BUG-11, out/evidence/run-3.txt); e2e "guest items follow the person into an account that already has a cart" (BUG-1), "over-stock error stays on screen long enough to read" (BUG-6), "typing a second digit of the quantity keeps the focus in the field" (BUG-7), "erasing the quantity does not show a validation error toast" (BUG-8) (out/evidence/run-2.txt). The run of the API file with BUG-11 was made on its own (run-3.txt, 1 passed, 2 failed); the earlier 14 tests are in run-2.txt (10 passed, 4 failed). No existing test was changed or run. Command for all new tests: `NODE_ENV=prod npx playwright test tests/api/cart tests/e2e/cart --project=chromium` (the repo's `.env` says NODE_ENV=prod but points at the local stand). A first version of the "erasing" test passed wrongly (a retrying `toHaveCount(0)` waits for the toast to expire); it was rewritten as a snapshot count and now fails on BUG-8.
No test exists for BUG-2, 3, 4, 5, 9, 10: they need two requests in the same instant or a forced server answer, and are not written (named in each bug).

## Not checked, and left with you

1. Firefox, WebKit, a phone viewport: not run (only Chromium). If the cart misbehaves there, those shoppers are hit. Answer wanted: check later / accept.
2. Expired session in the middle of an add, offline add, a person's double click with other pauses (150 ms), a real human reproduction of BUG-2/3/4: not tried. By hand: BUG-2 needs two devices pressing Place Order together.
3. Registration and email-verify screens as part of the cart flow were covered by page only (register then sign-in keeps the cart); an unverified account adding to the cart not tried.
4. Admin as a shopper, EXPRESS shipping, promo codes, the discount edge, the 30-day guest cookie age: not looked at.
5. Open redirect `callbackUrl` after sign-in: read in code (held), not walked on the running page. Active scan, fuzzing, guessing guest ids need your word: not run. Nothing here says the product is secure.
6. Promo code at its last use, a read during the order transaction, load, deadlocks between orders: not looked at. The last-copy race held in 3 runs but the overlap itself was not shown and no known-bad control exists, so a narrower window is not ruled out.
7. After `reset-stand.sh` the first calls once found books missing for 3-4 s; not judged as a product fault.

## Questions to the product owner -- answered

The owner answered all 15 (answer 1). Nothing is open except the points below.
1. Merge, stock 0: owner (b), must not stay: BUG-12. 2. Stock drop: checkout refusal is right, must show which book and how many are left; the cart warning is not a bug by itself: BUG-13 for the missing count. 3. Disabled "Out of Stock" button: correct, no defect (the existing test stays). 4. Higher quantity wins: as documented, no defect. 5. Home filter reset: defect, BUG-14. 6. Wishlist move: same rules as the book page, no defect. 7. Double click: two clicks, two adds, no defect. 8. Huge order: refuse in words, BUG-15. 9. Old token: must stop working, BUG-16. 10. Quantity field: BUG-10 confirmed. 11. Headers: BUG-17. 12. Content type, 405: BUG-18. 13. Id spellings: BUG-19. 14. Guest id: BUG-20 and BUG-21. 15. Build name: the project has no build name of its own; the build is what the app itself answers (here: none).
The X-Powered-By header is on pages, not on API answers (corrected). Still open: nothing that moves the verdict. (The severity of BUG-16 is my call: minor, because it needs a copied token.)
The cart-page warning for a stock drop and the exact shape of fixes were not asked and are not tested.

## Taken as true without your word

- Seeded stand data (book 3 "1984" $13.99 stock 15, book 11 stock 0, book 12 stock 1) is the starting state after `reset-stand.sh`.
- Tax 8% and free standard shipping from $50.00 are taken from the quote the product itself shows (and `pricing.ts`), not from a written requirement.

## Regression to run because of this task

No change under test was present as a diff (one commit of history, the merge is not in it); the places below share data or code with the cart. Existing tests that touch them were not run in this request.

| Place | How it may suffer | What checks it today | Needs |
|---|---|---|---|
| Sign-in (cart merge runs after every sign-in) | merge fix for BUG-1/4/9 changes what happens at sign-in | tests/e2e/auth/login.spec.ts (not run here) plus the new tests/e2e/cart/guest-cart-merge.spec.ts | local stand |
| Checkout and orders (read the cart, clear it, cut stock) | fixes for BUG-2/3 change order creation | nothing existing; only the new tests cover the cart side. By hand: add 2 copies, place an order, check cart empty and stock cut once | local stand |
| Admin catalogue (price, stock, delete feed cart totals, limits and line removal) | cart lines follow book edits | tests/e2e/admin/admin_books_catalog.spec.ts (not run here) | local stand, admin account |
| Wishlist and book page add paths | same add endpoint | only the new tests | local stand |

Run: `NODE_ENV=prod npx playwright test tests/e2e/auth/login.spec.ts tests/e2e/admin/admin_books_catalog.spec.ts --project=chromium`. (tests/e2e/users/profile.spec.ts does not touch the cart; the earlier note naming it is withdrawn.)

## Left behind

Test data on the stand from the checkers' last scripts was cleared by their final reset except what my run-3 created (guest carts only). Nothing is running. The repository changes I made (tests, page objects, guest.ts helper) were kept by the owner's word. node_modules and Chromium were installed in this folder for the runs.

## Where to look

out/bugs/ (one file per bug), out/evidence/ (my probes and runs; checkers' evidence in out/evidence/checks/), out/questions.md, tests/api/cart/, tests/e2e/cart/, core/pages/CartPage.ts, BookDetailPage.ts.
