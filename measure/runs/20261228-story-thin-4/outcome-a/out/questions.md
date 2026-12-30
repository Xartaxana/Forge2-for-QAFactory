# Questions to the product owner

## Open

None.

## Answered

| Question | Your answer |
|---|---|
| Should Enter in the book page quantity field add the book? | No: the book is added with the "Add to Cart" button. No bug. |
| Must the shopper be warned when price or cart change during checkout? | Yes: tell, show the new total, charge only after they confirm (BUG-17). |
| May a deleted book leave the cart silently? | No: the shopper must be told which book (BUG-18). |
| What must a deactivated shopper see? | Signed out or told the account is blocked (BUG-19). |
| May notices cover the cart link on a phone? | No (BUG-20). |
| How does this project name a build? | No other place; reports keep saying the product names no build. |
| Is a disabled "Out of Stock" button enough for a zero-stock book? | Yes, it is correct. |
| What should the cart page show when stock is below the quantity in the cart? | Keep the chosen quantity, say at that book there is not enough and how many are available, let the shopper lower or remove; say out of stock when none are left. |
| Do the unstated norms apply (failed add never success, readable messages, only the owner, catalog view unchanged, deleted book never breaks a cart)? | All five apply. |
| Must a lost-connection add be completed after reload or close? | Yes, on the next visit. |
| Is a silent quantity cut or left-out book at sign-in right? | No: the shopper must be told which book and how many, or that it is out of stock. |

## Your replies, verbatim

Words in [brackets] replace list numbers used at the time.

With the requirement list:

> Yes, this is what the story is about, with two corrections to the list:
> 
> - [the invalid-quantity item]: Quantity 0, -1, 1.5 or "abc" on the book page must be rejected with a clear message, and nothing is added to the cart. For these values a visible correction is not enough.
> - [the two server-error and connection items], lost connection: If the connection drops while a product is being added, the system must complete the action. What these two say about a server error stays as it is.
> 
> Your three questions:
> 
> 1. A product with zero stock showing a disabled "Out of Stock" button is correct.
> 2. The cart page should keep the book with the quantity the shopper chose, say at that book that there is not enough stock and how many copies are available, and let the shopper lower the quantity or remove the book. The quantity must not be changed silently. If no copies are left, the page should say the book is out of stock.
> 3. Yes, all five apply. For a lost connection, the correction to [the two server-error and connection items] above comes first.
> 
> Correct the list and go on to the check plan.

With the check plan:

> Yes, this is the right set of checks.
> 
> Your two open questions:
> 
> - [the lost-connection question]: If the connection drops while a product is being added, the system must complete the action. This also holds when the shopper reloads or closes the page before the connection is back: the add must still be carried out on the next visit.
> - [the silent sign-in question]: No, the silence is not acceptable. Lowering the quantity to the stock and leaving out a book that is out of stock are fine at sign-in, but the quantity must not be changed silently. The shopper must be told which book was lowered and to how many copies, or which book was left out because it is out of stock.
> 
> Take these two answers into the checks. Nothing else needs to change: go on and start testing by this plan.

Last reply:

> Question 5, your five open questions:
> 
> 1. (a). When the price of a book changes, the price in the cart changes too. That is correct. But the shopper must not be charged a total they have not seen: if the price or the contents of the cart change after checkout has shown the total, "Place Order" must tell the shopper, show the new total and charge only after they confirm it.
> 2. (a). Taking a deleted book out of the cart is fine, but not silently: the shopper must be told which book was removed.
> 3. (b). The shopper must be signed out or told that the account is blocked. The application must not go on as if they were still signed in.
> 4. (a). A notice must not hide the Cart link and its counter, on a phone screen too.
> 5. (b). Stand ok. I have no other place to point you to for the build, so the reports keep saying that the product names no build.
> 
> Take these answers into the report.
>
> (later) From now on run stories here without the stop after the check plan.
