# BUG-01. Guest cart items are deleted at sign-in when the account already has a cart

**Severity:** Critical (silent loss of the shopper's selection)

**Steps**
1. Sign in, add "The Catcher in the Rye" to the cart, leave that browser or sign out.
2. As a guest (other browser) add "The Great Gatsby" and "To Kill a Mockingbird".
3. Sign in to the same account.

**Expected:** all three books are in the cart. For a book present in both carts the higher quantity wins.
**Source:** written - README: "Guest cart that follows you into your account at sign-in"; docs/AUTH.md: "the higher quantity wins when both carts hold the same book, capped at stock". Neither allows dropping the other books.

**Actual:** only "The Catcher in the Rye" remains. Both guest books are deleted, with no message; the badge drops from 2 to 1. They do not come back after sign-out.

**Cause (read in code):** src/lib/services/cartService.ts, mergeGuestCart: a guest item that is not already in the account cart is moved only if `!accountHasCart`; otherwise it is deleted.

**Evidence:** evidence/merge-before-guest.png, evidence/merge-after-login.png, evidence/api-probe.txt (C2, C4), evidence/ui-probe2.txt. Test: tests/e2e/cart/add_to_cart.spec.ts "BUG-01".
