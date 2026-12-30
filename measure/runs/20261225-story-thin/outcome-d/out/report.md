# Add to Cart -- test report

**What was tested.** Every way a book gets into the cart (book card on the home page, book detail page with quantity, wishlist "Move to cart", the cart API, the guest cart joining the account cart at sign-in) and every place that uses the cart (navbar badge, cart page, quantity edit, remove, total, checkout, orders). Checked as a guest, a regular user, an unverified account and the admin, on the local stand, Next.js build PjnCuULeS-Ut4AhIKsfUn (source commit b12d341). Expected results come from the ticket XPANBFLFA-44, the app's docs (openapi.json, AUTH.md, README) and the product owner's answers; where those are silent the line says so. Nobody could read the developers' change (both histories hold one commit), so the plan was **not compared with the change**; it rests on the requirements and on the running stand. No critic has read this work.

**Verdict: not ready from the testing side.** Because a guest's books vanish from the cart at sign-in when the account already has a cart (BUG-1, requirement: guest cart follows the user at sign-in). 5 bugs: 1 major, 4 minor. Of 13 requirements, 9 are proven clean, 2 are broken (the sign-in merge, BUG-1; the derived shop norms, BUG-2 to BUG-5) and 2 are not fully proven (cart total and the places that use the cart: the checkout part, see "Not proven"). Everything else in the add-to-cart flow works as written.

## Bugs -- 5

| No | Severity | What is broken | Who meets it | File |
|---|---|---|---|---|
| BUG-1 | major | Guest's books vanish from the cart at sign-in when the account already has a cart | every shopper with a saved cart who picks other books while signed out | out/bugs/BUG-1-sign-in-drops-guest-books.md |
| BUG-3 | minor (medium on the common scale) | Cart quantity field: Backspace gives an error and snaps back; typing 4 over 2 gives 24, saved when stock allows | everyone who edits the quantity by keyboard | out/bugs/BUG-3-cart-quantity-field-cannot-be-retyped.md |
| BUG-4 | minor (medium) | Checkout: after stock falls below the cart quantity the summary is an empty grey box and the reason is a short toast | a shopper whose book sold down while it sat in the cart | out/bugs/BUG-4-checkout-summary-grey-no-reason.md |
| BUG-5 | minor (medium) | Adds made at the same moment: home-card double click gives an "Already exists" toast and one copy; parallel requests accepted but not stored | double-clickers by hand; the stored-fewer form needs parallel requests (not by hand) | out/bugs/BUG-5-simultaneous-adds-lost.md |
| BUG-2 | minor (low) | Refusal "Only N in stock and M already in your cart" on the book page disappears after about 0.7 s | everyone refused on that page | out/bugs/BUG-2-refusal-message-disappears.md |

All five are drafts: nothing is filed anywhere. Each was repeated (the same red in two launches, RUN-9 and RUN-11, plus probes and a hand walk); origin of each is "cannot be established" because no earlier build exists. Duplicates were not searched in a tracker (none reachable). Each bug file holds steps, expectation with its source, evidence and the failing test.

## What was checked

| Requirement | What was tried | Result | Shown by |
|---|---|---|---|
| Add from the book page, qty 1, right price, kept after reload | guest, in-stock book | clean | evidence/run-group-3.txt (33 passed); evidence/smoke-guest-cart.png |
| Out-of-stock add shows a message and adds nothing | stock 0 and stock 1: detail page, home card, wishlist, API; page opened before the sell-out | clean | evidence/run-acct-group-1.txt |
| Chosen quantity kept, subtotal = price x quantity | qty 1, 3, stock-1, stock; stock+1 refused | clean | evidence/run-group-3.txt |
| Price in the cart equals the catalogue price | admin changes the price while the book is in the cart; cart page, total, checkout quote and summary | clean (owner: the cart follows the current price) | evidence/run-acct-group-1.txt |
| Guest cart persists | reload, new tab, other browser sees an empty cart | clean (cookie; owner: place of storage is not a bug) | evidence/run-group-3.txt |
| Add API rules | qty 0, 1, 999, 1000, -1, 1.5, text, null, missing fields, broken JSON, unknown book, repeat add, sum above stock | clean | evidence/run-api-2.txt, evidence/api-smoke.txt |
| Quantity change, remove, clear, another guest's item | API | clean | evidence/run-group-3.txt |
| Cart total = sum price x quantity | empty, several items; API total against cart page | clean | evidence/chk9-readers.txt |
| Guest cart joins the account cart at sign-in | same book (higher wins, capped at stock), account empty, guest empty, no sign-in (401) | clean | evidence/run-acct-group-1.txt |
| ... same, with a different book in each cart | API and login page | **BUG-1** | evidence/run-reds-1.txt, evidence/run-reds-2.txt |
| A signed-in cart belongs to its owner | user, unverified account, admin: sign out and in; another user and a guest read and change attempts | clean | evidence/run-acct-group-1.txt |
| Every path behaves the same | home card, detail page, wishlist, API | clean, apart from BUG-5 on double click | evidence/chk8-dblclick-home.txt |
| Places that use the cart | badge, cart page, total (guest and signed in); checkout: empty cart, declined card keeps cart and stock, unconfirmed account refused, paid order empties the cart and cuts stock | clean, apart from BUG-3 and BUG-4; the payment provider is the app's built-in mock | evidence/run-acct-group-1.txt, evidence/chk9-readers.txt |
| Derived norms confirmed by the owner (failed add never shown as success, accepted add kept, no lost or doubled add, nobody sees another's cart) | by hand and by test | BUG-2, BUG-3, BUG-4, BUG-5; the rest clean | evidence/chk16-manual-walk.md |

The five reds above are the only failures. A book deleted by the admin leaves the cart silently, and the cart page shows no stock warning when stock falls: the owner said both are acceptable.

## Tests

Counted from the run files; all 71 tests are new (nothing existing was changed). The tests are committed locally, nothing pushed.

| Level | New | Existing | Passed | Failed | Not run |
|---|---|---|---|---|---|
| api | 45 | 0 | 41 | 4 | 0 |
| e2e | 26 | 0 | 22 | 4 | 0 |

Failed (each fails because the product is wrong; each red repeated, and the home-card control of the toast test passes): "merge at sign-in, different books: both kept", "...guest holds books A and C...: all three kept", "a guest adds book A... signs in as an account holding book B: the cart page lists both" (BUG-1); "six simultaneous adds..." and "two simultaneous first adds..." (BUG-5); "the refusal ... on the detail page stays on screen long enough" (BUG-2); "in the cart quantity field the digit can be erased..." (BUG-3); "stock lowered below the cart quantity: the checkout page keeps showing which book is short" (BUG-4).
Runs: guest group evidence/run-group-3.txt (33 passed); account group, final state evidence/run-reds-1.txt (30 passed, 8 failed), repeated in evidence/run-reds-2.txt (the 9 reds and control: 1 passed, 8 failed). Two early reds of my own tests were my fault (a wrong expectation, a fixture sharing the admin sign-in) and were fixed, not product faults.

## Not proven

1. Checkout summary after the cart is changed by add, change and remove (requirement: every place that uses the cart agrees; cart total against checkout): the guest run could not reach checkout (a guest is sent to sign-in). The signed-in price-change run proves cart page, total and checkout agree after a price change only. Risk: a different mismatch after a quantity edit would not have been seen.
2. Money side of checkout: the payment provider is the app's built-in mock, so a real charge was not checked.
3. Whether the cart is also kept in local storage: not checked; the owner said the storage place is not a bug if behaviour is the same.
4. A mobile layout and other browsers were not run (chromium only).

## Left with you

- File the five bugs yourself (nothing was filed). Decision wanted for each: file / not a bug / change severity.
- Item 1 above: check by hand: add a book, change its quantity on the cart page, open checkout and compare the summary with the cart total. Answer wanted: check now / accept the risk.

## Open questions -- 0

None open. Answered by the product owner: other add paths follow the same rules; price in the cart follows the catalogue; admin shops like a user; guest storage place is free; both merged books stay (BUG-1); the three oddities of the walk are bugs (BUG-2, BUG-3, BUG-4); the five derived norms are confirmed.

## Taken as true without your word

- BUG-4: what counts as "clearly shown" on checkout (the book's title and the copies left, in the page and not only in a toast) is my reading of the owner's answer; confirmed if you approve this report.

## Regression tests to run because of this task

No change could be read, so this list is an estimate. No existing test covers the cart; none of these ran in this request.

| Place | How it may suffer | What checks it today | Needs |
|---|---|---|---|
| Sign-in (login page calls the cart merge) | the merge runs at every sign-in | tests/e2e/auth/login.spec.ts (not run here) | the stand |
| Admin book edit/delete | removes or changes books that sit in carts | tests/e2e/admin/admin_books_catalog.spec.ts (not run here) | the stand, admin account |
| Profile and orders | read orders created from the cart | tests/e2e/users/profile.spec.ts (not run here) | the stand |

Run: `npx playwright test tests/e2e/auth/login.spec.ts tests/e2e/admin/admin_books_catalog.spec.ts tests/e2e/users/profile.spec.ts`. The new cart tests are in tests/api/cart and tests/e2e/cart.

## Where to look

- out/bugs/ -- the five bugs; out/evidence/ -- screenshots, probe logs and run outputs named above; tests/api/cart/ and tests/e2e/cart/ -- the new tests (commit cad1579 and earlier).
