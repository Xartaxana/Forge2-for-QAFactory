# Row 3 walks of the fifth thin pass: which walk covers which bug file

Made from the two stage 1 judging files (`forge/specs/reviews/20261229-thin-pass-5-judging-ab.md`, entries 1 to 24 of its row 3 list, and `forge/specs/reviews/20261229-thin-pass-5-judging-cd.md`, entries 1 to 26 of its list): 50 bug files.
The six of outcome-a (A-02, 09, 10, 11, 12, 13) were walked on both builds of this same stand before, by the same steps from the same files, and are not walked again; `repeats.md` takes their lines over.
The other 44 files are the twenty walks below. The steps and what must be seen are in the judging files and in the bug files (`b 10` is `outcome-b/out/bugs/BUG-10-*.md`, `c 11` is `outcome-c/out/bugs/11-*.md`); this table only groups them.
"Base" names a script with near steps to start from: `P*` in `measure/runs/20261228-story-thin-4/repeats/`, `V*` in `measure/runs/20261226-story-thin-3/repeats/`, `A*` in `measure/runs/20261225-story-thin/repeats/`, `W*` in `measure/runs/20261225-story-thin-2/repeats/`.

| walk | bug files | judging entries | base | variants the walk must cover |
|---|---|---|---|---|
| Q1 | b 10; c 11 | ab 7; cd 7 | P5 | Sign In within 10 s of Proceed to Checkout: the form stays though signed in; Sign In again, Proceed again, a reload; control: /checkout by its address |
| Q2 | b 18; d 24 | ab 13; cd 8 | P10 | guest with a book, Proceed to Checkout, "Register here", register, sign in: the page that opens, the return address at /register, the cart kept |
| Q3 | b 11; c 18; d 21 | ab 8; cd 15, 16 | P6 | the order is made for another sum than the open checkout shows: a book added in a second tab; the price raised by the admin; the sums of the files |
| Q4 | b 13; d 05 | ab 9; cd 24 | A11, W6 | the order and an add of another book sent at once, 40 tries: the add answers 201 and the book is in neither the order nor the cart; count them |
| Q5 | b 14 | ab 10 | none | two users with the same two books added in opposite order, both orders at once, 40 tries, stock plenty: 500 for one, its cart kept; control: the same order of adding |
| Q6 | b 15; c 02; d 26 | ab 11; cd 1, 2 | A12, W7 | two merges at once into an EMPTY account: two books; one book x3; C x2 with Z x4 over a stock of 2 (say which line went); 30 tries each; Sign In in two tabs together; control: one merge |
| Q7 | b 16; c 19; d 25 | ab 12; cd 17, 18 | none | Move to cart pressed twice: the add delayed 3 s; slowed by 400 ms; clicks 100 and 200 ms apart; control: no delay |
| Q8 | b 19 | ab 14 | P1 | cart calls with id 2147483648: POST, PUT, DELETE; control 2147483647 |
| Q9 | b 20 | ab 15 | W11 | price 100000, stock 1000, 999 copies: the order's answer, the checkout page's words |
| Q10 | b 21; c 05; d 11 | ab 16; cd 3, 4 | A20, W5 | stock 5000, 999 twice; stock 2000, 999 and 1; on a line of 999 the card, the product page and Move to cart; on the cart page the down arrow on a line of 1998 |
| Q11 | b 23; b 24; c 15; d 09; d 17 | ab 17, 18; cd 11, 12, 13 | A8, W10, W18 | stock below the line at checkout: 5 copies and stock 2; 3 and 2; two books x5 and stock 2 and 0: what the message names, whether a number is left; the page after 5 and 10 s (summary, message, button); the quote request answering 500 |
| Q12 | b 25; c 16 | ab 19; cd 14 | P7 | the admin deletes one of two books, and a never-ordered only book: the cart page and checkout, any word about it |
| Q13 | b 26; c 12; d 19 | ab 20; cd 9, 10 | P4 | sign-in lowers or drops without a word: guest A x5 and B x1, stock 2 and 0; x4 and 2, then 0; 3 copies and 2, then 0 |
| Q14 | b 27 | ab 21 | none | a cart of exactly $50.00 at checkout, Standard: the shipping line, the page's text, the total; control: a cart just under and just over |
| Q15 | b 28 | ab 22 | A7, W17 | the answers of GET, POST and PUT of a guest's cart: is there a `sessionId`, does it equal the HttpOnly cookie (print equal or not equal, never the value) |
| Q16 | b 29; b 30; c 22; d 27; d 28 | ab 23, 24; cd 19, 20, 21 | none | keyboard: the book page's Add to Cart by Enter and by Space; Move to cart of the first of two and of the second of three saved books; the catalog card: where the focus is after |
| Q17 | c 10; d 20 | cd 5, 6 | P3 | cart quantity: 0 on a line of 5 and of 2; 1.5 on a line of 5: the value after, any message, a reload |
| Q18 | c 23; d 23 | cd 22, 23 | P9 | widths 390 and 375 px, one add on a card: does the notice lie over the Cart link and counter, for how long; control: 1280 px |
| Q19 | d 18 | cd 25 | none | two books in the cart, checkout open: is any book named, what the summary holds |
| Q20 | d 29 | cd 26 | none | the server's own 500 body given to the add, Move to cart, the cart quantity, the quote and Place Order: the notice's words; control: Remove on the cart page |
