# BUG-27: Standard shipping is free at exactly $50.00 although the page says "Free over $50.00"

**Severity:** Low - the shop loses $4.99 on such orders; the text and the charge disagree.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.
**Origin:** cannot be established (one commit, no earlier build). **Duplicates:** this work's bugs searched, none with this cause; tracker not reachable.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. Fill the cart to exactly $50.00 (a book priced 50.00).
2. Open checkout.

## Expected
Shipping is not free at exactly $50.00. Source: product owner's answer 7 (answer:r-xxxxxxxx/1).

## Actual
Shipping: Free, total $54.00, next to "Free over $50.00". Seen once by script and again by the test.

## Evidence
`out/evidence/answers-probe.txt` (d-free-shipping-50), `d-shipping-50.png`

**Red test:** tests/api/cart/cart-rules.spec.ts BUG-27. Run `npx playwright test -g "BUG-27" --project=chromium`.
**Look around:** Above $50.00 free shipping is expected and was not disputed; a discount bringing the sum to 50.00 was not tried.

## Also (checked again after the answers)
A $55.00 cart with SAVE5 ($50.00 after discount) also ships free (`out/evidence/answers-check.txt`); 49.99 pays $4.99, 50.01 is free. `../MyBooks/TEST_IDS_REFERENCE.md` says "free from $50.00 after discount", which contradicts the page text; the owner's answer 7 decides, so that line needs correcting too.
