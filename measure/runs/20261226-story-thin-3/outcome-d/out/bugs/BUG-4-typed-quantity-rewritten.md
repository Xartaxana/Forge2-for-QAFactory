# BUG-4. The quantity field on the book page rewrites what is typed, so copies the shopper did not enter are added

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: major: ordinary keyboard editing (Backspace, then a digit) puts 13 copies in the cart instead of 3; the success message and the field show the number, so an attentive shopper can catch it
Impact: Shoppers who type a quantity can order several times more copies than they meant and pay for them.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. Open the page of a book with 15 or more in stock. 2. Click into Quantity (it shows 1), press Backspace, type 3. 3. Press Add to Cart.

## Expected
The field holds what was typed (3); a value outside 1..stock is refused in words and nothing is added.
Source: task/XPANBFLFA-44.xml: "Given I select quantity = 3 ... the cart should show quantity = 3"; the product owner's answer: a quantity outside 1..stock is refused with a clear message and nothing gets into the cart

## Actual
The field becomes 13 and 13 copies are added with a success message. BookDetailPage.tsx:166: setQuantity(Math.max(1, parseInt(value) || 1)) replaces an empty or partial value at once.

## Reproduction
Repeated: looks, suite, hand walk. npx playwright test tests/e2e/cart/book-page-add.spec.ts -g "keyed one key at a time|keying" --project chromium --workers=1 --retries=0
Evidence: out/evidence/look/a2.log, out/evidence/look/a-t5-erase_then_3.png, out/evidence/run-final.txt, out/evidence/walk/w2.log, out/evidence/walk/chk13-0-typed.png, out/evidence/walk/chk13--2-after.png, out/evidence/walk/chk13-2_5-after.png, out/evidence/walk/chk13-empty-after.png
Red test: tests/e2e/cart/book-page-add.spec.ts :: a quantity keyed one key at a time is the one added: Backspace then 3

## Manifestations
- Backspace then 3 -> 13 copies
- 0 -> the field shows 1, 1 copy added silently
- -2 -> 12 copies added
- 2.5 -> 15 copies added
- the field cannot be emptied: it snaps back to 1 and Add puts 1 copy (weakest case: the 1 is visible on screen; rests on the same cause)

## Look around
Filling 3 in one go and selecting all then typing 12 work. The cart page field has its own defect (separate bug).
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
