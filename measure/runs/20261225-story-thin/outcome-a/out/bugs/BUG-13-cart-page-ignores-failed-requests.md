# BUG-13: The cart page shows "Your cart is empty" or "Something went wrong" when its data requests fail (failure forced)

Requirement: plain logic - a failed read must not be shown as an empty cart; the person must not be told their cart is empty when it holds items.
Severity: low - it happens only when a request fails (an outage), which is rare, and the cart is intact after reload.
Impact: during a server error a shopper with items sees "Your cart is empty" and may re-add or leave.
Origin: cannot be established. Build: unknown, stand: local.
Cause (read): `CartPage.tsx` line 30 `const response = await fetch('/api/cart')` - the status is not checked before the list is used.

Start: user with 1 book in the cart. Steps (a failure I cause, only a program can: Playwright route): 1. make GET /api/cart answer 500. 2. open /cart. Actual: "Your cart is empty". With GET /api/books/2 answering 500: the whole page is replaced by "Something went wrong". Expected: an error message in words, not an empty cart.
Evidence: out/evidence/checks/d1.out, d1-cart-get500.png, d1-cart-book500.png, d1.mjs. Reproduced by checker 1 (2 forced failures). No red test: needs forced answers.
Links: BUG-2 (same kind: unchecked response, other page). Duplicates: none.
