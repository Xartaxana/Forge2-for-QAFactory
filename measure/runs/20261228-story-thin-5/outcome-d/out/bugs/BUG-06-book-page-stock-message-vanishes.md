# BUG-06: Book page: the "not enough stock" message disappears in half a second

- Severity: major: happens on every stock refusal on this page; the shopper sees the button do nothing.
- Impact: the shopper does not learn why the book was not added and can believe it was.
- Expected, and where it comes from: Product owner: a failed addition does not look like success; the shopper sees the reason, and the message stays long enough to be read.
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
A book with stock 1, one copy already in the cart.

## Steps
1. Open the book page.
2. Press Add to Cart and watch.

## Expected
The reason stays readable (at least 3 s).

## Actual
The message is gone after about 0.5 to 0.9 s.

Reproduced: Fails in every full run of the suite (run4) and in the scripted look.

## Manifestations
- The same dismissal closes other messages too: on a double click with one copy in stock the first success message disappears.

## Evidence
- `out/evidence/part1/p1-qty6-150ms.png`
- `out/evidence/part1/p1-qty6-1350ms.png`
- `out/evidence/part1/p9-stock1-page.png`
- `out/evidence/runs/run4.txt`

## Red tests
- `npx playwright test tests/e2e/cart/add-refused.spec.ts --project=chromium --retries=0 -g "a stock refusal stays readable: book page"`

## Looked around
On the card and in the wishlist the same message stays.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
