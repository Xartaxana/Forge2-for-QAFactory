# BUG-09. Checkout does not show clearly which book is short, or how many are left

**Severity:** Medium

**Steps:** signed in, put 5 copies of "The Great Gatsby" and 3 of "To Kill a Mockingbird" in the cart; set their stock to 2 and 0 (admin); press "Proceed to Checkout".

**Expected:** the shopper clearly sees which book is short and how many are left. **Source:** product owner, answer 1.

**Actual:** a toast "Insufficient stock for book: The Great Gatsby": no remaining count, only the first short book. After a few seconds it is gone, the page shows no reason, "Order Summary" stays as grey placeholders and "Place Order" is still active. Pressing it repeats the same toast. No order is created (correct).

**Evidence:** evidence/checkout-short-arrival.png, checkout-short-after6s.png, checkout-short-submit.png, po-answers-probe.txt. Test: tests/e2e/cart/add_to_cart.spec.ts "BUG-09".
