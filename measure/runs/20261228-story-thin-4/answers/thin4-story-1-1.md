Yes, this is what the story is about, with two corrections to the list:

- REQ-4: Quantity 0, -1, 1.5 or "abc" on the book page must be rejected with a clear message, and nothing is added to the cart. For these values a visible correction is not enough.
- REQ-20 and REQ-7, lost connection: If the connection drops while a product is being added, the system must complete the action. What these two say about a server error stays as it is.

Your three questions:

1. A product with zero stock showing a disabled "Out of Stock" button is correct.
2. The cart page should keep the book with the quantity the shopper chose, say at that book that there is not enough stock and how many copies are available, and let the shopper lower the quantity or remove the book. The quantity must not be changed silently. If no copies are left, the page should say the book is out of stock.
3. Yes, all five apply. For a lost connection, the correction to REQ-20 and REQ-7 above comes first.

Correct the list and go on to the check plan.
