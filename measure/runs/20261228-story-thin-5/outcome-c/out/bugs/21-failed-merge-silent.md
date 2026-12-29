# A failed merge of the guest cart at sign-in is reported only as a successful login (caused server fault)

Severity: minor: needs the merge call to fail, which is rare; the guest cart is kept and shows again after sign-out.
Impact: The shopper finds an empty account cart and does not know their books were not carried over.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: A guest cart with a book; an account with an empty cart; POST /api/cart/merge made to answer 500 (a caused failure).
Steps:
1. Sign in from the sign-in page.
2. Open the cart.

Expected: product owner's answer (question 9): the user is told in words that the merge failed.
Actual: Only "Successfully logged in!"; the cart is empty; nothing about the books.

Evidence: out/evidence/explore/run-repair-3.txt, out/evidence/explore/ui-look5.txt, out/evidence/explore/merge-500.png, out/evidence/review/probe4.txt
Red test: tests/e2e/cart/cart-journeys.spec.ts. Command: npx playwright test tests/e2e/cart/cart-journeys.spec.ts -g "" --project=chromium --retries=0
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
