# BUG-07: When the cart cannot be loaded the page says "Your cart is empty"

Severity: minor: only during a server failure; a toast also says the load failed
Expected, source: plain logic: a failure must not be shown as an empty cart.
Impact: the shopper believes their cart was lost and may rebuild it, doubling items.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local, seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no second person or stand).
Origin: not established (one commit of history, no earlier build).

Start: guest with an item in the cart; the cart request made to answer 500 (program-injected).

Steps:
1. Open /cart while GET /api/cart fails.

Expected: an error state; no claim that the cart is empty.
Fact: toast "Failed to load cart" and the body "Your cart is empty. 0 items".
Breaks at: the failing request.
Evidence: out/evidence/ui-walk-1.txt (## fail), cart-get-500.png
Also: when only one GET /api/books/{id} answers 500, the whole cart page is replaced by "Something went wrong", with no remove or checkout (out/evidence/cart-one-book-500.png, p1.txt). Same cause (response status not checked). No test for this form.
Red test: tests/e2e/cart/add-to-cart.spec.ts "a cart that failed to load is not shown as empty"
Links and look around: Failed add and failed remove do show a message.
Code place: CartPage.tsx loadCart: status not checked.
