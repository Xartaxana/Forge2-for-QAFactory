# BUG-15: Order is charged a total the checkout never showed

Severity: major: money is taken that the customer did not see; needs the cart or a price to change while checkout is open
Expected, source: plain logic: charge what was shown, or refuse and show the new total; story XPANBFLFA-44 "Validate price sync with backend".
Impact: the customer pays more than agreed, with no notice.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local (http://localhost:3001), seeded data, Chromium, 2026-12-29.
Origin: cannot be established (one commit of history, no earlier build). Duplicates: searched this run's bug files by area and symptom, none with the same cause; tracker not searched (unreachable).

Start: verified user, one $20 book in the cart, Checkout open (total $26.59).

Steps:
1. In a second tab set the quantity to 4 (or add another book; or an admin raises the price).
2. In the first tab fill the form and press Place Order.

Expected: the order is $26.59, or it is refused and the new total shown.
Fact: order of $86.40. With another book added: $15.79 shown, $118.80 ordered; with the price raised by the admin: $15.79 shown, $97.20 ordered.
Breaks at: step 1; without a change the charge matches the screen.
Evidence: out/evidence/p4.txt, p1.txt, charge-before.png, charge-after-order.png
Red test: tests/e2e/cart/add-to-cart.spec.ts "the order is never charged a total the checkout did not show"
Look around: declined and timed-out cards keep the cart and stock.
