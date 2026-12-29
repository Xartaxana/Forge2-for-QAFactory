# BUG-18: Order with a total above about $21 million answers 500 (not tried by hand)

Severity: minor: needs extreme admin data (price 100000 and 214 or more copies)
Expected, source: plain logic: the order is placed or refused with a reason; price 100000 is allowed by the product.
Impact: such an order cannot be placed; whether money is taken and returned was not checked.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local (http://localhost:3001), seeded data, Chromium, 2026-12-29.
Origin: cannot be established (one commit of history, no earlier build). Duplicates: searched this run's bug files by area and symptom, none with the same cause; tracker not searched (unreachable).

Start: a book priced 100000 with stock 999, verified user.

Steps:
1. Put 214 copies in the cart.
2. POST /api/orders.

Expected: an order or a reasoned refusal.
Fact: cart and quote work ($23.1 million), the order answers 500 and the cart is kept.
Breaks at: 213 copies or fewer was not isolated; not established.
Evidence: out/evidence/td-api.txt
Red test: no red test: extreme data.
Look around: 214, 215 and 999 copies tried.
