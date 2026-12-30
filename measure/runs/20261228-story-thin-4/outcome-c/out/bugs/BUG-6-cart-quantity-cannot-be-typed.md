# BUG-6: Cart page reloads on every keystroke: a two-digit quantity cannot be typed and a wrong one is saved

- Requirement / expectation: Plain logic: a field takes what is typed; the cart holds the quantity the shopper entered.
- Severity: major: the cart silently holds a wrong quantity; anyone typing 10 or more meets it (the arrow buttons are a workaround)
- Impact: The shopper wants 10 copies and the cart keeps 1.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: a book with stock 15+, quantity 2 in the cart.

## Steps
1. Open Cart.
2. Select the quantity and type 10, at a normal pace.

## Expected
Quantity 10.

## Actual
After '1' the page is replaced by the loading skeleton, focus is lost, '0' goes nowhere; the cart holds 1. No message.

## Evidence
out/evidence/walk2.txt, out/evidence/cart-qty-typed-10.png, out/evidence/walk.txt ('focused? false')

## Red test
`tests/e2e/cart/add-to-cart.spec.ts` — `npx playwright test tests/e2e/cart/add-to-cart.spec.ts -g "two digit quantity" --project chromium`

## Duplicates and links
Duplicates: the other bugs of this run have different causes; the project's tracker was not searched (not reachable).

## Look around
Typing above stock shows 'Only 15 in stock' and keeps the old value. Remove works.

Also: on a long cart ArrowUp in the last line's quantity swaps the page for the loading skeleton and jumps to the top, so the arrows are not a clean way round (out/evidence/m11-after-qty.png); erasing the quantity shows "Valid quantity is required" before anything is typed (out/evidence/ui10.txt). Seen in WebKit too: typing 10 saves 1 (out/evidence/probe-webkit.txt).

Also against the owner's rule that a quantity outside the range is refused and nothing changes: typing 1.5 over a 2 saves 1 with no message; typing -1 leaves 2 but shows "Only 9 in stock" and "Valid quantity is required" (out/evidence/check-look.txt, check-cart-type-1.5.png, check-cart-type--1.png).

Status: draft, not filed; seen only by this run.
