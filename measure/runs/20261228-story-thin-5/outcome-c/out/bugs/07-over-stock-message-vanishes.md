# Product page: the "Only N in stock" message disappears within two seconds

Severity: major: every over-stock attempt; the shopper cannot read why nothing happened.
Impact: Shoppers think the book was added or the button is broken.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: Product page of a book with stock 10.
Steps:
1. Type 11.
2. Press Add to Cart.

Expected: plain logic (an assumption you agreed to at a stop): a refused add shows why and stays long enough to read.
Actual: the message is on screen 0.15 s after the press and gone at 1.65 s (other error messages stay 4 s).

Evidence: out/evidence/explore/run-all-2.txt, out/evidence/explore/pdp-over-stock-after-1.6s.png
Red test: tests/e2e/cart/add-to-cart.spec.ts. Command: npx playwright test tests/e2e/cart/add-to-cart.spec.ts -g "stays readable" --project=chromium --retries=0
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
