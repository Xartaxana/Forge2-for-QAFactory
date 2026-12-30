**4.**

1. There is no decision on this yet. Record it as an open question for the product owner, with what you saw, and go on.

2. б. If the connection drops while a product is being added, the system must complete the action. An interrupted add must be completed also after a reload or on the next visit.

3. а. A line of the cart holds at most 999 copies of one book, also when they are added in parts. It is not a realistic case and does not matter much.

4. б. If the session has expired when a product is added, the application must ask the user to sign in. The same holds after a sign-out in another tab: the person does not get an answer of success with the book in a guest cart.

5. б. At sign-in a quantity above the stock is lowered to the stock and a book out of stock does not stay: that is correct. But the shopper must learn that the cart was changed: a silent change is a bug of low severity.

6. а. The shopper must see the sum that will be charged: when the price changes after checkout has shown the total, a charge of a sum that was not on the screen, with no warning, is a bug.

**5.** go_on. Yes, this is the right set of checks. Put the answers above into the plan and start the testing.
