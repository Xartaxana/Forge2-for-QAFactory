# Book page quantity field changes what is typed: erase then 3 gives 13, -1 gives 11, 1.5 gives 15, 0 and "abc" add 1

- Severity: major: a different number of copies from the one intended goes into the cart; erasing and retyping a quantity is everyday editing.
- Impact: the shopper can buy 13 copies where they meant 3.
- Requirement: Owner: "3 typed in place of 1 gives 3, not 13." and "Quantity 0, -1, 1.5 or \"abc\" on the book page must be rejected with a clear message, and nothing is added to the cart."
- Expectation from: owner answers (question 3, 1: 3 typed in place of 1 gives 3; question 4: 0, -1, 1.5, abc are rejected with a clear message)
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: searched this work's 19 drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
A book with stock 20.

## Steps
1. Open a book page (stock 20)
2. a) delete the 1 and type 3; b) select the value and type -1, 1.5, 0 or abc, each on its own
3. Press Add to Cart

## Expected
a) 3 copies; b) a message rejects the value and nothing is added.

## Actual
a) field shows 13, 13 copies added; -1 shows 11, 1.5 shows 15; 0 and abc turn into 1 and add 1 copy. No message about the value.

## Breaks at
how the value is entered: typing over a selected value is right.

## Cause (from reading the code)
Code reading (BookDetailPage.tsx): the value is forced to Math.max(1, parseInt(x) || 1) on every keystroke.

## Looked around
Typing 3 over a selected 1 works. The API itself refuses 0, -1, 1.5.

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/cart_page.spec.ts --project=chromium --retries=0 -g "quantity field shows|wrong quantity is rejected"` (tests/e2e/cart/cart_page.spec.ts "book page adds exactly what the quantity field shows (erased and retyped)", "a wrong quantity is rejected with a message and adds nothing")

## Evidence
- out/evidence/run-full.txt
- out/evidence/p1-bookpage.txt
- out/evidence/p1-bookpage-erase-then-3.png
