# Cart quantity field saves every keystroke: erase then 3 gives 13, focus is lost, -1 becomes 11

- Severity: major: the quantity bought changes to one the shopper did not type, by everyday editing.
- Impact: the shopper can buy 13 copies where they meant 3, or cannot type a two-digit number.
- Requirement: Owner: "Erasing the number in a quantity field and typing another must work: 3 typed in place of 1 gives 3, not 13."
- Expectation from: owner answer (question 3, 1) and plain logic (the field keeps what is typed; an impossible value is refused with a reason)
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: searched this work's 19 drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
A cart with 1 copy of a book with stock 15.

## Steps
1. Cart with 1 copy of a book (stock 15)
2. a) delete the value and type 3; b) select it and type 12; c) type 0, -1 or 1.5

## Expected
a) 3; b) 12 with focus kept; c) a readable refusal and the cart unchanged.

## Actual
a) 13 copies in the cart; b) focus lost after the first digit; c) -1 puts 11 in the cart, 1.5 changes the quantity, 0 is ignored with no message.

## Breaks at
typing into the field: the up and down arrows work.

## Cause (from reading the code)
Code reading (CartPage.tsx): every keystroke sends the quantity; an empty field snaps back; below 1 returns silently.

## Looked around
16 is refused with "Only 15 in stock"; the arrows work.

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/cart_page.spec.ts --project=chromium --retries=0 -g "typing a cart quantity|impossible cart quantity"` (tests/e2e/cart/cart_page.spec.ts "typing a cart quantity keeps what was typed" (2 rows), "an impossible cart quantity is refused and the field shows the real one")

## Evidence
- out/evidence/run-full.txt
- out/evidence/p1-cartpage-qty.txt
- out/evidence/p1-cartqty-erase.png
