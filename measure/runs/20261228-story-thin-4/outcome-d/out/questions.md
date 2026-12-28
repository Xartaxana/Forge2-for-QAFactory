# Questions to the product owner: Add to Cart

## Open (1)

| Question | What it decides |
|---|---|
| When loading one book's details fails on the cart page, the whole page is replaced by "Something went wrong" with a "Try again" button (evidence/second-tester/cart-book-500.png). Is that acceptable? (a) Yes. (b) No, the other lines must stay. | (a) no bug; (b) one more minor bug. The verdict does not change. |

## Answered

| Question | Your answer (verbatim) |
|---|---|
| Is this the list of requirements? | "Yes, this is what the story is about, with two corrections to the list:" |
| Invalid quantity on the book page | "Quantity 0, -1, 1.5 or \"abc\" on the book page must be rejected with a clear message, and nothing is added to the cart. For these values a visible correction is not enough." |
| Lost connection during an add | "If the connection drops while a product is being added, the system must complete the action. What it says about a server error stays as it is." |
| Is this the right set of checks? | "Yes, this is the right set of checks." |
| Is a disabled "Out of Stock" button enough? | "A product with zero stock showing a disabled \"Out of Stock\" button is correct." |
| May sign-in lower or drop books silently? | "No, the silence is not acceptable. Lowering the quantity to the stock and leaving out a book that is out of stock are fine at sign-in, but the quantity must not be changed silently. The shopper must be told which book was lowered and to how many copies, or which book was left out because it is out of stock." |
| Stock falls below the quantity in the cart | "The cart page should keep the book with the quantity the shopper chose, say at that book that there is not enough stock and how many copies are available, and let the shopper lower the quantity or remove the book. The quantity must not be changed silently. If no copies are left, the page should say the book is out of stock." |
| Price of a book in the cart changes | "When the price of a book changes, the price in the cart changes too. That is correct. The cart page does not have to warn about it separately, as long as it shows the new price and the new total." |
| Connection still down at reload or close | "If the connection drops while a product is being added, the system must complete the action. This also holds when the shopper reloads or closes the page before the connection is back: the add must still be carried out on the next visit." |
| Do only ordered books leave the cart? | "Yes, only the ordered books leave the cart. A book that was not part of the order must stay in it." |
| Add to Cart after the session has ended (signed out in another tab, expired, account deactivated) | "(b). If the session has expired when a product is added, the application must ask the user to sign in. This also holds when the session ended because the shopper signed out in another tab. For a deactivated account: the shopper must be signed out or told that the account is blocked. The application must not go on as if they were still signed in." |
| A sold-out book already in the account cart at sign-in | "(a). Sign-in may leave that book in the account cart as it is. The quantity must not be changed silently. If no copies are left, the page should say the book is out of stock." |
| Registering on the way to checkout | "(a). Yes. A guest who was on the way to checkout must come back to checkout after signing in, also when they had to register first." |
| The cart badge in a second open tab | "(a). Yes, that is acceptable. A tab that was already open may show the old number until it is reloaded." |
| How the project names a build | "(a). Stand ok. I have no other place to point you to for the build, so the buildId is enough for the reports." |
