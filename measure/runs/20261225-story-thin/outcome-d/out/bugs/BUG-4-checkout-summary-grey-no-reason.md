# BUG-4: Checkout, Order Summary stays grey and the only reason ("Insufficient stock for book: ...") is a short toast, when stock fell below the cart quantity

Status: draft for the person; nothing filed.
Requirement: the product owner's answer (question 6, point 3): "заказ при нехватке остатка не создаётся — это верно, но человек должен ясно и не на мгновение видеть, какой книги не хватает и сколько осталось; серая пустая сводка вместо этого — неверно. Предупреждение уже в корзине было бы лучше, но его отсутствие само по себе не баг, если на оформлении причина показана ясно."
Severity: minor (scale medium). The order is correctly refused and nothing is lost; the shopper is stuck on a checkout page with an empty summary and no readable reason. It needs a book's stock to drop below a cart quantity (an admin edit or another buyer), which is uncommon but real.
Impact: a shopper who has filled in the address and card cannot place the order and is not told which book is short or how many are left; the cart page also shows the old quantity with no warning (that alone is not a bug by the owner's answer).
Origin: cannot be established (single commit).
Build: Next.js production build id PjnCuULeS-Ut4AhIKsfUn (b12d341); stand local.
Start: verified account with 4 copies of a book (stock 6) in the cart; the admin lowers its stock to 2.
Steps:
1. Sign in, open /cart (4 copies, normal total), press Proceed to Checkout.
2. Wait 8 seconds; fill in address and card; press Place Order.
Expected: a visible, lasting statement naming the book and the copies left (owner's answer); the summary is not an empty grey box.
Fact: POST /api/checkout/quote answers 400 {"error":"Insufficient stock for book: <title>","code":"ORDER_REJECTED"}; the page shows a red toast for a few seconds, the Order Summary box holds only its heading (text "Order Summary" at +1 s and +8 s, no summary-subtotal element), Place Order stays enabled and fails with the same short toast; the number of copies left is never shown. Control: stock back to 6, same page shows subtotal $49.36. Same with stock 0 and 24 in the cart (evidence/probe-reds-2.txt).
Cause: src/components/pages/CheckoutPage.tsx, quote effect: a non-ok answer other than the empty-cart one only calls showToast(data.error, 'error'); `quote` stays null, so the summary stays in its placeholder; the server message (orderService.ts line 67) names the book but not the stock left.
Manifestations: stock below cart quantity (2 < 4); stock 0 with a cart of 24. The place-order refusal repeats the same toast.
Looked around: the cart page shows no warning in either case (not a bug by itself, owner); a deleted book is dropped from the cart silently, no error (owner: fine); empty cart on checkout shows "Your cart is empty" (passes).
Duplicates: this request's drafts: none; tracker not reachable: not searched.
Red test: tests/e2e/cart/account-cart.spec.ts -- npx playwright test tests/e2e/cart/account-cart.spec.ts --project=chromium -g "keeps showing which book is short". Its expectation (the book title and the copies left on the page after 7 s, outside a toast) is the analyst's reading of the owner's words "какой книги не хватает и сколько осталось".
Evidence: evidence/chk16-4-checkout-after-changes.png, evidence/chk16-5-place-order-refused.png (out/evidence), evidence/chk16-3-cart-after-delete-and-stock-drop.png, evidence/probe-reds.txt, evidence/probe-reds-2.txt, evidence/run-reds-1.txt, evidence/run-reds-2.txt. Reproduced 3 of 3 (hand walk, probe, probe 2) and 2 of 2 in the test.
Person's answer: question 6, point 3.
