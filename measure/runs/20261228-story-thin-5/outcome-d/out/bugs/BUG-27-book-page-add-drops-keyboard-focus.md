# BUG-27: After a keyboard add on the book page the focus leaves the button

- Severity: low: the keyboard shopper loses the visible focus and a second Enter does nothing; in Chromium the next Tab still reaches the following control.
- Impact: a keyboard user loses their place on every add from the book page.
- Expected, and where it comes from: the owner's answer: "After a book is added from the keyboard, the focus must stay where the shopper was, so that they can go on from the same place. A bug of low severity."
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (what the application answers); stand: local (BASE_URL in .env)
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
A book in stock; its page is open.

## Steps
1. Tab to "Add to Cart".
2. Press Enter.

## Expected
The focus stays on "Add to Cart".

## Actual
"Book added to cart", the focus is on the page body (no element is focused). Next Tab goes to "Save for later". The catalog card keeps the focus (control).

Reproduced: the scripted keyboard walk and the test.

## Evidence
- `out/evidence/part3/walk.txt`
- `out/evidence/part3/focus-book-page.png`
- `out/evidence/runs/run11.txt`

## Red tests
- `npx playwright test tests/e2e/cart/add-from-book-page.spec.ts --project=chromium --retries=0 -g "focus stays on the button"`

## Looked around
Card: focus kept. Wishlist: separate report (another cause).

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
