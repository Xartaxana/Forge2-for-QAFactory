# BUG-3: Quantity fields cannot be cleared and typed over: the cart page field turns 10 into 1, the book page field turns "3" into "13"

Requirement: product owner, Q2 (a): "A quantity field must let the person clear it and type another number: typing 3 in place of 1 must give 3, not 13."
Severity: medium - the person ends with a quantity other than the one typed (visible in the total, so it is noticed), no money is taken wrongly; workaround: select the digit and overtype it (works up to 9), or set the quantity on the book page. Every keyboard edit meets it; two-digit quantities and clearing are the cases that fail.
Impact: a shopper wanting 10 copies gets 1 (cart page) or 13/1 (book page) and must retry.
Origin: cannot be established (no earlier build).
Build: unknown, stand: local.
Two manifestations in two code places, one expectation - a fix of one does not close the other:
 A. Cart page (`CartPage.tsx`): `onChange` saves each keystroke, then `loadCart()` sets loading and unmounts the input, so focus drops to BODY; erasing sends NaN -> error toast "Valid quantity is required" and the field jumps back.
 B. Book page (`BookDetailPage.tsx` line 166): `setQuantity(Math.max(1, parseInt(e.target.value) || 1))` puts "1" back the moment the field is emptied, so typing 3 gives 13.

Start: reset stand; as a guest.
Steps A: 1. open /books/1, set quantity 3, Add to Cart. 2. open /cart, click the quantity field, select all, type "1", wait, then type "0".
 Expected: 10, total $129.90, focus stays in the field. Actual: 1, total $12.99, badge 1, API says 1; focus on BODY. Erase with Backspace: toast "Valid quantity is required", field returns to 5. Control: select all and type one digit "5" works.
 Keyboard: ArrowUp changes the value once, then focus drops to BODY (checker 2: "BODY | bookstore Home Cart 3 Login"), so a keyboard user loses their place (same cause).
Steps B: 1. open /books/1. 2. click the Quantity field, press Backspace, type 3. Expected: 3. Actual: 13 (the 1 is put back at once).
Evidence: A: out/evidence/ui-cart-type10.png, ui-cart-erase.png, out/evidence/checks/m3-cart-arrowup.png; B: red test (below); B by code reading, Q2 asked the owner. Reproduced: A 2 of 2 by me, repeated by checker 2 (3 runs); B red in run5.
Red tests: A: tests/e2e/cart/add-to-cart.spec.ts "a two-digit quantity can be typed into the cart page field key by key"; B: same file "detail page quantity can be cleared and replaced" - `npx playwright test tests/e2e/cart -g "quantity" --project chromium`.
Links: none. Duplicates: this request's bugs, none. Look around: the detail page rejects keyed values 12, 0, -3, 2.5, 1e1 correctly (checker 1).
