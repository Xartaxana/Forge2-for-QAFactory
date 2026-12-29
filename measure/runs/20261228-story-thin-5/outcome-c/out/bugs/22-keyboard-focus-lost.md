# Adding by keyboard drops the focus from where the shopper was (product page, wishlist)

Severity: minor: keyboard users on every add from these two places; they can tab back.
Impact: Keyboard and screen-reader users start again from the top of the page after each add.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: A signed-in user; an in-stock book; two saved books for the wishlist.
Steps:
1. On the product page tab to Add to Cart and press Enter.
2. On the wishlist tab to Move to cart and press Enter.

Expected: product owner's answer (question 9): focus stays where the shopper was.
Actual: Focus leaves the button (to the page body on the product page); on the wishlist it is no longer in the list. A catalog card keeps it.

Evidence: out/evidence/explore/run-repair-3.txt, out/evidence/manual/walk.txt, out/evidence/manual/item1-27-1280-focus.png
Red test: tests/e2e/cart/add-to-cart.spec.ts. Command: npx playwright test tests/e2e/cart/add-to-cart.spec.ts -g "" --project=chromium --retries=0
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
