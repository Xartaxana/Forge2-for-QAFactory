# BUG-6. The quantity field in the cart saves on every keystroke and reloads the page, so a typed number is cut short

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: major: typing is the usual way to set a larger quantity; a wrong quantity is saved every time, visible on screen
Impact: Shoppers order the wrong number of copies; they cannot clear the field to retype.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. Have 3 copies of a book (stock 15) in the cart. 2. Open the cart, select the quantity, type 12.

## Expected
12 is saved and the field keeps the focus; an invalid value is refused in words.
Source: docs/openapi.json: "Set the quantity of a cart item (must not exceed stock)"; the product owner's answer: a refused value gets a clear message

## Actual
1 is saved, the page turns into a placeholder, focus is lost and the 2 goes nowhere. CartPage.tsx:183 saves on each change and loadCart (line 27-29) replaces the page with a skeleton.

## Reproduction
Repeated: looks, suite, hand walk. npx playwright test tests/e2e/cart/cart-page.spec.ts -g "typing 12" --project chromium --workers=1 --retries=0
Evidence: out/evidence/look/d.log, out/evidence/run-final.txt, out/evidence/walk/w6.log, out/evidence/walk/chk49-three-arrows.png, out/evidence/walk/chk49-emptied.png
Red test: tests/e2e/cart/cart-page.spec.ts :: typing 12 over a quantity of 3 saves 12 and keeps the focus

## Manifestations
- typing 12 over 3 saves 1
- three quick arrow presses count one
- emptying the field shows "Valid quantity is required" and the old value returns
- 0 is ignored without a word (CartPage.tsx:59 returns early)

## Look around
Single arrow presses save; above stock is refused in words.
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
