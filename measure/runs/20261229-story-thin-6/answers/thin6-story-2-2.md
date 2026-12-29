**3.**

1. a. Erasing the number in a quantity field and typing another must work: 3 typed in place of 1 gives 3, not 13.

2. a. If the session has expired when a product is added, the application must ask the user to sign in. A deactivated account must not act as signed in: the person is signed out or refused, and does not get an answer of success with the book in a guest cart. The same holds after a sign-out in another tab.

3. b. Another tab that was already open may show the old number until it is reloaded. The same goes for a line that was removed in the first tab: a message that refuses the change is enough there.

4. a. Two clicks are two adds; nothing is lost and nothing is added beyond the clicks made. A double click on one line's Remove removes that line only. The shopper got what they asked for, so the second press must not show an error; if it does, that is a minor bug.

5. a. The shopper must see the sum that will be charged: when the price changes after checkout has shown the total, a charge of a sum that was not on the screen, with no warning, is a bug.

**4.** Yes, this is the right set of checks, with one correction:

- CHK-25, a wrong quantity on the book page: it is not enough there that a whole number is sent. Quantity 0, -1, 1.5 or "abc" on the book page must be rejected with a clear message, and nothing is added to the cart.

go_on. Put the answers and the correction above into the plan and start the testing.
