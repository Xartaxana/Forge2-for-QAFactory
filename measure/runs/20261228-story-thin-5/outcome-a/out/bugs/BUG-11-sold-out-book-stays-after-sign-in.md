# BUG-11. A sold-out book stays in the cart after sign-in when the account cart already had it

**Severity:** Medium

**Steps:** account cart holds 2 copies of a book; as a guest add 1 copy of the same book; set its stock to 0 (admin); sign in.

**Expected:** the book is not in the cart. **Source:** product owner, answer 4.

**Actual:** the cart still holds 2 copies (badge 2). The same happens when only the account cart has the book and the guest brings another one; in that case the guest's book is also lost (BUG-01). Whether the answer is meant to cover lines the guest did not bring is question 8.

**Cause (read in code):** mergeGuestCart: when the merged quantity is 0 and the account already has the line, the line is left as it was.

**Evidence:** evidence/merge-soldout-both.png, merge-soldout-account-only.png, po-answers-probe.txt. Test: tests/e2e/cart/add_to_cart.spec.ts "BUG-11".
