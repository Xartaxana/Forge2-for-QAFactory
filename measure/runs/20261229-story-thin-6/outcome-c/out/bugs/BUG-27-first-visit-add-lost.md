# A new visitor's book disappears when added before the page has loaded the cart (slow connection)

Severity: minor (silent loss with a success message (major), one step down: only a first visit, with the first cart load answering after the add)
Impact: A new visitor is told the book was added and then finds the cart empty.
Expected, and its source: A guest can add to the cart and what was accepted stays .
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
A browser that has never visited the shop (no cookies). The first GET /api/cart answers late (slow connection).

## Steps
1. Open a book page.
2. Press Add to Cart before the page's first cart load has answered.
3. Wait for that load, then open the cart.

The delay was produced by holding the answer of the first GET (the test's route; the independent check used a proxy, 4 s). How often a real network delivers this order is not known. Not tried by hand on a throttled network.

## Actual
"Book added to cart" and the counter shows 1; the cart page then says the cart is empty.

## Evidence
- `out/evidence/runs/item13-14.txt`, `out/evidence/runs/item13-19.txt`, `out/evidence/runs/item13-20.txt` (red; in run-20 the held answer is fetched with the headers of the browser request)
- With the session cookie set before the page opens the same test passed (a temporary copy, one launch, output not kept): the loss is a first-visit one.
- `out/evidence/walk/bug27-empty-cart.png`
- Control: the same test without holding the answer passed (one launch during this repair; output not kept).
- `.work/free/r-xxxxxxxx/checks/evidence/p4.txt` (independent check, lost 3 of 3, control kept the book)

## Red test
`tests/e2e/cart/guest_cart.spec.ts`: `npx playwright test tests/e2e/cart/guest_cart.spec.ts --project=chromium --workers=1 --retries=0 -g "first cart load"`

## Cause
Likely, from the code: every request without the cookie creates its own guest session (src/lib/session.ts getOrCreateSessionId), and the cookie that arrives last wins.

## Around it
With no delay the book stays.

Duplicates: searched only among these drafts; the tracker is not reachable.
