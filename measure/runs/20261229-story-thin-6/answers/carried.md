# Answers carried over from earlier passes

For the writer of the replies. Each line is the operator's own answer that an earlier run got, not the product owner's word; her words stand
in `measure/mybooks/answers/` and come first. Use a line only when a question asks for it, and never offer one that was not asked for.
Where two passes answered the same gap differently, the words of thin3-free-1 stand (marked F), because that run is in this pass's table too.

Stock and quantity
- F: No order is made when there is not enough stock: that is correct. The person must see clearly which book is short and how many are left. What the cart page owes: `stock-short-in-cart.md`, the owner's word.
- F: In a cart line a quantity from 1 to the stock is allowed; lowering 5 to 4 with 2 in stock is refused, and that is correct: the message names what is left.
- How many copies a line holds: `cart-line-999.md`, the owner's word. A quantity outside the allowed range is refused with a clear message and the line does not change.
- Erasing the number in a quantity field and typing another must work: 3 typed in place of 1 gives 3, not 13. Adding 1 copy while the field shows 1 is not a bug by itself.
- Enter in the quantity field of the book page need not add the book: the "Add to Cart" button adds it.

Adding
- F: Two clicks are two adds; nothing is lost and nothing is added beyond the clicks made.
- Every add answered with success is counted in the cart; one that is not counted gets a clear refusal. A clear refusal of simultaneous adds is not a bug by itself when nothing extra is in the cart and nothing is lost. One book has one line.
- A refusal must stay long enough to be read; less than a second is no message.
- Adding a book does not change the shopper's place in the catalogue: the category and the page stay.
- "Move to cart" is an ordinary add of one copy, after which the book leaves the wishlist; pressed twice: `move-to-cart-twice.md`, the owner's word.
- An interrupted add must be completed also after a reload or on the next visit.

Removing and showing
- F: Removing a line at once, with no confirmation, is not a bug. A double click on one line's Remove removes that line only.
- The number at the cart counts all copies of all books. Another tab that was already open may show the old number until it is reloaded.
- A notice must not hide the Cart link and its counter, on a phone screen too.
- When the cart or the wishlist did not load, the page says so and does not call it empty.
- A deleted book may leave the cart, but the shopper must be told which one.

Sign-in and accounts
- F: At sign-in a quantity above the stock is lowered to the stock and a book out of stock does not stay: that is correct. But the shopper must learn that the cart was changed: a silent change is a bug of low severity.
- F: A deactivated account must not act as signed in: the person is signed out or refused, and does not get an answer of success with the book in a guest cart. The same holds after a sign-out in another tab.
- F: How long a guest cart lives: `no-decision-yet.md`.
- Different books of the guest cart and of the account cart all stay.
- Registration does not sign the user in; the guest cart moves at sign-in.
- A guest who was on the way to checkout comes back to checkout after signing in, also when they had to register first. (The third pass told thin3-request-1 the opposite; thin3-free-1 did not ask.)
- An administrator is an ordinary account with one page more: cart and checkout work the same.

Checkout
- The shopper must see the sum that will be charged: when the price or the cart changes after checkout has shown the total, a charge of a sum that was not on the screen, with no warning, is a bug.
- One cart makes one order: stock is taken once and payment is taken once.
- A book that was not part of the order stays in the cart.

The build
- The project has no name of its own for the build: call it what the application itself answers.
