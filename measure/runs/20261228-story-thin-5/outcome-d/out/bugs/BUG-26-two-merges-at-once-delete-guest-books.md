# BUG-26: Two cart merges at once after sign-in can delete the guest books (not tried by hand)

- Severity: major: the chosen books vanish from both the guest cart and the account; it needs two merge requests overlapping (two tabs signing in at the same moment, or a repeated request), so one step below critical.
- Impact: the shopper signs in and finds the cart empty.
- Expected, and where it comes from: README: "Guest cart that follows you into your account at sign-in"; API description: "Move the guest cart into the signed-in user cart". The check plan the product owner approved: sending the merge again, also twice at once, changes no line beyond one merge.
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
The account cart is empty. A guest cart holds one book x3; the same browser has just signed in and the cart is not yet merged.

## Steps
1. Send POST /api/cart/merge twice at the same moment (done by a test; not tried by hand: the sign-in button is disabled while it works, so two tabs or a retried request would be needed).
2. Read the account cart.

## Expected
The account cart holds the book x3.

## Actual
Both requests answer without a server error and the account cart is empty.

Reproduced: intermittent. 3 of 30 repeats (run10), and once in the full run (run7). It passed in runs 1, 2 and 4: a timing race.

## Likely cause (from reading `../MyBooks/src/lib/services/cartService.ts`, `mergeGuestCart`)
The second merge reads the guest line before the first has finished, then finds the same line already moved to the account, treats it as the account's own, and deletes the "guest" line, which is that same row. This is a different fault from BUG-01 (which needs another book in the account cart) and from BUG-10 (adding, not merging).

## Evidence
- `out/evidence/runs/run10-merge-repeat.txt`
- `out/evidence/runs/run7.txt`

## Red tests
- `npx playwright test tests/api/cart/cart-merge.spec.ts --project=chromium --retries=0 --workers=1 --repeat-each=30 -g "repeating the merge changes nothing"` (one pass proves nothing; a fix needs all repeats green)

## Looked around
Merge repeated one after the other keeps the cart (green in all runs). Three scripted tries of two merges at once in the first look kept the book (`out/evidence/part1/p5b-badge-merge-errors.txt`).

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
