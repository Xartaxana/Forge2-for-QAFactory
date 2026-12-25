# BUG-4: On the book page the "Only N in stock" refusal is dismissed after 0.5 s, too fast to read

Requirement: plain logic - a refusal must stay long enough to read; the success toast stays about 3 s and other error toasts on the page are not cut.
Severity: low - the add still fails correctly and the page shows "Only N left"; no data or money harm, only a worse experience for someone who asks for more than the stock.
Impact: a shopper who asks for too many copies sees the reason flash and vanish.
Origin: cannot be established. Build: unknown, stand: local.
Cause (read): `BookDetailPage.tsx` line 61: `if (data?.code === 'INSUFFICIENT_STOCK') window.setTimeout(() => toast.dismiss(), 500)`.

Start: reset stand, guest, /books/1 (stock 10).
Steps: 1. type 11 in Quantity. 2. press Add to Cart.
Expected: toast "Only 10 in stock" stays a few seconds. Actual: visible about 0.3-1.0 s, gone by 1.2 s (success control: 0.7-3.0 s).
Evidence: out/evidence/toast-timing.txt, ui-detail-add3.png. Reproduced 2 of 2.
Red test: tests/e2e/cart/add-to-cart.spec.ts "the "Only N in stock" refusal stays on screen long enough to read" - `npx playwright test tests/e2e/cart -g "refusal stays" --project chromium`.
Links: none. Duplicates: this request's bugs, none. Look around: card and wishlist refusals are shown in words (checker 1 d11).
