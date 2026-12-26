# BUG-15. An order whose total does not fit the stored amount answers 500 "Internal server error"

Severity: minor - no order, charge or stock change happens, and only a cart of about $21.5M reaches it (price 100000.00 x 250 copies); owner called it low.
Status: draft; the product owner confirmed the expectation (answer:r-xxxxxxxx/1). Build: the product names no build (owner: name the build by what the app answers itself; its health answer is `{"status":"ok","db":"up"}`). Stand: local.
Origin: cannot be established (one commit of history, no earlier build). Duplicates: not searched: tracker unreachable; this run's other drafts: none with the same cause.
## Expected and source
Product owner, question 8 (b): "Заказ, который нельзя создать, должен получить отказ словами с причиной, а не внутреннюю ошибку сервера."

## Steps (start: reset stand; signed in as user; admin sets book 20 price 100000.00 and stock 300)
1. Add 250 copies of book 20 to the cart. 2. Place the order (or POST /api/orders).

## Actual
The quote answers 200 (total 27,000,000.00); POST /api/orders answers 500 `Internal server error`; no order, cart and stock unchanged.

## Evidence
out/evidence/checks/design10.txt (P5). Found by a program (API); not walked in the browser. Red test: no red test: needs prices set by the admin; not written.
