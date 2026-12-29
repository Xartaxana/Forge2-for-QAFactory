# BUG-22: After the session ends or the account is deactivated, Add to Cart reports success and fills a guest cart

**Severity:** Medium - the shopper believes the book is in their account; it is in a guest cart.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
A. Sign in, open /books/13. Let the session end (a script removed the session cookie). Press Add to Cart.
B. Sign in as a user, open /books/13; an admin deactivates that account. Press Add to Cart.

## Expected
A: the shopper is asked to sign in. B: the person is signed out or refused; no success with the book in a guest cart. Source: product owner's answer 1 (answer:r-xxxxxxxx/1).

## Actual
Both: "Book added to cart", the header still shows the signed-in menu, the cart read is a guest cart holding the book. Seen once by script and again by the test.

## Evidence
`out/evidence/answers-probe.txt`, `a-session-expired.png`, `a-deactivated.png`

**Red test:** tests/e2e/cart/cart-rules.spec.ts, two tests BUG-22. Run `npx playwright test -g "BUG-22" --project=chromium`.
**Look around:** Only the book page was tried; the card and the wishlist move use the same POST /api/cart and were not tried in this state.

## Also (checked again after the answers)
Same after the session ends on a catalog card ("Book added to cart", guest cart) and on the wishlist: "Moved to cart", the row disappears, but the account wishlist still holds the book after signing in again (`out/evidence/answers-check.txt`, `answers-check-2.txt`, `b22-card.png`, `b22-wishlist.png`). Deactivation was tried from the book page only. This replaces the "Look around" line above about the card and wishlist. The session end was made by a script removing the cookie.
