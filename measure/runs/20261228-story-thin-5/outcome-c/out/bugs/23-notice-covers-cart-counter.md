# On a phone screen the add notice covers the Cart link and counter

Severity: minor: the product owner's severity (question 9: low); every add at this width.
Impact: While the notice shows, the shopper cannot see the count or press Cart.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: Window 390 px wide; an in-stock book in the catalog.
Steps:
1. Press Add to Cart on a card.

Expected: product owner's answer (question 9): a notice does not hide the Cart link and counter, on a phone too.
Actual: The toast box (16,16, 358x53) lies over the Cart button (264,0, 64x64) and the counter (300,22). At 1280 px it does not cover them. Error and wishlist notices were not measured.

Evidence: out/evidence/explore/run-repair-3.txt, out/evidence/review/M-390-toast.png
Red test: tests/e2e/cart/add-to-cart.spec.ts. Command: npx playwright test tests/e2e/cart/add-to-cart.spec.ts -g "at 390 px" --project=chromium --retries=0
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
