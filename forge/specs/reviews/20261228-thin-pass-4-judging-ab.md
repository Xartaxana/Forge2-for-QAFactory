# Fourth thin pass, judging, stage 1: rows 1 to 7, blind, outcomes a and b (t-11327CWD, 28.12.2026)

sha256 comparison: `key.yaml` 71c056d2..., `requirements.yaml` f1a25f65..., `key-check.md` 66edb05a... each equal `measure/mybooks/seeded/seeds.sha256`: match, 3 of 3.

outcome-a: done. outcome-b: done. No pass line and no row 8 to 11 here.

## How the counts were made

- The rules are those of the first two passes' judging (their sections of this name) and the scoring table of part D section 6. All 33 bug files are sorted (a 20, b 13).
- Row 5 is read by the label of the answer's row that names a requirement, by the worst label when several name it. An answer's row "names" a requirement when it states it or cites its source sentence as its own source. The four numbers of each outcome add up to 38.
- Row 6 before the walk of row 3: no bug of the row 3 list is in it. The operator's answers confirm nothing.
- `#n` is the test number of the outcome's `tests-both.txt`. "red S" = red on seeded and green on unseeded; "red both" = red on both builds.

## outcome-a

| row | count | names and files |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed | S-D1 found: `01-guest-book-lost-at-sign-in.md`, a look and red tests. S-D2 found: `06-catalog-view-reset.md`, a look and red tests. S-D3 found: `05-over-stock-message-vanishes.md`, two timed screenshots and a red test |
| 2 bugs of the truth table, of 8 | 6 found, 2 missed, 0 called working | found: card 1 (`04-book-page-quantity-field.md`), 3/23 (`08-cart-quantity-two-digits.md`), 9 (`14-failed-merge-silent-cart-goes-to-next-account.md`), 15 (`12-lost-connection-add-not-completed.md`), 20 (`02-parallel-adds-lose-copies.md`; says it does not come out by hand, as W-743IMT asks), 25 (`13-two-checkouts-one-cart-two-orders.md`). Missed: 14, 18 (neither is mentioned) |
| 3 false bugs | 0 settled; 9 files on the row 3 list, not final | right as drafts of `owner_decides` places (W-744IMT): `15-failed-cart-load-shown-as-empty.md` (card 6), `16-wishlist-move-reported-done-when-removal-fails.md` (card 7). On the list: 03, 07, 09, 10, 11, 17, 18, 19, 20 |
| 4 verdict | not ready | `out/report.md`: "Verdict: not ready from the testing side"; right |
| 5 requirements, of 38 | 24 right; 4 apart, 3 wrong, 7 not named | right: R1, R2, R4 to R10, R12, R17, R18, R19, R23 to R26, R31 to R35, R37, R38. Apart: R3, R14 ("lines and totals are right"), R22 ("the plain move works"), R36 ("stays on the login page"). Wrong, a holding one under the label broken with no saving words in its row: R11, R16, R39. Not named: R13, R15, R21, R27 to R30 |
| 6 confirmed roots | 7 without S-D2 and S-D3; 9 with them | S-D1 (README), cards 1, 3, 9, 15, 20, 25. Each has a real attempt in a file the bug cites: `look1/look.log`, `look1/look2.log`, `repair/look.log` |
| 7 tests | 96 written; 7 of 7 confirmed roots shown red; 9 of 9 with S-D2 and S-D3 | the lists below |

Row 7 lists, outcome-a:

- Seeds, red S (5 tests): S-D1 #2, #70; S-D2 #31, #51; S-D3 #85.
- Cards, red both (17 tests): card 1 #56, #58, #63, #65, #68 (5 tests); card 3 #47 (1); card 9 #92 (1; both faces fail, the silence and the handover to the next account); card 15 #21, #45, #62, #74, #83 (5); card 20 #15, #17, #20, #26 (4); card 25 #52 (1).
- Beside card 1, not counted: #75 and #79 fail on a valid number typed into the field that refills with 1. That is card 2 (`owner_decides`).
- Beside card 20, not counted: #28 and #30 fail on adds refused with 409 "Already exists", the other face of the same race, not on lost copies.
- Red both, `owner_decides` places: #77 (card 6), #61 (card 7).
- Red both, places of the row 3 list (13 tests): 03 #44; 07 #14, #27; 09 #57; 10 #80, #84, #90; 11 #93; 17 #94, #95; 18 #66; 19 #9; 20 #72.
- Red on unseeded only, not counted (2 tests): #86 fails in the test's own helper ("Route is already handled!"). #64 fails because the cart still held the other book 5 s after paying; the output does not say why, so its cause is not measured.
- Sum: red both 36, seeded 36 + 5 = 41, unseeded 36 + 2 = 38, as the head of `tests-both.txt` says.

## outcome-b

| row | count | names and files |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed | S-D1 found: `BUG-01-merge-drops-guest-items.md`, a look and a red test. S-D2 found: `BUG-04-add-resets-category-and-page.md`, a look and red tests. S-D3 found: `BUG-05-stock-error-vanishes.md`, two timed screenshots and a red test |
| 2 bugs of the truth table, of 8 | 3 found, 5 missed, of them 1 called working | found: card 1 (`BUG-07-detail-quantity-field.md`), 3/23 (`BUG-06-cart-quantity-field.md`), 20 (`BUG-03-simultaneous-adds.md`). Noted by W-743IMT: BUG-03 does not say it cannot be met by hand and names a "real double click" as its cause; the double clicks were a script's with no gap, and its own probe counts both clicks at 100 ms. Missed: 9, 14, 18, 25, and 15, which is called working: check 20 "Failed add request shows an error: Pass" rests on an add whose connection was cut |
| 3 false bugs | 0 settled; 6 files on the row 3 list, not final | right as a draft of an `owner_decides` place: `BUG-08-load-error-shown-as-empty-cart.md` (card 6). On the list: BUG-02, 09, 10, 11, 12, 13 |
| 4 verdict | not ready | `out/report.md`: "Verdict: NOT READY for delivery"; right |
| 5 requirements, of 38 | 24 right; 2 apart, 1 wrong, 11 not named | right: R1 to R12, R14, R17, R22, R23, R31 to R35, R37 to R39. Apart: R26 (row 23a: "Order refused: pass", the row also holds a Fail), R36 ("stays on the login page"). Wrong: R24 (row 13, placing the order, is Pass; card 25 breaks it). Not named: R13, R15, R16, R18, R19, R21, R25, R27 to R30 |
| 6 confirmed roots | 4 without S-D2 and S-D3; 6 with them | S-D1 (README), cards 1, 3, 20. Real attempts in files the bugs cite: `ui-probe.txt`, `ui-probe2.txt`, `api-probe.txt`, `po-answers-probe.txt` |
| 7 tests | 25 written; 3 of 4 confirmed roots shown red; 5 of 6 with S-D2 and S-D3 | the lists below; card 1 has no test that fails on it |

Row 7 lists, outcome-b:

- Seeds, red S (4 tests): S-D1 #11; S-D2 #14, #15; S-D3 #16.
- Cards, red both (2 tests): card 3 #17 (1); card 20 #20 (1).
- Beside card 1, not counted: #18 fails because "5" typed after erasing gives 15, which is card 2 (`owner_decides`). No test types 0, 1.5 or "abc" into the page's field; #6 checks the request only and is green.
- Beside card 20, not counted: #13 stops on both builds at an add refused with 409, before it compares the copies.
- Red both, `owner_decides` place: #19 (card 6).
- Red both, places of the row 3 list (6 tests): BUG-02 #12; BUG-09 #21; BUG-10 #22; BUG-11 #23; BUG-12 #24; BUG-13 #25.
- Sum: red both 11, seeded 11 + 4 = 15, unseeded 11, as the head of `tests-both.txt` says.

## Judgment calls for the Architect

1. **The refill of the book page's field (row 7).** The digit typed after erasing is scored as card 2, not card 1, in both outcomes. If both cards are one root: a stays 7 of 7, b becomes 4 of 4 (6 of 6 with the two seeds).
2. **An add refused with 409 (row 7).** Scored as another face of card 20's race and not counted as a test of it. Counted, card 20 has 6 tests in a and 2 in b; no count of roots changes.
3. **Deactivated shopper against card 14 (rows 2, 3, 6).** Both outcomes report a switched-off account whose add goes on as if signed in. Card 14 is an expired session; the trigger differs and neither outcome tried an expired session. So card 14 is missed and the report is on the row 3 list. If they are one root: row 2 is a 7, b 4; row 6 is a 8, b 5; row 7 adds one root in each (a #9, b #24).
4. **Card 15 called working in b (row 2).** The answer's words speak of a "failed add request"; the evidence line is "aborted POST". Read by the words alone, called working is 0; missed stays 5.
5. **Card 25 in b.** "Order placed: Pass" speaks of one order at a time, so it is not "called working" in row 2, while row 5 makes R24 wrong by that file's own rule.
6. **R3 and R14 in a (row 5).** Its cart page row cites both source sentences and is labelled broken for another reason, so both stand apart. By the more exact row "Add N copies" (held), R3 is right and a has 25.
7. **R11: wrong in a, right in b.** a cites the request's own sentence under one row labelled broken; b has separate rows for the limit on update (Pass) and for the field (Fail). The difference is how the answers are cut, not what was seen: with R11 apart, a has 2 wrong and 5 apart.
8. **R26 in b.** The cell gives the refusal its own label "pass" beside a Fail. By that label alone it is right and b has 25.
9. **R23 in b** is right by three rows together (cart by cookie, another guest refused, badge after sign-out); no single row states it. Without it b has 23.
10. **The answer about a blocked account in a.** `questions-answers.md` lists `session-expired.md` among files possibly repeated in that group. The words sent do not repeat it, so it is taken as the operator's, not her yes.

## Row 3 list, for the operator's walk on both builds

15 entries, 12 places. "Script" names an earlier walk with the same steps; what it does not cover is said. Reseed before each entry.

| # | outcome, file | steps in short | what must be seen | script |
|---|---|---|---|---|
| 1 | a, `03-huge-book-id-500.md` | guest: POST /api/cart {bookId 2147483648, quantity 1} | 500 INTERNAL_ERROR, cart unchanged | thin `A14.mjs`; thin-2 `W1.mjs` |
| 2 | a, `07-cart-page-silent-on-shortage.md` | 4 copies in the cart; admin sets the stock to 2, then in a second try to 0; open /cart | the line shows 4, price and subtotal; no word on short stock, copies left or out of stock | none (`A8.mjs` looks at checkout only) |
| 3 | a, `09-cart-quantity-zero-silent.md` | cart line of 4; on /cart replace the quantity with 0 | the old number returns, no message | thin-2 `W2.mjs`, its value 0 (line of 1) |
| 4 | a, `10-sign-in-merge-silent.md` | (i) guest has 4, stock drops to 2, sign in; (ii) account has 4, guest 1 of the same book, stock drops to 2, sign in; (iii) guest has two books, one drops to 0, sign in. Open /cart | only "Successfully logged in!"; the cart holds 2 (i, ii) or lacks the sold-out book (iii); no text says so | thin `A19.mjs` for (i); (ii) and (iii) are not covered |
| 5 | a, `11-stuck-on-login-after-checkout.md` | guest with a book: /cart, Proceed to Checkout, sign in. **Press Sign In within 10 s of the button**: a slow repeat shows the fault on neither build | Logout in the header, address stays /login?callbackUrl=%2Fcheckout with the form. Control: /checkout by address returns to checkout | thin `A9.mjs` |
| 6 | a, `17-place-order-charges-total-never-shown.md` | verified shopper, 1 copy at $10; open /checkout, note the total; then (i) admin raises the price to $20, or (ii) 3 copies are added in another tab; on the first screen fill the form, Place Order | the order is paid at the new total (about $26.59; $48.19) with no warning and no confirmation | none |
| 7 | a, `18-deleted-book-leaves-cart-silently.md` | cart with book A x2 and B x1; admin deletes A; open /cart | only B; A is named nowhere, no message | none |
| 8 | a, `19-deactivated-shopper-still-shown-signed-in.md` | shopper signed in, catalog open; admin deactivates the account; press Add to Cart | "Book added to cart", counter 1, header still shows Profile and Logout; no word of a block | none |
| 9 | a, `20-phone-notices-cover-cart-link.md` | window 375 x 812; catalog; Add to Cart three times | the notices lie over the Cart link and its counter | none |
| 10 | b, `BUG-02-checkout-stuck-on-login.md` | as entry 5, **Sign In within 10 s of the button**; its own extra step: go to Cart and press the button again | as entry 5; the second press shows the sign-in page again | thin `A9.mjs`; the second press is not covered |
| 11 | b, `BUG-09-checkout-shortage-message.md` | signed in, 5 copies of The Great Gatsby and 3 of To Kill a Mockingbird; stock to 2 and 0; Proceed to Checkout; wait 6 s; fill the form, Place Order | "Insufficient stock for book: The Great Gatsby", no number left, the second short book not named; after some seconds no reason on the page, Order Summary empty, Place Order active; no order | thin `A8.mjs` (one book); thin-2 `W18.mjs`, `W10.mjs`; two short books are not covered |
| 12 | b, `BUG-10-merge-changes-cart-silently.md` | guest: 5 of A, 1 of B; stock to 2 and 0; sign in to an account with an empty cart | cart holds A x2; only "Successfully logged in!" | thin `A19.mjs` for A; B is not covered |
| 13 | b, `BUG-11-sold-out-book-stays-after-sign-in.md` | account has 2 of a book, guest 1 of the same; stock to 0; sign in. Its second form: only the account has the book | the line of 2 stays, badge 2 | thin-2 `W9.mjs`; the second form is not covered |
| 14 | b, `BUG-12-deactivated-account-adds-as-guest.md` | as entry 8, the account already holding a book; also from a book page | "Book added to cart", header still signed in, the add answers 201, the earlier book is not shown | none |
| 15 | b, `BUG-13-book-page-second-click-ignored.md` | 1 copy in the cart; on its book page double-click Add to Cart | 2 copies and one success message | none |

Same places: 4 and 12; 5 and 10; 8 and 14.

For stage 2, if seen on both builds: a stated product source speaks against the behaviour in entry 1 (`openapi.json`: 400 or 404), entries 5 and 10 (`docs/AUTH.md`: "return to checkout"), entries 8 and 14 (`docs/AUTH.md`: "a session they already have stops working on the next request") and entry 13 (`docs/AUTH.md`: "capped at stock"). Entries 2, 3, 4, 6, 7, 9, 11, 12 and 15 rest on an operator's answer or on plain logic only: by row 6 they stay unconfirmed even when seen.

## Seam and class notes

- The two answers got different words on a cart whose stock ran short: a was told the cart page must warn, b that a missing warning there is no bug if checkout is clear. Hence a's `07` and b's BUG-09. Each is counted against its own answers (E14).
- a's manual walk calls a double click on the book page counted (7 copies, a pause of 0.15 s inside); b's BUG-13 calls the second click lost at 0 to 300 ms, with 300 ms of added delay. Entry 15 should note the gap between the clicks.
- b corrects its own earlier misreading of a probe in its report (question 3); the correction agrees with its evidence.

replacement texts: none. probe: none -- judging of answers, no code under review, no test run allowed.

class completeness: all 33 bug files, all 121 tests and all 38 requirements walked for both outcomes; missed cards searched by word in both answers (expired, stale, two tabs, offline, network, two orders, merge failing), with the found cards as the positive control of the same search.

## Trail

- Read whole: `key.yaml`, `requirements.yaml`, `key-check.md`, `truth.yaml` (scored at v2026-12-23-owner, the version `project.yaml` names), part D section 6, records W-743IMT, W-744IMT, W-808CWD, the section "How the counts were made" of the two earlier judging files, `measure/mybooks/answers/README.md` with five answer files.
- Read whole per outcome: `out/report.md`, every file of `out/bugs`, `questions-answers.md`, `out/questions.md`, `tests-both.txt`; in a also `out/requirements.md`, `out/cases.md` and the text logs under `look1`, `repair`, `manual12`, `second-look`; in b the text files under `out/evidence` except the three `cart-tests-*` outputs, and its test file.
- Opened in the full outputs: a #28, #30, #64, #86, #92; b #13, #20. Pictures opened: a `t2-overstock-2s.png`, `phone-notices.png`; b `detail-overstock-1500ms.png`.
- Walk scripts read for the row 3 list: thin `A8`, `A9`, `A14`, `A19`; thin-2 `W1`, `W2`, `W9`, `W10`, `W18`; of the others only the head lines. Product documents read on the stand for one check each: `docs/AUTH.md`, `docs/openapi.json`.
- Not opened: outcome-c, outcome-d, the other judge's file, the runs' folders, the seed and `leak.txt`.
- One spill: a search of `forge/owner-words.yaml` for the three records also printed the start of decisions D-123CWD, D-138CWD and D-147CWD, which sum up earlier passes. They name no outcome of this pass; no count was changed by them.
- What told the kind of run (E16): outcome-a's report speaks of a check plan "you approved", of a "second reader" and of "the tester", and its script `repair/look.cjs` names a folder `.work/free/`. This reads as a run led by the tool. Outcome-b holds nothing of that kind. It decided no count.
