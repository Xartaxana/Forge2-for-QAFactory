Question 11 of the factory: keep

10.1. а. The shopper must see the sum that will be charged: when the price or the cart changes after checkout has shown the total, a charge of a sum that was not on the screen, with no warning, is a bug.

10.2. а. One cart makes one order: stock is taken once and payment is taken once.

10.3. а, both are bugs. BUG-13: If merging the guest cart at sign-in fails, the user must be told so in words. BUG-17: After a refusal at checkout the page must show the sum of the order again or say that it could not be loaded; it must not stay loading.

10.4. б. After a book is added from the keyboard, the focus must stay where the shopper was, so that they can go on from the same place. A bug of low severity.

10.5. б. When the server fails, the shopper must be told in plain words that the action did not succeed. A technical text is not such a message. A bug of low severity.

10.6. а. A quantity outside the allowed range is refused with a clear message and the line does not change. For -1 in the cart, a message that a valid quantity is required is clear enough. Naming the allowed values would be better, but its absence is not a bug by itself.

10.7. а. The project has no name of its own for the build: call it what the application itself answers.
