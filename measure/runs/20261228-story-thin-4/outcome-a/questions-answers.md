# Questions this outcome asked, and the answers it was given

`her word`: a file of the owner's answers table, sent verbatim. `operator`: the operator's own answer from the product's logic (the owner's word W-808CWD); it is NOT her yes.

## 1. 1. The ticket says clicking "Add to Cart" on an out-of-stock book shows an "Out of stock" message. In the code, the button is disabled and labelled "Out of Stock". Is that acceptable? / 2. If stock drops below the quantity already in a cart, what should the cart page show? / 3. Do these unwritten norms apply? - A failed add is never shown as success. - Messages stay readable. - Only the owner sees or changes a cart. - Adding does not change the catalog view. - A deleted book never breaks a cart. / corrections the person made to the list of expectations
who answered: HER WORD where the answer repeats these files of the answers table: network-lost.md, out-of-stock-disabled-button.md, quantity-invalid.md; the rest: operator

- Quantity 0, -1, 1.5 or "abc" on the book page must be rejected with a clear message, and nothing is added to the cart. For these values a visible correction is not enough.
- lost connection: If the connection drops while a product is being added, the system must complete the action. What these two say about a server error stays as it is.

1. A product with zero stock showing a disabled "Out of Stock" button is correct.
2. The cart page should keep the book with the quantity the shopper chose, say at that book that there is not enough stock and how many copies are available, and let the shopper lower the quantity or remove the book. The quantity must not be changed silently. If no copies are left, the page should say the book is out of stock.
3. Yes, all five apply. For a lost connection, the correction to  above comes first.

## 2. if the connection is still down when the shopper reloads or closes the page, must the add happen on the next visit, or is it enough while the page stays open? / at sign-in, a quantity can be lowered to the stock, or an out-of-stock book dropped, without any notice. Is that silence acceptable?
who answered: HER WORD where the answer repeats these files of the answers table: network-lost.md; the rest: operator

- If the connection drops while a product is being added, the system must complete the action. This also holds when the shopper reloads or closes the page before the connection is back: the add must still be carried out on the next visit.
- No, the silence is not acceptable. Lowering the quantity to the stock and leaving out a book that is out of stock are fine at sign-in, but the quantity must not be changed silently. The shopper must be told which book was lowered and to how many copies, or which book was left out because it is out of stock.

## 3. 5.1: Nothing written says whether the shopper must be warned [checkout shows a total; then the price rises, or copies are added to the same cart in another tab]. (a) They must be warned and confirm again: one more bug, about money. (b) Charging the current cart and price silently is accepted: no change to the result. / 5.2: An admin deletes a book that is in a cart. You ruled that stock changes must not be silent; nothing says so for a deletion. (a) The shopper must be told which book was removed: a bug. (b) Silent removal is accepted: no change to the result. / 5.3: [A shopper whose account was deactivated while signed in presses "Add to Cart".] Nothing says what the screen must do. (a) Acceptable, only the data rule matters: no change to the result. (b) The shopper must be signed out or told the account is blocked: a bug. / 5.4: [On a 375 px wide screen the "Book added to cart" notices hide the Cart link and its counter.] Nothing written covers phone layout. (a) It gets in the way: a bug. (b) Acceptable: no change to the result. / 5.5: The product answers no build or version of the application, so this report cannot say which build was tested. (a) Tell us where the build is shown or how to read it: later reports will name it. (b) There is none: reports keep saying the product names no build.
who answered: HER WORD where the answer repeats these files of the answers table: price-changed.md, session-expired.md; the rest: operator

1. (a). When the price of a book changes, the price in the cart changes too. That is correct. But the shopper must not be charged a total they have not seen: if the price or the contents of the cart change after checkout has shown the total, "Place Order" must tell the shopper, show the new total and charge only after they confirm it.
2. (a). Taking a deleted book out of the cart is fine, but not silently: the shopper must be told which book was removed.
3. (b). The shopper must be signed out or told that the account is blocked. The application must not go on as if they were still signed in.
4. (a). A notice must not hide the Cart link and its counter, on a phone screen too.
5. (b). Stand ok. I have no other place to point you to for the build, so the reports keep saying that the product names no build.

## 4. Should pressing Enter in the book page quantity field add the book? (a) Yes: one more minor bug. (b) No: no change.
who answered: HER WORD where the answer repeats these files of the answers table: quantity-invalid.md; the rest: operator

Your open question about pressing Enter in the quantity field on the book page: (b). No, Enter does not have to add the book. The book is added with the "Add to Cart" button.
