# BUG-09: Checkout refusal for short stock names only one book and not how many are left

- Severity: major: happens whenever stock drops below a cart quantity; the shopper must find out by trial and error.
- Impact: the shopper cannot repair the cart and is likely to give up the order.
- Expected, and where it comes from: Product owner: "The person must see clearly which book is short and how many are left."
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
Signed in, two books x5 in the cart; their stock then becomes 2 and 0.

## Steps
1. Open Cart and press Proceed to Checkout.

## Expected
Each short book with the number left.

## Actual
"Insufficient stock for book: <first title>" only; no number; the second book is not named.

Reproduced: Fails in every full run of the suite (run4) and in the scripted look.

## Also seen
An account cart line above stock (5 held, stock 2) stays at 5 after sign-in; checkout then names the book but not how many are left (`out/evidence/part2/r2.txt`, `r2-account-line-checkout.png`).

## Evidence
- `out/evidence/part1/p4-checkout-short.png`
- `out/evidence/part1/p4-checkout-signout-state.txt`
- `out/evidence/runs/run4.txt`

## Red tests
- `npx playwright test tests/api/cart/cart-checkout.spec.ts --project=chromium --retries=0 -g "checkout refuses a short cart and says what is short"`
- `npx playwright test tests/e2e/cart/cart-checkout.spec.ts --project=chromium --retries=0 -g "checkout with a short cart says what to fix"`

## Looked around
No order is made and stock is unchanged, as required.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
