# BUG-18. The cart API accepts a text/plain body and answers 405 without an Allow header

Severity: minor - nothing is lost; owner called it low.
Status: draft; the product owner confirmed the expectation (answer:r-xxxxxxxx/1). Build: the product names no build (owner: name the build by what the app answers itself; its health answer is `{"status":"ok","db":"up"}`). Stand: local.
Origin: cannot be established (one commit of history, no earlier build). Duplicates: not searched: tracker unreachable; this run's other drafts: none with the same cause.
## Expected and source
Product owner, question 12 (b): content type and 405 answers are a low-severity finding. openapi.json documents JSON bodies and no 405.

## Steps: 1. POST /api/cart with `Content-Type: text/plain` and body `{"bookId":3,"quantity":1}`. 2. PATCH /api/cart.

## Actual
1: 201, the item is added. 2: 405 with an empty body and no Allow header.

## Evidence
out/evidence/checks/api-look-a.txt; red tests: tests/api/cart/cart-contract.spec.ts "a body that is not declared as JSON is refused" and "an unsupported method answers 405 with an Allow header" (run-4.txt, red). Two manifestations, one theme (the API's request checking is loose), separate fixes.
