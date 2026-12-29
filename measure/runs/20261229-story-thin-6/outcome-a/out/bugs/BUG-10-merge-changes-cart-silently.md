# BUG-10. Sign-in reduces or removes guest items without telling the shopper

**Severity:** Low

**Steps:** as a guest add 5 copies of book A and 1 of book B; set stock of A to 2 and of B to 0 (admin); sign in to an account with an empty cart.

**Expected:** A reduced to 2, B not in the cart, and the shopper is told the cart was changed. **Source:** product owner, answer 4.

**Actual:** the cart is changed as above; the only message is "Successfully logged in!".

**Evidence:** evidence/merge-silent-change.png, po-answers-probe.txt, merge-limits.txt. Test: tests/e2e/cart/add_to_cart.spec.ts "BUG-10" (the notice wording is not specified, so the test accepts any notice of a change).
