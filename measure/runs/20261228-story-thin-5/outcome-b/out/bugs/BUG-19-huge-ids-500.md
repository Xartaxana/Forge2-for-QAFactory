# BUG-19: Very large ids get a server error instead of a refusal

**Severity:** Low - only a hand-made request gets there.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
POST /api/cart with bookId 2147483648, or PUT/DELETE /api/cart/2147483648.

## Expected
A refusal (400 or 404). Plain logic.

## Actual
500 "Internal server error".

## Evidence
`out/evidence/probe6.txt`

**Red test:** no red test: not written in this work.
**Look around:** none beyond the steps above.
