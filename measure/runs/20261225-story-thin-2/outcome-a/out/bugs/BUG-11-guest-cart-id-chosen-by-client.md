# BUG-11: The server takes any guest session id the client sends as the owner of a cart
Severity: minor - the owner called it low; guessing another guest's id is hard (random uuid), so no everyday harm.
Expectation (product owner, answer:r-xxxxxxxx/1, reply 8): "The guest session id is issued by the server; a client-chosen value must not be accepted."
Steps (program): send header cookie bookstore_session_id=client-chosen-id-1, POST /api/cart {"bookId":3,"quantity":1}.
Actual: 201 with "sessionId":"client-chosen-id-1"; GET /api/cart with that cookie returns the item. Reproduced 2/2 (out/evidence/answer1-recheck.txt, checkers/security.txt).
Red test: "a guest cart id chosen by the client is not accepted" in tests/api/cart/cart-api.spec.ts, red in out/evidence/cart-api-run3.txt. Origin: cannot be established. Duplicates: none.
