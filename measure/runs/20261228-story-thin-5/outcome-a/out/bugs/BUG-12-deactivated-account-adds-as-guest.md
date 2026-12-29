# BUG-12. A deactivated account still looks signed in and is told its add succeeded

**Severity:** Medium

**Steps:** sign in and add a book; an admin deactivates the account; without reloading the session, press "Add to Cart" on the catalog or a book page.

**Expected:** the user is signed out or refused. **Source:** product owner, answer 6; docs/AUTH.md: the session "stops working on the next request".

**Actual:** "Book added to cart"; the navigation still shows Profile, Wishlist and Logout. POST /api/cart returns 201 and the book goes into a guest cart, so the account's earlier items are no longer shown. The wishlist API answers 401 for the same session.

**Cause (read in code):** getCartOwner falls back to a guest cart when getOptionalUser returns null for a deactivated user.

**Evidence:** evidence/deactivated-add.png, po-answers-probe.txt. Test: tests/e2e/cart/add_to_cart.spec.ts "BUG-12".
