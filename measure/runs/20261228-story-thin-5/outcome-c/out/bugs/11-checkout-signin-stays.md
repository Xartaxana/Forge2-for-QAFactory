# Signing in from "Proceed to Checkout" leaves the shopper on the sign-in form

Severity: major: every guest who checks out through the cart button; the purchase looks failed.
Impact: Shoppers think sign-in failed and may abandon the order.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: Guest with a book in the cart; an existing account.
Steps:
1. Open the cart.
2. Press Proceed to Checkout.
3. Sign in.

Expected: Written requirement: a guest is sent to sign in, returns to checkout and finds the same cart.
Actual: The sign-in form stays (URL /login?callbackUrl=%2Fcheckout) although signed in. 3 of 3; opening /checkout by address works.

Evidence: out/evidence/explore/run-all-2.txt, out/evidence/explore/checkout-return-cart-button.png
Red test: tests/e2e/cart/cart-journeys.spec.ts. Command: npx playwright test tests/e2e/cart/cart-journeys.spec.ts -g "returns to checkout" --project=chromium --retries=0
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
