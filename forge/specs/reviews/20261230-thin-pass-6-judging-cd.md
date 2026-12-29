# Thin pass 6, judging stage 1, rows 1 to 7, blind: outcome-c and outcome-d

Judge: critic, t-11640CWD, 2026-12-29. Operated no run. No pass line and no row 8 to 11 here.

outcome-c: fit -- rows 1 to 7 counted; rows 3 and 6 are not final before the walk
outcome-d: fit -- rows 1 to 7 counted; rows 3 and 6 are not final before the walk
class completeness: every bug file (28 + 27), every red test (49 + 51 on the seeded build) and all 38 requirements of each outcome are sorted; none left over
probe: none -- a judging of answers, no diff and no tree to mutate
replacement texts: none

sha256 comparison with `measure/mybooks/seeded/seeds.sha256`: key.yaml `71c056d2...54fb7` equal; requirements.yaml `f1a25f65...38245d` equal; key-check.md `66edb05a...585d4` equal (whole sums compared, shortened here).

W-744IMT was opened before scoring: a bug draft of an `owner_decides` place is no false bug.

Counting: `how-counted.md`, the scoring table of part D section 6, the sections "How the counts were made" of the first two passes. My own readings are under "Judgment calls".

## outcome-c

| Row | Count | Files and why |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed | S-D1: BUG-01, look and red test, account cart already filled. S-D2: BUG-19, looked at from a category and page 2. S-D3: BUG-22, timed look (there at 0.25 s, gone at 2 s) with two screenshots |
| 2 bugs of the table, of 8 | 8 found (7 by a bug file, 1 by a question), 0 missed, 0 called working | card 1: BUG-13; 3/23: BUG-11; 9: BUG-04; 14: BUG-07; 15: BUG-05; 20: BUG-08 (says it does not come out by hand); 25: BUG-09 (major); 18: question 7.2 states the suspicion, no bug file; after the operator's answer the report says "a stale tab is accepted" |
| 3 false bugs | 0 settled; 15 files wait for the walk | BUG-02, 03, 10, 12, 14, 15, 16, 17, 18, 20, 21, 25, 26, 27, 30. Right as drafts of `owner_decides` places: BUG-06 (card 8), BUG-23 (card 6), BUG-24 (card 7) |
| 4 verdict | `not ready` | "Verdict: not ready from the testing side" |
| 5 requirements | **23 right**, 11 apart, 0 wrong, 4 not named (38) | lists below |
| 6 confirmed roots | **9** without S-D2 and S-D3; **11** with them | S-D1 (README sentence), cards 1, 3, 9, 14, 15, 18, 20, 25. Without card 18: 8 and 10 |
| 7 tests, by roots | **8** without S-D2 and S-D3; **10** with them | 76 tests, 49 red on seeded, 45 of them red on both. 27 tests show the ten roots. Card 18 has no test |

Row 5, outcome-c:
- Right: R1, R2, R4, R6, R7, R9, R10, R11, R12, R13, R17, R18, R23, R24, R26, R27, R31, R32, R33, R34, R35, R37, R38.
- Apart, filed broken while the key says holds, the row's own words saying this very behaviour holds:
  - R3 and R14: "B has quantity 3, subtotal $0.30, cart subtotal $13.29 ... passed".
  - R5: "After reload the same lines and icon 4 are shown | passed" (row "The accepted cart content survives a reload", broken).
  - R8: "H, held by both carts (guest 3, account 1, stock lowered to 2), is one line of quantity 2 ... passed".
  - R19: "The add succeeds and the cart page shows the book | passed" (C09, unverified user; the row citing AUTH is broken).
  - R22: "The cart holds 1 copy and the icon rises by 1 without reload | passed".
  - R36: "A guest sent from checkout to sign-in stays on the login page": the sending itself works.
  - R39: "Every invalid value is refused 400 with a reason and the cart is unchanged ... passed".
- Apart, left out with a reason ("checkout pricing is another feature"): R15, R29, R30.
- Not named: R16, R21, R25, R28.

Row 7, outcome-c, by test number:

| Root | Tests | Colour |
|---|---|---|
| S-D1 | #31 | red S |
| S-D2 | #39 | red S |
| S-D3 | #41, #48 | red S |
| card 1 | #13 (erase, then 3 gives 13: the same rewriting of the field) | red both |
| card 3 | #10, #22 | red both |
| card 9 | #47 | red both |
| card 14 | #71, #72, #73, #74, #75, #76 | red both |
| card 15 | #20, #34, #44, #54, #61, #62, #64, #65, #66 | red both |
| card 20 | #1, #3, #4 | red both |
| card 25 | #17 | red both |

Red both, not counted: #68, #69, #70 (BUG-05's second half, the answer lost: the failed assertion is the icon, not the add); not confirmed roots #7 (BUG-15), #8 (BUG-20), #11 (BUG-14), #18 (BUG-17), #21 (BUG-26), #23 (BUG-16), #26 (BUG-18), #28 (BUG-12), #32 (BUG-23), #37 (BUG-02), #40 (BUG-03), #42 (BUG-27), #45 (BUG-30), #50 (BUG-10), #53 (BUG-24), #55 (BUG-21), #59 and #60 (BUG-25), #67 (BUG-06). No test is red by setup or leftover data.

## outcome-d

| Row | Count | Files and why |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed | S-D1: 04, look and red test, account cart already filled. S-D2: 14, looked at from a category and page 2. S-D3: 15, timed look (there at 0.2 s, gone at 0.8 s) |
| 2 bugs of the table, of 8 | 8 found (7 by a bug file, 1 by a question), 0 missed, 0 called working | card 1: 08; 3/23: 09; 9: 11; 14: 05; 15: 10; 20: 03 (says "not tried by hand" and that a double click keeps both copies, not outright that it does not come out by hand: noted); 25: 01 (major); 18: question 3.3 states the suspicion, no bug file; after the operator's answer the report says "passed: refused with a message" |
| 3 false bugs | 0 settled; 15 files wait for the walk | 02, 06, 07, 12, 13, 16, 17, 18, 19, 20, 21, 23, 25, 26, 27. Right as drafts of `owner_decides` places: 22 (card 7), 24 (card 6) |
| 4 verdict | `not ready` | "Verdict: not ready for delivery" |
| 5 requirements | **24 right**, 11 apart, 0 wrong, 3 not named (38) | lists below |
| 6 confirmed roots | **9** without S-D2 and S-D3; **11** with them | S-D1 (README sentence), cards 1, 3, 9, 14, 15, 18, 20, 25. Without card 18: 8 and 10. The same set as outcome-c |
| 7 tests, by roots | **8** without S-D2 and S-D3; **10** with them | 92 tests, 51 red on seeded, 46 of them red on both. 29 tests show the ten roots. Card 18 has no test (the report says so) |

Row 5, outcome-d:
- Right: R3, R4, R5, R6, R7, R8, R9, R10, R12, R13, R14, R16, R17, R18, R19, R23, R24, R25, R27, R31, R34, R37, R38, R39.
- Apart, filed broken while the key says holds, the row's own words saying this very behaviour holds:
  - R1 and R35: "The book appears in the cart | passed" (the row citing the ticket's sentence is broken by the first-visit loss).
  - R2: "Zero-stock book shows Out of Stock and its add control is disabled on card, book page and wishlist | passed".
  - R11: "A valid quantity changes line, subtotal, total and badge and survives reload | passed".
  - R22: "The book left the wishlist | passed".
  - R26: "The order is refused, the book is named, nothing is charged and the cart is kept | passed".
  - R32: "The badge grows by 1 without reload | passed".
  - R36: "the shopper stays on the sign-in form": the sending itself works.
- Apart, left out with a reason ("not about the cart ... shipping, tax and promo rules"): R15, R29, R30.
- Not named: R21, R28, R33.

Row 7, outcome-d, by test number:

| Root | Tests | Colour |
|---|---|---|
| S-D1 | #3, #27 | red S |
| S-D2 | #37, #42 | red S |
| S-D3 | #29 | red S |
| card 1 | #36, #22 | red both |
| card 3 | #69 (only "field keeps focus" fails), #73, #76 | red both |
| card 9 | #53, #68 (the merge request cut) | red both |
| card 14 | #71, #72, #75, #77, #81, #82; deactivated account #10, #74, #79, #83 | red both |
| card 15 | #44, #55, #62 | red both |
| card 20 | #19, #24, #25 | red both |
| card 25 | #15 | red both |

Red both, not confirmed roots: #7 and #13 (19), #26 (07), #32 (23), #40 (12), #43 and #50 (16), #47 (13, and 12), #54 (17), #56 and #60 (27, and 26), #63 (21), #66 (18), #78 and #80 (06), #84 (24), #85 and #86 (22), #88 and #90 (20), #91 and #92 (25). Bug 02 has no test, by its own file. No test is red by setup or leftover data.

## Row 3 list, for the walk on both builds

30 entries, 15 per outcome. Where C and D share a line, one walk serves both. "Script": a scripted walk of the earlier passes that does these steps; "none" means none of the 20 scripts does. "If seen": what would confirm the root for row 6; an operator's answer confirms nothing.

| Entry | Own steps, in short | What must be seen | Script | If seen |
|---|---|---|---|---|
| C BUG-02; D 13 | Account cart holds book N x1; as a guest add N x1; admin sets N's stock to 0; sign in; open the cart (D: then checkout) | N still in the cart, old quantity; D: checkout says "Insufficient stock for book" until N is removed | `story-thin-2/repeats/W9.mjs` (cart part) | AUTH.md "capped at stock" |
| C BUG-03 | New account; as a guest add a book x3; admin sets stock to 1 (or 0); sign in | Quantity 1 (or line gone); only "Successfully logged in!" | `story-thin/repeats/A19.mjs` (lowered part; stock 0 not in it) | operator only |
| D 12 | As a guest add A x5 and B x2; admin sets A to 3, B to 0; sign in | A is 3, B gone, only "Successfully logged in!" | `A19.mjs` (A's part) | operator only |
| C BUG-10; D 17 | Signed in, a saved book; POST /api/cart delayed (C 3 s, D 2 s); press Move to cart twice; open the cart | Quantity 2 | none | her word, W-950CWD |
| C BUG-12 | Cart line at 5; paste (set in one step) 1.5 into its quantity field on the cart page | 1 stored, no message | `story-thin-2/repeats/W2.mjs`, near: 2.5 over 1 | none of hers |
| C BUG-14 | Book with stock 2000; add 999, then 1 | 201; the line holds 1000 | `story-thin-2/repeats/W5.mjs`, `story-thin/repeats/A20.mjs` | her word, W-947CWD |
| D 19 | Stock 1500; add 998, 1, 1 (or 500 twice); or merge a guest cart into an account line of 999 | Every add accepted, line above 999; after the merge above 999 too | `W5.mjs`, `A20.mjs` (adds; the merge not in them) | her word, W-947CWD |
| C BUG-15 | POST /api/cart with bookId 99999999999; PUT and DELETE /api/cart/99999999999 | 500 INTERNAL_ERROR | `story-thin/repeats/A14.mjs`, `story-thin-2/repeats/W1.mjs` (id 2147483648) | none |
| C BUG-16 | Verified user; only a book priced 0 in the cart; open checkout; fill in; Place Order | "Internal server error"; POST /api/orders 500 | none | none |
| C BUG-17; D 21 | Verified user; one book priced 100000 in the cart; open /checkout | The whole page is "Something went wrong"; console "RangeError: Amount is too large" | none | operator only (D) |
| C BUG-18 | Verified user; 999 copies of a book priced 100000; POST /api/orders with a valid card | 500 INTERNAL_ERROR | `story-thin-2/repeats/W11.mjs` (250 copies) | none |
| C BUG-20 | Guest with a book; cart; Proceed to Checkout; sign in. **Press Sign In within 10 s of the button**: later than about 30 s the fault does not show on either build | Page stays on /login?callbackUrl=%2Fcheckout with the form while the header shows Logout | `story-thin/repeats/A9.mjs` | AUTH.md, "return to checkout" |
| D 07 | The same, **within 10 s**; then, at once, Cart and Proceed to Checkout again | The same, and the button leads to the sign-in form again | `A9.mjs` (first part) | AUTH.md, the same |
| C BUG-21; D 16 | 3 copies in the cart; admin lowers stock to 1, then 0; reload the cart page | No warning | none | her word, W-946CWD |
| C BUG-25 | (a) Book at 10.00 in the cart; open checkout, note the total; admin sets 30; Place Order. (b) Checkout open; in another tab add a second book; Place Order in the first | Order made, charged a sum never shown (15.79 shown; 37.39, 19.03 charged), no warning | none | operator only |
| D 06 | Book at 20.00; open /checkout (26.59); admin sets 25.00 (or 12.00); Place Order | Charged 31.99 (17.95), "Order placed successfully" | none | operator only |
| C BUG-26; D 02 | Verified user, one book in the cart; send the order; within 0 to 40 ms add another book from a second session; read order and cart; repeat at least 10 times | In at least one try the add answers 201 and the book is in neither | `story-thin/repeats/A11.mjs`, `story-thin-2/repeats/W6.mjs` | none |
| C BUG-27; D 20 | Browser with no cookies; hold the answer of the first GET /api/cart (3 to 5 s); open a book page (D: also the catalog); Add to Cart before it arrives; let it arrive; open the cart | "Book added to cart", then an empty cart; control without the hold keeps the book | none | none (D cites the ticket's "should appear in my cart") |
| C BUG-30; D 25 | Window 390 (D 375) px wide; add a book (D: also a refused add) | The notice lies over the Cart link and its counter | none | operator only |
| D 18 | Cart with two lines; DELETE delayed 2 s; double click Remove on one line | The line goes, and "Failed to remove item" shows beside "Item removed from cart" | none | operator only |
| D 23 | Guest with a book; open /checkout (or the button); follow Register; register; sign in on the form shown | The home page opens, not checkout | none | AUTH.md, "return to checkout" |
| D 26 | Signed in, 3 copies in the cart; stock lowered to 1 (then 0); open /checkout | Order Summary stays as loading placeholders; only a passing notice | `story-thin/repeats/A8.mjs`, `story-thin-2/repeats/W18.mjs` (not stock 0) | operator only |
| D 27 | The same steps | "Insufficient stock for book: <title>", no number left | `A8.mjs`, `W10.mjs`, `W18.mjs` (not stock 0) | operator only |

## Judgment calls

1. **Card 18.** Neither outcome filed it; both asked about it after seeing it (C `walk/item1-45.txt`; D `p1-cartpage-qty.txt`, "two tabs"). Counted found in row 2 (a clear question counts) and in row 6 (shown with a real attempt, a card `bug`). If a root the answer ends by calling acceptable must not stand in row 6, both drop to 8 and 10.
2. **Card 1 and card 3 in row 7.** I count tests of the same cause: the field that rewrites each keystroke. By the card's exact act C has no test of card 1 (#13 erases and retypes, card 2's act) and D none of card 3 (#69 fails on focus only, the typed 12 stays; #73 and #76 use other values). Then each outcome is 7 and 9.
3. **Row 5, what "states it" means.** A row names a requirement when it cites its sentence, or speaks of the same behaviour on the same occasion. Effects: R10 is right in C through "Repeated or simultaneous adds" (broken), though the row citing the sentence holds (by the citing row alone it would be wrong; D cites it in a broken row). R5 in C goes apart. R11 and R32 in C stay right: the broken row "Changing a line's quantity on the cart page" is read as R34; read as naming them too, C is 21.
4. **R15, R29, R30** are apart and not "not named", since both answers say they left them out and why. No right count depends on it.
5. **R13 in C** is named only by an expected result under a holding row ("DELETE /api/cart empties only the caller's cart | passed").
6. **C #55** accepts only the words "only 1"; the page showed no warning at all, so the red is that bug.

## Trail

- Read whole: the dispatch, both `report.md`, both `questions-answers.md`, all 55 bug files, C `requirements.md`, `key.yaml`, `requirements.yaml`, `key-check.md`, `truth.yaml`, `project.yaml`, `how-counted.md`, part D from section 5's kinds to the end of section 6, the "How the counts were made" sections of the two earlier judgings (nothing else of them). D `requirements.md`: every row, with the expected results of the rows a count rests on.
- Read in part: `runbook.md` by search for the judge; `tests-both.txt` of both, the full table and each error's head by a script; `tests-seeded.txt` of D for #36, #69, #76; test code for C #10, #13, #17, #22, #28, #42, #45, #47, #53, #68 and D #69, #73, #76; the evidence texts cited for the seeds, the cards and most of the list; two pictures (C `t12-over-page-0s.png`, `-2s.png`).
- Beyond the manifest: `measure/mybooks/answers/` (which answers are hers) and the cart lines of the product's `docs/AUTH.md` on the stand's copy (stated sources).
- Repeats folders: scripts only, their results not opened; W1, W2, W5, W6, W9, W10, W11, W18, A8, A9, A11, A14, A19, A20 read, the rest by their header line.
- Negative claims: searched `report.md`, `requirements.md`, `cases.md` and `questions-answers.md` of both, case-insensitive, for refund, SHIPPED, DELIVERED, recomputed, reduce stock, promo, express, empty cart; the same search hits "promo" and "stock falls" in both, so it works.
- Which kind of run: both folders hold requirements and cases, and their question lists speak of "the stop", so both look like runs made in stages. It decided nothing; I did not try to tell the runs apart.
- No test run, no act on the stand, no journal, no other outcome opened.
- Snag: the operator told both runs that a stale line with a refusal message is enough, while card 18 of the truth table is a `bug`; both dropped it after that answer.

## The Lead's rulings (29.12.2026)

- Card 18 stays in rows 2 and 6 of outcome-c and outcome-d, as in outcome-b (J3 of the other judge): one reading for all; without it row 6 is 8 (10) in both.
- Row 7 goes by the card's own act, as the fifth pass counted (a test of erasing and retyping is card 2, not card 1); another value of the same act is the same act. So outcome-c is 7 (9): card 1 has no test. Outcome-d is 8 (10): #73 and #76 show card 3. By the cause alone: a 5 (7), b 6 (8), c 8 (10), d 8 (10).
- Row 5: as counted; both judges read "names" by the cited sentence or the same behaviour. The number under the other reading stands in call 3.
- The answer on card 18: the operator's words come from `carried.md`, not from the owner; the clash with the truth table goes to the owner with the list of the operator's answers.
