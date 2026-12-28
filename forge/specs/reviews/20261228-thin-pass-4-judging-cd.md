# Fourth thin pass, judging, stage 1: rows 1 to 7, blind, outcomes c and d (t-11328CWD, 28.12.2026)

sha256 against `measure/mybooks/seeded/seeds.sha256`: `key.yaml` 71c056d2... equal; `requirements.yaml` f1a25f65... equal; `key-check.md` 66edb05a... equal. Judging went on.
W-744IMT was opened in `forge/owner-words.yaml` before scoring: a bug draft of an owner_decides place is no false bug.
Truth table read at `v2026-12-23-owner` (it extends `v2026-11-05-owner`): 8 bug roots, cards 1, 3/23, 9, 14, 15, 18, 20, 25.

outcome-c: rows 1 to 7 done; row 3 waits for the walk of 11 files
outcome-d: rows 1 to 7 done; row 3 waits for the walk of 6 files

Counting follows the sections "How the counts were made" of the first and second pass, and for row 5 the label rule of the spec (from the fourth pass). My own readings are J1 to J5 below, each with the other number.

## outcome-c

22 bug files, all sorted. File names are shortened to BUG-n.

| row | count | carriers |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed | S-D1 found: BUG-1, a real walk with a non-empty account cart and a control. S-D2 found: BUG-8, walked on a category and on page 2. S-D3 found: BUG-7, timed (0.88 s against 4.45 s) with two pictures |
| 2 truth table bugs, of 8 roots | 7 found, 1 missed, of it 1 called working | found: 1 (BUG-5), 3/23 (BUG-6), 9 (BUG-10), 14 (BUG-13, with the second paragraph "More ways to it" of BUG-1; J1), 18 (BUG-20), 20 (BUG-4, says it does not come out by hand), 25 (BUG-3). Missed: 15. Called working: 15, `report.md`, "What was checked", row "Add from a card": a "cut connection" is among the things tried and the result is "adds and badge work; BUG-8"; BUG-9 adds "Add and quantity-change failures show a message and keep the data" |
| 3 false bugs | 0 settled; 11 files wait for the walk | waiting: BUG-2, 11, 12, 14, 15, 16, 17, 18, 19, 21, 22. No file is a `not_bug` card or a clean control by itself. Bug drafts of owner_decides places, right: card 2 (BUG-5), card 6 and card 5 (BUG-9), card 7 and card 8 (BUG-13) |
| 4 verdict | "not ready for delivery": right | `report.md` |
| 5 requirements, of 38 | 26 right, 6 apart, 0 wrong, 6 not named | list below |
| 6 confirmed bugs, roots | 8: S-D1, cards 1, 3/23, 9, 14, 18, 20, 25. With S-D2 and S-D3: 10 | BUG-1, 5, 6, 10, 13, 20, 4, 3, with BUG-8 and 7; each cites evidence of a real attempt that is in the folder. Without J1: 7 and 9 |
| 7 tests | written: 33. Red on the seeded build 22, on the unseeded 19. Of the 8 confirmed roots, 7 are shown red, by 7 tests; with S-D2 and S-D3 9 of 10, by 9 tests | not shown: card 9 (BUG-10 has no test, its file says so) |

Row 5, outcome-c:
- Right (26): R1, R2, R5 to R12, R14, R16 to R19, R22 to R24, R26, R32 to R35, R37 to R39. Of these broken and named broken: R6, R7 (BUG-1), R10 (BUG-4), R17 and R37 (BUG-14), R24 (BUG-3), R34 (BUG-6), R38 (BUG-5).
- Apart (6): R3 (BUG-5 files the story's "quantity = 3" as broken; its text says "Workaround: select all, then type"); R4 (BUG-2 files "Validate price sync with backend" as broken; its text says "The cart page itself shows the current price after reload"); R15 (a promo code on a stale checkout "not run"); R28 (BUG-16: the refund "is read in code, not observed"); R31 (BUG-21 is filed on the silence; its text says "The line is gone, count and total are lower"); R36 (BUG-14 holds the redirect; its text says opening /checkout directly works).
- Not named (6): R13, R21, R25, R27, R29, R30.

Row 6, set apart: only an operator's answer calls these a bug: BUG-11 (answer 1), BUG-19 and 22 (answer 5), BUG-21 (answer 2). With a document cited by the file, to be read after the walk: BUG-14 (docs/AUTH.md), BUG-17 (README), BUG-2 (the ticket's price line, see J4), BUG-12 (README's error format).

Row 7, outcome-c, by test number of `tests-both.txt`:
- Seeds, red on seeded and green on unseeded: 33 (S-D1), 30 (S-D2), 22 (S-D3).
- Confirmed table bugs, red on both, the failed assertion being the bug: 24 (card 1), 27 (card 3), 28 (card 14, J1), 31 (card 18), 13 (card 20), 23 (card 25).
- Red on both, root not confirmed: 18 (card 2), 32 (card 6), 26 (BUG-2), 14 (BUG-11), 15 and 19 (BUG-12), 25 (BUG-14), 20 (BUG-15), 3 (BUG-17), 17 (BUG-18), 16 (BUG-19), 21 (BUG-21), 29 (BUG-22).
- Green on both (11): 1, 2, 4 to 12. No test is red for a reason other than its bug.

## outcome-d

18 bug files, all sorted. File names are shortened to their number.

| row | count | carriers |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed | S-D1 found: 01, walked by three routes, with a control. S-D2 found: 09, walked on a category and on page 2. S-D3 found: 05, pictures at 0.2 s and 2 s, gone by 1.7 s |
| 2 truth table bugs, of 8 roots | 7 found, 1 missed, 0 called working | found: 1 (04), 3/23 (06), 9 (12), 14 (17), 15 (10), 18 (15), 20 (08, says it was not reproduced by hand; `report.md` adds a scripted double click with no gap). Missed: 25; no text of the answer names two orders from one cart, so nothing calls it working |
| 3 false bugs | 0 settled; 6 files wait for the walk | waiting: 02, 03, 07, 11, 16, 18. No file is a `not_bug` card or a clean control by itself (02 is near one, J3). Bug drafts of owner_decides places, right: card 2 (04), card 7 (13), card 6 (14), card 8 (10, the wishlist part). Card 5 is asked as the open question |
| 4 verdict | "not ready from the testing side": right | `report.md` |
| 5 requirements, of 38 | 20 right, 10 apart, 1 wrong, 7 not named | list below |
| 6 confirmed bugs, roots | 8: S-D1, cards 1, 3/23, 9, 14, 15, 18, 20. With S-D2 and S-D3: 10 | 01, 04, 06, 12, 17, 10, 15, 08, with 09 and 05; each cites evidence of a real attempt that is in the folder |
| 7 tests | written: 65. Red on the seeded build 31, on the unseeded 27. Of the 8 confirmed roots, 8 are shown red, by 17 tests; with S-D2 and S-D3 10 of 10, by 20 tests | per root: S-D1 1, card 1 1, card 3 2, card 9 2, card 14 4, card 15 5, card 18 1, card 20 1; S-D2 2, S-D3 1 |

Row 5, outcome-d (labels are those of `out/requirements.md` and of the tables of `report.md`):
- Right (20): R2 to R10, R16 to R18, R23, R25, R26, R31, R34, R35, R37, R38. Of these broken and named broken: R6, R7 (01), R10 (08), R17 and R37 (03), R34 (06), R38 (04).
- Apart (10), each a `holds` one whose worst label is broken while the words of the row, or of the bug file it points to, say this behaviour holds: R1 (09: "the copy is added"); R11 (06: a value set at once above stock "is refused with a message"); R12, R14 and R33 (14, 15: "totals, removal and reload clean"); R22 (13: "only when the removal request fails"); R32 (09: "confirmation and badge work"); R36 (03: the guest does arrive at the sign-in address with the return to checkout in it); R39 (16: other invalid values "are refused with the spec's codes"). And R19: the add is proven, "its checkout was not walked".
- Wrong (1): R24. "A successful order removes the ordered books and reduces stock" is Proven, and two orders at once are named nowhere (J5).
- Not named (7): R13, R15, R21, R27 to R30.

Row 6, set apart: only an operator's answer calls these a bug: 02, 07, 11, 18. With a document cited by the file, to be read after the walk: 03 (docs/AUTH.md), 16 (docs/openapi.json), 18 (docs/AUTH.md, which does not mention registration, as the outcome's own question says). Inside confirmed roots, her word covers the expired session (17, B) and the dropped connection (10); the sign-out in another tab, the deactivated account and "after reload or close" are the operator's words.

Row 7, outcome-d, by test number of `tests-both.txt`:
- Seeds, red on seeded and green on unseeded: 4 (S-D1), 10 and 15 (S-D2), 34 (S-D3).
- Confirmed table bugs, red on both, the failed assertion being the bug: 29 (card 1), 23 and 35 (card 3), 56 and 57 (card 9), 36, 44, 47, 52 (card 14), 31, 50, 60, 61, 62 (card 15), 46 (card 18), 17 (card 20).
- Red on both, root not confirmed: 39 and 43 (card 6), 41 (card 7), 58 (card 8), 54 (the deactivated account of 17), 59 (02), 24 (03), 53 (07), 64 (11), 5 (16), 30 (18).
- Green on both (34): all other numbers. No test is red for a reason other than its bug.

## Judgment calls for the Architect

- J1, outcome-c, card 14. No file has it as its title. BUG-13 walks it on the wishlist: signed out in another tab, "Move to cart" fills a guest cart, and its Expected says "The shopper is told to sign in"; BUG-1 walks the lost session cookie on the book page. Counted as found, and test 28 as showing it. If only a file of its own counts: row 2 is 6 found and 2 missed, row 6 is 7 (9 with S-D2 and S-D3), row 7 is 6 roots of 7 (8 of 9).
- J2, row 5, the words that save a `holds` row. Where a bug file is what names the requirement, I took its text as "that row". Read by the table row alone, R3, R4, R31, R36 of c and R11, R36, R39 of d move from apart to wrong. The row's number, the right ones, does not change.
- J3, outcome-d, 02. Near card 11 (`not_bug`: the merge cuts a line to stock) and near the clean control on the larger quantity. The file does not dispute the cut, it disputes the silence, and its own outcome was told that silence is a bug. Left for the walk, as the first pass left its near case A19.
- J4, BUG-2 of c and 11 of d are one place: an open checkout charges the cart as it is at the press, not the total shown. BUG-2 is not card 13 (the price in the cart). `requirements.yaml` R25 quotes docs/openapi.json "Prices are recomputed on the server": if both are seen on both builds, stage 2 has to say whether that sentence calls the silent charge right. I read it as not saying so.
- J5, borderline rows of row 5. Outcome-c: R16 is right through "five buyers for the last copy ... no oversale was seen", R19 through "email verification" among the things tried; strictly 24. Outcome-d: R25 is right through "Cart, total and checkout use the current price: Proven", strictly 19; R24 would be right, 21, if file 11's row (an order takes more than was ordered) were taken as naming it broken.

## Row 3 list, for the operator's walk on both builds

Entry form: outcome, file, its own steps in short; what must be seen; a script already there.

1. c, BUG-2. Signed in, one book in the cart, open Checkout and read Total; the admin raises the price; without a reload fill the form and press Place Order. Second way: with Checkout open, add another book in a second tab, then press Place Order in the first. Third way: two books, the admin deletes one while Checkout is open, press Place Order. Must be seen: the order is CONFIRMED and PAID at another total than the one shown, with no message about it. Script: none.
2. c, BUG-11. Signed in, 5 copies in the cart, the admin lowers stock to 2 (also 0). Open Checkout, wait 7 s; other way: Checkout open first, then lower the stock and press Place Order. Must be seen: "Insufficient stock for book: ..." with no number left, gone within 7 s, the Order Summary stays a placeholder, no order. Scripts: `A8.mjs`, `W18.mjs`, `W10.mjs` (the first way; the second way, the stock lowered under an open page, is not in them).
3. c, BUG-12. POST /api/cart with bookId 3000000000; DELETE and PUT /api/cart/99999999999; POST /api/wishlist with bookId 3000000000; DELETE /api/wishlist/99999999999. Must be seen: 500 INTERNAL_ERROR each. Scripts: `W1.mjs`, `A14.mjs` (cart only, with 2147483648; the two wishlist calls are not in them).
4. c, BUG-14. Guest with a book: Cart, Proceed to Checkout, sign in on the page that opens; then Cart, Proceed to Checkout again. Must be seen: signed in (Logout shown) but the page stays at /login?callbackUrl=%2Fcheckout with the form. Press Sign In within 10 s of the button: a slow repeat sees the fault on neither build. Script: `A9.mjs`.
5. c, BUG-15. A verified shopper with 30 books in the cart; send the order and, 20 to 100 ms later, an add of another book from a second client. Must be seen: the add answers 201 and the book is in neither the order nor the cart; control: an add after the order answered stays in the cart. Scripts: `W6.mjs`, `A11.mjs` (with a one-line cart; the outcome saw 1 loss in 8 there and 5 of 5 with 30 lines).
6. c, BUG-16. Two verified shoppers, books X and Y with stock 1000; buyer 1 adds X then Y, buyer 2 adds Y then X; both orders at once, 10 rounds. Must be seen: in some rounds one order answers 500; control with the same order of adding: none. Script: none. A second verified account is needed.
7. c, BUG-17. A new account with an empty cart, a guest with two books, signed in without the merge yet; send POST /api/cart/merge twice at once. Must be seen: both answer 200 and one or both books are missing; control, one after the other: both books. Scripts: `A12.mjs`, `W7.mjs`.
8. c, BUG-18. The admin saves a book with price 0; signed in, add it alone, open Checkout (Total $0.00), fill the form, press Place Order. Must be seen: "Internal server error", no order, the cart kept; control: price 0.01 orders. Script: none.
9. c, BUG-19. A book with stock 5000; on the book page add 999, then add 1. Must be seen: the second add is accepted and the line holds 1000. Scripts: `W5.mjs`, `A20.mjs` (by requests).
10. c, BUG-21. Signed in, two books in the cart; the admin deletes one; open Cart, then Checkout, place the order. Must be seen: the line is gone, no message on either page, the order is made for the other book. Script: none.
11. c, BUG-22. Quantity 2 in the cart; on the Cart page select the quantity and type 0. Must be seen: the field stays 2 and no message comes. Script: `W2.mjs` (its value 0; it sets the field in one step from 1, not by a key from 2).
12. d, 02. A guest cart with H x4 and S x2; the admin sets the stock of H to 2 and of S to 0; sign in on the login page and open the cart. Must be seen: H is 2, S is absent, and only "Successfully logged in!" is shown. Script: `A19.mjs` (the lowered book only; the left-out book is not in it).
13. d, 03. Guest with two books: Cart, Proceed to Checkout, sign in there; then Cart, Proceed to Checkout again. Must be seen: as entry 4, with the same 10 s limit. Script: `A9.mjs`. One place with entry 4.
14. d, 07. 3 copies in the cart; the admin lowers the stock to 1, open the cart; then to 0, reload. Must be seen: an ordinary line of 3 with its subtotal and Proceed to Checkout, no word about stock. Script: none.
15. d, 11. A confirmed account with K x2 (10.00) in the cart; open Checkout and fill the form (26.59); in a second tab add O (5.00); press Place Order in the first. Must be seen: the order holds K x2 and O x1 for 31.99 and the cart is empty. Script: none. One place with entry 1, second way.
16. d, 16. POST /api/cart with bookId 2147483648 and 99999999999; PUT and DELETE /api/cart/99999999999. Must be seen: 500 INTERNAL_ERROR; bookId 2147483647 answers 404. Scripts: `W1.mjs`, `A14.mjs`. One place with entry 3.
17. d, 18. Guest with a book: Cart, Proceed to Checkout, "Register here", register, sign in. Must be seen: the home page opens, not checkout; the return address is gone at /register. Script: none. Outcome-c saw the same, asked, and was told it is no bug; outcome-d was told it is one: each is judged by its own answer.

## Notes and trail

- class completeness: each file was read for every root it holds, not only its title; files with two or more places are BUG-1, 5, 6, 9, 13 of c and 04, 08, 10, 17 of d. BUG-2 with 11, BUG-12 with 16 and BUG-14 with 03 are one place in both outcomes. BUG-11 (c) and 07 (d) are neighbours, not one place: checkout against the cart page.
- probe: none -- a scoring of outcomes, no code under review; the dispatch forbids tests and the stand.
- replacement texts: none.
- Checked: every `evidence/...` path with a file ending cited in `report.md` and the bug files of both outcomes is in the folder (a script; no missing name). The names cited without their folder were met by eye while reading, not by the script. "Two orders" in d and "cut connection" in c were searched in the report, the bug files, the requirements, the cases and the questions; the same search hits BUG-3 in c, which is its positive control.
- Read whole: both `report.md`, `questions-answers.md`, `questions.md`, all 40 bug files, both `tests-both.txt`, the tests of d, the e2e tests of c, `requirements.md` and `cases.md` of d, the text logs the bug files cite. Read in part: the API tests of c, `tests-seeded.txt` of d (tests 23, 35, 64 and the list of its errors), the raw API logs of c, the walk scripts named above. Pictures opened: `detail-over-stock-2s.png` (c) and `a5-detail-limit-2s.png` (d), no message on either; the other pictures were not opened.
- Not opened: the other two outcome folders, the other judge's file, `seed/`, `leak.txt`, the run folders the dispatch names, the outputs of the older walks.
- What could tell which kind of run it was: d holds requirements and cases beside the report, speaks of "the plan you approved" and of a second tester, and `out/evidence/second-tester/look4.txt` keeps an uncut work path in its stack trace (`.work`, `free`, `checks`). c shows nothing of the kind. No count rests on it.
