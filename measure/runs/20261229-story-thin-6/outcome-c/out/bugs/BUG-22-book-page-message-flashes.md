# On the book page the "not enough stock" message disappears before it can be read

Severity: minor (the add is correctly refused; the reason is lost)
Impact: The shopper sees nothing happen and does not know why.
Expected, and its source: Product owner 5.1: a refusal is shown by a readable message.
Origin: cannot be established: the repository history holds one commit and there is no earlier build to compare with.
Build: Next.js build id oZHyxVFlv-Zuxu_f-vXcm (the product names no version); local stand, Chromium. Test data: own books and users.
Status: draft, not filed anywhere. Seen by this testing only.

## Start
A book with stock 2, 2 already in the cart.

## Steps
1. Open the book page, press Add to Cart.

## Actual
The message is gone in under 2 seconds (it stays at the card and wishlist).

## Evidence
- `out/evidence/look/t12-price-stock.txt`
- `out/evidence/look/t12-over-page-2s.png`
- last run of the tests: `out/evidence/runs/item13-12.txt`

## Red test
`tests/e2e/cart/stock_and_price.spec.ts`: `npx playwright test tests/e2e/cart/stock_and_price.spec.ts --project=chromium --workers=1 --retries=0 -g "over-stock add shows a readable reason: book page"`

## Cause
BookDetailPage.tsx dismisses this message after 500 ms.

## Around it
Nothing further tried.

Duplicates: searched only among these drafts; the tracker is not reachable.
