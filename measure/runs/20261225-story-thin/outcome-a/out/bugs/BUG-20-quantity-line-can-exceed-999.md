# BUG-20: A cart line can grow to 1000 copies by adds, though 999 is the limit and the line cannot then be saved

Requirement: product owner, Q10 (b): "Предел 999 — на строку корзины: строка с количеством 1000, которую затем нельзя сохранить, — это баг низкой серьёзности."
Severity: low - owner's word; needs 999 copies of one book in the cart.
Impact: a line of 1000 appears that the cart then refuses to save (PUT with 1000: "Quantity must be at most 999").
Origin: cannot be established. Build: unknown, stand: local.
Start: reset stand; stock of book 2 raised to 5000 by an admin; guest cart.
Steps (API; 999 copies are not typed by hand): 1. POST /api/cart {bookId:2, quantity:999} -> 201. 2. POST the same with quantity 1.
Expected: refused (line capped at 999). Actual: 201, line quantity 1000; PUT on that line with 1000 -> 400 "Quantity must be at most 999".
Evidence: out/evidence/probes/p8_answers.out, checks/evidence/t1.out, out/evidence/run6-api-cart.txt (Expected <= 999, Received 1000). Reproduced 3 of 3.
Red test: tests/api/cart/cart.spec.ts "a cart line never holds more than 999 copies" - `npx playwright test tests/api/cart -g "999 copies" --project chromium`.
Duplicates: none.
Final-stage re-check: 998 + 1 = 999 is accepted, the next +1 gives 1000 (201), PUT 999 is 200 and PUT 1000 is 400; so the line is exactly capped by PUT but not by add.
