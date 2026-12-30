# BUG-3: "Only N in stock…" error disappears after ~0.5 s on the product page

**Severity:** medium

## Steps
1. Open /books/38 (stock 3). Set quantity 3, click Add to Cart (success).
2. Click Add to Cart again (or enter a quantity above stock).

## Expected
Error message stays visible like every other error toast (~4 s) so the shopper can read why nothing was added. Source: story scenario "Add out-of-stock product … I should see an 'Out of stock' message" — the message must be seen; plain logic.

## Actual
The toast "Only 3 in stock and 3 already in your cart" is dismissed ~0.5 s after it appears (sampled each 100 ms: visible up to 600 ms, then gone). Cause: BookDetailPage calls `window.setTimeout(() => toast.dismiss(), 500)` for INSUFFICIENT_STOCK. The shopper sees only a flash; the cart stays unchanged without a readable explanation.

## Evidence
out/evidence/checkout-and-wishlist.txt; automated test `tests/e2e/cart/add-to-cart.spec.ts` ("stock error stays visible…") fails.
