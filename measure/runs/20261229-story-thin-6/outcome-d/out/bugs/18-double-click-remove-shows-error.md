# A double click on Remove shows "Failed to remove item" after the line was removed

- Severity: minor: the owner's own grade; the result is right, only the message is wrong.
- Impact: the shopper thinks the removal failed.
- Requirement: Owner: "the second press must not show an error; if it does, that is a minor bug."
- Expectation from: owner answer (question 3, 4): the second press must not show an error
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: searched this work's 19 drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
A cart with two lines.

## Steps
1. Cart with two lines, slow connection (DELETE delayed 2 s)
2. Double click Remove on one line

## Expected
That line goes, no error.

## Actual
The line goes, "Item removed from cart" and also "Failed to remove item".

## Breaks at
the second press while the first is still on its way.

## Cause (from reading the code)
Code reading (CartPage.tsx: the button stays active; the second DELETE answers 404).

## Looked around
Only that line is removed. Suspected same missing guard as bug 17.

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/ways_in.spec.ts --project=chromium --retries=0 -g "double click on Remove"` (tests/e2e/cart/ways_in.spec.ts "a double click on Remove removes one line with no error")

## Evidence
- out/evidence/run-full.txt
- out/evidence/p1-double-remove.png
