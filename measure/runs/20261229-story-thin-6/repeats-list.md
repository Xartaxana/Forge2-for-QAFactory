# Row 3 walks of the sixth thin pass: which walk covers which bug file

Made from the two stage 1 judging files (`forge/specs/reviews/20261230-thin-pass-6-judging-ab.md`, 25 entries, and `forge/specs/reviews/20261230-thin-pass-6-judging-cd.md`, 30 entries).
The same stand and the same two builds were walked in the fifth pass (`measure/runs/20261228-story-thin-5/repeats/`: Q1 to Q20, and `earlier/` E1 to E6 for outcome-a). A bug file whose steps one of those walks already made, on both builds, is taken over from it; another number of copies or another width is no other step. What none of them made is walked here, N1 to N10.
`b 10` is `outcome-b/out/bugs/BUG-10-*.md`, and so on; the steps and what must be seen stand in the judging files and the bug files.

## Taken over
| walk of the fifth pass | bug files of this pass |
|---|---|
| E1 to E5 | a 11, a 10, a 02, a 09, a 13 (a 12 is card 14 by the Lead's ruling) |
| E1 | c 02; d 13 |
| Q1 | b 12; c 20; d 07 |
| Q2 | b 28; d 23 |
| Q3 | b 15; c 25 |
| Q4 | b 16 (the add); c 26; d 02 |
| Q5 | b 19 |
| Q6 | b 13 |
| Q7 | b 24; c 10; d 17 |
| Q8 | c 15 |
| Q9 | b 18; c 18 |
| Q10 | b 29; c 14 |
| Q11 | b 10; d 26; d 27 |
| Q12 | b 25 |
| Q13 | b 26; c 03; d 12 |
| Q14 | b 30 |
| Q17 | c 12 |
| Q18 | b 27; c 30; d 25 |

## Walked here
| walk | bug files | base | variants the walk must cover |
|---|---|---|---|
| N1 | b 17; c 16 | Q9 | a verified user whose cart holds only a book priced 0: checkout by the page and POST /api/orders; control: a paid book beside it |
| N2 | b 20 | Q18 | a browser with no cookies, latency 800 ms: two books added from Home 0.3 s apart; control: no latency, 3 s apart |
| N3 | b 22 | Q3 | stock 15, the admin's edit form open, a user orders 2, the admin saves a changed title only: the stock after; control: the form opened after the order |
| N4 | b 23; c 21; d 16 | Q11 | 3 copies in the cart, stock lowered to 1, then to 0: every word of the cart page on stock, for a guest and for an account |
| N5 | c 17; d 21 | Q9 | one book priced 100000 in a verified user's cart, /checkout opened: the page's text and the console's error; control: a price of 9999 (99999, named here at first, breaks the page too: with tax the total passes 100000) |
| N6 | c 27; d 20 | Q7 | a browser with no cookies, the answer of the first GET /api/cart held 5 s, Add to Cart on the book page and on a catalog card before it comes; control: no hold |
| N7 | d 18 | Q7 | a cart of two lines, DELETE delayed 2 s, a double click on one line's Remove: the messages and what is left; control: one click |
| N8 | b 11 | Q8 | id 99999999999 on POST /api/cart, 2147483648 on PUT and DELETE, the same on wishlist and orders; control: 9999 |
| N9 | d 19 | Q10 | stock 1500: 998, then 1, then 1; 500 twice; a guest cart merged into an account line of 999 |
| N10 | d 06 | Q3 | checkout open on a price of 20.00, the admin sets 25.00, then in a second try 12.00: the sum shown and the sum of the order |
