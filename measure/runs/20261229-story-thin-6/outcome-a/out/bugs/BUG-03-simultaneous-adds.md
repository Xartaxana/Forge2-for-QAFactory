# BUG-03. Simultaneous adds of one book are lost or fail with "Already exists"

**Severity:** Medium

**Steps**
- A: on the catalog double-click "Add to Cart" on a book not yet in the cart.
- B: send several POST /api/cart for one book at the same time (same session).

**Expected:** every add answered with success is in the cart; a second click does not produce a technical error. **Source:** product owner, answer 3: two clicks or two quick adds are two additions, none lost or doubled. Also openapi: "Quantity is added to what is already in the cart".

**Actual**
- Real double click on a card, 1 copy already in the cart: the result is 2, expected 3 (6 of 6). Two success toasts are shown.
- Wishlist: double-clicking "Move to cart" shows "Moved to cart" and the error "Already exists".
- A: two toasts, "Book added to cart" and the error "Already exists"; cart quantity 1.
- B: three parallel adds all return 201, yet the quantity rises by less than 3 (in three runs: by 3, by 1, by 2). Two parallel first adds often give one 201 and one 409 CONFLICT.

No oversell was seen: "have 1, two parallel +2, stock 3" ended at 3, but both requests returned 201 although 5 copies were asked for.

**Cause (read in code):** CartService.addToCart reads the quantity, then writes `inCart + quantity` without a transaction or atomic increment. The catalog button also has no pending state (the book page button has).

**Evidence:** evidence/po-answers-probe.txt, evidence/api-probe.txt section B, evidence/dblclick-new.png, evidence/ui-probe.txt. Test: tests/e2e/cart/add_to_cart.spec.ts "BUG-03".
