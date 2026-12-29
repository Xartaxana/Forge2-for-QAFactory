# BUG-10: Checkout with more copies in the cart than are in stock shows a loading placeholder for ever instead of the order summary

Severity: major: checkout is stuck with no amount and no lasting explanation; the message does not say how many are left
Expected, source: plain logic: the page says what is wrong and how to fix it.
Impact: the customer cannot see the price or learn what to change.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local, seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no second person or stand).
Origin: not established (one commit of history, no earlier build).

Start: signed-in user with 1984 x5 in the cart; an admin then lowers its stock to 2.

Steps:
1. Open Checkout.

Expected: a lasting message naming the book and the available number.
Fact: toast "Insufficient stock for book: 1984" for 4 s; Order Summary stays as grey placeholders; Place Order stays enabled.
Breaks at: step 1; with enough stock the summary loads.
Evidence: out/evidence/checkout-over-stock.png, ui-walk-2.txt (## checkout)
Red test: no red test: the expected presentation is not specified.
Links and look around: The cart page gives no warning either (BUG-23).
Code place: CheckoutPage.tsx: quote failure other than empty cart leaves quote null.
Owner's answer r-xxxxxxxx/1: the refusal at checkout is correct. This bug is only about the summary that stays a placeholder.
