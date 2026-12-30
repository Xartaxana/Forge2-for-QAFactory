# BUG-15: A wishlist that fails to load says "Nothing saved yet"

- Severity: minor: needs a server or network failure; a reload usually helps.
- Impact: the shopper thinks saved books are gone.
- Expected, and where it comes from: Product owner: "When the cart or the wishlist did not load, the page says so and does not call it empty."
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
A book in the wishlist.

## Steps
1. Make the wishlist request fail (500 or cut connection; done by a test).
2. Open Wishlist.

## Expected
The page says the wishlist did not load.

## Actual
"Nothing saved yet"; on a 500 there is no message at all.

Reproduced: Fails in every full run of the suite (run4) and in the scripted look.

## Manifestations
- Server answers 500.
- Connection cut.

## Evidence
- `out/evidence/part1/p3-f-wishlist-500.png`
- `out/evidence/part1/p3-f-wishlist-cut.png`
- `out/evidence/runs/run4.txt`

## Red tests
- `npx playwright test tests/e2e/cart/cart-page.spec.ts --project=chromium --retries=0 -g "a wishlist that did not load is not called empty"`

## Looked around
The cart page has the same symptom from its own code (separate report).

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
