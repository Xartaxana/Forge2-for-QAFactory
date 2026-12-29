# BUG-29: Adding from the book page by keyboard drops the focus to the page body

**Severity:** Low - keyboard users must tab from the start again.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. Open /books/1.
2. Tab to Add to Cart, press Enter (or Space).

## Expected
The focus stays where the shopper was. Source: product owner's answer 10 (answer:r-xxxxxxxx/1).

## Actual
The focus is on the page body after the add. Seen once by script and again by the test.

## Evidence
`out/evidence/answers-probe.txt` (g-keyboard-focus)

**Red test:** tests/e2e/cart/cart-rules.spec.ts BUG-29. Run `npx playwright test -g "BUG-29" --project=chromium`.
**Look around:** On a catalog card the focus stayed on the button. The category view reset of BUG-03 was not tried by keyboard.
