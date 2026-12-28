# BUG-7: 'Only N in stock' message on the book page disappears in under a second

- Requirement / expectation: Story: the shopper should 'see' the stock message; plain logic: a refusal must be readable. Other errors stay about 4.5 s. Product owner: a quantity outside the allowed range is refused with a clear message.
- Severity: minor: nothing is lost and the refusal itself is right; the shopper misses the reason, on every low-stock refusal from the book page
- Impact: The shopper sees nothing happen.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: book 'Last Copy' (stock 1) with 1 already in the cart.

## Steps
1. Open the book page.
2. Press Add to Cart.

## Expected
The message stays long enough to read.

## Actual
Shown 0.88 s, then every message on screen is closed (control: another error on the same button stays 4.45 s).

## Evidence
out/evidence/toast-lifetime.txt, out/evidence/detail-over-stock-200ms.png, out/evidence/detail-over-stock-2s.png

## Red test
`tests/e2e/cart/add-to-cart.spec.ts` — `npx playwright test tests/e2e/cart/add-to-cart.spec.ts -g "over stock message" --project chromium`

## Duplicates and links
Duplicates: the other bugs of this run have different causes; the project's tracker was not searched (not reachable).

## Look around
Code: src/components/pages/BookDetailPage.tsx: `if (data?.code === 'INSUFFICIENT_STOCK') window.setTimeout(() => toast.dismiss(), 500)`. The card and wishlist do not do this.

Status: draft, not filed; seen only by this run.
