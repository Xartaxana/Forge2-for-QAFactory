# BUG-10: Simultaneous adds of one book lose copies or answer "Already exists" (not reproduced by hand)

- Severity: minor: the cart holds fewer copies than were accepted; quick clicks by hand (60 ms apart) stayed correct, it needs requests in the same instant.
- Impact: the shopper gets fewer copies than confirmed, or an error for a valid add.
- Expected, and where it comes from: Product owner: the cart holds exactly as many copies as additions that were confirmed; simultaneous presses lose no copy and give no internal error.
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
Signed in, one copy of a book (stock 100) in the cart.

## Steps
1. Press Add to Cart for the book in several tabs at the same instant (by a program: five POST /api/cart at once).
2. Open Cart.

## Expected
Six copies; every accepted add counted.

## Actual
All five answer 201 but the line grows by 1 to 4 only.

Reproduced: Fails in every full run of the suite (run4) and in the scripted look.

## Manifestations
- Existing line: copies lost.
- New line (also a new guest): some adds answer 409 "Already exists".
- In the browser: five quick clicks on a catalog card with the add request slowed by 500 ms show five confirmations, the cart holds 3 or 4. Seen once in the latest full run (3 of 5) and 2 times in 40 repeats under load (4 of 5); 0 in 15 repeats run one at a time. Scripted clicks, not by hand. The severity above was set before this was seen.

## Evidence
- `out/evidence/part1/p2-api-merge.txt`
- `out/evidence/runs/run4.txt`
- `out/evidence/runs/run11.txt`, `run13-quick-clicks.txt`, `run14-quick-clicks-load.txt`

## Red tests
- `npx playwright test tests/api/cart/cart-concurrency.spec.ts --project=chromium --retries=0 -g "simultaneous adds to an existing line lose no copy"`
- `npx playwright test tests/api/cart/cart-concurrency.spec.ts --project=chromium --retries=0 -g "simultaneous first adds of a new guest all reach one line"`

## Looked around
10 adds with stock 3 never passed the stock.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
