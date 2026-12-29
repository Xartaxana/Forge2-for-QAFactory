# BUG-11: A very large id answers 500 on cart, wishlist and order calls (hand-made request only)

Severity: minor: only a hand-made request reaches it; nothing is changed
Expected, source: API description: errors for this call are 400 or 404 (/api/openapi).
Impact: server error noise; no user harm.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local, seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no second person or stand).
Origin: not established (one commit of history, no earlier build).

Start: any client (program only).

Steps:
1. POST /api/cart {"bookId":99999999999,"quantity":1}.

2. The same with id 2147483648 on PUT and DELETE /api/cart/{id}, wishlist add and delete, reading and cancelling an order (out/evidence/api-contract.txt, A4 and A7).

Expected: 400 or 404.
Fact: 500 {"code":"INTERNAL_ERROR"}.
Breaks at: the size of the id; 9999 gives 404.
Evidence: out/evidence/api-probe.txt
Red test: no red test: hand-made input only, listed here.
Links and look around: Other wrong values are refused with 400.
Code place: lib/validation/schemas.ts addToCartSchema.bookId has no upper bound.
