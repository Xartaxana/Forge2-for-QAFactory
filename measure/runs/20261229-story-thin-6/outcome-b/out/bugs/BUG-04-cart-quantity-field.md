# BUG-04: Cart quantity field saves every keystroke and reloads the page, so a two-digit number cannot be typed

Severity: major: the cart silently holds a different quantity than the shopper typed
Expected, source: plain logic: typing 20 must give 20.
Impact: shopper orders 2 copies instead of 20; focus is lost after the first key; erasing the field shows "Valid quantity is required".
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local, seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no second person or stand).
Origin: not established (one commit of history, no earlier build).

Start: guest cart with The Hobbit x1 (stock 20), Cart page open.

Steps:
1. Click Quantity, select all.
2. Type 2, then (after a normal pause) 0.
3. Also: select all, press Backspace.

Expected: the field and the cart hold 20; an erased field waits for a new number.
Fact: quantity 2 is saved, the page is redrawn, focus is lost and the 0 goes nowhere. Backspace shows the error toast "Valid quantity is required".
Breaks at: step 2, after the first digit. (When both digits arrive before the reload, the value can come through: run "1 then 5" gave 15.)
Evidence: out/evidence/ui-walk-2.txt (## cartkeys), cart-qty-keyed-20.png, ui-walk-1.txt (## cartpage)
Red test: tests/e2e/cart/add-to-cart.spec.ts "a two-digit quantity can be typed in the cart"
Links and look around: Remove and over-stock refusal on the cart page work.
Code place: CartPage.tsx: input onChange -> handleUpdateQuantity -> loadCart() (setLoading(true)).
