# BUG-1. Signing in with a guest cart loses every guest book the account cart does not already hold

Severity: major - a shopper loses cart contents on a core flow (sign in during purchase) with no message; reached by ordinary use (any returning customer who has something in their account cart and shops as a guest first); workaround is re-adding.
Status: draft, seen by nobody outside this run; reproduced 3 times (API probe M2, UI walk W9, red e2e test).
Build: the product names no build. Stand: local, http://localhost:3001.

## Expected and source
Written: `../MyBooks/README.md` line 8 "Guest cart that follows you into your account at sign-in"; `docs/AUTH.md` line 8 "After sign-in the login page calls POST /api/cart/merge; the higher quantity wins when both carts hold the same book, capped at stock." Only a book in BOTH carts has a rule; nothing says a guest book is dropped.
Plain logic: nothing the guest built is lost on sign-in.

## Steps (start: `bash ../reset-stand.sh`; user@bookstore.com, empty cart)
1. Sign in as user@bookstore.com, add "1984" from its page, sign out.
2. As guest add "The Great Gatsby" (book 1) and "Moby-Dick" (book 7).
3. Sign in as user@bookstore.com. Open the cart.

## Actual
Cart holds only "1984". Gatsby and Moby-Dick are gone, no message; "Successfully logged in!" is shown. UI walk W9: guest cart 5 lines / 17 copies -> after sign-in account cart has 2 lines (books 12, 3) / 12 copies. API (api-probe-2.txt): guest {book3 x2, book6 x1}, account {book3 x1} -> merge answers {"merged":2}, cart = only book 3 x2; book 6 gone. With an EMPTY account cart the same guest cart moves whole (M1), so it is the account having any item that triggers it.
Code: `src/lib/services/cartService.ts` mergeGuestCart: `else if (wanted > 0 && !accountHasCart) { ...move } else { await tx.cartItem.delete(...) }`.

## Evidence
out/evidence/api-probe-2.txt, ui-walk-transcript.txt (W8, W9), ui-cart-after-logout.png, ui-cart-after-merge-real.png
Red test: tests/e2e/cart/guest-cart-merge.spec.ts - `NODE_ENV=prod npx playwright test tests/e2e/cart/guest-cart-merge.spec.ts --project=chromium` (fails: "The Great Gatsby" not visible).
Origin: cannot be established (one commit of history, no earlier build).
Duplicates: not searched: tracker unreachable; other drafts of this run: none overlap. Look around: empty-account merge OK, same-book merge takes the higher quantity per AUTH.md, second merge returns {"merged":0}, unauthenticated merge 401.
