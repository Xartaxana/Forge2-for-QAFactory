# The cart page reloads itself on every change: a typed quantity is saved wrong, the page jumps to the top and focus is lost

Severity: major (a main function of the cart stores a wrong quantity; typing is everyday use; the arrows work as a workaround)
Impact: The shopper orders another quantity than they typed.
Expected, and its source: Cart quantity is saved as set (openapi PUT /api/cart/{id}); plain logic: what is typed is what is saved.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
A cart line with quantity 2, stock 15.

## Steps
1. Click the quantity, select all, type 12.
Second path: select all, Backspace, type 3.

## Actual
Typing 12: the page reloads after the "1", focus is lost, 1 is stored. Clearing then typing 3: "Valid quantity is required", then "23" is sent and refused; the line stays 2.

## Other symptoms of the same cause
- Scrolled to the last of 6 lines (1366x768), one ArrowUp on its quantity saves 3, but the page jumps to the top (scroll 856 to 0) and focus is lost.
- Remove on the last line jumps to the top the same way (856 to 0).

## Evidence
- `out/evidence/walk/walk-repair.txt` ("scroll and focus"), `out/evidence/walk/bug11-after-arrow.png`
- `out/evidence/look/t05-typing.txt`
- `out/evidence/look/t05-cartpage.txt`
- last run of the tests: `out/evidence/runs/item13-11.txt`

## Red test
`tests/e2e/cart/cart_quantity.spec.ts`: `npx playwright test tests/e2e/cart/cart_quantity.spec.ts --project=chromium --workers=1 --retries=0 -g "two-digit quantity|cleared and retyped"`

## Cause
CartPage.tsx saves on every keystroke and replaces the page with a loading skeleton after each save.

## Around it
Arrows save the right value, but each press throws the shopper back to the top of the page, so they are no clean workaround: the shopper has to scroll back after every change. No test asserts the jump; it rests on the walk above.

Duplicates: searched only among these drafts; the tracker is not reachable.
