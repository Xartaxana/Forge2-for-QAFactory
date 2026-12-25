# BUG-1: Guest cart items are silently deleted at login when the account already has any cart items

**Severity:** high (data loss in the purchase funnel)

## Steps
1. Reset stand. Log in as user@bookstore.com, add "To Kill a Mockingbird" (id 2) to the cart, log out (or use API as in evidence).
2. As a guest (no login) add 1984 (id 3), A Wizard of Earthsea (id 17) and The Waste Land (id 38) to the cart.
3. Log in as user@bookstore.com (login calls POST /api/cart/merge).
4. Open /cart.

## Expected
Cart contains the account item AND the three guest items (merge of both carts).
Source: written — OpenAPI spec for /api/cart/merge: "Move the guest cart into the signed-in user cart"; code comment of mergeGuestCart "Moves a guest cart into the user's cart"; story note "guest carts persist". Plain logic: items the shopper put in the cart must not vanish.

## Actual
Only the account's existing item remains; the guest titles are gone and `merge` returns `{"merged":N}` as if it succeeded. If the account cart is empty the merge works, so the loss depends on the account cart not being empty.
Root cause (code): `cartService.mergeGuestCart` moves a guest item only when `!accountHasCart`, otherwise deletes it (`else { delete }`) for every book not already in the account cart.

## Evidence
out/evidence/api-merge-bug.txt, out/evidence/ui-merge-after-login.png, automated test `tests/api/cart/cart.spec.ts` ("guest items are NOT lost…") — fails.
