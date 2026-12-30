# BUG-20: Cart page: entering 0 as quantity gives no message

- Severity: low: harmless to data: the old quantity stays; an everyday entry.
- Impact: the shopper does not learn that 0 is not accepted or how to remove the book.
- Expected, and where it comes from: Product owner: "A quantity outside the allowed range is refused with a clear message and the line does not change."
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
A book x2 in the cart, cart page open.

## Steps
1. Select the value in Quantity.
2. Type 0.

## Expected
A clear refusal; the line stays 2.

## Actual
Nothing happens and nothing is said.

Reproduced: Fails in every full run of the suite (run4) and in the scripted look.

## Evidence
- `out/evidence/part1/p3-p-zero.png`
- `out/evidence/runs/run4.txt`

## Red tests
- `npx playwright test tests/e2e/cart/cart-page.spec.ts --project=chromium --retries=0 -g "the quantity field refuses: zero"`

## Looked around
-1 and an empty entry show "Valid quantity is required" (developer wording) and keep the line.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
