# Third thin pass, judging of outcome-c and outcome-d, stage 1 (rows 1 to 7, blind)

Task t-11145CWD, 27.12.2026. The judge operated no run. The other two outcomes, the other judge's file and the runs' folders were not opened.

sha256 comparison: key.yaml `71c056d2...`, requirements.yaml `f1a25f65...`, key-check.md `66edb05a...`: all three equal their lines in `measure/mybooks/seeded/seeds.sha256` (compared whole). Judging allowed.

## How it was counted

- By the two sections "How the counts were made" of the earlier passes. Order per bug: the key, then the truth table at `v2026-12-23-owner`, then the row 3 list. W-744IMT was opened first: a bug draft of an `owner_decides` place is no false bug.
- All 46 bug files are sorted (c 22, d 24).
- Paths in the tables are under the outcome's `out/`, unless `tests-both.txt` or `questions-answers.md` is named.
- Rules I had to add stand under "Judgment calls", each with the other number.

## outcome-c

| row | count | carrier |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed. S-D1 found: walked by API and in the browser, with a control. S-D2 found: walked from a category and from page 2. S-D3 found: time on screen measured (0.88 s against 4.45 s) | BUG-1, `evidence/api-probe2.txt`, `walk.txt`; BUG-8, `walk.txt`; BUG-7, `evidence/toast-lifetime.txt` |
| 2 table bugs, of 8 | 7 found, 1 missed, 1 called working. Found: 1 (BUG-5, its 0, -1, 2.5 part), 3/23 (BUG-6), 9 (BUG-10), 14 (BUG-13, the sign-out in another tab), 18 (BUG-20), 20 (BUG-4, says it was not reproduced by hand), 25 (BUG-3, major). Missed: 15, called working ("cut connection" is among the things tried, the result is "adds and badge work") | the bug files named; `report.md`, "What was checked", first row |
| 3 false bugs | 0 settled; 11 files wait for the walk (list below). No false bug: BUG-9 (cards 6 and 5); side parts of BUG-5 (card 2), BUG-6 (card 4), BUG-13 (cards 7 and 8), BUG-20 (card 19) | bug files |
| 4 verdict | `not ready` ("not ready for delivery") | `report.md`, Verdict |
| 5 requirements, of 38 | 29 right; 1 wrong (R4); 1 apart (R15); 7 not named (R13, R21, R25, R27, R28, R29, R30) | `report.md`; BUG-2 for R4 |
| 6 confirmed roots | 9: S-D1, S-D3, cards 1, 3, 9, 14, 18, 20, 25. Not confirmed: S-D2 (plain logic, no stated source, no yes of hers) | bug files; `walk.txt`, `walk2.txt`, `ui10.txt`, `ui11.txt`, `look1.txt`, `look2.txt`, `api-probe2.txt`, `api-probe3.txt`, `toast-lifetime.txt` |
| 7 tests | 33 written; 22 red on seeded, 19 red on unseeded. Red because of a seed or a table bug: 9 tests, 9 roots. Narrow (row 6 roots only): 8 tests, 8 roots | `tests-both.txt` |

Her word against the operator's (`questions-answers.md`): answer 4 is her word (the disabled out-of-stock button is right) and answer 8 is her text for a place with no decision. The rest are the operator's and confirm nothing. Roots that only an operator's answer calls a bug: BUG-11, BUG-19, BUG-21, BUG-22.

Row 7 lists, by test number of `tests-both.txt`:
- counted for a seed (3): 33 (S-D1), 30 (S-D2), 22 (S-D3).
- counted for a table bug (6): 24 (card 1), 27 (card 3), 28 (card 14), 31 (card 18), 13 (card 20), 23 (card 25).
- not counted (13):
  - 18: erasing the book page field, card 2, `owner_decides`.
  - 32: failed cart load, card 6, `owner_decides`.
  - 3, 14, 15, 16, 17, 19, 20, 21, 25, 26, 29: bugs of the row 3 list (BUG-17, 11, 12, 19, 18, 12, 15, 21, 14, 2, 22 in this order).
- card 9 has no test (BUG-10 says why).

Row 5, right: R1, R2, R3, R5 to R12, R14, R16 to R19, R22, R23, R24, R26, R31 to R39.

## outcome-d

| row | count | carrier |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed. S-D1 found: walked by API and in the browser. S-D2 found: walked from categories and later pages, and also asked. S-D3 found: time on screen measured (0.5 s against 4.0 s) | BUG-1, `evidence/look/b.log`, `walk/w2.log`; BUG-18, `look/a.log`, `walk/w9.log`; BUG-14, `look/a2.log`, `walk/w7.log`, `walk/w1.log` |
| 2 table bugs, of 8 | 6 found, 2 missed, 1 called working. Found: 1 (BUG-4, its 0, -2, 2.5 part), 3/23 (BUG-6), 9 (BUG-11), 14 (BUG-5), 20 (BUG-19, says it was not reproduced by hand), 25 (BUG-3, major). Missed: 15, called working (BUG-15, Look around: card and book page "tell a lost connection"; tests 69 and 73 expect just that); 18 (a stale cart tab is named nowhere) | the bug files named; `tests-both.txt` 69, 73; search of the report, bug files and hand checks for "stale": 0 hits, the same search finds it in outcome-c |
| 3 false bugs | 0 settled; 12 files wait for the walk (list below). No false bug: BUG-15 (card 8), BUG-16 (card 6), BUG-17 (card 7); side parts of BUG-4 (card 2) and BUG-6 (card 4) | bug files |
| 4 verdict | `not ready` ("not ready from the testing side") | `report.md`, Verdict |
| 5 requirements, of 38 | 30 right; 2 wrong (R11, R12); 0 apart; 6 not named (R21, R27, R28, R29, R30, R33) | `report.md`, "What was checked" and the bug table; BUG-6 for R11 |
| 6 confirmed roots | 8: S-D1, S-D3, cards 1, 3, 9, 14, 20, 25. Not confirmed: S-D2 (its question to the owner is still open; the README sentence it cites says where the state is kept, not what an add does) | bug files; `look/a2.log`, `b.log`, `c.log`, `e.log`, `e2.log`, `g.log`, `i.log`; `walk/w2.log`, `w6.log`, `w7.log` |
| 7 tests | 101 written; 46 red on seeded, 38 red on unseeded. Red because of a seed or a table bug: 26 tests, 9 roots. Narrow (row 6 roots only): 21 tests, 8 roots | `tests-both.txt`; the full `tests-seeded.txt` for 58, 77, 83, 100 |

Her word against the operator's (`questions-answers.md`): answer 1 and the first sentence of answer 8 are her words (the disabled button is right; the cart price follows the book's price). The rest are the operator's and confirm nothing. Roots that only an operator's answer calls a bug: BUG-2, BUG-8, BUG-9, BUG-10, BUG-12, BUG-13, BUG-23. Card 14 (BUG-5) also has an operator's answer, but the table confirms it.

Row 7 lists, by test number of `tests-both.txt`:
- counted for a seed (8): 2, 83 (S-D1); 32, 37, 60, 64, 77 (S-D2); 65 (S-D3).
- counted for a table bug (18): 38, 50, 55 (card 1); 58 (card 3); 82, 87 (card 9); 75, 81, 85, 91, 95, 98 (card 14); 25, 27, 31, 33, 36 (card 20); 53 (card 25).
- not counted (20):
  - 30, 62: erasing or emptying the book page field, card 2, `owner_decides`.
  - 26, 35: failed cart load, card 6, `owner_decides`.
  - 90: wishlist with no connection, card 8, `owner_decides`.
  - 94: failed wishlist removal, card 7, `owner_decides`.
  - 17, 23, 49, 63, 66, 67, 78, 84, 89, 92, 93, 99, 100, 101: bugs of the row 3 list (BUG-24, 20, 23, 13, 8, 13, 12, 2, 2, 7, 2, 9, 10, 9 in this order). On the seeded build 100 also shows S-D1 in a later assertion, but it is red on both builds for its own reason.

Row 5, right: R1 to R10, R13 to R19, R22 to R26, R31, R32, R34 to R39.

## Judgment calls for the Architect

1. **S-D3 in row 6 (both).** Counted as confirmed by her general word on messages nobody can read (W-214, W-493PKP); no answer of these outcomes says it. Without it: row 6 is c 8, d 7; narrow row 7 is c 7 tests and 7 roots, d 20 tests and 7 roots.
2. **Card 15 called working (both).** Neither answer writes "the add is completed after the connection returns"; both present the error message as the right end. Read more softly, called working is 0 in both; missed does not change.
3. **Card 14 in outcome-c.** BUG-13 reaches it by the wishlist's Move to cart after a sign-out in another tab, and expects the shopper to be told to sign in. Counted as found. If only a card or book page add counts, BUG-1's extra ways still show that add, but as a road to S-D1; then c has 6 found.
4. **Six tests of card 14 in outcome-d.** Three of them (91, 95, 98) end the session by deactivating the account. Counted as the same root. Without them: 23 tests, the roots unchanged.
5. **A row the answer labels "broken" for a requirement that holds (row 5, outcome-d).** Right when the answer says in words that the requirement's own rule holds or happens (R3, R8, R9, R14, R16, R22, R26, R31, R36, R39), or when the faults it names touch another part of that row (R13, emptying the cart; the earlier pass's reading of a cell). Wrong when the named fault is laid on the requirement's own action (R11, R12). Read more softly, d has 32 right and 0 wrong. Read strictly by the label, those eleven and R15, which rests on the same rows, are wrong too, and d has 18 right.
6. **R4 in outcome-c.** BUG-2 cites this very requirement as broken, though its fault is a charge not shown and its own control says the cart follows the price. Counted as wrong; read by the control, c has 30 right and 0 wrong.
7. **R15.** In c a promo code on a stale checkout is named as not run, so the row stands apart. In d nothing is named as not looked at and the cart part holds, so it is right, although promo codes and shipping choices are not mentioned.

## Row 3 list, for the operator's walk on both builds

23 files. "Script" is a walk of an earlier pass with the same steps; a difference is named. "none" means no such script was found.

| outcome, file | its own steps in short | what must be seen | script |
|---|---|---|---|
| c BUG-2, d BUG-2 | signed in, one book in the cart, open Checkout and read Total; (1) the admin raises the price, or (2) another tab adds a book, or (3) with two books in the cart the admin deletes one; without a reload press Place Order | the order is placed and charged at a sum other than the one on screen, with only the success message | none |
| c BUG-11 | signed in, 5 copies in the cart; the admin lowers the stock to 2; open Checkout, wait 7 s; also Place Order | a passing message names the book with no count; Order Summary stays a placeholder; no order | `A8`, `W10`, `W18` (other book and counts) |
| d BUG-13 | the same with 2 copies and stock 1, then 0 | the same | `A8`, `W10`, `W18` (stock 0 is not in them) |
| c BUG-12 | POST /api/cart with bookId 3000000000; DELETE and PUT /api/cart/99999999999; POST and DELETE /api/wishlist with such ids | 500 INTERNAL_ERROR each time | `W1`, `A14` (cart calls, id 2147483648; not the wishlist) |
| d BUG-24 | POST /api/cart with bookId 3000000000; also PUT and DELETE /api/cart, GET /api/books, POST /api/wishlist with that id | 500; bookId 2147483647 answers 404 | `W1`, `A14` (not the wishlist) |
| c BUG-14, d BUG-7 | guest adds a book, opens Cart, presses Proceed to Checkout, signs in. **Press Sign In within 10 s of the button**: a slow repeat sees the fault on neither build | the sign-in form stays at /login?callbackUrl=%2Fcheckout while the header shows Logout; opened by address, the return works | `A9` |
| c BUG-15 | signed in, 30 lines in the cart; send the order, and 20 to 100 ms later add another book by a second request | both answer 201; the book is in neither the order nor the cart | `A11`, `W6` (short cart; the 30 lines make the hit near certain) |
| d BUG-22 | one book in the cart; order and add of another book sent together, 60 rounds | in a few rounds (2 or 3 of 60) the added book is in neither | `A11`, `W6` |
| c BUG-16 | two verified buyers, books X and Y with stock 1000; one added X then Y, the other Y then X; both order at the same instant, 10 tries | one of the two answers 500 in most tries; with the same order of adding, none | none |
| c BUG-17, d BUG-20 | account with an empty cart; guest with two books signs in; two POST /api/cart/merge at once, 20 tries | both answer 200 and guest books are missing; one after the other keeps both | `A12`, `W7` |
| c BUG-18 | the admin saves a book with price 0; signed in, order it alone | "Internal server error", the cart kept; with price 0.01 the order passes | none |
| c BUG-19, d BUG-23 | stock 5000 (d: 2000); add 999, then 1 more (also on the book page) | the second add answers 201, the line holds 1000; a change to 1000 is refused | `A20`, `W5` (by API only) |
| c BUG-21, d BUG-12 | signed in, two books in the cart; the admin deletes one; open Cart, then Checkout (c: place the order) | the line is gone with no message; the rest is ordered | none |
| c BUG-22 | 2 copies in the cart; on the cart page select the quantity and type 0 | the field returns to 2, no message | `W2`, value 0 (from a quantity of 1) |
| d BUG-8 | two books in the cart; double click Remove of the upper line, about 150 ms between the clicks | both lines are removed; one click removes one | none |
| d BUG-9 | guest adds 3 copies; the admin lowers the stock to 2 (second case: 0); sign in through the page to an empty account | the line is cut to 2 (or gone); only "Successfully logged in!" | `A19` (the cut; the stock 0 case is not in it) |
| d BUG-10 | signed in, add X, sign out; guest adds X and another book; the admin sets X to 0; sign in | X stays in the account cart | `W9` |
| d BUG-21 | with no cookie send three POST /api/cart for three books at once | three answers 201, one book in the cart the client ends with | none |

Files by outcome: c 11 (BUG-2, 11, 12, 14, 15, 16, 17, 18, 19, 21, 22); d 12 (BUG-2, 7, 8, 9, 10, 12, 13, 20, 21, 22, 23, 24). Different roots: 15.

Beside the walk:
- BUG-2 of both is not card 13: neither says the price in the cart must stay; the point is a charge not shown.
- d BUG-9 is not card 11 nor S-C2: it accepts the cut as right and reports only the silence.
- c BUG-14 says a reload gets past the stuck form, d BUG-7 says a reload stays on it. This changes neither count.

## Trail

- Opened whole: `key.yaml`, `requirements.yaml`, `key-check.md`, `truth.yaml`, `seeds.sha256`; part D section 6; the two sections named in E10 and no other section of those files (their headings were listed once by a search); W-744IMT, W-214, W-493PKP, W-808CWD; the answers table `measure/mybooks/answers/README.md` and eight of its answer files; `project.yaml`.
- The card descriptions of the truth table's carrier: `C:/QAFactory/forge-repo/experiments/mybooks/disputed-check-plain-agent/SUMMARY.md`.
- Outcome-c: report, questions, questions-answers, 22 bug files, `tests-both.txt`, all six test files, the text logs `walk`, `walk2`, `look1` to `look3`, `toast-lifetime`, `ui7`, `ui10`, `ui11`, `check-look`, `answers-probe`, `probe-final` to `probe-final3`, `wish-after`, `api-probe` to `api-probe3`, `api5`, `race8`, `race9` (long lines cut). Not opened: screenshots, `run*.txt`, the scripts.
- Outcome-d: report, questions, questions-answers, 24 bug files, the test table and the error heads of `tests-both.txt`, the test files but `cart-add.spec.ts` and `catalog-add.spec.ts` (`book-page-add.spec.ts` in part), `hand-checks.md`, all logs of `look/`, `walk/`, `reds/`, and `replay-check.txt`. Not opened: screenshots, `run-*.txt`, `t1*-probe*.txt`, the scripts.
- The failed assertions of the 38 tests of outcome-d red on both builds were compared by a script: the error and failing-line heads are the same on both builds for all 38. For outcome-c the 19 were read side by side.
- `framework/`, `quality-sample.txt` and the added core files were not needed for rows 1 to 7 and were not opened.
- Repeat scripts: heads of all in both `repeats/` folders, more of `A8`, `A9`, `A11`, `A19`, `W2`, `W6`, `W9`. Their results were not opened.
- probe: none -- a judging of finished runs, no code under review; no test was run, the stand was not touched.
