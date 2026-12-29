# BUG-07: If the cart merge fails at sign-in, the app says "Successfully logged in!" and the cart is empty

**Severity:** Medium - needs a server error, but then the chosen books disappear without a word.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. As a guest add Dune.
2. Make POST /api/cart/merge answer 500 (made by a program: request interception).
3. Sign in on the login page.

## Expected
The shopper is told the cart could not be carried over, or it is retried; nothing disappears silently. Plain logic; README promises the cart follows.

## Actual
Toast "Successfully logged in!", cart empty, still empty after reload. The login page never retries.

## Evidence
`out/evidence/ui-2.txt` (merge-fails), `out/evidence/merge-500.png`; test `BUG-07`.
