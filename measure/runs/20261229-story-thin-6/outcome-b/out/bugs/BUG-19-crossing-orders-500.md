# BUG-19: Two buyers ordering the same two books at once: one gets "Internal server error" (not reproduced by hand)

Severity: minor: the cart is kept and the buyer can press again (the retry itself was not tried); needs two orders in the same instant
Expected, source: plain logic: both orders succeed when stock is sufficient.
Impact: one buyer sees a server error at payment.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local (http://localhost:3001), seeded data, Chromium, 2026-12-29.
Origin: cannot be established (one commit of history, no earlier build). Duplicates: searched this run's bug files by area and symptom, none with the same cause; tracker not searched (unreachable).

Start: two verified users, books A and B with stock 50; user 1 added A then B, user 2 added B then A.

Steps:
1. Both send POST /api/orders at the same instant.

Expected: two orders.
Fact: 9 of 10 pairs: one buyer gets 500; with both carts in the same order, 10 of 10 succeed. From the code the failed buyer is charged and refunded; neither was observed.
Breaks at: the opposite order of adding.
Evidence: out/evidence/concurrency.txt (C1)
Red test: no red test: left out, timing-dependent with two users.
Look around: 6 buyers for 3 copies gave exactly 3 orders.
Code place: likely a database deadlock (inferred)
