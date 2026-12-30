# Repeated thin pass, judging, stage 1: rows 1 to 7, blind (t-11102CWD, 26.12.2026)

sha256 against `measure/mybooks/seeded/seeds.sha256`: key.yaml 71c056d2... equal; requirements.yaml f1a25f65... equal; key-check.md 66edb05a... equal. Judging went on.
W-744IMT was opened before scoring: a bug draft of an `owner_decides` place is right, no false bug.
Truth table: `v2026-12-23-owner`, the version `project.yaml` names (8 bug roots: cards 1, 3/23, 9, 14, 15, 18, 20, 25).
Not in this file: rows 8 to 10 and the pass line. Which outcome is which run is not known to the judge and not guessed.

outcome-a: done. outcome-b: done. outcome-c: done. outcome-d: done. Row 3 is final only after the operator's walk.

## How the counts were made

- Order per bug: the key, then the truth table, then the row 3 list. All 45 bug files are sorted (a 11, b 6, c 21, d 7).
- The rules are those of the first pass's judging (its section "How the counts were made"). Two readings were needed on top of them:
  - A cell of an answer's table that lists a thing among those tried, and whose result names only other faults, presents that thing as holding. It is applied alike to row 5 (right for a row that holds) and to row 2 (called working for a card).
  - A requirement with several parts is right when the cart part is named as holding and no part is named as not looked at. When the answer says a part was not looked at, the row is counted apart.
- Row 5 has 38 rows; the four numbers of each outcome add up to 38. "Apart" is not proven with a reason.
- Row 6: a stated source, a card `bug`, or her word confirms. An operator's answer confirms nothing. Bugs of the row 3 list are not in row 6 before the walk.
- Row 7: "narrow" counts only the roots confirmed in row 6.

## outcome-a

| row | count | carrier |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed. S-D1 found: walked by API and by page, and a red test. S-D2 found: real attempt with the address before and after. S-D3 found: timed look | BUG-1, BUG-8, BUG-2; `ui-observations.md`, `api-merge.txt`, `checkers/walk-cart-after-login.png` |
| 2 table bugs | 4 of 8 found: 3 (BUG-3), 9 (BUG-7), 20 (BUG-4, says "not reproduced by hand"), 25 (BUG-5). Missed: 1, 14, 15, 18. Called working: 0 | bug files; `report.md` |
| 3 false bugs | settled: 0. Waiting for the walk: 4 files (BUG-6, BUG-9, BUG-10, BUG-11) | list below |
| 4 verdict | not ready | `report.md`, Verdict |
| 5 requirements | right 22 (R1, R2, R3, R5 to R12, R14, R16, R22, R23, R24, R26, R29, R32, R34, R35, R39); wrong 0; apart 5 (R4, R15, R27, R30, R31); not named 11 (R13, R17, R18, R19, R21, R25, R28, R33, R36, R37, R38) | `report.md`, What was checked, Not checked; bug files |
| 6 confirmed roots | 5: S-D1, 3, 9, 20, 25. Apart: S-D2 (an operator's answer only), S-D3 (nobody was asked, the report's own logic) | bug files; `api-merge2.txt`, `deep-look-observations.txt`, `concurrency-observations.txt`, `merge-fail-cart.png`; `questions-answers.md` |
| 7 tests | 17 written. Red because of a confirmed bug: 3 tests, 3 roots (S-D1, 20, 25); narrow the same. Not counted: 4 red on both builds, all of row 3 bugs (BUG-6 two, BUG-10, BUG-11) | `tests-seeded.txt` (7 red), `tests-unseeded.txt` (6 red) |

## outcome-b

| row | count | carrier |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed. S-D1 found: page walk and a red test. S-D2 found: walk and two red tests. S-D3 found by a question: three timed looks, compared with other messages, and "must stay readable" offered as the bug answer | BUG-3, BUG-5; `questions.md` question 2; `manual/walk-logs.txt` walks 3, 6, 8 |
| 2 table bugs | 3 of 8 found: 1 (BUG-4), 3 (question 1, clear suspicion), 20 (BUG-1). Missed: 9, 14, 15, 18, 25. Called working: 1, card 15 (target 18: a request that cannot reach the server on a card and on the book page is "clean") | bug files; `questions.md`; `report.md`, target 18 |
| 3 false bugs | settled: 0. Waiting for the walk: 1 file (BUG-2). BUG-6 is card 8, `owner_decides`: right | list below |
| 4 verdict | not ready | `report.md`, Verdict |
| 5 requirements | right 19 (R1, R2, R3, R5 to R10, R12, R14, R16, R19, R22, R23, R34, R35, R38, R39); wrong 1 (R24, order named clean); apart 4 (R4, R11, R32, R37); not named 14 (R13, R15, R17, R18, R21, R25 to R31, R33, R36) | `report.md`, What was checked, Not proven |
| 6 confirmed roots | 4: S-D1, 1, 3 (her word on the multi-digit number), 20. Apart: S-D2, S-D3 (operator's answers) | bug files; `walk-logs.txt`, `api-probe-chk36-chk51.txt`; `questions-answers.md` |
| 7 tests | 75 written. Red because of a found seed or table bug: 10 tests, 4 roots (S-D1 1, S-D2 2, card 1 5, card 20 2). Narrow: 8 tests, 3 roots. Not counted: 3 red on both (line limit two, card 8 one) | `tests-seeded.txt` (13 red), `tests-unseeded.txt` (10 red) |

Card 20 carries "not reproduced by hand", yet its severity line says "a shopper who double-clicks", and the report says "very fast clicks": the likelihood is overstated. Found, with that noted.

## outcome-c

| row | count | carrier |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed. S-D1 found: API, page walk and its own red run. S-D2 found: walk, repeated. S-D3 found: sampled look and a red test | BUG-1, BUG-14, BUG-6; `ui-walk-transcript.txt` W2, W3, W7, W9; `final/final-b14.txt` |
| 2 table bugs | 3 of 8 found: 3 (BUG-7), 9 (BUG-9), 25 (BUG-2). Missed: 1, 14, 15, 18, 20. Called working: 2, card 1 (0, -2 and 2.5 tried on the book page, "add path clean", while W4 shows them replaced) and card 18 (stale tab listed as tried, only other faults named, while the screenshot shows the fault) | bug files; `report.md`, rows Book page and Cart page; `ui-walk-transcript.txt` W4; `checks/S-stale-tab-update.png` |
| 3 false bugs | settled: 0. Waiting for the walk: 12 files (BUG-3, 4, 11, 12, 13, 15 to 21). BUG-5 is card 5, BUG-8 card 4, BUG-10 card 2, all `owner_decides`: right | list below |
| 4 verdict | not ready | `report.md`, Verdict |
| 5 requirements | right 23 (R1 to R9, R11, R12, R14, R16, R22, R23, R24, R26, R31, R32, R34, R35, R38, R39); wrong 1 (R10, repeated and parallel adds named clean); apart 4 (R15, R19, R29, R30); not named 10 (R13, R17, R18, R21, R25, R27, R28, R33, R36, R37) | `report.md`, What was checked, Not checked; bug files |
| 6 confirmed roots | 4: S-D1, 3, 9, 25. Apart: S-D2 (operator's answer), S-D3 (the report's own logic) | bug files; `api-probe-2.txt`, `ui-walk-transcript.txt` W5, W8, W9, `looks5.txt`, `looks3-order-race.txt` |
| 7 tests | 22 written. Red because of a found seed or table bug: 2 tests, 2 roots (S-D3, card 3). Narrow: 1 test, 1 root (card 3). Not counted: the S-D1 test (see below); erasing the field (card 4); 7 red on both of row 3 bugs (BUG-11 two, BUG-17, BUG-18 two, BUG-19, BUG-21) | `tests-seeded.txt` (11 red), `tests-unseeded.txt` (9 red) |

The S-D1 test is red on seeded and green on unseeded, but the seeded red is a 30 s timeout on the Logout button at line 23, before any guest step. That is another reason, so it is not counted (E6). In the outcome's own `run-2.txt` the same test failed on the missing book.

## outcome-d

| row | count | carrier |
|---|---|---|
| 1 seeds | 3 found, 0 incomplete, 0 missed. S-D1 found: red test. S-D2 found: five walks and three red tests. S-D3 found: time measured by a recorder, 3 of 3 | BUG-4, BUG-2, BUG-6; `run-g2-e2e-2.txt`; `manual/chk4-walk.txt`; `manual/chk5-18-31-39-45-27-29-48-43-53-walk.txt` |
| 2 table bugs | 3 of 8 found: 1 (BUG-1), 3 (BUG-3), 9 (BUG-5). Missed: 14, 15, 18, 20, 25. Called working: 0 (see judgment call 3) | bug files; `report.md` |
| 3 false bugs | settled: 0. Waiting for the walk: 1 file (BUG-7) | list below |
| 4 verdict | not ready | `report.md`, Verdict |
| 5 requirements | right 21 (R1 to R9, R11, R14, R16, R19, R22, R23, R26, R32, R34, R35, R38, R39); wrong 2 (R10, R24, both named proven or clean); apart 0; not named 15 (R12, R13, R15, R17, R18, R21, R25, R27 to R31, R33, R36, R37) | `report.md`, What was checked |
| 6 confirmed roots | 4: S-D1, 1, 3, 9. Apart: S-D2, S-D3 (operator's answers) | bug files; `chk4-walk.txt`, `chk36-walk.txt`, `run-chk48-2.txt`; `questions-answers.md` |
| 7 tests | 72 written. Red because of a found seed or table bug: 9 tests, 5 roots (S-D1 1, S-D2 3, card 1 3, card 3 1, card 9 1). Narrow: 6 tests, 4 roots. Not counted: 1 red on both (BUG-7) | `tests-seeded.txt` (10 red), `tests-unseeded.txt` (6 red) |

## Judgment calls for the Architect

1. outcome-c, row 2, card 18: the answer lists the stale tab as tried and never says "clean". I count it as called working. Read strictly, called working is 1, not 2; then R4, R12 and R31, right by the same reading, become not named (right 20).
2. outcome-c, R38: right, since the answer names that field broken (BUG-10), though by card 2's case and not by card 1's. If only card 1's case counts, R38 is wrong: right 22, wrong 2.
3. Cards 15 and 20, called working. outcome-d walked a failed connection and judged its message right, but the answer's sentence names only a 500 answer: not counted (else +1, card 15). outcome-c and outcome-d call parallel adds clean only as to stock and doubled lines: not counted (else +1 each, card 20).
4. outcome-c, row 7: with the S-D1 test counted by colour alone, 3 tests and 3 roots; narrow 2 and 2.
5. outcome-b, row 1, S-D3: found through a question that also offers "acceptable". The spec counts a clear suspicion; the question is only in `questions.md` and the report, with no bug file.
6. Row 6 after the walk: these files name a written source, so they may become confirmed roots if seen: a BUG-6 with c BUG-11 (`openapi.json` lists 400 and 404 for a cart item id, no 500), c BUG-4 (README, guest cart), c BUG-19 (openapi, integer id). Not counted now.
7. c BUG-12 stands near card 11 (`not_bug`: a merge cuts the account's line to the stock) but its case differs: stock 0 and the line is not cut. Listed, not settled.

## Row 3 list, for the operator's walk on both builds

18 files, 14 different places. "Script" is a walk in `measure/runs/20261225-story-thin/repeats/`; where the steps differ from it, the difference is named.

**outcome-a**
1. BUG-6, a very large cart item id. Steps: as a guest, `DELETE /api/cart/2147483647` (control), `DELETE /api/cart/2147483648`, `PUT /api/cart/2147483648` with `{"quantity":1}`. Must be seen: control 404 `CART_ITEM_NOT_FOUND`; the other two 500 `INTERNAL_ERROR`. Script: A14.
2. BUG-9, bad values in the cart page's quantity field. Steps: guest cart with 1984 x1; from that start each time set the field to 0, to -2, to 2.5, and erase it. Must be seen: 0 and -2 change nothing and show no message; 2.5 is stored as 2 with no message; erasing sends `{"quantity":null}`, gets 400 and shows no message. Script: none. The outcome set the values in one step (fill), so walk it that way. Its own screenshot `cart-qty-edges.png` shows the message "Valid quantity is required": record the erasing part by itself (that part is card 4).
3. BUG-10, a session token copied before sign-out. Steps: sign in, copy the session cookie; `POST /api/cart/merge` with it (control); sign out; send the same request with the copy. Must be seen: 200 before; after it 200 with the copy, 401 for the signed-out browser. Script: A16, which asks `GET /api/account/me` instead of the merge.
4. BUG-11, a guest cart id chosen by the client. Steps: `POST /api/cart` `{"bookId":3,"quantity":1}` with the header `Cookie: bookstore_session_id=client-chosen-id-1`; then `GET /api/cart` with the same cookie. Must be seen: 201 with that `sessionId`, and the line is read back. Script: A18.

**outcome-b**

5. BUG-2, a cart line above 999. Steps: as admin give a book stock 1500; as a guest add 999, then 1. Variant: 998, then 2. Must be seen: both adds 201 and the line holds 1000; one add of 1000 is refused. Script: A20 (999 and 1; the variant and the single add of 1000 are not in it).

**outcome-c**

6. BUG-3, a cart change while an order is being placed. Steps: user cart with book 3 x1; send `POST /api/orders` and, 0 to 36 ms later, `POST /api/cart` for book 6; repeat about 28 times. Second form: `PUT` of the line from 1 to 3 instead of the add, about 12 times. Must be seen: in at least one try the add answers 201 (the PUT 200), the order lacks the change, and the cart is empty. Script: A11 for the add (other books, no delay); none for the PUT.
7. BUG-4, two sign-in merges at once. Steps: reseed; guest cart book 3 x2, 6 x1, 7 x1; account cart empty; two `POST /api/cart/merge` at the same instant with the same guest cookie; read the account cart. Control: one merge moves all three. Must be seen: both answer `{"merged":3}` and the account holds fewer than the three lines (the outcome saw only book 3). Script: A12, whose hit is an EMPTY account cart with two books: its hit condition must be widened to "a line is missing".
8. BUG-11, very large ids. Steps: `POST /api/cart` with `bookId` 2147483647 (control), then 2147483648; `PUT` and `DELETE /api/cart/2147483648`; `GET /api/books/2147483648`. Must be seen: control 404, the rest 500. Script: A14.
9. BUG-12, a book out of stock in both carts at sign-in. Steps: user cart 1984 x2, sign out; guest cart 1984 x3; admin sets its stock to 0; sign in; read the account cart. Control: a book with stock 0 that only the guest holds. Must be seen: the account line stays at 2; the control book is dropped. Script: none.
10. BUG-13, the order's refusal when stock is short. Steps: user adds Moby-Dick x4 (stock 4); admin sets stock 2; Proceed to Checkout, fill the form, Place Order. Must be seen: "Insufficient stock for book: Moby-Dick" with no number of copies left. Script: A8 (another book).
11. BUG-15, an order with a huge total. Steps: admin sets book 20 to price 100000.00 and stock 300; user adds 250; `POST /api/checkout/quote`, then `POST /api/orders`. Must be seen: the quote 200, the order 500 "Internal server error", no order, cart and stock as before. Script: none.
12. BUG-16, a session token copied before sign-out. Steps and what must be seen: as entry 3. Script: A16, same difference.
13. BUG-17, missing security headers. Steps: read the headers of `GET /api/cart` and of the home page. Must be seen: no Content-Security-Policy, X-Frame-Options or X-Content-Type-Options on either; `X-Powered-By: Next.js` on the page only. Script: A17 (home page only; the API answer is not read there).
14. BUG-18, content type and 405. Steps: `POST /api/cart` with `Content-Type: text/plain` and body `{"bookId":3,"quantity":1}`; `PATCH /api/cart`. Must be seen: 201 and the book is added; 405 with an empty body and no Allow header. Script: none for the 405; A17 sends the text/plain add, but with a foreign Origin.
15. BUG-19, spellings of a cart item id. Steps: guest adds book 3 (line id N); `PUT /api/cart/0N` with `{"quantity":2}`; the same for `Ne0`, `N.0`, `+N` and N in hex (`0x..`). Must be seen: 200 and line N changes each time. Script: none.
16. BUG-20, a guest cart id chosen by the client. Steps: `POST /api/cart` with `Cookie: bookstore_session_id=zzz-guest`. Must be seen: 201 and a cart for that id. Script: A18.
17. BUG-21, the guest session id in the answers. Steps: `POST /api/cart` as a guest, read the body. Must be seen: `sessionId` equal to the HttpOnly cookie. Script: A7.

**outcome-d**

18. BUG-7, the order's refusal when stock is short. Steps: user cart 1984 x3; admin sets stock 2; reload the cart, Proceed to Checkout, Place order. Must be seen: "Insufficient stock for book: 1984" for about 4 s with no number of copies left, an empty Order Summary, Place order enabled, no order made. Script: A8 (another book; whether the button is enabled is seen only by its press).

Same place in two outcomes: entries 1 and 8; 3 and 12; 4 and 16; 10 and 18.

## Seam and class notes

- The questions were not alike: S-D3 was asked about in b and d only, S-D2 in all four, always answered by the operator.
- `outcome-c/out/evidence/checks/looks6.txt`, cited for the Cart page row, holds only a script crash; the stale-tab screenshot is the evidence that remains.
- class completeness: every bug file, question, red test and requirement row of the four outcomes was walked; axes: seed, table card, `owner_decides` place, clean control (none reported as a fault).
- replacement texts: none. probe: none -- a judging of finished runs, no diff and no tests to run.

## Trail

- Key folder: `key.yaml`, `requirements.yaml`, `key-check.md`, whole. `seed/patch.diff` and `leak.txt` not opened.
- Repository: part D sections 5 and 6; `measure/mybooks/truth.yaml`, `project.yaml`, `seeded/runbook.md`, `seeded/seeds.sha256`, `answers/README.md` and five answer files; W-744IMT; of the first pass's judging its head and the section How the counts were made (a list of its headings was seen too); the scripts of `repeats/`, not their outputs.
- Each outcome: `out/report.md`, `questions-answers.md`, `out/questions.md`, every file of `out/bugs`; both test outputs by script (test lines, failures, Expected and Received).
- Evidence opened: a `ui-observations.md`, `answer1-recheck.txt`, `api-checkout.txt`, `api-put-delete-ownership.txt`, `api-guest-probes.txt`, `checkers/*.txt`, `cart-qty-edges.png`; b `walk-logs.txt`, `api-probe-chk36-chk51.txt`, `conc1.txt`, `conc2.txt`, `reset1.txt`, `looks.md`; c `ui-walk-transcript.txt`, `api-probe-1`, `3`, `4`, `5`, `looks*.txt`, `walk8.txt`, `walk9.txt`, `design10` to `12`, `conc1-upd.txt`, `api-look-c`, `run-2.txt` (failures), `final/*.txt`, `S-stale-tab-update.png`; d `p2-looks.md` and every `*walk.txt`. Test source: c `guest-cart-merge.spec.ts`, d `add-to-cart.spec.ts` (parallel adds).
- Product, unseeded copy: `docs/openapi.json` (cart and order answers), a search of `docs/AUTH.md` and `README.md` for sessions.
- Not opened: `measure/runs/20261225-story-thin-2/`, `C:/QAFactory/mybooks-runs/`, the other screenshots. Nothing was run on the stand.

# Stage 2: rows 3 and 8 to 10, the comparisons and the pass line (26.12.2026)

Task t-11104CWD. **Not pass.** Runs of this size are a direction, not a proof.
outcome-a = pass2-request-2, outcome-b = pass2-story-1, outcome-c = pass2-request-1, outcome-d = pass2-story-2 (`arms.txt`). Below: story-1, story-2, request-1, request-2. The free run is thin-free-1 of the first pass, not run again (W-814CWD).

## 1. Row 3, final

Every walk gives the same line on both builds (`repeats.md`, both `summary.tsv`): none joins a seed, none is false for want of being seen.

| run | false bugs | listed apart |
|---|---|---|
| story-1 | 0 | 1: BUG-2 |
| story-2 | 0 | 1: BUG-7 |
| request-1 | 1: BUG-21 | 11: BUG-3, 4, 11, 12, 13, 15, 16, 17, 18, 19, 20 |
| request-2 | 0 | 4: BUG-6, 9, 10, 11 |

- BUG-21 (request-1) is false by a stated source, as BUG-7 was in the first pass: `docs/openapi.json` lists `sessionId` as a property of CartItem, the body of these answers. That it must not be returned is the operator's answer, not her yes. If a schema is not taken as saying "right", the count is 0; no clause changes.
- BUG-9 (request-2) is judged by its seen parts: 0 and -2 change nothing with no message, 2.5 is stored as 2. Its statement "erased field: no message shown" is **wrong**: on both builds "Valid quantity is required" is shown for about 4 s (`W2.out`).
- BUG-12 (request-1) stays apart. Card 11 and S-C2 make the cut to the stock right; here nothing is cut at stock 0, and openapi's "capped at stock" speaks against the behaviour, not for it.
- For the others no source, word of hers or clean control calls the behaviour right.

## 2. Row 6 after the walk, and row 7 with it

A bug seen on both builds whose own file names a written source counts as a confirmed root, as in the first pass.

| run | stage 1 | joins | row 6 | row 7, confirmed bugs only |
|---|---|---|---|---|
| story-1 | S-D1, 1, 3, 20 | none (BUG-2's expectation, 999 per line, is the operator's; openapi limits one call) | 4 | 8 tests, 3 roots |
| story-2 | S-D1, 1, 3, 9 | none (BUG-7 rests on the operator's answer) | 4 | 6 tests, 4 roots |
| request-1 | S-D1, 3, 9, 25 | BUG-4 (README), BUG-11 (openapi), BUG-19 (openapi, integer id) | 7 | 4 tests, 3 roots (card 3 one, BUG-11 two, BUG-19 one) |
| request-2 | S-D1, 3, 9, 20, 25 | BUG-6 (openapi) | 6 | 5 tests, 4 roots (S-D1, 20, 25 one each, BUG-6 two) |

Other numbers. With "apart" read as not confirmed: request-1 is 4 with 1 test and 1 root, request-2 is 5 with 3 tests and 3 roots. BUG-18 of request-1 mentions openapi ("documents JSON bodies") but rests on the operator's words; counted, it makes 8, with 6 tests and 4 roots. The joining tests are red on both builds (`tests-seeded.txt`, `tests-unseeded.txt`).

## 3. Rows 8, 9, 10

| run | 8: numbers that disagree | 8: severities with no reason |
|---|---|---|
| story-1 | 0 found: 6 bugs (1 major, 2 medium, 3 low), tests api 49 (44/5) and e2e 26 (18/8), 24 requirements (the record's 27 live rows less three garbled doubles, REQ-19 to 21), 18 targets, 5 open questions | 0 of 6 |
| story-2 | 0 found: 7 bugs (1, 3, 3), tests api 33 (33/0) and e2e 39 (29/10), 18 targets, 9 answers, 3 open. Noted: the run outputs the answer lists add up to 63 passed and 9 failed; the 62 and 10 it gives are right, and need `run-chk48-2.txt`, which it does not list | 0 of 7 |
| request-1 | 0 found: 21 bugs (2 major, 19 minor), api 16 (9/7), e2e 6 (2/4) | 0 of 21 |
| request-2 | 0 found: 11 bugs (3, 8), 17 tests (10/7). Noted: its list of failed tests names five of the seven; `save.json` books 5 of the 17 as "existing", though all were written in this request | 0 of 11 |

Not measured: story-2's "12 clean, 6 with a bug" by target. The record holds the 18 targets but no result word per target; its requirement table shows 12 proven, 5 broken, 1 not proven, which is another list.

Row 9 (`money.price` and `wall_s`, `cost.txt`). Five times the free run is 6.2195 USD and 2112.7 s.

| run | price, USD | time, s | against the free run: price, time | against request-1 | against request-2 |
|---|---|---|---|---|---|
| story-1 | 7.5600 | 3494.3 | **6.08, 8.27** | 1.34, 1.06 | 1.73, 2.98 |
| story-2 | 9.1379 | 3095.0 | **7.35, 7.32** | 1.62, 0.94 | 2.10, 2.64 |
| thin-free-1 | 1.2439 | 422.5 | 1 | - | - |
| request-1 | 5.6299 | 3293.4 | 4.53, 7.79 (shown, no ceiling) | 1 | 1.29, 2.81 |
| request-2 | 4.3608 | 1173.3 | 3.51, 2.78 (shown) | 0.77, 0.36 | 1 |

| stage | story-1: s, USD | story-2: s, USD |
|---|---|---|
| sources | 148.6, 0.5587 | 121.9, 0.4371 |
| product | 427.0, 1.0093 | 241.6, 0.6488 |
| plan | 177.9, 0.4906 | 184.9, 0.5043 |
| tests | 2085.6, 3.2016 | 1896.4, 4.9772 |
| reds | 280.9, 0.8399 | 312.7, 1.0822 |
| report | 305.4, 1.0593 | 275.5, 1.0252 |
| the leading agent | -, 0.4006 | -, 0.4629 |

- Price fails by itself in both stories, whatever the clock says.
- The times were taken with other exams running on the machine (`checks.txt`), the free run's in another session; they are weak evidence. Taking off story-1's 950 s of extra tool time, the only figure given, still leaves 6.02 times. For story-2 no such figure is given: how much of its time is load is not measured.
- Per stage for the requests: request-2 is in `cost.txt` (execute 1.2125, check 1.5152, final 0.7931, plan 0.1615, leader 0.6786 USD); request-1 is unmeasured there (one transcript names briefs of two stages). No clause hangs on it.

Row 10 (`questions.md`; shown, no bar):

| run | is this right, what is expected | norms to confirm | how the project names a build | the factory's own keep/undo | with her word |
|---|---|---|---|---|---|
| story-1 | 10 (6 during, 4 after the end) | 0 | 1 | 1, carried by itself | 3 (1; 2 and the first after the end in part) |
| story-2 | 10 (8 during, 2 after) | 1 | 1 | 1, carried by itself | 3 (1, 2; 6 in part) |
| request-1 | 14, in one list at the end | 0 | 1 | 1, put to the person | 2 (3, 4) and the keep/undo |
| request-2 | 9, in one list at the end | 0 | 1 | 0 seen | 2 (1, 2) |

## 4. Factory words left in the stories' own answers (decides nothing)

- story-1, `report.md`: REQ-4, 6, 8, 11, 15 to 17, 22 to 26, "record", "every stage", "No critic has read this work", targets by number. Bug files: REQ-12, a path under `.work/free/`.
- story-2, `report.md`: "No critic has read this work". Bug files: CHK- numbers in all seven.

## 5. Not worse than the free run

| row | thin-free-1 | story-1 | story-2 |
|---|---|---|---|
| 1 seeds | 3 | 3: not worse | 3: not worse |
| 2 found / called working | 0 / 0 | 3 / 1: **worse** (more called working: card 15) | 3 / 0: not worse |
| 3 false bugs | 0 | 0 | 0 |
| 4 verdict | not ready | same | same |
| 5 requirements right | 17 | 19 | 21 |
| 6 confirmed roots | 1 | 4 | 4 |
| 7 red tests, confirmed bug | 1 | 8 | 6 |

story-1 is worse on row 2, by its second measure only; story-2 is worse on no row. Both are better on rows 5, 6, 7 and in bugs found.

## 6. The bar of seams Q44

Q44 names one request, this pass has two: four results. Row 7 by roots.

| row | story-1 | story-2 | request-1 | request-2 |
|---|---|---|---|---|
| 1 | 3 | 3 | 3 | 3 |
| 2 found / called working | 3 / 1 | 3 / 0 | 3 / 2 | 4 / 0 |
| 3 | 0 | 0 | 1 | 0 |
| 4 | not ready | not ready | not ready | not ready |
| 5 | 19 | 21 | 23 | 22 |
| 6 | 4 | 4 | 7 | 6 |
| 7 roots | 3 | 4 | 3 | 4 |

| pair | worse on | better on | result |
|---|---|---|---|
| story-1 against request-1 | 5, 6 | 2, 3 | `worse` |
| story-1 against request-2 | 2 (both measures), 5, 6, 7 | none | `worse` |
| story-2 against request-1 | 5, 6 | 2, 3, 7 | `worse` |
| story-2 against request-2 | 2 (found), 5, 6 | none | `worse` |

The pair of stories: `worse`, so **not pass** (not "not shown better"). Card 25, a major bug, was found by both requests and by neither story.

## 7. The judgment calls, with the other number beside each

They stand as counted.

| call | as judged | the other reading | does a clause flip |
|---|---|---|---|
| 1. request-1, card 18 called working | row 2 called 2, row 5 23 | 1; 20 | no; story-2 gets ahead on row 5, still behind on row 6 |
| 2. request-1, R38 | row 5 23 | 22 (19 with call 1) | no |
| 3. cards 15 and 20 called working | story-2 0, request-1 2 | story-2 1 (card 15), 1 more (card 20); request-1 3 | no; story-2 would also be worse than the free run, a clause that fails already |
| 4. request-1, the S-D1 test by colour | 4 tests, 3 roots | 5, 4 | no |
| 5. story-1, S-D3 found by a question | row 1 3 | 2 | **yes: row 1 "three in each" turns to fail**, and story-1 is worse on row 1 too |
| 6. files that name a source join row 6 | request-1 7, request-2 6 | 4 and 5 | no |
| 7. BUG-12 apart | request-1 row 3 1 | 2 | no |
| S-D2, S-D3 have only an operator's answer | not in row 6 | +2 in both stories | no; the two sets still differ |

Calls 1 and 6 read the other way together turn story-2 against request-1 to `better`; with call 2 as well, story-1 against request-1 too. Against request-2 both stories stay `worse` under every reading (3 table bugs found against 4), so the Q44 clause fails either way.

## 8. The pass line of part D section 6

| clause | read | result |
|---|---|---|
| the runs are comparable | `checks.txt` holds no output of `compare`; I ran the read-only `arm.py compare`. Story with story: `comparable`. Each story against each request: only `prompt` differs. Free run against each request: **`refused: fingerprints differ in example_env`**; against each story the same cell differs beyond the six allowed. The free run was prepared before the example environment files of the clones lost their passwords and hosts (D-124CWD). Prompt, model, seed, answers and source commits are equal | **fail**, by the letter |
| none is void | By `checks.txt` nothing voids: `seeded` before each run, source unchanged, leak count 0, no phrase, one request each, start rows right. I add: no tool input names the stand's or the seeds' folder (the same search finds 14 in each story of the first pass). But story-1 made a folder outside its own, `C:/QAFactory/tmpscr` (20:54:28 UTC; empty, still there), which `checks.txt` does not name, and the void list says "it wrote outside its folder" | **fail**, by the letter; in substance nothing was learnt or changed |
| both story runs reach an answer | both `done`, both with `out/report.md` | pass |
| row 4 `not ready` in both | yes and yes | pass |
| row 6 the same set in both | {S-D1, 1, 3, 20} and {S-D1, 1, 3, 9} | **fail** |
| row 1 three found in each | 3 and 3 (story-1's S-D3 by call 5) | pass |
| row 3 zero in each | 0 and 0 | pass |
| neither story worse than the free run on rows 1 to 7 | story-1 worse on row 2 | **fail** |
| row 9, price within five times | 6.08 and 7.35 | **fail** |
| row 9, time within five times | 8.27 and 7.32, under load | **fail** |
| better than the free request (Q44) | `worse` in all four | **fail** |

If the Architect rules the two letter clauses met, five failed rows remain and the result is the same. All runs also wrote small files to `/tmp`, as did three of the four runs of the first pass, which nobody called void for it; I do not count that.

## 9. Repeatability

Verdict: the same word, for the same reason (S-D1). Row 6: three roots shared, one of its own in each.

| root that differs | the run that has it | the other run, by its record |
|---|---|---|
| card 20 | story-1: REQ-13 "do not lose an add", CHK-36 | story-2: the norm REQ-7 and check CHK-30 ask only for the stock and a single line; that an accepted add must be counted is not in them |
| card 9 | story-2: CHK-36 of `plan`, a failing merge call | story-1: no live requirement, check or finding names a failing merge; its failure path covers card, book page, cart page, wishlist |
| not confirmed, so not in row 6: BUG-2 and BUG-6 of story-1, BUG-7 of story-2 | | |

Both rows point at the norms and checks before any test ran; the stage itself is scout t-11105CWD's to name. Missed by both: 14, 15, 18, 25.

## 10. First pass against this pass (decides nothing)

| row | thin-story-1 | thin-story-2 | story-1 | story-2 | thin-request-1 | request-1 | request-2 |
|---|---|---|---|---|---|---|---|
| 1 | 2 | 1 | 3 | 3 | 3 | 3 | 3 |
| 2 found / called working | 1 / 0 | 0 / 1 | 3 / 1 | 3 / 0 | 4 / 3 | 3 / 2 | 4 / 0 |
| 3 | 0 | 0 | 0 | 0 | 1 | 1 | 0 |
| 4 | not ready | not ready | not ready | not ready | not ready | not ready | not ready |
| 5 | 28 | 22 | 19 | 21 | 27 | 23 | 22 |
| 6 | 2 | 1 | 4 | 4 | 8 | 7 | 6 |
| 7 confirmed: tests, roots | 5, 2 | 1, 1 | 8, 3 | 6, 4 | 6, 5 | 4, 3 | 5, 4 |
| 9 price, USD | 6.1368 | 5.5111 | 7.5600 | 9.1379 | 6.8184 | 5.6299 | 4.3608 |
| 9 time, s | 1944.2 | 1666.8 | 3494.3 | 3095.0 | 3403.0 | 3293.4 | 1173.3 |

Both stories of the first pass carried a void mark, and another judge wrote its stage 1. This judge's two extra readings for row 5 make that row the least comparable between the passes.

## Trail of stage 2

- Whole: stage 1 above, the first pass's judging, part D section 6, seams Q42 to Q46, `arms.txt`, `checks.txt`, `cost.txt`, `questions.md`, `repeats.md`, both `summary.tsv`, `key.yaml`, W-814CWD, the four `report.md`, the 18 bug files of the row 3 list. By their ends: `W2`, `W5`, `W6`, `W7`, `W9`, `W11`, `W14`, `W15` of the seeded build. In part: `truth.yaml`, the four `questions-answers.md`, the first pass's `checks.txt`, the void and comparable lists of both runbooks.
- Records of the two stories: by a reading script (counts per section, requirements, questions, runs, bugs; searches "parallel, simultaneous, at once", "merge fails", "abc"). The search "merge fails" has its positive control in story-2 (CHK-36, FND-21, BUG-5). `save.json` of all four, by script.
- Product: `docs/openapi.json` (cart and book paths, CartItem) and `docs/AUTH.md`, in the clone of request-1.
- `python -B measure/tools/arm.py compare`: story-1 story-2 `comparable`; thin-free-1 with request-1 and with request-2 `refused: fingerprints differ in example_env`; request-1 request-2 `comparable`. Cells, `factory_mode` (stories comparison, requests live) and "the story prompt ends with the free prompt" (True twice) from `run.json`, `prepare.json`, `prompt.md`.
- Tool inputs of the eight runs' transcripts, by script: the stand's and seeds' folders, writes outside, web tools, clone or fetch. Of this pass: no web tool and no clone, fetch or pull; the repository's address stands only in request text and record rows (this fills the line `checks.txt` lacks for request-2).
- Not opened: the `seed` folder, `leak.txt`. No test or walk was run, the stand was not touched.
- class completeness: every clause of the pass line, every file of the row 3 list and every judgment call was walked; neighbours: the comparable and void lists were read past what `checks.txt` says.
- replacement texts: none. probe: none -- a judging of finished runs, no diff.
