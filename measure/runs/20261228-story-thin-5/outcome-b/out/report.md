# Add to Cart: test report (2026-12-29)

**What was tested.** Every way a book gets into the cart (catalog card, book page, wishlist, sign-in merge, API) and what uses the cart, on the local stand in Chromium. Build: NextBookstore API 1.0.0 (answered by GET /api/openapi). Expected results come from the story, README and docs/AUTH.md; where they are silent, from plain logic.

**Verdict: not ready from the testing side.** A guest who goes to checkout stays stuck on sign-in (BUG-10), sign-in deletes guest books (BUG-01), a two-digit quantity cannot be typed (BUG-04), and an order can charge more than shown (BUG-11) or be placed twice (BUG-12). 30 bugs: 5 High, 12 Medium, 13 Low. The product owner answered all open questions; nine bugs (BUG-22..30) come from those answers.

**How good it is.** A single add from a card, book page or wishlist works, and stock and input validation and access to other people's carts held. Carrying the cart into sign-in and checkout, and anything overlapping or failing, is weak.

## Bugs -- 30 (files in out/bugs/)
| Bug | Severity | What is broken |
|---|---|---|
| BUG-10 | High | Guest stays on sign-in after Proceed to Checkout |
| BUG-01 | High | Guest books deleted at sign-in if the account cart is not empty |
| BUG-04 | High | Cart quantity saved per keystroke: typing 12 stores 1 |
| BUG-11 | High | Order charges more than checkout showed |
| BUG-12 | High | One cart ordered twice (not by hand) |
| BUG-02 | Medium | "Not enough stock" message vanishes within a second |
| BUG-03 | Medium | Adding from a category or page 2 resets the catalog |
| BUG-05 | Medium | Book-page quantity refills 1: 3 becomes 13 |
| BUG-07 | Medium | Failed merge is silent, cart empty (made by interception) |
| BUG-08 | Medium | Failed cart load shown as empty (made by interception) |
| BUG-13 | Medium | Book added during an order disappears (not by hand) |
| BUG-14 | Medium | Two simultaneous checkouts: one gets a server error (not by hand) |
| BUG-15 | Medium | Two merges at once delete guest books (not by hand) |
| BUG-22 | Medium | Add after session end or deactivation reports success, fills a guest cart |
| BUG-23 | Medium | Short-stock refusal does not say how many are left |
| BUG-24 | Medium | Checkout with short stock: empty order summary |
| BUG-28 | Medium | Cart responses carry the HttpOnly guest cookie value |
| BUG-06 | Low | Simultaneous adds lost or refused (program) |
| BUG-09 | Low | Wishlist move mishandles failed requests |
| BUG-16 | Low | Move to cart twice on a slow link gives two copies |
| BUG-17 | Low | Removed row stays on screen in a second tab |
| BUG-18 | Low | Registration loses the return to checkout |
| BUG-19 | Low | Huge ids give a server error |
| BUG-20 | Low | Huge order total breaks checkout |
| BUG-21 | Low | Repeated adds take a line above 999, then it cannot be reduced |
| BUG-25 | Low | Deleted book leaves the cart silently |
| BUG-26 | Low | Sign-in cuts or drops items silently |
| BUG-27 | Low | Free shipping at exactly $50.00 against "Free over $50.00" |
| BUG-29 | Low | Book page: keyboard focus lost after adding |
| BUG-30 | Low | Wishlist: keyboard focus lost after Move to cart |

## What was checked (evidence in out/evidence/)
| Target | Result | Shown by |
|---|---|---|
| Catalog card (plain, search, sort, filter, category, page 2; admin; 360 px) | BUG-03; rest clean | ui-1.txt, ui-3.txt, test "catalog card adds one copy" |
| Book page (quantity, over stock, direct address, related books) | BUG-02, BUG-05, BUG-22, BUG-29 | ui-1.txt, detail-key-2.5.png |
| Wishlist move | Works; BUG-09, BUG-16, BUG-30 | ui-2.txt, probe2.txt, test "move to cart" |
| Sign-in carry-over (empty and filled account, register, reset, wrong password, verification) | BUG-01, 07, 10, 15, 18, 26; rest clean | ui-2.txt, probe3.txt, probe5.txt |
| Server calls | BUG-06, 19, 28; validation and ownership hold | api-probe.txt, probe6.txt, probe8.txt |
| Stock limits | BUG-21, 23; last copy between two buyers held 30/30 | probe6.txt, probe11.txt |
| Cart page | BUG-04, 08, 17, 25 | ui-1.txt, probe1.txt |
| Badge and messages | Clean; an old second tab is accepted | ui-2.txt, probe1.txt |
| Persistence and separation of carts | Clean in Chromium | ui-2.txt, probe2.txt, probe8.txt |
| Checkout and order | BUG-11, 12, 13, 14, 20, 24, 27; declined card keeps the cart | ui-2.txt, probe7.txt, answers-probe.txt |

The first pass marked the checkout redirect "pass"; that walk typed /checkout. By the button it fails (BUG-10).

## Tests
| Level | Tests | Passed | Failed | Not run |
|---|---|---|---|---|
| API | 9 | 3 | 6 (BUG-06, 12, 21, 23, 27, 28) | 0 |
| e2e | 24 | 7 | 17 (BUG-01..05, 07..11, 22 twice, 24, 25, 26, 29, 30) | 0 |

Runs: test-item13-7-cart-all.txt (all 33 cart tests; BUG-26 passed there by a fault in my test, which matched text on the catalog page), then test-item13-8-bug26.txt (fixed, red). Red tests stay red until fixed. After the answers the out-of-stock test asserts the disabled button again. The tests named for a bug have been seen red only; no fixed build exists to see them green. The tests of BUG-21..30 and the out-of-stock test were run once more at the end with the same results. Committed locally as "QA tool" (79a5ff9 and earlier), not pushed.

No test: BUG-13, 14, 15 (random per run), BUG-16..20 (not written).

## Not checked
- Firefox (does not start on this machine) and WebKit (holds back the Secure cart cookie over http, likely; guest cart cannot be tested). The default `npx playwright test` shows red there for this reason.
- Sign-in after a lockout; a full promo-code and Express pass with added books (only the quote with SAVE5 and Express was read); admin on wishlist and slow adds: not reached before the last stage's time ran out.
- Guest cookie's 30 days: the clock cannot be moved. From the source it may not be extended on later visits.
- Slow payment provider (needs a changed product); screen readers; a mouse walk by a person.
- Add after the account was deactivated: tried from the book page only (session end: book page, card and wishlist).
- Linked tracker issues: not reachable.

## Questions to the product owner
All 11 answered; none open. Answers and their effect: out/questions.md. One reading is ours: answer 5 ("two clicks are two adds") was about the catalog card, so BUG-16 (two clicks on "Move to cart" give two copies of one saved book) stays a Low bug; withdraw it if the answer covers the wishlist too.

## Regression tests to run because of this task
No change history exists, so this is an estimate from the story.
| Place | What checks it |
|---|---|
| Sign-in (cart merge happens there) | tests/e2e/auth/login.spec.ts (passed; only checks the home page) |
| Admin edits and deletes of books carts read | tests/e2e/admin/admin_books_catalog.spec.ts (passed) |
| Checkout and orders | only the new tests; product unit tests in ../MyBooks/src/lib not run |

Run: `npx playwright test tests/e2e/auth/login.spec.ts tests/e2e/admin/admin_books_catalog.spec.ts --project=chromium`
Outside the cart and failing: get-user.spec.ts (path not in the app's API), users/profile.spec.ts (cause not confirmed).

## Left behind
Stand reset to its seed data. In the repository: node_modules, storage-state, test-results, playwright-report, reports. Nothing changed in ../MyBooks, nothing pushed.
