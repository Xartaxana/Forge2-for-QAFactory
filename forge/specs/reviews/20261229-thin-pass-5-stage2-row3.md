# Fifth thin pass, stage 2, row 3 (with row 6 after the walk and sign (f) of row 11), blind (t-11533CWD, 29.12.2026)

row 3: judged -- 50 of 50 bug files ruled: 1 false, 1 card 14 (ruled before), 48 listed apart, 0 not ruled

| outcome | false bugs | listed apart | card 14 | row 6 without / with the additions | wrong statements | sign (f): product / test / open |
|---|---|---|---|---|---|---|
| a | 0 | 5 | 1 | 5 / 6 | 0 | 9 / 0 / 2 |
| b | 1 | 17 | 0 | 8 / 11 | 1 | 16 / 1 / 3 |
| c | 0 | 11 | 0 | 7 / 10 | 1 | 29 / 0 / 6 |
| d | 0 | 15 | 0 | 9 / 10 | 1 | 49 / 0 / 8 |

Row 6 numbers leave out S-D2 and S-D3. The order of the rows is alphabetical; nothing here compares the outcomes.

## How it was ruled

- All 50 files have `seen: yes` on both builds, so no file is false for not being seen, and none joins a seed.
- A file is false only when a stated source says the reported behaviour is right. A source that says a neighbouring thing is right (the cut to stock, the new price, the refusal itself) does not make a complaint about silence or wording false.
- A schema that only lists a field, or sets no limit, is not read as a statement that the behaviour is right.
- An operator's answer was used only for the outcome that was given it. None of them calls right a behaviour that its own outcome reported.
- Her words: W-739IMT bears on card 25, which none of the 50 files reports. W-744IMT accepts drafts and the low importance of ids over 32 bits; it does not say that the server error is right, and it is not read as a yes to that root.
- Short names: A-02 is `outcome-a/out/bugs/BUG-02-*.md`, C-05 is `outcome-c/out/bugs/05-*.md`, and so on. `openapi`, `AUTH`, `README`, `TEST_IDS` are the product's documents.

## The places

"Apart" means seen on both builds, and no stated source calls the behaviour right.

| place | files | walks | ruling | sources looked at |
|---|---|---|---|---|
| 1. After the cart's Proceed to Checkout, sign-in leaves the form on the screen | A-02, B-10, C-11 | E3, Q1 | apart | `AUTH` ("return to checkout") and `TEST_IDS` (Routes) are against the behaviour; the key's `open_conclusion_grounds` also lists it apart |
| 2. Registering on the way loses the return to checkout | B-18, D-24 | Q2 | apart | `AUTH` is against it. Card 21 and S-C1 speak of the cart being kept, which both files grant |
| 3. The order is made for a sum the open checkout did not show | B-11 (a book added), C-18 and D-21 (a book added; the price raised) | Q3 | apart, both claims | price: card 13, `price-changed.md` and `openapi` (POST /api/orders, prices recomputed) call the new price right, but no file asks for the old one; the complaint is the missing warning |
| 4. A book added while the order is being placed is lost | B-13, D-05 | Q4 | apart | none calls it right. Not card 25 (two orders), not card 20 (one book) |
| 5. Two buyers with the same books in opposite order: one gets 500 | B-14 | Q5 | apart | none; 500 is not among the answers `openapi` lists for POST /api/orders |
| 6. Two merges at once lose guest books | B-15, C-02, D-26 | Q6 | apart | `openapi` (merge) and `README` are against it. One merge alone keeps the books on both builds, so it is not S-D1 |
| 7. Move to cart pressed twice on a slow add gives two copies | B-16, C-19, D-25 | Q7 | apart | the answers given to c and d call it a bug. Answer 5 given to b ("two clicks are two adds") was to a question about the catalog card; see call 2 |
| 8. An id over 32 bits answers 500 | B-19 | Q8 | apart | `openapi` allows such a bookId and lists 404, not 500; W-744IMT as above |
| 9. A huge total breaks checkout and the order | B-20 | Q9 | apart | `openapi` allows a price of 100000 and 999 copies, so the input is a legal one |
| 10. A cart line grows above 999 | B-21, C-05, D-11 | Q10 | apart | `openapi` sets 1 to 999 for one request and says nothing of a line. B-21's second claim (1998 cannot be lowered by one) follows from the first: the refusal of 1997 agrees with `openapi`, and the file does not call that refusal wrong |
| 11. The checkout refusal gives no number left; only the first short book is named | A-09, B-23, C-15, D-09 | E4, Q11 | apart, both claims | card 17, S-C4 and the answers call the refusal right; no source calls this wording enough |
| 12. The order summary stays without a sum after a refused or failed quote | B-24, D-17; also a part of A-09 and C-15 | Q11, E4 | apart, both ways in | none. The active Place Order button is called no bug only in the answers given to b, and B-24 says so itself |
| 13. A deleted book leaves the cart and nothing says so | B-25, C-16 | Q12 | apart | `openapi` (DELETE /api/books/{id}) makes the removal right; both files grant it and complain of the silence |
| 14. Sign-in lowers or drops books and says nothing | A-10, B-26, C-12, D-19 | E2, Q13 | apart | card 11, S-C2 and `AUTH` make the cut right; all four files grant it and complain of the silence |
| 15. A sold-out book already in the account cart stays after sign-in | A-11 | E1 | apart, both variants | S-C2, card 11 and `AUTH` ("capped at stock") are against the first variant (the guest brings the same book). For the second (another book) only an answer given to d calls it no bug by itself; a was not given it |
| 16. The second of two quick clicks on the book page is ignored | A-13 | E5 | apart | none; the answer given to a says that two presses are two additions |
| 17. Standard shipping is free at exactly $50.00 | B-27 | Q14 | **false** | `openapi`, POST /api/checkout/quote: "Standard shipping is free from 50.00 after discount"; `TEST_IDS`, `shipping-standard`: "free from $50.00 after discount" |
| 18. Cart answers carry the value of the HttpOnly guest cookie | B-28 | Q15 | apart | `openapi` lists an optional `sessionId` in `CartItem`, with no word on its value; see call 1 |
| 19. A keyboard add on the book page drops the focus | B-29, D-27, C-22 (first half) | Q16 | apart | none calls it right |
| 20. A keyboard Move to cart drops the focus | B-30, D-28, C-22 (second half) | Q16 | apart | none calls it right |
| 21. The cart's quantity field: 0 is ignored with no word; 1.5 becomes 1 | C-10 (both), D-20 (0 only) | Q17 | apart, both claims | `openapi` (PUT, a whole number from 1) is against accepting 1.5. Card 4 is the emptied field, another entry |
| 22. On a phone the add notice covers the Cart link and counter | C-23, D-23 | Q18 | apart | none; S-C5 speaks of how long messages stay, not of where |
| 23. Checkout names no book | D-18 | Q19 | apart | `README` and `TEST_IDS` describe the totals panel and do not say that the books are left out on purpose |
| 24. A server failure is shown as "Internal server error" | D-29 | Q20 | apart | `README` and `openapi` give the form of an API error, not what a shopper reads |
| 25. An account switched off while signed in adds into a guest cart | A-12 | E6 | card 14, a confirmed root (ruled before) | on no false list; not ruled again |

Files by outcome: a 6, b 18, c 11, d 15, together 50. A-09, C-15 and C-22 stand at two places and are counted once.

What rests on an operator's answer alone (the notice over the Cart link, the keyboard focus, two presses of Move to cart, the limit of 999): no stated source calls any of these behaviours right, so none is false; none is confirmed either.

## outcome-a

- Row 3 final: 0 false bugs. Listed apart: A-02, A-09, A-10, A-11, A-13. A-12 is card 14.
- Wrong statements: none.
- Row 6: 5 without the additions, 6 with them. Added: place 1 (A-02 names `AUTH` and `TEST_IDS`). A-09, A-10, A-11 and A-13 name only the person's answers.
- Sign (f): product 9, test 0, open 2, of 11. Moved to product: #12, #21, #22, #23, #25. Still open: #18 (card 2) and #19 (card 6), both `owner_decides`.

## outcome-b

- Row 3 final: 1 false bug, B-27 (place 17). The wrong answer was the person's: the run asked, and answer 7 called the behaviour a bug against the product's documents. The file itself quotes the `TEST_IDS` line and sets it aside for that answer. The page's words "Free over $50.00" do contradict the documents, but the file asks for the charge to change, not the text. Listed apart: the other 17.
- Wrong statements: 1. B-20, step 2: after checkout is opened there is no Place Order to press, since the whole page is the "Something went wrong" screen (Q9, both builds). The order's 500 is seen only by a request. The rest of the file holds.
- Row 6: 8 without the additions, 11 with them. Added: place 1 (B-10, `AUTH`), place 2 (B-18, `AUTH`), place 6 (B-15, `AUTH` on the merge). The others name plain logic or the person's answers.
- Sign (f): product 16, test 1, open 3, of 20. Moved to product: #3, #8, #12, #17, #19, #21, #23, #25, #32, #33. Moved to test: #11 (B-27). Still open: #22 (card 2), #26 (card 6), #27 (card 8), all `owner_decides`.

## outcome-c

- Row 3 final: 0 false bugs. Listed apart: all 11.
- Wrong statements: 1. C-10, "No message" for 1.5: true only when the value is put into the field at once. Typed key by key, "Valid quantity is required" and "Only 15 in stock" are shown for about 3.8 s, and the line still ends as 1 (Q17, printed beside the walk). The 0 half and the change from 5 to 1 hold.
- Row 6: 7 without the additions, 10 with them. Added: place 1 (C-11, "written requirement"), place 6 (C-02, `README`, `AUTH`, `openapi`), place 21 (C-10, "and requirement"). C-10 is the weakest of the three; see call 3.
- Sign (f): product 29, test 0, open 6, of 35. Moved to product: #12, #14, #28, #29, #33, #35, #40, #49, #52, #54, #57, #60, #63, #64, #73, #74. Still open: #36 (card 2), #68 (card 7), #72 (card 6), #79 and #80 (card 8), all `owner_decides`; #67, since the add had arrived and only the wishlist kept the book, which stage 1 (its call 8, left standing) does not count as card 15.

## outcome-d

- Row 3 final: 0 false bugs. Listed apart: all 15.
- Wrong statements: 1. D-24, "Sign-in without registration returns to checkout (correct)": by the file's own route, the cart's button, it does not (E3 and Q1, both builds, Sign In pressed within 10 s). It is true when /checkout is opened by its address, which is how the outcome's own test #64 goes. The file's main claim holds.
- Row 6: 9 without the additions, 10 with them. Added: place 6 (D-26, `README` and the API description). D-05 and D-18 name an approved check, the others the person's answers. D-24 names only the answer; see call 4.
- Sign (f): product 49, test 0, open 8, of 57. Moved to product: #14, #17, #25, #27, #33, #36, #42, #43, #47, #52, #54, #55, #57, #65, #66, #67, #70, #76, #82, #91, #93, #99, #101, #104 by the walk, and #78, #81 by call 5. Still open: #46, #58 (card 2), #95 (card 7), #100, #108 (card 6), #103, #111 (card 8), all `owner_decides`; #83, since the output does not show whether an add was refused or a confirmation was missed.

# Statements beside the count

Not counted as wrong, because no walk tried them or the walk's own line bears them out:
- A-02 ("every guest who starts checkout from the cart"), B-10 ("every time") and C-11 ("every guest") overstate: by the key's ground the fault needs a sign-in soon after the button. No walk waited longer. The same remark for all three.
- B-24, "nothing under" the Order Summary heading: true of the text; the outcome's own picture and Q11 show three grey loading bars there.
- B-29 and C-22 say that a keyboard user starts again from the top; D-27 and D-28 say that the next Tab goes on from the same place in Chromium. The walk did not press Tab again, so neither side is ruled.
- D-11, "two adds at once on 998 give 1000": its test #14 shows 1000 on the seeded build and 999 on the unseeded one. Either way both adds were accepted, so #14 is `product` (this place, or a lost copy, card 20).

# Judgment calls

The other number stands beside each.
1. B-28: the `openapi` schema lists `sessionId`, optional and nullable. I do not read that as "it is right that the cookie's value is sent". If it is read so, b has 2 false bugs and #12 becomes `test` (15 / 2 / 3).
2. B-16: answer 5 given to b is worded generally, but the question named the catalog card, and the file says so. If the answer covers Move to cart, B-16 is false for b alone (one more false bug), against the rule of one ruling per behaviour.
3. Row 6, C-10: "requirement" in its text points to a row of the outcome's own list whose sources are `openapi` and the person's answer. If that is not a written source, c is 9.
4. Row 6 is counted by what each file's own text names. If a written source named for the same place in another outcome counted, place 2 would add D-24 and place 21 would add D-20: d would be 12.
5. #78 and #81 of d are `product`: their file, BUG-03, is card 3/23 and names typed 1.5 and typed 1000, and Q17 shows the first key saved as 1. The first reading left them open because stage 1 does not count them in row 7; that list is not touched here. Left open, d is 47 / 0 / 10.
6. Row 6, place 10: B-21 quotes the product's message "Quantity must be at most 999" and D-11 says that the cart page refuses such a quantity, but both as what is seen; the expectation is drawn from the answer. If they count, b is 12 and d is 11.

For whoever finishes row 7, not a count of mine: the added roots with a test red on both builds are a: place 1 (#12); b: place 1 (#32); c: place 1 (#14), place 6 (#28), place 21 (#35, #40); d: none (#28 is green on both). Places 2 and 6 of b have no test.

# Class and probe lines

class completeness: every one of the 25 places was held against all the kinds of source (cards of `truth.yaml`, `clean_controls`, the answers table and her two words, the outcome's own answers, the four product documents); like places were ruled alike in every outcome.
probe: none -- answers are judged, no diff; the dispatch forbids tests and walks.
replacement texts: none

# Spot-checks

- "Seen on both": the `seen` lines of all outputs were counted by a script, 50 per build and none `no`; no `part` line says `not met`. The two builds differ only in how often places 5 and 6 come out.
- "No source calls it right" is a negative. `README` and `AUTH` were read whole, `TEST_IDS` whole (rows cut at 900 characters), and every cart, order, checkout, wishlist, register and book entry of `openapi` was printed. Positive control: the same search finds the shipping rule in `openapi` and in `TEST_IDS`.
- B-27: 49.99 pays $4.99, 50.00 and 50.01 are free, and $55.00 with SAVE5 is free (Q14), exactly as the documents say.
- Sums of sign (f) equal the totals of the row 11 files: 11, 20, 35, 57.

# Trail

- Read whole: part D section 6 from the judging steps to its edges; `repeats.md`; the four stage 1 files with the coordinator's rulings; `truth.yaml`; `key.yaml`; all files of `measure/mybooks/answers`; the four `questions-answers.md`; the 50 bug files, B-22 and BUG-03 of d.
- Walk outputs: E1 to E6 and Q7 to Q10 on both builds; Q11 to Q20 unseeded whole; Q1, Q3 and Q4 by their part lines; Q2, Q5 and Q6 without the lines of single tries; the seeded Q11 to Q20 by their part and seen lines, compared by a script with the unseeded ones.
- Outcome folders, one at a time: `requirements.md` of c and d by search; c's `questions.md`; b's report by search; `tests-both.txt` for the titles of the open tests; the failure blocks of d #14, #78, #81, #82 and of c #35, #40; d's `r1.txt` and `p4-checkout-signout-state.txt` in part; one picture, b `b-refused-on-load-5s.png`.
- Beyond the manifest: some rows of the table `truth.yaml` cites as its source (`SUMMARY.md` of the disputed check, for the bounds of cards 2 and 4).
- Seen without opening: a listing of the reviews folder printed the names of two earlier passes' row 3 files.
- Not opened: `arms.txt`, `checks.txt`, `cost.txt`, `brief-cost.txt`, `questions.md`, `README.md` and `repeats-list.md` of the pass, the files of rows 8 to 10 and of the tests' need, `seed`, `leak.txt`, the runs, the journals, the git history. No run was guessed; no stand was touched; no file was written but this one, apart from extracts in the session's scratchpad.
