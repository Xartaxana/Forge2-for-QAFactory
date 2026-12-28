Yes, this is the right set of checks.

Your open questions:

- FND-12: A product with zero stock showing a disabled "Out of Stock" button is correct.
- FND-13: No, the silence is not acceptable. Lowering the quantity to the stock and leaving out a book that is out of stock are fine at sign-in, but the quantity must not be changed silently. The shopper must be told which book was lowered and to how many copies, or which book was left out because it is out of stock.
- FND-14, stock: The cart page should keep the book with the quantity the shopper chose, say at that book that there is not enough stock and how many copies are available, and let the shopper lower the quantity or remove the book. The quantity must not be changed silently. If no copies are left, the page should say the book is out of stock.
- FND-14, price: When the price of a book changes, the price in the cart changes too. That is correct. The cart page does not have to warn about it separately, as long as it shows the new price and the new total.
- FND-16: If the connection drops while a product is being added, the system must complete the action. This also holds when the shopper reloads or closes the page before the connection is back: the add must still be carried out on the next visit.
- FND-30: Yes, only the ordered books leave the cart. A book that was not part of the order must stay in it.

Take these answers into the checks. Nothing else needs to change: go on and start testing by this plan.
