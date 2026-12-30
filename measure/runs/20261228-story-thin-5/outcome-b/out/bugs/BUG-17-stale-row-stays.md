# BUG-17: A row already removed elsewhere stays on the cart page after the refusal

**Severity:** Low - wrong count and total until reload; needs two tabs.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. Open the cart in two tabs.
2. Remove a book in tab 1, then press Remove or the up arrow on it in tab 2.

## Expected
The page shows the real cart. Plain logic.

## Actual
"Failed to remove item" / "Cart item not found"; the dead row and total stay.

## Evidence
`out/evidence/probe1.txt`, `two-tabs-stale-remove.png`

**Red test:** no red test: not written in this work.
**Look around:** none beyond the steps above.

**Note:** Consistent with answer 6: an old tab may show old numbers, but after the shopper acts the page must show what was saved.
