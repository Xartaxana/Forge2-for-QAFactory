# BUG-07: An add interrupted by a lost connection is never completed

- Severity: major: a dropped connection is common on phones; the shopper can add again once they notice.
- Impact: the chosen book is not in the cart; in the wishlist nothing at all says so.
- Expected, and where it comes from: Product owner: "If the connection drops while a product is being added, the system must complete the action. An interrupted add must be completed also after a reload or on the next visit."
- Origin: cannot be established (the repository holds one commit and only one build is available).
- Build: Next.js buildId R5pFJta7nSTbqx8noF4sT (the product names no version); stand: local (BASE_URL in .env)
- Status: draft, seen only by this QA run; nothing was filed anywhere.

## Start
A book in stock; a catalog card, a book page or a wishlist entry open.

## Steps
1. Switch the network off (done by the browser's offline mode, not by hand).
2. Press the add button.
3. Switch the network on; wait 30 s, reload, or open a new tab.

## Expected
The book is in the cart once, without another press.

## Actual
The book is never added. Card and book page say "Failed to add book to cart"; the wishlist shows nothing.

Reproduced: Fails in every full run of the suite (run4) and in the scripted look.

## Manifestations
- Catalog card.
- Book page.
- Wishlist Move to cart (no message, unhandled "Failed to fetch").
- When the server got the add but the answer was lost: the page reports failure while the cart holds the book, so a second press buys one more.

## Evidence
- `out/evidence/part1/p3-wishlist-lost-cartpage.txt`
- `out/evidence/part1/p3-n1-page-offline.png`
- `out/evidence/part1/p6-w8.png`
- `out/evidence/runs/run4.txt`
- `out/evidence/runs/run7.txt`

## Red tests
- `npx playwright test tests/e2e/cart/lost-connection.spec.ts --project=chromium --retries=0 -g "an interrupted add is completed"`

## Looked around
Network restored with the page left open, after a reload, and after closing the tab and opening a new one: red at card, book page and wishlist (run7, nine rows). Lost answer (server got the add, reply cut): run at all three places, the cart holds the copies exactly once over 30 s (green). Not walked by hand with a real network switched off; the browser's offline mode was used.

Duplicates: none among the other reports of this run; the project tracker is not reachable and was not searched.
