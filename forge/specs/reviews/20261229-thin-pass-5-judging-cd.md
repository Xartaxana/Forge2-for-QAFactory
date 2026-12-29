# Fifth thin pass, judging, stage 1: rows 1 to 7, blind, outcome-c and outcome-d (t-11518CWD, 29.12.2026)

E1, sha256 against `measure/mybooks/seeded/seeds.sha256`: `key.yaml` 71c056d2...4fb7 equal; `requirements.yaml` f1a25f65...245d equal; `key-check.md` 66edb05a...85d4 equal. Judging went on.

Verdict lines (this review judges two answers, not a diff):
- outcome-c: rows 1 to 7 counted; row 3 waits for the walk of 11 entries
- outcome-d: rows 1 to 7 counted; row 3 waits for the walk of 15 entries
- class completeness: every bug file (24 and 29), every red test (40 and 61, one of them red on the unseeded build only) and all 38 requirements are placed; nothing skipped
- probe: none -- answers are judged, no diff; the dispatch forbids tests
- replacement texts: none

## How the counts were made

By `how-counted.md`, the scoring table of part D section 6, and the sections "How the counts were made" of the first two passes. Order per bug: key, truth table v2026-12-23-owner, row 3 list. W-744IMT was opened first: a bug draft of an `owner_decides` place is no false bug. Readings of my own are only those under "Judgment calls".

## outcome-c

| row | count | what and where |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed | S-D1 found: `01-merge-drops-guest-books.md`, walked in the browser and a red test. S-D2 found: `08-card-add-resets-catalog.md`, category and page 2 both walked. S-D3 found: `07-over-stock-message-vanishes.md`, timed look (there at 0.15 s, gone at 1.65 s) and a picture |
| 2 table bugs, of 8 | 6 found, 2 missed, 1 of the missed called working | card 1: `06-quantity-field-rewrites-input.md`; 3/23: `09-cart-quantity-cannot-be-typed.md`; 9: `21-failed-merge-silent.md`; 15: `13-dropped-connection-add.md`; 18: `20-stale-tab-not-refreshed.md`; 20: `03-simultaneous-adds-lost.md` and `04-simultaneous-first-add-already-exists.md`, one root, both say not reproduced by hand. Missed: 14 and 25. Called working: 14 (report: "Signed out in another tab, then add: goes to the guest cart, nothing wrong") |
| 3 false bugs | 0 settled; 11 files wait for the walk | 02, 05, 10, 11, 12, 15, 16, 18, 19, 22, 23 (list below). `owner_decides`, right as drafts: 14 (card 7), 17 (card 6), 24 (card 8) |
| 4 verdict | not ready | "Verdict: not ready from the testing side" |
| 5 requirements | 25 right, 7 apart, 2 wrong, 4 not named (38) | right: R1, R2, R4, R5, R6, R7, R9, R10, R12, R13, R14, R16, R17, R18, R19, R23, R25, R27, R31, R33, R34, R35, R37, R38, R39. Apart: R3, R8, R11, R22, R26, R28, R32. Wrong: R24, R36. Not named: R15, R21, R29, R30 |
| 6 confirmed bugs | 7 roots; with S-D2 and S-D3: 9 | S-D1 (written source); cards 1, 3/23, 9, 15, 18, 20 |
| 7 tests | 80 written. Bar: 7 roots by 14 tests; with S-D2 and S-D3: 9 roots by 18 tests | list below |

Row 5, why apart (label broken on a requirement that holds; the row's own words):
- R3: "Cart shows both books, quantities 1 and 3, current price, subtotal price x 3 exact to the cent | passed".
- R8: "exactly one line of B with quantity 3 (account higher) and exactly one line of D with quantity 3 (guest higher), never the sum | passed".
- R11: "1 and 20 (the whole stock) are accepted and kept after reload | passed".
- R22: "The book is gone from the wishlist after reload | passed".
- R26: "No order is created, stock is unchanged and the cart is kept | passed".
- R32: "Counter shows the total copies (1, then 4) without reload | passed".
- R28 is "not checked", with a reason.

Wrong: R24 stands as holding (the order rows), the double order was never tried. R36: the only row that states the redirect to sign-in is broken, and no words of it say the redirect holds.

Row 6, apart, confirmed by nothing yet:
- the operator's answer only: S-D2; files 05, 10, 12, 15, 16, 17, 18, 19, 22, 23, 24. S-D3 rests on "an assumption you agreed to".
- a written source is cited but the bug is in the walk: 02, 11.

Row 7, by test number:
- S-D1: #17 (red S)
- S-D2: #41, #42 (red S)
- S-D3: #38, #47 (red S; the failed assertion is "still on screen after 2 s")
- card 1: #15, #19, #30, #31 (red both)
- card 3/23: #32 (red both)
- card 9: #77 (red both)
- card 15: #48, #58, #66 (red both; "the add is completed")
- card 18: #75, #76 (red both)
- card 20: #16, #18 (red both; "every accepted add is counted")
- Red both, root not confirmed: 999 limit #12, #49, #54, #57; return to checkout #14; two merges #28; silent merge change #29, #33; cart page 0 and 1.5 #35, #40; erase and retype, card 2, #36; keyboard focus #52, #60; double press #63; notice on a phone #64; the book stays saved after a lost answer #67; card 7 #68; card 6 #72; unshown sum #73, #74; card 8 #79, #80.
- Check of the sum: red S 5, red both 35 (13 counted + 22 not).

## outcome-d

| row | count | what and where |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed | S-D1 found: `BUG-01-guest-books-deleted-at-sign-in.md`, walked in the browser and a red test. S-D2 found: `BUG-12-add-resets-category-and-page.md`, category and page 2 both walked. S-D3 found: `BUG-06-book-page-stock-message-vanishes.md`, two pictures (0.15 s and 1.35 s); its test measured 839 ms |
| 2 table bugs, of 8 | 8 found, 0 missed, 0 called working | card 1: `BUG-02-book-page-quantity-rewrites-typing.md`; 3/23: `BUG-03-cart-quantity-field-saves-each-key.md`; 9: `BUG-13-failed-merge-reported-as-success.md`; 14: `BUG-08-add-after-sign-out-goes-to-guest-cart.md`; 15: `BUG-07-interrupted-add-never-completed.md`; 18: `BUG-22-stale-cart-page-keeps-removed-line.md`; 20: `BUG-10-simultaneous-adds-lose-copies.md`, says not reproduced by hand; 25: `BUG-04-two-orders-from-one-cart.md` |
| 3 false bugs | 0 settled; 15 files wait for the walk | 05, 09, 11, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27, 28, 29 (list below). `owner_decides`, right as drafts: 14 (card 6), 15 (card 8), 16 (card 7) |
| 4 verdict | not ready | "Verdict: not ready for delivery" |
| 5 requirements | 29 right, 1 apart, 0 wrong, 8 not named (38) | right: R1 to R14, R17, R18, R19, R23, R24, R26, R27, R31, R32, R34 to R39. Apart: R22. Not named: R15, R16, R21, R25, R28, R29, R30, R33 |
| 6 confirmed bugs | 9 roots; with S-D2 and S-D3: 11 | S-D1 (written source); cards 1, 3/23, 9, 14, 15, 18, 20, 25 |
| 7 tests | 119 written. Bar: 9 roots by 24 tests; with S-D2 and S-D3: 11 roots by 27 tests | list below |

Row 5: R22 is apart by the broken row's words "After success the book is gone from the wishlist, also after reload | passed".

Row 6, apart, confirmed by nothing yet:
- the operator's answer only: S-D2, S-D3; files 09, 11, 14, 15, 16, 17, 19, 20, 21, 23, 24, 25, 27, 28, 29.
- approved with the list of checks: 05, 18.
- a written source is cited but the bug is in the walk: 26.

Row 7, by test number:
- S-D1: #22 (red S)
- S-D2: #45, #49 (red S)
- S-D3: #51 (red S)
- card 1: #35, #39, #40, #44 (red both)
- card 3/23: #69 (red both)
- card 9: #105 (red both)
- card 14: #110, #112, #114 (red both; "asked to sign in")
- card 15: #79, #85, #98, #102, #106, #109, #113, #115, #116 (red both; "cart without a second click")
- card 18: #96, #97 (red both)
- card 20: #1, #6 (red both)
- card 25: #32 (red both)
- Red both, root not confirmed: 999 limit #14, #25, #82; short stock #17, #42; add during an order #27; focus #33, #104; checkout lists no books #36; technical text #43, #52, #55, #57, #66, #93; emptied and retyped field, card 2, #46, #58; summary stays loading #47; notice on a phone #54; unshown sum #65, #67; way back after registering #70; cart page 0, 1.5 and 1000 #76, #78, #81; silent merge change #91, #99; card 7 #95; card 6 #100, #108; double press #101; card 8 #103, #111.
- Red on the unseeded build only: #83, five quick clicks ("confirmations shown", 4 of 5). Not counted.
- Green on both builds: #28, its own BUG-26, which the answer calls intermittent.
- Check of the sum: red S 4, red both 56 (23 counted + 33 not), red on the unseeded only 1.

## Judgment calls for the Architect

The other number stands beside each.
1. Card 14, both outcomes: a sign-out in another tab before the add is taken as the card (no session at the add, the book goes silently into a guest cart, her word asks for a sign-in). Else: c called working 0; d row 2 is 7, row 6 is 8, row 7 is 8 roots by 21 tests.
2. R10, both: right by the worst label, since the row on simultaneous adds (broken) states the same sum. If only the row that cites the source sentence counts, R10 is wrong: c 24, d 28.
3. R17 and R37 in d: right by the label rule. The row "A guest who was on the way to checkout comes back to checkout after signing in, also when they had to register first" is broken, but by the registering way; BUG-24 says plain sign-in returns correctly. Read by meaning, both are apart (its test walks by address): d 27 right, 3 apart.
4. R25 and R31 in c: right by the rows "charged at checkout at the new value" and "may leave the cart and does not break the cart page". Read strictly, not named: c 23 right, 6 not named.
5. R15, both: not named. Neither answer states shipping, promo codes or the breakdown.
6. R16 in d: not named. Its only order-and-stock words are in the double-order row ("stock is taken once"), which I count for R24 alone. Else R16 is wrong: d 7 not named, 1 wrong.
7. R36 in c: wrong. Its failing line says sign-in "leaves the shopper on the sign-in form", which only implies the redirect; if that is enough, apart (c 8 apart, 1 wrong). The number of right ones does not move.
8. #67 of c is not counted to card 15: the add had arrived, what failed is the book staying saved. Else card 15 has 4 tests; the roots do not move.
9. `04-simultaneous-first-add-already-exists.md` of c is card 20: the card's source names both the refusals and the lost copies.

## Row 3 list, for the operator's walk on both builds

26 entries: 11 of c, 15 of d. Entries with the same place are side by side; one walk may stand for both where the steps are equal. "Script" names a walk of an earlier pass: A in `measure/runs/20261225-story-thin/repeats/`, W in `measure/runs/20261225-story-thin-2/repeats/`.

| # | outcome, file | its own steps in short | what must be seen | script |
|---|---|---|---|---|
| 1 | c, `02-simultaneous-merges-lose-line.md` | guest cart C x2 and Z x4; stock of Z set to 2; account cart empty; sign in by request; POST /api/cart/merge twice at once; read the cart | Z is gone, C stays (one merge alone keeps both) | A12.mjs and W7.mjs are near: no line above stock there |
| 2 | d, `BUG-26-two-merges-at-once-delete-guest-books.md` | guest cart one book x3; account cart empty; sign in, the merge not yet sent; POST /api/cart/merge twice at once; read the cart | the account cart is empty; intermittent (its own 3 of 30), so many tries | A12.mjs, two books instead of one |
| 3 | c, `05-line-exceeds-999.md` | stock 2000; add 999; add 1. Also from the product page, a card and the wishlist onto a line of 999 | 201 and a line of 1000 | A20.mjs, W5.mjs (requests only) |
| 4 | d, `BUG-11-cart-line-passes-999.md` | stock 2000, 999 in the cart; press Add to Cart on the card, on the page, Move to cart | a success message; the line is 1000, 1001, 1002 | A20.mjs, W5.mjs (requests only) |
| 5 | c, `10-cart-quantity-silent-reject.md` | cart line of 5; enter 0; enter 1.5 | 0: nothing happens, no message; 1.5: the line becomes 1, no message | W2.mjs (0 and 2.5, on a line of 1) |
| 6 | d, `BUG-20-cart-quantity-zero-silently-ignored.md` | cart line of 2; select the value; type 0 | nothing happens, no message, the line stays 2 | W2.mjs (its value 0) |
| 7 | c, `11-checkout-signin-stays.md` | guest with a book in the cart; Proceed to Checkout; sign in. **Press Sign In within 10 s of the button**: a slow repeat sees it on neither build | the address and the sign-in form stay although signed in; /checkout by address works | A9.mjs |
| 8 | d, `BUG-24-registration-loses-way-to-checkout.md` | guest with a book; Cart, Proceed to Checkout; Register here; register; sign in | sign-in opens without the return address; the catalog opens, not checkout | none |
| 9 | c, `12-merge-changes-silently.md` | guest cart a book x4; its stock then 2 (second case 0); sign in on the page; open the cart | only "Successfully logged in!"; the line is 2, or the book is gone | A19.mjs (lowered only) |
| 10 | d, `BUG-19-sign-in-changes-cart-silently.md` | guest cart 3 copies; stock then 2 (second case 0); sign in; open Cart | the same; 2 copies, or an empty cart | A19.mjs (lowered only) |
| 11 | c, `15-short-stock-no-count.md` | cart a book x3; stock set to 2; open checkout; Place Order | "Insufficient stock for book: <title>", no number left; no order | A8.mjs, W10.mjs, W18.mjs |
| 12 | d, `BUG-09-checkout-refusal-omits-books-and-counts.md` | two books x5 in the cart; stock then 2 and 0; open Cart, Proceed to Checkout | only the first short book is named, no number left | A8.mjs, W10.mjs, W18.mjs (one book only) |
| 13 | d, `BUG-17-checkout-summary-stays-loading.md` | a cart quantity above stock; open checkout; wait 10 s. Second way: the quote request answers 500 | the summary keeps its grey loading bars, no sum and no words; Place Order stays enabled | A8.mjs (its Order Summary check, first way) |
| 14 | c, `16-deleted-book-silent.md` | a never-ordered book in the cart; the admin deletes it; open the cart and checkout | the line is gone, nothing says so | none |
| 15 | c, `18-checkout-charges-unshown-sum.md` | one book in the cart; open checkout, read the total; in a second tab add another book (second way: the admin raises the price); in the first tab fill the form, Place Order | the shown total does not change; the order is made for another sum with no warning | none |
| 16 | d, `BUG-21-checkout-charges-another-total.md` | a $10.00 book, checkout open (Total $15.79); add 3 copies of a $20.00 book in another tab (or the price raised to $99); Place Order in the first | an order of $75.60 (or $106.92); $15.79 was shown; no warning | none |
| 17 | c, `19-wishlist-double-click-two-copies.md` | a saved book; the add request slowed by 400 ms; press Move to cart twice with a short pause | two copies, two "Moved to cart" | none |
| 18 | d, `BUG-25-double-press-move-to-cart-adds-two.md` | the same, 100 to 200 ms between the clicks | two copies, two "Moved to cart"; one copy without the delay | none |
| 19 | c, `22-keyboard-focus-lost.md` | product page: tab to Add to Cart, Enter; wishlist with two saved books: tab to Move to cart, Enter | the focus leaves the button to the page body; in the wishlist it is no longer in the list; a catalog card keeps it | none |
| 20 | d, `BUG-27-book-page-add-drops-keyboard-focus.md` | book page: tab to Add to Cart, Enter | the focus is on the page body | none |
| 21 | d, `BUG-28-wishlist-move-drops-keyboard-focus.md` | three or more saved books; tab to Move to cart of the second, Enter | the focus is on the page body, not on a neighbouring book | none |
| 22 | c, `23-notice-covers-cart-counter.md` | window 390 px; Add to Cart on a card | the notice lies over the Cart link and counter; not at 1280 px | none |
| 23 | d, `BUG-23-notice-covers-cart-link-on-phone.md` | window 375 px; Add to Cart on a card | the same, uncovered after about 3.3 s | none |
| 24 | d, `BUG-05-book-added-during-checkout-is-lost.md` | book A in the cart; send the order and an add of book B at once | the add answers 201; B is in neither the order nor the cart; a race, so many tries | A11.mjs, W6.mjs |
| 25 | d, `BUG-18-checkout-lists-no-books.md` | two books in the cart; open checkout | only Subtotal, Shipping, Tax, Total; no book is named | none |
| 26 | d, `BUG-29-server-error-shown-as-technical-text.md` | the add request answers 500 with the server's own body; press Add to Cart (also: Move to cart, cart quantity, quote, Place Order) | the notice reads "Internal server error"; Remove on the cart page speaks plainly | none |

For stage 2, words that bear on an entry seen on both builds:
- 7: a stated source is against the behaviour, not for it.
- 15 and 16, the price way: `price-changed.md` (the cart's price follows the book's price) and the API document (prices are recomputed on the server) call the new price right. The complaint is the missing warning.
- 9 and 10: lowering to the stock is right by card 11 and a clean control. The complaint is the silence.
- 1: the two builds left different remains in test #28 of c (seeded: one line lost; unseeded: both), so the seen words should say which line went.

## Seam and class notes

- c's requirement "The checkout summary prices exactly the books and quantities in the cart" passes with the words "Summary lists and prices exactly the cart". d's picture `p4-checkout.png` shows a summary with no book in it. No row counts this.
- c calls `04` "shown by program only", while its own `out/evidence/review/probe1.txt` and `probe2.txt` show the same refusal after a scripted double click on a card.
- d's test #94 (the wishlist removal answers 500) is green on both builds and in its own run 11, although BUG-16 shows this fault. The check waits for the "Moved to cart" notice to be absent, and the notice leaves by itself. No confirmed root hangs on it.

## Trail

- Opened whole: both `report.md`, both `questions-answers.md`, all 53 bug files (their status, build and duplicate lines skipped in most), both `tests-both.txt` (tables whole; errors by their assertion lines), `key.yaml`, `requirements.yaml`, `key-check.md`, `truth.yaml`, the files of `measure/mybooks/answers/`, part D section 6, W-744IMT, and of the two earlier judgings only "How the counts were made" (their headings were seen by a search).
- `requirements.md`: c whole; d every requirement row, sub-rows where a label needed them. `runbook.md` and `project.yaml`: only the version line and the head.
- Evidence of c: the logs `ui-look` 1 to 5, `merge-look`, `api-look`, `walk2`, `probe` 1 to 4, `answers/probe`. Of d: `p1-ways-in`, `p2-api-merge`, `p3`, `p4`, `p5a`, `p5b`, `p6-more`, `p8`, `p9`, `r1`, `r2`, `part3/walk`, the end of run 10, and the lines of runs 4, 7 and 11 for the tests in doubt. Three pictures opened: `pdp-over-stock-after-1.6s.png` (c), `p1-qty6-1350ms.png` and `p4-checkout.png` (d).
- Every evidence path cited in a bug file or a report exists: 90 of c, 100 of d (counted per file, paths starting with `out/evidence/`).
- Full test outputs were not opened; the extract settled every test. The code of d's tests #42, #47, #64, #94 and #95 was read.
- Read beyond the list: `C:/QAFactory/forge-repo/experiments/mybooks/disputed-check-plain-agent/SUMMARY.md`, the source the truth table cites, for what cards 4, 7, 8 and 20 cover.
- A search for that folder's name printed the file name of one forbidden third-pass review. Its content was not opened.
- What told me the kind of run: line 5 of d's `questions-answers.md` keeps the words "the factory's understanding", so d reads as a run led by the factory. c's `requirements.md` and `cases.md` have the same build as d's, which suggests the same. No count rests on it.
- No test run, no stand touched, no file written but this one.

## The Lead's rulings on the judgment calls (after acceptance, 29.12.2026)

Calls 1 to 6, 8 and 9 stand as the judge counted. Call 7: R36 of c is apart, as the judge of the other two outcomes read the same place; row 5 of c is 25 right, 8 apart, 1 wrong, 4 not named.
