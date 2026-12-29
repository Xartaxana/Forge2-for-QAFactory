# The cart page does not warn when stock falls below the quantity in the cart

- Severity: minor: the owner's own grade; checkout still refuses the order.
- Impact: the shopper learns only at checkout that the books are not there.
- Requirement: Owner: "the cart page should warn the shopper. If it does not, that is a minor bug."
- Expectation from: owner answer (question 1, 5): a missing warning is a minor bug
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: searched this work's 19 drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
3 copies of a book in the cart.

## Steps
1. Put 3 copies into the cart
2. As admin lower the stock to 1 or 0
3. Open the cart page

## Expected
A warning about that book.

## Actual
The line looks normal, subtotal and total included.

## Breaks at
stock lowered below the cart quantity.

## Cause (from reading the code)
Code reading (CartPage.tsx has no stock check).

## Looked around
Checkout refuses and names the book, as it should; its order summary then stays as empty placeholders (open question).

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/cart_page.spec.ts --project=chromium --retries=0 -g "warns when stock falls"` (tests/e2e/cart/cart_page.spec.ts "cart page warns when stock falls below the cart" (stock 1, 0))

## Evidence
- out/evidence/run-full.txt
- out/evidence/p1-cart-stock-short.png
