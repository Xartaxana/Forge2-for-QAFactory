# BUG-17: An order of only free books fails with "Internal server error"

Severity: minor: only when an admin has priced a book at 0 and the cart holds nothing else
Expected, source: plain logic: the order is placed, or refused with a reason; the product accepts price 0.
Impact: the free book cannot be obtained.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local (http://localhost:3001), seeded data, Chromium, 2026-12-29.
Origin: cannot be established (one commit of history, no earlier build). Duplicates: searched this run's bug files by area and symptom, none with the same cause; tracker not searched (unreachable).

Start: a book priced $0 (admin), verified user.

Steps:
1. Add only that book to the cart.
2. Open Checkout, fill the form, press Place Order.

Expected: an order, or an explanation.
Fact: the quote total is 0; the order answers 500, the page says "Internal server error".
Breaks at: the $0 total; a free book together with a paid one orders fine.
Evidence: out/evidence/td-repeat.txt, td-free-book-order.png
Red test: no red test: extreme data, left out of the suite.
Look around: Standard and Express both tried.
