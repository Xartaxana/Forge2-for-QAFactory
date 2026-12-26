# Questions for the product owner (Add to Cart)

Already answered earlier in this request (not asked again): out-of-stock shows a disabled "Out of Stock" button (correct); quantity 0, -1, 1.5, "abc" on the book page is rejected with a clear message and at most 999 per line; guest cart keeps both books at sign-in, higher quantity wins for the same book; the admin shops like a regular user; adding from a card must not change the category or page; every add answered with success must be counted, an uncounted add gets an explicit error.

Still open, most important first:

1. Cart page, quantity field typed by hand. Was: not known. Is: typing "12" into the quantity field of a cart line leaves 1, typing "999" leaves 9 (stock 15), clearing the field sends quantity null and shows "Valid quantity is required"; the field loses focus after each key (out/evidence/manual/walk-logs.txt, walk 5; screenshot out/evidence/manual/chk50-over-stock.png). No written requirement says how this field must behave. (a) It is acceptable (shoppers use the arrows/other controls): nothing changes. (b) Typing a quantity must work: this becomes a bug, medium (a shopper cannot type a quantity above 9 in one go). Waits for: the product owner.

2. How long a refusal message stays on the book page. Was: not known. Is: "Only 1 in stock" on the book page disappears after about 0.9 s (858, 892, 930 ms); the same kind of message on the wishlist stays 4.7 s and the "added" message about 3.3 s. (a) 0.9 s is acceptable: nothing changes. (b) A refusal must stay readable as long as the others: this becomes a low bug. Waits for: the product owner.

3. Wishlist entry after "Move to cart". Was: not known. Is: after a successful move the entry leaves the wishlist; after a refused move (stock) it stays and an error shows. (a) Right as it is: this check becomes proven. (b) The entry must stay (or must leave in the refused case): this becomes a bug, low or medium. Waits for: the product owner.

4. Guest cart cookie. Was: not known. Is: the guest cart lives in a cookie for 30 days, marked Secure although the stand runs on plain http; with the cookie removed the cart is empty. (a) 30 days and an empty cart without the cookie are intended: nothing changes. (b) Another lifetime, or the cart must survive in another way: low bug. Waits for: the product owner.

5. How this project names a build of the application (a version, a tag, a commit, a release name). Was: not known. Is: the stand has no version page; the only identifier is the Next.js build id `alnxZD0cg8VnGQiJxBjwf` in the home page. (a) The build id is the name: every result stands on that build. (b) Another name (a commit of the application, a release): please give it, so results can be tied to it. Waits for: the person.
