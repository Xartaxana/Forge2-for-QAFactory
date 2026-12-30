# Questions to the product owner

## Open

1. Derived norms of the cart. Was: nobody wrote them down. Is: assumed, and nothing in the tests broke them. Norms: a failed add is never shown as success; the badge, the cart page and the stored cart agree; one person never sees or changes another person's cart; one line per book in a cart. (a) Confirmed: nothing changes, the requirement becomes proven. (b) A norm is different: say which; it is re-checked and may become a bug. Waits for: the product owner.

## Answered

2. Out-of-stock book: a disabled "Out of Stock" button is correct.
3. Guest cart at sign-in: same book keeps the higher quantity, different books both stay, a vanishing guest book is a bug (BUG-1).
4. Price change of a book already in a cart: the cart price changes too, correct.
5. Admin may fill a cart and check out like an ordinary user.
