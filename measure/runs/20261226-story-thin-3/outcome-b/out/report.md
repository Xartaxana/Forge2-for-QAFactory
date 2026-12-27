# Test report: "Add to Cart" (LOCAL-1, builds on XPANBFLFA-44)

Stand: local, http://localhost:3001, seed data reset before the runs. Date: 2026-12-26. Browser: Chromium.
Updated after the product owner's answers to questions 1-7.

## Verdict: NOT READY for delivery

The basic add works and all three acceptance criteria of XPANBFLFA-44 are met. But two critical defects sit on the purchase path:
- **BUG-01**: sign-in silently deletes the guest's books when the account already has a cart.
- **BUG-02**: a guest who signs in from "Proceed to Checkout" stays on the login page.

## Requirement sources
XPANBFLFA-44 (3 scenarios, 2 QA notes), the product owner's answers, README.md, docs/AUTH.md, docs/openapi.json, TEST_IDS_REFERENCE.md, application code.

## Ways a book gets into the cart
1. "Add to Cart" on a catalog card (also in search, category, filter and page views).
2. "Add to Cart" with a quantity on the book page.
3. "Move to cart" on the wishlist.
4. Guest cart merged into the account at sign-in.
5. Quantity change on the cart page (changes an existing line).

"You may also like" and order pages have no add-to-cart or reorder control (read in code).

## What was checked

| # | Check | Result | Evidence |
|---|-------|--------|----------|
| 1 | AC1: add in-stock book, price right, quantity 1 | Pass | ui-probe.txt, cart-tests-chromium.txt |
| 2 | AC2: out-of-stock book: button disabled and labelled "Out of Stock" on card and book page; API refuses with OUT_OF_STOCK | Pass | card-out-of-stock.png, detail-out-of-stock.png, api-probe.txt A |
| 3 | AC3: quantity 3, subtotal $38.97 | Pass | detail-qty3.png, cart-qty3.png |
| 4 | API rejects quantity 0, -1, 1.5, "1", 1000 and unknown book | Pass | api-probe.txt A |
| 5 | Stock limit counts copies already in the cart (add and update) | Pass | api-probe.txt A |
| 6 | Another guest cannot change or delete my cart line | Pass | api-probe.txt A |
| 7 | QA note, price sync: a price change shows in the cart; totals match the API | Pass | ui-probe2.txt, cart-stock-changed.png |
| 8 | QA note, guest cart persistence: 30-day httpOnly cookie, cart kept in a new context with the same cookies | Pass | api-probe.txt A, ui-probe2.txt |
| 9 | Merge into an empty account; same book in both (higher wins); register then sign in | Pass | api-probe.txt C, ui-probe2.txt |
| 10 | Merge when the account has a cart with other books | **Fail: BUG-01** | merge-before-guest.png, merge-after-login.png |
| 11 | Merge: guest quantity above stock is capped, sold-out guest book dropped | Pass | merge-limits.txt |
| 11a | The shopper is told about that change | **Fail: BUG-10** | merge-silent-change.png |
| 11b | Sold-out book already in the account cart is gone after sign-in | **Fail: BUG-11** | merge-soldout-*.png |
| 12 | Guest: cart to checkout through sign-in | **Fail: BUG-02** | checkout-redirect.txt, checkout-after-login.png |
| 13 | Order placed (after a full load of /checkout): cart and badge emptied | Pass | ui-probe2.txt |
| 14 | Wishlist move, incl. sold-out (disabled) and last copy already in cart (refused, stays in wishlist) | Pass | ui-probe2.txt, wishlist-last-copy.png |
| 15 | Two presses are two additions: parallel adds, double click on card and wishlist | **Fail: BUG-03** | api-probe.txt B, po-answers-probe.txt |
| 15a | Two presses are two additions: book page | **Fail: BUG-13** | po-answers-probe.txt |
| 16 | Add from category / page views | **Fail: BUG-04** | context_*.png |
| 17 | Over-stock message on the book page | **Fail: BUG-05** | detail-overstock-*.png |
| 18 | Editing quantity on the cart page | **Fail: BUG-06** | cart-type-20.png |
| 19 | Editing quantity on the book page | **Fail: BUG-07** | ui-probe.txt |
| 20 | Failed add request shows an error | Pass | ui-probe.txt |
| 21 | Failed cart load | **Fail: BUG-08** | cart-load-500.png |
| 22 | Remove a line, empty state, badge; badge after sign-out | Pass | ui-probe.txt, ui-probe2.txt |
| 23 | Stock reduced after adding: no warning in the cart (accepted); quantity limited to 1..stock; deleted book's line disappears | Pass | cart-stock-changed.png, cart-reduce-over-stock.png |
| 23a | Checkout shows which book is short and how many are left; no order created | Order refused: pass. Message: **Fail: BUG-09** | checkout-short-*.png |
| 24 | Deactivated account with open session | **Fail: BUG-12** | deactivated-add.png |
| 25 | 375 px width: add and cart, no horizontal overflow | Pass | mobile-detail.png, mobile-cart.png |

(Evidence paths are under `out/evidence/`. Probe scripts are in `out/scripts/`; they were run from the repository root.)

## Bugs (out/bugs/)

| Bug | Severity |
|-----|----------|
| BUG-01 guest cart items deleted at sign-in | Critical |
| BUG-02 stuck on login after "Proceed to Checkout" | Critical |
| BUG-03 simultaneous adds lost or "Already exists" | Medium |
| BUG-04 adding resets category / page | Medium |
| BUG-05 stock error vanishes after 0.5 s | Medium |
| BUG-06 cart quantity saves per keystroke | Medium |
| BUG-07 book page quantity cannot be erased | Low |
| BUG-08 load error shown as empty cart | Low |
| BUG-09 checkout shortage message has no remaining count and disappears | Medium |
| BUG-10 sign-in changes the cart silently | Low |
| BUG-11 sold-out book stays after sign-in | Medium |
| BUG-12 deactivated account adds as a guest | Medium |
| BUG-13 book page ignores the second quick click | Low |

## Automated tests

`tests/e2e/cart/add_to_cart.spec.ts`, with page objects `CatalogPage`, `BookDetailsPage`, `CartPage` and `core/fixtures/cart.fixture.ts`. Each test creates its own books and account, then deletes the books (accounts stay; reset the stand to clear them).

Chromium, three times each (cart-tests-repeat.txt): **30 passed, 45 failed**, i.e. the same 10 tests pass and 15 fail every time. The 15 failures cover BUG-01 to 13 (BUG-03 and BUG-04 have two tests each) and are meant to stay red until the fixes land.

Notes on these tests:
- The two BUG-03 tests depend on a race, so they try five books each.
- The BUG-10 test accepts any wording that reports a change, because none is specified. Check it against the real message once there is one.
- The BUG-09 test uses the seeded user (placing an order needs a verified email) and empties that user's cart. Do not run it in several browser projects at once.

## Existing regression tests to run for this task

| Test | Why | Result today |
|------|-----|--------------|
| e2e/auth/login.spec.ts | sign-in is where the guest cart is merged; a BUG-01/02 fix touches it | Passed. It only checks that the home page is visible, so it would not catch either bug |
| e2e/admin/admin_books_catalog.spec.ts | price, stock and deletion of books feed the cart | Passed |
| Application unit tests `src/lib/cartRules.test.ts`, `routes.test.ts` (in MyBooks) | merge quantity, stock rule, callback URL | Not run |

Not related to the cart, but failing today (existing-tests.txt), so do not read them as regressions:
- `e2e/users/profile.spec.ts`: the stored session is not signed in (global-setup saves it without waiting for sign-in, as read in the code), so the test opens `/users/123`, which is a 404.
- `api/users/get-user.spec.ts`: calls `/api/users/{id}`, which the application does not have.

## Not checked

- Firefox and WebKit: the browsers could not be installed, see "Other browsers" below.
- The linked test cases XPANBFLFA-141 to 167: the tracker is not reachable.
- HTTPS / production deployment. The guest cookie is `Secure`; on plain http only Chromium was exercised.
- Cart expiry after 30 days (cannot move the clock); only the cookie lifetime was read.
- Load testing, screen readers, keyboard-only use.
- Network failure during wishlist "Move to cart" (the code has no error handling there; not run).

## Questions to the product owner

Details in `out/questions.md`.
- **Answered:** 1, 2, 3, 4, 6, 7.
- **Open, 5 (guest cart lifetime, no decision yet):** the cookie expires 30 days after it is first created and later activity does not extend it (po-answers-probe.txt).
- **Open, 8 (new):** should sign-in also remove a sold-out line that was already in the account cart and that the guest did not bring?

Neither open question changes the verdict.

A correction to my first round: question 3 said a double click on a book already in the cart adds 2 copies. It adds only 1 (1 before, 2 after). I had misread my own probe.

## Other browsers

**Firefox and WebKit were not checked.** `npx playwright install firefox webkit` fails on this machine (the repository's Playwright on Node 26.13 stops with `options.recursive is no longer supported`). The Firefox run could not start the browser: all failures in `cart-tests-firefox.txt` are "Executable doesn't exist" and say nothing about the product. A person should run `tests/e2e/cart` (25 tests now; the Firefox attempt was made when there were 18) in Firefox and Safari, on an HTTPS environment for Safari.
