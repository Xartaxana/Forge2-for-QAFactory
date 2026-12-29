# BUG-13: Cart merge sent twice at once removes the guest book from both carts (not reproduced by hand)

Severity: major: the book is permanently lost while both calls answer success; only overlapping requests (a retry, an API client) reach it
Expected, source: plain logic and the API description "Move the guest cart into the signed-in user cart" (/api/openapi).
Impact: the shopper loses the books they chose.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local (http://localhost:3001), seeded data, Chromium, 2026-12-29.
Origin: cannot be established (one commit of history, no earlier build). Duplicates: searched this run's bug files by area and symptom, none with the same cause; tracker not searched (unreachable).

Start: account cart empty; a guest with 2 copies of a book who has just signed in (API).

Steps:
1. Send POST /api/cart/merge twice at the same instant.
2. GET /api/cart.

Expected: 2 copies in the account cart.
Fact: both calls 200 {"merged":1}; the book is in neither cart (5 of 20 sent at once, 1 of 10 at 5 ms apart, 0 of 15 at 30 ms or more). With the book already in the account cart the second call answers 404, which the API description does not list.
Breaks at: the overlap; sequential calls are right. Two browser tabs signing in together: 5 tries, no loss, so not reproduced by hand.
Evidence: out/evidence/api-merge-twice.txt, api-contract.txt (A9), final-looks.txt
Red test: tests/api/cart/cart.spec.ts "a merge sent twice at once keeps the guest book" (up to 20 tries)
Look around: sign-in form calls merge once and disables its button.
Code place: cartService.mergeGuestCart (cause inferred, not proven)
