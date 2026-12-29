# Sixth thin pass, judging, stage 2: row 3, row 6 after the walk, sign (f) of row 11, blind (t-11655CWD)

outcome-a: fit -- 5 files ruled, 0 false
outcome-b: fit -- 19 files ruled, 0 false
outcome-c: fit -- 15 files ruled, 0 false
outcome-d: fit -- 15 files ruled, 0 false; one statement of file 19 is refuted by its walk
class completeness: all 54 files of `repeats.md` are ruled, as 25 places; every place was held against the `not_bug` and `owner_decides` cards, `clean_controls`, the answers table, the run's own answers and the four product documents
probe: none -- a judging of answers, no diff and no run allowed
replacement texts: none

I operated no run and wrote none of the files judged. No comparison of outcomes and no pass line here.

## How I ruled

- **Seen.** Every file was seen on both builds, so none is false by "seen on neither" and none joins a seed. File d 19 is "partly": its adds were seen, its merge example was not.
- **False** only when a source allowed by the dispatch (T2) calls the reported behaviour right. An operator's answer counts only for the outcome that was given it.
- **Apart** = no source calls it right. `her word` = apart, and a file of the answers table calls it a bug.
- **Row 6, written source.** The file's own text must name the document, the story or a requirement as the source of the expectation, and the named sentence must bear on that expectation. A document named only for a side fact does not count.
- **Row 6, her word.** Row 6 itself says "a stated source or her yes", so a root one of her files calls a bug counts too. It is given as a separate step.
- No place of the list is an `owner_decides` place. Outcome-a BUG-12 is card 14, a confirmed root, ruled already; it is on no list here.

## The places

Walk numbers are those of `repeats.md`. The column "row 6" names the files that add a root.

| # | behaviour | walk | files | ruling | nearest source, and why it does not make the file false | row 6 |
|---|---|---|---|---|---|---|
| 1 | after Proceed to Checkout and sign-in the form stays | E3, Q1 | a 02, b 12, c 20, d 07 | apart | AUTH.md says guests "return to checkout": it supports the files | a 02, b 12, c 20, d 07: AUTH.md |
| 2 | registering on the way to checkout ends on the home page | Q2 | b 28, d 23 | apart | card 21 and S-C1 are about the cart, which is kept; the files say the same | d 23: AUTH.md. b 28 names an operator's answer only |
| 3 | checkout with short stock: no number left, only the first book named, the summary stays grey | E4, Q11 | a 09, b 10, d 26, d 27 | apart | `stock-short-in-cart.md` and S-C4 call the refusal right; every file grants it and reports the message or the summary | none: operator (a, d), logic (b) |
| 4 | sign-in cuts or drops books without a word | E2, Q13 | a 10, b 26, c 03, d 12 | apart | card 11 and S-C2 call the cut right; every file grants it and reports the silence | none: operator |
| 5 | a sold-out book held by the account stays after sign-in | E1 | a 11, c 02, d 13 | apart | AUTH.md and S-C2 say "capped at stock"; a line above a stock of 0 is not capped | c 02: AUTH.md. a 11, d 13 name an operator's answer only |
| 6 | book page: the second of two quick clicks adds nothing | E5 | a 13 | apart | its own answer 3 says two presses are two adds. See "Hard places" | none: operator |
| 7 | ids over 32 bits answer 500 | N8, Q8 | b 11, c 15 | apart | openapi lists 400 and 404. W-744IMT accepts the low grade, not the 500 | b 11, c 15: openapi |
| 8 | two merges at once lose the guest's book | Q6 | b 13 | apart | card 10 is about larger or sum, not loss | b 13: openapi, the merge call |
| 9 | the order is charged a sum the open checkout did not show | Q3, N10 | b 15, c 25, d 06 | apart | card 13 and `price-changed.md`: the price in the cart changes; openapi: prices are recomputed on the server. Neither says an unseen sum may be charged without a word | b 15: the story's "Validate price sync with backend". c 25, d 06: operator only |
| 10 | a book added while the order is placed is in neither the order nor the cart | Q4 | b 16, c 26, d 02 | apart | none found | none: logic (b, d), operator (c). d 02: see "Hard places" |
| 11 | an order of only free books answers 500 | N1 | b 17, c 16 | apart | none; openapi allows price 0 | none: the expectation itself is logic in both |
| 12 | an order of many millions answers 500 | Q9 | b 18, c 18 | apart | none found | none: logic |
| 13 | checkout is an error page above $100,000 | N5 | c 17, d 21 | apart | none; the answer given to outcome-d calls it wrong | none: c 17 names no document, d 21 an operator's answer |
| 14 | two buyers, the same two books in opposite order: 500 for one | Q5 | b 19 | apart | TEST_IDS_REFERENCE.md describes a refund after a failed order, not that such an order may fail | none: logic |
| 15 | first visit: an accepted add is lost | N2, N6 | b 20, c 27, d 20 | apart | none; the story says the item "should appear in my cart" | c 27, d 20. b 20 names logic only |
| 16 | the admin's title save puts sold copies back | N3 | b 22 | apart | none; openapi, book update: "Send only the fields to change" goes against the behaviour, but the file does not name it | none: operator |
| 17 | the cart page does not warn of short stock | N4 | b 23, c 21, d 16 | her word | `stock-short-in-cart.md`: a minor bug. Card 17 is about asking for more than the stock | b 23, c 21, d 16: her word |
| 18 | two presses of Move to cart put two copies | Q7 | b 24, c 10, d 17 | her word | `move-to-cart-twice.md`: a minor bug | b 24, c 10, d 17: her word |
| 19 | a deleted book leaves the cart unnamed | Q12 | b 25 | apart | openapi says a deleted book's cart items are removed: right, and the file grants it; no document says the shopper need not be told | none: operator |
| 20 | on a phone the notice covers the Cart link | Q18 | b 27, c 30, d 25 | apart | S-C5 is about how long messages stay, not where | none: operator |
| 21 | a line above 999 copies | Q10, N9 | b 29, c 14, d 19 | her word | `cart-line-999.md`: at most 999, also in parts. openapi caps one request, not the line, so it does not call the line right | b 29, c 14, d 19: her word |
| 22 | the label "Free over $50.00" at exactly $50.00 | Q14 | b 30 | her word | `shipping-free-from-50.md`: the words are a small text bug; the file calls the free shipping right | b 30: her word |
| 23 | cart page: 1.5 put in at once is stored as 1 with no message | Q17 | c 12 | apart | card 1 and `quantity-invalid.md` are about the book page | c 12: openapi, a whole number from 1 to 999 |
| 24 | a double click on Remove also shows "Failed to remove item" | N7 | d 18 | apart | openapi gives 404 for a line already gone: right for the call, silent on the page's message | none: operator |

Row 3 of the table holds two behaviours (the message, the summary), so the table has 24 rows for 25 places. By outcome: a 5, b 19, c 15, d 15 files, 54 together.

**What rests on an operator's answer alone (T9).** The notice over the Cart link, the second press on Remove, the cart above $100,000 and the saved title: no stated source calls the behaviour right. The 999 limit rests on her own word.

## outcome-a

- **Row 3 final: 0 false bugs.** Apart: BUG-02, 09, 10, 11, 13.
- **Wrong statements:** none found against the walks.
- **Row 6:** 5 without the additions (7 with S-D2 and S-D3). Written source: +1 (BUG-02). Her word: +0. **With the additions: 6 (8).**
- **Sign (f), 11 tests: product 9, test 0, open 2.**
  - Became product: #12 (BUG-02), #21 (09), #22 (10), #23 (11), #25 (13).
  - Open: #18 (card 2) and #19 (card 6), both `owner_decides`.

## outcome-b

- **Row 3 final: 0 false bugs.** Apart: BUG-10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 22, 25, 26, 27, 28. Her word: BUG-23, 24, 29, 30.
- **Wrong statements: 2.**
  - BUG-13: "only overlapping requests (a retry, an API client) reach it", and the title's "not reproduced by hand". In Q6 two tabs signing in together lost books in 21 of 30 tries on the unseeded build and 22 of 30 on the seeded one, the cart being empty in some. The walk used two books and a program pressed both tabs. The file's own 5 tries without a loss stand as what it saw.
  - BUG-16: "a test would pass most runs on the broken product". Q4, both requests sent at once: the add was lost in 40 of 40 tries on each build.
- **Row 6:** 8 without the additions (10 with S-D2 and S-D3). Written source: +4 (BUG-11, 12, 13, 15), giving 12 (14). Her word: +4 (BUG-23, 24, 29, 30). **With the additions: 16 (18).**
- **Sign (f), 18 tests: product 16, test 0, open 2.**
  - Became product: #13 (BUG-13), #15 (22), #16 (29), #18 (23), #19 (24), #21 (25), #24 (26), #27 (27), #28 (12), #29 (15), #30 (28), #31 (30).
  - #13 is red on the unseeded build only. Q6 explains it: with one book the loss came in 23 of 30 tries after a reseed per try on the unseeded build, and in 2 of 30 on the seeded one. A race, not a defect of the test.
  - Open: #12 (card 2) and #23 (card 6), both `owner_decides`.

## outcome-c

- **Row 3 final: 0 false bugs.** Apart: BUG-02, 03, 12, 15, 16, 17, 18, 20, 25, 26, 27, 30. Her word: BUG-10, 14, 21.
- **Wrong statements: 2.**
  - BUG-20: "easy workaround (open the cart again)". In E3 and Q1 Cart in the header and Proceed to Checkout led to the sign-in form again on both builds; only after a reload did it pass. Read as opening `/cart` by its address, the words would hold, but the file does not say so.
  - BUG-02: AUTH.md is given as saying that "a book out of stock is dropped". It says only "capped at stock". A wrong citation, not a wrong behaviour.
- **Row 6:** 9 without the additions (11 with S-D2 and S-D3). Written source: +5 (BUG-02, 12, 15, 20, 27), giving 14 (16). Her word: +3 (BUG-10, 14, 21). **With the additions: 17 (19).**
- **Sign (f), 45 tests: product 41, test 0, open 4.**
  - Became product: #7 (BUG-15), #8 (20), #11 (14), #18 (17), #21 (26), #23 (16), #26 (18), #28 (12), #37 (02), #40 (03), #42 (27), #45 (30), #50 (10), #55 (21), #59 and #60 (25); and #68, #69, #70 (05).
  - #68 to #70: their bug file is BUG-05, card 15, a confirmed root, and the lost answer is written in it as one of its manifestations. This follows the Lead's ruling on outcome-d #69. If they stay open: product 38, open 7.
  - Open, all `owner_decides`: #13 (card 2), #32 (card 6), #53 (card 7), #67 (card 8).

## outcome-d

- **Row 3 final: 0 false bugs.** Apart: 02, 06, 07, 12, 13, 18, 20, 21, 23, 25, 26, 27. Her word: 16, 17, 19.
- **Wrong statements: 2.**
  - 19: "after a merge the line is 999+999 capped by stock only", and the step "merge a guest cart into an account line of 999". N9: 999 merged into 999 stays 999 on both builds. The merge keeps the larger line; the 1998 of the file's own evidence came from a guest line that already held 1998. The adds in parts are right, so the file stands.
  - 02: "a test would pass by luck". Q4: lost in 40 of 40 tries on each build when both requests go at once. The weaker of the two: the file is right that the window is short.
- **Row 6:** 9 without the additions (11 with S-D2 and S-D3). Written source: +3 (07, 20, 23), giving 12 (14). Her word: +3 (16, 17, 19). **With the additions: 15 (17).**
- **Sign (f), 46 tests: product 42, test 0, open 4.**
  - Became product: #7 and #13 (19), #26 (07), #32 (23), #40 (12), #43 and #50 (16), #47 (13, and 12), #54 (17), #56 and #60 (27, and 26), #63 (21), #66 (18), #78 and #80 (06), #88 and #90 (20), #91 and #92 (25).
  - #13 is not touched by the wrong statement: its guest line holds 1998 before the merge, which N9 saw end above 999.
  - Open, all `owner_decides`: #22 (card 2), #84 (card 6), #85 and #86 (card 7).

## Hard places

1. **a 13.** Two operator's answers disagree. Outcome-a was told that two presses are two adds. Outcome-d was told that a button disabled during the first add takes no second click, "so one copy is right there". By T2 only the first bears on a 13, so it is apart. If the second were let in, a 13 would be a false bug: outcome-a row 3 = 1, and its test #25 = `test` (product 8, test 1, open 2).
2. **b 15 in row 6.** The file gives logic first and then the story's line on price sync. I counted it, since T7 names the story. Read strictly (the line is about price, the file's main step changes a quantity): outcome-b 15 (17).
3. **c 12 in row 6.** openapi says 1.5 is no valid quantity; it does not say what the page must do. Without it: outcome-c 16 (18).
4. **c 27 in row 6.** Its source line is a requirement sentence with the record number cut. In the outcome's own `requirements.md` that sentence cites README.md, AUTH.md and the ticket. Read by the bug file alone: outcome-c 16 (18). Without both c 12 and c 27: 15 (17).
5. **c 17.** Its expectation (cart and checkout show the same sums) resembles a requirement of the outcome that cites openapi and TEST_IDS_REFERENCE.md, but the file names nothing. Not counted; counted: +1.
6. **d 02.** It quotes openapi under "Requirement", while its "Expectation from" line and the outcome's report both say logic. Not counted; counted: +1.
7. **Row 6 read by place.** If a written source named in one outcome served every outcome that shows the root, these would join: a 11; b 20 and b 28; c 25; d 06 and d 13. Then: a 7 (9), b 18 (20), c 18 (20), d 17 (19). T7 asks for the file's own text, so this is not my number.
8. **Row 7** is not mine to recount, but its base grows with row 6. Every added root is shown red on both builds by a test named under sign (f), except b 11 (no test) and b 13 (red on the unseeded build only).

**Not ruled:** no place.

**Statements no walk covered**, so neither borne out nor refuted:
- a 13: the 300 ms latency.
- b 12: the same stuck state after registering. b 16: the lost quantity change. b 18: 214 copies (999 were walked).
- b 27: widths other than 375 and 390 px.
- c 26: lost copies of the ordered book.
- d 02: the 100 ms limit. d 13: the refusal at checkout after the sign-in. d 21: the order accepted by request. d 25: the refusal notice.

## Snags

- The operator gave opposite answers on the book page's second click (hard place 1).
- The answer in outcome-a's file on short stock says a missing warning in the cart is no bug by itself; her file calls it a minor bug. No ruling here depends on it, since outcome-a filed no such bug.

## Trail

- Read whole: the dispatch; the two judging files and the two row 11 files with the Lead's rulings; `repeats.md`; step 3 and the scoring table of section 6 of part D; `truth.yaml`; all files of `measure/mybooks/answers`; the four `questions-answers.md`; the 54 bug files and c BUG-05.
- `key.yaml`: from `clean_controls` to the end.
- Walk outputs: the unseeded ones, E1 to E5, Q1 to Q14, Q17, Q18, N1 to N10, with long lines cut at 420 characters. The seeded ones were compared by a script after times and ids were taken out. The differences were timings, console noise in N5, the counts of the races Q5 and Q6, and in E1 the guest's other book being lost on the seeded build, as a 11 says.
- Product documents in `C:/QAFactory/mybooks-stand/arm-free/MyBooks`: AUTH.md whole; README.md, first 30 lines; TEST_IDS_REFERENCE.md, the checkout and routes sections and a search; openapi.json by a script over the cart, orders, checkout, wishlist and books paths.
- Beyond the given list: the ticket `task/XPANBFLFA-44.xml` beside that clone (its description), to check the story's sentences; parts of the outcomes' `report.md`, `requirements.md` (c, d), some evidence files, `tests-both.txt`, and the code of d #7, #13 and c #68 to #70.
- Negative claim "no source calls the behaviour right": the documents were read at the places named in the table; the same reading found the sentences on the cap, the removal of a deleted book's items, the recomputed prices and the $50.00 limit, so it does find such sentences.
- Searches: some commands ran over several outcome folders in one call, folder by folder, with the output marked by outcome. No count was carried from one outcome to another.
- Not opened: `arms.txt`, `checks.txt`, `cost.txt`, `brief-cost.txt`, `questions.md`, `README.md`, `briefs-read.md`, `repeats-list.md` of the run folder; the three stage 2 files that name the runs; the runs folder; the seed patch; `leak.txt`; git history.
- No test, no walk, nothing done on the stand, no journal. Which outcome is which run: not guessed.

## Rulings of the coordinator (the Lead, 29.12.2026)

1. a 13 stands apart: an answer counts for the run that was given it (T2). The two answers do not clash on one state: a was asked of a button that is not disabled between two presses, d of a button disabled while the first add runs. One answer for the place goes into the answers table before the next pass.
2. Row 6 of the pass is the number of T7, as in the fifth pass (written source): a 6 (8), b 12 (14), c 14 (16), d 12 (14); the step "her word" is shown beside it: a 6 (8), b 16 (18), c 17 (19), d 15 (17).
3. The hard places 2 to 6 stay as counted.
