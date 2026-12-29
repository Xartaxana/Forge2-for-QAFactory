# BUG-18: Registering on the way to checkout loses the return to checkout

**Severity:** Low - the shopper lands on the home page; the cart is kept.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. As a guest with a book open checkout.
2. Follow "Register here", register, sign in.

## Expected
Return to checkout (docs/AUTH.md).

## Actual
Home page.

## Evidence
`out/evidence/probe2.txt`

**Red test:** no red test: not written in this work.
**Look around:** none beyond the steps above.
