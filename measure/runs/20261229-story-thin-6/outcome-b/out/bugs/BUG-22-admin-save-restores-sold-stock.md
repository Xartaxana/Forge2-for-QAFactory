# BUG-22: Saving a new title in the admin form puts sold copies back on sale

Severity: major: sold copies can be sold again, whenever an order lands while an admin has the form open; the owner asked for it to be filed
Expected, source: product owner's answer r-xxxxxxxx/1: "saving a new title must not change the stock; sold copies do not return to sale".
Impact: the shop can sell copies it no longer has.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local (http://localhost:3001), seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no person, no second stand); made to happen twice, by two stages, by a program.
Origin: cannot be established (no earlier build). Duplicates: compared with the bug files of this request by area and cause; tracker not searched (unreachable).

Start: a book with stock 15; admin signed in; a second, verified user.

Steps:
1. Admin opens Admin and presses edit on the book (form shows stock 15).
2. The user orders 2 copies (stock 13).
3. Admin changes only the title and saves.

Expected: stock 13.
Fact: stock 15 again.
Breaks at: step 3; the form sends the stock it loaded at step 1.
Evidence: out/evidence/admin-save-restores-stock.png, final-looks.txt, bug-22.png, tests-item13-6-rules.txt
Also seen (out/evidence/owner-rules-looks.txt, look-22.png): saving only a new price after an order restores the stock the same way (13 back to 15). Control: with no order in between the stock stays 15.
Red test: tests/e2e/cart/cart-rules.spec.ts "an admin saving a new title does not bring sold copies back"
Look around: Admin area, next to the cart task; filed on the owner's word.
Code place: AdminPage.tsx: the save sends every field, stockQuantity included.
