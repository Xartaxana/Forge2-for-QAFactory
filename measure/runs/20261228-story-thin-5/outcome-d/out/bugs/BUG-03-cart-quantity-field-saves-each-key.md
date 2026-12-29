# BUG-03: Cart page: the quantity field loses focus after one digit, so typed quantities are saved wrong

- Severity: major: typing a two-digit quantity is an everyday action and a wrong quantity is saved with no message; one step below critical because the saved number stays on screen and there is a slow way round: each click in the field followed by one arrow key changes the quantity by one.
- Impact: the shopper orders and pays for another quantity than typed.
- Expected, and where it comes from: API description: "Set the quantity of a cart item"; product owner confirmed a quantity field shows the value actually used.
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
A book (stock 20) x1 in the cart, cart page open.

## Steps
1. Select the value in Quantity.
2. Type 12.

## Expected
The field keeps focus; 12 is saved.

## Actual
After "1" the list is redrawn and focus is lost; further digits go nowhere.

Reproduced: Fails in every full run of the suite (run4) and in the scripted look.

## Manifestations
- Typing 21 leaves 2.
- Typing 1000 saves 10.
- Typing 1.5 over 2 saves 1.
- The field cannot be emptied to retype.

## Evidence
- `out/evidence/part1/p3-p-over.png`
- `out/evidence/part1/p3-p-k1000.png`
- `out/evidence/part1/p3-p-clear-type5.png`
- `out/evidence/part1/p3-wishlist-lost-cartpage.txt`
- `out/evidence/runs/run4.txt`
- `out/evidence/runs/run6.txt`

## Red tests
- `npx playwright test tests/e2e/cart/cart-page.spec.ts --project=chromium --retries=0 -g "a quantity of two digits can be typed"`
- `npx playwright test tests/e2e/cart/cart-page.spec.ts --project=chromium --retries=0 -g "the quantity field refuses: fraction"`
- `npx playwright test tests/e2e/cart/cart-page.spec.ts --project=chromium --retries=0 -g "the quantity field refuses: above 999"`

## Looked around
A single digit typed over the whole value saves correctly. An arrow key saves one step and the field then loses focus, so a second arrow press does nothing until the field is clicked again. Exactly the stock (20) typed over 1 saves 2; 999 typed on a line of a 2000-stock book saves 9; emptying the field and leaving it keeps the saved value with "Valid quantity is required" (`out/evidence/part2/r2.txt`, `r3.txt`). Above stock is refused. The fraction test row passed twice in full runs out of many launches (once before a repair of the test helper): it is not reliable proof of a fix.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
