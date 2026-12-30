# BUG-24: A guest who registers on the way to checkout lands on the catalog after signing in

- Severity: low (the product owner's severity).
- Impact: a new customer has to find the way back to checkout; the cart is kept.
- Expected, and where it comes from: Product owner: "A guest who was on the way to checkout comes back to checkout after signing in, also when they had to register first. A bug of low severity."
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
Guest with a book in the cart.

## Steps
1. Cart, Proceed to Checkout (the address is /login?callbackUrl=/checkout).
2. Register here; register.
3. Sign in.

## Expected
Checkout opens.

## Actual
Registration leads to /login without callbackUrl; after sign-in the catalog (/) opens. Cart badge 1.

## Evidence
- `out/evidence/part2/r1.txt`
- `out/evidence/part2/r1-reg-after-signin.png`
- `out/evidence/runs/run7.txt`

## Red tests
- `npx playwright test tests/e2e/cart/cart-sign-in.spec.ts --project=chromium --retries=0 -g "registers on the way from checkout"`

## Looked around
Sign-in without registration returns to checkout (correct).

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
