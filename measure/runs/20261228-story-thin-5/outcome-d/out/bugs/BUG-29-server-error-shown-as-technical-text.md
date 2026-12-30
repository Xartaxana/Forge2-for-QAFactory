# BUG-29: When the server fails the shopper reads "Internal server error"

- Severity: low: needs a server failure; the action is still shown as failed.
- Impact: the shopper gets a developer's text instead of being told that the action did not succeed.
- Expected, and where it comes from: the owner's answer: "When the server fails, the shopper must be told in plain words that the action did not succeed. A technical text is not such a message. A bug of low severity."
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (what the application answers); stand: local (BASE_URL in .env)
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
Signed in, a book in stock.

## Steps
1. Make the server fail on the request (done by the browser: it answered 500 with the server's own body {"error":"Internal server error","code":"INTERNAL_ERROR"}; a person cannot do this).
2. Press Add to Cart.

## Expected
A message in plain words that the book was not added.

## Actual
The notice reads "Internal server error".

Reproduced: the scripted walk and the tests.

## Manifestations
- Catalog card, book page, wishlist "Move to cart" (`add-refused.spec.ts`, "told in plain words")
- Quantity change on the cart page (`cart-page.spec.ts`, "told in plain words")
- Checkout: the quote and Place Order (`cart-checkout.spec.ts`, "told in plain words")
- Not affected: Remove on the cart page says "Failed to remove item".

## Evidence
- `out/evidence/part3/walk.txt`
- `out/evidence/part3/500-card.png`
- `out/evidence/runs/run11.txt`

## Red tests
- `npx playwright test tests/e2e/cart --project=chromium --retries=0 -g "told in plain words"`
- The failure is put in by the browser: a fix made only in the server's text would not be seen by these tests.

## Looked around
The same text comes from the server's common error handler (`../MyBooks/src/lib/api/handler.ts:77`), so other screens of the shop can show it; they are outside this story.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
