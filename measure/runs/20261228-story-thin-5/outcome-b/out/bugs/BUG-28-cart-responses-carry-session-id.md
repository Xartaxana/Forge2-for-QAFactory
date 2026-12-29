# BUG-28: Cart responses carry the value of the HttpOnly guest cookie

**Severity:** Medium - any script on the page can read the key to the guest cart.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
Program/developer tools: as a guest add a book, then read the answer of GET /api/cart (also POST /api/cart and PUT /api/cart/{id}).

## Expected
The responses do not carry the value of an HttpOnly cookie. Source: product owner's answer 9 (answer:r-xxxxxxxx/1).

## Actual
Field sessionId equals the bookstore_session_id cookie; a page script read it. Seen once by script and again by the test.

## Evidence
`out/evidence/answers-probe.txt` (f-sessionid)

**Red test:** tests/api/cart/cart-rules.spec.ts BUG-28. Run `npx playwright test -g "BUG-28" --project=chromium`.
**Look around:** POST, GET and PUT all carry it. The cart test schema allows the field as optional, so removing it breaks no test.
