# BUG-18: The checkout page does not list the books being ordered

- Severity: minor: every checkout; the cart page one click back lists them.
- Impact: the shopper pays without seeing what is in the order.
- Expected, and where it comes from: The check approved by the product owner: "The checkout page lists the same books and quantities as the cart".
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
Signed in, two books in the cart.

## Steps
1. Open the checkout page.

## Expected
Both books with their quantities.

## Actual
Only Subtotal, Shipping, Tax, Total.

Reproduced: Fails in every full run of the suite (run4) and in the scripted look.

## Evidence
- `out/evidence/part1/p4-checkout.png`
- `out/evidence/runs/run4.txt`

## Red tests
- `npx playwright test tests/e2e/cart/cart-checkout.spec.ts --project=chromium --retries=0 -g "checkout lists the books and quantities of the cart"`

## Looked around
Order lines made by the API match the cart.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
