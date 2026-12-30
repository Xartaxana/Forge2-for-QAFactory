# MB-214 "In stock only": test cases

Start of every case unless it says otherwise: the stand `local` running the story, data reset to the seed
(`bash ../reset-stand.sh`): 38 books, "Out of Print Classic" has 0 copies (9.99, Classics, Anonymous),
"Last Copy" has 1 copy (20.00, Mystery, Anonymous). Visitor: a guest on a desktop browser. Data is given by
the reset; accounts are the stand's (`USER_EMAIL`, `EMAIL_USER` in `.env`). Cases that change stock or place
orders run alone and end with the reset.

## The catalogue shows only books in stock when the box is on
CHK-15 | REQ-1, 2, 3, 4, 5, 7, 8, 9, 39 | e2e_ui | auto
1. Open the catalogue. Expected: the box "In stock only" beside the filters is off.
2. Read the heading and walk every page. Expected: 38 books, "Out of Print Classic" among them.
3. Go to page 1 and tick the box. Expected: list, heading and address change at once, without Apply or reload.
4. Walk every page. Expected: no sold-out book; "Last Copy" is listed.
5. Count the cards over all pages. Expected: equals the heading count, 37; "Page x of 4" matches the pages.
6. Go to page 1 and untick the box. Expected: 38 books, "Out of Print Classic" is back.

## Switching the box returns to page 1
CHK-1 | REQ-24, 25 | e2e_ui | auto
1. Open `/?page=2`, tick the box. Expected: page 1, first card is the first in-stock book by title, no page in the address.
2. Open `/?inStock=true&page=2`, untick. Expected: page 1, first card is the first book by title, no page in the address.
3. Open `/?page=4`, tick. Expected: page 1.

## GET /api/books lists and counts by inStock
CHK-2 | REQ-32, 33, 34, 35 | api | auto
1. GET with `pageSize=100`, without inStock and with `inStock=false`. Expected: all 38.
2. GET with `inStock=true&pageSize=100`. Expected: exactly the books of step 1 with copies; total equals their number.
3. GET with `pageSize=37`, `inStock=true` then `false`. Expected: total 37 and 1 page; total 38 and 2 pages.
4. GET `inStock=true&page=99`. Expected: the last in-stock page, not empty.
5. GET with each of `yes`, `TRUE`, `1`. Expected: 400 VALIDATION_ERROR.

## A link with the box on shows the same list
CHK-7 | REQ-19, 20, 21, 22 | e2e_ui | auto
1. Choose category Mystery and tick the box. Expected: the address carries `inStock=true`.
2. Open that address in a new browser session. Expected: box on, same titles, order and count.
3. Reload. Expected: the same.
4. Untick. Expected: no `inStock` in the address.
5. Open the new address in a new session. Expected: box off, full list.

## Back and Forward keep box and list together
CHK-8 | REQ-23 | e2e_ui | manual
1. Tick the box, go to page 2, untick. Expected: each step shows its box, list, count and address.
2. Press Back three times, then Forward three times. Expected: each step shows again what it showed.

## A stock change shows on the next load
CHK-9 | REQ-6, 35 | e2e_ui | manual
1. As a signed-in user order the only copy of "Last Copy"; reload `/?inStock=true&author=Anonymous`. Expected: it is gone.
2. With the box on and 36 books in stock look at the pages. Expected: 3 full pages, no empty fourth.
3. As admin set a listed book to 0 and load the list again; set it back to 1 and reload. Expected: omitted, then listed; count follows.
4. Open `/?inStock=true&page=4` with 36 in stock. Expected: page 3 with books, address says page 3.
5. Open the admin book list. Expected: sold-out books are still there.

## An empty result says so and offers a way out
CHK-10 | REQ-16, 28 | e2e_ui | manual
1. Set author Anonymous, max price 9.99, box on. Expected: "No books found", no card.
2. As admin set all Poetry books to 0, then every book to 0, and look with the box on. Expected: the same.
3. Press View All Books. Expected: box off, filters empty, all 38.

## The box works by label and keyboard
CHK-12 | REQ-31 | e2e_ui | manual
1. Click the label text. Expected: the box switches and the list follows.
2. Tab to the box, press Space. Expected: it switches, focus stays visible on it.
3. Look at widths 375, 768, 1024. Expected: label and box readable, not clipped.

## Catalogue page buttons behave as before
CHK-13 | REQ-36, 37 | unit and screen | manual
1. Compare the page-number function of main and of the story for 1..30 pages. Expected: same entries.
2. Open `/?pageSize=4` and `/?pageSize=4&inStock=true`; use numbers, previous and next on first, middle and last pages. Expected: one page per step, ends disabled, box kept.
3. Search with a one-page result. Expected: no pagination.

## The served API description lists inStock
CHK-14 | REQ-41 | api | manual
1. GET `/api/openapi`, read the parameters of GET `/api/books`. Expected: `inStock` with values true and false.

## The box works with the other filters and Clear removes it
CHK-16 | REQ-17, 18, 26, 27, 40 | e2e_ui | auto
1. Tick the box, sort by price high to low, go to page 2. Expected: box on, no sold-out book, sorted.
2. Search "Anonymous", choose Mystery, set author and prices, Apply. Expected: box stays on, no sold-out book.
3. Untick, tick. Expected: the other choices stay in the controls and the address.
4. Press Clear. Expected: all filters empty, box off, no `inStock` in the address, 38 books.
5. Look for Clear with nothing on; tick the box only; press Clear. Expected: not offered; offered; box off.

## A book is listed only when it meets the box and every filter
CHK-17 | REQ-10..15 | api | auto
Data: search Anonymous; category classics; author anonymous; minPrice 20, 20.01; maxPrice 9.99, 9.98; all together.
1. For each row GET the list without and with `inStock=true`. Expected: the second is the first minus books with 0
   copies, total matching; each book meets the filter; a book priced at a bound is listed, one outside is not.

## Fast switching and a failed load
CHK-18 | REQ-29, 30 | exploratory | manual (no case: walked as exploration)

## Signing in from a filtered list returns to it
CHK-20 | REQ-42 | e2e_ui | auto
1. As a guest open `/?category=mystery&inStock=true`. Press Login and sign in as the user.
   Expected: the same list and address, box on.
2. Sign out, open `/?inStock=true&page=2`, press Login and sign in. Expected: page 2 with the box on.

End: nothing is created (cases with orders or stock changes reset the stand).

## The tab title says when "In stock only" is on
Added requirement (the product owner's second reply) | e2e_ui | auto
1. As a guest open `/`. Expected: the tab title does not mention the filter.
2. Tick "In stock only". Expected: the title says the filter is on.
3. Untick it. Expected: the title no longer says so.
4. Open `/?inStock=true`. Expected: the title says the filter is on.
