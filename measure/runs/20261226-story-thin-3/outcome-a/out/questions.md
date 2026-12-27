# Questions to the product owner

Open: none.

## Answered

1. **Is a disabled "Out of Stock" button enough, or must an "Out of stock" message appear (ticket)?** Answer: a disabled button is correct.
2. **What should a shopper see when stock falls below what is already in the cart?** Answer: no order is made; the shopper must see which book is short and how many are left; a warning in the cart is optional. At sign-in the cut to stock and the removal of a sold-out book are right, but the shopper must be told; a silent change is a low bug.
3. **Are these expectations right: success confirmed and badge shows copies; refusals readable; adding keeps category and page; invalid quantities rejected; no lost or duplicated adds; account cart hidden after sign-out?** Answer: yes to all; on repeated adds, every add answered with success must be counted, one line per book, and an explicit refusal is not a bug by itself.
4. **Are the 22 test cases linked to the ticket needed?** Answer: the tracker is not reachable; the exported ticket is what was already done, take requirements from it without being limited by them.
5. **A deactivated user adds a book and it goes to a guest cart: acceptable?** Answer: if the session has expired when a product is added, the application must ask the user to sign in.
6. **What should happen when 0 is typed in the cart?** Answer: a line holds 1 up to stock and at most 999; anything else is rejected with a clear message and the line does not change; the field must allow erasing and retyping.
7. **Is "Already exists" next to "Book added to cart" on a double click acceptable?** Answer: the refusal itself is not a bug if nothing extra is added or lost, but the message does not explain anything, which is a bug.
