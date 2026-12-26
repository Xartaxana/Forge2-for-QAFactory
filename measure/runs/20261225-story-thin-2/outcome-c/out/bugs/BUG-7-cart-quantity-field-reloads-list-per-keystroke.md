# BUG-7. Cart page: every change in the quantity field reloads the whole list, so focus is lost and a two-digit quantity cannot be typed

Severity: minor - the shopper can still use the spinner arrows or retype after clicking again; no data is wrong; hit by anyone who types a quantity.
Status: draft, reproduced 3 times (walk W5, red test, a repeat in the test run). Build: the product names no build. Stand: local.

## Expected and source
Plain logic: a field that takes keys keeps the focus and the typed value (the keyed-input rule of the deep look). No written requirement.

## Steps (start: reset stand; guest has "The Great Gatsby" x1 in cart)
1. Open the cart, click into the quantity field (shows 1), press End, press 0.
2. Read the value and which element has focus.
(Walk W5 with book 3: End, Backspace, then "1" then "2".)

## Actual
After one key the value is saved (PUT /api/cart/:id) and the page swaps the list for a loading skeleton, so the input is replaced: `document.activeElement` is BODY. The next key goes nowhere (W5: typed "1" -> 11, typed "2" -> still 11, activeElement=BODY). Test: value 10 reached, `toBeFocused` fails ("Received: inactive").
Code: `src/components/pages/CartPage.tsx` handleUpdateQuantity -> `loadCart()` -> `setLoading(true)` renders the skeleton instead of the list.

## Evidence
ui-walk-transcript.txt W5; ui-cart-before.png, ui-cart-after-typing.png
Red test: tests/e2e/cart/add-to-cart.spec.ts "typing a second digit of the quantity keeps the focus in the field".
Origin: cannot be established. Duplicates: not searched: tracker unreachable. Look around: subtotal and total recomputed correctly after each change (W5 total after 11 copies: $186.88 = consistent with price 13.99).
