# BUG-25: A deleted book leaves the cart without telling which one

Severity: minor: a book leaves the cart unnoticed, only after an admin deletion; the owner chose the "minor bug" answer
Expected, source: product owner's answer r-xxxxxxxx/1: "a deleted book may leave the cart, but the shopper must be told which one".
Impact: the shopper may order without a book they meant to buy.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local (http://localhost:3001), seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no person, no second stand); made to happen twice, by two stages, by a program.
Origin: cannot be established (no earlier build). Duplicates: compared with the bug files of this request by area and cause; tracker not searched (unreachable).

Start: guest with a book in the cart.

Steps:
1. An admin deletes the book.
2. Open Cart.

Expected: a notice naming the removed book.
Fact: the book is gone; no notice (an otherwise empty cart says "Your cart is empty").
Breaks at: step 2.
Evidence: out/evidence/bug-25.png, ui-walk-2.txt (## deleted), tests-item13-6-rules.txt
Also seen (out/evidence/owner-rules-looks.txt, look-25.png): signed in with two books, one deleted: the other stays, nothing names the deleted one.
Red test: tests/e2e/cart/cart-rules.spec.ts "the shopper is told which book was removed from the cart by deletion"
Look around: Deletion of an ordered book is refused (409).
Code place: CartItem is removed by cascade (prisma/schema.prisma) and nothing records it.
