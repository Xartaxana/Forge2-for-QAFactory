# BUG-01: Sign-in deletes guest cart items when the account cart already has something

Severity: critical: items a shopper chose are permanently deleted with a success message; an everyday path (returning customer shops before signing in)
Expected, source: written requirement: README "Guest cart that follows you into your account at sign-in"; docs/AUTH.md "the higher quantity wins when both carts hold the same book" (says nothing about dropping other books).
Impact: the returning customer loses every guest-cart book that the account cart did not already hold; lost sales.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local, seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no second person or stand).
Origin: not established (one commit of history, no earlier build).

Start: user@bookstore.com has The Great Gatsby x1 in the account cart; you are signed out.

Steps:
1. Open the book "1984" (/books/3), set Quantity 2, press Add to Cart.
2. Press Login, sign in as that user.
3. Open Cart.

Expected: Gatsby x1 and 1984 x2.
Fact: "Successfully logged in!"; the cart holds only Gatsby x1; 1984 is gone (the guest rows are deleted, not kept).
Breaks at: step 2; with an empty account cart the guest item is carried over.
Evidence: out/evidence/ui-walk-2.txt (## merge), merge-guest-cart-before.png, merge-account-cart-after.png, api-merge-stock.txt (with control)
Red test: tests/api/cart/cart.spec.ts "guest items survive sign-in to an account that already has a cart"
Links and look around: Same path when a guest is sent to sign in from Proceed to Checkout. Duplicates: none in this run.
Code place: ../MyBooks/src/lib/services/cartService.ts, mergeGuestCart: `else if (wanted > 0 && !accountHasCart)` ... `else { await tx.cartItem.delete(...) }`
