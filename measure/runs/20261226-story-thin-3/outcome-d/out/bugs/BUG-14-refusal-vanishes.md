# BUG-14. The "Only N in stock" refusal on the book page disappears after half a second

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: minor: happens on every over-stock add from the book page; nothing is added, and the cart count shows it
Impact: The shopper cannot read why the add was refused and may believe the book is in the cart.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. Open the page of Moby-Dick (4 in stock). 2. Enter 9. 3. Press Add to Cart and watch the message.

## Expected
The refusal stays long enough to read, like other error messages (4 s).
Source: README: "stock is checked when you add items"; plain logic under the task text (a refusal must be readable)

## Actual
"Only 4 in stock" is visible for about 0.5 s. BookDetailPage.tsx:61: setTimeout(toast.dismiss, 500) for INSUFFICIENT_STOCK (dismisses every toast).

## Reproduction
Repeated: looks, suite, hand walk. npx playwright test tests/e2e/cart/book-page-add.spec.ts -g "stays long enough to read" --project chromium --workers=1 --retries=0
Evidence: out/evidence/look/a2.log, out/evidence/run-final.txt, out/evidence/walk/chk13-50-after.png, out/evidence/walk/chk92-refusal-0s.png, out/evidence/walk/chk92-refusal-1s.png
Red test: tests/e2e/cart/book-page-add.spec.ts :: a stock refusal on the book page stays long enough to read

## Manifestations
- quantity above stock ("a stock refusal on the book page stays long enough to read")
- "Only 4 in stock and 3 already in your cart" (hand walk)

## Look around
Refusals from the catalog card and the wishlist stay on screen.
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
