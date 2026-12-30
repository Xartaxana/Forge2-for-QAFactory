# BUG-4: Checkout with a cart item that is no longer in stock gives only a brief toast and an empty order summary

**Severity:** medium

## Steps
1. Sign in as user@bookstore.com; put The Waste Land x3 (stock 3) and To Kill a Mockingbird x1 in the cart.
2. As admin set The Waste Land stock to 1 (or 0).
3. User opens /cart (no warning) and clicks Proceed to Checkout.

## Expected
The order is not created (correct), and the shopper clearly and persistently sees WHICH book is short and HOW MANY are left (e.g. "The Waste Land: only 1 left, you have 3 in the cart"), with a way to fix it. Source: product owner's answer to Q3 ("a person must clearly, and not for an instant, see which book is short and how many remain; a grey empty summary is wrong"). A warning already in the cart would be better but its absence alone is not a bug.

## Actual
- A toast "Insufficient stock for book: The Waste Land" appears and is gone after about 2 s; it does not say how many are left.
- The "Order Summary" panel is blank (title only, no lines/totals), no inline error stays on the page.
- Cart page shows no warning either, so the first sign of the problem is this flash.
Cause: `OrderService.quote` throws `ORDER_REJECTED "Insufficient stock for book: <title>"` without the available quantity; `CheckoutPage` shows it only via `showToast` and leaves `quote` null.

## Evidence
out/evidence/ui-checkout-insufficient-stock.png (summary empty); toast sampled every 400 ms: visible 0–1.6 s, gone at 2.0 s. Automated test `tests/e2e/cart/add-to-cart.spec.ts` ("checkout names the short book and stays visible") — fails.
