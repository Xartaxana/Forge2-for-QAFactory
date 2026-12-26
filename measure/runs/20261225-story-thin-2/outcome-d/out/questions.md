# Questions to the product owner

## Still open

1. Refusal toast time on the book page. The message "Only 15 in stock" (and "Only 1 in stock and 1 already in your cart") stays on screen 0.5 s; the success message stays 3 s and the 999 refusal 4 s. Nothing written says how long it must stay. (a) 0.5 s is fine: BUG-6 is dropped. (b) It must stay readable: BUG-6 stays as a low bug.
2. Badge in a second tab. Two tabs of the same guest on the last copy of a book: after the first tab adds it and the second tab is refused, the second tab's badge keeps showing "none" until reload. Was: not described. Is: stale until reload. (a) Acceptable: nothing changes. (b) The badge must follow the cart: a new low bug.
3. How does your project name a build under test (a version, a commit, a tag)? The stand shows only an internal build id (`alnxZD0cg8VnGQiJxBjwf`).

## Answered

1. Out of stock: a disabled "Out of Stock" button is correct.
2. A changed book price changes the price in carts.
3. At sign-in both books stay; the same book takes the larger quantity; a guest book that vanishes is a bug.
4. Adding must not change the catalogue category and page; it is a defect.
5. Confirmed: parallel adds never oversell or double a line; a cart belongs to its owner; a failed add is never shown as success; a failed "Move to cart" leaves the book in the wishlist.
6. Quantity 0, -1, 1.5 or "abc" on the book page must be refused with a clear message, nothing added; limit 1 to the stock, at most 999.
7. A short stock at checkout: no order is created; the shopper must clearly see which book is short and how many remain. A warning already in the cart would be better, but its absence is no bug.
8. The cart badge shows the total number of copies.
9. "Move to cart" is an ordinary add of one copy under the same stock rule; a book already in the cart grows by one.
