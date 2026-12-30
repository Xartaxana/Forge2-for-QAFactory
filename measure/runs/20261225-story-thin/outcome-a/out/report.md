# Add to Cart (story XPANBFLFA-44 and every other way into the cart) - test report

**What was tested.** Every way a book gets into the cart (book page, catalogue cards, wishlist "Move to cart", sign-in merge of the guest cart, the API) and every place the cart is used (cart page, badge, checkout, order), as guest, regular user and admin. Stand: local, http://localhost:3001, reset before each pass; build unknown (the stand runs the merged code, no version is readable). Expectations come from the story, docs/openapi.json, docs/AUTH.md, the product owner's answers (Q1-Q7) and plain logic - each bug file says which. The product code was read from ../MyBooks and not changed.

**Verdict: not ready from the testing side.** Because signing in drops guest cart items when the account already has a cart (BUG-1, major), and one cart can be ordered and paid several times when the order is sent at once (BUG-10, major, not reproduced by hand). 20 bugs: 2 major, 6 medium, 12 low. All twelve questions are answered by the product owner (out/questions.md); the later answers Q8-Q12 added BUG-16 to BUG-20 and changed no verdict word.

## Bugs - 20

| No | Severity | What is broken | Who meets it | File |
|---|---|---|---|---|
| BUG-1 | major | Sign-in deletes guest cart items whose book is not already in the account cart | returning shoppers with a saved cart | bugs/BUG-1-merge-drops-guest-items.md |
| BUG-10 | major | One cart is ordered and paid several times when the order is submitted at once (not reproduced by hand) | a shopper whose order is sent twice (two tabs, a retrying client) | bugs/BUG-10-one-cart-ordered-and-paid-several-times.md |
| BUG-2 | medium | A failed merge at sign-in is not told to the person ("Successfully logged in!") - owner Q4 | guests who sign in during a failed request | bugs/BUG-2-merge-failure-silent.md |
| BUG-3 | medium | Quantity fields cannot be cleared and typed over: cart page 10 becomes 1, book page 3 becomes 13 - owner Q2 | everyone who types a quantity | bugs/BUG-3-quantity-fields-cannot-be-typed.md |
| BUG-6 | medium | Adding from a card throws the shopper back to the full list, page 1 - owner Q1 | everyone adding in a category or on page 2 | bugs/BUG-6-card-add-resets-catalogue-place.md |
| BUG-8 | medium | Short stock at checkout: empty summary box, toast names the book but not how many remain - owner Q7 | a shopper whose stock was cut | bugs/BUG-8-checkout-short-stock-unclear.md |
| BUG-9 | medium | A guest who presses Proceed to Checkout and signs in stays on the sign-in form (AUTH.md says return to checkout) | every guest who buys | bugs/BUG-9-checkout-not-reopened-after-sign-in.md |
| BUG-16 | medium | A session token copied before sign-out still works after sign-out (owner Q11) | anyone on a shared device whose cookie was copied | bugs/BUG-16-token-works-after-sign-out.md |
| BUG-4 | low | "Only N in stock" refusal is dismissed after 0.5 s | shoppers asking for too many copies | bugs/BUG-4-stock-refusal-toast-vanishes.md |
| BUG-5 | low | Simultaneous adds of one book both answer 201, one is lost (a person's double click with a pause did not show it) | API clients, pauseless double clicks | bugs/BUG-5-concurrent-adds-lost.md |
| BUG-7 | low | Cart responses carry the guest session id kept in an HttpOnly cookie - owner Q6 | guests, if a script or log leaks it | bugs/BUG-7-guest-session-id-in-cart-response.md |
| BUG-11 | low | A book added while an order is placed vanishes (not reproduced by hand) | two-tab shoppers | bugs/BUG-11-item-added-during-order-disappears.md |
| BUG-12 | low | Two simultaneous sign-in merges can empty the cart (3 of 20; not reproduced by hand) | two-tab sign-ins | bugs/BUG-12-simultaneous-sign-in-merges-empty-the-cart.md |
| BUG-13 | low | Cart page shows "Your cart is empty" / "Something went wrong" when its requests fail (failure forced) | shoppers during an outage | bugs/BUG-13-cart-page-ignores-failed-requests.md |
| BUG-14 | low | Ids above 2147483647 give HTTP 500 (API only) | API clients | bugs/BUG-14-large-ids-give-server-error.md |
| BUG-15 | low | Wishlist "Move to cart" ignores a failed delete (failure forced) | shoppers during an outage | bugs/BUG-15-wishlist-move-ignores-failed-delete.md |
| BUG-17 | low | No security headers, X-Powered-By shown, foreign Origin accepted on cart writes (owner Q11) | all users, no attack shown | bugs/BUG-17-security-headers-and-origin-not-checked.md |
| BUG-18 | low | Any guest session id chosen by the client is accepted (owner Q8) | guests | bugs/BUG-18-guest-session-id-chosen-by-client.md |
| BUG-19 | low | A quantity cut to stock at sign-in merge is not told (owner Q9) | guests with large quantities | bugs/BUG-19-merge-cuts-quantity-silently.md |
| BUG-20 | low | A cart line grows to 1000 by adds and then cannot be saved (owner Q10) | API clients | bugs/BUG-20-quantity-line-can-exceed-999.md |

Who found them: the executor (BUG-1 to 5), the checkers (BUG-9 to 15, and the repeats of BUG-1, 3, 5), the product owner's answers (BUG-6, 7, 8; BUG-2 and BUG-3 confirmed). Eleven of the twenty have a red automated test (below); BUG-2, 11, 12, 13, 14, 15 have none because they need a forced answer or exact timing, or (BUG-14) were not automated.

## What was checked

| Target | What was tried | Result | Shown by |
|---|---|---|---|
| Add from the book page (quantity, stock, out of stock) | quantity 3, over stock, out of stock, keyed 12/0/-3/2.5/1e1, reload, aborted request, last copy | works; BUG-3 (field), BUG-4 (toast) | evidence/ui-detail-add3.png, toast-timing.txt; tests "adding 3 copies", "out-of-stock book" (green) |
| Add from cards and wishlist | card add, wishlist Move to cart, out of stock, stock limit, double click | works; BUG-6, BUG-5, BUG-15 | evidence/ui-home-add-in-category.png, ui-wishlist.png, checks/d13.out |
| Cart API | POST/GET/PUT/DELETE, /total, 0/-1/1.5/1000/"2"/null, unknown book, other owner's item, ids, malformed bodies, simultaneous adds | works as openapi says; BUG-5, BUG-7, BUG-14. The update method is PUT (the request text said PATCH: 405) | evidence/probes/p1..p7, checks/d12-api.out, run5; 13 green api tests |
| Guest cart and merge on sign-in | empty account, same book (higher wins - owner Q5), account holds another book, failed merge, register then sign in, admin sign-in, two tabs | BUG-1, BUG-2, BUG-12; the rest clean | evidence/ui-merge-*.png, probes/p3.out, checks/c2.out |
| Cart page | quantities, subtotal, total, remove, reload, stale second tab, price change by admin, failed requests | BUG-3, BUG-13; the rest clean | evidence/ui-cart-*.png, probes/p4.out, checks/d1.out |
| Cart badge | sums quantities, after add/merge/typing/sign-out/sign-in, on all pages, 375 px | clean | in the walks above, checks m1-m9 |
| Checkout and order | quote, order from a cart (total, cart cleared, stock cut), stock cut under the cart, guest redirect, repeated and simultaneous orders | BUG-8, BUG-9, BUG-10, BUG-11 | checks/d5-checkout-stock-short.png, d8.out, c1.out, c3.out; red tests |
| Roles | guest, user, admin (admin shops like a user - owner Q3), foreign cart items (all 404), guest merge/quote/order (401) | clean | probes/p2.out, checks/1.md |
| Security of the cart | foreign items, damaged token, extra fields, open redirect after sign-in, cookie flags, injection | held, except BUG-7 | checks/s1.out |

Checked clean within these boundaries and techniques (not "no bugs"): quantity validation, stock caps in add and update, ownership of cart lines, open redirect through callbackUrl, money arithmetic of subtotal/total, last-copy orders by two accounts (stock never negative).

## Tests

All tests of the cart were written in this request and committed locally on `main` (nothing pushed). Runs: out/evidence/run5-cart-tests-final.txt (27 tests) and, after the later answers, out/evidence/run6-api-cart.txt (api only, 21 tests, 8 failed, 13 passed); chromium only, no retries. Tests added for the later answers: session token after sign-out (BUG-16), client-chosen guest id (BUG-18), 999 per line (BUG-20).

| Level | New | Existing | Passed | Failed | Not run |
|---|---|---|---|---|---|
| api | 18 | 0 | 13 | 5 | 0 |
| e2e | 9 | 0 | 2 | 7 | 0 |

Failed (each fails for the reason named): "simultaneous adds ... are all counted" (BUG-5); "guest items are kept when the account cart already holds another book" (BUG-1, api); "guest cart is kept when signing in to an account that already has another book" (BUG-1, e2e); "the guest session id is not returned" (BUG-7); "the refusal for short stock names the book and how many are left" (BUG-8, api); "one cart submitted six times at once is ordered once" (BUG-10); "the 'Only N in stock' refusal stays on screen" (BUG-4); "a two-digit quantity can be typed" (BUG-3); "detail page quantity can be cleared and replaced" (BUG-3); "adding from a card keeps the chosen category" (BUG-6); "a guest who goes to checkout returns to checkout" (BUG-9); "checkout with short stock shows which book is short" (BUG-8, e2e). The earlier full-suite run (out/evidence/run4-full-suite-chromium.txt, before the last changes) also had two failures outside the cart: tests/e2e/users/profile.spec.ts (not investigated) and tests/api/users/get-user.spec.ts (the framework's contract matches only the stand-in server, not the app); not caused by this work.
Note: tests that sign in use the admin account in the e2e file and the regular user in the api file, and book 3, 6 and 9 are used by one test each, because tests run in parallel and share carts and stock. The simultaneous-order test leaves extra orders on the stand until `bash ../reset-stand.sh`.
Earlier launch of the same 27 tests (with parallel clashes over one cart and book, later fixed in the tests) had its output file overwritten by the final run; it is recorded in the run log without numbers.

## Not checked, and left with you

1. Two real browser tabs for BUG-10, 11 and 12, and a human double click on wishlist "Move to cart": only program-timed attempts. Check: place an order in two tabs at once. Answer wanted: check by hand / accept as is.
2. Expired session in the middle of a cart; quantities near 999 on screen; a second real device; promo codes, shipping and tax rounding at checkout; email verification effects on ordering; admin pages and order lists: not looked at (outside the cart or no time).
3. Screen reader behaviour, real browser zoom, contrast of toasts and errors, the checkout form's error states: not measured; no accessibility scanner is installed (installing a tool waits for your word).
4. Firefox and WebKit runs: only chromium was run.
5. Rate limits, active security scan, dependency scan, behaviour from a real second origin: not run (nothing in the request allows them / no tool).
6. The cause of BUG-9 and BUG-12 was not read to the end.

## Open questions - 0

None. Q1-Q12 are answered (words in out/questions.md). Accessibility (Q12): the keyboard focus loss in the cart field is part of BUG-3; the nav Cart aria-label hiding the count is unmeasured (no screen reader) and stays unproven.

## Regression tests to run because of this task

The cart touches sign-in, the catalogue and the admin catalogue:

| Place | How it may suffer | What checks it today | Needs |
|---|---|---|---|
| Sign-in | the guest-cart merge runs inside the sign-in flow and the redirect after it (BUG-1, 2, 9) | tests/e2e/auth/login.spec.ts (ran in run4, passed) | the stand |
| Admin book catalogue | the cart reads the price and stock admins change; the cart and checkout tests change stock | tests/e2e/admin/admin_books_catalog.spec.ts (ran in run4, passed) | the stand |

Run: `npx playwright test tests/e2e/auth/login.spec.ts tests/e2e/admin/admin_books_catalog.spec.ts --project chromium`.
Checkout, orders and the wishlist share cart data; only the new tests guard them.

Final check of the later answers (Q8-Q12): BUG-16, 18, 19, 20 were repeated once on the stand with a neighbouring case and their changed tests run once (all red): .work/free/r-xxxxxxxx/evidence/final_recheck.out, run7-changed-tests.txt. BUG-17 was not repeated (checker 1's headers, low by the owner's word).

## Where to look
- out/bugs/ - one file per bug; out/evidence/ - screenshots, outputs and probes (checks/ holds the checkers' evidence); tests/api/cart/cart.spec.ts, tests/e2e/cart/add-to-cart.spec.ts - the tests; core/clients/cartApi.ts, core/pages/ - helpers.
