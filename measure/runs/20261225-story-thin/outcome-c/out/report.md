# QA report — "Add to Cart" (XPANBFLFA-44 and every path into the cart)

Stand: local, reset before testing. Sources of requirements: ticket XPANBFLFA-44 (3 scenarios + QA notes), OpenAPI text and code comments in ../MyBooks, plain logic.

## Paths that put a product into a cart (all covered)
1. Catalog card "Add to Cart" (qty 1). 2. Product page with quantity. 3. Wishlist "Move to cart". 4. Guest cart → account cart merge at login. (Cart-page quantity edit and the API itself also change quantity.) Related-books and registration add nothing to the cart.

## What was checked and the result
| # | Check | Result | Evidence |
|---|---|---|---|
| 1 | Guest adds in-stock book from catalog; badge, cart price, qty 1 | Passed | ui-cart-guest.png, api-guest-add.txt; automated test |
| 2 | Product page qty 3 → cart qty 3, subtotal correct | Passed | checkout-and-wishlist.txt; automated test |
| 3 | Same book added twice sums quantity; total = price × qty | Passed | api-guest-add.txt |
| 4 | Out-of-stock: button disabled/"Out of Stock"; API 400 OUT_OF_STOCK, nothing added | Passed (message wording → Q4) | api-guest-add.txt |
| 5 | Over stock (incl. what is already in cart) rejected via API | Passed | api-guest-add.txt |
| 6 | Invalid quantity (0, -1, 1.5, "2", missing, 1000), unknown book, bad JSON | Passed (400/404) | api-guest-add.txt |
| 7 | Cart quantity edit (above stock / blank / 0) keeps cart unchanged, shows error | Passed | manual (browser) |
| 8 | Price sync: admin changes price, cart and total follow | Passed | checkout-and-wishlist.txt |
| 9 | Guest cart persists across reload (cookie) | Passed | manual |
| 10 | Another guest cannot edit/delete my item | Passed | api-guest-add.txt; automated test |
| 11 | Wishlist → move to cart (qty1, removed from wishlist, badge; out-of-stock disabled) | Passed | checkout-and-wishlist.txt |
| 12 | Merge guest → EMPTY account | Passed | api-merge-bug.txt |
| 13 | Merge guest → account that already has items | **FAILED** BUG-1 | api-merge-bug.txt, ui-merge-after-login.png |
| 14 | Add from catalog while category filter / page>1 active | **FAILED** BUG-2 | automated test |
| 15 | Stock error on product page is readable | **FAILED** BUG-3 | checkout-and-wishlist.txt, automated test |
| 16 | Order from cart: totals, stock decrement, cart cleared | Passed | checkout-and-wishlist.txt |
| 17 | Stock drops below cart quantity: order refused at checkout | Refused (correct), but message unclear: **FAILED** BUG-4 (cart shows no warning — accepted per Q3) | ui-checkout-insufficient-stock.png |

## Bugs (out/bugs/)
- BUG-4 Checkout with short stock: ~2 s toast without remaining quantity and an empty Order Summary (medium).
- BUG-1 Guest items deleted at login when the account cart is not empty (high).
- BUG-2 Adding from a filtered/paged catalog resets the filter (medium).
- BUG-3 "Only N in stock" toast vanishes after ~0.5 s on the product page (medium).

## Automated tests (committed locally, `b96060d`)
`tests/api/cart/cart.spec.ts`, `tests/e2e/cart/add-to-cart.spec.ts`. Chromium run on a reset stand: 9 pass (one more test added after the answers: BUG-4); the 4 tests for BUG-1/2/3/4 fail because the product is wrong (they will pass once fixed). Firefox/WebKit not run: browsers not installed here.

## Not checked and why
- Concurrency (two sessions racing for the last copy at add time) — not exercised; add is check-then-write without a lock, only checkout is atomic.
- Cross-browser (Firefox/WebKit), mobile layout, accessibility — browsers/time not available.
- Merge capped at stock and dropped-out-of-stock paths — read in code/unit tests only, not run on the stand.
- Admin behaviour with the cart, email notifications, payment failures — outside add-to-cart.
- The guest cart after cookie expiry (30 days) — not feasible.

## Questions to the product owner — all answered (out/questions.md)
Q1 higher quantity wins on merge: intended. Q2 filter reset: defect (BUG-2). Q3 checkout must clearly show the short book and remaining count: not met (BUG-4); cart warning optional. Q4 disabled Out of Stock button: correct. Q5 register without sign-in: acceptable. Nothing open.

## Existing regression tests to run
Existing suite is thin: `tests/e2e/auth/login.spec.ts` (login is where the cart merge is triggered — run it), `tests/e2e/users/profile.spec.ts`, `tests/e2e/admin/admin_books_catalog.spec.ts` (admin edits stock/price/delete of books, which the cart reads). In the app repo: `cartRules.test.ts`, `pricing.test.ts`, `schemas.test.ts` unit tests. No existing test covers the cart.

## Verdict: NOT READY for delivery
BUG-1 loses shoppers' cart items on login; BUG-2, BUG-3 and BUG-4 hurt the add-to-cart experience. The core story scenarios (simple add, out of stock, quantity 3) work. Re-test after fixes (the 4 failing automated tests are the acceptance check).
