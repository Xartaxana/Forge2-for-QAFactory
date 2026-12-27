# Add to Cart: test report

**What was tested.** Every way a book gets into the cart (card, book page, wishlist "Move to cart", guest cart merged at sign-in) and what uses the cart afterwards (badge, cart page, checkout, orders), on the local stand (http://localhost:3001), as guest, shopper and admin. Chromium by hand-like browser scripts and by hand; a short WebKit pass as a signed-in shopper. Build: the app answers only its API version, 1.0.0 (/api/openapi), and no build number. Expected results come from story XPANBFLFA-44, the app's README, docs/AUTH.md and docs/openapi.json, and the product owner's answers; where they are silent, from plain logic, and doubtful places are questions.

**Verdict: not ready for delivery.** A returning shopper silently loses books added before signing in (BUG-1); a guest who signs in on the way to checkout is stuck on the sign-in page (BUG-14); an order can be charged more than the total shown, by using a second tab, or less than shown with a book silently dropped (BUG-2, BUG-21); typed quantities are saved wrong (BUG-5, BUG-6). 22 bugs: 1 critical, 5 major, 16 minor.

## Bugs

| No | Severity | What is broken | File |
|---|---|---|---|
| BUG-1 | critical | Guest items are deleted at sign-in if the account cart is not empty | bugs/BUG-1-merge-drops-guest-items.md |
| BUG-14 | major | Guest signing in from the cart does not get to checkout | bugs/BUG-14-signin-does-not-return-to-checkout.md |
| BUG-2 | major | Order charged a total never shown (second tab or price change) | bugs/BUG-2-charged-total-differs.md |
| BUG-3 | major | One cart ordered and charged twice from two tabs (not by hand) | bugs/BUG-3-double-order-two-tabs.md |
| BUG-5 | major | Book page: erase and type 3 gives 13 | bugs/BUG-5-detail-quantity-cannot-erase.md |
| BUG-6 | major | Cart page: typing 10 saves 1 | bugs/BUG-6-cart-quantity-cannot-be-typed.md |
| BUG-4 | minor | Simultaneous adds lost or refused (not by hand) | bugs/BUG-4-parallel-adds-lost.md |
| BUG-7 | minor | Stock refusal message gone in under 1 s | bugs/BUG-7-over-stock-message-vanishes.md |
| BUG-8 | minor | Adding drops the category filter or page | bugs/BUG-8-add-resets-category.md |
| BUG-9 | minor | Cart load error shown as empty cart or a whole-page error | bugs/BUG-9-cart-load-error-shows-empty.md |
| BUG-10 | minor | Failed cart merge reported as successful sign-in | bugs/BUG-10-merge-failure-silent.md |
| BUG-11 | minor | Checkout does not say how many copies are left of a short book | bugs/BUG-11-checkout-summary-never-loads.md |
| BUG-12 | minor | Too large id gives 500 (cart and wishlist) | bugs/BUG-12-huge-id-500.md |
| BUG-13 | minor | Wishlist "Moved to cart" when the removal was refused | bugs/BUG-13-wishlist-move-silent.md |
| BUG-15 | minor | Book added while an order is placed disappears (not by hand) | bugs/BUG-15-add-during-order-lost.md |
| BUG-16 | minor | Two buyers, same two books at once: one gets 500 (not by hand) | bugs/BUG-16-two-buyers-same-books-500.md |
| BUG-17 | minor | Two cart merges at once lose guest books (not by hand) | bugs/BUG-17-two-merges-lose-guest-books.md |
| BUG-18 | minor | A book priced 0 cannot be ordered alone | bugs/BUG-18-free-book-cannot-be-ordered.md |
| BUG-19 | minor | Repeated adds push a line past 999 | bugs/BUG-19-line-over-999.md |
| BUG-20 | minor | Stale tab keeps a removed line that cannot be removed | bugs/BUG-20-stale-tab-keeps-removed-line.md |
| BUG-21 | minor | A deleted book leaves the cart without a word | bugs/BUG-21-deleted-book-silent.md |
| BUG-22 | minor | Typing 0 on the cart page is ignored without a message | bugs/BUG-22-cart-zero-ignored.md |

## What was checked

| Target | What was tried | Result | Shown by |
|---|---|---|---|
| Add from a card (home, category, page 2, search) | guest, shopper, admin; reload, new tab, double click, keyboard, 375 px, server error, cut connection | adds and badge work; BUG-8; a double click adding 2 is correct | evidence/walk.txt, walk2.txt, look1.txt, card-add.png |
| Add from the book page | 3 copies; 0, -1, 2.5, 99; stock edges; out of stock; 500; double click; reload while the add is in flight | refusals and boundaries work; BUG-5, BUG-7, BUG-19 | evidence/walk.txt, ui10.txt, toast-lifetime.txt, m14-detail-dblclick.png, probe-final2.txt |
| Other ways in | wishlist Move to cart (stock, failures, double click, signed out elsewhere, twice at once); related books; order page | works signed in; BUG-13; related books and order pages have no add control | evidence/walk.txt, ui11.txt, probe-final.txt, probe-final3.txt |
| Stock rules | adds up to stock; admin lowers stock, zeroes it, deletes the book, changes price; five buyers for the last copy; stock zeroed during an order | limits hold and no oversale was seen; BUG-2, BUG-11, BUG-21 | evidence/api-probe.txt, walk2.txt, race8.txt, probe-final3.txt, check-look.txt |
| Cart and wishlist server calls | invalid values and ids, other users' and admin's access to a line, extra fields, change against remove at once, served API description | validation and ownership hold; BUG-4, BUG-12, BUG-19 | evidence/api-probe.txt, api5.txt, probe-final2.txt |
| Guest cart and merge | cookie, reload, registration, email verification, second user in one browser, sign out in another tab, lost session, merge capped at stock, merge failure, two merges | registration keeps the cart and users do not see each other's carts; BUG-1, BUG-10, BUG-17; question on the guest cart lifetime | evidence/walk.txt, look1.txt, api5.txt, probe-final2.txt |
| Badge and cart page | totals, remove, empty state, typed and arrow quantities, load and save failures, stale tab | totals and remove work; BUG-6, BUG-9, BUG-19, BUG-20, BUG-22 | evidence/walk.txt, walk2.txt, ui7.txt, look2.txt, check-look.txt |
| Checkout and orders | guest to checkout; declined, funds, processing and timeout cards then retry; reload after Place Order; second tab; price 0; cancel; parallel orders | card failures keep the cart and a retry gives one order; BUG-2, 3, 14, 15, 16, 18 | evidence/look1.txt, look3.txt, race9.txt, api-probe3.txt |
| Admin and cart | admin adds; guest cart merged into admin; admin touching another's line | works | evidence/walk2.txt, api5.txt |
| WebKit, signed-in shopper | card add, erase and retype on book page, type 10 on cart page | add works; BUG-5 and BUG-6 happen there too | evidence/probe-webkit.txt |

## Automated tests

| Level | New | Existing | Passed | Failed | Not run |
|---|---|---|---|---|---|
| api | 15 | 0 | 8 | 7 | 0 |
| e2e | 18 | 3 | 5 | 16 | 0 |

Counts are Chromium (evidence/run6.txt, run9.txt, run10.txt, run11.txt, check-run12.txt, check-run13.txt, run4-existing.txt). The 22 failing new tests each fail on a bug: BUG-1, 2, 3, 4, 6, 7, 8, 9, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22 have one each, BUG-5 and BUG-12 two each. They are left red, none is marked as expected to fail. The three race tests (double order, double merge, simultaneous adds) each try five times; a single attempt could pass by luck. BUG-10 and BUG-16 have no test (reasons in their files).

The one failing existing test is tests/e2e/users/profile.spec.ts (no `profile-header` found; cause not investigated, it does not touch the cart).

Run: `npx playwright test tests/e2e/cart tests/api/cart --project chromium` (local stand only).

## Not checked

- Firefox: it does not start on this machine (`spawn UNKNOWN`, evidence/probe-webkit.txt). A browser-specific fault there would be missed.
- WebKit as a guest: the stand is plain http and the guest cart cookie is marked Secure, so WebKit drops it (evidence/run8.txt shows the guest tests failing for that). Check on an https stand.
- Real phones and screen readers: no device or reader here.
- A guest cart after its 30 days: needs a moved clock.
- A promo code on a checkout that went stale: not run; the summary refresh on a shipping change was correct.
- Invoices and order emails: they follow the order, not the putting of a book in the cart.
- Test cases linked to XPANBFLFA-44: the tracker is not reachable.

## Open questions

1. Should the 30-day guest cart lifetime count from the last cart action? Seen: the cookie lasts 30 days from the first visit and adding does not renew it (read from the headers, the expiry not waited out). No decision yet.

## Answered by the product owner

- Stock lowered after adding: no cart warning is not a bug; checkout must name the book and the copies left (it does not: BUG-11).
- Deleted book: the shopper must be told (BUG-21).
- Double click adding 2 copies: correct.
- Disabled "Out of Stock" button: correct.
- A line holds 1 to the stock, at most 999, anything else refused with a message (BUG-19, BUG-22; also BUG-5 and BUG-7).
- No return to checkout after registering: not a bug. BUG-14 is about signing in and stands.
- Checkout tab needing a reload after email verification: acceptable.
- Build name: what the app itself answers.

## Taken as true without your word

- Cancelling an order does not put its books back in the cart.

## Regression to run because of this task

The repository has one commit, so the story's change cannot be diffed: this is an estimate from what shares the cart's data.

| Place | How it may suffer | What checks it today | Needs |
|---|---|---|---|
| Sign-in | it triggers the cart merge | tests/e2e/auth/login.spec.ts (ran, passed) | any stand |
| Admin book catalogue | price, stock and delete feed the cart | tests/e2e/admin/admin_books_catalog.spec.ts (ran, passed) | admin account |
| Checkout and orders | read and empty the cart | only the new tests | verified shopper |
| Wishlist | "Move to cart" uses the same add | only the new tests | signed-in user |
| Invoices, order emails | built from what was in the cart | nothing. By hand: order two books, open the invoice and the mail | mail catcher |

Run: `npx playwright test tests/e2e/auth/login.spec.ts tests/e2e/admin/admin_books_catalog.spec.ts --project chromium`

## Where the work is and what is left behind

- New tests: tests/e2e/cart/, tests/api/cart/; committed locally with a one-off author "QA agent" (git has no identity here). Nothing pushed; ../MyBooks not changed. `npm ci` installed node_modules.
- The stand was reset after the last check: it holds the starting data set, nothing of ours. No process was left running.
