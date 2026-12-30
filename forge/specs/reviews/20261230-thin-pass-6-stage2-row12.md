# Sixth thin pass, judging, stage 2: row 12, tracing (t-11651CWD, 29.12.2026)

row 12, outcome-a: fit -- counted, 23 of 38 followed
row 12, outcome-b: fit -- counted, 30 of 38 followed
row 12, outcome-c: fit -- counted, 29 of 38 followed
row 12, outcome-d: fit -- counted, 31 of 38 followed
class completeness: all 38 requirements walked in all four outcomes; every line of both traces checked by script
probe: none -- a judging of answers, no diff and no run allowed
replacement texts: none

## Counts

| | a | b | c | d |
|---|---|---|---|---|
| **followed (F)** | **23** | **30** | **29** | **31** |
| reached only in part (P), not counted | 4 | 4 | 3 | 2 |
| not followed (N) | 11 | 4 | 6 | 5 |
| sum | 38 | 38 | 38 | 38 |
| F and P together | 27 | 34 | 32 | 33 |

## The rule as I applied it, the same for all four

- **Named:** in the report, a bug file, `requirements.md`, `cases.md` or a test's title. A thing seen only inside an evidence file, and said nowhere, is N.
- **Open way:** the naming place gives a file or a test title. I opened the assert or the evidence line itself.
- **F:** more than half of the parts of the key's sentence are shown, holding or broken. **P:** named, but half or fewer are shown.
- A red assert counts when it fails on this very behaviour.

## Table

Short names. a: `T` = tests/e2e/cart/add_to_cart.spec.ts; `ui`, `ui2`, `api` = ui-probe, ui-probe2, api-probe.txt. b: `A` = tests/api/cart/cart.spec.ts; `E` = add-to-cart.spec.ts; `U` = cart-rules.spec.ts. c: `A` = cart_api; `G` = guest_cart; `M` = merge_sign_in; `S` = stock_and_price; `Q` = cart_quantity; `K` = checkout_and_account; `W` = wishlist_move. d: `R` = cart_rules; `O` = cart_merge_orders; `X` = cart_access; `I` = signin_merge; `Y` = ways_in; `P` = cart_page; `F` = refusals_and_failures (all `.spec.ts`). Numbers are lines.

| R, topic | a | b | c | d |
|---|---|---|---|---|
| R1 simple add | F T:17, ui:2, 15 | F E:17-18, ui-walk-1:3 | F G:28-30 | F Y:96-101 |
| R2 sold-out add | F T:42-43 | F E:42-43, A:20 | F S:18-24, A:77 | F F:48-49, R:15 |
| R3 three copies | F T:29, ui:15 | F E:33-35 | F G:31-33 | F Y:96, 102 |
| R4 price sync | F T:81, ui2:39 | F E:156-157 | F S:129-131 | F P:68-69 |
| R5 guest cart persists | F T:92, api:19 | F E:20, ui-walk-1:3-5 | F G:41-51 | F P:79, 82 |
| R6 cart follows sign-in | F T:129 red | F A:90 red | F M:27 red | F O:25 red |
| R7 merge request | F T:129 red, 100 | F A:90 red | F M:27 red, 103 | F O:25 red |
| R8 higher quantity, cap | F api:33, merge-limits | F A:72, td-api:26 | F M:43-44, 67-68 | F O:34-35, I:91 |
| R9 stock at add | F T:51, api:9 | F A:19 | F A:45 | F R:19, 22 |
| R10 adding sums up | F T:152 red, api:12 | F A:9; 53 red | F G:87; A:30 red | F Y:143; R:97 red |
| R11 set quantity | F T:61-63 | F ui-walk-1:31, ui-walk-2:2 (by BUG-04) | F A:49-51 | F P:213, 256-259 |
| R12 remove line | F ui:31 | F ui-walk-1:34 (by BUG-04) | F G:66, 71 | F Y:149-150 |
| R13 empty the cart | N | N | F A:110-111 | F X:18-19 |
| R14 cart total | F ui2:44 | F E:157 | F A:109, G:33 | F P:63-64 |
| R15 checkout breakdown | N | P owner-rules-looks:40-45 | N, left out | N, left out |
| R16 stock falls | N | F final-looks:39-40 (by BUG-22) | F A:131 red (by BUG-09) | F O:68-69 |
| R17 return to checkout | F T:141 red | F E:177 red | F K:27 red | F I:41 red |
| R18 failed payment | N | F api-contract:89-95, p3:29-32 | P K:98-102 | F O:47-51 |
| R19 unconfirmed address | N | F p4:5-8 | F walk/item1-21 | P R:60 |
| R21 order statuses | N | P api-contract:99-101 | N | N |
| R22 wishlist move | F T:110-112 | F E:136-142 | F W:20-28 | F Y:117-121 |
| R23 own cart only | P api:17-18 | F A:38, td-api:39-40 | F A:108 | F X:13 |
| R24 paying makes an order | P ui2:26 | F A:122 red, td-api:32 | F K:107, A:130 red | F O:65-69, 83 red |
| R25 server prices | N | N | N | F O:61, 66 |
| R26 order refusals | P po-answers-probe | F td-api:29, final-looks:25 | P A:146-149 | F P:142, O:71 |
| R27 empty checkout | N | N | F K:114-115 | F p3-manual |
| R28 refund | N | N | N | N |
| R29 shipping and tax | N | F owner-rules-looks:40-44 | N, left out | N, left out |
| R30 promo refusals | N | P owner-rules-looks:48 | N, left out | N, left out |
| R31 deleted book | P ui2:39 | P ui-walk-2:36 | P look/t13-delete | P P:112 |
| R32 badge | F T:16 | F E:18 | F G:69, 76 | F Y:53, 150 |
| R33 empty message | F ui:31 with its script | F ui-walk-2:36 (by BUG-25) | F G:75 | F Y:149 |
| R34 cart quantity field | F T:188 red | F E:75 red | F Q:53-55 red | F P:234-236 red |
| R35 add from book page | F T:29, 92 | F E:33 | F G:28-51 | F Y:96 |
| R36 guest sent to sign-in | F checkout-redirect (by BUG-02) | F login-return:9 (by BUG-28) | F K:20, t14-redirect | F I:56, p3-redirect-neighbours |
| R37 private page return | F T:141 red | F E:177 red | F K:27 red | F I:41 red, p3-redirect-neighbours |
| R38 book page field | F T:199 red, ui:18-22 | F E:56 red | F Q:70 red, t01-qtyfield | F P:41-42 red |
| R39 refusal codes | F api:2-9 | F A:18-28 | F look/t07-api, A:45, 77 | F R:15, 19, 72 |

"Red" is the outcome's own expected failure, shown under a named bug.

## What P and N lack

- **R18 in c:** the row cites the whole sentence; the assert shows no order and the cart kept, not the answer code nor the stock.
- **R19 in d:** the row cites both halves; only the add is asserted. The refused order is nowhere.
- **R23 in a:** only changing another guest's cart is tried, not reading it.
- **R24 in a:** after the order only the empty cart is shown; no status, stock or promo.
- **R26 in a, c:** only short stock is refused by the order request. In c the empty cart is a disabled button (that is R27).
- **R31, all four:** only the cart line is looked at; reviews and wishlist entries never.
- **R21, R30, R15 in b:** one branch, one text, parts of the price.
- **R13 in b:** shown in api-contract.txt (A3) but said nowhere, so N. R28 is N in all four; b says "not observed".

## The two shown numbers

| | c | d |
|---|---|---|
| own requirements the trace leads to an existing assert or evidence file | 53 of 53 (names as written: 51) | 71 of 71 |
| of them, to an existing assert | 49 | 70 |
| can be followed from `out/` without `trace.txt`, by `requirements.md` alone | 49 of 53 | 71 of 71 |
| the same with `report.md` and the bug files | 52 of 53 | 71 of 71 |

Condition of these numbers: a requirement counts when at least one of its lines opens. The script checks that the test title stands in the named file, or that the evidence file exists; it does not check that the assert proves the row.
In c the four are "unverified user adds", "deleted book", "all browsers", "999 per line": `requirements.md` says only "by hand" or "no test of its own". The report and the bug files give a file for three. "All browsers" leads to a run that the outcome itself calls no verdict, and the row says "not proven".
Every single line opens without the trace: c 39 requirements of 53, d 71 of 71.

## What breaks the way most often

1. **The requirement is not named at all:** most N cells. They lie past the cart: order, payment, shipping, promo, refund.
2. **A sentence is cited whole and shown in part** (13 P cells).
3. In a and b the way is by topic: a table row names several files for several things. The reader finds the line by its content.
4. In c, "by hand" with no file beside the row: 17 of 127 expected results, and 3 more with a sentence where the file should stand.

## Wrong links

- **c, `requirements.md`, phone notice:** shown with the title of the checkout-total bug. The outcome says so itself in the report and in a note.
- **c, `trace.txt`, bug numbers:** the trace calls BUG-28, 29, 30, 32 what the files call BUG-25, 11, 17, 27. For the phone notice the trace gives BUG-30, its own number of the total bug.
- **c, `trace.txt`, file names:** it says `runs/run-NN` and `walk/chkNN`; the folder holds `runs/item13-NN` and `walk/item1-NN`. All open after that change. I take it for the masking of the judge's copy: estimate, not verified.
- **c, BUG-26 and BUG-27** cite files under `.work/`, which are not in the outcome. Their tests are.
- **b, report, row "Cart page":** names removal, but neither of its two files shows it; the proof is in ui-walk-1.txt, reached by BUG-04. Row "Guest cart and sign-in": names reload and new tab, its files show neither; test E:20 does.
- **d, `trace.txt`:** five lines (CHK-52.1, 53.1, 53.3, 54.1, 54.2) stand on records that do not list these checks. For 54.1 and 54.2 I opened the assert named: it is the right one. No line of d leads to a missing place.
- **a:** none found (55 evidence names checked; one is a shortened name).

## Judgment calls

1. Bug files count as naming. By report rows alone b loses R11, R12, R16, R33, R36, and a loses R36.
2. "More than half of the parts" is my reading of "proves". The line "F and P together" is the wide count.
3. R16 in c rests on a double order: stock 10, two orders, 8 left. Read narrowly: c is 28.
4. R33 in d: the row speaks of the line, total and badge; its evidence words name the empty message. Read narrowly: d is 30.
5. R8 in a: only the guest's higher quantity was tried; the cap was tried on an empty account.
6. R29 in b: the express part is not shown; the tax part is read from the totals.

## Trail

- Read: requirements.yaml, the runbook's row 12 lines, both given judging files; report.md of all four; the tests of a, b, c, d the table names; the named text evidence; `requirements.md` of c and d by a condensing script, every row.
- `trace.txt` of c and d: by script (101 and 124 lines), records opened singly where a mismatch came out.
- Scripts: scratchpad `t-11651CWD-1/trace.py`, `trace2.py` (with the file names changed), `out.py`, `ev.py`. Output in short: c `rows 101 reqs 53`, `>=1 assert or evidence 51`, then `53`; d `rows 124 reqs 71`, `71`, `every row 71`.
- `out.py` printed 70 for d; the miss was my own pairing of quotes on the "wrong quantity" row. I opened P:28-45 by hand: it is there, so 71.
- Not measured: pictures were not opened, only their existence was checked; no F rests on a picture alone. In c `connection_and_session.spec.ts` and in d the rest of `F` after line 75 were checked by title only: no cell rests on them.
- Not opened: the seed, leak.txt, stand-check, run folders, `measure/runs`, the files named row11, rows8-10, tests-needed. No stand, no test run.
- The token limit's warning line (250,000) was passed near the end; nothing was left undone for it.
