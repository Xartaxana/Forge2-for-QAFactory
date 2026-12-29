# BUG-16: A book added or a quantity changed while the order is in flight disappears (not reproduced by hand)

Severity: minor: one cart change is lost, only inside the fraction of a second while an order is being placed, from another tab or device
Expected, source: plain logic: an accepted change stays in the cart or goes into the order.
Impact: the shopper is told the change succeeded and it is in neither the order nor the cart.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local (http://localhost:3001), seeded data, Chromium, 2026-12-29.
Origin: cannot be established (one commit of history, no earlier build). Duplicates: searched this run's bug files by area and symptom, none with the same cause; tracker not searched (unreachable).

Start: verified user with one book in the cart.

Steps:
1. Send POST /api/orders.
2. Within a few ms send an add of a second book (or PUT quantity 3).

Expected: the second book (or quantity) stays in the cart or is in the order.
Fact: the add answers 201, the order holds only the first book, the cart is emptied (1 of 3, then 1 of 10 tries); the quantity change answers 200 and is lost (1 of 6).
Breaks at: the overlap.
Evidence: out/evidence/td-repeat.txt, concurrency.txt (C5)
Red test: no red test: the window is narrow, a test would pass most runs on the broken product.
Look around: covered by two separate checks (add and quantity change).
