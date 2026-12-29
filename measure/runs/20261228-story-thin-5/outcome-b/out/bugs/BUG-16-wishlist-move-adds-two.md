# BUG-16: Move to cart pressed twice on a slow connection puts two copies in the cart

**Severity:** Low - one extra copy, visible in the cart; needs a slow request.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. Save a book to the wishlist.
2. With the add delayed 3 s (made by interception) press Move to cart twice.

## Expected
One copy: it is a move. Plain logic.

## Actual
The button stays enabled; 2 copies.

## Evidence
`out/evidence/probe2.txt`

**Red test:** no red test: not written in this work.
**Look around:** with a fast server a human-paced double click gives 1 copy.

**Note:** Product owner's answer 5 (two clicks are two adds) was about the catalog card; a move of one saved book is kept as a defect here.
