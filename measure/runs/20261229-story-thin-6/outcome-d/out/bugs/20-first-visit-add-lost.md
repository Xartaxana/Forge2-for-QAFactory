# A first-time visitor's add is lost when pressed before the first cart answer arrives

- Severity: major: the chosen book vanishes behind a success message on a visitor's very first add; needs a slow first cart answer.
- Impact: lost sale; the shopper believes the book is in the cart.
- Requirement: An add puts the book into the cart (ticket; API description).
- Expectation from: written requirement
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: compared with this work's drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
A browser with no cookies; the first GET /api/cart is slow (imitated: the server answers, the browser receives the answer 5 s later).

## Steps
1. Open a book page, or the catalog
2. Press Add to Cart before the first cart answer has arrived
3. Wait for that answer, then read the cart

## Expected
The book is in the cart once.

## Actual
"Book added to cart" is shown, POST /api/cart answers 201, the cart is empty afterwards.

## Breaks at
the late answer of the first GET /api/cart, which replaces the guest cookie the add was stored under.

## Cause (from reading the code)
src/lib/session.ts getOrCreateSessionId serves GET as well as POST /api/cart, and CartProvider sends the GET on mount: two requests without a cookie get two guest sessions and the last answer wins.

## Looked around
With the first answer at once the same steps keep the book (control rows green). Tests that call openAsGuest set the cookie first and so do not cover the first visit. Reproduced on the card and the book page.

## Red test
`NODE_ENV=prod npx playwright test tests/e2e/cart/refusals_and_failures.spec.ts --project=chromium --retries=0 -g "first visitor"` (2 "late" rows red, 2 "at once" rows green)

## Evidence
- out/evidence/run-fix-1.txt
- out/evidence/critic-guest-race.txt
- out/evidence/critic-guest-race-3000.png
