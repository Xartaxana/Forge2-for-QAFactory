# BUG-23: The cart page gives no warning when stock is below the quantity in the cart

Severity: minor: nothing is lost, checkout still refuses; severity set by the product owner
Expected, source: product owner's answer r-xxxxxxxx/1: "when stock becomes less than what is in the cart, the cart page must warn the shopper" (minor).
Impact: the shopper learns of it only at checkout.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local (http://localhost:3001), seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no person, no second stand); made to happen twice, by two stages, by a program.
Origin: cannot be established (no earlier build). Duplicates: compared with the bug files of this request by area and cause; tracker not searched (unreachable).

Start: guest with 3 copies of a book in the cart.

Steps:
1. An admin lowers the stock to 1 (or 0).
2. Open Cart.

Expected: a warning on the cart page.
Fact: 3 copies, full subtotal, Proceed to Checkout, no word about stock.
Breaks at: step 2.
Evidence: out/evidence/bug-23 text in owner-rules-evidence.txt (## BUG-23), cart-stock-zero.png, tests-item13-6-rules.txt
Also seen (out/evidence/owner-rules-looks.txt, look-23.png): signed in, stock 1 and stock 0 give no warning. Control: stock 3 with 3 in the cart, no warning is due.
Red test: tests/e2e/cart/cart-rules.spec.ts "the cart warns when stock falls below the quantity in it"
Look around: The refusal at checkout is correct per the owner; its empty summary is BUG-10.
Code place: CartPage.tsx does not compare quantity with book.stockQuantity.
