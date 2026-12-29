# BUG-08. When the cart cannot be loaded, the page says "Your cart is empty"

**Severity:** Low

**Steps:** with a book in the cart, make GET /api/cart answer 500 (simulated by request interception), open /cart.

**Expected:** an error state; the shopper is not told the cart is empty. **Source:** plain logic.

**Actual:** toast "Failed to load cart" for a few seconds, and the permanent page text "Your cart is empty. 0 items" with "Browse Books".

**Evidence:** evidence/cart-load-500.png, evidence/ui-probe.txt. Test: tests/e2e/cart/add_to_cart.spec.ts "BUG-08".
