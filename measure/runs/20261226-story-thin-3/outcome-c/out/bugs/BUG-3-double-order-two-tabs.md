# BUG-3: One cart can be ordered twice from two tabs (not reproduced by hand)

- Requirement / expectation: Plain logic: one cart gives one order.
- Severity: major: duplicate charge and stock taken twice (critical harm, one step down: needs two submits in the same instant)
- Impact: The shopper is charged twice and gets two orders for one cart.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: shopper signed in, one copy of a well stocked book in the cart.

## Steps
1. Open Checkout in two tabs and fill both.
2. Press Place Order in both at the same instant (a program did this; a person cannot click two tabs at once; not tried by hand).

## Expected
One order; the second attempt is refused.

## Actual
Two CONFIRMED, PAID orders. Control: pressing one after the other gives one order and 'Cart is empty' in the second tab. With the last copy in stock the second is refused (stock guard works).

## Evidence
out/evidence/walk2.txt ('orders before 1 after 3'), out/evidence/api-probe3.txt, out/evidence/run3.txt

## Red test
`tests/e2e/cart/checkout-from-cart.spec.ts` — `npx playwright test tests/e2e/cart/checkout-from-cart.spec.ts -g "ordered twice" --project chromium`

## Duplicates and links
Duplicates: the other bugs of this run have different causes; the project's tracker was not searched (not reachable).

## Look around
A slow network on a single tab: the button is disabled while submitting (read in code, not walked).

The automated test tries it five times; it has passed once in an earlier single-attempt run (out/evidence/run8.txt), so it is a race.

Status: draft, not filed; seen only by this run.
