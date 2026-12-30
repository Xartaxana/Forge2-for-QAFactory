# BUG-7: Cart responses return the guest session id that is meant to stay in an HttpOnly cookie

Requirement: product owner, Q6 (b): "It must not be returned. The guest session id is kept in an HttpOnly cookie so that page scripts cannot read it; a response body that carries it defeats that."
Severity: low - whoever holds the id owns that guest cart (read it, change it), but a guest cart holds book choices only, and a page script must first be injected or the id leaked to use it; nobody is hurt by everyday use.
Impact: a guest's cart can be read and changed by anyone who obtains the id from a response (page script, log, proxy); checker 1 proved a second client given only the value reads the same guest cart (own test guest only).
Origin: cannot be established. Build: unknown, stand: local.
Where: POST /api/cart and GET /api/cart return the item with `"sessionId":"<uuid>"` (openapi.json CartItem lists it as a property; the owner's answer decides, not the schema).

Start: guest, no cookies.
Steps: 1. POST /api/cart {bookId:1, quantity:1} (or press Add to Cart and read the response in the network tab). 2. read the response body.
Expected: no sessionId in the body. Actual: `{"id":13,"bookId":1,"quantity":1,"sessionId":"6c68b3bc-...","userId":null,...}`; GET /api/cart returns it too, and it equals the HttpOnly cookie value (checks/s1.out: "S5 sessionId in body equals cookie: True").
Evidence: out/evidence/run5-cart-tests-final.txt, out/evidence/checks/s1.out. Reproduced 3 of 3 (my test, a second run, checker 1).
Red test: tests/api/cart/cart.spec.ts "the guest session id is not returned in a cart response body" - `npx playwright test tests/api/cart -g "session id" --project chromium`.
Links: Q8 (client-chosen guest id) is a separate open question. Duplicates: this request's bugs, none.
