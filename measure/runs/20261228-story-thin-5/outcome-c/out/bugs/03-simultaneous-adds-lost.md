# Adds sent at the same moment are confirmed but not counted (not reproduced by hand)

Severity: minor: needs adds within milliseconds; shown only by requests.
Impact: A shopper is told books were added that are not in the order.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: A cart with one copy of a book, stock 50.
Steps:
1. Send six POST /api/cart of quantity 1 at once.
2. Read the cart.

Expected: plain logic (an assumption you agreed to at a stop: a confirmed add is never lost): two adds at once are both counted or one is visibly refused.
Actual: All six answer 201; the line grows by 1 (expected 7, got 2 or 3). A first add can lose increments too.

Evidence: out/evidence/explore/run-all-2.txt, out/evidence/explore/api-look.txt
Red test: tests/api/cart/cart-api.spec.ts. Command: npx playwright test tests/api/cart/cart-api.spec.ts -g "adds sent at once" --project=chromium --retries=0
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
