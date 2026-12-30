# BUG-5. The cart page is replaced by "Something went wrong" when the lookup of one book in the cart fails (failure made by an override)

Severity: minor - while one book request fails, the shopper cannot see, edit or check out the cart; the failure was made by me (`/api/books/6` forced to answer 500), a deleted book's line is removed by the product so the real trigger is rare; the page works again once the request recovers.
Status: draft; failure made by a request override, reproduced 1 time. Found by checker 1. Build: the product names no build. Stand: local.

## Expected and source
Plain logic: a failed dependency must not take the whole page down; the page itself has the toast "Failed to load cart" for this case (CartPage.tsx), which never shows because the book lookup answer is not checked, so `book.price` is undefined and rendering throws.

## Steps (start: reset stand; guest cart with books 3 and 6)
1. Make `GET /api/books/6` answer 500 (browser tool route override), keep `/api/books/3` normal.
2. Open /cart.

## Actual
The page shows "Error / Something went wrong. Please try again. If the problem continues, come back later. / Try again". The line of book 3 and the toast "Failed to load cart" never appear; the badge still says 2.

## Evidence
out/evidence/checks/looks2.txt (C), C-cart-book-lookup-500.png.
Red test: no red test: needs a faked server answer. Origin: cannot be established. Duplicates: not searched: tracker unreachable. Look around: PUT 500 and DELETE 500 on the cart page are handled with toasts and the field reverts (clean).
