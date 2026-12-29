# BUG-15: Two cart merges at once delete guest books (not reproduced by hand)

**Severity:** Medium - chosen books vanish silently; needs two sign-ins or a repeated merge in the same instant.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
Program: as a new user with a guest cart of 2 books send POST /api/cart/merge twice at once, or press Sign In in two tabs by script.

## Expected
All guest books are in the account cart. docs/AUTH.md merge; plain logic.

## Actual
API: 1 of 2 books left in 4 of 5 runs. Two tabs: the account cart is empty in 3 of 4.

## Evidence
`out/evidence/probe9.txt`, `probe10.txt`

**Red test:** no red test: random per run.
**Look around:** none beyond the steps above.
