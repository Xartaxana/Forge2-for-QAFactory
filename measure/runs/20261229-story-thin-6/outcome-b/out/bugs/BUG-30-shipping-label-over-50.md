# BUG-30: The label says "Free over $50.00" while shipping is free from exactly $50.00

Severity: minor: wording only, the charge is right; severity set by the product owner
Expected, source: product owner's answer r-xxxxxxxx/1: "free shipping from exactly $50.00 is right; the words 'Free over $50.00' are inaccurate".
Impact: a shopper with exactly $50.00 may add a book they do not need.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local (http://localhost:3001), seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no person, no second stand); made to happen twice, by two stages, by a program.
Origin: cannot be established (no earlier build). Duplicates: compared with the bug files of this request by area and cause; tracker not searched (unreachable).

Start: signed in, cart worth $50.00 (4 x $12.50).

Steps:
1. Open Checkout.

Expected: the label says free from $50.00.
Fact: "Free over $50.00"; shipping shows Free.
Breaks at: step 1.
Evidence: out/evidence/bug-30.png, tests-item13-6-rules.txt
Red test: tests/e2e/cart/cart-rules.spec.ts "shipping is free from $50.00 and the label says so"
Look around: an order at exactly $50.00 was charged $0 shipping; $49.99 pays $4.99; with SAVE5, $52 (47 after discount) pays shipping and $55 (50) does not (out/evidence/owner-rules-looks.txt). All correct; only the label is wrong.
Code place: CheckoutPage.tsx line 304: "Free over {…}".
