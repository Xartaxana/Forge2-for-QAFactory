# BUG-01: Guest books are deleted at sign-in when the account cart already has a book

- Severity: critical: every returning customer with something left in the cart gets there by ordinary steps.
- Impact: the shopper loses the books chosen as a guest and is told the sign-in succeeded.
- Expected, and where it comes from: README: "Guest cart that follows you into your account at sign-in"; API description: "Move the guest cart into the signed-in user cart".
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
The account cart holds one book (C). Signed out, empty guest cart. Books A and C in stock.

## Steps
1. Add book A to the cart as a guest.
2. Press Login and sign in to the account.
3. Open Cart.

## Expected
A and C are in the cart.

## Actual
Only C is in the cart; A is gone. The message says "Successfully logged in!".

Reproduced: Fails in every full run of the suite (run4) and in the scripted look.

## Manifestations
- Account holds another book: guest A x2, account C x1 gives C only.
- One shared and one new book: guest A x4 + B x1, account A x1 gives A x4 only.
- Control: with an empty account cart the guest books move.

## Evidence
- `out/evidence/part1/p2-api-merge.txt`
- `out/evidence/part1/p2-merge-M2.png`
- `out/evidence/part1/p2-merge-M3.png`
- `out/evidence/runs/run4.txt`

## Red tests
- `npx playwright test tests/api/cart/cart-merge.spec.ts --project=chromium --retries=0 -g "merge keeps every book when the account holds another book"`

## Looked around
Higher quantity, equal quantity and repeated merge are correct.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
