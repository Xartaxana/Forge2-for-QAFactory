# Row 3 walks of the third thin pass: which walk covers which bug file

Made by the operator from the two stage 1 judging files (`forge/specs/reviews/20261227-thin-pass-3-judging-ab.md`, entries 1 to 15 of its Row 3 list, and
`forge/specs/reviews/20261227-thin-pass-3-judging-cd.md`, the rows of its Row 3 list). 38 bug files, 17 walks: files of one place share a walk that walks every variant the files name.
The steps and what must be seen are in the judging files and in the bug files themselves; this table only groups them. "Base" names a script of an earlier pass with the same steps
(`W*` in `measure/runs/20261225-story-thin-2/repeats/`, `A*` in `measure/runs/20261225-story-thin/repeats/`).

| walk | bug files (outcome and file) | judging entries | base | variants the walk must cover |
|---|---|---|---|---|
| V1 | a bug-02; b BUG-11; d BUG-10 | ab 1, ab 14; cd row "d BUG-10" | W9 | a sold-out book stays in the account cart after sign-in: with the same book in the guest cart, and with the book in the account cart only |
| V2 | a bug-03; b BUG-10; d BUG-9 | ab 2, ab 13; cd row "d BUG-9" | A19 | guest quantity above the stock is cut at sign-in, and a guest book of stock 0 is removed, with no message but the sign-in one |
| V3 | a bug-05; b BUG-02; c BUG-14; d BUG-7 | ab 3, ab 11; cd row "c BUG-14, d BUG-7" | A9 | the sign-in form stays after signing in from Proceed to Checkout; Sign In pressed within 10 s of the button; the second press; a full load of /checkout; a reload of the stuck page |
| V4 | a bug-08; c BUG-22 | ab 4; cd row "c BUG-22" | W2 | the cart page quantity field with 0, -1 and 1.5, typed and left, then a reload |
| V5 | a bug-09; c BUG-19; d BUG-23 | ab 5; cd row "c BUG-19, d BUG-23" | W5, A20 | a line of 999 grows to 1000 and 1001 by Add to Cart on the card, on the book page and by Move to cart; a change to 1000 is refused; the order of the line of 1000 |
| V6 | a bug-10; c BUG-12; d BUG-24 | ab 6; cd rows "c BUG-12", "d BUG-24" | W1, A14 | ids above the 32-bit range in the cart, wishlist, books and orders calls answer 500; 2147483647 answers 404 |
| V7 | a bug-15; d BUG-21 | ab 7; cd row "d BUG-21" | none | a client with no cookie sends two (then three) adds of different books at once: all answer 201, the cart holds one book |
| V8 | a bug-19; a bug-20; b BUG-09; c BUG-11; d BUG-13 | ab 8, ab 9, ab 12; cd rows "c BUG-11", "d BUG-13" | A8, W10, W18 | checkout with a cart above the stock: the message names the book with no count, the Order Summary stays a placeholder after it fades, Place Order; stock lowered to 1, to 0, and two short books |
| V9 | a bug-21 | ab 10 | none | a double click with no pause on a card's Add to Cart: the success message and a red "Already exists" together, answers 201 and 409, 1 copy |
| V10 | b BUG-13 | ab 15 | none | 1 copy in the cart, a double click on the book page's Add to Cart: 2 copies and one success message |
| V11 | c BUG-2; d BUG-2 | cd row "c BUG-2, d BUG-2" | none | the order is placed at a sum other than the one on the checkout screen: the price raised, another tab adds a book, one of two books deleted by the admin |
| V12 | c BUG-15; d BUG-22 | cd rows "c BUG-15", "d BUG-22" | A11, W6 | an order and an add of another book sent together: the added book is in neither the order nor the cart (30 lines and 20 to 100 ms; one book and 60 rounds) |
| V13 | c BUG-16 | cd row "c BUG-16" | none | two buyers with the same two books added in opposite order place their orders at the same instant, 10 tries: one answers 500; added in the same order, none |
| V14 | c BUG-17; d BUG-20 | cd row "c BUG-17, d BUG-20" | A12, W7 | two POST /api/cart/merge at once, 20 tries: both answer 200 and guest books are missing |
| V15 | c BUG-18 | cd row "c BUG-18" | none | the order of a book whose price the admin set to 0 answers "Internal server error"; with 0.01 it passes |
| V16 | c BUG-21; d BUG-12 | cd row "c BUG-21, d BUG-12" | none | the admin deletes one of two books in a cart: the line is gone with no message on the cart page and at checkout, the rest is ordered |
| V17 | d BUG-8 | cd row "d BUG-8" | none | a double click on Remove of the upper of two lines, about 150 ms between the clicks, removes both lines |
