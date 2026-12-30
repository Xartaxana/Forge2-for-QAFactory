# BUG-6. "Only N in stock" error on the book page disappears after about half a second and also removes other messages

Severity: minor - the message that explains why the add failed cannot be read; nothing is lost and the shopper can retry; happens every time the stock limit is hit from the book page.
Status: draft, reproduced 3 times (UI walk W2, W3, red test). Build: the product names no build. Stand: local.

## Expected and source
Plain logic + the shopper must be able to perceive the refusal: an error that tells why the item was not added stays long enough to read. Control in the same product: the success toast on the same page stays ~3.3 s.

## Steps (start: reset stand; guest)
1. Open book 12 "Last Copy" (stock 1), press Add to Cart (success toast), press Add to Cart again.
2. Watch the message "Only 1 in stock and 1 already in your cart".
(Alternative: book 7, stock 4, type quantity 9, Add.)

## Actual
The red toast is there at 0.15-0.3 s and gone by 0.66 s (sampled every ~150 ms). A new toast raised within that half second (W3: a success toast for qty 3) is removed too, so a successful add can show nothing.
Code: `src/components/pages/BookDetailPage.tsx` line 61: `if (data?.code === 'INSUFFICIENT_STOCK') window.setTimeout(() => toast.dismiss(), 500)` - dismisses ALL toasts after 0.5 s. (Home page and wishlist do not do this.)

## Evidence
ui-walk-transcript.txt W2/W3; ui-g2-toast-400ms.png, ui-g3-insufficient-toast-after.png
Red test: tests/e2e/cart/add-to-cart.spec.ts "over-stock error stays on screen long enough to read" - `NODE_ENV=prod npx playwright test tests/e2e/cart/add-to-cart.spec.ts -g "long enough" --project=chromium`.
Origin: cannot be established. Duplicates: not searched: tracker unreachable. Look around: OUT_OF_STOCK on home card not reachable (button disabled); wishlist/home error toasts use the default lifetime.
