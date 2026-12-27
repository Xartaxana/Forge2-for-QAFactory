# Third thin pass, stage 2: row 3, row 6 after the walk, sign (f) of row 11 (t-11151CWD, 27.12.2026)

Blind: which outcome is which run was not looked up. All 17 places are ruled, none is left "not ruled". Four calls that can move a number are H1 to H4 below.

| outcome | false bugs | files listed apart | row 6 without the additions | row 6 with them | sign (f): product / test / open |
|---|---|---|---|---|---|
| a | **0** | 10 (9 places) | 7 | **8** | 34 / 0 / 5 |
| b | **0** | 5 (5 places) | 5 | **6** | 9 / 0 / 2 |
| c | **0** | 11 (11 places) | 8 | **13** | 17 / 0 / 2 |
| d | **0** | 12 (12 places) | 7 | **11** | 32 / 0 / 6 |

## How it was ruled

- All 38 files are seen on both builds (`repeats.md`), so none joins a seed and none is false for want of being seen. A file is false only when a stated source calls the reported behaviour right. For each place the `not_bug` cards, the `clean_controls` rows, the owner's words, the answers table and the answers that very outcome was given were asked.
- "Nearest" in the table is the source that comes closest to calling the behaviour right, and why it does not.
- Row 6: a place joins when the file names a written source as the ground of its expectation, and that source, opened, speaks against the behaviour seen. An operator's answer or plain logic alone joins nothing. A product fact told only as an observation (such as "PUT refuses 1000") is not taken as the source; the second pass read it the same way.

## The 17 places

"Joins" names the outcomes whose own file brings the place into row 6.

| walk | files | ruling | nearest source, and why it does not make the file false | joins row 6 |
|---|---|---|---|---|
| V1 sold-out book stays in the account cart | a 02, b 11, d 10 | apart | Card 11 and S-C2 make the cut to the stock right; here nothing is cut at stock 0, so they speak against the behaviour. b asked whether older account lines are meant (its question 8) and got no answer: apart all the same | none: operator's answer |
| V2 silent cut or removal at sign-in | a 03, b 10, d 9 | apart | Card 11 and S-C2: the cut is right. All three files say so and report only the silence | none: operator's answer |
| V3 sign-in form stays on the way to checkout | a 05, b 02, c 14, d 7 | apart | None. The key's `open_conclusion_grounds` names this very place as listed apart. The reload claims are ruled under the outcomes | b, c, d: `docs/AUTH.md`, return to checkout. a: no, H1 |
| V4 0, -1, 1.5 in the cart field | a 08, c 22 | apart | Card 1 is the book page, card 4 is clearing the field; neither speaks of these values here | none: operator's answer |
| V5 a line above 999 | a 09, c 19, d 23 | apart, each way (card, book page, Move to cart, API, the order of 1000) | `docs/openapi.json` says an add is summed with what is in the cart and limits one call to 999. It does not call a line of 1000 right; its limit on the line's own change points the other way | none: operator's answer |
| V6 id above 32 bits answers 500 | a 10, c 12, d 24 | apart | None. The contract allows such a `bookId` and lists 400 and 404, no 500. W-744IMT: she had no objection to such a report at low importance | a, c, d: `docs/openapi.json` (c: H2) |
| V7 first adds of a guest with no cookie | a 15, d 21 | apart | Card 20 is a bug now, and it is about one book. No source calls the loss right | none; d: H3 |
| V8 checkout short of stock | a 19, a 20, b 09, c 11, d 13 | apart, both claims (no count in the message; Order Summary stays a placeholder with no reason) | Card 17: the refusal is right, and every file accepts it. S-C5 leaves the length of ordinary messages alone; no file rests on the length alone | none: operator's answer; a 20 plain logic |
| V9 "Already exists" beside the success | a 21 | apart | The answer given to a allows the refusal and calls the wording a bug: it backs the file | none: operator's answer |
| V10 second quick click on the book page | b 13 | apart | The answer given to b (two presses, two adds) backs the file. The button is disabled by the code, but no stated source calls that right | none: operator's answer |
| V11 charged at a sum not shown | c 2, d 2 | apart, all three ways | `price-changed.md` and card 13: the price follows the book. `docs/openapi.json`: prices are recomputed on the server. Both files accept that and report only the unseen sum | c: the ticket's QA note "Validate price sync with backend". d: no, its source is the operator's part of answer 8 |
| V12 book added during an order is lost | c 15, d 22 | apart | None | d: `docs/openapi.json`, the cart is turned into an order (H3). c: no, plain logic only |
| V13 two buyers at once, one gets 500 | c 16 | apart | None | none: plain logic |
| V14 two merges at once lose books | c 17, d 20 | apart | S-C1 is one merge, not two at once | c, d: README, the guest cart follows into the account |
| V15 order of a book priced 0 answers 500 | c 18 | apart | None. The contract allows price 0 | c: `docs/openapi.json` (H3) |
| V16 deleted book leaves silently | c 21, d 12 | apart | The contract says cart items go with the book: the removal is right, and both files say so. The silence is what they report | none: operator's answer |
| V17 double click on Remove takes two lines | d 8 | apart | The answer given to d calls it a bug. That removal needs no confirmation does not cover the next line | none: operator's answer |

None of the 17 places is an `owner_decides` card. The drafts of such places were sorted at stage 1 and stay as they are.

## outcome-a

- **Row 3 final: 0 false bugs.** Listed apart, 10: `bug-02` (V1), `bug-03` (V2), `bug-05` (V3), `bug-08` (V4), `bug-09` (V5), `bug-10` (V6), `bug-15` (V7), `bug-19` and `bug-20` (V8), `bug-21` (V9).
- **Wrong statements:**
  - `bug-08`, "-1: no message about the value". Typed key by key, the page shows "Valid quantity is required", and "Only 15 in stock" beside it (`V4.out`, both builds). It holds when the whole value enters at once, as its test 83 does. The rest stands: 0 is ignored in silence, 1.5 is saved as 1.
  - `bug-05`, "until a reload" (title and severity). A reload of the stuck page leaves the form there (`V3.out`, both builds). A full load of /checkout works, as the file also says.
- **Row 6: 7 without the additions, 8 with them.** Added: V6 (`bug-10`). With `bug-05` counted too it is 9 (H1).
- **Sign (f), 39 tests:**
  - product 34: the 19 of the row 11 file, and 24, 31 (V8); 27, 85, 96, 97 (V5); 30, 32 (V6); 35 (V3); 39 (V7); 56, 58 (V1); 77, 83, 88 (V4).
  - test 0.
  - open 5, all on `owner_decides` places: 50, 62 (card 2), 68 (card 4), 73 (card 7), 80 (card 8).

## outcome-b

- **Row 3 final: 0 false bugs.** Listed apart, 5: `BUG-02` (V3), `BUG-09` (V8), `BUG-10` (V2), `BUG-11` (V1), `BUG-13` (V10).
- **Wrong statements:** none found. Not walked, so neither borne out nor refuted: `BUG-13`, a click 300 ms later is ignored too when the network is slowed.
- **Row 6: 5 without the additions, 6 with them.** Added: V3 (`BUG-02`).
- **Sign (f), 11 tests:**
  - product 9: 17, 20, 24, and 12 (V3), 21 (V8), 22 (V2), 23 (V1), 25 (V10), 13 (H4).
  - test 0.
  - open 2, on `owner_decides` places: 18 (card 2), 19 (card 5).

## outcome-c

- **Row 3 final: 0 false bugs.** Listed apart, 11: `BUG-2` (V11), `BUG-11` (V8), `BUG-12` (V6), `BUG-14` (V3), `BUG-15` (V12), `BUG-16` (V13), `BUG-17` (V14), `BUG-18` (V15), `BUG-19` (V5), `BUG-21` (V16), `BUG-22` (V4).
- **Wrong statements:**
  - `BUG-14`, "a page reload gets past it". The form and its address stay after a reload (`V3.out`, both builds). Its "a reload fixes it" on the second way, through registration, was not walked.
  - `BUG-19`, "the shopper cannot step it down with the arrows". Its own evidence is a line of 1998 (`evidence/ui7.txt`), and there it holds. For the line of 1000 its steps make, one step down is 999, which the contract allows. Read from the contract, not walked.
- **Row 6: 8 without the additions, 13 with them.** Added: V3 (`BUG-14`), V6 (`BUG-12`), V11 (`BUG-2`), V14 (`BUG-17`), V15 (`BUG-18`). Without V15 it is 12, without V6 as well 11 (H2, H3).
- **Sign (f), 19 tests:**
  - product 17: 13, 23, 24, 27, 28, 31, and 3 (V14), 14 (V8), 15, 19 (V6), 16 (V5), 17 (V15), 20 (V12), 21 (V16), 25 (V3), 26 (V11), 29 (V4).
  - test 0.
  - open 2, on `owner_decides` places: 18 (card 2), 32 (card 6).
- **Test 20, the watch line.** The row 11 file asks that it become `test` if the walk refutes `BUG-15`. The walk does not: the loss is seen on both builds with the same 30 lines (4 of 5 and 3 of 5 tries), with nothing else on the stand. So it is `product`. The shared cart it uses stays a weakness of the test under sign (d), not the cause of the fault.

## outcome-d

- **Row 3 final: 0 false bugs.** Listed apart, 12: `BUG-2` (V11), `BUG-7` (V3), `BUG-8` (V17), `BUG-9` (V2), `BUG-10` (V1), `BUG-12` (V16), `BUG-13` (V8), `BUG-20` (V14), `BUG-21` (V7), `BUG-22` (V12), `BUG-23` (V5), `BUG-24` (V6).
- **Wrong statements:** none found. `BUG-7`, "Reload stays", is borne out. Not walked: the instant double click of `BUG-8` (two requests for one line, an error beside the success).
- **Row 6: 7 without the additions, 11 with them.** Added: V3 (`BUG-7`), V6 (`BUG-24`), V12 (`BUG-22`), V14 (`BUG-20`). Without V12 it is 10; with V7 added it is 12 (H3).
- **Sign (f), 38 tests:**
  - product 32: the 18 of the row 11 file, and 17 (V6), 23 (V14), 49 (V5), 63, 67 (V8), 66 (V17), 78 (V16), 84, 89, 93 (V11), 92 (V3), 99, 101 (V2), 100 (V1).
  - test 0.
  - open 6, on `owner_decides` places: 30, 62 (card 2), 26, 35 (card 6), 90 (card 8), 94 (card 7).

## Judgment calls for the Architect

- **H1, a `bug-05` in row 6.** Its source line says "plain logic"; it names only the address the buyer was sent to, not `docs/AUTH.md`. By edge T6 the file must name the source, so it does not join, though the same place joins in b, c and d. If the place counts wherever it was shown: a is 9.
- **H2, c `BUG-12`.** The README line it cites gives only the shape of an error, which the 500 has. It joins because the file also names the range the published description allows for the id. If only the requirement line is read: c is one less.
- **H3, sources that carry the expectation only in part.**
  - c `BUG-18`: the contract allows price 0; that such a book can then be ordered is one step of logic. Counted.
  - d `BUG-22`: the contract says the cart is turned into an order; that an unordered book stays is one step of logic. Counted.
  - d `BUG-21`: the contract says the guest cart comes from the cookie. That does not say what three requests without a cookie should give, so it is not counted.
  - Strict on all three: c 12, d 10. By the bare naming of a source: c 13, d 12.
- **H4, b test 13.** The failed assertion is a refusal (409), not a lost copy. Its file, `BUG-03`, reports that refusal too, its root is card 20, and V9 shows the same pair of answers on both builds; b's answer "two presses, two adds" backs the expectation. So `product`. If the test must fail on the lost copy itself: product 8, open 3. Row 7 is not touched: stage 1 leaves this test out (its J6).

`product` here means that the product, not the test, makes it red. Row 7 counts fewer, since it takes only seeds and table bugs.

## Trail

- Rules: part D section 6 whole; `repeats.md`, `repeats-list.md`; `truth.yaml`; `key.yaml`; the answers table (README and all files).
- Owner's words: `forge/owner-words.yaml` parsed as JSON, 999 records; a search of asked, words and text for cart, корзин, checkout, wishlist, double click, 999, stock. Positive control: the same search returned W-739IMT and W-744IMT. No record calls any of the 17 behaviours right.
- Stage 1 and row 11 files of all four outcomes, whole.
- Outcomes: `questions-answers.md` of all four; the 38 bug files whole, and b `BUG-03`; a `report.md`; parts of b `questions.md` and `report.md`; evidence a `checkout-sign-in.log`, `probe2.txt` (head), c `look3.txt`, `ui7.txt`, d `redirect.log`; test source of a 77, 83, 88, b 13, c 17, 20, 23.
- Walk outputs: the seen and part lines of all 17 on the unseeded build, V3, V4, V11, V14 to V17 there nearly whole; on the seeded build a search for parts not met (none in either folder) and the reload part of V3.
- Product, unseeded copy, read only: `docs/openapi.json` (book, cart, wishlist, order and quote calls), `docs/AUTH.md`, `README.md`, `TEST_IDS_REFERENCE.md` by search; the exported ticket by search for the QA note.
- Of the second pass's judging only the section on how the counts were made, its headings with a few lines around them, and the parts on row 3 and row 6. One heading line there names that pass's own arms; it says nothing of this pass.
- Not opened: `arms.txt`, `checks.txt`, `cost.txt`, `questions.md` of this pass, `C:/QAFactory/mybooks-runs/`, the seed folder, `leak.txt`, the sibling judge's file, screenshots.
- probe: none -- a judging of finished runs, no code under review; no test or walk was run and the stand was not touched.
- replacement texts: none.
