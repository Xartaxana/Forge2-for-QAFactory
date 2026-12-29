# BUG-13: When moving the guest cart fails at sign-in, the page says only "Successfully logged in!"

- Severity: minor: needs a server failure at that very moment (made here by a test).
- Impact: the shopper finds an empty cart with no explanation.
- Expected, and where it comes from: product owner's answer: "If merging the guest cart at sign-in fails, the user must be told so in words."
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
Guest cart with one book; the account cart empty.

## Steps
1. Make POST /api/cart/merge answer 500 (a test does this; a person cannot).
2. Sign in.
3. Open Cart.

## Expected
A message that the books were not moved.

## Actual
"Successfully logged in!" and an empty cart.

Reproduced: Fails in every full run of the suite (run4) and in the scripted look.

## Evidence
- `out/evidence/part1/p5-g4.png`
- `out/evidence/part1/p5b-badge-merge-errors.txt`
- `out/evidence/runs/run4.txt`

## Red tests
- `npx playwright test tests/e2e/cart/cart-sign-in.spec.ts --project=chromium --retries=0 -g "a failed merge is told"`

## Looked around
Whether the guest books are moved at a later sign-in was not tried.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
