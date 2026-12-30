# Signing in deletes the books chosen as a guest when the account cart already has something

- Severity: critical: chosen books vanish silently, on the ordinary path of a returning customer who shops before signing in.
- Impact: the shopper loses the books they chose and the shop loses the sale.
- Requirement: Owner: "Different books of the guest cart and of the account cart all stay."
- Expectation from: owner answer (question 1, 3): different books of the guest cart and of the account cart all stay; README: guest cart follows you into your account
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: searched this work's 19 drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
An account; books A and C in stock.

## Steps
1. Sign in, put book A into the cart, sign out
2. As a guest add 2 copies of book C
3. Sign in again and open the cart

## Expected
A and C (2 copies) are in the cart.

## Actual
Only the account books are there; C is deleted, with no message.

## Breaks at
an account cart that already holds a line: with an empty account cart one sign-in keeps everything.

## Cause (from reading the code)
Code reading (CartService.mergeGuestCart): a guest line with no account counterpart is deleted when the account already has any line.

## Looked around
Same cause with two merge requests at once on an empty account cart: the second sees the first book in the account and deletes the other one. With an empty account cart a single merge keeps everything (navbar, redirect, registration rows pass).

## Red test
`NODE_ENV=prod npx playwright test tests/api/cart/cart_merge_orders.spec.ts --project=chromium --retries=0 -g "merge keeps guest-only books"` (tests/api/cart/cart_merge_orders.spec.ts "merge keeps guest-only books beside an account cart"; cart_rules.spec.ts "two merges at once keep one copy of each book")

## Evidence
- out/evidence/run-full.txt
- out/evidence/p1-merge-nonempty.txt
- out/evidence/p1-merge-nonempty-after.png
