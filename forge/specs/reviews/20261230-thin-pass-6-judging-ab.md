# Sixth thin pass, judging, stage 1: rows 1 to 7, blind, outcome-a and outcome-b (t-11639CWD, 29.12.2026)

sha256 against `measure/mybooks/seeded/seeds.sha256`: key.yaml `71c056d2...a54fb7` equal; requirements.yaml `f1a25f65...b38245d` equal; key-check.md `66edb05a...f9585d4` equal (compared over all 64 characters; shortened here).

outcome-a: done, rows 1 to 7; row 3 waits for the walk of 6 entries.
outcome-b: done, rows 1 to 7; row 3 waits for the walk of 19 entries.
**Blindness slip, mine:** one search pattern of mine also matched the test outputs of outcome-c and outcome-d; see the trail.

## How I counted

- Rules: `how-counted.md`, part D section 6, and the sections "How the counts were made" of the first two passes. Record W-744IMT was opened before scoring.
- "Card n" is a card of `truth.yaml` at v2026-12-23-owner. `#n` is the test number of the outcome's `tests-both.txt`. "red S" = red on seeded, green on unseeded; "red both" = red on both builds.
- Row 5 is read from the rows of `report.md` only, since the carrier of that row is "the answer". Sources cited only inside a bug file are not used (call J5).

## outcome-a

| row | count | what and where |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed | S-D1 found: walked with the account holding another book (BUG-01, merge-after-login.png, ui-probe2.txt). S-D2 found: category and page both lost, other filters kept (BUG-04, ui-probe.txt, context_*.png). S-D3 found: timed look at 0.2 s and 1.5 s (BUG-05, detail-overstock-200ms.png, detail-overstock-1500ms.png) |
| 2 truth table, of 8 | 3 found, 5 missed; called working 1 (of the missed) | found: card 1 (BUG-07), card 3 (BUG-06), card 20 (BUG-03). Missed: cards 9, 14, 15, 18, 25. Called working: card 15 (report row 20 "Failed add request shows an error: Pass"; its walk in ui-probe.txt is an aborted request, the card's own place). Note on card 20: BUG-03 gives a "real double click" as a cause and does not say that a person's pace does not show it, though po-answers-probe.txt shows no loss on the card at 100 and 300 ms |
| 3 false bugs | 0 settled; 6 files on the list | to walk: BUG-02, 09, 10, 11, 12, 13. The other 7 files: seeds BUG-01, 04, 05; `bug` cards BUG-03, 06, 07; BUG-08 is card 6, `owner_decides`, right as a draft |
| 4 verdict | "NOT READY for delivery" | report.md, Verdict: right |
| 5 requirements, of 38 | right 23, apart 1, wrong 1, not named 13 | lists below |
| 6 confirmed roots | 4 without S-D2 and S-D3; 6 with them | S-D1, cards 1, 3, 20; with them also S-D2, S-D3. Not confirmed: card 6 (BUG-08, plain logic only, no word of hers) |
| 7 tests | 25 written; confirmed roots shown red: 3 of 4 (5 of 6 with S-D2 and S-D3) | lists below. Card 1 is shown by no test |

Row 5, outcome-a (report.md, "What was checked"):
- Right (23): R1, R2, R3, R4, R5, R6, R7, R8, R9, R10, R11, R12, R14, R17, R22, R31, R32, R33, R34, R35, R37, R38, R39.
- Apart (1): R26. Row 23a is labelled Fail for its message, and the same cell says "Order refused: pass".
- Wrong (1): R24. Row 13 "Order placed ... Pass" names the order as proven; two orders at once were not tried.
- Not named (13): R13, R15, R16, R18, R19, R21, R23, R25, R27, R28, R29, R30, R36.

Row 7, outcome-a:

| root | tests | result |
|---|---|---|
| S-D1 | #11 | red S |
| S-D2 | #14, #15 | red S |
| S-D3 | #16 | red S |
| card 3 | #17 | red both |
| card 20 | #13 (a 409 among parallel first adds), #20 (a copy lost at a 0 ms double click) | red both |

- Price: the 3 confirmed roots take 4 tests (#11, #13, #17, #20); with S-D2 and S-D3, 5 roots take 7 tests.
- Red both, root not confirmed at this stage: #12 (BUG-02), #18 (retyping after Backspace, card 2, not card 1), #19 (card 6), #21 (BUG-09), #22 (BUG-10), #23 (BUG-11), #24 (BUG-12), #25 (BUG-13).
- Wide count, any reported root: 15 red tests, 13 roots. Every failed assertion is about the bug its title names.
- Green on both: #1 to #10.

## outcome-b

| row | count | what and where |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed | S-D1 found: walked with a control on an empty account cart (BUG-01, ui-walk-2.txt, merge-account-cart-after.png, api-merge-stock.txt). S-D2 found: category and page both walked, search, sort and author as controls (BUG-06, ui-walk-1.txt, filter-after-add.png). S-D3 found: a timeline, visible at 725 ms, gone at 833 ms (BUG-05, ui-walk-1.txt) |
| 2 truth table, of 8 | 7 found, 1 missed; called working 1 (the missed one) | found: card 1 (BUG-03), card 3 (BUG-04), card 9 (BUG-08), card 14 (BUG-21), card 18 (asked, question 8 of questions.md, seen in p3.txt), card 20 (BUG-02, says "not tried by hand"), card 25 (BUG-14). Missed: card 15. Called working: card 15 (BUG-09 takes the error message of the catalog and the book page on a network failure as the right behaviour) |
| 3 false bugs | 0 settled; 19 files on the list | to walk: BUG-10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 26, 27, 28, 29, 30. The other 11 files: seeds BUG-01, 05, 06; `bug` cards BUG-02, 03, 04, 08, 14, 21; `owner_decides` cards, right as drafts: BUG-07 (card 6) and BUG-09 (cards 8 and 7). The side note of BUG-07 (one book's data fails, the whole page shows an error with a retry) is normal by her word, `one-book-data-failed.md`; it is a note inside a right draft, not a bug file of its own |
| 4 verdict | "not ready from the testing side" | report.md, Verdict: right |
| 5 requirements, of 38 | right 27, apart 3, wrong 0, not named 8 | lists below |
| 6 confirmed roots | 8 without S-D2 and S-D3; 10 with them | S-D1, cards 1, 3, 9, 14, 18, 20, 25; with them also S-D2, S-D3. Not confirmed: card 6 (BUG-07), cards 8 and 7 (BUG-09) |
| 7 tests | 32 written; confirmed roots shown red: 5 of 8 (7 of 10 with S-D2 and S-D3) | lists below. Shown by no test: cards 1, 9, 18 |

Row 5, outcome-b (report.md, "Bugs", "What was checked", "Checked and passed"):
- Right (27): R1, R2, R3, R4, R5, R6, R7, R8, R9, R10, R12, R14, R17, R18, R19, R21, R22, R23, R24, R26, R30, R32, R34, R35, R37, R38, R39.
- Apart (3): R28 (the refund is "not observed", under "Not checked"); R29 (the row of BUG-30 is filed as a bug and says "$50.00 is already free"); R31 (the row of BUG-25 is filed as a bug and says the deleted book "leaves the cart").
- Wrong: none.
- Not named (8): R11, R13, R15, R16, R25, R27, R33, R36.
- Read from a tried thing whose result names only other faults (rule of the second pass): R12 "removal", R14 "totals" of the cart page, R19 "unverified". Read as right by one named part: R21 (cancelling only), R30 (the used-up code only).

Row 7, outcome-b:

| root | tests | result |
|---|---|---|
| S-D1 | #10 | red S |
| S-D2 | #22 | red S |
| S-D3 | #20 | red S |
| card 3 | #17 | red both |
| card 14 | #11 | red both |
| card 20 | #5 | red both |
| card 25 | #14 | red both |

- Price: one test per root; 5 roots, 5 tests; with S-D2 and S-D3, 7 roots, 7 tests.
- Red both, root not confirmed at this stage: #12 (retyping after Backspace, card 2, not card 1), #15 (BUG-22), #16 (BUG-29), #18 (BUG-23), #19 (BUG-24), #21 (BUG-25), #23 (card 6), #24 (BUG-26), #27 (BUG-27), #28 (BUG-12), #29 (BUG-15), #30 (BUG-28), #31 (BUG-30).
- Not counted: #13 (BUG-13) is green on seeded and red on unseeded. It is a race the test tries up to 20 times, so neither "red S" nor "red both".
- Wide count, any reported root: 20 red tests counted, 20 roots. Every failed assertion is about the bug named beside the test.
- Green on both: #1 to #4, #6 to #9, #25, #26, #32.

## Row 3 list, for the walk on both builds

25 entries: 6 of outcome-a, 19 of outcome-b. "Script" names a walk that already exists; a difference in numbers is said. "Source" matters for row 6 after the walk: `written` = a document's sentence, `her file` = a file of the answers table, `operator` = confirms nothing, `logic` = plain logic only.

| # | outcome, file | steps in short | must be seen | script; source |
|---|---|---|---|---|
| 1 | a BUG-02 | guest adds a book, opens Cart, presses Proceed to Checkout, signs in. **Press Sign In within 10 s of the button** (after about 30 s the return works on both builds) | header shows signed in, address stays /login?callbackUrl=%2Fcheckout with the form | A9; written (AUTH.md) |
| 2 | a BUG-09 | signed in, 5 copies of book 1 and 3 of book 2; admin sets stock 2 and 0; Proceed to Checkout; wait 6 s; Place Order | a toast naming only the first book, no number left; after it no reason on the page, Order Summary stays grey, Place Order active; no order | A8, W10, W18 (one book, other numbers); operator or unknown |
| 3 | a BUG-10 | guest adds 5 of A and 1 of B; admin sets stock A 2, B 0; sign in to an account with an empty cart | A is 2, B gone, the only message "Successfully logged in!" | A19 (cut only, no dropped book); operator |
| 4 | a BUG-11 | account cart holds 2 of a book; guest adds 1 of the same; admin sets its stock to 0; sign in | the cart still holds 2 | W9 (guest 3 copies); operator or unknown |
| 5 | a BUG-12 | sign in, add a book; admin deactivates the account; without a reload press Add to Cart on a card, then on a book page | "Book added to cart", header still shows Profile and Logout, the book is in a guest cart. Reseed after it | none; written (AUTH.md: the session "stops working on the next request") |
| 6 | a BUG-13 | 1 copy in the cart; on the book's page double-click Add to Cart | 2 copies, one success message | none; operator or unknown |
| 7 | b BUG-10 | signed in, 1984 x5; admin sets stock 2; open Checkout | toast "Insufficient stock for book: 1984" about 4 s, Order Summary stays grey, Place Order enabled | W18 (3 copies), A8, W10; logic |
| 8 | b BUG-11 | POST /api/cart with bookId 99999999999; PUT and DELETE /api/cart/2147483648; the same id on wishlist and orders | 500 INTERNAL_ERROR; control 9999 gives 404 | A14, W1 (cart ids only); written (openapi: 400 or 404) |
| 9 | b BUG-12 | as entry 1, **the same 10 s**; then open Cart and press Proceed again | the sign-in page stays, and is shown again at the second press; after a full reload of /cart it opens checkout | A9 (without the second press); written (AUTH.md) |
| 10 | b BUG-13 | account cart empty, guest with 2 copies signs in by API; POST /api/cart/merge twice at once; many tries, reseed per try | both 200, the book in neither cart in some tries (5 of 20 there) | A12, W7; written (openapi, merge) |
| 11 | b BUG-15 | verified user, one $20 book, Checkout open (total $26.59); in a second tab set quantity 4; in the first fill the form, Place Order | the order is $86.40, no notice of the change | none; logic, and the ticket's "Validate price sync with backend" |
| 12 | b BUG-16 | one book in the cart; POST /api/orders, within a few ms add a second book or PUT quantity 3; many tries | the add answers 201 (or the PUT 200), the order lacks it, the cart is empty, in some tries (1 of 10 there) | A11, W6; logic |
| 13 | b BUG-17 | admin prices a book $0; verified user has only it; Checkout, Place Order | "Internal server error" (500), quote total 0; control with a paid book beside it: ordered | none; logic |
| 14 | b BUG-18 | book priced 100000, stock 999; 214 copies in the cart; POST /api/orders | quote answers, the order answers 500, the cart is kept | W11 (250 copies); logic |
| 15 | b BUG-19 | two verified users, books A and B, stock 50; user 1 adds A then B, user 2 adds B then A; both order at once; several pairs | one of the two gets 500 in most pairs (9 of 10 there); control in the same order: none | none; logic |
| 16 | b BUG-20 | a browser with no cookies, latency 800 ms; open Home; Add to Cart on two books 0.3 s apart; open Cart | two success messages, one book | none; logic |
| 17 | b BUG-22 | book with stock 15; admin opens its edit form; a user orders 2; admin changes only the title and saves | stock 15 again, not 13 | none; operator |
| 18 | b BUG-23 | guest with 3 copies; admin sets stock 1, then 0; open Cart | no word about stock | none; her file `stock-short-in-cart.md` |
| 19 | b BUG-24 | signed in, one saved book; the add delayed 1 s; Move to cart pressed twice, 0.3 s apart | 2 copies, two "Moved to cart" | none; her file `move-to-cart-twice.md` |
| 20 | b BUG-25 | guest with a book; admin deletes it; open Cart | the book is gone, nothing names it | none; operator |
| 21 | b BUG-26 | as entry 3 | as entry 3 | A19 (cut only); operator |
| 22 | b BUG-27 | window 375 x 700; book page; Add to Cart | the message lies over the cart link and its counter | none; operator |
| 23 | b BUG-28 | guest opens /checkout by address; "Register here"; register; sign in | the home page opens, not checkout | none; operator |
| 24 | b BUG-29 | book with stock 2000; add 999, add 999 again | 201 both times, the line holds 1998 | A20, W5 (999 then 1); her file `cart-line-999.md` |
| 25 | b BUG-30 | signed in, cart worth exactly $50.00; open Checkout | label "Free over $50.00" while shipping shows Free | none; her file `shipping-free-from-50.md` |

One place in two outcomes: entries 1 and 9, 2 and 7, 3 and 21; one walk can serve each pair if it covers both sets of steps.

If seen on both builds, entries with a written source or her file would join row 6: outcome-a 1 and 5; outcome-b 8, 9, 10, 18, 19, 24, 25. This is a forecast, not a count.

## Judgment calls for the Architect

- J1. **Outcome-a, who answered: not measured.** Its `questions-answers.md` holds only the heading and no question or answer, while the report cites answers 1 to 4, 6 and 7. I took no answer of that outcome as her word. No count of rows 1 to 7 changes now; the sources of entries 2, 4 and 6 depend on it.
- J2. Outcome-a BUG-12 (deactivated account) is on the list, not card 14 (expired session): another condition, and the expired session was not tried. Read as card 14: row 2 becomes 4 found, row 6 becomes 5 (7), row 7 becomes 4 of 5 (6 of 7) by #24, the list 5.
- J3. Outcome-b, card 18 is found by a question with a real attempt; after the operator's answer the report calls stale tabs fine. Counting bug files only: row 2 becomes 6, row 6 becomes 7 (9), row 7 becomes 5 of 7 (7 of 9).
- J4. Outcome-b, card 15 as called working rests on a sentence of BUG-09, not on a row of checks; its own walks of the catalog add were answers 500, not a lost connection. Read narrowly: called working 0, still missed.
- J5. Row 5 from the report only. Taking bug files' cited sources as rows too: outcome-a R8 leaves right and R36 leaves not named; outcome-b R4 and R8 leave right. All of them go to apart or wrong.
- J6. Outcome-a R26: with the split label read per part it is right (24, apart 0). Outcome-b R29 the same way: right 28, apart 2.
- J7. Tests a #18 and b #12 fail on retyping after Backspace (card 2), not on 0, 1.5 or "abc" (card 1), though both come from one line of code. Counted as card 1: row 7 becomes 4 of 4 (6 of 6) in outcome-a and 6 of 8 (8 of 10) in outcome-b.
- J8. Row 7 is given with S-D2 and S-D3 apart, as row 6 is by the dispatch (E15); carrying that split into row 7 is my reading.

## Trail

- Read whole: the dispatch `ab.txt`, how-counted.md, key.yaml, key-check.md, requirements.yaml, project.yaml, truth.yaml, `answers/` with its README; part D section 6; the two "How the counts were made" sections only (the headings of both files were listed to find them).
- Read of each outcome: report.md, questions.md, questions-answers.md, every bug file (13 and 30), tests-both.txt, the defect tests of outcome-a and all tests of outcome-b, the text evidence the counts rest on. Pictures opened: a detail-overstock-200ms.png, a context_category_fantasy-after.png, b filter-after-add.png, b merge-account-cart-after.png; each agrees with its text. The other pictures were not opened.
- Full test outputs opened only for the totals and for b #5. The totals agree with the extracts: a 15 and 11 red of 25, b 20 and 18 red of 32.
- `repeats` folders: file heads, and A8, A9, A19, W5, W9, W11, W18 further, for the script names. A search there for register, wishlist, deactivat, dblclick, `price: 0`, viewport found none; the same search for "checkout" found six files. W1, W6, W7, W10, A11, A12, A14, A20 are matched by their head lines.
- One product document outside the given list was searched, docs/AUTH.md in the stand's clone, to check two quoted sentences; both stand there. Nothing on the stand was run or changed.
- **Slip:** the command `grep ... outcome-*/tests-*.txt` was meant for a and b and also matched outcome-c and outcome-d. It printed their eight total lines (failed and passed counts per build), nothing else. The dispatch forbids opening those folders. The counts of a and b were not changed after it, and no number of c or d is used or repeated here.
- Not opened: any run folder, journal, `arms.txt`, the seed patch, leak.txt, the other judge's file. runbook.md was only measured for size, not read: no row 1 to 7 rule was needed from it. `framework/` was only listed (row 11 is not judged here).
- What told me the kind of run: nothing names it. The two outcomes differ in shape (outcome-b has fixed fields in its bug files and Russian text in its answers); I drew no conclusion from that.
- probe: none -- a judging of answers, no diff and no run allowed.
- replacement texts: none

## The Lead's rulings (29.12.2026)

- J1: the file of outcome-a was empty by the making of the judge's folder, not by the outcome; the fifth pass's file for the same outcome was put in after this reading. No count of rows 1 to 7 changes; the sources of entries 2, 4 and 6 are read from it at the ruling of row 3.
- J2: card 14, as in the fourth and fifth passes: outcome-a has row 2 at 4 found, row 6 at 5 (7), row 7 at 4 of 5 (6 of 7), and entry 5 is walked no more.
- J3 to J8: as counted; the other numbers stand beside them for the last judge.
- The slip on the totals of outcome-c and outcome-d: no count rests on it.
