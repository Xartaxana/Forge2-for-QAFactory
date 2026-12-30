# BUG-18: The server accepts any guest session id chosen by the client and builds a cart under it

Requirement: product owner, Q8 (b): "Идентификатор гостевой сессии выдаёт сервер; значение, выбранное клиентом, приниматься не должно. Низкая серьёзность."
Severity: low - owner's word; a guessable id like "x" lets one guest land in another's cart only if the ids collide, and real ids are random uuids.
Impact: anyone can make carts under chosen ids ("x", 5000 characters) and, with a guessable id, share or reach another guest's cart.
Origin: cannot be established. Build: unknown, stand: local.
Steps (program): send POST /api/cart {bookId:1, quantity:1} with Cookie bookstore_session_id=x. Expected: the id is not accepted (a new one issued or an error). Actual: 201 and the line is stored with sessionId "x" (also with a 300-character value).
Evidence: out/evidence/probes/p8_answers.out, out/evidence/checks/d14-api-cookies.out, out/evidence/run6-api-cart.txt. Reproduced 3 of 3.
Red test: tests/api/cart/cart.spec.ts "a guest session id chosen by the client is not accepted" - `npx playwright test tests/api/cart -g "chosen by the client" --project chromium`.
Links: BUG-7. Duplicates: none.
Final-stage re-check: a second client sending cookie 'x' reads the same cart (1 of 1), so a chosen id is also a way into another guest's cart; without a cookie the server issues a uuid.
