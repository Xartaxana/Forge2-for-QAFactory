# BUG-03: Quantity field on the book page cannot be erased and turns typing into another number

Severity: major: a shopper can add many more copies than they typed
Expected, source: plain logic: the field must hold what the shopper types, or refuse it in words.
Impact: wrong quantity added, or an unexpected "Only N in stock" refusal.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local, seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no second person or stand).
Origin: not established (one commit of history, no earlier build).

Start: guest on a book page with stock of 20 or more (for example /books/8), field shows 1.

Steps:
1. Click the Quantity field, select all.
2. Press Backspace.
3. Type 3.

Expected: the field shows 3.
Fact: after Backspace it shows 1 again; after typing 3 it shows 13. Same cause: "-2" gives 12, "1.5" gives 15, "0" is replaced by 1 without a word.
Breaks at: step 2; typing over a selection without Backspace works.
Evidence: out/evidence/ui-walk-1.txt (## detailqty), detail-qty-backspace-3.png
Red test: tests/e2e/cart/add-to-cart.spec.ts "the quantity field on the book page takes what is typed after erasing it"
Links and look around: The server refuses 0, negatives and fractions itself (api-probe.txt).
Code place: BookDetailPage.tsx: `onChange={(e) => setQuantity(Math.max(1, parseInt(e.target.value) || 1))}`
