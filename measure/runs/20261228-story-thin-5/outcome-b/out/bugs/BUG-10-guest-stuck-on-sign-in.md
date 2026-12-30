# BUG-10: A guest who presses Proceed to Checkout and signs in stays on the sign-in page

**Severity:** High - the normal guest route to buying is blocked, every time; a way out exists (reload, then Cart, Proceed) but nothing tells it.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. As a guest add a book, open Cart, press Proceed to Checkout.
2. Sign in with a right password.

## Expected
Checkout opens. docs/AUTH.md: "guests are redirected to sign in and return to checkout".

## Actual
Header shows signed in, the form stays on "Sign in to continue". Sign In again, Proceed again and reload do not help; reload then Cart, Proceed does. Typing /checkout first works. 3 of 3 by the checker; red again in the final run.

## Evidence
`out/evidence/probe4.txt`, `probe5.txt`, `w19b-stuck.png`

**Red test:** `npx playwright test --project=chromium -g BUG-10`
**Look around:** the cause (a cached redirect) is a guess, not confirmed.
