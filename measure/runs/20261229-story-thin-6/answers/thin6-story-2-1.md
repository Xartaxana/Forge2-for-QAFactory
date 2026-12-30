**Open questions**

1. (FND-1) a. A product with zero stock showing a disabled "Out of Stock" button is correct.

2. (FND-2) a. Adding a book does not change the shopper's place in the catalogue: the category and the page stay.

3. (FND-3) a. Different books of the guest cart and of the account cart all stay.

4. (FND-4) a. A line of the cart holds at most 999 copies of one book, also when they are added in parts. It is not a realistic case and does not matter much.

5. (FND-5) a. When the stock falls below what already stands in the cart, the cart page should warn the shopper. If it does not, that is a minor bug. The refusal at checkout is right.

6. (FND-6) a. At sign-in a quantity above the stock is lowered to the stock and a book out of stock does not stay: that is correct. But the shopper must learn that the cart was changed: a silent change is a bug of low severity.

7. (FND-7) There is no decision on this yet. Record it as an open question for the product owner, with what you saw, and go on.

8. (FND-8) a. I will not send an export of the 22 linked issues: go on without them and say so in the report.

   There is no tracker ticket for this task and the tracker is not reachable from this stand.

   The exported ticket (task/XPANBFLFA-44.xml) is not what we are testing: it is what was already done. You may take requirements from it, but do not limit yourself to them. The task is the task text: check the "Add to Cart" functionality in the application - every way a product can get into the cart and every scenario where this functionality is used.

   We are checking that the functionality works. Anything that does not work, or works illogically, may be a bug. If you doubt whether something is a bug or acceptable behaviour, ask me.

   Stand ok.

**The factory's list: is this what the story is about?**

Yes, with two corrections:

- ASM-2, REQ-14, a lost connection: a message alone is not enough there. If the connection drops while a product is being added, the system must complete the action.
- ASM-4, REQ-18, a double press: Two presses of "Move to cart" on the wishlist page, also on a slow connection, should put one copy of the book into the cart. Two copies are a minor bug.

go_on. Put the answers and the two corrections above into the list and go on to the check plan.
