# BUG-9. Sign-in reports success and hides the guest cart when the cart merge request fails

Severity: minor - the guest items are not deleted (they come back after sign-out, W9, and a later sign-in merges them), but until then the shopper sees a cart without what they chose and is told nothing; needs a failing merge request, which is rare, hence not higher.
Status: draft (not reproduced by hand: the failing merge answer was made by me with a request override; a real failing merge was not seen); failure made by me (the merge answer set to 500 before pressing Sign in), reproduced once by UI (W8). Build: the product names no build. Stand: local.

## Expected and source
Written: README "Guest cart that follows you into your account at sign-in". Plain logic: when that fails the person is told, or the cart is carried over on the next page; a sign-in that says success while the chosen items vanish loses state without a word.

## Steps (start: reset stand; guest cart with items; account user@bookstore.com holds items)
1. As guest add several books. 2. Make `POST /api/cart/merge` answer 500 (set before pressing Sign in). 3. Sign in.

## Actual
Toast "Successfully logged in!"; badge "Cart 2" (account items only; guest 17 copies not shown). `LoginPage.tsx` only catches thrown fetch errors: `await fetch('/api/cart/merge', { method: 'POST' })` - response status is never read, so a 4xx/5xx is treated as success.

## Evidence
ui-walk-transcript.txt W8, W9; ui-login-merge500.png, ui-cart-after-merge500.png
No red test: needs a faked server answer; not automated (a request-interception test was left out for time, see report).
Origin: cannot be established. Duplicates: not searched: tracker unreachable.
