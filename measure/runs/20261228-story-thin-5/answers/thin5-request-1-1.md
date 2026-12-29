Here are the answers to all 11 questions. Please work them into the report.

1. б, in both cases. If the session has expired when a product is added, the application must ask the user to sign in. A deactivated account must not act as signed in: the person is signed out or refused, and does not get an answer of success with the book in a guest cart.

2. Neither as a whole. No order is made when there is not enough stock: that is correct. The person must see clearly which book is short and how many are left. A warning already in the cart would be better, but its absence is not a bug by itself when checkout shows the reason clearly. An active Place Order button is not a bug by itself either, as long as no order is made. After a refusal at checkout the page must show the sum of the order again or say that it could not be loaded. Where checkout does not do this, it is б.

3. Three different cases.
- A deleted book: б. A deleted book may leave the cart, but the shopper must be told which one. A bug of low severity.
- A new price: а. When the price of a book changes, the price in the cart changes too. That is correct.
- Sign-in: б. At sign-in a quantity above the stock is lowered to the stock and a book out of stock does not stay: that is correct. But the shopper must learn that the cart was changed: a silent change is a bug of low severity.

4. а. A product with zero stock showing a disabled "Out of Stock" button is correct.

5. а. Two clicks are two adds; nothing is lost and nothing is added beyond the clicks made.

6. а. Another tab that was already open may show the old number until it is reloaded. When the shopper changes the quantity there, the last quantity they chose is the one that stays, and the page must show the quantity that was saved.

7. б. What the page says and what is charged must agree. The page says "Free over $50.00", so at exactly $50.00 shipping is not free yet. A bug of low severity.

8. а, per cart line. A cart line holds at most 999. A quantity outside the allowed range is refused with a clear message and the line does not change. This holds for repeated adds too, so for BUG-21 the expected behaviour is that a line never gets above 999.

9. б. The value of an HttpOnly cookie is kept from scripts on purpose, so the cart responses must not carry it.

10. Yes. After a book is added from the keyboard, the focus must stay where the shopper was, so that they can go on from the same place.

11. The project has no name of its own for the build: call it what the application itself answers.
