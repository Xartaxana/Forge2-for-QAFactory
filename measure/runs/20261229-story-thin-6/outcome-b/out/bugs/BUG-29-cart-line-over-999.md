# BUG-29: A cart line can hold more than 999 copies when added in parts

Severity: minor: needs more than 999 copies, an unrealistic case; severity set by the product owner
Expected, source: product owner's answer r-xxxxxxxx/1: "a cart line holds no more than 999 copies of one book, also when added in parts".
Impact: a line the cart then refuses to edit.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local (http://localhost:3001), seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no person, no second stand); made to happen twice, by two stages, by a program.
Origin: cannot be established (no earlier build). Duplicates: compared with the bug files of this request by area and cause; tracker not searched (unreachable).

Start: a book with stock 2000 (admin data).

Steps:
1. Add 999 copies.
2. Add 999 again (by API call, or by the quantity field on the book page).

Expected: the second add is refused.
Fact: 201, the line holds 1998.
Breaks at: step 2.
Evidence: out/evidence/owner-rules-evidence.txt (## BUG-29), bug-29.png, tests-item13-6-rules.txt
Also seen (out/evidence/owner-rules-looks.txt, look-29.png): 998 then 2 is accepted and gives 1000 (998 then 1 gives 999); 999 twice on the book page gives 1998 with two success messages. The red test accepts either a refusal or a line held at 999.
Red test: tests/api/cart/cart.spec.ts "a cart line never holds more than 999 copies"
Look around: A single add of 1000 is refused.
Code place: cartRules.ts fitsInStock checks stock only.
