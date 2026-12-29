# BUG-08: After signing out in another tab, Add to Cart still reports success and fills a guest cart

- Severity: major: needs a second tab, which shoppers on shared computers do use.
- Impact: the shopper believes the book is in their account cart; the next person at the browser sees it.
- Expected, and where it comes from: Product owner: after a sign-out in another tab the person must not get an answer of success with the book in a guest cart; the application must ask the user to sign in.
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
Signed in; a book page, the catalog or the wishlist open in one tab.

## Steps
1. Sign out in a second tab.
2. Press the add button in the first tab.

## Expected
A request to sign in; nothing added.

## Actual
"Book added to cart" / "Moved to cart"; the book is in a guest cart.

Reproduced: Fails in every full run of the suite (run4) and in the scripted look.

## Manifestations
- Book page.
- Catalog card.
- Wishlist.

## Evidence
- `out/evidence/part1/p4-signout-page.png`
- `out/evidence/part1/p4-signout-card.png`
- `out/evidence/part1/p4-signout-wishlist.png`
- `out/evidence/runs/run4.txt`

## Red tests
- `npx playwright test tests/e2e/cart/cart-sign-in.spec.ts --project=chromium --retries=0 -g "an add after sign-out in another tab"`

## Looked around
The same presses signed in add to the account.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
