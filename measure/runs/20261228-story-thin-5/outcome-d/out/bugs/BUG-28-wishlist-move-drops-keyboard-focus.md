# BUG-28: After a keyboard "Move to cart" the focus falls out of the wishlist

- Severity: low: no element is focused; in Chromium the next Tab still reaches the next saved book.
- Impact: a keyboard user loses their place in the wishlist on every move.
- Expected, and where it comes from: the owner's answer: "After a book is added from the keyboard, the focus must stay where the shopper was, so that they can go on from the same place." The pressed button leaves with its book, so this report reads it as: the focus goes to a neighbouring saved book.
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (what the application answers); stand: local (BASE_URL in .env)
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
Signed in, three or more books in the wishlist.

## Steps
1. Open Wishlist and Tab to "Move to cart" of the second book.
2. Press Enter.

## Expected
The focus is on a control of a neighbouring saved book.

## Actual
The book moves, the focus is on the page body. The next Tab goes to the next book's link.

Reproduced: the scripted keyboard walk and the test.

## Evidence
- `out/evidence/part3/walk-wishlist.txt`
- `out/evidence/part3/focus-wishlist-middle.png`
- `out/evidence/runs/run11.txt`

## Red tests
- `npx playwright test tests/e2e/cart/wishlist-move.spec.ts --project=chromium --retries=0 -g "focus stays in the wishlist"`

## Looked around
Book page: separate report. Catalog card keeps the focus.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
