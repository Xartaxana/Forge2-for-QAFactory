# Sixth thin pass: are the stories' tests needed (t-11647CWD, 29.12.2026)

A reading of finished outcomes; nothing is judged again, no test was run. story-1 = outcome-c (package main-6), story-2 = outcome-d (package main-6b), plain request = outcome-b, free agent = outcome-a (outcome of the third pass).

**Answer.** By the owner's rule (a value of another class is worth a row, W-907CWD) 57 of story-1's 76 tests and 72 of story-2's 92 are needed. Not needed as they stand: 19 and 20. Of these, 13 and 15 share a class with another row, 0 and 5 repeat another test, 4 and 0 belong inside another test, 2 and 0 belong on api. After joining and moving, 59 and 72 stay (ranges 49 to 67 and 58 to 77), against 32 and 25. The number of tests fell from 199 to 168; the share of needed ones did not rise (79 % then, 77 % now). The pass line "at most a tenth not needed" is missed by both: 17 % and 22 %.

Verdict lines (tests are judged as evidence, not a diff):
- outcome-c: 57 needed of 76, 19 not
- outcome-d: 72 needed of 92, 20 not
- pass line, about 45 and 55 tests: not met (76 and 92 runs; 45 and 49 code places)
- pass line, at most a tenth not needed: not met (13 of 76, 20 of 92)
- class completeness: all 45 + 49 code places and all 168 cases walked; tests of a and b read for B5 (a by its test list and searches)
- probe: none -- a reading of outcomes, no test run allowed
- replacement texts: none

## B1. Counts

Unit: a code place is one `test(` call; a case is one row of `tests-both.txt`. Places = distinct `file:line` in that table. Exact for chromium only.

| | cases | places | rows beyond the place | api places / cases | e2e places / cases |
|---|---|---|---|---|---|
| c story-1 | 76 | 45 | 31 | 10 / 17 | 35 / 59 |
| d story-2 | 92 | 49 | 43 | 15 / 20 | 34 / 72 |
| b request | 32 | 31 | 1 | 9 / 10 | 22 / 22 |
| a free | 25 | 24 | 1 | 0 / 0 | 24 / 25 |

## B2. Every code place

Line = the line in `tests-both.txt` (the judge's copy of the code has other line numbers). Split, in the words of the fifth pass: N needed, F cases could be fewer (the shared class is named), S same behaviour as another place, A better on api, J join into another place, X not asked for by any check. `*n` = n of them borderline. Check and requirement numbers are those of the story's own live record.

Facts from the product code of story-2's run copy (`MyBooks/src`):
- One `CartService.addToCart` serves guest, member and all three buttons. The owner of a cart is a filter by the caller only (`ownerWhere`).
- Card, book page and wishlist each have their OWN add code and error handling.
- `mergeGuestCart` treats an empty account cart apart.
- The first-visit loss sits in `getOrCreateSessionId` and `CartProvider`, which card and book page share.
- An admin has no branch of its own in the cart service or its routes.

### outcome-c (story-1)

| id | place | cases | level | behaviour | check (REQ) | split | why |
|---|---|---|---|---|---|---|---|
| C1 | cart_api:21 | 3 | api | adds at once | CHK-16 (48,19,6) | N3 *1 | line there, no line, stock 3 fail differently |
| C2 | cart_api:48 | 1 | api | stock limit, add and change | CHK-17 (19,20) | N1 | well joined |
| C3 | cart_api:69 | 2 | api | unknown book | CHK-17 (22) | N2 | 404 and the oversized id (500) are two classes |
| C4 | cart_api:89 | 1 | api | sold-out book refused | CHK-11 (17) | J1 | same steps as C3, another value |
| C5 | cart_api:104 | 1 | api | line stops at 999 | CHK-43 (62) | N1 | the only test of this cause |
| C6 | cart_api:120 | 4 | api | owners apart | CHK-34 (27) | N2 F2 *1 | the filter looks at the caller: guest and user are two classes, whose line it is adds none |
| C7 | cart_api:148 | 1 | api | two orders, one cart | CHK-36 (57) | N1 | red alone |
| C8 | cart_api:167 | 1 | api | order above stock | CHK-31 (55) | N1 | well joined: stock 1 and 0 |
| C9 | cart_api:192 | 1 | api | add during an order | CHK-53 | N1 | red alone |
| C10 | cart_api:237 | 2 | api | free book, huge total | CHK-38 (34) | N2 | two bugs, two edges |
| C11 | cart_quantity:15 | 1 | e2e | arrows, stock edge | CHK-30 (31,20) | N1 | well joined |
| C12 | cart_quantity:44 | 1 | e2e | typing 12 | CHK-30 (31) | N1 | |
| C13 | cart_quantity:62 | 1 | e2e | erase and retype, book page | CHK-43 (21) | N1 | red alone |
| C14 | cart_quantity:77 | 1 | e2e | erase and retype, cart | CHK-30 | N1 *1 | another way to the cause of C12 |
| C15 | cart_quantity:95 | 1 | e2e | 1.5 saved as 1 | CHK-30 (21) | N1 | red alone |
| C16 | checkout_and_account:12 | 1 | e2e | sign-in returns to checkout | CHK-15 (33,13) | N1 | |
| C17 | checkout_and_account:37 | 1 | e2e | total above $100,000 | CHK-38 (34) | N1 | red alone |
| C18 | checkout_and_account:50 | 2 | e2e | cart hidden and back | CHK-35 (50,51,43) | N1 F1 | user and admin: no admin code in the cart |
| C19 | checkout_and_account:93 | 1 | e2e | declined, paid, empty | CHK-53 (35-37,60) | N1 | well joined |
| C20 | checkout_and_account:127 | 1 | e2e | unread cart is not "empty" | CHK-48 (45) | N1 | red alone |
| C21 | connection_and_session:38 | 9 | e2e | lost add completed, 3 ways x 3 returns | CHK-47 (61) | N4 *2 F5 *1 | three ways and one next visit; reload x 3 and next visit x 2 share the class "the page is gone" |
| C22 | connection_and_session:63 | 3 | e2e | lost add says so, 3 ways | CHK-47 (45) | J3 *3 | same setup and action as C21 "at once": two more asserts there, before the wait |
| C23 | connection_and_session:87 | 3 | e2e | answer lost, icon and wishlist agree | CHK-47 (41) | N3 *2 | red; own error code each |
| C24 | connection_and_session:117 | 6 | e2e | add after the session ended, 3 ways x 2 ends | CHK-46 (63) | N4 *3 F2 | three ways and one second end; without a session cookie the server sees one state |
| C25 | guest_cart:8 | 1 | e2e | add 1 and 3, reload, return | CHK-50 (1-3,9,10) | N1 | well joined |
| C26 | guest_cart:55 | 1 | e2e | removal | CHK-8 (32,47,52) | N1 | |
| C27 | guest_cart:79 | 1 | e2e | card adds, one line | CHK-9 (5,6) | N1 | |
| C28 | guest_cart:105 | 1 | e2e | category and page kept | CHK-10 (56) | N1 | good form: three values, one test |
| C29 | guest_cart:124 | 1 | e2e | add before the first cart answer | CHK-50 (1) | N1 | red alone |
| C30 | guest_cart:166 | 1 | e2e | notice on a phone | CHK-51 (66) | N1 | red alone |
| C31 | merge_sign_in:19 | 1 | e2e | guest-only book kept | CHK-25 (13) | A1 *1 | reads only `/api/cart`; that the form calls the merge is shown by C35 |
| C32 | merge_sign_in:34 | 1 | e2e | higher quantity, icon | CHK-25 (16,14,50) | N1 | the icon after sign-in needs the browser |
| C33 | merge_sign_in:57 | 1 | e2e | both carts capped | CHK-42 (15) | A1 *1 | as C31 |
| C34 | merge_sign_in:87 | 1 | e2e | merge tells what it changed | CHK-42 (64) | N1 | well joined |
| C35 | merge_sign_in:112 | 1 | e2e | empty account cart | CHK-15, 42 (13,15) | N1 | the only green one: own branch |
| C36 | merge_sign_in:131 | 1 | e2e | failed merge | CHK-42 (45) | N1 | red alone |
| C37 | stock_and_price:10 | 1 | e2e | sold out, 3 places | CHK-11 (17,44) | N1 | good form: places as steps |
| C38 | stock_and_price:33 | 4 | e2e | stock refusal readable | CHK-28 (45,19,42) | N3 F1 *1 | "quantity 3, empty cart" shares the class "refused on the book page" |
| C39 | stock_and_price:79 | 1 | e2e | low-stock warning | CHK-31 (54) | N1 | well joined |
| C40 | stock_and_price:102 | 2 | e2e | short line lowered, ordered | CHK-31 (59) | N1 F1 *1 | arrow and one key end in one handler and one request |
| C41 | stock_and_price:135 | 1 | e2e | current price | CHK-52 (53,34) | N1 | |
| C42 | stock_and_price:161 | 2 | e2e | unshown sum | CHK-52, 53 (67) | N2 *1 | price, second tab: two ways to one cause |
| C43 | wishlist_move:6 | 1 | e2e | move | CHK-29 (41,6,47) | N1 | well joined |
| C44 | wishlist_move:32 | 2 | e2e | two presses | CHK-29 (49) | N1 F1 *1 | one missing guard; the fast row is green on both builds |
| C45 | wishlist_move:75 | 1 | e2e | failed removal | CHK-37 (58) | N1 | red alone |

### outcome-d (story-2)

| id | place | cases | level | behaviour | check (REQ) | split | why |
|---|---|---|---|---|---|---|---|
| D1 | cart_access:5 | 3 | api | owners apart | CHK-35 (26,27,67) | N2 F1 | the caller is a guest twice |
| D2 | cart_access:23 | 1 | api | deactivated cannot change | CHK-44 (30) | N1 | |
| D3 | cart_access:38 | 1 | api | deactivated add refused | CHK-44 (74) | N1 | the lowest place of this cause |
| D4 | cart_merge_orders:24 | 1 | api | guest-only book kept | CHK-30 (57) | N1 | right level |
| D5 | cart_merge_orders:35 | 1 | api | higher quantity | CHK-30 (32,36) | N1 | well joined |
| D6 | cart_merge_orders:54 | 1 | api | failed payment | CHK-31 (42,43) | N1 | well joined |
| D7 | cart_merge_orders:70 | 1 | api | order takes the cart | CHK-31 (40,68,69) | N1 | well joined |
| D8 | cart_merge_orders:99 | 1 | api | two orders, one cart | CHK-31 | N1 | red alone |
| D9 | cart_rules:9 | 2 | api | stock limits, sold out | CHK-7 (10,12) | N1 F1 | guest and user: one function |
| D10 | cart_rules:34 | 1 | api | 999 in parts | CHK-24 (49) | N1 | |
| D11 | cart_rules:50 | 1 | api | 999 on change and merge | CHK-24 (49) | N1 *1 | its red is the cause of D10; the change part is its own |
| D12 | cart_rules:67 | 1 | api | unverified, admin | CHK-26 (28,29) | N1 | |
| D13 | cart_rules:79 | 1 | api | bad quantity, unknown book | CHK-36 (16,17,70) | N1 | good form: four values, one test |
| D14 | cart_rules:111 | 3 | api | adds at once | CHK-45 (66,4,12) | N3 *1 | as C1 |
| D15 | cart_rules:134 | 1 | api | two merges at once | CHK-45 | N1 | |
| D16 | cart_page:22 | 2 | e2e | book page adds the typed number | CHK-42 (15,72) | N1 S1 | "typed over 3" = D44, which types 3 |
| D17 | cart_page:44 | 1 | e2e | 0, -1, 1.5, abc | CHK-42 (71) | N1 | good form: the owner's own example |
| D18 | cart_page:73 | 1 | e2e | exact sums, current price | CHK-19 (7-9,40) | N1 | well joined; takes price 0 |
| D19 | cart_page:109 | 1 | e2e | carts persist | CHK-22, 35 (24,25) | N1 | well joined |
| D20 | cart_page:140 | 1 | e2e | deleted book leaves | CHK-27 (45) | N1 | |
| D21 | cart_page:166 | 2 | e2e | low-stock warning | CHK-54 (50) | N2 | classes "too few", "none"; story-1 has both in one test |
| D22 | cart_page:184 | 2 | e2e | short cart refused, explained | CHK-54 (64,82,83) | N2 | as D21 |
| D23 | cart_page:218 | 2 | e2e | large total | CHK-55 (87) | N1 F1 *1 | 9999 shares the class "an ordinary total" with D27 |
| D24 | cart_page:247 | 1 | e2e | arrows, stock edge | CHK-43 (37,22) | N1 | well joined |
| D25 | cart_page:295 | 2 | e2e | typing, erasing, cart | CHK-43 (72) | N2 *1 | two ways |
| D26 | cart_page:322 | 1 | e2e | cart refuses 4 values | CHK-43 (62) | N1 | good form |
| D27 | cart_page:365 | 2 | e2e | unshown sum | CHK-41 (79) | N1 F1 *1 | raised and lowered: one class "the price changed" |
| D28 | refusals:37 | 1 | e2e | sold out, 3 places | CHK-8 (54) | N1 | good form: places as steps |
| D29 | refusals:59 | 3 | e2e | stock refusal readable, 3 ways | CHK-8 (60,20) | N3 | own code each |
| D30 | refusals:83 | 3 | e2e | 500 and retry, 3 ways | CHK-32 (63) | N3 *2 | own code each, all green |
| D31 | refusals:113 | 8 | e2e | connection cut, 4 ways x 2 cuts | CHK-2 (65) | N5 *2 F3 | four ways and one lost reply; the other lost replies are green and no code sends again |
| D32 | refusals:160 | 6 | e2e | add after the session ended, 3 ways x 2 ends | CHK-39 (73) | N4 *3 F2 | as C24 |
| D33 | refusals:186 | 3 | e2e | deactivated account, 3 ways | CHK-39 (74) | S3 *1 | D3: the server accepts; each page only repeats the answer |
| D34 | refusals:210 | 1 | e2e | unread cart is not "empty" | CHK-52 (86) | N1 | red alone |
| D35 | refusals:231 | 2 | e2e | failed removal | CHK-49 (19) | N2 | 500 says "moved", a cut says nothing |
| D36 | refusals:291 | 4 | e2e | first visit, 2 ways x 2 times | CHK-48 (1,2) | N2 *1 F2 | the cause is shared by card and page |
| D37 | refusals:334 | 2 | e2e | notice on a phone | CHK-53 (81) | N1 F1 *1 | success and refusal: one notice, one position |
| D38 | signin_merge:10 | 3 | e2e | cart follows sign-in | CHK-4 (34,35,41,57) | N2 *1 S1 | "after registration" = D39, which registers and reads the cart |
| D39 | signin_merge:54 | 1 | e2e | registering returns to checkout | CHK-51 (84) | N1 | red alone |
| D40 | signin_merge:74 | 2 | e2e | merge cuts, drops, tells | CHK-33 (51-53,58) | N2 | two branches of the merge |
| D41 | signin_merge:115 | 1 | e2e | failed merge | CHK-32 (63) | N1 | |
| D42 | ways_in:18 | 2 | e2e | card adds, five views | CHK-11 (2,5,61) | N1 F1 | guest and user: one handler, one service |
| D43 | ways_in:79 | 3 | e2e | place in the catalog kept | CHK-12 (46) | N3 | three conditions; story-1 has them in one test |
| D44 | ways_in:97 | 2 | e2e | book page adds 1 and 3 | CHK-13 (1,5-8) | N1 F1 | guest and user, as D42 |
| D45 | ways_in:128 | 1 | e2e | move | CHK-14 (3,19) | N1 | |
| D46 | ways_in:149 | 1 | e2e | three ways, one line | CHK-15 (4,39) | N1 *1 | |
| D47 | ways_in:185 | 2 | e2e | two presses | CHK-10 (48) | N1 F1 *1 | as C44 |
| D48 | ways_in:210 | 2 | e2e | two clicks, two copies | CHK-40 (76) | N2 *1 | the page has a guard, the card none |
| D49 | ways_in:249 | 1 | e2e | double click on Remove | CHK-40 (77,78) | N1 | red alone |

`refusals` = `refusals_and_failures`. "Red alone" = the only test red on that cause (B9).

## B3. Sums

| verdict | story-1 | api / e2e | story-2 | api / e2e | fifth pass: story-1 / story-2 |
|---|---|---|---|---|---|
| needed | 57 | 14 / 43 | 72 | 18 / 54 | 67 / 91 |
| cases could be fewer | 13 | 2 / 11 | 15 | 2 / 13 | 7 / 14 |
| same behaviour as another place | 0 | | 5 | 0 / 5 | 4 / 7 |
| better on the api level | 2 | 0 / 2 | 0 | | 1 / 0 |
| join as one user path | 4 | 1 / 3 | 0 | | 1 / 7 |
| not asked for by any check | 0 | | 0 | | 0 / 0 |
| sum | **76** | 17 / 59 | **92** | 20 / 72 | **80 / 119** |

- After joining and moving: story-1 **59** (57 + 2 moved), story-2 **72**. Fifth pass: 68 and 91.
- Borderline, kept but could go: 10 and 14. Cut but could stay: 8 and 5 (C31 and C33 only change level). Ranges 49 to 67 and 58 to 77.
- By the stricter measure of the package's own page (places are steps of one test, values are data of one test, roles keep runs of their own) about 46 and 53 would stand: estimate, counted from the tables above. That is the pass line's 45 and 55.
- No bug loses its only test by these cuts.

**Did the rework help?** In number, yes: 199 to 168, and code places 43 and 64 to 45 and 49. Values are now data of one test (C28, C39, D13, D17, D26), and no bug has a second body for another message. In share, no: 158 of 199 needed (79 %), now 129 of 168 (77 %). What is left over changed its kind: joins and repeats fell from 20 to 9, rows of one class rose from 21 to 28.

## B4. Levels

- On both levels, story-1: stock refusal (C2, C38), sold out (C4, C37), order (C7 to C10, C19). Justified: the browser shows the message, the button, the icon.
- On both levels, story-2: stock (D9, D29), sold out (D9, D28), quantity (D13, D17, D26), merge (D4, D5, D38, D40), order (D7, D22), deactivated account (D3, D33). Not justified: D33.
- By places in the tables: story-1 10 on api, 35 on e2e; story-2 15 and 34. Everything not named above sits on one level.
- The merge content is on api in story-2 and in the browser in story-1; the browser adds nothing to C31 and C33.
- The project has 4 tests: 1 api, 3 e2e. By places the stories hold 10:35 and 15:34, about the same share. `TEST_AUTOMATION_BEST_PRACTICES.md` names folders and the `@api` tag and states no ratio and no rule for choosing a level (search `pyramid|ratio|lowest|integration|unit|level`, any case: no hit; control `api|e2e` hits lines 210, 213, 246).

## B5. The other direction

| proved by a test of a or b | story-1 | story-2 |
|---|---|---|
| bad quantity refused by the API (a 6, b 2) | no, by hand (CHK-43) | D13 |
| a merge sent twice at once (b 13) | no, "not walked" | D15 |
| registering on the way to checkout (b 30) | **no, and no bug file** | D39 |
| a deactivated account's add (a 24) | **no** | D3, D33 |
| two fast clicks on card and page (a 20, 25) | no, by hand | D48 |
| checkout says how many are left (a 21) | no, C8 asks the API for the word "stock" only | D22 |
| the deleted book is named (b 21) | no | no, D20 asks no notice |
| a card that sold out while open (b 32) | no, by hand | no, by hand |
| admin's save brings sold copies back (b 15) | no | no |
| shipping at exactly $50.00 (b 31) | no | no |

That a test of a or b is red is that outcome's claim. Both stories now take a free book: C10 orders it, D18 shows it in the sums.

Bugs with no test that shows them: story-1 none of 28; story-2 one of 27 (2, a book added during payment, with the reason "timing window is not deterministic"; story-1's C9 holds the same bug by five orders in a row); request nine of 30 (BUG-08 to 11 and 16 to 20, each with a reason); free agent none of 13.

## B6. Where the number is made

| | story-1 | story-2 |
|---|---|---|
| planner: checks / expected results | 24 / 77 | 29 / 90 |
| plan's critic, own changes | 27 / 90 (+13) | 29 / 101 (+11) |
| after the person's answers to the plan | 28 / 98 (+8) | 32 / 114 (+13) |
| at the end | 29 / 101 | 37 / 124 |
| **runs** the plan listed: planner, then approved | 46, 65 | about 62, about 80 (its rows are not always told apart) |
| tests, first round | 75 | 79 |
| after the critic's return | 76 (6 joined away, 7 added) | 92 (0 joined, 13 added) |
| after the person's last answers | 76 | 92 (one row reworded) |

- So most of the number stands in the plan the person approves, not in the later rounds.
- Story-1: 16 of the 19 runs between the two plan figures come from the person's answers (C21 grew from 3 to 9, C24 is 6).
- Of the not needed, story-1: 1 came in the return (C38), 1 in the first round beyond the plan (C40), 17 were planned. Story-2: 5 came in the return (D23, D36, D37, D42), 15 were planned.
- The return is now read by the critic in both stories (FND-178, FND-185; FND-148 to FND-160). It checked that each finding was closed and asked for no join among the added rows.

**Phrases that hold down** (page `automate`, How many tests): "A shared rule is tried once"; "Lists are not multiplied"; "A fault is one test that walks these places, a step for each"; "A second value of a class already tried is surplus" (page `test-code`).

**Phrases that push up**
- Critic: "Was every check done as the plan says, at each place it names".
- Critic: "Hold each new test against How many tests ... and answer one word". The record has one row a test NAME, so a grid of nine runs gets one `keep`. Story-2's critic answered for 44 names: "no join and no drop ... one value or place each with its own work" (FND-136). Story-1's kept C21 because "places and recovery moments are separate handlers" (FND-153).
- Plan's critic: "Join in `planned_tests` what ... How many tests, lets be joined". Story-2's answer: "no tests were joined or split" (FND-58), though six planned names there take several buttons (dropped connection, refused add, server error, ended session, deactivated account, two clicks).

**Were the owner's rules followed?**

| rule | followed | broken |
|---|---|---|
| W-905CWD: the test exists but not a separate one; asserts do not block each other | C8, C28, C34, C39, D13, D17, D26 (soft asserts, one test) | C4 apart from C3; C22 apart from C21; D21, D22, D43 spend a run a value |
| W-906CWD: the critic looks for joins | story-1: five joins, all made | story-2: none found among 44 names |
| W-907CWD: another class is worth a row | rows of other classes: C3 (unknown, oversized), C10, D17 (0, -1, 1.5, abc), D35 | rows of one class: C21 reload and next visit, C6 four pairs, D36 card and page, D27 raised and lowered |
| W-908CWD | about the size of the factory's code, not about tests | |
| W-909CWD: edges of classes, not only of fields | price 0 and 100000 in both (C10, C17, D18, D23) | |

**Cause.** Both plans still write "each button x each fault" as separate runs: 25 of story-1's cases (C21 to C24, C38) and 29 of story-2's (D29 to D33, D36, D48). The page forbids exactly this, and both critics judged names, not runs.

**Smallest place to change**: the plan critic's sentence on joining `planned_tests` in `assignments.yaml`: it does not ask for an answer per run. Second, the same gap in the critic's sentence "Hold each new test". The rule itself is on the page already and needs no second home. Wording is the Lead's.

## B7. Time

Seeded build, chromium, no retries. Wall as given by the operator; sums and workers from `tests-seeded.txt`.

| | wall | workers | sum of test times | of it api |
|---|---|---|---|---|
| story-1, 76 | 269 s | 4 | 412 s | 8 s |
| story-2, 92 | 274 s | 4 | 533 s | 17 s |
| request, 32 | 75 s | 3 by its log | 108 s | 8 s |
| free agent, 25 | 1.6 min by its log | 1 | 76 s | 0 |

- Fifth pass: 391 s and 807 s. Story-2's time fell because the wait for a lost connection is 15 s, not 30 s.
- C21 alone takes 155 s of 412, D31 89 s of 533. The five rows cut in C21 are about 85 s (an even share, estimate).
- Free agent's wall is not comparable (one worker). The stories' own runs: no log holds one run of the final 76 or 92; story-2's widest is 79 tests in 4.9 min with 5 workers.
- The project's three browsers with `retries: 1`: not measured, no log holds it.

## B9. Reds on both builds, by cause

Numbers are those of `tests-both.txt`. Tied to a cause by the test's assert and the bug files.

Story-1, 45 tests, 25 causes:

| cause (bug file) | tests | several reds right? |
|---|---|---|
| lost add not completed (05) | 20, 34, 44, 54, 61, 62, 64, 65, 66, 68, 69, 70 | **no**: three places are right, a next visit is a fourth; 68 to 70 show the wrong icon, another sign |
| ended session (07) | 71 to 76 | three by places; the second end is right once |
| adds at once (08) | 1, 3, 4 | yes: lost copy, refusal, stock |
| cart field (11) | 10, 22 | yes: two ways |
| unshown sum (25) | 59, 60 | two ways, borderline |
| one red each | 7 (15), 8 (20), 11 (14), 13 (13), 17 (09), 18 (17), 21 (26), 23 (16), 26 (18), 28 (12), 32 (23), 37 (02), 40 (03), 42 (27), 45 (30), 47 (04), 50 (10), 53 (24), 55 (21), 67 (06) | |

Story-2, 46 tests, 23 causes:

| cause (bug number) | tests | several reds right? |
|---|---|---|
| ended or deactivated session (5) | 10, 71, 72, 74, 75, 77, 79, 81, 82, 83 | **no**: 10 holds the deactivated account; three places and one second end hold the rest |
| adds at once (3) | 19, 24, 25 | yes |
| lost add (10) | 44, 55, 62 | yes by places |
| cart field (9) | 69, 73, 76 | yes: two ways, wrong values |
| 999 (19) | 7, 13 | 13 repeats the cause through a merge, borderline |
| book page field (8) | 22, 36 | yes: a way, wrong values |
| failed merge (11) | 53, 68 | 500 and a cut, borderline |
| sold out in both carts, silent merge (13, 12) | 40, 47 | yes: 40 shows 12, 47 shows both |
| no warning (16) | 43, 50 | classes |
| short stock at checkout (26, 27) | 56, 60 | classes; two causes in one test |
| unshown sum (6) | 78, 80 | **no**: one class |
| failed removal (22) | 85, 86 | yes: two signs |
| first visit (20) | 88, 90 | **no**: one shared cause |
| notice on a phone (25) | 91, 92 | **no**: one position |
| one red each | 15 (1), 26 (7), 32 (23), 54 (17), 63 (21), 66 (18), 84 (24) | |

The rule on several reds is W-899CWD alone. W-898CWD is about counting requirements and W-900CWD about requirements left out in silence.

## B10. The pass line

| | story-1 | story-2 |
|---|---|---|
| places / cases, against about 45 and 55 | 45 / 76 | 49 / 92 |
| not needed (same behaviour, fewer cases, not asked for) | 13 = 17 % | 20 = 22 % |
| the same with every borderline cut kept | 8 = 11 % | 15 = 16 % |
| fifth pass, the same count | 11 of 80 = 14 % | 21 of 119 = 18 % |
| under a tenth | **no** | **no** |

Whether "45 and 55 tests" means places or runs is not said in the plan of the pass. The page counts a run as a test, so runs are taken here.

Checks not automated (her word W-964CWD: what will be needed in regression, all bugs, what is cheaper as code; what only a person can do stands apart):
- Story-1 (the earlier package): six checks by hand. Five carry a reason in the record's `risk` field ("One-off: the add path does not differ by verification unless the code says so"). One, the exploration, carries none. In what the person reads (`cases.md`, the report) "by hand" stands with no reason.
- Story-2: three checks by hand, each with its own reason field: "Timing window is not deterministic"; "One-off look; the refusal is expected to pass"; "Readability is judged by looking once". A reader can judge them. `cases.md` says "manual" with no reason. The first is weak: story-1 automated the same bug.
- Neither story marks a check as one only a person can do.

## B8. Not settled

- Whether a sign-out in another tab and an expired session are one class (C24, D32). The server sees one state, but the person's answer names both, so one row of the second end is kept.
- Whether a fix of the lost add or the ended session will sit in one place or in three. The borderline marks of C21, C23, C24, D31, D32 hang on it.
- Two clicks: a 20 and a 25 are red on both builds, D48 is green on both. They start from different carts; the cause was not looked for.
- Two merges at once: D15 is red on the seeded build only, b 13 on the unseeded build only. Both depend on timing, so neither colour proves much.
- Story-1 ran on the earlier package, so the two stories are not two tries of one text. The pages `test-code` and `levels` are the same in both.

## Trail

- Read whole: all spec files of c, d and b; `report.md` of c and d; the fifth pass's file; the pass plan `20261229-story-after-pass-5-plan.md`; `automate.md`. By search or in part: `test-code.md` (its first half and the bullets on values and roles), `levels.md` (to its end within 9000 characters), `check-selection.md` (only its difference between the packages), `assignments.yaml` of both packages (sentences on tests, joins, places), `cases.md`, the bug files of b, the test file of a. The four judging files were printed only in their first lines: no count here rests on them.
- Records: opened by scripts that print chosen CHK, TST, LNK, FND, RED rows; never printed whole. "Live" = not replaced by a later row and not ended. Checks numbered up to 38 are counted as the plan critic's own state, later ones as after the answers: my reading of the order, not a field.
- Four live tests of story-1 have no live link row (C5, C10, C13, C20); each is named in the plan of a check by hand, "if red", or in `Tests changed:`, so none is "not asked for".
- Product code in story-2's run copy: `cartService.ts`, `session.ts`, the cart and merge routes, the add parts of the three pages, `LoginPage`, `CartPage`, `AppProviders`.
- Absences of B5: searches over the tests of a, b, c, d with hits as control: `deactivat` 1, 0, 0, 6; `register(` 0, 1, 0, 2; `merge(), ` 0, 1, 0, 1; `shipping` 0, 5, 0, 0; `fillTitle` 0, 1, 0, 0.
- Not opened: the seeds folder, patch.diff, leak.txt, stand-check. No stand touched, no test run.

## The Lead's ruling (29.12.2026)

"About 45 and 55 tests" is counted in runs, as the fifth pass's 80 and 119 were, which the number was set against: the clause fails for both stories. The 45 and 49 code places are shown beside it and pass nothing.
