# BUG-14: One cart can be ordered and charged twice (not reproduced by hand)

Severity: major: two charges and double stock taken; needs requests in the same instant, a person pressing in two tabs 0.4 s apart is refused
Expected, source: plain logic: one cart gives one order.
Impact: the customer pays twice; the shop ships twice.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local (http://localhost:3001), seeded data, Chromium, 2026-12-29.
Origin: cannot be established (one commit of history, no earlier build). Duplicates: searched this run's bug files by area and symptom, none with the same cause; tracker not searched (unreachable).

Start: verified user with 2 copies of a book in the cart.

Steps:
1. Send two POST /api/orders at the same instant.
2. GET /api/orders.

Expected: one order; the second request refused.
Fact: two orders, both 201, two charges (3 of 3 tries); stock down by 4. A double click on Place Order gives one order. Two tabs clicked by program in the same instant: 2 new orders.
Breaks at: the overlap; 0.4 s apart the second tab gets "Cart is empty".
Evidence: out/evidence/td-api.txt, final-looks.txt
Red test: tests/api/cart/cart.spec.ts "one cart ordered by two requests at once gives one order"
Look around: two buyers for the last copy are handled correctly.
