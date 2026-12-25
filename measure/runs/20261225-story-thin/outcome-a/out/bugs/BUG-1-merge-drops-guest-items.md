# BUG-1: Signing in drops every guest cart item whose book is not already in the account cart

Requirement: openapi.json `/api/cart/merge`: "Move the guest cart into the signed-in user cart. The higher quantity wins, capped at stock."; docs/AUTH.md (guest cart is carried over at sign-in). Plain logic: nothing the guest chose may vanish at sign-in. Product owner Q5 confirmed the documented rule ("the larger quantity stays").
Severity: major - a returning shopper who has a saved account cart and browsed as a guest loses every guest-chosen book that is not already in the account cart, with no word; this is an everyday path (reached 3 of 3 by hand/API), and the only workaround is to re-add the books.
Impact: the shopper loses the books chosen before sign-in and finds a smaller cart; may buy without them.
Origin: cannot be established (one commit in history, no earlier build to compare).
Build: unknown (the stand runs the merged code; no version string is readable), stand: local http://localhost:3001.
Cause (read, not the oracle): `MyBooks/src/lib/services/cartService.ts` mergeGuestCart: `} else if (wanted > 0 && !accountHasCart) { ...move... } else { await tx.cartItem.delete(...) }` - when the account already holds any cart row, a guest item for another book falls into the final `else` and is deleted.

Start: `bash ../reset-stand.sh`; account user@bookstore.com cart holds book 2 x1 (set up through the API as that account).
Steps:
1. As a guest open /books/1, press Add to Cart; open /books/3, press Add to Cart. Badge shows 2.
2. Open /login, sign in as the regular user.
3. Open /cart.
Expected: the cart holds the account's book 2 plus guest books 1 and 3 (badge 3).
Actual: only the account's book 2 x1; badge 1; "Successfully logged in!" and nothing about the lost items.
Evidence: out/evidence/ui-merge-before-login.png, ui-merge-after-login.png; API: out/evidence/probes/p3_merge.py, p3.out (S2: guest [(1,2)] + account [(2,1)] -> [(2,1)]; S5: guest [(1,2),(2,3)] + account [(1,1)] -> [(1,2)]). Control S1 (empty account) keeps both guest items. Checker 1 repeated it: 7 of 9 decision-table columns correct, the 2 with an account cart and a new guest book lose the item (.work/free/r-xxxxxxxx/checks/1.md).
Reproduced: 3 of 3 by me, and again by checker 1.
Manifestations: guest book not in a non-empty account cart (S2); guest has 2 books, account holds one of them (S5: the other is lost).
Red test: tests/api/cart/cart.spec.ts "guest items are kept when the account cart already holds another book" and tests/e2e/cart/add-to-cart.spec.ts "guest cart is kept when signing in to an account that already has another book" - `npx playwright test tests/api/cart tests/e2e/cart -g "kept" --project chromium`.
Links: none. Duplicates: this request's bugs, none. Look around: the higher-quantity rule (Q5) and the empty-account move work (S1, S3, S4).
