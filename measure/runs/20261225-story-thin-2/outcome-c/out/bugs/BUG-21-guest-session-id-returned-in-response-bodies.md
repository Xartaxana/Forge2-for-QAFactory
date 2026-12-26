# BUG-21. The guest session id is returned in the JSON of every cart answer although it is an HttpOnly cookie

Severity: minor - page scripts can read an id the cookie flag hides from them; owner called it low.
Status: draft; the product owner confirmed the expectation (answer:r-xxxxxxxx/1). Build: the product names no build (owner: name the build by what the app answers itself; its health answer is `{"status":"ok","db":"up"}`). Stand: local.
Origin: cannot be established (one commit of history, no earlier build). Duplicates: not searched: tracker unreachable; this run's other drafts: none with the same cause.
## Expected and source
Product owner, question 14 (b): "It must not be returned. The guest session id is kept in an HttpOnly cookie so that page scripts cannot read it; a response body that carries it defeats that."

## Steps: 1. POST /api/cart as a guest. 2. Read the body.

## Actual
`{"id":2,"bookId":3,"quantity":1,"sessionId":"11a88cfa-...","userId":null,...}`.

## Evidence
out/evidence/run-4.txt (the received string); red test: tests/api/cart/cart-contract.spec.ts "the guest session id is not returned in the response body". Reproduced 2 of 2.
