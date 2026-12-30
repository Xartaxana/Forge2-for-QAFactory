# On the book page the reason an add was refused disappears in under a second

- Severity: minor: the add is correctly refused; only the reason is missed.
- Impact: the shopper does not learn why nothing was added.
- Requirement: Common logic, an assumption: a refused add tells the person the reason readably.
- Expectation from: plain logic (assumption: the reason is shown readably); other error messages stay about 4 s
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: searched this work's 19 drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
A book with stock 1, one copy in the cart.

## Steps
1. Book with stock 1 already in the cart
2. On its page press Add to Cart and watch the message

## Expected
The reason stays long enough to read.

## Actual
"Only 1 in stock and 1 already in your cart" is visible at 0.2-0.35 s and gone before 0.8-1.2 s, at 1280 and 375 px.

## Breaks at
the book page: the card and wishlist keep the message.

## Cause (from reading the code)
Code reading (BookDetailPage.tsx dismisses all messages 500 ms after INSUFFICIENT_STOCK).

## Looked around
Card and wishlist refusals stay.

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/refusals_and_failures.spec.ts --project=chromium --retries=0 -g "refused add explains itself"` (tests/e2e/cart/refusals_and_failures.spec.ts "a refused add explains itself and changes nothing (book page)")

## Evidence
- out/evidence/run-full.txt
- out/evidence/p1-bookpage.txt
- out/evidence/p3-manual.txt
- out/evidence/p3-m-desk-page-refused.png
