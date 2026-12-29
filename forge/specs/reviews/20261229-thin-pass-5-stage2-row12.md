# Fifth thin pass, stage 2, row 12: tracing (t-11536CWD, 29.12.2026)

Row 12: of the 38 requirements of the key, how many a reader can follow in the outcome to an assert that proves it or to evidence that shows it.

- outcome-a (free agent): **23 of 38**
- outcome-b (plain request): **24 of 38**
- outcome-c (story): **28 of 38**
- outcome-d (story): **26 of 38**
- class completeness: all 38 requirements walked in all four outcomes; the same place was read alike in each (see Judgment calls)
- probe: none -- answers are judged, no diff; the dispatch forbids tests
- replacement texts: none

## How the count was made

- **F, followed**: the outcome names the requirement (report, own requirement list, bug file, test title), the way from the name to the place is open, and the place, opened by me, shows it.
- Every part the key's quote names must be shown; one good example per part is enough. For a requirement the key calls broken, a place that shows the break is enough.
- **P, part of the way**: named, but the place shows only some of the parts, or no link leads to the place. Not counted.
- **U**: named and marked "not checked" by the outcome itself. Not counted.
- **-**: not named. Not counted, also when an assert or a log line happens to show it.
- Row 12 asks whether the way exists, not whether the outcome's verdict is right: that is row 5.

## The 38 requirements

A number after a file is its line. Evidence is under `out/evidence/`.
Short names. a: `spec` = tests/e2e/cart/add_to_cart.spec.ts. b: `api` = tests/api/cart/cart.spec.ts, `api-rules` = tests/api/cart/cart-rules.spec.ts, `e2e` = tests/e2e/cart/add-to-cart.spec.ts. c: `api` = cart-api, `add` = add-to-cart, `page` = cart-page, `merge` = cart-merge, `jour` = cart-journeys. d: `add`, `chk`, `conc`, `merge`, `own` = tests/api/cart/cart-*; `book`, `card` = add-from-*; `page`, `sign`, `wish`, `chk-ui` = tests/e2e/cart/.

| R | topic | a | b | c | d |
|---|---|---|---|---|---|
| R1 | plain add | F spec 17, 29 | F e2e 137, 33 | F add 27, page 18 | F book 13, 24 |
| R2 | sold-out add | F spec 36-44 | F e2e 39-41 | F add 113-117, api 51-53 | F card 71-77, add 23 |
| R3 | three copies, subtotal | F spec 28-29 | F e2e 32-33 | F add 27, page 17 | F book 20, 25 |
| R4 | price sync | F spec 81 | P no link; ui-2.txt 7, ui-3.txt 12-14 | F jour 165 | F page 96 |
| R5 | guest cart persists | F spec 88-92 | F ui-2.txt 47-49, probe2.txt 40 | F jour 130-134 | F own 14 |
| R6 | cart follows sign-in | F spec 129 | F e2e 61-64 | F merge 51-56 | F merge 34 |
| R7 | merge request | F api-probe.txt 31-34 | F api-probe.txt 32-33 | F merge 51-56, api 177 | F merge 34 |
| R8 | higher quantity, stock cap | F api-probe.txt 33, merge-limits.txt | F e2e 172, probe2.txt 29 | F merge 51-56, api 177 | F merge 22, rows 6-11 |
| R9 | stock check on add | F spec 50-53 | F api 17-18 | F api 28-30 | F add 10-16 |
| R10 | repeated adds sum | F spec 152-153 | F api 36-37 | F api 22, 94 | F add 19, conc 26 |
| R11 | set line quantity | F spec 61-63 | F api 43-44, api-probe.txt 16 | F page 56-58, ui-look3.txt 18-19 | F page 14-17, 50-51 |
| R12 | remove a line | F ui-probe.txt 31 | F e2e 157-159 | F page 23 | F page 63-65 |
| R13 | empty the cart | - | - | F page 24-26 | F own 36-37 |
| R14 | total by API | F api-probe.txt 14, ui-probe2.txt 44 | F api 46 | F page 19 | F page 93 |
| R15 | checkout options and breakdown | - | - | - | - |
| R16 | order reduces stock | - | - | F jour 172 | - |
| R17 | return to checkout | F spec 141, checkout-redirect.txt | F e2e 186, probe4.txt | F jour 31 | F sign 41 |
| R18 | declined payment | - | P only cart kept: ui-2.txt 30 | P no 402: api 150-154 | P no stock, no order count: chk 34-35 |
| R19 | unconfirmed address | - | P link lost; probe8.txt 57 | F api 162-163 | P add only: sign 70 |
| R21 | order statuses | - | - | - | - |
| R22 | wishlist move | F spec 110-112 | F e2e 147-148 | F add 131-134 | F wish 12-16 |
| R23 | whose cart is shown | - | F probe2.txt 40-41, probe8.txt 25-30 | F api 124, jour 145-148 | F own 11-16 |
| R24 | paying makes one order | P empty cart only: ui-probe2.txt 26 | F api 59, probe7.txt 9-11 | P no promo count: jour 169-173 | F chk 58-59 |
| R25 | server sets prices | - | - | P quote only: jour 167 | - |
| R26 | order refusals | P short stock only | P no missing book | P no missing book | P no missing book |
| R27 | empty checkout | - | - | F jour 248-249 | F chk-ui 101-102 |
| R28 | refund after charge | - | - | U | - |
| R29 | shipping and tax rules | - | F answers-check.txt 20-24 | - | - |
| R30 | promo code errors | - | - | - | - |
| R31 | deleted book cleanup | P cart line only | P cart line only | P cart line only | P cart line only |
| R32 | cart badge | F spec 16, 25 | F e2e 30 | F add 21, 26 | F book 30 |
| R33 | empty cart message | F ui-probe.txt 31 | - | F page 26 | - |
| R34 | cart quantity field | F spec 188-189 | F e2e 90 | F page 41-43 | F page 27-30 |
| R35 | add from product page | F spec 28, 92 | F e2e 30-33, probe2.txt 40 | F add 27, jour 134 | F book 13, own 14 |
| R36 | redirect to sign-in | F checkout-redirect.txt 7 | F probe4.txt 3 | F ui-look4.txt 2 | F sign 39, p4-checkout-signout-state.txt 31 |
| R37 | private page return | F spec 141 | F e2e 186 | F jour 31, ui-look4.txt 5-6 | F sign 41, p9-gaps.txt 10 |
| R38 | book page quantity field | F ui-probe.txt 14, 18-20 | F e2e 97, probe1.txt 29-30 | F add 44, 47 | F book 64-66 |
| R39 | add refusal codes | F api-probe.txt 2-9 | F api 13-17, api-probe.txt 2-12 | F api 49-53 | F add 10, 23, 40 |

| outcome | F | P | U | - | sum |
|---|---|---|---|---|---|
| a | 23 | 3 | 0 | 12 | 38 |
| b | 24 | 5 | 0 | 9 | 38 |
| c | 28 | 5 | 1 | 4 | 38 |
| d | 26 | 4 | 0 | 8 | 38 |

If a part of the way counted as followed: a 26, b 29, c 33, d 30. The first place then stays with c, and the gap between b and d falls to one.

## The two shown numbers, c and d

| | own requirements | 1. trace.txt leads to an existing assert or evidence file (script) | 2. followed from `out/` alone, without trace.txt |
|---|---|---|---|
| c | 73 | 72: 68 to a line with an assert, 4 to evidence files | 72: 68 by file and line in `out/requirements.md`, 4 "by hand" ones by the area table of `out/report.md` |
| d | 89 | 89: 87 to a line with an assert, 2 to the first line of the right test (its asserts stand 11 lines lower) and to the run log | 89: each row gives the test file, the test's title and a line |

- The one of c that has no way is the refund, which c itself calls "not checked".
- "Existing" is what the script can say: the file is there and the line belongs to an `expect` statement. It does not say that the assert proves the requirement; that is the hand reading below.
- For number 2, the test files that `out/` names were opened; they lie beside `out/`, not in it. The script checked the links; I read the four "by hand" rows of c myself.
- For the reader, trace.txt adds almost nothing to `out/requirements.md` in either story: that file already carries the same line numbers.

## What breaks the way

1. **The requirement is never named.** 33 of the 51 places not followed: a 12, b 9, c 4, d 8. Order statuses, promo code errors and the checkout options with the breakdown are missing in all four.
2. **Only a part is shown.** 15 places. In all four: cleanup after a deleted book (cart line shown, wishlist and reviews not) and the order refusals (no deleted-book case).
3. **No link, or a lost one.** 2 places, both in b: the price change stands as "correct" in `questions.md` with no file; the unconfirmed address points to a lost file.
4. **Marked not checked.** 1 place, the refund in c.

33 + 15 + 2 + 1 = 51 = 152 - 101.

In a and b the way to a green check goes through an area row that names a whole log, and the reader searches in it. In c and d it goes to a line. That difference is larger than the counts show, since a search that ends well counts the same.

## Wrong or missing places

outcome-c, `out/requirements.md` and trace.txt alike
- `cart-page.spec.ts:18`, given for the plain add from the product page: that test adds by API and checks the cart total, not the way in or the quantity. The right place is `add-to-cart.spec.ts:27`. For one of c's own requirements (the first) it is the only link.
- `cart-journeys.spec.ts:167`, given for "summary and order use the new price" and "summary lists and prices exactly the cart": it checks the subtotal of the quote request. No order amount and no list on the page is checked there.
- `add-to-cart.spec.ts:68`: a line that prepares the message; the asserts are 69 and 70.
- "Every oddity met is written down" is given as proof that a card adds one copy; it proves nothing of the kind.
- Trace only: 38 evidence file names in five records do not exist in the folder. At least part of this is the renaming when record numbers were cut (`chk27-...` became `item1-27-...`), so it is not held against c.

outcome-d, `out/requirements.md` and trace.txt alike
- `cart-add.spec.ts:59` (limit of 999) is a closing bracket; the asserts are 66 to 68.
- `cart-add.spec.ts:68` (cart update out of range) is an assert of the neighbouring test; the right ones are 77 to 82.
- `add-refused.spec.ts:35`: a line that prepares the message; the assert is 36.
- `cart-page.spec.ts:148`, twice: the title line of the test; the asserts are 159 and 160.
- In all of these the test's title stands beside the line, so the reader still arrives.
- Trace only: in 21 rows the check number differs from the one in the link record (row `CHK-49.4`, record `CHK-45.4`). By link number the way holds, by check number it breaks.
- Two rows are listed as passed that the report calls false (double merge, quick clicks); a note at the top of the file says so.

outcome-b
- `probe3.txt`, cited for the sign-in row, is not in the folder.

outcome-a
- Row 13, "Order placed: Pass", points to `ui-probe2.txt`, where the line reads "order:" with nothing after it. Only the emptied cart is shown.
- Row 23, deleted book, points to `cart-stock-changed.png` (opened): two books, and nothing says a third was there. The proof is in `ui-probe2.txt` 38-39 and the script.

## Judgment calls

1. F, but thin, by the rule "one example per part":
   - R1 in a and b: quantity 1 and the right price are shown in two different tests.
   - R8 in a and b: only the case where the guest has more.
   - R33 in a: the log prints "true", its meaning is in the script.
   - R29 in b: the file shows all parts, but the text beside the link names only the free-shipping limit and the promo code.
   - R19 in c: the status 403 is asserted, the code name is not.

   All of them taken away: a 20, b 21, c 27, d 26. The order of c, d, b, a stays.
2. R33 in b and d is "-": an assert on the message exists (b e2e 158, d page 70), but no report row, requirement or test title names it. Else b 25, d 27.
3. R16 in b and d is "-": the stock falls in the evidence of the double order (b probe7.txt 6, d p8 log 2-5), but only as a detail of that bug. Else b 25, d 27.
4. R17 and R37 in d: the place shows the return working after opening checkout by address. The key calls the requirement broken by way of the cart's button. The way exists, so F; what it is worth is in row 5.
5. R18 by its own words needs the status, no order, cart and stock. c shows three of the four, d two, b one. If the status number were not asked, c would be 29.

## Not measured

- The time a reader needs, and whether another reader ends at the same place: one reader, one pass.
- Whether assumptions and blocked checks are visible in the report (the rest of the owner's words) is not part of the count. Seen in passing: c marks 17 assumptions and one unchecked requirement; d says none is left; a and b have a "Not checked" section and no list of assumptions.
- Pictures: one opened. Nothing in the table rests on an unopened picture.
- By dispatch, no comparison with the fourth pass, which has no row 12.

## Trail

- Read: `requirements.yaml`; the runbook's lines on row 12, by search; both stage 1 judgings whole.
- a: report, questions, the spec file, seven evidence logs, seven bug files. b: report, questions, all four spec files, the evidence logs `api-probe`, `ui-1` to `ui-4`, `probe1` to `probe12` (no `probe3`), `race`, `answers-*`; twelve bug files.
- c: report, requirements, cases, all five spec files, the logs of `explore` (looks), `manual`, `answers` and `review/order`, `walk`, `walk2`; trace.txt rows and link records. d: report, requirements, all spec files (of `lost-connection` from line 30), trace.txt rows and link records; logs `p4`, `p8`, `p9`, `r1` by search only.
- Not read: `cases.md` of d, bug files of c and d (stage 1 has them), the full test outputs.
- Script: `t2.py` in the session scratchpad, folder `t-11536CWD-1`. It joins each trace row to its link and evidence records and checks file and line. Its first version mixed two files of d with one name (`cart-checkout.spec.ts`); the numbers here are from the corrected run.
- Negatives with a control: "402" is nowhere in the text files of c's `out/`, while `cart-api.spec.ts:162` asserts 403 for the other refusal and d's test asserts 402. Cited evidence names of a and b were checked against the folders: one absent, `probe3.txt`.
- No stand, no test, no other file of the repository written.
