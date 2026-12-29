# BUG-27: On phone and tablet widths the pop-up covers the cart link and its counter

Severity: minor: the cart link is hidden for a few seconds and the message can be closed; severity set by the product owner
Expected, source: product owner's answer r-xxxxxxxx/1: "a notification must not cover the cart link and its counter, on a phone screen too".
Impact: the shopper cannot see the counter or open the cart while the message is up.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local (http://localhost:3001), seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no person, no second stand); made to happen twice, by two stages, by a program.
Origin: cannot be established (no earlier build). Duplicates: compared with the bug files of this request by area and cause; tracker not searched (unreachable).

Start: guest, window 375 x 700.

Steps:
1. Open a book page.
2. Press Add to Cart.

Expected: the cart link stays visible.
Fact: the message (x 16-359, y 16-69) lies over the cart link (x 249-313, y 0-64).
Breaks at: step 2.
Evidence: out/evidence/bug-27.png, owner-rules-evidence.txt (## BUG-27), tests-item13-6-rules.txt
Also seen (out/evidence/owner-rules-looks.txt, look-27-320.png): covered at 320, 375 (signed in), 414, 640 and 768 px; not at 1366 px.
Red test: tests/e2e/cart/cart-rules.spec.ts "on a phone the pop-up does not cover the cart link"
Look around: At 1280 px the message does not reach the cart link. A real phone was not used.
Code place: AppProviders.tsx: Toaster position="top-center".
