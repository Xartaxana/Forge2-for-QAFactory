# BUG-8: When stock is short at checkout the page shows an empty summary and a toast that names the book but not how many remain

Requirement: product owner, Q7: "Заказ при нехватке остатка не создаётся — это верно; человек должен ясно видеть, какой книги не хватает и сколько осталось."
Severity: medium - the order is correctly refused, so no money or stock harm; but the shopper cannot tell what to change: the Order Summary box stays grey placeholder bars, the only message is a toast that names the book and says nothing about the quantity left, and it fades.
Impact: a shopper whose cart quantity exceeds the new stock (an admin lowered it, or another buyer took copies) cannot complete checkout and is not told how many copies they may take.
Origin: cannot be established. Build: unknown, stand: local.
Cause (read): `orderService.ts` lines 67 and 171 build `Insufficient stock for book: ${book.title}` with no count; `CheckoutPage.tsx` shows only `showToast(data.error, 'error')` and leaves `quote` null, so the summary box keeps its placeholder.

Start: reset stand; the regular user's cart holds 5 copies of "1984" (stock 15) and an admin sets its stock lower (checker 1 used this; my test uses "Brave New World" x2, stock 9 -> 1).
Steps: 1. sign in and open /checkout. 2. read the page.
Expected: the page says which book is short and how many remain (e.g. "Brave New World: only 1 left").
Actual: toast "Insufficient stock for book: 1984" (no count), summary box empty (checkout-page text ends with "Order Summary"), no text on the page. API: POST /api/checkout/quote -> 400 {"error":"Insufficient stock for book: 1984"}.
Evidence: out/evidence/checks/d5-checkout-stock-short.png (checker 1); my red tests, out/evidence/run5-cart-tests-final.txt: API `Expected pattern: /\b1\b/, Received "Insufficient stock for book: 1984"` and e2e (checkout page text without the title). Reproduced 3 of 3 (checker 1 by hand, my two tests).
Red tests: tests/api/cart/cart.spec.ts "the refusal for short stock names the book and how many are left"; tests/e2e/cart/add-to-cart.spec.ts "checkout with short stock shows which book is short and how many remain" - `npx playwright test -g "short stock" --project chromium tests/api/cart tests/e2e/cart`.
Note (owner): a warning already in the cart would be better, but its absence is not a bug by itself.
Links: none. Duplicates: this request's bugs, none. Look around: the order itself is never created on short stock (checker 1, last copy 5 of 5).
