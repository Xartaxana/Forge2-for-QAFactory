# BUG-8. Cart page: erasing the quantity field shows "Valid quantity is required" and the field snaps back to the old number

Severity: minor - cosmetic/confusing, nothing saved wrongly; hit whenever a person clears the field to type a new number.
Status: draft, reproduced 3 times (walk W5, debug run, red test). Build: the product names no build. Stand: local.

## Expected and source
Plain logic: an empty field while typing is not an error and no request should be sent; the page's own guard `if (quantity < 1) return` is meant to stop invalid values. No written requirement.

## Steps (start: reset stand; guest cart with one line, quantity 1)
1. Open the cart, click the quantity field, press End, press Backspace.

## Actual
Toast "Valid quantity is required" (red) and the field shows 1 again. Request seen: `PUT /api/cart/12 {"quantity":null}` -> 400 `{"error":"Valid quantity is required","code":"VALIDATION_ERROR"}`.
Code: CartPage.tsx `handleUpdateQuantity(item.id, parseInt(e.target.value))` - parseInt('') is NaN and `NaN < 1` is false, so the request goes out.
(Different root cause from BUG-7: BUG-7 is the reload, this is the missing NaN guard.)

## Evidence
ui-walk-transcript.txt W5; request/response from the debug run (REQ PUT /api/cart/12 {"quantity":null}, RES 400).
Red test: tests/e2e/cart/add-to-cart.spec.ts "erasing the quantity does not show a validation error toast".
Origin: cannot be established. Duplicates: not searched: tracker unreachable.
