# Add to Cart -- test report

**What was tested.** Every way a book gets into the cart (catalog card, book page, wishlist "Move to cart", guest cart merged at sign-in, direct API calls) and what uses that cart afterwards (cart page, header count, checkout, order, admin changes to books in carts). Local stand, build 1.0.0 (the version the application's API description answers; the project has no other build name), Chromium only. The product as built was tested: the story's own change could not be isolated, because the history holds one commit. Expected results come from the ticket, the application's docs, your answers, and plain logic; each bug says which.

**Verdict: not ready from the testing side.** Because signing in silently deletes the books a guest chose whenever the account cart already holds any book (BUG-1). 24 bugs: 1 critical, 7 major, 16 minor. Of 27 product requirements, 10 are proven, 17 are broken, none was left without a result.

The plain path works: a book added from a card, its page or the wishlist appears in the cart with the right price and quantity, stock is never exceeded, a sold-out book cannot be added, and a guest cart survives reload and return.

## Bugs -- 24

No bug has been filed anywhere; each is a draft until you decide. None could be compared with an earlier build, so whether the story introduced it cannot be established.

| No | Severity | What is broken | Who meets it | File (under out/) |
|---|---|---|---|---|
| BUG-1 | critical | Signing in deletes the guest cart books when the account cart already holds any book | a returning customer who shops before signing in | bugs/BUG-1-guest-books-lost-at-sign-in.md |
| BUG-2 | major | Place Order charges the current price and cart, not the total on screen | a buyer whose price or cart changes during checkout | bugs/BUG-2-charged-unseen-total.md |
| BUG-3 | major | Two order requests at once make two orders from one cart (not tried by hand) | a buyer submitting from two tabs or a client | bugs/BUG-3-one-cart-two-orders.md |
| BUG-4 | major | The book page quantity field rewrites typed input: Backspace then 3 adds 13 copies | anyone typing a quantity | bugs/BUG-4-typed-quantity-rewritten.md |
| BUG-5 | major | After the sign-in has ended, an add says success and goes to a guest cart | two tabs, shared computers, deactivated accounts | bugs/BUG-5-add-after-session-ended.md |
| BUG-6 | major | The cart quantity field saves on each key: typing 12 saves 1 | anyone typing a quantity in the cart | bugs/BUG-6-cart-quantity-cut-short.md |
| BUG-7 | major | A guest who presses Proceed to Checkout stays on the sign-in form after signing in | every guest using the cart checkout button | bugs/BUG-7-checkout-sign-in-stuck.md |
| BUG-8 | major | A double click on Remove also removes the next line | anyone who double clicks Remove | bugs/BUG-8-double-click-removes-two.md |
| BUG-9 | minor | Sign-in drops or cuts cart books without telling | stock changed before sign-in | bugs/BUG-9-sign-in-changes-cart-silently.md |
| BUG-10 | minor | A sold-out book stays in the account cart after sign-in | a book sold out while in an account cart | bugs/BUG-10-sold-out-book-stays.md |
| BUG-11 | minor | A failed cart merge at sign-in shows success and an empty cart | merge request fails | bugs/BUG-11-failed-merge-no-warning.md |
| BUG-12 | minor | A book the admin deleted vanishes from the cart without a word | admin deletes a book in a cart | bugs/BUG-12-deleted-book-vanishes.md |
| BUG-13 | minor | Checkout refused for stock does not say how many are left | stock short at checkout | bugs/BUG-13-stock-refusal-no-count.md |
| BUG-14 | minor | The stock refusal on the book page disappears after half a second | every over-stock add from the book page | bugs/BUG-14-refusal-vanishes.md |
| BUG-15 | minor | Wishlist "Move to cart" with no connection shows nothing | lost connection | bugs/BUG-15-wishlist-offline-silent.md |
| BUG-16 | minor | A cart that fails to load reads "Your cart is empty" | cart read fails | bugs/BUG-16-load-failure-shows-empty.md |
| BUG-17 | minor | Wishlist says "Moved to cart" although removing the book from the wishlist failed | the removal request fails | bugs/BUG-17-wishlist-false-moved.md |
| BUG-18 | minor | Adding from a card drops the category filter and returns page 2+ to page 1 | every add from a category or page 2+ | bugs/BUG-18-add-drops-category-and-page.md |
| BUG-19 | minor | Simultaneous adds are lost or answer "Already exists" (not reproduced by hand) | API clients, instant double click | bugs/BUG-19-simultaneous-adds-lost.md |
| BUG-20 | minor | Two sign-in merges at once delete the guest books (not reproduced by hand) | API clients | bugs/BUG-20-two-merges-delete-books.md |
| BUG-21 | minor | A guest with no cookie adding several books at once keeps one (not reproduced by hand) | API clients | bugs/BUG-21-first-guest-adds-lost.md |
| BUG-22 | minor | A book added while an order is being placed is deleted unordered (not reproduced by hand) | an add landing within milliseconds of an order | bugs/BUG-22-add-during-order-deleted.md |
| BUG-23 | minor | Repeated adds take one line above 999 copies | over 999 copies in stock | bugs/BUG-23-line-above-999.md |
| BUG-24 | minor | Very large ids answer 500 Internal server error | hand-made requests | bugs/BUG-24-big-id-server-error.md |

All 24 were reproduced again by a separate pass of this work. For BUG-2, BUG-9, BUG-22 and BUG-23 that was a rerun of two walk scripts made while this report was finalised (out/evidence/replay-check.txt); of BUG-2 it repeated the price rise only.

## What was checked

Evidence paths are under out/evidence/. `run-final.txt` is the run of the whole cart suite; `walk/` holds hand checks, which were driven by scripts with real clicks and keys and read from screenshots and message logs, not clicked in an interactive session. The scripts lie beside their logs in walk/, look/ and reds/; the two that BUG-21 and BUG-22 name were rerun from a copy under out/, the others were not rerun. Each needs this repository, its .env and ../reset-stand.sh, and the ones that start with a reset wipe the stand.

| Requirement | Result | Shown by |
|---|---|---|
| Every way into the cart and every use of it works | **broken**: the bugs above | run-final.txt |
| A guest or signed-in shopper adds from the book page and finds it later | proven | walk/w1.log |
| "Add to Cart" on a book page or card puts 1 copy at the right price | proven | run-final.txt; walk/chk88-cart.png |
| A sold-out book cannot be added by any way (a disabled button is correct, your answer) | proven | run-final.txt; walk/chk37-card.png |
| The chosen quantity is the quantity in the cart | **broken**: BUG-4 (quantity 3 set in one go works) | run-final.txt; walk/w2.log |
| Cart, checkout and order use the book's current price | proven (the unseen charge is BUG-2, below) | run-final.txt; walk/chk90-checkout.png |
| A guest cart persists (reload, new tab, return with the same cookies) | proven; how long it must last is not stated | run-final.txt; walk/chk54-newtab.png |
| The guest cart follows into the account at sign-in | **broken**: BUG-1, BUG-11, BUG-20 | run-final.txt; walk/chk24-cart.png |
| Same book in both carts: higher quantity wins, capped at stock | **broken**: BUG-9, BUG-10 (the quantity rule itself holds) | run-final.txt; walk/chk99-cart.png |
| Adding a book already in the cart raises its one line | proven | run-final.txt; walk/w3.log |
| Stock limits what a cart can receive | **broken**: BUG-19 (accepted adds lost near the limit), BUG-14; the limit itself was never passed | run-final.txt; walk/w7.log |
| Quantity is a whole number 1..999; anything else is refused and changes nothing | **broken**: BUG-4, BUG-23, BUG-24 (the API refusals of single requests hold) | run-final.txt; walk/chk100-cart.png |
| An added line can be changed, removed, the cart emptied | **broken**: BUG-6, BUG-8 | run-final.txt; walk/w9-remove-double-after-1.png |
| Totals are right to the cent and the charge is the total shown | **broken**: BUG-2 (cart, total endpoint and checkout do agree) | run-final.txt; walk/chk101-after.png |
| An unverified account can fill a cart | proven (admin too; the unverified order is refused) | run-final.txt; walk/w4.log |
| A guest is sent to sign in and returns to checkout | **broken**: BUG-7 (works when /checkout is opened by address) | run-final.txt; walk/chk44-cartbutton.png |
| An order takes what is in the cart, and only that leaves it | **broken**: BUG-22 (the ordinary order is correct) | run-final.txt; reds/during.log |
| A failed payment keeps cart and stock | proven (declined and insufficient funds by test; four failing cards by hand) | run-final.txt; walk/w4.log |
| Every add, refusal and failure is told to the shopper | **broken**: BUG-14, BUG-15, BUG-11, BUG-16 | run-final.txt; walk/w6.log |
| The header count agrees with the cart | proven (no document states it; see "Taken as true without your word") | run-final.txt; walk/w4.log |
| Adding from a list keeps the shopper's view | **broken**: BUG-18 (search, author, price and sort are kept) | run-final.txt; walk/chk6-after.png |
| "Move to cart" adds one and takes the book off the wishlist; a refusal keeps it | **broken**: BUG-17 (accepted and refused moves work) | run-final.txt; walk/chk17-moved.png |
| Repeated or parallel actions count once each, without errors | **broken**: BUG-19, BUG-21, BUG-3, BUG-20, BUG-18 (a person's double click on Add or Move works except on page 2+) | run-t12.txt; reds/firstadd.log |
| A cart is reachable only by its owner | proven for access. One step of the shared-browser scenario fails because of BUG-1 | run-final.txt; walk/chk56-signedout-cart.png |
| The cart stays usable when a book in it changes | **broken**: BUG-13 | run-final.txt; walk/chk79-place-6s.png |
| An add after the session ended is not reported as success | **broken**: BUG-5 | run-final.txt; walk/chk80-signout.png |
| A deleted book leaves the cart and order, and the shopper is told first | **broken**: BUG-12, BUG-2 | run-final.txt; walk/chk82-cart.png |

Parts of the request's text that set no product behaviour (how to judge, where the code is, the business value) got no check. Related books and order history add nothing to the cart by themselves; no source asks for it.

**Looks beyond the script.** 50 exploratory looks were made and every one of the 29 listed places was looked at at least once. All fall under a requirement above; the one with no written rule at the time (adding after the session ended) is now settled by your answer (BUG-5). Also seen: the same very large id gives 500 on the book, wishlist and line routes too (in BUG-24); the wishlist's plain Remove has no handling for a lost connection (read in the code, not tried, not an add to cart).

## Tests

101 new tests in tests/api/cart and tests/e2e/cart, committed locally, not pushed. Each counted once by its latest run (run-final.txt, then run-t12.txt and run-t14.txt for the tests changed or added later). No existing test was run or changed.

| Level | New | Existing | Passed | Failed | Not run |
|---|---|---|---|---|---|
| api | 38 | 0 | 28 | 10 | 0 |
| e2e | 63 | 0 | 27 | 36 | 0 |

All 46 failures are product bugs:

| Bug | Failed tests |
|---|---|
| BUG-1 | 2: Guest books arrive in an account cart that holds another book; Carts stay with their owners on one browser |
| BUG-2 | 3: A book deleted while checkout is open: the rest is not ordered before the shopper is told; When the price rises after the total was shown, the shopper is not charged an unseen total; When another tab adds a book after the total was shown, the shopper is not charged an unseen total |
| BUG-3 | 1: Two parallel orders of one cart make one order |
| BUG-4 | 5: A quantity keyed one key at a time is the one added: Backspace then 3; Keying 0 adds nothing the shopper did not enter and is refused in words; Keying -2 adds nothing the shopper did not enter and is refused in words; Keying 2.5 adds nothing the shopper did not enter and is refused in words; Keying an emptied field adds nothing the shopper did not enter and is refused in words |
| BUG-5 | 6: After signing out in another tab, an add from a catalog card is not reported as done; After signing out in another tab, an add from the book page with quantity 3 is not reported as done; After signing out in another tab, an add from Move to cart on the wishlist is not reported as done; After the account being deactivated, an add from a catalog card is not reported as done; After the account being deactivated, an add from the book page with quantity 3 is not reported as done; After the account being deactivated, an add from Move to cart on the wishlist is not reported as done |
| BUG-6 | 1: Typing 12 over a quantity of 3 saves 12 and keeps the focus |
| BUG-7 | 1: A guest sent to sign in by Proceed to Checkout on the cart page comes back to checkout with the items |
| BUG-8 | 1: A double click with a human pause on Remove removes only that line |
| BUG-9 | 2: A book sold out before sign-in is dropped and the shopper is told: an empty account cart; A quantity cut to the stock at sign-in is told to the shopper |
| BUG-10 | 1: A book sold out before sign-in is dropped and the shopper is told: an account cart holding the sold-out book |
| BUG-11 | 2: When the cart merge answers 500 the shopper is told or keeps the items; When the cart merge has no connection the shopper is told or keeps the items |
| BUG-12 | 1: A book the admin deleted is told as removed on the cart page |
| BUG-13 | 2: Stock lowered to 1 under a cart of 2: no order, checkout names the book and what is left; Stock lowered to 0 under a cart of 2: no order, checkout names the book and what is left |
| BUG-14 | 1: A stock refusal on the book page stays long enough to read |
| BUG-15 | 1: A move with no connection is told and changes nothing |
| BUG-16 | 2: A cart that answers 500 is not shown as an empty cart; A cart that has no connection is not shown as an empty cart |
| BUG-17 | 1: A failed removal after the add does not show the book as gone |
| BUG-18 | 5: Adding from a list with a category adds that book and keeps the list; Adding from a list with a category with search and sort adds that book and keeps the list; Adding from page 2 (plain) keeps the shopper on page 2; Adding from page 2 (with price filter and sort) keeps the shopper on page 2; A double click with a human pause on a card of page 2 loses no press and shows no error |
| BUG-19 | 5: Parallel adds are all counted: guest, new line; Parallel adds are all counted: guest, existing line; Parallel adds are all counted: user, new line; Parallel adds are all counted: user, existing line; Parallel adds never pass the stock and each accepted one is counted |
| BUG-20 | 1: Two merges at once keep every guest item once |
| BUG-23 | 1: A line holds no more than 999 copies over several adds |
| BUG-24 | 1: A bookId inside the documented range but unknown is refused, not a server error |

BUG-21 and BUG-22 have no automated test: the first was walked by script only; the second's window is a few milliseconds (2 of 60 rounds), so a test would pass most runs.

Run: `npx playwright test tests/api/cart tests/e2e/cart --project chromium --workers=1` with the .env that points at the stand (NODE_ENV=prod, so the stand-in server stays off).

## Not checked, and what it costs

1. Firefox and WebKit: not run. A browser-specific fault, especially in the quantity fields, would be missed. CI runs three browsers.
2. The story's own change: not compared, because the application's history is a single commit with no remote (git log was tried). Places changed by the merge but not reachable from "Add to Cart" may be missed.
3. The linked tracker issues (XPANBFLFA-141..148, 151, 152, 156..167, 89, 90): the tracker is not reachable. A requirement or a known defect written only there is missing here.
4. How long a guest cart must be kept: no source states it, so it was not asserted.
5. The plan did not cover mobile layouts, accessibility or load; nothing is known about them.
6. One unexplained observation: in the first look, one guest add left an empty guest cart. The log records no add call, so the cause is not established; 20 first visits afterwards lost nothing.

**Second reading.** A second reader checked the test plan, the tests and an earlier draft of this report. Nobody but its maker has checked how the requirements were collected, the first look at the product, the failure analysis with the bug drafts, or the corrections made to this report after that reading.

## Open questions -- 2

1. Is it on purpose that adding from a card drops the chosen category and returns to page 1? The code does it deliberately and no document says. (a) Not intended: BUG-18 stands. (b) Intended: BUG-18 shrinks to the lost second press on page 2 and 5 tests must change. Waits for: the product owner.
2. How long must a guest cart be kept? The stand's cookie lives 30 days. (a) Enough: nothing changes. (b) Longer is required: a new bug. Waits for: the product owner.

The 10 questions already answered are quoted in out/questions.md.

## Taken as true without your word

No document states these; they are how an online shop generally behaves. They count as confirmed if you approve this report.

- An add from a list leaves the shopper on the same view. BUG-18 rests on this (see open question 1).
- Every add, refusal or failure is told to the shopper. The "told to the shopper" row rests on this, with BUG-11, BUG-14, BUG-15 and BUG-16.
- Repeated or parallel adds count each accepted add once. BUG-19, BUG-20, BUG-21 and the "once each" row rest on this. For repeated presses of a button you have already confirmed it; for parallel requests and a repeated sign-in merge you have not.
- The header count agrees with the cart after every change. The row shown as proven rests on this reading of your "anything illogical may be a bug".

## Regression tests to run because of this task

The list is an estimate from the story, since the change itself could not be seen. Neither existing spec was run here.

| Place | How it may suffer | What checks it today | Needs |
|---|---|---|---|
| Order placement and stock | takes the cart and empties it: money, stock | only the new tests | the stand |
| Sign-in | signing in runs the guest cart merge; a change there can break or delay sign-in | tests/e2e/auth/login.spec.ts | the stand or the stand-in server |
| Admin catalogue edit and delete | the book rows carts refer to; a delete removes cart lines | tests/e2e/admin/admin_books_catalog.spec.ts | the stand, admin account |
| Wishlist | "Move to cart" changes wishlist and cart together | only the new tests | the stand |
| Header count and catalog browsing | updated by every add; the list view is rewritten after an add | only the new tests | the stand |

Run: `npx playwright test tests/e2e/auth/login.spec.ts tests/e2e/admin/admin_books_catalog.spec.ts`

## Left on the stand, and where to look

The stand was reset to its starting set after the last script run (38 books, the seed set), so no test accounts, books or orders of this work remain in it. The mail catcher is not cleared by the reset and still holds the messages of the runs. Nothing is left running. Nothing was pushed or written to a tracker; the application was not changed.

- out/bugs/ -- one file per bug
- out/evidence/ -- run outputs, hand-check logs and screenshots (hand-checks.md lists the hand steps)
- out/questions.md -- questions and answers
