# BUG-15: Wishlist "Move to cart" says "Moved to cart" even when removing the book from the wishlist failed (failure forced)

Requirement: plain logic - the page must show what is stored; if the wishlist row stays, it must not be shown as removed.
Severity: low - only with a failed delete (no natural trigger found); the book is in the cart anyway and the wishlist keeps a duplicate.
Impact: after a failed delete the shopper sees the row gone, and finds the book back on the wishlist after reload.
Origin: cannot be established. Build: unknown, stand: local.
Cause (read): `WishlistPage.tsx` line 58 `await fetch('/api/wishlist/${bookId}', { method: 'DELETE' })` - status ignored before the row is removed.
Start: user with a book on the wishlist. Steps (failure forced with a 500 on DELETE /api/wishlist/{id}, a program): 1. press Move to cart. 2. reload. Expected: an error, the row stays. Actual: "Moved to cart", row removed on screen, book back after reload.
Evidence: out/evidence/checks/d13.out, d13.mjs (case W3). Reproduced 1 of 1 by checker 1. No red test: needs a forced answer.
Links: none. Duplicates: none.
