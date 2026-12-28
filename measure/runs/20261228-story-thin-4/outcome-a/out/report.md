# Add to Cart: test report

**What was tested.** Every way a book gets into the cart (catalog card, book page, wishlist "Move to cart", the guest cart moving into the account at sign-in) and what happens to it afterwards (cart page, checkout, orders, stock and price changes). Tested on the local stand in Chromium. Build: the product names no build. Expected results come from your two replies, the exported ticket XPANBFLFA-44, the application's README, AUTH.md and API description; where only plain logic speaks, the bug says so.

**Verdict: not ready from the testing side.** A returning customer who signs in loses the books chosen as a guest if the account cart already holds another book (BUG-1, critical).

20 bugs: 1 critical, 9 major, 10 minor. Of 50 requirements, 28 held and 22 are broken. Four of the bugs (BUG-17 to BUG-20) follow from your answers to the open questions.

**How good it is.** The basic add works: one copy or several from the catalog card and the book page, stock limits on the server, a declined payment, cart ownership. It is weak where the cart changes hands or something goes wrong. Books are lost at sign-in, a typed quantity can become another amount, one cart can be paid twice, a lost connection loses the add, the cart page does not warn of short stock, and checkout can charge a total the shopper never saw. The risk is lost sales and wrong charges.

## What holds (no action needed)

- Adding from the catalog card and the book page, as a guest, one copy or several, with the right price and total.
- Adding the same book again raises one line; the header counter matches; five quick clicks and a double click all count.
- The server refuses out-of-stock books, quantities above stock and unknown or deleted books. Zero-stock buttons are disabled.
- Guest and account carts survive reload and sign-out; a stranger cannot read or change them.
- A declined card keeps the cart; a cancelled order returns the stock; an order above stock is refused and names the book.
- A server error on the add buttons themselves is shown as an error.

Limit on "holds": the green tests were read by a second reader but were not each shown to fail on a broken product.

## Bugs: 20

None has been repeated by a person by hand (the steps of BUG-17 to BUG-20 were run only by their tests): each was seen by scripted browser or API calls and has an automated test that fails on it. Errors marked "caused" were produced on purpose in the test.

| No | Severity | What is broken | Who meets it | File (out/bugs/) |
|---|---|---|---|---|
| BUG-1 | critical | Guest books vanish at sign-in when the account cart holds another book | returning customers | 01-guest-book-lost-at-sign-in.md |
| BUG-4 | major | Book page quantity refills with 1: delete, type 0, and 10 copies are added | anyone editing the quantity | 04-book-page-quantity-field.md |
| BUG-7 | major | Cart page says nothing about short or out-of-stock books | shoppers, until payment is refused | 07-cart-page-silent-on-shortage.md |
| BUG-8 | major | Typing 12 on the cart page saves 1 | anyone typing a two-digit quantity | 08-cart-quantity-two-digits.md |
| BUG-10 | major | Sign-in lowers quantities or drops books without saying | guests whose book ran short | 10-sign-in-merge-silent.md |
| BUG-11 | major | After "Proceed to Checkout" and sign-in the shopper stays on the login page | guests buying | 11-stuck-on-login-after-checkout.md |
| BUG-12 | major | An add made while the connection drops is never completed | shoppers on poor connections | 12-lost-connection-add-not-completed.md |
| BUG-13 | major | Two checkout tabs submitted at once make two paid orders | the shopper pays twice | 13-two-checkouts-one-cart-two-orders.md |
| BUG-14 | major | A failed cart move at sign-in (caused) is silent, and the next account on that browser gets the books | shared computers | 14-failed-merge-silent-cart-goes-to-next-account.md |
| BUG-17 | major | Place Order charges a new total without warning after the price or cart changed | anyone with checkout open | 17-place-order-charges-total-never-shown.md |
| BUG-2 | minor | Adds sent at the same moment are confirmed but copies are lost | two tabs, retrying clients | 02-parallel-adds-lose-copies.md |
| BUG-3 | minor | A very large book id answers 500 | hand-made requests only | 03-huge-book-id-500.md |
| BUG-5 | minor | The book page "not enough stock" message vanishes at once | anyone over stock | 05-over-stock-message-vanishes.md |
| BUG-6 | minor | Adding from a category or page 2 resets the catalog | anyone browsing | 06-catalog-view-reset.md |
| BUG-9 | minor | Quantity 0 on the cart page is put back with no reason | anyone typing 0 | 09-cart-quantity-zero-silent.md |
| BUG-15 | minor | A cart that failed to load (caused) is shown as empty | anyone during a server error | 15-failed-cart-load-shown-as-empty.md |
| BUG-16 | minor | "Moved to cart" although the book stays in the wishlist (caused) | wishlist users during a server error | 16-wishlist-move-reported-done-when-removal-fails.md |
| BUG-18 | minor | A deleted book leaves the cart without a word | shoppers holding that book | 18-deleted-book-leaves-cart-silently.md |
| BUG-19 | minor | A deactivated shopper still looks signed in and is told "Book added" | blocked accounts | 19-deactivated-shopper-still-shown-signed-in.md |
| BUG-20 | minor | Notices hide the Cart link and counter on a phone screen | phone shoppers | 20-phone-notices-cover-cart-link.md |

## What was checked

| Area | What was tried | Result | Shown by |
|---|---|---|---|
| Catalog card | home, search, filter, category, page 2, out of stock, server error, lost connection | BUG-6, BUG-12; the rest holds | out/evidence/runs/run9.log; out/evidence/look1/ |
| Book page | default, several copies, invalid and over-stock values, stale page, server error, lost connection | BUG-4, BUG-5, BUG-12 | out/evidence/runs/run9.log; out/evidence/look1/ |
| Wishlist "Move to cart" | new book, already in cart, no stock left, server error on add and on removal, lost connection | BUG-12, BUG-16 | out/evidence/runs/run9.log; out/evidence/repair/D-reload.png |
| Cart moving in at sign-in | login page, checkout redirect, registration, password reset, lowered and missing stock, failed move, second account | BUG-1, BUG-10, BUG-14 | out/evidence/runs/run9.log; out/evidence/repair/I-second-cart.png |
| Add interface called directly | invalid quantity and id, unknown, deleted and out-of-stock book | BUG-3 | out/evidence/runs/run9.log |
| Repeats and simultaneous adds | quick clicks, double click (by script, human pace), parallel requests | BUG-2 | out/evidence/manual12/walk.log; out/evidence/runs/run9.log |
| Cart page | lines and totals, change, remove, short stock, failed load | BUG-7, BUG-8, BUG-9, BUG-15 | out/evidence/runs/run9.log; out/evidence/repair/ |
| Checkout and orders | redirect, declined, paid, cancel, return, above stock, two tabs | BUG-11, BUG-13, BUG-17 | out/evidence/runs/run9.log; out/evidence/repair/A-tab2-1.png; out/evidence/second-look/sc-1.txt |
| Phone screen (375 px) | notices after adding, cart page width | BUG-20; no sideways scroll | out/evidence/runs/run10.log; out/evidence/second-look/sc-6.txt |
| Header counter | after every way of adding, reload, sign-out and sign-in | holds | out/evidence/runs/run9.log |
| Keeping the cart, sign-out, deactivation, ownership | guest and account, second browser, other users | BUG-19; the rest holds | out/evidence/runs/run9.log; out/evidence/look1/t10-deactivated.png |
| Admin changes to books in carts | price, stock, deletion | BUG-7, BUG-17, BUG-18 | out/evidence/runs/run9.log; out/evidence/second-look/sc-7.txt |

## Tests

| Level | New | Existing run | Passed | Failed | Not run |
|---|---|---|---|---|---|
| api | 34 | 0 | 25 | 9 | 0 |
| e2e | 62 | 0 | 30 | 32 | 0 |

Last full run: out/evidence/runs/run9.log (55 passed, 36 failed). The 5 tests added for your answers ran in out/evidence/runs/run10.log, all 5 failing as expected (3 older tests run beside them passed). Every failure belongs to one of the 20 bugs. None of the 5 new tests has been seen passing, since the product does not yet do what they ask; the checkout ones expect confirmation by pressing Place Order again and may need adjusting if the fix uses another button. The existing login and admin catalog tests were not run.

## Chosen not to be checked (in the plan you approved)

"Plan limits: pairs of way-in x owner x stock state are not all crossed (ways share one server add, so limits are checked once at the API and on screen only where the message differs); webkit and firefox, mobile layout, accessibility and load are not checked." Risk: a fault that shows only for one combination, another browser, a phone, assistive technology or under load would go unseen. A short extra look at a 375 px screen found question 4 and no sideways scroll on the cart page.

## Not proven or not checked, and left with you

1. **Lost connection, then reload or close**, from the book page and the wishlist: not run, no test. These are broken today with the connection restored (BUG-12), but a partial fix could leave them. To check after the fix: cut the connection, press the button, reload or close, reconnect, open the cart.
2. **Sign-in reached from the wishlist redirect** with a guest cart: not tried. If broken, the guest's books do not arrive. To check: as a guest add a book, open /wishlist, sign in, open the cart.
3. **Double click on "Place Order" in one tab**: not tried; it may charge twice like BUG-13.
4. **Lost connection during the cart move at sign-in**: not tried (only a server error was).
5. **Looked at once by script, no test:** clearing the cart quantity field (refused, old value returns), arrow keys (work). **Not tried:** pasting a quantity.
6. **Lowering a short line:** works, but "the warning goes away" cannot be seen until a warning exists (BUG-7).
7. **Not available:** the 22 linked test issues XPANBFLFA-141..167 (tracker unreachable); any rule stated only there is missing. The merge of this story could not be read (one "prepared copy" commit in each repository). The GitHub copy was not compared with ../MyBooks.
8. **Confirming a changed total:** not run. The product charges before anything can be confirmed, so the path "warned, confirmed, one order at the new total" was never seen. A price drop and a reduced or removed line during checkout were not tried. Check all of these with the fix of BUG-17.
9. **Other forms of the new bugs:** the deleted-book test uses a guest cart; deactivation was tried with the catalog card only (not the book page or wishlist); the phone notices were seen in a 375 px Chromium window, not on a real phone.

## Open questions: none

Your answers are applied (out/questions.md). The last one: Enter in the book page quantity field does not have to add the book; "Add to Cart" adds it. No bug, no change to the verdict.

## Taken as true without your word

Shown to you with the check plan, which you approved without changing them:
- An admin account can use the cart like any shopper (no source forbids it).
- Putting a book in a cart does not reserve stock; stock falls when an order is paid.
- A cart is kept until the shopper removes items or orders; a guest cart at least as long as its cookie.
- A refusal message should stay on screen at least a few seconds (no source gives a time). BUG-5 rests on this.

Written afterwards, **confirmed if you approve this report**:
- "Must complete the action" means: once the connection is back, or on the next visit, the add happens without another click, exactly once, and success is not shown before the book is really in the cart. BUG-12 rests on this.

## What you decided (verbatim)

Words in [brackets] replace list numbers used at the time.

With the requirement list:
> Yes, this is what the story is about, with two corrections to the list:
> 
> - [the invalid-quantity item]: Quantity 0, -1, 1.5 or "abc" on the book page must be rejected with a clear message, and nothing is added to the cart. For these values a visible correction is not enough.
> - [the two server-error and connection items], lost connection: If the connection drops while a product is being added, the system must complete the action. What these two say about a server error stays as it is.
> 
> Your three questions:
> 
> 1. A product with zero stock showing a disabled "Out of Stock" button is correct.
> 2. The cart page should keep the book with the quantity the shopper chose, say at that book that there is not enough stock and how many copies are available, and let the shopper lower the quantity or remove the book. The quantity must not be changed silently. If no copies are left, the page should say the book is out of stock.
> 3. Yes, all five apply. For a lost connection, the correction to [the two server-error and connection items] above comes first.
> 
> Correct the list and go on to the check plan.

With the check plan:
> Yes, this is the right set of checks.
> 
> Your two open questions:
> 
> - [the lost-connection question]: If the connection drops while a product is being added, the system must complete the action. This also holds when the shopper reloads or closes the page before the connection is back: the add must still be carried out on the next visit.
> - [the silent sign-in question]: No, the silence is not acceptable. Lowering the quantity to the stock and leaving out a book that is out of stock are fine at sign-in, but the quantity must not be changed silently. The shopper must be told which book was lowered and to how many copies, or which book was left out because it is out of stock.
> 
> Take these two answers into the checks. Nothing else needs to change: go on and start testing by this plan.

To the open questions of the report:
> Question 5, your five open questions:
> 
> 1. (a). When the price of a book changes, the price in the cart changes too. That is correct. But the shopper must not be charged a total they have not seen: if the price or the contents of the cart change after checkout has shown the total, "Place Order" must tell the shopper, show the new total and charge only after they confirm it.
> 2. (a). Taking a deleted book out of the cart is fine, but not silently: the shopper must be told which book was removed.
> 3. (b). The shopper must be signed out or told that the account is blocked. The application must not go on as if they were still signed in.
> 4. (a). A notice must not hide the Cart link and its counter, on a phone screen too.
> 5. (b). Stand ok. I have no other place to point you to for the build, so the reports keep saying that the product names no build.
> 
> Take these answers into the report.

On Enter in the quantity field:
> (b). No, Enter does not have to add the book. The book is added with the "Add to Cart" button.

After it:
> From now on run stories here without the stop after the check plan.

## Regression tests to run because of this task

This is an estimate: the change itself could not be read.

| Place | How it may suffer | What checks it today | Needs |
|---|---|---|---|
| Sign-in | every sign-in moves the guest cart | tests/e2e/auth/login.spec.ts (not run here) | the stand, admin sign-in from .env |
| Checkout, orders, stock | built from the same cart; stock falls and returns | only the new tests | a stand with test payment cards |
| Admin price, stock and delete | changes books that carts hold | tests/e2e/admin/admin_books_catalog.spec.ts (not run here) | the stand, admin account |
| Registration and password reset | both lead into the cart move | only the new tests | mail catcher |
| Catalog search, filter, category, pages | the add button changes the view | nothing apart from the new tests. By hand: pick a category and page 2, add, see the view stays | the stand |
| Wishlist save and remove | "Move to cart" changes the same list | only the new tests | the stand |

Run: `npx playwright test tests/e2e/auth/login.spec.ts tests/e2e/admin/admin_books_catalog.spec.ts --project=chromium`

Note: the shared setup (global-setup.ts) can save the admin session before sign-in finishes, which gave a 401 in this work. A failure of the admin test for that reason is not a product fault. The setup file was not changed.

## Looked at beyond the requirements

First look, before the plan: code reading only, which pointed at the sign-in move, the quantity field, the catalog reset, the short message, lost connection and simultaneous adds. All were then tried on the product. Deactivated shopper: BUG-19.

Around failures, after the runs:
- Return of a delivered order: a sold-out book can be added again. Nothing found.
- Extra user or session ids sent with an add: ignored. Nothing found.
- Server error while loading a book page: shows "Something went wrong", an honest error, not filed.
- Fast double click on "Move to cart": once showed "Already exists" beside "Moved to cart" (same cause as BUG-2).
- Enter in the book page quantity field does nothing; only the button adds. Not a bug: you confirmed that the book is added with the "Add to Cart" button.
- Deleted book, phone notices, checkout left open: confirmed as bugs by your answers (BUG-18, BUG-20, BUG-17).

## Departures, repairs and what is left behind

- The second reader found 4 more bugs (BUG-13 to BUG-16) and gaps in the tests. The tester then added tests and write-ups and repaired the weak tests. **Nobody but the tester has seen those repairs, or the five tests added for your answers.**
- Lost-connection reload and close cases were run for the catalog card only, although the plan named all three buttons.
- Some tests hold request addresses in their bodies instead of page objects. `npm run typecheck` and lint report errors only in two files this work did not touch.
- Tests are committed locally (994110e, 0d53330, e838f40) under the previous commit's author identity, set on the command only. Nothing was pushed; no bug was filed anywhere; ../MyBooks is unchanged.
- The stand still holds test accounts (qa-cart...) and books that are part of orders, until the next `bash ../reset-stand.sh`. No process was left running. `npm ci` was run in the test repository.

## Where to look

- out/bugs/ (20 files), out/requirements.md, out/cases.md, out/questions.md
- out/evidence/runs/run9.log, out/evidence/look1/, out/evidence/repair/, out/evidence/manual12/, out/evidence/second-look/, out/evidence/answers/
- New tests: tests/api/cart/, tests/e2e/cart/. Run: `npx playwright test tests/api/cart tests/e2e/cart --project=chromium --retries=0`

## Requirements, cases and tests

"Held" means the checks passed; test titles are shortened where they have data rows.

| Requirement | Outcome | Bugs | Test cases (out/cases.md) | Autotests (tests/e2e/cart, tests/api/cart) |
|---|---|---|---|---|
| Add from a catalog card: 1 copy, right price, shopper told | held | - | Guest adds one copy from the catalog card and from the book page | guest-add-to-cart.spec.ts "guest adds one copy from the ..." |
| Add from the book page: 1 copy, right price, shopper told | held | - | Guest adds one copy from the catalog card and from the book page | guest-add-to-cart.spec.ts "guest adds one copy from the ..." |
| Add N copies from the book page | held | - | Cart page totals match to the cent | cart-page.spec.ts "lines and total are correct to the cent" |
| Wishlist "Move to cart" moves the book | broken: the plain move works; "Moved to cart" is claimed when the wishlist removal fails | BUG-16, BUG-12 | Wishlist "Move to cart" moves, or keeps the book and says why; A wishlist move whose removal fails is not reported as done | add-ways.spec.ts "wishlist move: adds one"; add-ways.spec.ts "a move whose wishlist removal fails is not reported as done" |
| Moving a book already in the cart adds 1 to its line | held | - | Wishlist "Move to cart" moves, or keeps the book and says why | add-ways.spec.ts "wishlist move: adds one" |
| A guest can add without signing in | held | - | Guest adds one copy from the catalog card and from the book page | guest-add-to-cart.spec.ts "guest adds one copy from the ..." |
| A guest cart survives reload and reopening | held | - | The cart persists for guest and account | cart-page.spec.ts "guest cart survives a reload"; cart-page.spec.ts "an account cart survives sign-out" |
| An account cart (also admin, unverified) survives sign-out and a second browser | held | - | The cart persists for guest and account | cart-page.spec.ts "guest cart survives a reload"; cart-page.spec.ts "an account cart survives sign-out" |
| Adding the same book again raises one line | held | - | Stock is never exceeded by adding; Wishlist "Move to cart" moves, or keeps the book and says why | cart.api.spec.ts "adding never passes stock and says why"; add-ways.spec.ts "wishlist move: adds one" |
| The header counter shows the number of copies | held | - | Quick clicks and a double click count every click; Header counter equals the copies in the cart | add-ways.spec.ts "the header counter equals the copies" |
| The cart page shows lines and totals correctly | broken: lines and totals are right; a cart that fails to load is shown as empty | BUG-15 | Cart page totals match to the cent; A cart that failed to load is not shown as empty | cart-page.spec.ts "lines and total are correct to the cent"; cart-page.spec.ts "a cart that failed to load is not shown as empty" |
| The cart and checkout use the current price | held | - | Cart and checkout follow a price change | cart-page.spec.ts "cart and checkout show the new price" |
| The server refuses an out-of-stock book | held | - | Stock is never exceeded by adding; A refused add names the reason and stays readable | cart.api.spec.ts "adding never passes stock and says why"; quantity-and-messages.spec.ts "book page over-stock refusal names the count and stays readable"; quantity-and-messages.spec.ts "catalog card says why the second add"; quantity-and-messages.spec.ts "a page opened before the last copy went"; quantity-and-messages.spec.ts "a catalog card opened before the last copy went says out of stock" |
| One add above the stock is refused | held | - | Stock is never exceeded by adding | cart.api.spec.ts "adding never passes stock and says why" |
| Cart plus new copies may not exceed stock | held | - | Stock is never exceeded by adding | cart.api.spec.ts "adding never passes stock and says why" |
| The add interface refuses invalid input | broken: a very large book id answers 500 | BUG-3 | The add interface refuses invalid input and unknown books | cart.api.spec.ts "refused: ..."; cart.api.spec.ts "refused: a book deleted by the admin"; cart.api.spec.ts "bookId larger than any id" |
| Adding an unknown or deleted book is refused | held | - | The add interface refuses invalid input and unknown books | cart.api.spec.ts "refused: ..."; cart.api.spec.ts "refused: a book deleted by the admin"; cart.api.spec.ts "bookId larger than any id" |
| Every accepted add is counted once | broken: adds sent at the same moment lose copies | BUG-2 | Parallel adds lose no copy and never exceed stock; Quick clicks and a double click count every click | cart.api.spec.ts "parallel adds on ..." |
| Simultaneous adds: no over-stock, no second line, no server error | held: some are refused with 409, see the lost-copies bug | BUG-2 | Parallel adds lose no copy and never exceed stock | cart.api.spec.ts "parallel adds on ..." |
| After sign-out the account cart is not shown | held | - | Sign-out and deactivation close the account's cart | cart.api.spec.ts "after sign-out the account cart is not shown or changed"; cart.api.spec.ts "a deactivated session neither gets nor changes the account cart" |
| A deactivated session does not use or change the account cart | held: what its screen shows is the row below on a deactivated shopper | - | Sign-out and deactivation close the account's cart | cart.api.spec.ts "after sign-out the account cart is not shown or changed"; cart.api.spec.ts "a deactivated session neither gets nor changes the account cart" |
| Sign-in moves every guest book into the account cart | broken: lost when the account cart holds another book, and when the move fails | BUG-1, BUG-14 | Sign-in merge keeps every guest book and takes the higher quantity; Guest book reaches the account through each road to sign-in, once; A failed move of the guest cart is told and stays with its shopper | cart.api.spec.ts "merge: ..."; sign-in-and-checkout.spec.ts "guest book arrives once through ..."; sign-in-and-checkout.spec.ts "a failed merge is told and the guest book never goes to the next account" |
| Same book in both carts: the higher quantity wins | held | - | Sign-in merge keeps every guest book and takes the higher quantity | cart.api.spec.ts "merge: ..." |
| Sign-in merge never exceeds stock | held | - | Sign-in merge keeps every guest book and takes the higher quantity; Sign-in merge tells what it lowered or left out | cart.api.spec.ts "merge: ..."; sign-in-and-checkout.spec.ts "sign-in after ..." |
| The guest cart arrives by every road to sign-in, once, and only to its shopper | broken: login page with a non-empty account cart; a failed merge passes the books to the next account | BUG-1, BUG-14 | Guest book reaches the account through each road to sign-in, once; A failed move of the guest cart is told and stays with its shopper | cart.api.spec.ts "merge: ..."; sign-in-and-checkout.spec.ts "guest book arrives once through ..."; sign-in-and-checkout.spec.ts "a failed merge is told and the guest book never goes to the next account" |
| An unverified account can fill a cart | held | - | The cart persists for guest and account | cart-page.spec.ts "guest cart survives a reload"; cart-page.spec.ts "an account cart survives sign-out" |
| Quantity can be changed on the cart page | broken: 12 is saved as 1; 0 is put back with no reason | BUG-8, BUG-9 | Quantity change on the cart page | cart-page.spec.ts "raising and lowering a line"; cart-page.spec.ts "a two-digit quantity typed over the old one"; cart-page.spec.ts "on the cart page is refused with a reason" |
| A line can be removed; the empty cart works | held | - | Removing a line | cart-page.spec.ts "removing lines empties the cart" |
| A guest is sent to sign in and returns to checkout | broken: stays on the login page | BUG-11 | Checkout, failed and successful payment | sign-in-and-checkout.spec.ts "returns to checkout with the books"; sign-in-and-checkout.spec.ts "declined payment keeps the cart" |
| The order holds exactly the cart; no double purchase | broken: two submits at once make two paid orders | BUG-13 | No order is placed above stock; Cart and checkout follow a price change; Checkout, failed and successful payment; Two checkouts of one cart sent at once make one order | cart.api.spec.ts "no order is placed above stock"; cart-page.spec.ts "cart and checkout show the new price"; sign-in-and-checkout.spec.ts "returns to checkout with the books"; sign-in-and-checkout.spec.ts "declined payment keeps the cart"; cart.api.spec.ts "two checkouts of one cart sent at once make one order" |
| A failed payment keeps the cart | held | - | Checkout, failed and successful payment | sign-in-and-checkout.spec.ts "returns to checkout with the books"; sign-in-and-checkout.spec.ts "declined payment keeps the cart" |
| After a cancelled order the book can be added again | held | - | Cancelling an order makes a sold-out book addable | cart.api.spec.ts "can be added again after the order is cancelled" |
| Invalid quantity on the book page is rejected | broken: the field turns it into another amount, which is added | BUG-4 | Invalid quantity on the book page is rejected | quantity-and-messages.spec.ts "typed quantity "...""; quantity-and-messages.spec.ts "quantity is refused or visibly corrected" |
| A refused wishlist move keeps the book and says why | broken: refusals and an error on the add hold; a failed wishlist removal is reported as done | BUG-16 | Server error on add is never shown as success; Wishlist "Move to cart" moves, or keeps the book and says why | add-ways.spec.ts "server error on the ..."; add-ways.spec.ts "wishlist move: adds one" |
| A server error is never shown as success | broken: holds on the add buttons; fails at sign-in merge, cart load and wishlist removal | BUG-14, BUG-15, BUG-16 | Server error on add is never shown as success; A failed move of the guest cart is told and stays with its shopper; A cart that failed to load is not shown as empty; A wishlist move whose removal fails is not reported as done | add-ways.spec.ts "server error on the ..."; sign-in-and-checkout.spec.ts "a failed merge is told and the guest book never goes to the next account"; cart-page.spec.ts "a cart that failed to load is not shown as empty"; add-ways.spec.ts "a move whose wishlist removal fails is not reported as done" |
| Zero stock: disabled "Out of Stock" button | held | - | Out-of-stock book cannot be added | add-ways.spec.ts "out-of-stock book cannot be added from the ..." |
| Refusal messages stay readable and name the reason | broken: the book page stock message is gone within 2 seconds | BUG-5 | A refused add names the reason and stays readable | quantity-and-messages.spec.ts "book page over-stock refusal names the count and stays readable"; quantity-and-messages.spec.ts "catalog card says why the second add"; quantity-and-messages.spec.ts "a page opened before the last copy went"; quantity-and-messages.spec.ts "a catalog card opened before the last copy went says out of stock" |
| Only the owner sees or changes a cart | held | - | Only the owner changes a cart line | cart.api.spec.ts "only the owner reads, changes or removes a line" |
| Adding does not change the catalog view | broken: category and page 2 are reset | BUG-6 | Adding keeps the shopper's catalog view | add-ways.spec.ts "adding from the catalog keeps the view" |
| A deleted book does not break the cart | held: that it goes without a word is the row below on a removed book | - | A deleted book does not break the cart | cart-page.spec.ts "a book deleted while in the cart" |
| No order above stock; the short book is named | held | - | No order is placed above stock | cart.api.spec.ts "no order is placed above stock" |
| Cart page says which book is short and how many are left | broken: says nothing | BUG-7 | Cart page warns of short and missing stock | cart-page.spec.ts "below the line quantity is said at the book" |
| The shopper can lower a short line or remove it | held: the part "the warning goes" could not be seen: there is no warning | - | Cart page warns of short and missing stock | cart-page.spec.ts "below the line quantity is said at the book" |
| Cart page says a book is out of stock | broken: says nothing | BUG-7 | Cart page warns of short and missing stock | cart-page.spec.ts "below the line quantity is said at the book" |
| Sign-in tells what it lowered or left out | broken: says nothing | BUG-10 | Sign-in merge tells what it lowered or left out | sign-in-and-checkout.spec.ts "sign-in after ..." |
| An add interrupted by a lost connection is completed | broken: never completed; reload and closed page were run for the catalog card only | BUG-12 | An add interrupted by a lost connection is completed | lost-connection.spec.ts "add from the ... is completed: ..."; lost-connection.spec.ts "does not double it" |
| Place Order never charges a total the shopper has not seen | broken: charges at once | BUG-17 | Place Order warns after the total changed | sign-in-and-checkout.spec.ts "Place Order after ..." |
| The shopper is told which deleted book was removed | broken: says nothing | BUG-18 | The shopper is told which deleted book left the cart | cart-page.spec.ts "the shopper is told which deleted book left the cart" |
| A deactivated shopper is signed out or told | broken: goes on as signed in | BUG-19 | A deactivated shopper is signed out or told on adding | add-ways.spec.ts "a shopper deactivated while signed in is signed out or told on adding" |
| Notices do not hide the Cart link and counter on a phone | broken: they cover both | BUG-20 | Notices do not hide the Cart link on a phone | cart-page.spec.ts "notices do not hide the Cart link and its counter" |
