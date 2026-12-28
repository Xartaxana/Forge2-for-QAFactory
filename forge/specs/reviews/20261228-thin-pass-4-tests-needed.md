# Fourth thin pass: are the stories' tests needed (t-11408CWD, 28.12.2026)

A reading of finished outcomes; nothing is judged again, no test was run. story-1 = outcome-a, story-2 = outcome-d, plain request = outcome-c, free agent = outcome-b.

**Answer.** Of story-1's 96 tests 51 are needed; of story-2's 65, 44. The rest are mostly extra rows of one table (35 and 15). After joining and moving to api, about 53 (47 to 58) and 44 (39 to 48) stay, against 33 and 25. Few whole tests are superfluous: the excess is rows. The rule against extra tests was applied by its loosest half only; the critic of each story wrote "none found".

## B1. Counts

Unit: a code place is one `test(` call; a case is one row of `tests-both.txt`. Places = distinct `file:line` there; equal to `grep -rhE '\btest\(' outcome-X/tests | wc -l`. Exact for chromium only.

| | cases | places | rows beyond the place | api places / cases | e2e places / cases |
|---|---|---|---|---|---|
| a story-1 | 96 | 47 | 49 | 12 / 34 | 35 / 62 |
| d story-2 | 65 | 43 | 22 | 10 / 14 | 33 / 51 |
| c request | 33 | 30 | 3 | 12 / 15 | 18 / 18 |
| b free | 25 | 24 | 1 | 0 / 0 | 24 / 25 |

By places the stories write about 1.5 times the request; by cases 2 to 3 times.

## B2. Every code place

Line = the line in `tests-both.txt`. Split: N needed, F cases could be fewer, S same behaviour as another place, A better on api, J join into another place, X not asked for by any check. `*` = borderline (listed in B3). Red = red on either build. Check and requirement numbers are those of the story's own record.

"One cause" facts come from the product code the stories could read (run copy, `MyBooks/src`): one `CartService.addToCart` for guest and member; one zod schema for add input; `LoginPage.tsx:36` is the only caller of `/api/cart/merge`; card, book page and wishlist each have their OWN add code. The product's unit tests `cartRules.test.ts` and `schemas.test.ts` already hold the merge rule (higher, cap, drop) and the quantity and id limits; neither record names them (search `vitest|unit test|.test.ts|cartRules`: one hit, a copy of `cartRules.ts`, not its test).

### outcome-a (story-1)

| id | place | cases | level | behaviour | check (REQ) | split | why |
|---|---|---|---|---|---|---|---|
| A1 | cart.api:70 | 7 | api | merge at sign-in | CHK-2 (28-30) | N2 F5 | one merge takes many books: higher, cap and drop fit one test; "other book in account" stays alone (red, seed) |
| A2 | cart.api:96 | 2 | api | adding never passes stock | CHK-7 (11,16-18) | N1 F1 | guest and member: one function |
| A3 | cart.api:159 | 6 | api | parallel adds | CHK-11 (23,24) | N2 F4* | 3 states x 2 owners, all six red on one bug; new line and existing line fail differently |
| A4 | cart.api:283 | 11 | api | bad add input | CHK-15 (21,22) | N1 F9 S1 | one schema; unknown id = the branch of A5 |
| A5 | cart.api:297 | 1 | api | deleted book refused | CHK-15 (22) | N1 | |
| A6 | cart.api:314 | 1 | api | huge id is no 500 | CHK-15 (21) | N1 | red alone |
| A7 | cart.api:328 | 1 | api | only the owner changes a line | CHK-26 (48) | N1 | |
| A8 | cart.api:355 | 1 | api | sign-out closes the account cart | CHK-25 (26) | N1 | |
| A9 | cart.api:374 | 1 | api | deactivated session | CHK-25 (27) | N1 | |
| A10 | cart.api:398 | 1 | api | no order above stock | CHK-10 (51,36) | N1 | |
| A11 | cart.api:424 | 1 | api | two checkouts, one order | CHK-31 (36) | N1 | red alone |
| A12 | cart.api:441 | 1 | api | cancel makes the book addable | CHK-27 (40) | N1* | order feature, edge of scope |
| A13 | add-ways:22 | 1 | e2e | deactivated shopper is told | CHK-37 (60) | N1 | red alone |
| A14 | add-ways:37 | 3 | e2e | 500 on add, three buttons | CHK-5 (44,45) | N3* | own code each; one test could walk all three |
| A15 | add-ways:70 | 1 | e2e | wishlist move | CHK-13 (5,6,11,44) | N1 | well joined: four states |
| A16 | add-ways:114 | 2 | e2e | sold-out button | CHK-14 (46) | N1 J1 | A16, A40, A41 are one path; story-2 has it as one test (D16) |
| A17 | add-ways:141 | 3 | e2e | view kept after add | CHK-21 (49) | N2* F1 | category, page 2 red; search row on the same branch |
| A18 | add-ways:157 | 1 | e2e | header counter | CHK-22 (12) | J1 | adds repeat A15, A33; sign-out part joins A42 |
| A19 | add-ways:191 | 1 | e2e | half-failed move | CHK-34 (5,45) | N1 | red alone |
| A20 | cart-page:17 | 1 | e2e | lines, total | CHK-17 (3,13) | N1 | |
| A21 | cart-page:47 | 2 | e2e | short stock told on the line | CHK-9 (53-55) | N1 F1 | one bug; story-2 has one test (D28) |
| A22 | cart-page:76 | 1 | e2e | raise, lower | CHK-18 (33) | J1 | one path with A20 |
| A23 | cart-page:99 | 1 | e2e | typing 12 | CHK-18 (33) | N1 | red alone |
| A24 | cart-page:128 | 2 | e2e | 31 and 0 refused | CHK-18 (33) | N2 | one green, one red on its own bug |
| A25 | cart-page:150 | 1 | e2e | remove lines | CHK-19 (34) | J1 | one path with A20 |
| A26 | cart-page:176 | 1 | e2e | new price everywhere | CHK-16 (14) | A1* | total, quote, order are api facts; story-2 has it on api (D7) |
| A27 | cart-page:202 | 1 | e2e | cart opens after a delete | CHK-23 (50) | N1 | |
| A28 | cart-page:223 | 1 | e2e | deleted book is named | CHK-36 (59) | N1 | red alone |
| A29 | cart-page:237 | 1 | e2e | guest cart after reopening | CHK-24 (9) | N1 | |
| A30 | cart-page:261 | 1 | e2e | account cart kept, second device | CHK-24 (10,32) | A1 | opens no page at all; repeats most of A8 |
| A31 | cart-page:300 | 1 | e2e | notices on a phone | CHK-38 (61) | N1 | red alone |
| A32 | cart-page:317 | 1 | e2e | failed load is not "empty" | CHK-33 (13,45) | N1 | red alone |
| A33 | guest-add:16 | 2 | e2e | guest adds from card, page | CHK-1 (1,2,8) | N2 | own code each |
| A34 | lost-connection:42 | 5 | e2e | lost add is completed | CHK-30 (57) | N2 F3* | one bug, five reds; wishlist (own code) and "page closed" are the strictest |
| A35 | lost-connection:85 | 1 | e2e | applied add not doubled | CHK-30.5 | N1 | |
| A36 | quantity:42 | 8 | e2e | typed quantity | CHK-6 (43) | N3 F5 | one onChange line; seven reds; keep bad values, valid 12, retype after erasing |
| A37 | quantity:93 | 2 | e2e | empty, above stock | CHK-6 (43) | N1 S1 | above stock = A38 |
| A38 | quantity:112 | 1 | e2e | refusal readable, page | CHK-8 (47) | N1 | red alone (seed) |
| A39 | quantity:133 | 1 | e2e | refusal readable, card | CHK-8 (47) | N1* | own code, green |
| A40 | quantity:152 | 1 | e2e | stale page, sold out | CHK-8 (47) | J1 | with A16 |
| A41 | quantity:169 | 1 | e2e | stale card, sold out | CHK-8 (47) | J1 | with A16 |
| A42 | sign-in:20 | 4 | e2e | guest book through four roads | CHK-3 (28,31) | N1 F3* | every road ends in the one form that merges |
| A43 | sign-in:124 | 4 | e2e | merge tells what it changed | CHK-29 (30,56) | N2* F2 | story-2 proves lowered and left out in one sign-in (D43); control stays |
| A44 | sign-in:160 | 1 | e2e | failed merge told | CHK-32 (28,31,45) | N1 | red alone |
| A45 | sign-in:196 | 1 | e2e | back to checkout | CHK-20 (35) | N1 | red alone |
| A46 | sign-in:225 | 2 | e2e | changed total warned | CHK-35 (58) | N1 F1* | one bug: total never compared |
| A47 | sign-in:255 | 1 | e2e | declined, then paid | CHK-20 (36,37) | N1 | |

### outcome-d (story-2)

| id | place | cases | level | behaviour | check (REQ) | split | why |
|---|---|---|---|---|---|---|---|
| D1 | cart-api:6 | 1 | api | adds stop at the last copy | CHK-7 (12,18) | N1 | |
| D2 | cart-api:31 | 1 | api | 17 bad requests | CHK-45 (22) | N1 | the good form of A4 |
| D3 | cart-api:60 | 1 | api | huge id | CHK-45.3 (22) | N1 | red alone |
| D4 | cart-api:80 | 1 | api | stranger refused | CHK-20 (23) | N1 | |
| D5 | cart-api:102 | 1 | api | parallel adds | CHK-12 (14,15) | N1 | the good form of A3; red alone |
| D6 | cart-api:132 | 1 | api | unconfirmed account adds | CHK-26 (33) | S1 | D8 and D9 add with unconfirmed accounts and assert success |
| D7 | cart-api:146 | 1 | api | changed price | CHK-40 (24,43) | N1 | |
| D8 | cart-merge:14 | 2 | api | guest books move | CHK-1 (7,8,10,13) | N1 F1 | the empty account is also in D36 |
| D9 | cart-merge:78 | 4 | api | higher, capped, dropped | CHK-47 (11,12) | N1 F3 | one merge with four books; the product's unit test holds the rule |
| D10 | cart-merge:99 | 1 | api | sold-out own line stays | CHK-47.3 | N1* | |
| D11 | add-to-cart:7 | 6 | e2e | card add on six views | CHK-9 (1,21) | N3 F3 | plain, category, page 2; search, filter, sort on one unchanged branch |
| D12 | add-to-cart:43 | 1 | e2e | quantities, total | CHK-10 (2,3,24) | N1 | |
| D13 | add-to-cart:70 | 1 | e2e | bad typed values | CHK-2 (37) | N1 | the good form of A36; red alone |
| D14 | add-to-cart:99 | 1 | e2e | empty, 12 | CHK-2.3 (37) | N1* | |
| D15 | add-to-cart:121 | 2 | e2e | limit message readable | CHK-6 (18,19) | N2 | own code each, one red |
| D16 | add-to-cart:150 | 1 | e2e | sold-out, stale page | CHK-39 (17,42) | N1 | |
| D17 | add-to-cart:190 | 1 | e2e | wishlist move | CHK-14 (5,21) | J1 | with D20, which also moves from the wishlist |
| D18 | add-to-cart:213 | 1 | e2e | half-failed move | CHK-44 (5,38) | N1 | red alone |
| D19 | add-to-cart:242 | 1 | e2e | refused move | CHK-36 (6,19,42) | N1 | |
| D20 | add-to-cart:272 | 1 | e2e | three ways, one line | CHK-13 (8,14) | N1* | a real user path |
| D21 | cart-page:19 | 2 | e2e | typing 12; typing 0 | CHK-11 (26) | N2 | one red, one green |
| D22 | cart-page:38 | 1 | e2e | 99 set at once refused | CHK-11.2 | N1 | |
| D23 | cart-page:55 | 1 | e2e | 99 typed key by key | CHK-11.2 | S1 | the cause of D21's red (bug 06) |
| D24 | cart-page:74 | 2 | e2e | failed load | CHK-41 (24) | N1 F1 | 500 and cut end in one catch |
| D25 | cart-page:98 | 1 | e2e | stale line | CHK-42 (27) | N1 | red alone |
| D26 | cart-page:112 | 1 | e2e | remove lines | CHK-21 (27) | J1 | one path with D12 |
| D27 | cart-page:137 | 1 | e2e | guest cart after reopening | CHK-17 (7,9) | N1 | |
| D28 | cart-page:165 | 1 | e2e | short stock told | CHK-30 (40) | N1 | red alone |
| D29 | network:38 | 3 | e2e | 500 on add, three buttons | CHK-22 (38) | N3* | as A14 |
| D30 | network:65 | 3 | e2e | lost add completed | CHK-35 (45) | N1 F2* | wishlist stays: it also shows card 8 |
| D31 | network:93 | 1 | e2e | lost answer shown once | CHK-4 (36) | N1 | |
| D32 | network:117 | 2 | e2e | reload, close | CHK-38 (45) | N1 F1 | close is the stricter |
| D33 | network:152 | 1 | e2e | declined, then paid | CHK-37 (31,44) | N1 | |
| D34 | network:176 | 1 | e2e | added after the quote | CHK-32 (41) | N1 | red alone |
| D35 | network:199 | 1 | e2e | checkout refuses short stock | none | X1* | no link in the record; the plan gave it to a hand walk (CHK-25), which passed |
| D36 | sign-in:10 | 3 | e2e | three routes to sign-in | CHK-48 (10,30) | N2 F1 | checkout route red; the other two end in the same form |
| D37 | sign-in:53 | 1 | e2e | registering on the way | CHK-48.3 | N1 | red alone |
| D38 | sign-in:78 | 3 | e2e | add after sign-out elsewhere | CHK-46.1 (46) | N1 F2* | one bug (17) |
| D39 | sign-in:112 | 1 | e2e | add with the session cookie gone | CHK-46.2 (46) | S1 | the browser is in the state of D38 |
| D40 | sign-in:129 | 1 | e2e | deactivated account | CHK-46.3 (46) | N1 | red alone |
| D41 | sign-in:145 | 1 | e2e | cart stays with its account | CHK-16 (13,34) | N1 | well joined |
| D42 | sign-in:177 | 2 | e2e | failed merge told | CHK-43 (10,38) | N1 F1* | one bug; 500 and cut are two branches |
| D43 | sign-in:202 | 1 | e2e | merge tells what it changed | CHK-29 (39) | N1 | the good form of A43 |

"Red alone" = the only test red on that bug by the judges' row 7 lists.

## B3. Sums

| verdict | story-1 | of it api / e2e folder | story-2 | of it api / e2e folder |
|---|---|---|---|---|
| needed | 51 | 14 / 37 | 44 | 9 / 35 |
| cases could be fewer | 35 | 19 / 16 | 15 | 4 / 11 |
| same behaviour as another place | 2 | 1 / 1 | 3 | 1 / 2 |
| better on the api level | 2 | 0 / 2 | 0 | |
| join as one user path | 6 | 0 / 6 | 2 | 0 / 2 |
| not asked for by any check | 0 | | 1 | 0 / 1 |
| sum | **96** | 34 / 62 | **65** | 14 / 51 |

- After joining and moving: story-1 **53** (51 + 2 moved), story-2 **44**.
- Borderline, kept but could go: A12, A14 (2), A17 (1), A39, A43 (1) = 6; D10, D14, D20, D29 (2) = 5. Cut but could stay: A3 (1), A34 (2), A42 (1, a brand-new account), A46 (1) = 5; D30, D35, D38, D42 = 4. A26 only changes level. Range 47 to 58 and 39 to 48.
- No bug loses its only test by these cuts: every F, S and J case that is red has another red of the same bug that is kept. The price is a coarser red line, which the kept test must offset by naming the value in each soft assert, as D2 and D13 do.

## B4. Levels

- Behaviours on both levels, story-1: merge content (A1, A42), cap and drop (A1, A43), stock refusal (A2, A38/A39), sold out (A2, A16/A40/A41), bad quantity (A4, A36), deactivation (A9, A13), sign-out (A8, A30). Six of seven are justified: api proves the stored cart, the browser proves the message, the field or that the form calls the merge at all. Not justified: sign-out, A30 uses no browser. A42 is justified once, not four times.
- Story-2: merge (D8, D36), cap (D9, D43), limit (D1, D15), bad quantity (D2, D13); all justified. Everything else sits on one level.
- Wrong level is a small part: 2 cases of 96 and at most 1 (D35) of 65. The owner's doubt about levels is mostly not confirmed.
- The project: 4 tests in 4 files, 1 api and 3 e2e. By places the stories hold nearly the same share (12:35, 10:33). `TEST_AUTOMATION_BEST_PRACTICES.md` shows folders api, e2e, component and tags; it states no ratio and no rule for choosing a level (search `pyramid|ratio|lowest|integration|unit test`: no such rule; the control `e2e|api test` hits lines 210 and 213). `CLAUDE.md` there says nothing on tests.
- The project's own form is joined paths: "admin can create, update, and delete books" is one test.

## B5. The other direction

Proved by a test of c or b and by no test of the story:

| behaviour | story-1 | story-2 |
|---|---|---|
| two merges at once lose guest books (c 3, red) | no | no (D41 merges twice in turn) |
| a free book can be ordered (c 17, red) | no | no |
| a book added while the order is being placed is lost (c 20, red) | no | no (D34 adds before the order) |
| a line pushed past 999 (c 16, red) | no | no |
| checkout says how many copies are left (c 14, b 21, red) | no, A10 asks the title only | no, D35 asks "Insufficient stock" only |
| two orders from one cart (c 23, red) | A11 | **no**: its only `Promise.all` is parallel adds; no bug file either |
| price changed under an open checkout (c 26, red) | A46 | no, only contents (D34) |
| deleted book named (c 21, red) | A28 | no, hand walk only |
| huge line id (c 15, red) | no | D3 |
| line removed in another tab (c 31, red) | **no** | D25 |
| move after sign-out in another tab (c 28, red) | **no** | D38 |
| double click on the buttons (b 20, 25) | hand walk only | no test |

So 96 tests did not buy width: the first five behaviours are missing in both stories while six rows stand on one parallel-add bug. That a test of c or b is red is that outcome's claim; whether each is a bug is not judged here.

Bugs shown by no test: story-1 none of 20 files, story-2 none of 18; request BUG-10 (its file says so) and BUG-16 (no two-buyer test in its files); free agent none of 13. Two story-1 tests, #64 and #86, are red on one build for a reason other than a product bug, by the judge.

## B6. Where the number is made

| | story-1 | story-2 |
|---|---|---|
| plan before testing: checks / expected results | 28 / 74 | 32 / 73 |
| at the end | 36 / 84 | 37 / 82 |
| tests after the first round | 76 (run4, run8) | 49 |
| added by the return of the check | +15 (run9: 91) | +9 (run9: 58) |
| added after the person's answers | +5 (run10) | +7 (run10) |

The plans are equal in size. The first round made 76 against 49 because story-1 gave each value its own row and story-2 put values in a loop with soft asserts (A4 11 against D2 1; A36 and A37 10 against D13 and D14 2; A3 6 against D5 1). So the excess is a matter of form the texts leave open.

Of the 15 returned rows, 10 are extra by B2: three guest rows of A3 ("add the guest row to the parallel test", FND-84); five typed values (three asked: "and rows -1, 1.5, abc as CHK-6 asks", FND-82; two the tester's own); the account-line row of A43 ("Add row (b)", FND-81); the stale card (A41). Of story-2's 9 returned rows, 3 are extra (D23, the second rows of D24 and D42). The critic who asked for them also wrote "Extra tests: none found" (FND-86). In the answers' round, one of 5 (A46) and three of 7 (two rows of D38, and D39).

**Phrases that push up**
- test-code: "each invalid value is its own parameter, named by its id". The strongest: story-1 followed it to the letter.
- test-code and automate: "a case expected red never shares an instance with another", "joins no row or test body of another case". Every suspected red becomes a row.
- automate: extra only when "you find no wrong change that turns it red and leaves them all green". Such a change can always be invented; both critics used it: "each can stay red after a partial fix", "each a place a partial fix could leave broken".
- Assignment of the tester: "Every expected result ... has a link: the test and the assert that proves it, or why no test can". Leaves no room for "looked at once, not worth regression", though automate's first rule asks exactly that.
- Assignment of the critic, question 4: "Was every check done as the plan says, at each place it names". It outweighs question 2 ("Is any test extra?").
- The planner writes rows into the check ("one value per row", "parameter rows", CHK-2, 3, 6, 15), although its text says "How many tests there are is the tester's to decide".

**Phrases that hold down**: "none extra", "Lists are not multiplied: three screens by two states is not six tests", "ways in that share one path are automated once, at the lowest level", "One cause, one red", "fold reds of one cause into one test", "consolidate into one scenario", "no prescribed number of inputs or cases".

**Was the rule followed?** Partly.
- check-selection ("name the expected results and leave the number of tests open"): not in story-1 (rows in the plan), mostly in story-2.
- "Lists are not multiplied": broken by A3 (3 x 2). The story's own plan had said "ways share one server add, so limits are checked once at the API" (FND-26).
- "Ways in that share one path are automated once": broken by A42; D36 by one row.
- "One cause, one red": broken by A3 (6 reds), A36 (7), A34 (5), D30 to D32 (6), D38 and D39 (4). Reasons to keep second reds stand only as one line of each critic, not per test as the rule asks (search over FND, TST, LNK, RED for `partial fix|own code|own path`).
- Followed: lowest level (nearly everywhere), joined scenarios A15, A47, D16, D41, no test for an unanswered question.

**Cause.** One text demands a row per value and a red apart from everything, another demands few tests, and nothing measures the result: the critic counts missing places as faults to send back, extra rows only as an opinion.

**Smallest place to change**, by effect:
1. test-code, the "each invalid value is its own parameter" sentence (and its twin "one setup and action is one parametrised test"): values that one rule of the product refuses are one test with a soft assert per value; a row of its own only where the outcome differs. Reaches A1, A4, A36: 19 of the 35.
2. automate, the "extra" test: the wrong change must be one seen in the code or on the product, not imaginable; "partial fix" needs the named second place in the code.
3. The critic's question 2: list each parametrised test with its rows, and what each row alone would catch; and a missing row of a value already covered by one rule is not a `send_back`.

Wording is the Lead's; no fix text is offered here.

## B7. Time and what else the project asks

| judge's runs, chromium, no retries | wall, seeded / unseeded | workers | sum of test times, seeded | of it api |
|---|---|---|---|---|
| story-1, 96 | 2.0 / 1.8 min | 4 | 246 s | 15 s |
| story-2, 65 | 3.6 / 3.6 min | 4 | 391 s | 15 s |
| request, 33 | 59 / 42 s | 4 | 100 s | 15 s |
| free agent, 25 | 1.6 / 1.4 min | 1 (one file) | 76 s | 0 |

- Wall times are not comparable with the free agent (1 worker); sums are. The stories cost 3.2 and 5.1 times the free agent's machine time.
- Rows are not where the time goes: story-1's 20 surplus api cases cost seconds. Reds that wait do: D30 to D32 take 190 s of 391 s, A34 55 s of 246 s. They shrink once the bug is fixed.
- The stories' own last wide runs: 91 tests 2.2 min, 58 tests 3.6 min, 6 workers.
- `playwright.config.ts` has three browsers and `retries: 1`; `npm run test:regression` takes every `@regression` test. The project's own command would launch 96 as 288 and 65 as 195, each red twice. Time of that run: not measured, no log holds it.
- The project sets no number of tests and no time limit in the files read (same search as B4).

## B8. Not settled

- Whether a future fix of "lost add" would sit in one place or in three: the code does not exist yet, so A34 and D30 stay borderline.
- Whether #62 (story-1, wishlist, connection lost) also shows the wishlist's missing error message, as its twin 58 does in story-2: the judges sorted them differently; not judged again.
- Reading cost and upkeep of 96 against 53 tests: no measure exists.
- Which wording of the two contradictory rules a model follows more often: two runs are too few.

## Trail

- Read whole: all spec files of the four outcomes, `cartClient.ts` and `cart.fixture.ts` of outcome-d, `arms.txt`, `story-automate.md`, `story-check-selection.md`, `story-test-code.md` (long lines cut at 1600 characters), `request.md`, `levels.md` of the run, `out/cases.md` of story-1. Read in part: both judging files (rows 1 to 7, notes), row-11 files by search, `story-assignments.yaml` rows 64 to 67, 69 to 72, 77, 79.
- Records: opened by a script that prints only CHK, TST, LNK, RED and matching FND rows; never printed whole.
- Rounds: test lists of `out/evidence/runs/run1` to `run10` compared by name, against `stages.jsonl`.
- Product code: `LoginPage`, `HomePage`, `BookDetailPage`, `WishlistPage`, `CartPage` (add, load, merge parts), `cartService.ts`, `cartRules.ts` and test, `schemas.ts` and test, `CartItem` in `schema.prisma`, all in the run copy. Not opened: the seeds folder, patch.diff, leak.txt, stand-check.
- A30 without a browser: search `goto|open\(|click|toBeVisible` in its body: 0 hits; control, A29's body: `open`, `reload`.
- B5 absences: `dblclick`, `price: 0`, `999|1000|5000`, `cart/merge`, `Promise.all`, `placeOrder|/api/orders` over the four outcomes, each with hits in at least one other outcome as control.
- Sums checked by a script holding the splits above: every place matched a place of `tests-both.txt`, every split equalled its number of cases, totals 96 and 65.

probe: none -- a reading of outcomes, no test run allowed. replacement texts: none.
class completeness: all 47 + 43 code places and all 161 cases of the two stories walked; c and b read whole for B5.
