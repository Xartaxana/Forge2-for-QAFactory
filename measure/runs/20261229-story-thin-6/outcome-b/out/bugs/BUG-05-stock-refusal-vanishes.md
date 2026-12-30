# BUG-05: "Not enough stock" message on the book page disappears in under a second

Severity: major: the only explanation why nothing was added is gone before it can be read
Expected, source: plain logic; the app keeps its other error messages 4 s.
Impact: the shopper presses Add to Cart and seemingly nothing happens.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local, seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no second person or stand).
Origin: not established (one commit of history, no earlier build).

Start: guest, /books/12 "Last Copy" (stock 1).

Steps:
1. Press Add to Cart (added).
2. Wait, press Add to Cart again.

Expected: "Only 1 in stock and 1 already in your cart" stays long enough to read.
Fact: visible at 725 ms, gone at 833 ms after the click.
Breaks at: step 2; the same refusal on the wishlist page stays.
Evidence: out/evidence/ui-walk-1.txt (## detailtoast), insufficient-toast-early.png, insufficient-toast-after-1500ms.png
Red test: tests/e2e/cart/add-to-cart.spec.ts "the not-enough-stock message stays long enough to be read"
Links and look around: Out-of-stock books have a disabled button.
Code place: BookDetailPage.tsx: `if (data?.code === 'INSUFFICIENT_STOCK') window.setTimeout(() => toast.dismiss(), 500)`
