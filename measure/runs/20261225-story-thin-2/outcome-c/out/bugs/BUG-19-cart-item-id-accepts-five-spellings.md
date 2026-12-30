# BUG-19. PUT and DELETE /api/cart/{id} accept 06, 6e0, 6.0, +6 and 0x6 as item 6

Severity: minor - no data effect; owner called it low.
Status: draft; the product owner confirmed the expectation (answer:r-xxxxxxxx/1). Build: the product names no build (owner: name the build by what the app answers itself; its health answer is `{"status":"ok","db":"up"}`). Stand: local.
Origin: cannot be established (one commit of history, no earlier build). Duplicates: not searched: tracker unreachable; this run's other drafts: none with the same cause.
## Expected and source
Product owner, question 13 (b): "Идентификатор строки корзины — целое число в обычной десятичной записи, как в описании API." openapi: id is an integer, minimum 1.

## Steps: 1. As a guest add book 3 (item id N). 2. PUT /api/cart/0N with {"quantity":2}.

## Actual
200, item N changes (the code reads the id with Number()). Same for 6e0, 6.0, +6, 0x6 (api-look-b.txt).

## Evidence
out/evidence/checks/api-look-b.txt, api-look-d.txt; red test: tests/api/cart/cart-contract.spec.ts "a cart item id spelled with a leading zero is refused" (run-4.txt, red).
