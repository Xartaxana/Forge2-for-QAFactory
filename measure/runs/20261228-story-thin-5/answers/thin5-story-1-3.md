5. 1b 2b 3b.

1b. A cart line holds at most 999. A quantity outside the allowed range is refused with a clear message and the line does not change.

2b. No order is made when there is not enough stock: that is correct. The person must see clearly which book is short and how many are left. A warning already in the cart would be better, but its absence is not a bug by itself when checkout shows the reason clearly.

3b. A deleted book may leave the cart, but the shopper must be told which one.

6. Yes, this is the right set of checks, with one correction to CHK-31. If the connection drops while a product is being added, the system must complete the action. So where CHK-31 aborts the connection during the add, an error message with the cart left unchanged is not the expected result. The rest of CHK-31 stays as it is.

With that corrected: Yes, go on.
