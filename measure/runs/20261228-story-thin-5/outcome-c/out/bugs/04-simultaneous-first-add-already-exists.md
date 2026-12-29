# A first add sent twice at once is refused with "Already exists" (not reproduced by hand)

Severity: minor: needs simultaneous requests; the wording is what a shopper would see.
Impact: The shopper cannot tell what happened or whether the book is in the cart.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: A book with no line in the cart.
Steps:
1. Send six POST /api/cart at once.

Expected: plain logic (an assumption, no source states it): a refusal says why in words a shopper understands, and two adds are both counted or one is visibly refused.
Actual: Some answer 409 "Already exists".

Evidence: out/evidence/explore/run-all-2.txt, out/evidence/explore/api-look.txt
Red test: tests/api/cart/cart-api.spec.ts. Command: npx playwright test tests/api/cart/cart-api.spec.ts -g "first add of a book" --project=chromium --retries=0
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
