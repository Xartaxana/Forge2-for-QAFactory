# Questions to the product owner (all answered, answer r-xxxxxxxx/1)

The answer under each question says what it changed.

1. **Plain HTTP.** The guest cookie is Secure, so over plain HTTP WebKit keeps the guest cart empty while the page says "Book added to cart". Will the shop ever be served over HTTP? (a) No: nothing to do. (b) Yes: bug, critical.
   - **Answer:** HTTPS only. No defect.
2. **Session lost with the page open.** With the session cookie removed, the header still shows Profile and the add says success, but the book goes to a guest cart. (a) Acceptable. (b) Bug, major: ask to sign in again.
   - **Answer:** Ask to sign in: BUG-21.
3. **Admin save restores sold stock.** Stock 15; an admin opens the edit form; a buyer orders 2 (stock 13); the admin saves a title change; stock is 15 again (out/evidence/admin-save-restores-stock.png, final-looks.txt). (a) File it: bug, major. (b) Outside this task: mention only.
   - **Answer:** A defect: BUG-22.
4. **Stock drops after adding.** With stock 1 or 0 and 3 copies in the cart, the cart shows no warning and offers checkout. (a) Acceptable. (b) Bug, major.
   - **Answer:** Warn on the cart page, minor: BUG-23.
5. **Double click.** A double click on Add to Cart, or on wishlist Move to cart, adds 2 copies. (a) Intended. (b) Bug, minor or major.
   - **Answer:** Add to Cart: two clicks are two adds. Move to cart: one copy, minor: BUG-24.
6. **Silent changes.** A new price, a deleted book, and quantities trimmed or dropped at sign-in are applied without a word. (a) Fine. (b) Tell the shopper: bug, minor.
   - **Answer:** New price is right; deleted book must be named (BUG-25); trimming at sign-in must be told (BUG-26).
7. **Out of stock.** The story says: click "Add to Cart", see "Out of stock". Built: a disabled "Out of Stock" button. (a) Accepted. (b) A message on click is required: bug, minor.
   - **Answer:** The disabled button is right. No defect.
8. **Screen behaviour.** A line removed in another tab stays until reload and gives failure messages; a card that sold out keeps an enabled button; pop-ups cover the cart icon on a phone; after an order there is only a short message on Home; registering from checkout does not return there. (a) All acceptable. (b) Name which are bugs: minor each.
   - **Answer:** Stale tabs and the short order message are fine; pop-up over the cart link (BUG-27) and no return after registering (BUG-28) are minor bugs; an enabled button is a bug only on a page loaded after the sell-out.
9. **Limits and wording.** Two adds of 999 make a line of 1998 that the cart then refuses to edit; shipping is free at exactly $50.00 while the label says "Free over $50.00". (a) Fine. (b) Bugs, minor.
   - **Answer:** At most 999 per line (BUG-29); free from $50.00 is right, the label is wrong (BUG-30).
10. **Build naming.** The stand reports no build. (a) There is a way to tell which build it is: please name it. (b) Builds are not named.
   - **Answer:** No build names; name it as the application answers.
