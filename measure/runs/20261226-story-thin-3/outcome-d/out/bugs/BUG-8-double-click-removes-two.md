# BUG-8. A double click on Remove in the cart also removes the next line

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: major: double clicking is common; a book the shopper meant to keep is removed, though two "Item removed" messages show it
Impact: The shopper loses a chosen book and may order without it.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. Have two books in the cart. 2. Double click Remove on the upper line at a normal pace (about 150 ms).

## Expected
Only that line is removed.
Source: the product owner's answer: "двойной клик по «Remove» одной строки должен удалить только эту строку"

## Actual
Both lines are gone (3 of 3 walked, 5 of 5 test repeats). The list is rebuilt under the pointer (CartPage.tsx:86-88) and the second press hits the next Remove.

## Reproduction
Repeated. npx playwright test tests/e2e/cart/cart-page.spec.ts -g "pause on Remove" --project chromium --workers=1 --retries=0
Evidence: out/evidence/walk/w9.log, out/evidence/walk/w9-remove-double-before.png, out/evidence/walk/w9-remove-double-after-1.png, out/evidence/walk/w9-remove-control-after.png, out/evidence/run-t14.txt, out/evidence/t14-probe.txt
Red test: tests/e2e/cart/cart-page.spec.ts :: a double click with a human pause on Remove removes only that line

## Manifestations
- human pause: the next line is removed too
- instant double click (program step): two DELETE of one line, "Failed to remove item" beside "Item removed from cart"

## Look around
Control: one click removes only its line.
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
