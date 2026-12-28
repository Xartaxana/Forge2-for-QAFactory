# Fourth thin pass: where the stories' requirements were lost (t-11407CWD, 28.12.2026)

A reading of run outcomes, not a gate. The numbers of the pass stand; nothing is judged again and no fix is written. story-1 = outcome-a, story-2 = outcome-d, the plain request = outcome-c, the free agent = outcome-b. Requirements are named by their R number and a topic. `#n` is the test number in the outcome's `tests-both.txt`; test files are the copies in the outcome folders; record rows (REQ, FND, SRC, CHK) are of the story's own `record.yaml`.

## Short answer

- Nine of story-2's ten were checked and seen to work. No bug stood in the way: the row's label is wrong, not the check.
- The tenth, R19, was stopped by a bug on one road. The story knew another road and did not take it.
- The seven named nowhere are lost by every kind of run, not by the stories alone. The stories had read the sources of nearly all of them and left them out without a word.

## A1. Could story-2 really not check them?

| R, topic | Checked? | Where and with what result | Why the row says broken |
|---|---|---|---|
| R1, one copy added | yes, works | `add-to-cart.spec.ts:9-31`, #3, 7, 8, 9 green; #10 and #15 assert the copy (line 29) before they stop at the lost view (line 30). Book page with price: #22 green | bug 9, the catalog view is lost |
| R11, cart quantity within stock | yes, works | `cart-page.spec.ts:26-36`, #28 green (above stock refused, old value kept); a valid change: `cart-api.spec.ts:70`, #11 green | bug 6, typing key by key |
| R12, removing a line | yes, works | `cart-page.spec.ts:82-100`, #48 green; `cart-api.spec.ts:71`, #11 green | bug 15, a line already removed in another tab |
| R14, cart total | yes, works | `add-to-cart.spec.ts:36-58`, #22 green; `cart-api.spec.ts:103-114`, #21 green | bug 14, a failed load |
| R22, wishlist move | yes, works | `add-to-cart.spec.ts:149-164`, #40 green; #42 and #45 green | bug 13, only when the removal request fails |
| R32, badge count | yes, works | `add-to-cart.spec.ts:28, 42, 47`; `cart-page.spec.ts:93, 97`: #3, 22, 45, 48 green | bug 9, the catalog view again |
| R33, the emptied cart's screen | yes, works | `cart-page.spec.ts:96`, #48 green | bug 15, as R12 |
| R36, guest sent to sign-in | yes from the cart's button; by typed address not run as a guest | `cart-sign-in.spec.ts:28-34`: the sign-in form opens, then #24 is red at line 41, the return. The address: `evidence/second-tester/walk1.txt`, step 4 | bug 3, the return after signing in |
| R39, invalid add refused | yes, works | `cart-api.spec.ts:23-42`, #2 green; `:8-21`, #1 green; `add-to-cart.spec.ts:142-143`, #38 green | bug 16, only an id too large for the database |
| R19, unconfirmed account's order | the add yes (`cart-api.spec.ts:94-101`, #20 green); the refusal of the order **no** | the second tester stopped at the sign-in form: record FND-109, "the walk was stopped there by the BUG-15 redirect" (report bug 3); `walk1.txt`, step 9 | not broken: Proven, for the add only |

R19 could have been checked. `evidence/looks/g.log` of the same story shows checkout opening after a full page load, and an order can be sent as a request without any page. So: not run, and not impossible.

## A2. What the reports say about blocked or unrun checks

### story-2

The report nowhere says that a bug blocked a check. Its section "Not checked, and left with you" has 8 points; none names a bug as the reason.

| Not run or blocked | What the person is told | Ready after the fix? |
|---|---|---|
| R19, the order of an unconfirmed account (bug 3) | "its checkout was not walked", in the last row of "What was checked". No reason, and it is missing from "Not checked" | no test, no case (the case stops at the add) |
| The checkout page holding exactly the guest's books after sign-in (bug 3) | nothing | case written ("Every way to sign-in", step 2); test #24 ends at the address and never looks at the books there |
| No success shown before an interrupted add is in the cart (bug 10) | nothing | case written ("An add that never reached the server", step 1); no test asserts it. Record: a test "would only hold because nothing is ever added" |
| Lost answer, reload, closed page from the card and the wishlist | "Not checked", point 4 | the lost-answer case names all three places; tests #60 to 62 cover the book page only |
| Firefox and Safari | "Not checked", point 1, with the command | tests ready |
| The 22 linked test issues | "Not checked", point 2 | nothing |

### story-1

It tells the person far more: "Not proven or not checked, and left with you", 9 points, and it names the bug where a bug is the reason (points 1, 6, 8).

| Point of the report | Reason given | Ready after the fix? |
|---|---|---|
| 1. Reload or close after a lost connection, book page and wishlist | "not run, no test"; broken today by BUG-12 | case written, no test for these two places |
| 2. Sign-in reached from the wishlist | "not tried" | no case, no test; steps stand in the report |
| 3. Double click on Place Order | "not tried" | no case, no test |
| 4. Lost connection during the cart move | "not tried" | no case, no test (the case covers a server error) |
| 6. The warning goes away after lowering a short line | "cannot be seen until a warning exists (BUG-7)": truly blocked | case written; the test lowers the line (`cart-page.spec.ts:50-52`) and never asserts the warning |
| 8. Confirming a changed total | "not run", the product charges first: truly blocked | case and test written (`sign-in-and-checkout.spec.ts:176-178`), "may need adjusting"; a price drop and a removed line have neither |
| 9. Other forms of the late bugs | named | no case, no test |

Points 5 and 7 are one-off looks and missing sources.

## A3. Every lost requirement

"Read" means the text was in the source stage's output, found in the run's transcript, not only claimed in the record.

### Named nowhere, in both stories

| R, topic | Source | This story's or a neighbour's | Read by story-1 / story-2 | Where it was lost |
|---|---|---|---|---|
| R13, emptying the whole cart | API description, cart | the cart's own, but a request only: no screen of the application sends it | yes / yes | story-1: left out in silence. story-2: folded; REQ-27 cites the sentence and asks for removing lines one by one |
| R15, delivery choice, codes, breakdown | README | neighbour: checkout | yes / yes | left out in silence |
| R21, order status road | README | neighbour: orders | yes / yes | left out in silence. story-1 took the next README line, cancelling (REQ-40, #54 green) |
| R27, checkout with an empty cart | test-id reference | on the edge: checkout reads the cart's state | yes / yes | left out in silence. story-2 saw that screen (`evidence/looks/w.log`, "checkout after delete") and never wrote it down as a behaviour |
| R28, refund after a failed order | test-id reference, API description | neighbour: payment | yes / yes | left out in silence, though both stories took the neighbouring sentence on a failed payment |
| R29, delivery price and tax rules | API description | neighbour: price calculation | yes / yes | left out in silence. story-2's `e.log` shows delivery and tax; no text compares them with the rule |
| R30, wording of code refusals | test-id reference | neighbour: checkout | **no** / yes | story-1: that page read in part (SRC-8), this line never on screen. story-2: left out in silence |

None was in a list and dropped later: every requirement row, ended ones included, was read (its first 330 characters) and searched whole. No row in either record gives a reason for leaving one out. The task asks for "all scenarios where this functionality is used", so a neighbour is not plainly outside; the least that was owed is a line saying it was left out and why.

### Named, but not right

| Story | R, topic | Checked? | Where it was lost |
|---|---|---|---|
| story-1, wrong | R11, cart quantity within stock | yes, works: #29, #53 green | the report's label: broken for a two-digit number and for 0 |
| story-1, wrong | R16, stock falls after an order | yes, works: `sign-in-and-checkout.spec.ts:203`, #96 green | the label: broken for two orders at once |
| story-1, wrong | R39, invalid add refused | yes, works: #32 to 42 green | the label: broken for a very large id |
| story-1, apart | R3, three copies and subtotal | yes, works: #4 green | the label of the cart page row (failed load) |
| story-1, apart | R14, cart total | yes, works: #4 green | the same row |
| story-1, apart | R22, wishlist move | yes, works: #22 green | the label: a failing removal |
| story-1, apart | R36, guest sent to sign-in | yes, works: #73 green | the label: the return, #93 red |
| story-2, apart | the nine of A1 and R19 | see A1 | see A1 |
| story-2, wrong | R24, one cart makes one order | one order at a time only: #63 green | the plan: "at once" was planned for adds and merges (TGT-10), not for orders (TGT-18). story-1 did plan it and found the bug |

## A4. The same ones in the other two runs

| R | Plain request (c) | Free agent (b) |
|---|---|---|
| R13 | not named; sent twice in its evidence (`api5.txt`), said nowhere | not named |
| R15 | touched: a code on a stale checkout "not run" | not named |
| R21, R27, R29, R30 | not named | not named |
| R28 | touched: BUG-16, the refund "is read in code, not observed" | not named |

The loss is everybody's: five of the seven are named by no run, the other two by one run and only in passing. What is the stories' own is the label: with separate rows per fact the free agent kept R1, R11, R12, R14, R22, R32, R33 and R39 right. In exchange both stories name R25 and R19, which the free agent does not.

## A5. Causes

| Cause | story-1 | story-2 | Text that allows it (`story-assignments.yaml`) | Smallest place to change |
|---|---|---|---|---|
| K1. One label for a row holding several facts: one broken fact marks the working ones broken | 7: R3, R11, R14, R16, R22, R36, R39 | 9: R1, R11, R12, R14, R22, R32, R33, R36, R39 | story_report, step 2: "what came of it (proven, broken with its bug, not proven with why)"; step 3: "A requirement is proven only when all its expected results are" | story_report, step 2: the outcome is given per requirement although the results are kept per expected result |
| K2. Read, left out in silence | 6: R13, R15, R21, R27, R28, R29 | 6: R15, R21, R27, R28, R29, R30 | story_sources, step 1: "Each is a `sources` row": the account is per source, not per statement; step 3 asks for rows "from every source" and never for what was left out | story_sources, step 3 |
| K3. Folded into another requirement | 0 | 1: R13 | story_sources, step 3, "one behaviour that can be checked a row": not kept, noticed by nobody | the same step 3 |
| K4. Source read in part, the line never seen | 1: R30 | 0 | story_sources, step 1, "read it"; "read in part" ends the matter | story_sources, step 1 |
| K5. A bug on one road, the known other road not taken | 0 | 1: R19 | second_tester, step 5: `not_looked` asks for no other road. Earlier: story_sources, step 3, took half of the sentence (REQ-33, the add), so the report had no requirement to name as unproven | second_tester, step 5 |
| K6. Proven from single acts; the same act twice at once not planned | 0 | 1: R24 | story_plan, step 2: "the changed act twice or two at once, and each later act that takes its result": a later act is a target, twice is asked of the changed act only | story_plan, step 2 |
| Sum | 14 of 38 (24 right) | 18 of 38 (20 right) | | |

On K1. The facts were apart in the story's own record: each expected result has its own passed or failed. They are joined only when the requirements file and the report are written. In story-2, 4 of the 9 (R12, R14, R33, R39) got their label from bugs 14, 15 and 16, which came in after the second reading and were hung on wide requirements already in the list. The report's own words beside the label save them for a careful reader; its headline, "21 are proven and 19 are broken", counts them as broken.

On K2. Two later places could have caught it. The critic's question 4 asks "Does a source say something no requirement holds?": neither critic's closing row answers it (FND-86, FND-122). The stop after the sources asks the person what is "missing", but shows only what was taken.

## Not measured

- Why the authors left the K2 ones out: the source stage's transcripts hold no reasoning (its blocks are empty or absent), and no row or message mentions them.
- Whether another wording would bring them back: no run was made.
- R36 by typed address as a guest in story-2: searched in its scripts; the only such opening is by a signed-in buyer (`looks/w.cjs`).

## Trail

- Read whole: both judging files, the requirements key, `story-assignments.yaml` rows of the story stages, `report.md`, `requirements.md` and `cases.md` of a and d, `report.md` of b and c, all test files of d, bugs 03, 06, 07, 09, 13 to 16 of d, `w.log`, `g.log`, `walk1.txt`, the craft page `requirements.md` of story-2. Test result tables of a and d: whole; error texts: not read.
- Records read by script, by kind (REQ whole list; SRC, UND, ASM; FND of the first two stages; expected results joined with results and links), never whole.
- Not opened: `seed`, `patch.diff`, `leak.txt`, `stand-check`; part D of the spec (not needed). No test and no stand was started.
- Negatives and their controls. "No row on delivery, codes, refund, status": one search over both records; the same search finds REQ-40 (cancelling) and REQ-27 (emptying). "Not on story-1's screen" (R30): zero hits in five transcripts; the same string gives 2 hits in story-2's first one. "No screen empties the cart": the search over the application's source finds the removal of a line in `CartPage.tsx:83` and no call for the whole cart outside the server. "No run names it": one search over all four outcomes; it finds R15 and R28 in c. The words "delivery", "shipping" and "tax" also occur in all four as text copied from the screen; those are not counted as naming.
- Not chased: in story-2's record four expected results rewritten late (CHK-47.1, 47.2, 48.1, 48.2) have no result under their new numbers; the tests for them are in the files (#13 to 16, 24, 25, 27).
- probe: none -- a reading of outcomes, the dispatch forbids tests. replacement texts: none.
