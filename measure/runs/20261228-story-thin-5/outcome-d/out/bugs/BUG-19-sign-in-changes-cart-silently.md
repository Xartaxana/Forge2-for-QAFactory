# BUG-19: Sign-in lowers quantities or removes sold-out books without saying so

- Severity: low: the product owner rated a silent change low; needs stock to drop before sign-in.
- Impact: the shopper orders fewer books than chosen without noticing.
- Expected, and where it comes from: Product owner: "the shopper must learn that the cart was changed: a silent change is a bug of low severity".
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
Guest cart with 3 copies; then the stock becomes 2 (or 0).

## Steps
1. Sign in.
2. Open Cart.

## Expected
The shopper is told what changed.

## Actual
Only "Successfully logged in!"; the cart shows 2 copies, or is empty.

Reproduced: Fails in every full run of the suite (run4) and in the scripted look.

## Manifestations
- Lowered quantity.
- Sold-out book removed.

## Evidence
- `out/evidence/part1/p2-merge-M5.png`
- `out/evidence/part1/p2-merge-M6.png`
- `out/evidence/runs/run4.txt`

## Red tests
- `npx playwright test tests/e2e/cart/cart-sign-in.spec.ts --project=chromium --retries=0 -g "sign-in tells the shopper about"`

## Looked around
The quantities themselves are right.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
