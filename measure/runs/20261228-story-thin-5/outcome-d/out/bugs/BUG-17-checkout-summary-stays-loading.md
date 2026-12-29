# BUG-17: After a refusal the checkout order summary stays in a loading state

- Severity: minor: every refused checkout; the cart page is still reachable.
- Impact: once the short message is gone nothing on the page says why there is no total, and Place Order stays enabled.
- Expected, and where it comes from: product owner's answer: "After a refusal at checkout the page must show the sum of the order again or say that it could not be loaded; it must not stay loading."
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
Signed in, a cart quantity above the current stock.

## Steps
1. Open the checkout page.
2. Wait 10 s.

## Expected
The summary stops loading and says why.

## Actual
Grey loading bars stay; Place Order stays enabled.

Reproduced: Fails in every full run of the suite (run4) and in the scripted look.

## Manifestations
- A refused total (short stock).
- A failed request for the total (the server answers 500, put in by the browser): the same loading bars (this report reads the answer as covering it). `-g "a quote that fails"`, `out/evidence/part3/500-checkout-quote.png`, `out/evidence/runs/run11.txt`.

## Evidence
- `out/evidence/part1/p7-k10-10s.png`
- `out/evidence/part1/p7-checkout-after-refusal.txt`
- `out/evidence/runs/run4.txt`

## Red tests
- `npx playwright test tests/e2e/cart/cart-checkout.spec.ts --project=chromium --retries=0 -g "checkout with a short cart says what to fix and stops loading"`

## Looked around
The same test also shows the missing book and count (separate report).

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
