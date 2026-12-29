# BUG-02: Book page: typing -1 adds 11 copies and 1.5 adds 15; other wrong entries silently add 1

- Severity: critical: a quantity the shopper never typed goes into the cart with a success message and can be paid for; retyping a quantity is an everyday action.
- Impact: the shopper buys and pays for a different number of books than entered.
- Expected, and where it comes from: Product owner: "Quantity 0, -1, 1.5 or \"abc\" on the book page must be rejected with a clear message, and nothing is added to the cart."
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
Signed out, empty cart, a book page (stock 2000).

## Steps
1. Select the value in Quantity.
2. Type -1 (or 1.5).
3. Press Add to Cart.

## Expected
A clear refusal; nothing added.

## Actual
The field shows 11 (15) and "11 copies added to cart" ("15 copies").

Reproduced: Fails in every full run of the suite (run4) and in the scripted look.

## Manifestations
- -1 gives 11.
- 1.5 gives 15.
- 2e1 gives 11.
- 0, abc, or an emptied field: the field shows 1 and 1 copy is added.
- Backspace over 1, then type 3: the field shows 13.

## Evidence
- `out/evidence/part1/p6-qty-_1-after.png`
- `out/evidence/part1/p6-qty-1_5-after.png`
- `out/evidence/part1/p6-more.txt`
- `out/evidence/part1/p1-clear-type3.png`
- `out/evidence/runs/run4.txt`

## Red tests
- `npx playwright test tests/e2e/cart/add-from-book-page.spec.ts --project=chromium --retries=0 -g "book page refuses the quantity entry"`
- `npx playwright test tests/e2e/cart/add-from-book-page.spec.ts --project=chromium --retries=0 -g "clearing the quantity and typing 3 adds 3"`

## Looked around
6 with stock 5 and 1000 are refused with a message; the API refuses 0, -1, 1.5, abc.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
