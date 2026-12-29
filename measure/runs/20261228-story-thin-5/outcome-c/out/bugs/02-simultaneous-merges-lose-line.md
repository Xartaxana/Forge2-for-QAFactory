# Two cart merges at once lose a book (not reproduced by hand)

Severity: minor: needs two merge requests in the same instant, which only a program was shown to do; the book is lost when it happens.
Impact: A shopper loses a chosen book.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: Guest cart with C x2 and Z x4; Z stock lowered to 2; an account with an empty cart.
Steps:
1. Sign in by request.
2. Send POST /api/cart/merge twice at once.
3. Read the cart.

Expected: written requirement (README, AUTH.md, openapi /api/cart/merge): books of the guest cart move into the account cart; sending the merge twice must not lose one.
Actual: Only C remains; Z is gone. 4 of 4 test rounds; one merge alone keeps both.

Evidence: out/evidence/explore/run-all-2.txt, out/evidence/explore/merge-look.txt
Red test: tests/api/cart/cart-api.spec.ts. Command: npx playwright test tests/api/cart/cart-api.spec.ts -g "two merges at once" --project=chromium --retries=0
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
