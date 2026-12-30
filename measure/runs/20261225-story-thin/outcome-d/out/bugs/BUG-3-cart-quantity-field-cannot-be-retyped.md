# BUG-3: In the cart quantity field Backspace gives "Valid quantity is required" and snaps back; typing 4 over 2 gives 24 (and saves 24 when stock allows)

Status: draft for the person; nothing filed.
Requirement: the product owner's answer (question 6, point 2): "Баг. В поле количества корзины число должно набираться и заменяться как в обычном поле: стереть цифру и ввести другую. Набрал 4 вместо 2 — должно получиться 4, а не 24."
Severity: minor (scale medium). Everyday keyboard editing of the field goes wrong, and with enough stock the wrong amount (24) is saved at once and the order total jumps; it is visible on the page and the field can be fixed by selecting the number before typing or by the spinner arrows.
Impact: a shopper who edits the quantity the usual way gets an error toast, and the next digit makes a number ten times too big; on a book with stock 30 the cart then holds 24 copies and $296.16 instead of 4 copies, with no warning, and an order placed without a second look buys the wrong amount.
Origin: cannot be established (single commit).
Build: Next.js production build id PjnCuULeS-Ut4AhIKsfUn (b12d341); stand local.
Start: signed-in account, cart holds 2 copies of a book with stock 30 (also tried stock 6).
Steps:
1. Open /cart, click into the quantity field of the book.
2. Press End, then Backspace (the "2" is erased).
3. Type 4.
Expected: the field reads 4 and the cart holds 4.
Fact: Backspace -> toast "Valid quantity is required" and the field snaps back to 2 (request PUT /api/cart/{id} body {"quantity":null} -> 400). Typing 4 then sends {"quantity":24}: stock 6 -> 400 "Only 6 in stock", field stays 2; stock 30 -> 200, field after reload 24, cart total $296.16 (evidence/probe-reds-2.txt). Control: select-all then 4 sends {"quantity":4} -> 200, field 4.
Cause: src/components/pages/CartPage.tsx line 183: `onChange={(e) => handleUpdateQuantity(item.id, parseInt(e.target.value))}` on a field whose `value={item.quantity}` is the saved quantity: every key press is saved at once; an empty field gives NaN (`if (quantity < 1) return` does not stop NaN), and the box is rewritten from the server before the person types the next digit.
Manifestations: Backspace on the single digit (error + snap back); a second digit typed after a snap back (24); with stock >= 24 the saved quantity is 24. Both in one test.
Looked around: the detail page quantity input has its own state (`setQuantity(Math.max(1, parseInt(...) || 1))`) and accepts typing; by its code the same Backspace there sends no request (not walked); admin number fields not walked. No other field with the same onChange pattern in src.
Duplicates: this request's drafts: none; tracker not reachable: not searched.
Red test: tests/e2e/cart/account-cart.spec.ts -- npx playwright test tests/e2e/cart/account-cart.spec.ts --project=chromium -g "digit can be erased"
Evidence: evidence/chk16-2-qty-over-stock.png, evidence/chk16-manual-walk.md, evidence/probe-reds.txt, evidence/probe-reds-2.txt, evidence/run-reds-1.txt, evidence/run-reds-2.txt. Reproduced 3 of 3 by probe/hand, 2 of 2 by the test.
Person's answer: question 6, point 2.
