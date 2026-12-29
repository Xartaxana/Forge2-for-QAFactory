# BUG-14: A cart that fails to load says "Your cart is empty"

- Severity: minor: needs a server or network failure; a reload usually helps.
- Impact: the shopper thinks the chosen books are gone.
- Expected, and where it comes from: Product owner: "When the cart or the wishlist did not load, the page says so and does not call it empty."
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
A book in the cart.

## Steps
1. Make the cart list request fail (500 or cut connection; done by a test).
2. Open Cart.

## Expected
The page says the cart did not load.

## Actual
"Your cart is empty." with a short "Failed to load cart" message.

Reproduced: Fails in every full run of the suite (run4) and in the scripted look.

## Manifestations
- Server answers 500.
- Connection cut.

## Evidence
- `out/evidence/part1/p3-f-cart-500.png`
- `out/evidence/part1/p3-f-cart-cut.png`
- `out/evidence/runs/run4.txt`

## Red tests
- `npx playwright test tests/e2e/cart/cart-page.spec.ts --project=chromium --retries=0 -g "a cart that did not load is not called empty"`

## Looked around
The wishlist has the same symptom from its own code (separate report).

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
