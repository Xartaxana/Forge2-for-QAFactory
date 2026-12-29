# BUG-21: A cart line can exceed 999 by repeated adds, and then cannot be reduced by one

**Severity:** Low - needs stock above 999.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. Stock 5000; add 999 copies twice (line 1998).
2. In the cart press the down arrow.

## Expected
A line holds at most 999; the second add is refused with a clear message and the line does not change. Source: product owner's answer 8 (answer:r-xxxxxxxx/1).

## Actual
The second add is accepted (201), the line is 1998. The down arrow then gives "Quantity must be at most 999" and the line stays 1998.

## Evidence
`out/evidence/answers-probe.txt` (e-999), `out/evidence/probe8.txt`, `line-1998-step-down.png`

**Red test:** tests/api/cart/cart-rules.spec.ts BUG-21.
**Look around:** a single request above 999 is refused.
