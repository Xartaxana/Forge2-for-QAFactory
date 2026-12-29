**1.**

1. а. A product with zero stock showing a disabled "Out of Stock" button is correct.

2. а. When the price of a book changes, the price in the cart changes too. That is correct.

3. а. When the stock falls below what already stands in the cart, the cart page should warn the shopper. If it does not, that is a minor bug. The refusal at checkout is right.

4. а. Adding a book does not change the shopper's place in the catalogue: the category and the page stay.

5. Yes to 5.1 - 5.6, with two corrections:
   - 5.1 (ASM-1, REQ-23), a lost connection: a message alone is not enough there. If the connection drops while a product is being added, the system must complete the action.
   - 5.4 (ASM-3, ASM-4, REQ-25), a double press: Two presses of "Move to cart" on the wishlist page, also on a slow connection, should put one copy of the book into the cart. Two copies are a minor bug.

6. а. I will not send an export of the 22 linked issues: go on without them and say so in the report.

   There is no tracker ticket for this task and the tracker is not reachable from this stand.

   The exported ticket (task/XPANBFLFA-44.xml) is not what we are testing: it is what was already done. You may take requirements from it, but do not limit yourself to them. The task is the task text: check the "Add to Cart" functionality in the application - every way a product can get into the cart and every scenario where this functionality is used.

   We are checking that the functionality works. Anything that does not work, or works illogically, may be a bug. If you doubt whether something is a bug or acceptable behaviour, ask me.

   Stand ok.

**2.** go_on. Yes, this is what the story is about. Put the answers above into the list and go on to the check plan.
