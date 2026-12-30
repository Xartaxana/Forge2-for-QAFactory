# BUG-20: First-time guest on a slow connection loses a book added right after the page opens

Severity: minor: only on a first visit, two books clicked before the first cart answers return; the width of that window on a real network was not measured
Expected, source: plain logic: both books reported as added are in the cart.
Impact: the shopper is told "Book added to cart" twice and has one book.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local (http://localhost:3001), seeded data, Chromium, 2026-12-29.
Origin: cannot be established (one commit of history, no earlier build). Duplicates: searched this run's bug files by area and symptom, none with the same cause; tracker not searched (unreachable).

Start: a browser with no cookies; network latency 800 ms (browser emulation).

Steps:
1. Open Home.
2. Press Add to Cart on two different books, 0.3 s apart.
3. Open the cart.

Expected: two books.
Fact: one book (3 of 3). Without added latency: two (1 run). By API, two adds with no cookie create two sessions and lose one book (10 of 10).
Breaks at: having no cart cookie yet.
Evidence: out/evidence/first-visit-ui.txt, first-visit-two-adds.png, concurrency.txt (C4)
Red test: no red test: depends on emulated latency and page-load timing.
Look around: with a cookie already set, 10 of 10 kept both.
