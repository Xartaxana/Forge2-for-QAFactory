# BUG-02. Guest who signs in from "Proceed to Checkout" stays on the login page

**Severity:** Critical (breaks the purchase path of every guest who starts checkout from the cart)

**Steps**
1. As a guest add a book, open Cart, press "Proceed to Checkout".
2. On the login page enter valid credentials, press "Sign In".

**Expected:** the checkout page opens.
**Source:** written - TEST_IDS_REFERENCE.md: guests are sent to /login?callbackUrl=/checkout; docs/AUTH.md: "guests are redirected to sign in and return to checkout".

**Actual:** the navigation bar shows the user signed in, but the URL stays /login?callbackUrl=%2Fcheckout with the sign-in form. Going to Cart and pressing "Proceed to Checkout" again returns to the login page. Reproduced 3 of 3 times. Loading /checkout by address (full page load) works.

**Control:** opening /login?callbackUrl=/checkout directly and signing in does reach checkout. So it happens only after the app itself has tried to navigate to /checkout as a guest.
**Likely cause (inference, not proven):** the client router reuses the guest redirect it cached for /checkout.

**Evidence:** evidence/checkout-after-login.png, evidence/checkout-redirect.txt. Test: tests/e2e/cart/add_to_cart.spec.ts "BUG-02".
