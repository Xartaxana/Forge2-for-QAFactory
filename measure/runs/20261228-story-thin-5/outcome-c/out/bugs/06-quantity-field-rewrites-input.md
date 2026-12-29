# Product page quantity field changes what is typed, so wrong quantities are added

Severity: major: ordinary typing (erase then type 3 gives 13) puts a quantity the shopper did not ask for into the cart.
Impact: Shoppers buy quantities they did not choose.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: Product page of an in-stock book.
Steps:
1. Select the quantity and type 0 (or abc), press Add to Cart: 1 copy is added.
2. Type -1: the field shows 11; type 1.5: it shows 15.
3. Press Backspace on the 1 and type 3: it shows 13.

Expected: product owner's answer (question 3): 0, -1, 1.5 or abc are rejected with a clear message and nothing is added; correcting to another number is not enough.
Actual: The value is rewritten; 0, abc, pasted -1 and 1.5 add 1 copy with a success message.

Evidence: out/evidence/explore/run-all-2.txt, out/evidence/explore/ui-look.txt, out/evidence/explore/pdp-zero.png
Manifestations: erase the 1 with Backspace and type 3: the field shows 13 (tests/e2e/cart/add-to-cart.spec.ts, -g "erased and typed anew"; out/evidence/explore/run-repair-3.txt).
Red test: tests/e2e/cart/add-to-cart.spec.ts. Command: npx playwright test tests/e2e/cart/add-to-cart.spec.ts -g "" --project=chromium --retries=0
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
