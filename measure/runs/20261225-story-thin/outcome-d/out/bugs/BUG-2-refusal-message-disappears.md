# BUG-2: On the book page the refusal "Only N in stock and M already in your cart" disappears after about 0.7 s

Status: draft for the person; nothing filed.
Requirement: the product owner's answer (question 6, point 1): "Баг. Сообщение об отказе человек должен успеть прочитать; меньше секунды — это не сообщение."
Severity: minor (scale low). The add is correctly refused and the cart is right; the shopper only does not learn why the button did nothing. Every refusal on this page is affected.
Impact: a shopper who presses Add to Cart on a book whose remaining copies are already in their cart sees a flash and nothing else, and cannot read why nothing was added.
Origin: cannot be established (single commit, no earlier build).
Build: Next.js production build id PjnCuULeS-Ut4AhIKsfUn (b12d341); stand local.
Start: a signed-in or guest cart holding 4 copies of a book whose stock was lowered to 2 (or stock 2 and 2 in the cart).
Steps:
1. Open the book's page.
2. Press Add to Cart.
3. Watch the message.
Expected: the refusal stays long enough to read (the success toast of the same page stays several seconds; the owner: under a second is no message).
Fact: the red toast "Only 2 in stock and 4 already in your cart" is gone 730-760 ms after it appears (3 trials: 759, 732, 730 ms; hand walk 71..716 ms visible, gone by 831 ms). Control: the same refusal from the home card stays about 3 s (3019 ms; and the test "a refusal on the home card stays on screen for 1.5 s" passes).
Cause: src/components/pages/BookDetailPage.tsx line 61: `if (data?.code === 'INSUFFICIENT_STOCK') window.setTimeout(() => toast.dismiss(), 500)` right after showToast.
Manifestations: only the detail-page path and only code INSUFFICIENT_STOCK (the only place with a timed dismiss in src; the out-of-stock refusal of the same page has no timed dismiss in the code; its stay time was not measured).
Looked around: home card refusal (control, stays ~3 s); detail page OUT_OF_STOCK toast (not measured); wishlist "Move to cart" refusal (no timed dismiss in the code; its stay time was not measured).
Duplicates: this request's drafts: none; tracker not reachable: not searched.
Red test: tests/e2e/cart/account-cart.spec.ts -- npx playwright test tests/e2e/cart/account-cart.spec.ts --project=chromium -g "stays on screen long enough"
Evidence: evidence/chk16-6-detail-refusal-toast-after-2s.png, evidence/chk16-manual-walk.md, evidence/probe-reds.txt, evidence/run-reds-1.txt, evidence/run-reds-2.txt. Reproduced 3 of 3 in probe, 2 of 2 in the test, plus the hand walk.
Person's answer: question 6, point 1.
