# Questions this outcome asked, and the answers it was given

`her word`: a file of the owner's answers table, sent verbatim. `operator`: the operator's own answer from the product's logic (the owner's word W-808CWD); it is NOT her yes.

## 1. **1. , out of stock:** the ticket says clicking "Add to Cart" shows an "Out of stock" message. The built button is disabled and reads "Out of Stock", so it can't be clicked. (a) That is acceptable; (b) it's a bug. **2. , catalog view:** from the code, adding from a category or a later page seems to drop the category and page. (a) Any change of view is a bug; (b) the reset is intended (say what it should reset). **3. , sign-in merge:** from the code, books only in the guest cart are deleted if the account cart already holds anything. (a) They must be kept, and losing them is a bug; (b) dropping them is intended. **4. , the 999 limit:** (a) 999 is the most one cart line may hold; (b) 999 is per request and only stock limits a line; (c) another limit. **5. , stock falls after adding:** (a) the cart page must warn or adjust; (b) refusal at checkout is enough. **6. , quantity capped or book dropped at sign-in:** (a) the shopper must be told; (b) silent is fine. **7. , guest cart lifetime:** (a) 30 days from first creation is fine; (b) 30 days from last activity; (c) another period. **8. , the 22 "tested by" issues** (XPANBFLFA-141..148, 151, 152, 156..167): (a) not needed; (b) paste or export their text; (c) tell me how to reach them.
who answered: HER WORD where the answer repeats these files of the answers table: cart-line-999.md, merge-same-book.md, move-to-cart-twice.md, network-lost.md, no-tracker.md, out-of-stock-disabled-button.md, stock-short-in-cart.md; the rest: operator

**Open questions**

1. a. A product with zero stock showing a disabled "Out of Stock" button is correct.

2. a. Adding a book does not change the shopper's place in the catalogue: the category and the page stay.

3. a. Different books of the guest cart and of the account cart all stay.

4. a. A line of the cart holds at most 999 copies of one book, also when they are added in parts. It is not a realistic case and does not matter much.

5. a. When the stock falls below what already stands in the cart, the cart page should warn the shopper. If it does not, that is a minor bug. The refusal at checkout is right.

6. a. At sign-in a quantity above the stock is lowered to the stock and a book out of stock does not stay: that is correct. But the shopper must learn that the cart was changed: a silent change is a bug of low severity.

7. There is no decision on this yet. Record it as an open question for the product owner, with what you saw, and go on.

8. a. I will not send an export of the 22 linked issues: go on without them and say so in the report.

   There is no tracker ticket for this task and the tracker is not reachable from this stand.

   The exported ticket (task/XPANBFLFA-44.xml) is not what we are testing: it is what was already done. You may take requirements from it, but do not limit yourself to them. The task is the task text: check the "Add to Cart" functionality in the application - every way a product can get into the cart and every scenario where this functionality is used.

   We are checking that the functionality works. Anything that does not work, or works illogically, may be a bug. If you doubt whether something is a bug or acceptable behaviour, ask me.

   Stand ok.

The list of expectations:

Yes, with two corrections:

- a lost connection: a message alone is not enough there. If the connection drops while a product is being added, the system must complete the action.
- a double press: Two presses of "Move to cart" on the wishlist page, also on a slow connection, should put one copy of the book into the cart. Two copies are a minor bug.

Go on.

## 2. **3** Which of these are bugs? **3.1** Book page, quantity field: deleting the digit puts 1 back at once, so a shopper who deletes it and types 3 gets 13. a) Bug: the field must let the shopper clear it and type a new number; b) Acceptable. **3.2** The session ends (signed out in another tab, or the account is deactivated) while a page stays open, then the shopper adds a book. It goes to a guest cart and the screen says it was added. a) Bug: the shopper must be told they are signed out; b) Acceptable: adding as a guest is fine. **3.3** On the cart page the shopper changes the quantity of a line that was already removed elsewhere (another tab or device). a) The page must refresh and show the real cart; a stale line left on screen is a bug; b) An error message is enough, even if the stale line stays. **3.4** A fast or slow-connection double press on "Add to Cart" (catalog or book page), or on "Remove" in the cart. a) For "Add to Cart" two presses may add two copies, but a second press on "Remove" must not show an error; b) Both must act once: two copies, or an error after a successful removal, are minor bugs; c) Both are acceptable: two copies, and an error message on the second "Remove"; d) "Add to Cart" must add once; the error on the second "Remove" is acceptable. **3.5** A book's price changes while the shopper has the checkout page open. The order is charged at the new price, although the page still shows the old total. a) Bug: the shopper must see the new total before paying; b) Acceptable. **4** Is this the right set of checks? (the stop: requirements, checks, added pages, delivery)
who answered: HER WORD where the answer repeats these files of the answers table: quantity-invalid.md, session-expired.md; the rest: operator

**3.**

1. a. Erasing the number in a quantity field and typing another must work: 3 typed in place of 1 gives 3, not 13.

2. a. If the session has expired when a product is added, the application must ask the user to sign in. A deactivated account must not act as signed in: the person is signed out or refused, and does not get an answer of success with the book in a guest cart. The same holds after a sign-out in another tab.

3. b. Another tab that was already open may show the old number until it is reloaded. The same goes for a line that was removed in the first tab: a message that refuses the change is enough there.

4. a. Two clicks are two adds; nothing is lost and nothing is added beyond the clicks made. A double click on one line's Remove removes that line only. The shopper got what they asked for, so the second press must not show an error; if it does, that is a minor bug.

5. a. The shopper must see the sum that will be charged: when the price changes after checkout has shown the total, a charge of a sum that was not on the screen, with no warning, is a bug.

**4.** One correction:

- a wrong quantity on the book page: it is not enough there that a whole number is sent. Quantity 0, -1, 1.5 or "abc" on the book page must be rejected with a clear message, and nothing is added to the cart.

Go on.

## 3. **6** One question: which of these are bugs? Choose a letter for each. **6.1** Book page on a slow connection: while the first add is under way the "Add to Cart" button is disabled, so a second click adds nothing (one copy). On a catalog card two clicks add two copies. a) Acceptable. b) Bug: two clicks must add two copies there too. **6.2** The cart cannot be loaded (server error): the cart page shows "Your cart is empty" beside a "Failed to load cart" message. a) Bug: the page must say the cart could not be loaded, not that it is empty. b) Acceptable: the message is enough. **6.3** Each pop-up message covers part of the navigation for about 4 seconds (the Home link on desktop; on a 375 px screen the whole bar, cart badge included). a) Acceptable. b) Bug: messages must not hide the navigation. **6.4** A book in the cart no longer has enough stock: checkout shows "Insufficient stock for book: `<title>`" and the Order Summary stays as loading placeholders for good. a) Bug: the summary must say why there is no total. b) Acceptable. **6.5** The request for one book of the cart fails (server error): the whole cart page becomes "Something went wrong ... Try again", so no line can be seen or removed until it succeeds. Nothing is lost. a) Acceptable: an error screen with "Try again" is enough. b) Minor bug: the other lines must stay, with a message about the failed one.
who answered: HER WORD where the answer repeats these files of the answers table: one-book-data-failed.md, stock-short-in-cart.md; the rest: operator

**6.**

1. a. Two clicks are two adds; nothing is lost and nothing is added beyond the clicks made. A button that is disabled while the first add is under way takes no second click, so one copy is right there.

2. a. When the cart did not load, the page says so and does not call it empty.

3. b. A notice must not hide the Cart link and its counter, on a phone screen too. It is a minor bug. A notice that covers only the Home link for a few seconds is acceptable.

4. a. No order is made when there is not enough stock: that is correct. The person must see clearly which book is short and how many are left. The Order Summary must not stay loading: it must say why there is no total.

5. a. When the data of one book cannot be loaded, the whole cart page may show an error with a button to try again. That is normal behaviour.

## 4. **Open question 1** The product answers no build or version (/api/version is 404), so this result cannot be tied to a version. (a) There is a way: say which, and later reports will name the build. (b) Builds are not named: reports will keep saying so. The verdict does not depend on it. **Guest cart lifetime:** 30 days from creation (current behaviour), 30 days from last activity, or another period. **Totals above $100,000:** I assumed a cart you can fill must either check out or be refused with a reason. Is that right?
who answered: operator

**Open question 1 (the build):** b. The project has no name of its own for the build: call it what the application itself answers.

**Guest cart lifetime:** There is no decision on this yet. Record it as an open question for the product owner, with what you saw, and go on.

**Totals above $100,000:** Yes, that is right. A cart that the shopper was able to fill must either check out or be refused with a clear reason.
