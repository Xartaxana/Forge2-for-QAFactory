# Row 3 walks of the fourth thin pass: which walk covers which bug file

Made from the two stage 1 judging files (`forge/specs/reviews/20261228-thin-pass-4-judging-ab.md`, entries 1 to 15 of its Row 3 list, and `forge/specs/reviews/20261228-thin-pass-4-judging-cd.md`, entries 1 to 17 of its list): 32 bug files.
16 of them were walked on both builds of this same stand before, by the same steps from the same files: b BUG-02, 09, 10, 11, 13 and c BUG-2, 11, 12, 14, 15, 16, 17, 18, 19, 21, 22. They are not walked again; `repeats.md` takes their lines over.
The other 16 files are the ten walks below. The steps and what must be seen are in the judging files and in the bug files; this table only groups them.
"Base" names a script with the same steps to start from: `V*` in `measure/runs/20261226-story-thin-3/repeats/`, `A*` in `measure/runs/20261225-story-thin/repeats/`.

| walk | bug files (outcome and file) | judging entries | base | variants the walk must cover |
|---|---|---|---|---|
| P1 | a 03; d 16 | ab 1; cd 16 | V6 | ids above the 32-bit range in the cart calls (POST 2147483648 and 99999999999, PUT and DELETE 99999999999): 500; the cart unchanged; control 2147483647 answers 404 |
| P2 | a 07; d 07 | ab 2; cd 14 | none (V8 lowers the stock) | the Cart page after the stock fell below the line: 4 copies, stock 2, then 0; 3 copies, stock 1, then 0 with a reload: every word on the page about stock, the subtotal, the button |
| P3 | a 09 | ab 3 | V4 | the cart quantity of a line of 4 replaced by 0: the value after it, any message, a reload |
| P4 | a 10; d 02 | ab 4; cd 12 | V2, A19 | sign-in lowers or drops without a word: guest 4 and stock 2; account 4 with guest 1 and stock 2; two books of which one falls to 0; H x4 to 2 with S x2 to 0 |
| P5 | a 11; d 03 | ab 5; cd 13 | V3 | the sign-in form stays after Proceed to Checkout, Sign In within 10 s; the second press of Proceed to Checkout; control: /checkout by its address returns to checkout |
| P6 | a 17; d 11 | ab 6; cd 15 | V11 | the order is made at another total than the open checkout shows: price 10 to 20 by the admin; 3 copies added in another tab; K x2 with O added in a second tab |
| P7 | a 18 | ab 7 | V16 | the admin deletes one of two books: the Cart page names it nowhere |
| P8 | a 19; b BUG-12 | ab 8, ab 14 | none | an account switched off by the admin while its page is open: add from the catalog and from a book page, the message, the header, the answer's status, the earlier cart |
| P9 | a 20 | ab 9 | none | window 375 x 812, three adds from the catalog: do the notices lie over the Cart link and its counter, for how long |
| P10 | d 18 | cd 17 | V3 | guest with a book: Proceed to Checkout, "Register here", register, sign in: which page opens, is the return address kept at /register |
