# Checkout: after the stock fell under a cart line the refusal names the book but not how many remain, over an empty Order Summary

Status: draft for the person (nothing filed)
Severity: low: the order is correctly not created; the shopper only lacks the number to fix the cart, and the case needs a stock change after the add
Impact: A shopper whose cart line exceeds the stock (an admin cut it, or others bought) opens checkout and sees a short-lived toast and an empty summary with an enabled Place order button; they do not learn how many copies remain.
Requirement and source (answer quoted in translation from Russian): product owner's answer 7 (out/questions.md): "the order is not created when stock is short - that is right; the person must clearly see which book is short and how many remain" (a warning already in the cart would be better, but its absence is no bug if the reason is clear at checkout).
Build and stand: Next.js buildId alnxZD0cg8VnGQiJxBjwf (home page payload; the product names no version), stand local http://localhost:3001
Origin: Cannot be established whether it is older than the story: both repositories hold one commit, so there is no older build to run.
Start: stand after `bash ../reset-stand.sh`, seeded data (38 books, '1984' id 3 stock 15), guest or the seeded regular user as the steps say.

Steps: 1. As a user add 1984 x3 (stock 15) to the cart. 2. An admin sets the stock of 1984 to 2. 3. Reload /cart and press Proceed to Checkout. 4. Press Place order.

Expected: as the requirement says above.
Fact: Checkout opens with the toast 'Insufficient stock for book: 1984' (about 3.7 s), an empty Order Summary and an enabled Place order button; placing the order repeats the toast. No remaining count anywhere. The cart page shows the line with quantity 3 above max 2 and no warning.
Repro: Hand walk (out/evidence/manual-g2/chk50-55-walk.txt) and test CHK-50 (out/evidence/run-reds-chk36-50-1.txt: toast 'Insufficient stock for book: <title>' with no 4 when stock fell from 9 to 4 under a line of 6). Control: with enough stock checkout shows the summary and the order goes through (CHK-49 green). Code place (read after): orderService.ts:67 and :171 build 'Insufficient stock for book: ${book.title}' with no remaining quantity.
Evidence: out/evidence/manual-g2/chk50-55-walk.txt, out/evidence/run-reds-chk36-50-1.txt
Red test: CHK-50 in tests/e2e/cart/account-cart.spec.ts (out/evidence/run-reds-chk36-50-1.txt). Command: npx playwright test tests/e2e/cart/account-cart.spec.ts --project chromium --retries 0 --grep "CHK-50"
Manifestations: checkout open: toast without remaining count, empty Order Summary; place order: same toast, no order, cart kept (correct)
Looked around: Neighbours: cart page shows a line above stock without warning (answer 7: not a bug while checkout is clear: it is not, so it travels with this bug); a stock-0 book left in the cart is counted by the badge (same answer, not judged separately). Wishlist Move after a stock cut gives a message in words (works).
Seen by: this run only (the same stand twice is not a second reading).
