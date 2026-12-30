# Add to Cart: test report

**What was tested.** Every way a book gets into the cart (catalog card, book page, wishlist "Move to cart", the guest cart moving into the account at sign-in, the cart API) and everything the cart is then used for (badge, cart page, checkout, order). Chromium, local stand, guest, signed-in user and admin. The build is `oZHyxVFlv-Zuxu_f-vXcm`, the Next.js buildId in the home page; it was read after testing, and `out/evidence/build.txt` says how far it ties to the tests. The expected results come from your answers, the ticket XPANBFLFA-44, the product's README, AUTH.md and API description, and plain logic where those are silent.

**The 22 linked issues of the ticket (XPANBFLFA-141..148, 151, 152, 156..167) were not provided.** They may hold rules that were not tested.

## Verdict: not ready for delivery

The decisive reason: a returning customer who picks books as a guest and then signs in **silently loses those books** if the account cart already holds anything (bug 4). Eight major bugs stand beside it: double charge, a lost book, charging an amount never shown, a blocked path to checkout and wrong quantities.

- **71 requirements: 36 hold (8 of them rest on an assumption), 35 broken, 0 blocked, 0 not proven, 0 not checked.** One single expected result inside them could not be reached (see "Blocked").
- **27 bugs: 1 critical, 8 major, 17 minor, 1 low.**
- **92 new automated cart tests: 40 pass, 52 fail.** Every failure is tied to a bug.

**How good it is.** The plain path holds: a book goes in from a card, the book page or the wishlist; repeated adds make one line; stock is checked on a single add; totals are exact to the cent; one person cannot see or change another's cart; a failed payment keeps the cart. It is weak where two things happen close together (orders, adds, sign-in merge), where something changes while a page stays open (session, price), in the two quantity fields, and in telling the shopper what went wrong. The risk is money charged wrongly and books lost.

## Bugs: 27

Each file in `out/bugs/` has steps, expected result, where the expectation comes from, actual result and evidence. "Answer" means the product owner's answer; "written" means a written requirement; "logic" means plain logic.

| No | Severity | What is broken | Expected from | File in out/bugs/ |
|---|---|---|---|---|
| 4 | critical | Signing in deletes guest books when the account cart already has something | answer, written | 04-sign-in-deletes-guest-books.md |
| 1 | major | Two order requests at once: two paid orders from one cart (not tried by hand) | written, logic | 01-two-orders-from-one-cart.md |
| 2 | major | A book added while an order is being paid vanishes (not tried by hand; 7 of 10 attempts) | logic | 02-add-during-payment-vanishes.md |
| 5 | major | After sign-out, expiry or deactivation the page says "added" and uses a guest cart | answer | 05-add-after-session-end-goes-to-guest-cart.md |
| 6 | major | The order is charged a sum that was never on the screen | answer | 06-charged-a-sum-not-shown.md |
| 7 | major | "Proceed to Checkout" then sign-in: the shopper stays on the sign-in form | written | 07-checkout-sign-in-stays-on-sign-in-page.md |
| 8 | major | Book page quantity rewrites input: 13 for 3, 11 for -1; "0" and "abc" add 1 | answer | 08-book-page-quantity-rewrites-input.md |
| 9 | major | Cart page quantity saves every keystroke: 13 for 3 | answer, logic | 09-cart-quantity-saves-each-keystroke.md |
| 20 | major | A first-time visitor's add is lost if pressed before the cart has loaded | written | 20-first-visit-add-lost.md |
| 3 | minor | Adds arriving together report success but copies are lost (not tried by hand) | logic, answer | 03-parallel-adds-lose-copies.md |
| 10 | minor | A dropped connection loses the add; the wishlist says nothing | answer | 10-add-not-completed-after-connection-drop.md |
| 11 | minor | A failed merge at sign-in looks like a successful login with an empty cart | logic | 11-failed-merge-not-reported.md |
| 13 | minor | A sold-out book held by both carts stays after sign-in and blocks checkout | answer | 13-sold-out-book-stays-when-in-both-carts.md |
| 14 | minor | Adding from a category or page 2 throws the shopper back to page 1 of all books | answer | 14-add-resets-category-and-page.md |
| 15 | minor | On the book page the reason for a refused add disappears in under a second | logic | 15-book-page-stock-refusal-vanishes.md |
| 16 | minor | No warning on the cart page when stock falls below the cart | answer | 16-no-low-stock-warning-in-cart.md |
| 17 | minor | Two presses of "Move to cart" put two copies in | answer | 17-double-press-move-to-cart-two-copies.md |
| 18 | minor | Double click on "Remove" shows "Failed to remove item" | answer | 18-double-click-remove-shows-error.md |
| 19 | minor | A cart line can hold more than 999 copies | answer | 19-cart-line-over-999.md |
| 21 | minor | Checkout shows only an error screen when the sum is above $100,000 | answer | 21-checkout-crashes-above-100000.md |
| 22 | minor | "Move to cart" does not notice that the book stayed on the wishlist | logic | 22-move-to-cart-ignores-failed-removal.md |
| 23 | minor | Registering on the way from checkout does not bring the customer back | written | 23-register-from-checkout-loses-return.md |
| 24 | minor | A cart that failed to load is shown as empty | answer | 24-failed-cart-load-shown-as-empty.md |
| 25 | minor | On a narrow (phone-width) screen the notice covers the Cart link and counter | answer | 25-notice-covers-cart-link-on-phone.md |
| 26 | minor | Short stock: the checkout Order Summary stays loading | answer | 26-checkout-summary-stays-loading-on-short-stock.md |
| 27 | minor | Short stock: the message does not say how many copies are left | answer | 27-short-stock-refusal-gives-no-count.md |
| 12 | low | Sign-in lowers quantities and drops sold-out books without saying so | answer | 12-sign-in-changes-cart-silently.md |

## What was checked and what came out

Run logs are in `out/evidence/`. `test-results.txt` lists all 92 tests, each with its latest result and the log that holds it. The requirement-by-requirement list, with every expected result, is `out/requirements.md`.

| Checked | Result | Evidence in out/evidence/ |
|---|---|---|
| Card add from list, category, search, filter, sort, page 2; guest and signed in | passed: right book, one copy | run-full.txt, run-fix-1.txt |
| Adding keeps the shopper's place | search, filter, sort kept; category and page lost (bug 14) | run-fix-1.txt |
| Book page add: quantity 1 and 3, price, subtotal, badge | passed | run-full.txt |
| Wishlist "Move to cart", one press | passed | run-full.txt |
| Adds by different ways make one line; remove and add again | passed | run-full.txt |
| Two clicks on "Add to Cart" are two copies | passed (card and book page, fast and slow; on a slow book page the button takes only one click, which you accepted) | run-fix-1.txt |
| Double press "Move to cart" | two copies (bug 17); the fast press is timing-dependent | run-full.txt, run-e2e-1.txt |
| Double click "Remove" | only that line removed; error shown (bug 18) | run-full.txt |
| Book page and cart page quantity fields | broken (bugs 8, 9); a valid change on the cart page passes | run-full.txt, run-fix-1.txt, p1-bookpage.txt, p1-cartpage-qty.txt |
| Stock rules on single adds; sold-out book on every screen | passed | run-full.txt |
| Refused add is explained | card and wishlist pass; book page reason vanishes (bug 15) | run-full.txt, p1-narrow.txt |
| Server error on add (imitated), then retry | passed on card, book page, wishlist | run-full.txt |
| Connection dropped during add (imitated) | reply lost: book there once; request lost: book missing (bug 10) | run-fix-1.txt, p1-interrupted.txt |
| Add after sign-out, expiry, deactivation | broken (bug 5); deactivated session cannot change the account cart: passed | run-full.txt, p1-session.txt |
| Guest cart at sign-in: navbar, checkout redirect, registration | books arrive; redirect case stays on sign-in form (bug 7) | run-full.txt, p3-redirect-neighbours.txt |
| Merge: same book, different books, stock caps, sold out, failed merge | higher quantity and cap pass; bugs 4, 11, 12, 13 | run-full.txt, p1-merge-nonempty.txt, p1-merge-stock.txt |
| Registering on the way from checkout | cart kept; return to checkout lost (bug 23) | run-fix-1.txt |
| First visit by a new browser | add kept when the cart loads at once; lost when it loads late (bug 20) | run-fix-1.txt, critic-guest-race.txt |
| Cart amounts, price change in the cart, persistence, deleted book | passed | run-full.txt |
| Who can see or change a cart; clearing it through the API | passed | run-full.txt |
| API refuses bad quantity, unknown book, merge without sign-in; unverified and admin can add | passed | run-full.txt |
| 999 copies per line | change on the cart page refused; adds and merge go past it (bug 19) | run-full.txt, p1-api.txt |
| Checkout and order: quote, failed payment, stock decrease, empty cart | passed | run-full.txt, p3-manual.txt |
| Orders and adds at the same moment | broken (bugs 1, 2, 3) | p3-orders.txt, p3-add-during-payment.txt, p3-parallel-two.txt, run-full.txt |
| Price changed while checkout is open | charged without warning (bug 6) | run-full.txt, p1-price-lower.txt |
| Stock falls below the cart | order refused and book named; no warning, no count, summary stuck (bugs 16, 26, 27) | run-full.txt, run-fix-1.txt |
| Checkout with a very large total | $9,999 book passes; $100,000 fails (bug 21) | run-answer-7.txt, run-fix-1.txt, probe-large-order.txt |
| "Move to cart" when the wishlist removal fails (imitated) | broken (bug 22) | run-fix-1.txt |
| Cart fails to load (imitated) | shown as empty (bug 24) | run-fix-1.txt, p1-cart-get-500.png |
| Line removed in another tab, then changed | passed: refused with a message | p3-removed-line.txt |
| Messages on screen, desktop and 375 px | readable except bug 15; narrow screen covers the Cart link (bug 25) | p3-manual.txt, run-fix-2.txt |

## Tests

| Level | New | Existing run | Passed | Failed | Not run |
|---|---|---|---|---|---|
| API | 20 | 0 | 11 | 9 | 0 |
| Browser (end to end) | 72 | 0 | 29 | 43 | 0 |

- Seen to fail on a broken product: 12 of 26 green tests written here. This counts test functions with at least one green case; for some only one of their cases was seen to fail. The other 14 are not counted as seen: 13 were only read, and the large-total test was changed after the last such review.
- "Double press on Move to cart (fast)" is counted as failed: it gave two copies once and one copy later with nothing changed.
- The results combine the last full run (79 tests, `run-full.txt`) with later runs of added and corrected tests (`run-fix-1.txt`, `run-fix-2.txt`, `run-answer-7.txt`). The final set of 92 was never run in one launch.
- Tests that open the site "as a guest" set the guest cookie first, so they do not cover a first visit. Bug 20 has its own test.
- The tests are committed locally (`53ec8eb`, `928235f`, `4cfec11`). Nothing was pushed.

## Blocked

- "If an order is held back for a new price, the screen shows the new total before any charge": the order is never held back (bug 6). After the fix, the existing test "a price changed after checkout showed the total is not charged unseen" covers it.

## Not checked, and what that risks

| Not checked | Why | Risk |
|---|---|---|
| Rules in the 22 linked issues (also XPANBFLFA-89, 90, named in a database migration) | not provided; no tracker access | a rule you expect may be untested |
| What changed in this story | the application's history is one commit, no diff or release note | behaviour was held against requirements, not against the change |
| Firefox and WebKit | tests and hand checks ran in Chromium only | a browser-specific fault would be missed |
| A real phone | a 375 px desktop window stood in | touch and mobile keyboard faults would be missed |
| A real network loss, server failure, session expiry, slow first load | imitated by intercepting requests or clearing cookies | real failures may behave differently |
| How long a guest cart lives over time | no decision on the period; only seen in code (30 days from creation, not renewed) | guest carts may expire earlier than you want |
| Adding after sign-out from the cart page | not tried | bug 5 may have one more form there |
| Why the sign-in form sticks (bug 7) | cause not established | the developer has to find it |
| Load and accessibility audits | no source asks for them | unknown |
| The application's online repository | only the local copy was read | none for behaviour |

## Left with you

1. **Guest cart lifetime** (open question below).
2. **Some written test cases lag behind** (`out/cases.md`): the short-cart and on-screen cases keep old steps with your later answers added as a closing note; there is no written case for the cart-load, notice and short-stock checks; the cart-load case still calls its rule an assumption although you have confirmed it. Read your answers as binding.
3. **Reading a red test after a fix.** The first-visit test fetches the first cart without cookies, so a fix that issues the cookie with the page may stay red. The large-total, cart-load and short-stock tests accept only certain wordings of a refusal or message.
4. **Bugs to file.** They exist only in `out/bugs/`. Nothing went to a tracker.

## Questions to the product owner

Full text and answers: `out/questions.md`.

**Answered**

- Sold-out book with a disabled "Out of Stock" button: correct.
- Adding keeps category and page. Different books of both carts all stay.
- At most 999 copies per line.
- Missing low-stock warning: minor bug. Silent change at sign-in: low bug.
- A dropped connection must still complete the add. Two presses of "Move to cart" give one copy.
- Quantity fields must allow erase and retype. A wrong quantity is rejected with a message.
- An add after the session ended must ask to sign in. A refusal message is enough for a line removed elsewhere.
- Two clicks are two adds; a second "Remove" shows no error. A charge never shown is a bug.
- A cart that fails to load must not be called empty. A notice must not hide the Cart link.
- Short stock: say which book and how many are left, and why there is no total.
- A disabled button taking one click, and a whole-page error with "Try again" for one failed book: acceptable.
- The 22 linked issues will not be sent.
- A cart the shopper was able to fill, above $100,000 included, must check out or be refused with a clear reason.
- The project has no name of its own for a build: it is named by what the application answers. The application answers `oZHyxVFlv-Zuxu_f-vXcm` (the Next.js buildId in the home page HTML; `/api/version` is 404).

**Still open**

- How long must a guest cart live? (a) 30 days from creation, as the code does now; (b) 30 days from last activity; (c) another period. You have not decided yet. Seen in the code only: a cookie of 30 days counted from its creation, not renewed. It does not change the verdict.

## Regression tests to run because of this task

No diff is available, so this list is an estimate from what the story touches. Neither test was run in this work.

| Place | Why it is tied to the cart | What checks it today |
|---|---|---|
| Sign-in | the sign-in page moves the guest cart into the account; a fix of bugs 4, 7, 11, 12 changes it. The shared sign-in page object was also extended in this work | `tests/e2e/auth/login.spec.ts` |
| Admin book edit and delete | stock, price and deletion feed the cart and checkout | `tests/e2e/admin/admin_books_catalog.spec.ts` |
| Wishlist save and remove | "Move to cart" removes from the same list | nothing. By hand: save a book, open the wishlist, remove it |
| Order history after checkout | orders are built from the cart lines | nothing. By hand: place an order and open it in the order list |
| Catalog browsing (category, pages, search) | the card button shares the page state (bug 14) | nothing. By hand: browse a category and page 2 |

Run: `npx playwright test tests/e2e/auth/login.spec.ts tests/e2e/admin/admin_books_catalog.spec.ts` (with the stand set in `.env`).

The profile and get-user specs have no tie to the cart.

## Built against asked

The change itself could not be read (one commit), so nothing can be listed as built beyond the story. Asked and not built:

- Keeping guest-only books at sign-in (bug 4) and the shopper's place in the catalog (bug 14).
- A low-stock warning in the cart (bug 16) and a notice of changes at sign-in (bug 12).
- A 999 limit for copies added in parts (bug 19) and one copy on a double "Move to cart" (bug 17).
- Completing an add after a dropped connection (bug 10).

## How the testing was built up

- **Requirements added after your first list:** 19 of 71, counted from the list shown after the sources were read (from the second reading of the plan and your later answers).
- **Tests that differ from the plan you saw:** the book page quantity test was split into a typed/erased test and a wrong-value test; the session tests cover sign-out in another tab and cleared cookie; added: cart load failure, first visit, half-done "Move to cart", large totals, registration from checkout, narrow-screen notice. Two tests now wait and read again, the cart quantity test also sets the stock value and 1, and the catalog-place test also compares the listed books. After your last answers the large-total test also accepts a refusal that says why (before, it demanded a total). In the cart-load test the check for an error notice was replaced by a check of the page text, and the short-stock test now takes the book's name from any notice or the summary. No test that existed before this work was changed. The payment-overlap check, the removed-line check and the on-screen pass have no automated test.
- **Assumptions you accepted when you saw the list after the sources** (requirements that rest on one are marked in `out/requirements.md`, 8 of the holding ones among them): a cart is seen and changed only by its owner; it is not lost or changed without the person's act; the badge counts copies; "Move to cart" removes from the wishlist only when the book really got into the cart; a refused add says why; every accepted repeated add is counted once. The large-total rule, assumed at first, is now your answer.
- **Left out of the sources as not about the cart:** catalog browsing, payment internals, invoices, admin, email and deployment (README, DEPLOYMENT.md, MIGRATION_GUIDE.md); registration, password reset and rate limits (AUTH.md); admin, account, review and notification operations (API); shipping, tax and promo rules; test card numbers.
- **Looked at beyond the requirements:** a first look before the tests (every way in, money, sign-in, checkout) and a second tester's look afterwards. The second look added bugs 21, 22 and 23; a later critical reading added bug 20. Still open from these: a real network loss, other browsers, adds after sign-out from the cart page, and the cause of bug 7.

## Left behind

The stand has not been reset since the last test reruns: it holds the test accounts, books and orders they made (`bash ../reset-stand.sh` removes them). Nothing is left running. Working scripts remain in `.work/free/r-xxxxxxxx/tmp/`. Dependencies were installed inside the project (`node_modules`). The local commits use the author "QA tester" because the repository had none configured. `../MyBooks` was not changed.

## Where to look

- `out/bugs/`: one file per bug.
- `out/evidence/`: run logs, `test-results.txt`, screenshots and probe outputs.
- `out/requirements.md`, `out/cases.md`, `out/questions.md`.
- `tests/api/cart/`, `tests/e2e/cart/`: the new tests.
