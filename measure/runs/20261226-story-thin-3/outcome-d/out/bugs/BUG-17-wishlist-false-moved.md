# BUG-17. Wishlist says "Moved to cart" and hides the book although removing it from the wishlist failed

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: minor: needs the removal request to fail right after a successful add; the book returns on reload and is in the cart
Impact: The screen and the saved wishlist disagree; the shopper may add the same book twice.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. Sign in, open the wishlist. 2. Make DELETE /api/wishlist/{id} answer 500 (caused in the browser by the test). 3. Press Move to cart. 4. Reload.

## Expected
The page says the removal failed, or keeps the book shown.
Source: "всё что не работает или работает не логично может быть багом" (task: whatever does not work or works illogically may be a bug)

## Actual
"Moved to cart", the book leaves the screen, the server still holds it. WishlistPage.tsx:58 ignores the DELETE answer.

## Reproduction
Repeated. npx playwright test tests/e2e/cart/wishlist-move.spec.ts -g "does not show the book as gone" --project chromium --workers=1 --retries=0
Evidence: out/evidence/look/g.log, out/evidence/run-final.txt
Red test: tests/e2e/cart/wishlist-move.spec.ts :: a failed removal after the add does not show the book as gone

## Manifestations
- DELETE answers 500 after the add

## Look around
The plain Remove button checks the answer.
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
