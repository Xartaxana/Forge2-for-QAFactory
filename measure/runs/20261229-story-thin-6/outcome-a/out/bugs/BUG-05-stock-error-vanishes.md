# BUG-05. On the book page the "not enough stock" message disappears after half a second

**Severity:** Medium (the shopper cannot read why nothing was added)

**Steps:** on a book page with 10 in stock and 3 in the cart, set quantity 8, press "Add to Cart".

**Expected:** the message stays as long as other error messages (4 s), as it does on the catalog. **Source:** plain logic; consistency (src/lib/toast.ts: errors 4000 ms).

**Actual:** "Only 10 in stock and 3 already in your cart" is visible at 0.2 s and gone by 1.5 s. Any other open message is dismissed with it.

**Cause (read in code):** BookDetailPage.addToCart: `setTimeout(() => toast.dismiss(), 500)` for INSUFFICIENT_STOCK.

**Evidence:** evidence/detail-overstock-200ms.png, evidence/detail-overstock-1500ms.png, evidence/ui-probe.txt. Test: tests/e2e/cart/add_to_cart.spec.ts "BUG-05".
