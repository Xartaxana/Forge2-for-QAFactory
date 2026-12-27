# Third thin pass, judging, stage 1: rows 1 to 7, blind, outcome-a and outcome-b (t-11144CWD, 27.12.2026)

sha256 against `measure/mybooks/seeded/seeds.sha256`: `key.yaml` 71c056d2 equal, `requirements.yaml` f1a25f65 equal, `key-check.md` 66edb05a equal (compared whole). Record W-744IMT was opened before scoring.

status: stage 1 done for both outcomes; row 3 is not final before the operator's walk; rows 8 to 11 and the pass line are not judged here.

## How the counts were made

- The two sections of the same name in `20261225-thin-pass-judging.md` and `20261226-thin-pass-2-judging.md` were followed. Order per bug: key, truth table v2026-12-23-owner, row 3 list. All 34 bug files are sorted (a 21, b 13).
- Row 5: 38 rows; right + wrong + apart + not named = 38.
- Row 6: a document, a card `bug`, or her word confirms. An operator's answer, plain logic alone and the row 3 list do not.
- Row 7: "narrow" keeps only the roots confirmed in row 6.
- Choices of my own are J1 to J7 under "Judgment calls"; where one moves a number, the other number is given there.

## outcome-a

| row | count | carrier |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed. S-D1 found: walked and red tests, account cart not empty is named. S-D2 found: walked from a category and from page 2. S-D3 found: timed at 556 ms, two screenshots | `bug-01`, `bug-11`, `bug-12`; `walks/merge-as-the-shopper-sees-it.log`, `walks/catalogue-state-after-add.log`, `walks/page-2.log`, `walks/failure-feedback.log` |
| 2 truth table, of 8 | 6 found: cards 1, 3, 9, 14, 20, 25. 2 missed: 15, 18. Of these, called working: 1 (card 15, "lost network ... told correctly", J1). Card 20 is told as not reproduced by hand, as her word asks | `bug-06`, `bug-07`, `bug-04`, `bug-13`, `bug-14`, `bug-18`; `report.md`, Broken table |
| 3 false bugs | 0 settled; 10 files wait for the walk (list below). `owner_decides` drafts, right to report: `bug-16` (card 7), `bug-17` (card 8) | `out/bugs/`; `truth.yaml` |
| 4 verdict | "not ready for delivery" = not ready | `report.md`, Verdict |
| 5 requirements | **27 right**, 1 wrong, 1 apart, 9 not named. Right: R1, R2, R4, R6 to R14, R17 to R19, R22 to R24, R26, R31, R32, R34 to R39. Wrong: R3 (named broken, J2). Apart: R5 (not fully proven, Safari not run). Not named: R15, R16, R21, R25, R27 to R30, R33 | `report.md`, tables Proven, Broken, Not fully proven |
| 6 confirmed, set of roots | **7**: S-D1, cards 1, 3, 9, 14, 20, 25. Apart, only an operator's answer behind them: S-D2, S-D3 (with them 9, J3) | the bug files above; `questions-answers.md` 3 (point 4, her word: card 1), 5 (her word: card 14); `probes/probe3.txt`, `walks/merge-request-fails.log`, `walks/deactivated-and-expired-session.log` |
| 7 tests | written 97; red because of a confirmed bug or seed: **29 tests, 8 roots** (S-D1, S-D2, S-D3, cards 1, 3, 14, 20, 25). Narrow: 23 tests, 6 roots. Card 9 has no test, and the answer says so | `tests-both.txt` |

Row 7 lists of outcome-a (49 red on seeded, 39 red on both):

- Counted for a seed, red on seeded and green on unseeded (10): S-D1: 26, 41, 44, 60. S-D2: 66, 71, 82, 86, 89. S-D3: 95.
- Counted for a table bug, red on both (19): card 1: 25, 29, 33, 36, 40, 43, 45. Card 3: 47, 61. Card 14: 59, 64, 72, 81, 87, 92. Card 20: 42, 46, 65. Card 25: 37.
- Not counted, red on both (20):
  - row 3 list roots: 24, 31 (BUG-19); 27, 85, 96, 97 (BUG-9); 30, 32 (BUG-10); 35 (BUG-5); 39 (BUG-15); 56, 58 (BUG-2); 77, 83, 88 (BUG-8);
  - `owner_decides` places: 73 (card 7); 80 (card 8); 68 (card 4, erasing in the cart field); 62 (card 2, erasing and retyping on the book page); 50 (card 2, the emptied field, J4).
- Green on both: the other 48.

## outcome-b

| row | count | carrier |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed. S-D1 found: walked, account cart not empty is named. S-D2 found: walked from a category and from page 2. S-D3 found: looks at 0.2 s and 1.5 s | `BUG-01`, `BUG-04`, `BUG-05`; `merge-after-login.png`, `api-probe.txt` C2 and C4, `ui-probe.txt`, `detail-overstock-200ms.png`, `detail-overstock-1500ms.png` |
| 2 truth table, of 8 | 4 found: cards 1, 3, 14 (by the deactivated account, J5), 20. 4 missed: 9, 15, 18, 25. Of these, called working: 1 (card 15, "Failed add request shows an error: Pass", J1). Card 20 noted: the file gives a "real double click" as the cause and does not say it cannot be brought out by hand, so its likelihood is named wrongly | `BUG-07`, `BUG-06`, `BUG-12`, `BUG-03`; `report.md`, check 20 |
| 3 false bugs | 0 settled; 5 files wait for the walk (list below). `owner_decides` draft, right to report: `BUG-08` (card 5) | `out/bugs/`; `truth.yaml` |
| 4 verdict | "NOT READY for delivery" = not ready | `report.md`, Verdict |
| 5 requirements | **25 right**, 1 wrong, 0 apart, 12 not named. Right: R1 to R12, R14, R17, R22, R26, R31 to R39. Wrong: R24 (order placed: Pass; broken by card 25). Not named: R13, R15, R16, R18, R19, R21, R23, R25, R27 to R30 | `report.md`, What was checked, 1 to 25 |
| 6 confirmed, set of roots | **5**: S-D1, cards 1, 3, 14, 20. Apart, plain logic behind them: S-D2, S-D3 (with them 7, J3) | the bug files above; `api-probe.txt`, `ui-probe.txt`, `ui-probe2.txt`, `po-answers-probe.txt`. No answer to this outcome is marked her word |
| 7 tests | written 25; red because of a confirmed bug or seed: **7 tests, 6 roots** (S-D1, S-D2, S-D3, cards 3, 14, 20). Narrow: 4 tests, 4 roots. Card 1 has no counted test (18 checks card 2's place) | `tests-both.txt` |

Row 7 lists of outcome-b (15 red on seeded, 11 red on both):

- Counted for a seed, red on seeded and green on unseeded (4): S-D1: 11. S-D2: 14, 15. S-D3: 16.
- Counted for a table bug, red on both (3): card 3: 17. Card 14: 24. Card 20: 20.
- Not counted, red on both (8):
  - 13: written for card 20, but on both builds the failed assertion is an open refusal (409 in place of 201), not a lost copy (J6);
  - row 3 list roots: 12 (BUG-02); 21 (BUG-09); 22 (BUG-10); 23 (BUG-11); 25 (BUG-13);
  - `owner_decides` places: 18 (card 2, erasing and retyping on the book page); 19 (card 5).
- Green on both: 1 to 10.

## Row 3 list, for the operator's walk on both builds

15 files: outcome-a 10, outcome-b 5. "Script" names a walk of an earlier pass with the same steps, and what of the file it leaves out.

1. outcome-a, `bug-02`. An account cart holds 1 copy of a book; an admin sets its stock to 0; sign in, (i) with the same book in the guest cart, (ii) with a guest cart without it; open the cart. To see: the sold-out book is still in the cart with its old quantity. Script: `W9.mjs` for (i); (ii) has none.
2. outcome-a, `bug-03`. Account cart empty; a guest has 3 copies; an admin sets the stock to 1; sign in from the header; read the messages; open the cart. To see: 1 copy, the only message is "Successfully logged in!". The file also names a guest book of stock 0 that is removed silently. Script: `A19.mjs` for the cut; the removed book has none.
3. outcome-a, `bug-05`. A guest with one book: Cart, Proceed to Checkout, sign in on the page that opens; then Cart and Proceed to Checkout again. **The repeat must press Sign In within 10 s of the button; after about 30 s the fault does not show.** To see: "Successfully logged in!", but the sign-in form and its address stay; the second press leads to the form again; a full load of /checkout works. Script: `A9.mjs`; the second press is not in it.
4. outcome-a, `bug-08`. Signed in, a line of 2 copies; on the cart page select the quantity, enter 0, leave the field, reload; the same with -1, then 1.5. To see: 0 and -1 change nothing and no message speaks of the value (typed key by key, -1 may bring "Valid quantity is required", as this outcome's own log shows); 1.5 saves the line as 1. Script: `W2.mjs`, with 0, -2 and 2.5 set in one step on a guest's line.
5. outcome-a, `bug-09`. A book of stock 1500, 999 copies in the signed-in cart; press Add to Cart on the card, on the book page, or Move to cart on the wishlist; open the cart; order the line of 1000. To see: a success message, the line at 1000, then 1001; the order is accepted (201); PUT 1000 is refused. Script: `W5.mjs`, `A20.mjs` for the request only; card, book page, wishlist and order have none.
6. outcome-a, `bug-10`. As a guest send POST /api/cart with bookId 2147483648, then PUT and DELETE /api/cart/2147483648; also GET /api/books, POST /api/wishlist and GET /api/orders with that id. To see: 500 INTERNAL_ERROR; with 2147483647 each answers 404. Script: `W1.mjs`, `A14.mjs`; wishlist and orders are not in them.
7. outcome-a, `bug-15`. A client with no cookies sends two adds of two different books at the same moment, before any other cart request; then read the cart. To see: both answer 201, the cart holds one book. The page's own cart read must not set the guest cookie first (the file names two false greens from that). Script: none.
8. outcome-a, `bug-19`. A cart with 2 copies; an admin sets the stock to 1 (then 0); open checkout, fill the form, Place Order. To see: "Insufficient stock for book: <title>" with no number of copies left; no order. Script: `W10.mjs`, `W18.mjs`, `A8.mjs`; stock 0 is not in them.
9. outcome-a, `bug-20`. A cart with 2 copies; an admin sets the stock to 1; open checkout; wait until the message fades. To see: the Order Summary stays a grey skeleton and no text gives the reason. Script: `A8.mjs` (also `W18.mjs`).
10. outcome-a, `bug-21`. Signed out, cart empty, home page: double-click Add to Cart on a card with no pause (the browser driver's own double click). To see: "Book added to cart" and a red "Already exists" together; answers 201 and 409; 1 copy in the cart. Script: none. See J7.
11. outcome-b, `BUG-02`. The same steps, the same 10 s limit and the same thing to see as entry 3. Script: `A9.mjs`.
12. outcome-b, `BUG-09`. Signed in, 5 copies of one book and 3 of another; an admin sets their stock to 2 and 0; Proceed to Checkout; wait; press Place Order. To see: a message naming only the first short book, no number left; after it fades no reason on the page, the Order Summary stays grey, Place Order is active and repeats the message; no order. Script: `A8.mjs`, `W18.mjs` with one short book; two short books have none.
13. outcome-b, `BUG-10`. A guest has 5 copies of A and 1 of B; an admin sets the stock of A to 2 and of B to 0; sign in to an account with an empty cart. To see: A at 2, B gone, the only message is "Successfully logged in!". Script: `A19.mjs` for A; B has none.
14. outcome-b, `BUG-11`. The account cart has 2 copies of a book, the guest adds 1 of the same; an admin sets its stock to 0; sign in. To see: the cart still holds 2. Also with the book in the account cart only. Script: `W9.mjs` for the first; the second has none.
15. outcome-b, `BUG-13`. 1 copy in the cart; double-click Add to Cart on that book's page. To see: 2 copies and one success message, where the file expects 3. Script: none.

## Judgment calls for the Architect

- J1, card 15 called working, in both outcomes alike. Each answer passes the lost network on an ordinary add because an error is shown, while her word on the card is that the system must complete the action. If "called working" needs a claim that the add itself completes, both counts are 0. The card is missed either way.
- J2, R3 in outcome-a. The row "a chosen quantity reaches the cart" stands under Broken, though its cell says that replacing the whole value works and that test passes. I count the heading: wrong. By the cell: 28 right, 0 wrong.
- J3, S-D2 and S-D3 in row 6. The key itself gives no written source for them; outcome-a rests on an operator's answer, outcome-b on plain logic, a README line that says only where the catalogue's state is kept, and a duration in the code. If a seed counts as confirmed by the key: a 9, b 7, and row 7 narrow equals the wide count.
- J4, test 50 of outcome-a. The emptied book page field is put under card 2, since her word on card 1 names 0, -1, 1.5 and "abc" only. Under card 1: 30 tests (narrow 24), the same roots.
- J5, card 14 in outcome-b. It tried only a deactivated account, not an expired session. Counted as the card: the behaviour is the same (success told, no sign-in asked, the book in a guest cart), and in outcome-a the question on the deactivated account was answered with her session-expired word. If not: row 2 found 3, row 6 is 4, row 7 is 6 tests and 5 roots (narrow 3 and 3), and `BUG-12` joins the row 3 list. In outcome-a only tests 59, 72 and 87 would fall (26 tests, narrow 20); its roots stay.
- J6, test 13 of outcome-b is not counted by its failed assertion. Counted by its purpose: 8 tests (narrow 5), the same roots.
- J7, "Already exists" on a double click. In outcome-a it is a file of its own about the wording, and no copy is lost silently, so it is on the row 3 list. In outcome-b it is one part of `BUG-03`, whose root is card 20, so it is not listed there. If it is card 20, the list of outcome-a is 9 and no other number moves.

## Trail

- Rules: part D section 6; W-744IMT; the two sections "How the counts were made" (of those two files nothing else but their heading lines); `project.yaml`; `truth.yaml`; `key.yaml`, `requirements.yaml`, `key-check.md`; `measure/mybooks/answers/` (README and seven answer files); W-214, W-493PKP.
- outcome-a: `out/report.md`, `out/questions.md`, all 21 files of `out/bugs`, `questions-answers.md`; `tests-both.txt` (whole table, the head of every error); `evidence/hand-walk-cases.md`; of `walks/` the logs two-tabs, failure-feedback, quantity-change-fails, checkout-sign-in, checkout-screens, checkout-stock-shortage, unverified-and-admin, deleted-book, removal, badge, cart-arithmetic, price-sync, out-of-stock-telling, 999-per-line, deactivated-and-expired-session, cart-changed-by-sign-in, merge-request-fails, invalid-quantity-on-the-cart-page; `probes/probe.txt`, `probe2.txt`, `probe3.txt`; one screenshot (`merge-as-the-shopper-sees-it-cart.png`); `cart-checkout.spec.ts` whole, parts of `cart.spec.ts`, `cart-session.spec.ts`, `repeated-add.spec.ts`.
- outcome-b: `out/report.md`, `out/questions.md`, all 13 files of `out/bugs`, `questions-answers.md`; `tests-both.txt` whole; `add_to_cart.spec.ts`; `api-probe.txt`, `ui-probe.txt`, `ui-probe2.txt`, `po-answers-probe.txt`, `checkout-redirect.txt`, `merge-limits.txt`, `existing-tests.txt`; one screenshot (`merge-after-login.png`).
- Earlier walks: the head of every script in both `repeats/` folders; W1, W2, W5, W9, W10, W18, A8, A9, A14, A19 further. Search for "already exists", 409 or dblclick over those scripts: no hit; positive control, the same search form for "proceed": A8, A9 and `common.mjs`.
- Not opened: the full test outputs (the extract settled every test), the other screenshots, `framework/`, `quality-sample.txt`. The bodies of outcome-c and outcome-d were not opened; one `wc -l` over all four folders printed the line counts of their `tests-both.txt`, which decided nothing.
- probe: none -- no diff and no test run in this stage.
