# BUG-06. Cart quantity field saves on every keystroke, so a number cannot be typed or erased normally

**Severity:** Medium (the wrong quantity is saved without the shopper noticing)

**Steps**
1. Cart with 1 copy of a book with 22 in stock.
2. Select the quantity, type "20" at normal speed.
3. Separately: select the quantity and press Backspace.

**Expected:** quantity 20; an emptied field waits for input. **Source:** plain logic.

**Actual**
- After "2" the page reloads into a loading skeleton, the field loses focus and "0" is lost: quantity 2 is saved.
- Backspace shows the error "Valid quantity is required" and the old value returns.

**Cause (read in code):** CartPage sends PUT from onChange, then loadCart() sets loading=true, which replaces the whole page.

**Evidence:** evidence/cart-type-20.png, evidence/cart-cleared-field.png, evidence/ui-probe.txt, evidence/ui-probe2.txt. Test: tests/e2e/cart/add_to_cart.spec.ts "BUG-06".
