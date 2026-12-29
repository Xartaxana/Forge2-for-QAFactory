# BUG-01: Guest items are deleted at sign-in when the account cart is not empty

**Severity:** High - the shopper silently loses what they chose, on a normal returning-customer path.
**Build:** NextBookstore API 1.0.0 (answered by GET /api/openapi). Local stand http://localhost:3001, Chromium, 2026-12-29.

## Steps (start: seeded data, `bash ../reset-stand.sh`)
1. Sign in as a user, add The Great Gatsby, log out.
2. As a guest, add Dune (badge 1).
3. Sign in as the same user and open Cart.

## Expected
Cart holds Gatsby and Dune. Source: README "Guest cart that follows you into your account at sign-in"; docs/AUTH.md: "the higher quantity wins when both carts hold the same book" (nothing says other books are dropped).

## Actual
Cart holds only Gatsby. Dune is gone, no message. Same result by API: a guest cart with Gatsby x3 and Mockingbird x2 merged into an account with Gatsby x1 gives Gatsby x3 only. Merge into an EMPTY account cart works.

## Evidence
`out/evidence/ui-2.txt` (merge-ui-existing-cart), `out/evidence/merge-guest-before.png`, `out/evidence/merge-account-after.png`, `out/evidence/api-probe.txt`; test `BUG-01` in tests/e2e/cart/add-to-cart.spec.ts.
