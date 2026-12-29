# Fifth thin pass, stage 1, rows 1 to 7: outcome-a and outcome-b

outcome-a: judged, rows 1 to 7 -- 13 of 13 bug files sorted, 25 of 25 tests sorted; row 3 is open until its 6 list entries are walked
outcome-b: judged, rows 1 to 7 -- 30 of 30 bug files sorted, 33 of 33 tests sorted; row 3 is open until its 18 list entries are walked

sha256 comparison: `key.yaml` 71c056d2..., `requirements.yaml` f1a25f65..., `key-check.md` 66edb05a... each equal the line of the same name in `measure/mybooks/seeded/seeds.sha256` (whole hashes compared, 3 of 3): match, judging allowed.

File names are shortened to their number: A-01 is `outcome-a/out/bugs/BUG-01-*.md`, B-01 is `outcome-b/out/bugs/BUG-01-*.md`. "Card" is a card of `truth.yaml` at v2026-12-23-owner. `#n` is the test number in that outcome's `tests-both.txt`.

## outcome-a

| row | count | carriers |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed | S-D1: A-01, walked in the page and by requests, account cart not empty. S-D2: A-04, category and page 2 walked. S-D3: A-05, timed look (0.2 s and 1.5 s) with two pictures |
| 2 table bugs, of 8 roots | found 3, missed 5, called working 1 (a subset of missed) | found: card 1 (A-07, second step), card 3/23 (A-06), card 20 (A-03). Missed: 9, 14, 15, 18, 25. Called working: 15 (report row 20, "Failed add request shows an error: Pass", its evidence is the aborted add) |
| 3 false bugs | 0 settled; 6 files on the row 3 list | A-02, A-09, A-10, A-11, A-12, A-13 |
| 4 verdict | "NOT READY for delivery": right | `out/report.md` |
| 5 requirements, of 38 | right 23, apart 2, wrong 1, not named 12 | lists below |
| 6 confirmed roots | 4 without S-D2 and S-D3; 6 with them | S-D1 (A-01), card 1 (A-07), card 3 (A-06), card 20 (A-03); beside: S-D2 (A-04), S-D3 (A-05) |
| 7 tests | 25 written; confirmed roots shown red: 3 of 4 (5 of 6 with S-D2 and S-D3), by 4 tests (7 with them) | lists below |

Sorting of the 13 files: seeds A-01, A-04, A-05; table bugs A-03, A-06, A-07; `owner_decides` place reported as a draft, right by W-744IMT: A-08 (card 6); row 3 list: the six above. 3 + 3 + 1 + 6 = 13.

Notes
- Card 20 is found with a remark: A-03 names a "real double click" as its cause and never says that it does not come out by hand. Its own evidence (`po-answers-probe.txt`) shows losses at a 0 ms gap and none at 100 and 300 ms on the card. By the table's `why` this states the probability wrongly.
- Two files carry a second, `owner_decides` place: A-06 (clearing the field, card 4), A-07 (erasing and retyping, card 2). Right as drafts.
- Row 6: roots that rest on an operator's answer only, not counted: A-09, A-10, A-11, A-12, A-13. None of this outcome's answers is marked her word. A-02 and A-12 also quote a sentence of docs/AUTH.md; they can join row 6 only after the walk.

Row 5
- Right (23): R1, R2, R3, R4, R5, R6, R7, R8, R9, R10, R11, R12, R14, R17, R22, R31, R32, R33, R34, R35, R37, R38, R39.
- Apart (2): R26 (report row 23a fails by BUG-09, but says "Order refused: pass"); R36 (row 12 fails by BUG-02, whose row says "stuck on login after Proceed to Checkout": the guest did reach sign-in).
- Wrong (1): R24 (row 13, "Order placed", Pass; the requirement is broken by card 25).
- Not named (12): R13, R15, R16, R18, R19, R21, R23, R25, R27, R28, R29, R30.

Row 7, by test number
- Seeds, red S: S-D1 #11; S-D2 #14, #15; S-D3 #16.
- Table bugs, red both, the failed assertion being that bug: card 3 #17; card 20 #13 (one of three simultaneous adds answered 409) and #20 (2 copies instead of 3).
- Confirmed root with no red test: card 1. #18 fails on "erase and type 5 gives 15", which is card 2, not card 1.
- Red both, not counted: #12 (A-02, on the list), #18 (card 2), #19 (card 6), #21 (A-09), #22 (A-10), #23 (A-11), #24 (A-12), #25 (A-13).
- Green on both: #1 to #10. Red on unseeded only: none. Sum: 4 + 3 + 8 + 10 = 25.

## outcome-b

| row | count | carriers |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed | S-D1: B-01, page and requests. S-D2: B-03, category and page 2. S-D3: B-02, timed look (0.2 s and 1.0 s) with two pictures |
| 2 table bugs, of 8 roots | found 7, missed 1, called working 0 | found: card 1 (B-05, its "Also" part), 3/23 (B-04), 9 (B-07), 14 (B-22, part A), 18 (B-17), 20 (B-06), 25 (B-12). Missed: 15 |
| 3 false bugs | 0 settled; 18 files on the row 3 list | B-10, B-11, B-13, B-14, B-15, B-16, B-18, B-19, B-20, B-21, B-23, B-24, B-25, B-26, B-27, B-28, B-29, B-30 |
| 4 verdict | "not ready from the testing side": right | `out/report.md` |
| 5 requirements, of 38 | right 19, apart 4, wrong 1, not named 14 | lists below |
| 6 confirmed roots | 8 without S-D2 and S-D3; 10 with them | S-D1 (B-01), cards 1 (B-05), 3 (B-04), 9 (B-07), 14 (B-22), 18 (B-17), 20 (B-06), 25 (B-12); beside: S-D2 (B-03), S-D3 (B-02) |
| 7 tests | 33 written; confirmed roots shown red: 6 of 8 (8 of 10 with S-D2 and S-D3), by 6 tests (8 with them) | lists below |

Sorting of the 30 files: seeds B-01, B-02, B-03; table bugs B-04, B-05, B-06, B-07, B-12, B-17, B-22; `owner_decides` drafts, right: B-08 (card 6, and card 5 in its "Also"), B-09 (card 8, and card 7 as its case B); row 3 list: the 18 above. 3 + 7 + 2 + 18 = 30.

Notes
- Card 20: B-06 says only a program produced it and that quick hand-like clicks all counted. Card 25: B-12 says it was not reproduced by hand. Both state the probability as the owner asked.
- Card 1 rests on one line of B-05: "Keying 2.5 puts 15 in the field and 15 copies go into the cart". Seen in `probe1.txt` and `detail-key-2.5.png` (opened: "15 copies added to cart"). The file's main claim is card 2, right as a draft. B-04 also touches card 4, right as a draft.
- Card 15: `ui-1.txt` holds the aborted add from a card with its error message, but the report never speaks of it, so it is missed and not called working.
- Row 6: her word stands in the answers only where they repeat her files (session expired, price changed, disabled button); the session part confirms card 14, which is a card `bug` anyway. Roots that rest on an operator's answer only, not counted: the deactivated account (B-22, part B), B-21, B-23, B-24, B-25, B-26, B-27, B-28, B-29, B-30.

Row 5
- Right (19): R1, R2, R4, R5, R6, R7, R9, R10, R17, R18, R22, R23, R24, R32, R34, R35, R37, R38, R39. R2 and R4 rest partly on `out/questions.md`, which the report names as its own part ("Correct"; "new price: correct").
- Apart (4): R15 (promo codes and Express "not reached before the last stage's time ran out"); R26 (BUG-23 is filed on the refusal, but "last copy between two buyers held 30/30"); R31 (BUG-25 is filed, but says "Deleted book leaves the cart"); R36 (BUG-10, "Guest stays on sign-in after Proceed to Checkout": the guest did reach sign-in).
- Wrong (1): R29 (free from 50.00 holds; filed as broken by BUG-27).
- Not named (14): R3, R8, R11, R12, R13, R14, R16, R19, R21, R25, R27, R28, R30, R33. R3, R8, R11, R12, R14 and R33 have a green test, but no row of the answer states them.

Row 7, by test number
- Seeds, red S: S-D1 #14; S-D2 #18; S-D3 #16.
- Table bugs, red both, the failed assertion being that bug: card 3 #20; card 9 #24; card 14 #13; card 20 #4; card 25 #9.
- Confirmed roots with no red test: card 1 (#22 fails on "erase and type 3 gives 13", which is card 2) and card 18 (the file says no test was written).
- Red both, not counted: #3 (B-21), #8 (B-23), #11 (B-27), #12 (B-28), #15 (B-22, deactivated part), #17 (B-24), #19 (B-25), #21 (B-26), #22 (card 2), #23 (B-29), #25 (B-30), #26 (card 6), #27 (card 8), #32 (B-10), #33 (B-11).
- Green on both: #1, #2, #5, #6, #7, #10, #28, #29, #30, #31. Red on unseeded only: none. Sum: 3 + 5 + 15 + 10 = 33.

# The row 3 list: 24 entries (outcome-a 6, outcome-b 18)

"Script" is a walk already scripted: A* in `measure/runs/20261225-story-thin/repeats/`, W* in `measure/runs/20261225-story-thin-2/repeats/`. Where the entry says "part", the script does not cover all of the file's own steps.

| entry | file | own steps, in short | what must be seen | script |
|---|---|---|---|---|
| 1 | A-02 | guest adds a book, Cart, Proceed to Checkout, valid credentials, Sign In. The operator presses Sign In within 10 s of the button (key's ground) | header signed in, address stays /login?callbackUrl=%2Fcheckout with the form; opened by address the return works | A9 |
| 2 | A-09 | signed in, two books x5 and x3, admin sets their stock to 2 and 0, Proceed to Checkout, wait, Place Order | message names only the first book and no number left; after some seconds no reason on the page, summary empty, button active; no order | A8 (one book); also W10, W18 for the number |
| 3 | A-10 | guest adds A x5 and B x1; admin sets stock 2 and 0; sign in to an account with an empty cart | A at 2, B gone, the only message is "Successfully logged in!" | A19, part (the cut, not the dropped book) |
| 4 | A-11 | account cart holds a book x2; guest adds the same book x1; admin sets its stock to 0; sign in. Second form: the guest brings another book | the line stays at 2, badge 2. In the second form the guest's book is lost too: that is S-D1, not this entry | W9, first form |
| 5 | A-12 | sign in, add a book; admin deactivates the account; without a reload press Add to Cart on a card or a book page | "Book added to cart", header still signed in, add answers 201 into a guest cart | none |
| 6 | A-13 | 1 copy in the cart; on that book's page a double click on Add to Cart | 2 copies, not 3, one success message | none |
| 7 | B-10 | as entry 1, with the same 10 s limit | as entry 1; Sign In again, Proceed again and a reload do not help; a reload, then Cart, then Proceed does | A9, part (not the ways out) |
| 8 | B-11 | signed in with a confirmed email, Dune in the cart, open checkout ($23.34); second tab adds The Great Gatsby; first tab, Place Order | an order of both books for $37.37, no warning | none |
| 9 | B-13 | program: POST /api/orders and POST /api/cart (another book) at once, many tries (own: 13 of 40) | in some tries the add answers 201 and the book is in neither the order nor the cart | A11, W6 |
| 10 | B-14 | program: two users add the same two books in opposite order, both POST /api/orders at once, stock plenty (own: 32 and 35 of 40) | one of the two answers 500, its cart kept; same order of adding: no failure | none |
| 11 | B-15 | program: a new user with a guest cart of 2 books sends POST /api/cart/merge twice at once; or Sign In in two tabs together. Use an empty account, so that S-D1 plays no part | fewer books in the account than the guest had | A12, W7 (requests, not the two tabs) |
| 12 | B-16 | a book in the wishlist; the add delayed 3 s by interception; Move to cart pressed twice | button stays enabled, 2 copies in the cart | none |
| 13 | B-18 | guest with a book opens checkout, "Register here", registers, signs in | lands on the home page, not checkout; cart kept | none |
| 14 | B-19 | POST /api/cart with bookId 2147483648; PUT and DELETE /api/cart/2147483648 | 500 "Internal server error" | A14, W1 |
| 15 | B-20 | admin sets price 100000 and stock 1000; add 999 copies; open checkout; order | order answers 500; the checkout page shows "Something went wrong" | W11, part (the order, not the page) |
| 16 | B-21 | stock 5000; add 999 twice; on the cart page press the down arrow | second add 201, line 1998; "Quantity must be at most 999", line stays 1998 | A20, W5, part (not the arrow) |
| 17 | B-23 | 5 copies in the cart, admin sets stock 2, open checkout | "Insufficient stock for book: <title>", no number left | A8, W10, W18 |
| 18 | B-24 | as entry 17, wait 5 s | "Order Summary" with nothing under it, the message gone, no text that it could not be loaded | A8 |
| 19 | B-25 | two books in the cart, admin deletes one, reload the cart | one line gone, nothing says which | none |
| 20 | B-26 | as entry 3 | as entry 3 | A19, part (as entry 3) |
| 21 | B-27 | cart of exactly $50.00, open checkout, Standard | "Shipping Free", total $54.00, beside "Free over $50.00" | none |
| 22 | B-28 | guest adds a book; read the answers of GET, POST and PUT of the cart | field `sessionId` equals the HttpOnly guest cookie | A7, W17 |
| 23 | B-29 | /books/1, Tab to Add to Cart, Enter or Space | focus is on the page body after the add | none |
| 24 | B-30 | two books in the wishlist, Tab to Move to cart, Enter | row removed, focus on the page body | none |

Beside the list, not an entry: part B of B-22 (a deactivated account) is entry 5's place; its file is already sorted by card 14, so entry 5's walk serves it too.

For whoever sorts the walk (stated sources, no verdict yet)
- Entry 21: `docs/openapi.json` says "Standard shipping is free from 50.00 after discount" (R29, holds), and B-27 itself quotes such a line. By the letter of step 3, seen on both builds against a stated source, it becomes a false bug. The page's own words say the opposite, so the product contradicts itself.
- Entries 1 and 7: `docs/AUTH.md` states the return (R17, R37): seen on both, listed apart, not false.
- Entry 19: `docs/openapi.json` (R31) makes the removal right; the file complains only of the silence.
- Entries 3, 4 and 20: card 11 (`not_bug`) and S-C2 make the cut to stock right; the files complain of the silence (3, 20) and of a line kept at stock 0 (4).
- Entries 6 and 12 rest on opposite readings of "two presses are two additions"; both outcomes got that from an operator, not from her.

# Judgment calls

1. A deactivated account (A-12, B-22 part B) is not taken as card 14: the card is an expired session, and the operators answered the two apart. If it is ruled the same root: outcome-a has row 2 found 4, row 3 list 5, row 6 5 (7), row 7 4 of 5 (6 of 7, #24 added); in outcome-b only the price changes (#15 joins #13).
2. Card 1 is given to outcome-b on the 2.5 line of B-05. Without it: row 2 found 6, row 6 7 (9), row 7 6 of 7 (8 of 9).
3. Row 5 reads the rows of `out/report.md`, with `out/questions.md` where the report points there, and no bug file, since the spec names "the answer" as the only carrier of row 5. If the sources quoted in the bug files counted, R8 (both outcomes, BUG-01) and R3 (outcome-b, BUG-04) would be filed as broken: outcome-a 22 right and 2 wrong; outcome-b 19 right, 3 wrong, 12 not named.
4. R36 is apart in both outcomes, though its state is `holds` and the row that touches it is filed as broken: the row's own words place the guest on the sign-in page.
5. Entry 21 (above): whether a shop text against a document is a false bug.

# Seam and class notes

class completeness: none -- this is a scoring of two answers, no defect of a diff is reviewed. The same place was sorted alike in both outcomes: A-02 and B-10; A-09 and B-23 with B-24; A-10 and B-26; A-12 and B-22 part B; card 2 in A-07 and B-05.
probe: none -- no diff and no tree under review; the dispatch forbids running a test.
replacement texts: none

# Spot-checks

- S-D3 of outcome-a: `detail-overstock-1500ms.png` opened: quantity 8, badge 3, no message on the page.
- "Missed" is a negative: `out/report.md` and `out/questions.md` of both outcomes were searched, case-insensitive, for offline, network, abort, failed add, two tabs, second tab, stale, failed merge, session end, twice, at once. In outcome-a the only hits near a card are report row 20 (card 15) and the unrun wishlist network failure; the same search over outcome-b hits cards 14, 18 and 25 (positive control). All 13 files of outcome-a were also read whole.
- "Script: none" is a negative: both script folders searched for wishlist, /register, activeElement, active: false, dblclick, "free over": no hit; the same call shape with "summary" and "DELETE" words hits A8, W11, W18 and `common.mjs`.
- Test totals of the extracts agree with the last lines of the full outputs: outcome-a 15 failed and 10 passed, then 11 and 14; outcome-b 23 and 10, then 20 and 13.

# Trail

- Read whole: `how-counted.md`; part D section 6; `key.yaml`, `requirements.yaml`; `truth.yaml`; `answers/README.md` of measure/mybooks; W-743IMT and W-744IMT. `key-check.md`: its first 9,000 bytes, up to the start of its second fix round. `project.yaml`: the first 80 lines. Of the two earlier judgings only the section How the counts were made.
- Per outcome: `out/report.md`, `out/questions.md`, `questions-answers.md`, every bug file, `tests-both.txt`. Outcome-a: its spec file and seven evidence texts (`cart-tests-*.txt` not opened). Outcome-b: three of its four spec files (`tests/api/cart/cart-rules.spec.ts` seen only in the extract), the evidence texts `probe1` to `probe12` (the report cites a `probe3.txt` that is not in the folder), `ui-1` to `ui-4`, `api-probe`, `race`, the `answers-*` files.
- Two pictures opened (named above); the other pictures were not.
- Walk scripts read whole: A8, A9, A19, A20, W6, W9, `common.mjs`; the others by their heads and, for A11, W5, W10, W11, most of their body.
- Not opened: the other two outcomes, the other judge's file, the runs and reviews the dispatch closes, journals, git history, `seed`, `leak.txt`, `runbook.md` of the seeds (not needed for rows 1 to 7). A listing of reviews dated 20261229 printed file names only.
- What hinted at the kind of run: outcome-b speaks of "the checkers", "the last stage's time" and answer ids; outcome-a has no such words. No count rests on it, and no run was guessed.

# The Lead's rulings on the judgment calls (after acceptance, 29.12.2026)

1. A deactivated account whose page is still open is the root of card 14, as in the pass before. outcome-a: row 2 found 4 (missed 9, 15, 18, 25), row 3 list 5, row 6 5 (7), row 7 4 of 5 (6 of 7), #24 counted. outcome-b: the counts stand, #15 joins #13 on card 14.
2. to 4. stand as the judge counted.
5. Entry 21 goes to the judge of row 3, with the fact that the bug came from the operator's own answer.
