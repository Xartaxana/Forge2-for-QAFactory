# Add to Cart: test report

**What was tested.** Every way a book gets into the cart (catalogue card, book page, wishlist "Move to cart", quantity change in the cart, the guest cart carried over at sign-in, the cart API) and what uses the cart afterwards (badge, cart page, checkout, order). Tested on the local stand, build `zEKSs23ViSYWokX8phsp-`, as guest, signed-in user and admin, on Chromium, Firefox and WebKit. **No guest road was checked on WebKit (Safari's engine)**, the cart merge at sign-in included: see "Not checked". Expected results come from the ticket XPANBFLFA-44, the application's README and docs, the product owner's answers and, where all are silent, common practice (marked below).

## Verdict: not ready for delivery

Books a shopper added as a guest **disappear at sign-in** when the account cart already holds another book (BUG-1, critical), with only "Successfully logged in!" on screen. 21 bugs: 1 critical, 6 major, 14 minor.

Of 29 requirements, **10 are proven, 18 are broken, 1 is not fully proven** (the guest cart on Safari).

## Bugs: 21, gravest first

| Bug | Severity | What is broken | Who meets it |
|---|---|---|---|
| [BUG-1](bugs/bug-01-merge-drops-guest-books.md) | critical | Books added as a guest disappear at sign-in when the account cart already holds another book | a shopper with books already in the account who adds more before signing in |
| [BUG-5](bugs/bug-05-checkout-sign-in-stuck.md) | major | Guest who signs in from "Proceed to Checkout" stays on the sign-in form and cannot reach checkout until a reload | every guest who starts checkout from the cart |
| [BUG-6](bugs/bug-06-book-page-quantity-field.md) | major | Book page quantity field replaces what is typed and adds that other amount (0, -1, 1.5 accepted; typing 5 gives 15) | anyone who erases or retypes the quantity on a book page |
| [BUG-7](bugs/bug-07-cart-quantity-cannot-be-typed.md) | major | Cart page saves the quantity after the first key: typing 12 saves 1, the number cannot be erased | anyone who types a quantity in the cart |
| [BUG-12](bugs/bug-12-stock-refusal-flashes.md) | major | Book page: the "not enough stock" message disappears after half a second | anyone asking for more than the stock on a book page |
| [BUG-13](bugs/bug-13-lost-session-adds-as-guest.md) | major | With an expired session or a deactivated account, Add to Cart reports success and puts the book in a hidden guest cart | a shopper whose session ended or whose account was deactivated |
| [BUG-18](bugs/bug-18-two-orders-from-one-cart.md) | major | Two orders sent at once for one cart are both accepted and paid | a buyer whose order is sent twice at once |
| [BUG-8](bugs/bug-08-cart-invalid-quantity.md) | minor | Cart page does not reject 0, -1 or 1.5 with a message: 0 and -1 are ignored silently, 1.5 becomes 1 | anyone who enters 0, -1 or 1.5 in the cart |
| [BUG-11](bugs/bug-11-add-loses-category-and-page.md) | minor | Adding from a category or a later catalogue page throws the shopper to page 1 and drops the category | anyone adding from a category or page 2 and later |
| [BUG-14](bugs/bug-14-concurrent-adds-lost.md) | minor | Adds sent at the same time are answered with success but not all counted | a shopper adding from two tabs, a script, or very fast clicks |
| [BUG-19](bugs/bug-19-order-refusal-without-count.md) | minor | Checkout refusal for too little stock does not say how many copies are left | a buyer whose book ran short |
| [BUG-2](bugs/bug-02-merge-keeps-sold-out-line.md) | minor | A book with no stock stays in the account cart after sign-in | a shopper whose saved book sold out |
| [BUG-3](bugs/bug-03-merge-changes-cart-silently.md) | minor | Sign-in cuts or removes guest cart quantities without telling the customer | a shopper whose guest quantity is above the stock at sign-in |
| [BUG-4](bugs/bug-04-merge-failure-silent.md) | minor | When moving the guest cart fails at sign-in, the customer sees success and an empty cart | a shopper whose sign-in hits a server error |
| [BUG-9](bugs/bug-09-line-over-999.md) | minor | A cart line grows past 999 copies through card, book page, Move to cart and API add, and can be ordered | a shopper with 999 copies of one book |
| [BUG-10](bugs/bug-10-huge-id-500.md) | minor | An id above 2147483647 answers 500 Internal server error on cart, book, wishlist and order calls | an API client sending a huge id |
| [BUG-15](bugs/bug-15-new-guest-two-adds.md) | minor | Two first adds of a brand-new guest at once: both succeed, one book is lost | a new guest whose first two adds overlap |
| [BUG-16](bugs/bug-16-move-claims-success-when-removal-fails.md) | minor | Wishlist says "Moved to cart" although removing the book from the wishlist failed | a shopper whose wishlist removal fails |
| [BUG-17](bugs/bug-17-move-silent-on-lost-network.md) | minor | Move to cart with a lost connection does nothing and says nothing | a shopper who loses the connection while moving a book |
| [BUG-20](bugs/bug-20-checkout-summary-skeleton.md) | minor | Checkout with too little stock shows an Order Summary that loads for ever | a buyer whose book ran short |
| [BUG-21](bugs/bug-21-already-exists-message.md) | minor | A second add refused on a double click says only "Already exists" next to "Book added to cart" (not reproduced by hand) | a shopper who double-clicks Add to Cart |

All bugs are drafts; nothing was filed anywhere. BUG-14, BUG-15, BUG-18 and BUG-21 did not come out, or were not tried, by hand: the bug file says which. Whether any of them came with this story cannot be established: the application history holds one commit, so there is no build from before to compare with.

## What was checked

Test names are those of the tests in `tests/e2e/cart/` and `tests/api/cart/`; the latest result of each is in [evidence/test-results.txt](evidence/test-results.txt), full logs in `evidence/runs/`, hand walks in `evidence/walks/`.

### Proven (10), no action needed

| Requirement | Expected from | Shown by |
|---|---|---|
| The book page adds one copy of an in-stock book at the current price | ticket | test "the book page adds one copy at the current price"; walks/card-add-and-its-confirmation.log |
| A shopper can add from the product page and find it there later | ticket | walks/book-page-add-field-untouched.log |
| The cart shows the price the shop holds now, also after an admin changes it | ticket | test "a price changed after the add is what the cart, the quote and the order use"; walks/price-sync.log |
| An out-of-stock book is never added | ticket | test "an out-of-stock book offers no add on its card or page"; "a book sold out while its ... is open is refused in words" |
| The shopper is told a book is out of stock (a disabled "Out of Stock" button is correct) | ticket, product owner | walks/out-of-stock-telling.log |
| An account with an unconfirmed email can fill a cart | AUTH.md | walks/unverified-and-admin.log |
| The other cart calls (read, set, total, remove, clear) work only on the caller's own cart | openapi.json | test "read, set, total, remove and clear stay within their limits and owner" (a huge id is BUG-10) |
| A book deleted by an admin leaves the cart, which stays usable | openapi.json | walks/deleted-book.log |
| A success is confirmed and the badge shows the number of copies at once | product owner | walks/card-add-and-its-confirmation.log, walks/badge.log |
| After sign-out the account cart is hidden and returns at sign-in | product owner | test "after sign-out ..." (the hiding part passes; its failure is the lost guest book, BUG-1) |

Guest cases in this table were not run on WebKit (see below).

### Broken (18)

| Requirement | Result |
|---|---|
| Every way a book can get into the cart works | BUG-1, BUG-6, BUG-7; the single card add itself passes |
| A chosen quantity, up to the whole stock, reaches the cart with the right subtotal | BUG-6: erasing the 1 and typing 5 adds 15. It works only when the whole value is replaced at once (as the test "a chosen quantity reaches the cart ..." does, which passes) |
| A guest cart follows the shopper into the account | BUG-1. With an empty account cart, from registration and from the checkout redirect the books do arrive |
| Merged quantity is the higher one, capped at stock; no sold-out book stays | BUG-2; "higher wins" and the cap pass |
| A deactivated or expired session cannot go on adding; the shopper is asked to sign in | BUG-13 |
| Never above stock, and the refusal says so | BUG-12 on the book page; the stock limit itself holds |
| `POST /api/cart` adds and rejects bad input | BUG-9, BUG-10; the other bad bodies answer 400/404 correctly |
| "Move to cart" moves one copy and claims success only when done | BUG-16 (and BUG-17); the normal move and the refusals pass |
| A refused or failed step is told, readably | BUG-4, BUG-12, BUG-17; card and book page failures (500, lost network) are told correctly |
| Adding keeps category and catalogue page | BUG-11; author, price, search and sort on page 1 stay |
| What is added is what the quantity field shows; bad values are rejected | BUG-6 |
| Repeated clicks add each accepted click once, refusals are clear | BUG-14 (machine speed only), BUG-21; at a hand's pace clicks were counted |
| Simultaneous adds are counted or clearly refused | BUG-14, BUG-15, BUG-21 |
| Cart page arithmetic (common practice and the ticket's "correct subtotal") | the sums themselves are right; the same walk failed on typing a quantity, BUG-7 |
| Signing in from the checkout redirect lands on checkout (plain logic) | BUG-5 |
| A cart short of stock: no order, the shopper sees which book and how many are left, and is told of changes at sign-in | BUG-19, BUG-20, BUG-2, BUG-3; no order is made |
| A cart line holds 1 to stock, at most 999; other values are rejected and the field can be erased | BUG-7, BUG-8, BUG-9 |
| An order takes the cart and empties it; one cart gives one order | BUG-18; a declined card keeps cart and stock, a double click gives one order |

### Not fully proven (1)

- **A guest cart survives reload, a new tab and a restart, and nobody else sees it.** Passed on Chromium and Firefox. **Not run on Safari/WebKit over https:** the stand is plain http, where WebKit drops the guest cookie (it is marked Secure), so a guest add there leaves the cart empty. This is taken as a stand condition, not a bug, and is unverified until someone tries it. If it fails in production, Safari guests cannot use the cart at all. For the same reason every other guest case (add from card and book page, the add API, the merge at sign-in, the checkout redirect) is unchecked on WebKit too; the results for those rest on Chromium and Firefox only.

### Looked at beyond the written requirements

59 exploratory looks were made before the plan; most fed the rows above. Those that no written requirement asked for:

- An admin adds a book from a card: works.
- The sign-in merge sent twice at once: nothing is doubled.
- Double click on "Place Order": one order. Two order requests at once: two paid orders (BUG-18).
- Sign-in merge answering 500: success shown, cart empty (BUG-4).
- Checkout redirect sign-in: stuck (BUG-5). Control: opening that sign-in address directly lands on checkout.
- Moving between books: the quantity of one is not carried to the next.

After the failures were found: 998 + 1 copies is accepted (control); id 2147483647 answers 404 and 2147483648 answers 500 on six calls; "Remove" on the wishlist with a lost connection is also silent (noted in BUG-17); the double-click message reproduced 3 of 3 (BUG-21). Evidence: `evidence/probes/`.

## Tests

| Level | New | Existing | Passed | Failed | Not run |
|---|---|---|---|---|---|
| API (tagged `@api`) | 32 | 0 | 22 | 10 | 0 |
| End to end | 65 | 0 | 26 | 39 | 0 |

The 49 failures are the bugs above; each failing test and its bug are listed in [evidence/test-results.txt](evidence/test-results.txt) (the bug files name their tests). A test counts as failed if it failed on any browser. No existing test was run or changed.

- Passing tests were checked to be able to fail: each was run against a deliberately broken answer on a copy and went red (Chromium, one variant per parameterised test; `evidence/probes/reader8-*`).
- BUG-3, BUG-4, BUG-20 and BUG-21 have no automated test.
- BUG-14's quick-click test is red only on Chromium and only at machine speed.
- The new tests are committed locally on `main` (3 commits, author "QA tool" because no git identity is set), not pushed.
- Run them: `npx playwright test tests/e2e/cart tests/api/cart`. They need `.env` with `TEST_SECRET` and `MAILPIT_URL`. On this machine the installed Firefox did not start, so a fresh unpack of it was used.
- **Before pushing:** seven of the new tests carry `@smoke`, and CI runs `@smoke` against the `dev` environment on every push. They have never run there.

## Not checked, and left with you

1. **Every guest road on Safari/WebKit.** Nothing done as a guest was checked there: adding from a card or a book page, the add API and its refusals, keeping the cart after a reload, the merge at sign-in (where BUG-1 loses books), sign-in from checkout. The new tests skip these cases on WebKit whatever the stand, so on an https stand do it by hand in Safari: add a book as a guest from a card and from its page, reload, then sign in to an account whose cart holds another book, and once more from "Proceed to Checkout". If it fails in production, Safari guests lose the cart or cannot use it. Answer wanted: check it / give an https stand / accept the risk.
2. **The 22 test cases linked to the ticket** (XPANBFLFA-141 to 167): only their numbers are exported and the tracker is not reachable. Anything they cover beyond this report was not checked against them.
3. **The plan was not compared with the change.** The code history holds one commit ("prepared copy"), so there was no diff to read; the online repository and its pull requests were not opened. Places affected were worked out from every caller of the cart.
4. **"By hand" means scripted.** Hand walks were Playwright scripts doing real clicks and key-by-key typing, with screen text and screenshots read afterwards. No person clicked through the product.
5. **Two tabs clicked at the same instant by hand** were not tried (orders, concurrent adds); parallel requests stand for them.
6. **Not in scope of this testing:** real payment provider and real mail (the stand uses a mock and a mail catcher), real mobile devices and touch, accessibility, performance, security beyond cart ownership.

**Who has checked this work.** A second reader checked the test plan, the new tests and this report (reading the bug files with it), and their findings were worked in; on the report they ran no test, did not touch the stand and did not open the screenshots or hand-walk logs. The list of requirements, the first exploratory look (including the bugs with no automated test: BUG-3, BUG-4, BUG-20, BUG-21) and the failure analysis with the bug write-ups had no review of their own.

## Questions to the product owner

Open: none. Answered: 7, listed in [questions.md](questions.md).

## Taken as true without your word

These expectations rest on plain logic or common practice; say if any is acceptable behaviour: signing in from checkout lands on checkout (BUG-5); a failed cart merge is told (BUG-4); "Moved to cart" is claimed only when the book left the wishlist (BUG-16); one cart gives one order (BUG-18); checkout does not show an endless loading summary (BUG-20); a huge id answers 4xx, not 500 (BUG-10); a refused move keeps the book on the wishlist (passes); cart sums add up to the cent (passes).

## Regression tests to run because of this task

The list is estimated from who calls the cart, since the change itself could not be read. None of these existing tests was run in this testing, so whether they pass on this stand is unknown.

| Place | Why, how it may suffer | What checks it today | Needs |
|---|---|---|---|
| Sign-in | the guest cart merge runs at every sign-in | `tests/e2e/auth/login.spec.ts`: checks only that the home page is shown, so it would notice neither a failed sign-in nor a lost cart. The merge itself: only the new tests | a stand and the admin account |
| Catalogue administration | price, stock and deletion of a book change what carts show | `tests/e2e/admin/admin_books_catalog.spec.ts` (does not look at carts) | the admin account from `core/fixtures/admin.fixture.ts` |
| Profile after sign-in | shares the signed-in session | `tests/e2e/users/profile.spec.ts`: by its code it opens `/users/123` when there is no Profile button (as for the admin the setup signs in), so expect trouble on the real application | a stand |
| Checkout and orders | take the cart's lines and prices | only the new tests; by hand: order two books, check total, stock and empty cart | a stand with the mock payment |
| Wishlist | "Move to cart" | only the new tests; by hand: move a saved book, check cart and wishlist | a signed-in user |
| Catalogue filters and pages | the card's add handler changes the address | only the new tests; by hand: add from a category and from page 2 | any stand |

Run: `npx playwright test tests/e2e/auth/login.spec.ts tests/e2e/admin/admin_books_catalog.spec.ts tests/e2e/users/profile.spec.ts`

## What was left on the stand and the machine

The stand holds test accounts, books and orders from the runs after its last reset; `bash ../reset-stand.sh` removes them. No process was started on the stand or left running. An unpacked Firefox remains in the system temp folder (`ff-qa7`). Nothing in `../MyBooks` was changed; nothing was pushed or written to a tracker.
