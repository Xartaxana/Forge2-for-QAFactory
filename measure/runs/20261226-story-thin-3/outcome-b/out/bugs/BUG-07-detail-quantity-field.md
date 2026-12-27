# BUG-07. Book page quantity cannot be erased; invalid input is silently turned into 1

**Severity:** Low

**Steps**
1. Book page, quantity shows 1. Press Backspace, type "5".
2. Separately: enter "0", "-2" or "1.5" and press "Add to Cart".

**Expected:** 1. the field shows 5. 2. invalid input is refused or visibly corrected before adding. **Source:** plain logic.

**Actual:** 1. Backspace puts "1" straight back, so typing "5" gives 15. 2. The field changes to 1 and 1 copy is added with "Book added to cart".

**Cause (read in code):** BookDetailPage onChange: `Math.max(1, parseInt(value) || 1)`.

**Evidence:** evidence/ui-probe.txt ("detail page"). Test: tests/e2e/cart/add_to_cart.spec.ts "BUG-07".
