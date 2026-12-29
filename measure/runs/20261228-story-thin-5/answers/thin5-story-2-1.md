Question 1: option 1. A product with zero stock showing a disabled "Out of Stock" button is correct.

Question 2: option 2. No order is made when there is not enough stock: that is correct. The person must see clearly which book is short and how many are left. A warning already in the cart would be better, but its absence is not a bug by itself when checkout shows the reason clearly.

Question 3: option 2, yes to the whole list except item 1, and there only for a lost connection. If the connection drops while a product is being added, the system must complete the action. So for "no network" an error message with the cart left unchanged is not the expected result. The rest of item 1 stays as it is.

Question 4: Yes, this is what the story is about, with two corrections.
- REQ-21 and ASM-1: the same correction for a lost connection as in question 3.
- REQ-59 and ASM-10: Quantity 0, -1, 1.5 or "abc" on the book page must be rejected with a clear message, and nothing is added to the cart. For these entries a visible correction to another quantity is not enough.

With that corrected: Yes, go on.
