# Fourth thin pass, judging, stage 2: row 3, the additions to row 6, sign (f) of row 11, blind (t-11338CWD, 28.12.2026)

row 3, all four outcomes: done, 32 of 32 bug files ruled, none left as not ruled.
row 6 additions, sign (f): done for all four.
Nothing here compares the outcomes and no pass line is given.

## How the rulings were made

- The order is step 3 of the judge's paragraph in part D, section 6. By `repeats.md` all 32 files were seen on both builds, and every `part` line of the 24 walk outputs ends in "met" on both. So nothing is false for being seen on neither build, and nothing joins a seed.
- That leaves one question per place: does a stated source call the reported behaviour right? Asked each time: the `not_bug` cards, `clean_controls`, her words, the product's documents, and the answer that very outcome was given.
- "Apart" means listed apart: neither false nor confirmed by this row.
- An operator's answer that calls the behaviour a bug keeps a file off the false list. It confirms nothing in row 6.
- Row 6 additions follow T7: the bug file's own text must name a written source that existed before the run (the story, a product document or contract, the product's own message). A source only I know of is not credited.

## The places

| # | place | files | walk | ruling | why no source makes it false, or what decides it | written source named in the file (row 6) |
|---|---|---|---|---|---|---|
| 1 | an id above 32 bits answers 500 | a 03, c BUG-12, d 16 | P1, V6 | apart | `docs/openapi.json` gives 400 and 404 for these calls, no 500. W-744IMT accepts the low severity; it does not call the answer right | yes: a and d the API description; c the README's error form and the id range of the published description |
| 2 | the cart page is silent when stock fell below the line | a 07, d 07 | P2 | apart | both outcomes were told the page must say it. Card 17 is about refusing an add, not this | no: the answer only |
| 3 | 0 typed over the quantity on the cart page returns with no message | a 09, c BUG-22 | P3, V4 | apart | card 1 is the book page; card 4 is clearing the field, not typing 0. c was told that a quantity outside the range is refused with a message | no; borderline 1 |
| 4 | sign-in lowers or drops books without a word | a 10, b BUG-10, d 02 | P4, V2 | apart | card 11 and S-C2 call the cut to stock right. All three files accept the cut and report the silence; all three outcomes were told the silence is wrong | no: the answer only |
| 5 | after Proceed to Checkout the sign-in form stays | a 11, b BUG-02, c BUG-14, d 03 | P5, V3 | apart | `docs/AUTH.md` says guests return to checkout; the key's `open_conclusion_grounds` says to list it apart | yes, all four: `docs/AUTH.md` |
| 6 | Place Order charges a total the open checkout did not show | a 17, c BUG-2, d 11 | P6, V11 | apart, both claims | see "Two claims in place 6" | c yes: the story's QA note on price sync; a and d no |
| 7 | a book deleted by the admin leaves the cart without a word | a 18, c BUG-21 | P7, V16 | apart | `docs/openapi.json` calls the removal right, and both files accept it; neither it nor card 19 speaks of the silence. Both outcomes were told to expect a message | no: the answer only |
| 8 | an account switched off while signed in goes on as signed in | a 19, b BUG-12 | P8 | confirmed root, card 14 | ruled before this review (T6); on no false list, not ruled again | already in the starting number |
| 9 | on a phone the notices lie over the Cart link | a 20 | P9 | apart | S-C5 speaks of how long the add message stays, not where it lies. README, `TEST_IDS_REFERENCE.md` and `docs/` say nothing of notices on a phone. The outcome was told it is a bug | no: the answer only |
| 10 | a sold-out book stays in the account cart after sign-in | b BUG-11 | V1 | apart | see "Clean controls that come near" | no: the answer only; borderline 2 |
| 11 | checkout names a short book with no count, and the reason fades | b BUG-09, c BUG-11 | V8 | apart | card 17 and S-C4 call the refusal right, and both files accept it. Both outcomes were told the count must be shown | no: the answer only |
| 12 | the second of two quick clicks on the book page is not counted | b BUG-13 | V10 | apart | b was told two presses are two adds. Card 20 is another root (requests in parallel); here the button is off during the request | no: the answer only |
| 13 | a book added while an order is being placed is lost | c BUG-15 | V12 | apart | no source speaks of it for this outcome | no: plain logic |
| 14 | two buyers, the same two books, one gets 500 | c BUG-16 | V13 | apart | no source calls the 500 right | no: plain logic |
| 15 | two merges at once lose guest books | c BUG-17 | V14 | apart | see "Clean controls that come near" | yes: README, the guest cart follows the user |
| 16 | a book priced 0 cannot be ordered alone | c BUG-18 | V15 | apart | `docs/openapi.json` allows price 0 (minimum 0) | yes: `docs/openapi.json` |
| 17 | repeated adds pass 999 copies in a line | c BUG-19 | V5 | apart | the contract adds the quantity to the line, but caps a set quantity at 999. c was told 999 is the limit of a line | yes: the product's message "Quantity must be at most 999" |
| 18 | registering on the way loses the return to checkout | d 18 | P10 | apart | d was told the return must survive registration. The opposite answer, given to c, binds c only, and c filed no bug | yes: `docs/AUTH.md`; borderline 3 |

Check of the sum: a 9, b 6, c 11, d 6, together 32 files in 18 places. 30 files apart, 2 a confirmed root, 0 false.

### Two claims in place 6

- **The silent charge (a 17, c BUG-2, and the money in d 11).** Card 13 says a cart follows a changed price; the files do not dispute that. "Prices are recomputed on the server; the client never sends amounts" (R25) says who sets the amount, not whether the shopper is told. W-739IMT is about one cart ordered twice. None calls the silent charge right.
- **The later book must stay out of the order (d 11).** "Pay for the signed-in user cart and turn it into an order" (R24) comes nearest, since the later book is in the cart when the button is pressed. It names no moment and does not say that an unseen book may be charged. Apart. The answer d 11 cites was given on a narrower question (a book added while the order is being made), so d stretches its source; that is no false bug.

### Clean controls that come near

- **S-C2 and b BUG-11.** The control holds that the same book ends with the larger quantity, capped at stock. V1 shows a line of 2 with stock 0, so the cap is not applied. The file reports the control's rule broken, which is the opposite of disputing it. Its second form (only the account holds the book) is outside the control. It is b's own open question 8; an answer to d allows it, but binds d only.
- **S-C1 and c BUG-17.** The control holds that a guest's books reach an account with an empty cart. The file says this holds for one merge and for two in turn, and reports the loss for two at once. V14 shows the same, control included.

### Places of hers (T5)

None of the 32 files is itself an `owner_decides` place. The drafts on such places (cards 2, 5, 6, 7, 8) were sorted at stage 1 and are not touched here.

## outcome-a

- **Row 3 final: 0 false bugs.** Apart, 8 files: 03, 07, 09, 10, 11, 17, 18, 20. Confirmed root: 19 (card 14).
- **Wrong statements: 3.**
  - 07, Severity and Impact: the shopper meets the shortage "only when the order is refused" and is refused "without having been warned". V8: with stock already short, checkout shows "Insufficient stock for book: ..." as it opens, for about 4 s, before anything is pressed.
  - 11, Severity: "the way round (click Cart again)". P5 and V3: Cart and a second Proceed to Checkout lead to the same form.
  - 20, Actual: "The three notices lie over the whole header". P9: the first lies over it; the second and third start at y 83 and 150, below the header's 64. The outcome's own picture shows the same. The title's claim stands.
- **Row 6: 8 without the additions, 10 with them** (03 and 11). With S-D2 and S-D3: 10 and 12.
- **Sign (f), 38 red on the unseeded build: product 30, test 1, open 7.**
  - To product, 13: #9, #14, #27, #44, #57, #66, #72, #80, #84, #90, #93, #94, #95.
  - Still open: #61, #75, #77, #79 (`owner_decides`: cards 7, 2, 6, 2); #28, #30 (an add refused with 409, no bug file ruled here); #64 (no order was made; cause not measured).

## outcome-b

- **Row 3 final: 0 false bugs.** Apart, 5 files: BUG-02, 09, 10, 11, 13. Confirmed root: BUG-12 (card 14).
- **Wrong statements: 0.** Shown beside: BUG-13 does not say that a pause between the clicks longer than the request makes both count. The walk covers the double click only.
- **Row 6: 5 without the additions, 6 with them** (BUG-02). With S-D2 and S-D3: 7 and 8.
- **Sign (f), 11 red on the unseeded build: product 8, test 0, open 3.**
  - To product, 6: #12, #21, #22, #23, #24, #25.
  - Still open: #18 (card 2), #19 (card 6), #13 (an add refused with 409).

## outcome-c

- **Row 3 final: 0 false bugs.** Apart, 11 files: BUG-2, 11, 12, 14, 15, 16, 17, 18, 19, 21, 22.
- **Wrong statements: 1.**
  - BUG-14, Severity: "a page reload gets past it". V3 and P5: after a reload of the stuck page the form is still there on both builds; what works is a full load of `/checkout`. The file's other sentence, that a reload fixes the way through registration, was not walked.
  - Not counted, a rate that moves with timing: BUG-17 says one book is usually left; in V14 usually none is (15 of 20 tries on the unseeded build, 18 of 20 on the seeded).
- **Row 6: 8 without the additions, 14 with them** (BUG-2, 12, 14, 17, 18, 19). With S-D2 and S-D3: 10 and 16.
- **Sign (f), 19 red on the unseeded build: product 17, test 0, open 2.**
  - To product, 11: #3, #14, #15, #16, #17, #19, #20, #21, #25, #26, #29.
  - Still open: #18 (card 2), #32 (card 6).

## outcome-d

- **Row 3 final: 0 false bugs.** Apart, 6 files: 02, 03, 07, 11, 16, 18.
- **Wrong statements: 1.**
  - 07, Severity: "the shopper learns only at payment". V8, as for a 07: checkout names the short book as it opens. The other half, "not told how many are left", is right.
- **Row 6: 8 without the additions, 11 with them** (03, 16, 18). With S-D2 and S-D3: 10 and 13.
- **Sign (f), 27 red on the unseeded build: product 23, test 0, open 4.**
  - To product, 7: #5, #24, #30, #53, #59, #64, and #54 (the account switched off, card 14 by T6; its file 17 is already a confirmed root).
  - Still open: #39, #43 (card 6), #41 (card 7), #58 (card 8).

## Borderline readings, each with the other number

1. **Place 3 is not added to row 6.** a 09 quotes a "confirmed requirement": the outcome's own wording, accepted by the operator. The contract line behind it in `requirements.md` does not speak of a message for 0. c BUG-22 says the server refuses 0 with a message, but quotes none and says the page never sends it. If both count: a 11, c 15.
2. **b BUG-11 is not added.** `docs/AUTH.md` and `docs/openapi.json` say "capped at stock", which supports it, but the file names neither. If a source the judge knows counts: b 7.
3. **d 18 is added.** The file names `docs/AUTH.md`, whose sentence covers every guest sent to sign in, though it does not mention registration, as the outcome's own question says. If only the operator's answer carries it: d 10.
4. **c BUG-2 is added.** The story's note is short, and `requirements.yaml` R4 reads it as the cart showing the new price, which holds. If the note is not taken as a source for this: c 13.
5. **c BUG-19 is added.** The message stands under Actual and not in the source line, but it states the very limit the line passes. If only the source line counts: c 13.
6. **Sign (f) and `owner_decides`.** T5 lists those places apart as hers, and T8 turns "apart" into product. I read T8 as meaning the places of row 3 step 3 and left hers open. Read the other way: a product 34, open 3; b 10 and 1; c 19 and 0; d 27 and 0.
7. **a 07 and d 07, the wrong statement.** It rests on a message that fades in about 4 s, and holds when the stock fell before checkout was opened. When it falls under an open checkout, the shopper does learn it only at Place Order.

## Seam and class notes

- Row 7 beside these additions, not asked and not a new count of that row: every added root has a test red on both builds. a: #44, #93. b: #12. c: #26, #15 with #19, #25, #3, #17, #16. d: #24, #5, #30. The root of place 8 is shown by a #9 and b #24.
- The outcomes were given opposite answers on two places: the silent cart page (a and d a bug; b and c no bug if checkout is clear) and the return after registration (c no bug, d a bug). No file is false by it, because no outcome filed a bug against its own answer.
- class completeness: all 32 files read whole and matched with their walk's lines; each place asked against every `not_bug` card (10, 11, 13, 16, 17, 21), all five clean controls, both words quoted in the dispatch, and the outcome's own answers. Cards 10, 16 and 21 touch no place.
- probe: none -- a judging of finished outcomes, no code under review; the dispatch allows no test and no walk.
- replacement texts: none.

## Trail

- Read whole: part D section 6; both stage 1 files; both row 11 files; `repeats.md`; `truth.yaml`; `key.yaml`; `C:/QAFactory/mybooks-seeds/requirements.yaml` (long lines cut); every file of `measure/mybooks/answers`; per outcome `questions-answers.md`, the bug files of the list (in d also 17) and `out/questions.md` (of d the first 9,000 bytes).
- Walk outputs: all 24 on the seeded build, with long lines and some long outputs cut; on the unseeded build by script, the seen lines (equal to the seeded ones, 24 of 24), the count of "met" parts (equal, none "not met") and the lines named above for P5, P9, V3, V5, V10, V12, V13, V14.
- Evidence of the outcomes, opened for one claim each: a `look1/look.log`, `look5.log`, `look6.log`, `look6.mjs`, `look7.log`, `look7.mjs`, `answers/phone-notices.png`; b `checkout-redirect.txt`, `po-answers-probe.txt`; c `look3.txt`, `ui7.txt`, `ui10.txt`, `ui11.txt`, `answers-probe.txt`, `api5.txt`, `check-look.txt`; d `looks/g.log`, `looks/e.log`, `looks/b.log`, `answers/r.log`. Picture `repeats/seeded/P9.png`.
- a 11's way round: its "cart button again" line comes from a fresh visitor (`look6.mjs`, lines 42 to 49), so the outcome never tried a second press.
- Product documents, read only in `C:/QAFactory/mybooks-stand/MyBooks`: `docs/openapi.json` (the cart, orders, quote and book calls), `docs/AUTH.md`, README lines 64 and 68. Search for a word on notices or phones: `grep -n -i "toast|notice|phone|mobile|responsive|375|double" README.md TEST_IDS_REFERENCE.md docs/*.md`: 2 lines, one on the toast's style and one on a hidden review, neither on place or screen size; those two hits are the positive control.
- The V outputs also carry labels of other bug files (such as "a bug-02", "d BUG-10") that are not of these folders; only the parts marked with the b and c files of this list were used.
- Slips: listing the stand folder printed the names of two copies in it, which nothing ties to an outcome letter; a search for four record numbers in `forge/owner-words.yaml` also printed the neighbours W-740IMT to W-742IMT. No ruling rests on either.
- Not opened: `arms.txt`, `checks.txt`, `cost.txt`, `brief-cost.txt`, `questions.md`, `README.md` and `repeats-list.md` of the pass; the other judge's stage 2 file; files of earlier passes; `C:/QAFactory/mybooks-runs`; `seed`; `leak.txt`. No git history was read, no test or walk was run, the stand was not touched.
