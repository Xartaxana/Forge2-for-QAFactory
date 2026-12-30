# Fifth thin pass: are the stories' tests needed (t-11528CWD, 29.12.2026)

A reading of finished outcomes; nothing is judged again, no test was run. story-1 = outcome-c, story-2 = outcome-d, plain request = outcome-b, free agent = outcome-a (the outcome of the third pass).

**Answer.** By the owner's rule (a value of another class is worth a row, W-907CWD) 67 of story-1's 80 tests and 91 of story-2's 119 are needed. The other 13 and 28 repeat, share a class, or could join another test; one is better on api. After joining and moving about 68 and 91 stay (ranges 58 to 70 and 73 to 96), against 33 and 25. So most of the size is not repeats: it is one behaviour shown at each of three buttons, and more behaviours. The rework between the passes did not raise the share of needed tests.

Verdict lines (tests are judged as evidence, not a diff):
- outcome-c: 67 needed of 80, 13 not
- outcome-d: 91 needed of 119, 28 not
- class completeness: all 43 + 64 code places and all 199 cases walked; outcomes a and b read for B5
- probe: none -- a reading of outcomes, no test run allowed
- replacement texts: none

## B1. Counts

Unit: a code place is one `test(` call; a case is one row of `tests-both.txt`. Places = distinct `file:line` in that table, counted by script. Exact for chromium only.

| | cases | places | rows beyond the place | api places / cases | e2e places / cases |
|---|---|---|---|---|---|
| c story-1 | 80 | 43 | 37 | 12 / 21 | 31 / 59 |
| d story-2 | 119 | 64 | 55 | 18 / 30 | 46 / 89 |
| b request | 33 | 33 | 0 | 9 / 9 | 24 / 24 |
| a free | 25 | 24 | 1 | 0 / 0 | 24 / 25 |

## B2. Every code place

Line = the line in `tests-both.txt`. Split: N needed, F cases could be fewer (the shared class is named), S same behaviour as another place, A better on api, J join into another place, X not asked for by any check. `*n` = n of them borderline. Check and requirement numbers are those of the story's own live record.

Facts from the product code of the run copy (`MyBooks/src`):
- One `CartService.addToCart` serves guest, member and all three buttons; the missing 999 cap is there.
- Card (`HomePage`), book page and wishlist each have their OWN add code and error handling, so each can break alone.
- `mergeGuestCart` treats an empty account cart apart. The unit test `cartRules.test.ts` already holds the arithmetic (higher, equal, cap, drop).
- `CartPage.loadCart` has one catch for a 500 and a cut; `WishlistPage.load` has two branches.

### outcome-c (story-1)

| id | place | cases | level | behaviour | check (REQ) | split | why |
|---|---|---|---|---|---|---|---|
| C1 | cart-api:19 | 2 | api | adds up to stock, no further | CHK-14 (11,12,15) | N1 F1 | guest and member: one function |
| C2 | cart-api:97 | 8 | api | bad add refused | CHK-39, 32 (24-27) | N7 S1 | five classes of quantity, sold out, unknown book; "999 over a stock of 5" = the refusal of C1 |
| C3 | cart-api:110 | 1 | api | line stops at 999 | CHK-39.5, .7 (67) | N1 | red; the lowest place of this cause |
| C4 | cart-api:127 | 1 | api | bad change refused | CHK-39.6 | N1 | good form: three values, one setup |
| C5 | cart-api:153 | 2 | api | adds at once | CHK-16.1, .2 (14) | N2 | new line and existing line fail differently |
| C6 | cart-api:172 | 1 | api | adds at once, last copy | CHK-16.3 (20) | N1 *1 | could be a row of C5 |
| C7 | cart-api:183 | 1 | api | only the owner changes a line | CHK-19 (40,48) | N1 | |
| C8 | cart-api:205 | 1 | api | deactivated session | CHK-20 (49) | N1 | |
| C9 | cart-api:221 | 1 | api | declined card keeps the cart | CHK-23 (55) | J1 | with C33; story-2 has quote, decline, order in one (D8) |
| C10 | cart-api:235 | 1 | api | unverified user cannot order | CHK-22.5 (54) | N1 *1 | edge of scope |
| C11 | cart-api:246 | 1 | api | merge caps, drops, repeats | CHK-41 (45,73) | N1 | well joined |
| C12 | cart-api:265 | 1 | api | two merges at once | CHK-41.4 | N1 | red alone |
| C13 | add-to-cart:15 | 1 | e2e | add 1 and 3 from the page | CHK-6, 5 (1,2) | N1 | |
| C14 | add-to-cart:35 | 4 | e2e | page refuses 0, -1, 1.5, abc | CHK-30 (58,63) | N4 | the owner's own example of four classes |
| C15 | add-to-cart:56 | 1 | e2e | erase and retype | CHK-5.1 (65) | N1 | another way in: gives 13, not 1 |
| C16 | add-to-cart:69 | 1 | e2e | stock refusal stays readable, page | CHK-38.1 (21) | S1 | same message, same 2 s as C22 "product page, whole stock"; both red on S-D3 |
| C17 | add-to-cart:87 | 1 | e2e | card adds its own book | CHK-7 (3) | N1 | |
| C18 | add-to-cart:102 | 2 | e2e | category, page 2 kept | CHK-8 (62) | N2 | two halves of one condition in the code |
| C19 | add-to-cart:114 | 1 | e2e | sold out, stale and fresh | CHK-32 (16,60) | N1 | well joined |
| C20 | add-to-cart:145 | 2 | e2e | wishlist move | CHK-51 (4,5) | N1 F1 | 0 or 1 already in the cart: the server's sum, held by C1 |
| C21 | add-to-cart:163 | 1 | e2e | refused move keeps the book | CHK-12 (6,21) | N1 | |
| C22 | add-to-cart:220 | 6 | e2e | one more on a full line, 3 ways x 2 limits | CHK-38 (21,26,67) | N2 *1 F2 S2 | stock: page red, card own code, wishlist = C21. 999: one = C3 *1, two more share the class "line at 999" |
| C23 | add-to-cart:242 | 3 | e2e | focus after a keyboard add | CHK-47 (79) | N3 *1 | page and wishlist lose it for different reasons; card green |
| C24 | add-to-cart:265 | 1 | e2e | 1000 typed on the page | CHK-38.3 (67) | N1 | another class, but should be a parameter of C14: same setup and action |
| C25 | add-to-cart:279 | 1 | e2e | double click moves one copy | CHK-51.4 (4) | N1 | red alone |
| C26 | add-to-cart:305 | 2 | e2e | notice covers the Cart link | CHK-48 (80) | N1 F1 *1 | the critic asked only to say whether 1280 px covers it: one look |
| C27 | cart-journeys:23 | 1 | e2e | sign-in returns to checkout | CHK-3.2 (47,50) | N1 | red alone |
| C28 | cart-journeys:47 | 2 | e2e | merge tells what it changed | CHK-42 (74) | N2 | lowered, left out: two classes |
| C29 | cart-journeys:76 | 9 | e2e | failed add, 3 ways x 3 faults | CHK-35 (69,66) | N7 *4 F2 | "answer lost" on card and page: green, no resend code exists, one class; the wishlist row is red on its own |
| C30 | cart-journeys:140 | 1 | e2e | wishlist removal fails | CHK-35.3 (5) | N1 | red alone |
| C31 | cart-journeys:164 | 1 | e2e | guest cart after reopening | CHK-26.1 (41) | N1 | |
| C32 | cart-journeys:184 | 1 | e2e | cart follows the account | CHK-26.2, 19.3 (42) | N1 | well joined |
| C33 | cart-journeys:211 | 1 | e2e | order takes price and cart | CHK-21, 22 (32,51-53) | A1 *1 | quote, order, stock are read by requests; the page adds one total, which C34 holds |
| C34 | cart-page:12 | 1 | e2e | sums, removal | CHK-18 (31-39) | N1 | |
| C35 | cart-page:34 | 1 | e2e | typing 12 | CHK-40.1 (36) | N1 | red alone |
| C36 | cart-page:58 | 3 | e2e | page refuses 0, 21, 1.5 | CHK-40.3 (72) | N3 | three classes, three outcomes: silence, a message, saved as 1 |
| C37 | cart-journeys:238 | 1 | e2e | unread cart is not "empty" | CHK-54 (84) | N1 | red alone |
| C38 | cart-journeys:257 | 2 | e2e | unshown sum | CHK-55 (85) | N2 *1 | two ways to one cause |
| C39 | cart-journeys:285 | 2 | e2e | stale tab | CHK-45 (78) | N2 | two handlers in the code |
| C40 | cart-journeys:304 | 1 | e2e | failed merge told | CHK-46 (77) | N1 | red alone |
| C41 | cart-journeys:327 | 1 | e2e | empty checkout | CHK-49 (81) | N1 | |
| C42 | cart-journeys:346 | 2 | e2e | unread wishlist | CHK-52 (83) | N2 *1 | two branches |
| C43 | cart-merge:42 | 2 | e2e | merge content by the form | CHK-28 (43,44,46) | N2 | good form: three classes in one sign-in; the empty account is its own branch |

### outcome-d (story-2)

| id | place | cases | level | behaviour | check (REQ) | split | why |
|---|---|---|---|---|---|---|---|
| D1 | cart-add:4 | 2 | api | stock limits, sold out, unknown | CHK-4 (16-19) | N1 F1 | guest and member: one function |
| D2 | cart-add:37 | 5 | api | bad quantity refused | CHK-29.1 (22) | N5 | five classes, though one setup could carry them as asserts |
| D3 | cart-add:47 | 1 | api | null or missing | CHK-29.1 (22) | J1 | second body of D2 |
| D4 | cart-add:59 | 2 | api | 1 and 999 accepted | CHK-29.1 (22) | S2 *1 | 1: D11 and many more; 999: the first add of D5 |
| D5 | cart-add:68 | 1 | api | line stops at 999 | CHK-29.2 (135) | N1 | red |
| D6 | cart-add:80 | 1 | api | bad change refused | CHK-29.3 (136) | N1 | good form: four values, one setup |
| D7 | cart-checkout:4 | 1 | api | short stock named | CHK-48.1-.3 (93,94) | N1 | red |
| D8 | cart-checkout:30 | 1 | api | quote, decline, order | CHK-49.1-.3 (50,52) | N1 | well joined |
| D9 | cart-checkout:47 | 1 | api | add during an order | CHK-49.4 | N1 | red alone |
| D10 | cart-checkout:59 | 1 | api | two orders, one cart | CHK-49.6 (154) | N1 | red alone |
| D11 | cart-concurrency:6 | 1 | api | first adds at once | CHK-33.1, .3 (111) | N1 | red |
| D12 | cart-concurrency:19 | 1 | api | adds at once, existing line | CHK-33.1 (111) | N1 | red |
| D13 | cart-concurrency:32 | 1 | api | at once, stock 3 | CHK-33.2 (112) | N1 *1 | |
| D14 | cart-concurrency:44 | 1 | api | two adds at 998 | CHK-33.4 (135) | S1 *1 | the cap of D5 and the lost copy of D12 together |
| D15 | cart-merge:43 | 6 | api | merge of one book | CHK-50.3, .4 (38,37) | N5 *1 F1 | "equal" shares the class "the account line stays" with "account higher"; all six fit one sign-in |
| D16 | cart-merge:62 | 2 | api | every guest book moves | CHK-50.1, .2 (36,117) | N1 S1 | the empty account is D17's first step |
| D17 | cart-merge:77 | 1 | api | repeated, at once | CHK-50.5 | N1 | |
| D18 | cart-ownership:3 | 1 | api | owners apart | CHK-35 (33,34,116) | N1 | |
| D19 | add-from-book-page:5 | 1 | e2e | add 1, 3, 2 more | CHK-12 (2-5) | N1 | well joined |
| D20 | add-from-book-page:33 | 1 | e2e | focus, page | CHK-51.2 (152) | N1 | red alone |
| D21 | add-from-book-page:91 | 7 | e2e | page refuses bad entries | CHK-31 (99-102) | N6 S1 | six classes; "above stock" = D28 page |
| D22 | add-from-book-page:110 | 1 | e2e | erase and retype | CHK-31.5 (102) | N1 | |
| D23 | add-from-card:7 | 3 | e2e | card adds: guest, user, admin | CHK-41, 34.4 (1,120) | N1 F2 | one handler, one service; user adds stand in D28 and D29 |
| D24 | add-from-card:43 | 2 | e2e | category, page kept | CHK-41.2 (105) | N2 | as C18 |
| D25 | add-from-card:59 | 1 | e2e | notice on a phone | CHK-41.6 (146) | N1 | red alone |
| D26 | add-from-card:81 | 1 | e2e | sold out, card and page | CHK-13 (90-92) | N1 | |
| D27 | add-from-card:96 | 1 | e2e | focus, card | CHK-51.1 (152) | N1 *1 | green, own code |
| D28 | add-refused:34 | 3 | e2e | stock refusal readable, 3 ways | CHK-32.1, .2 (108) | N2 *1 S1 | wishlist = D60 |
| D29 | add-refused:51 | 3 | e2e | 500 shown as a failure, 3 ways | CHK-32.3, 44.3 (109) | N3 *2 | own code each |
| D30 | add-refused:71 | 3 | e2e | 500 told in plain words, 3 ways | CHK-52.1-.3 (153) | J3 | same setup and action as D29: two more asserts there |
| D31 | add-refused:108 | 4 | e2e | book deleted or zeroed meanwhile | CHK-20.2, 32.4 (55,24) | N2 F2 | "deleted" on page and wishlist: how each way shows a refusal is held by D28 |
| D32 | add-refused:123 | 1 | e2e | 999 from the card | CHK-32.5 (135) | S1 *1 | cause of D5 |
| D33 | add-refused:148 | 2 | e2e | quick clicks | CHK-6 (110) | N2 *1 | page waits for its button, green |
| D34 | cart-checkout:6 | 1 | e2e | checkout lists the books | CHK-49.5 (50) | N1 | red alone |
| D35 | cart-checkout:21 | 1 | e2e | short cart on the page | CHK-48.2-.4 (94,155) | N1 | adds the endless loading to D7 |
| D36 | cart-checkout:49 | 1 | e2e | failed quote stops loading | CHK-48.5 (155) | J1 | same setup and action as D37 "quote" |
| D37 | cart-checkout:68 | 2 | e2e | plain words, quote and order | CHK-52.5, .6 (153) | N2 *2 | other places |
| D38 | cart-checkout:96 | 2 | e2e | unshown sum | CHK-49 (157) | N2 *1 | as C38 |
| D39 | cart-checkout:123 | 1 | e2e | empty checkout | CHK-49.7 (150) | N1 | |
| D40 | cart-page:6 | 1 | e2e | new quantity, amounts | CHK-30.1 (128) | N1 | |
| D41 | cart-page:21 | 1 | e2e | typing 12, 15 | CHK-30.2 (129) | N1 | red |
| D42 | cart-page:70 | 5 | e2e | field refuses | CHK-30.3, .4 (46,136) | N5 *2 | five classes; fraction and 1000 stop on D41's cause |
| D43 | cart-page:89 | 1 | e2e | removal, badge | CHK-43 (121,107) | N1 | well joined |
| D44 | cart-page:122 | 1 | e2e | current price, sums | CHK-14 (103,104) | N1 | |
| D45 | cart-page:142 | 1 | e2e | deleted book leaves | CHK-20.1 (55) | N1 | |
| D46 | cart-page:156 | 1 | e2e | plain words, cart field | CHK-52.4 (153) | N1 *1 | another place |
| D47 | cart-page:179 | 2 | e2e | stale line | CHK-43.3 (148) | N2 | two handlers |
| D48 | cart-page:198 | 4 | e2e | unread cart, wishlist x 500, cut | CHK-37 (140,141) | N3 *1 F1 | cart: 500 and cut end in one catch |
| D49 | cart-sign-in:24 | 1 | e2e | sign-in from the navigation | CHK-42.1, .2 (40) | N1 | |
| D50 | cart-sign-in:36 | 1 | e2e | sign-in asked for by checkout | CHK-42.1 (43) | N1 | asserts the return |
| D51 | cart-sign-in:52 | 1 | e2e | registering on the way | CHK-42.4 (147) | N1 | red alone |
| D52 | cart-sign-in:70 | 1 | e2e | new account keeps the books | CHK-42.3 | J1 | D51 registers and reads the same line; one more add there is all it lacks |
| D53 | cart-sign-in:94 | 2 | e2e | merge tells what it changed | CHK-50.6, .7 (131,151) | N2 | two classes |
| D54 | cart-sign-in:116 | 1 | e2e | failed merge told | CHK-50.8 | N1 | red alone |
| D55 | cart-sign-in:135 | 1 | e2e | cart hidden and back | CHK-34 (118,119) | N1 | |
| D56 | cart-sign-in:155 | 3 | e2e | add after sign-out elsewhere | CHK-36 (138,139) | N3 *2 | one cause, own code each |
| D57 | lost-connection:53 | 9 | e2e | lost add completed, 3 ways x 3 returns | CHK-28 (95-98,132-134) | N4 *2 F5 *1 | three ways and one new tab; reload x 3 and new tab x 2 share the class "the page is gone" |
| D58 | lost-connection:77 | 3 | e2e | lost answer not doubled | CHK-28.4 | N1 F2 | green; no resend code exists anywhere |
| D59 | wishlist-move:4 | 1 | e2e | move | CHK-44.1, .2 (29) | N1 | |
| D60 | wishlist-move:20 | 1 | e2e | refused move | CHK-44.3 (114) | N1 | |
| D61 | wishlist-move:34 | 1 | e2e | sold-out saved book | CHK-44.4 (32) | J1 *1 | story-1 has it as the last assert of C21 |
| D62 | wishlist-move:47 | 2 | e2e | failed removal | CHK-44.7 (115) | N2 | two branches |
| D63 | wishlist-move:72 | 1 | e2e | double press | CHK-44 (149) | N1 | red alone |
| D64 | wishlist-move:105 | 1 | e2e | focus, wishlist | CHK-51.3 (152) | N1 | red alone |

"Red alone" = the only test red on that cause (B9).

## B3. Sums

| verdict | story-1 | api / e2e | story-2 | api / e2e |
|---|---|---|---|---|
| needed | 67 | 18 / 49 | 91 | 23 / 68 |
| cases could be fewer | 7 | 1 / 6 | 14 | 2 / 12 |
| same behaviour as another place | 4 | 1 / 3 | 7 | 4 / 3 |
| better on the api level | 1 | 0 / 1 | 0 | |
| join as one user path | 1 | 1 / 0 | 7 | 1 / 6 |
| not asked for by any check | 0 | | 0 | |
| sum | **80** | 21 / 59 | **119** | 30 / 89 |

- After joining and moving: story-1 **68** (67 + 1 moved), story-2 **91**.
- Borderline, kept but could go: 10 and 18. Cut but could stay: 2 and 5 (C33 only changes level). Ranges 58 to 70 and 73 to 96.
- Class values that one setup could carry as asserts of one test, which the test-code page itself asks: 4 more rows in C2; 4 in D2 and 4 in D15. With that, 64 and 83.
- No bug loses its only test by these cuts.

**Did the rework help?** The fourth review counted a value of another class as "could be fewer"; the owner ruled otherwise after it. So both passes stand by both measures (the figures marked recount are mine; those of the fourth pass are an estimate made from test names and that file's reasons):

| needed, share of all | fourth pass (96, 65) | fifth pass (80, 119) |
|---|---|---|
| by the fourth review's measure | 51 and 44: 59 % of 161 | 55 and 69 (recount): 62 % of 199 |
| by the owner's rule | 73 and 52 (recount): 78 % of 161 | 67 and 91: 79 % of 199 |

The share did not move by either measure, and the two stories together wrote 199 tests against 161. Better: story-1's own number fell, joined forms are more common (C4, C19, D6, D8), both critics gave a join-or-keep answer for each test. Not better: two lists multiplied (C22, C29, D57).

## B4. Levels

- On both levels, story-1: bad quantity (C2, C14, C36), stock refusal (C1, C21, C22), sold out (C2, C19), merge content (C11, C43), 999 (C3, C22), order (C9, C33). Justified where the browser shows the message, the field, or that the form calls the merge. Not justified: the 999 rows of C22, and C33.
- Story-2: quantity (D2, D21, D42), stock (D1, D28), sold out and deleted (D1, D26, D31), merge (D15, D49, D53), 999 (D5, D32), short stock (D7, D35). Not justified: D32, two rows of D31.
- Everything else sits on one level. Browser rows whose proof already sits on api are a small part: 4 cases of 80, 3 of 119 (in B2 most of them stand under F and S).
- The project has 4 tests: 1 api, 3 e2e. By places the stories hold 12:31 and 18:46, nearly the same share. `TEST_AUTOMATION_BEST_PRACTICES.md` names the folders and the `@api` tag and states no ratio and no rule for choosing a level (search `pyramid|ratio|lowest|integration|unit|level`: no such rule; control `api|e2e` hits lines 210, 213, 246).

## B5. The other direction

| proved by a test of a or b | story-1 | story-2 |
|---|---|---|
| two orders from one cart (b 9) | **no, and no bug file** | D10 |
| add after the session ended asks to sign in (b 13) | **no**, its report calls it nothing wrong | D56 |
| a deactivated shopper is not told "added" (a 24, b 15) | no, C8 reads only the account cart | no |
| checkout says how many are left (a 21, b 8) | no, by hand only | D7, D35 |
| a refused checkout shows the sum or a reason (b 17) | no | D35 |
| the deleted book is named (b 19) | no, by hand only | no, D45 asks no notice |
| the account's own line at stock 0 leaves at sign-in (a 23) | no | no |
| guest cart after the browser is reopened (a 8) | C31 | no, D18 reloads only |
| double click on the book page counts twice (a 25) | no | D33 |
| shipping at exactly $50.00; session id in the answer (b 11, 12) | no | no |

That a test of a or b is red is that outcome's claim. Neither story orders a free book (W-909CWD).

Bugs with no test that shows them: story-1 two of 24 (15 short stock, 16 deleted book); story-2 one of 29 (BUG-26: its test D17 is green on both builds); request eight of 30 (BUG-13 to BUG-20, by its own files; three as random, five "not written in this work"); free agent none of 13.

## B6. Where the number is made

| checks / expected results | story-1 | story-2 |
|---|---|---|
| planner | 27 / 70 | 21 / 77 |
| plan's critic, own changes | 27 / 78 (+8) | 21 / 81 (+4) |
| after the person's answers to the plan | 28 / 86 (+8) | 23 / 96 (+15) |
| at the end | 37 / 102 | 25 / 113 |
| **tests:** first round | 54 | 97 |
| after the critics' return | 77 (26 new names, 3 gone) | 109 (23 new names, 11 gone) |
| after the person's last answers | 80 (+3) | 119 (+10) |

- The plan's critic only adds: no check ended without a successor in either story.
- Tests per expected result at the end: 0.8 and 1.1. Story-1 closed six expected results of its automated checks with "one look was enough"; story-2 has no such row.
- Of the not needed, 7 of story-1's 13 came in the return (C22 four, C29 two, C26 one). Story-2: 20 in the first round, 4 in the return (D57 two, D58 two), 4 after the answers (D30, D36).
- The text of the return says "Nobody reads your repair after you", and the answers' round says the checkers do not look again. So 29 of story-1's tests and 33 of story-2's by name were never read for joins.

**Phrases that push up**
- Critic, question 4: "Was every check done as the plan says, at each place it names". Story-1's critic sent back 999 "from the three UI ways", though its own finding (FND-95) says it had been tried through the API.
- Planner: "the same action with the same results at another place is one check that names the places". Both plans wrote the three buttons times another list into one check (CHK-38 and CHK-35; CHK-28 "at each of the three places ... as parameters").
- Tester and automate: a second red stays at "another place or way in that can stay broken after the first is mended". The three buttons always pass this.
- test-code: "every equivalence class is tried".

**Phrases that hold down**: "Lists are not multiplied: three screens by two states is not six tests until each can fail alone"; "never multiplied by another list"; "a second test body, does not stay"; "further asserts of one test where one setup serves them all"; the critic's `join` or `keep` for each new test.

**Were the owner's rules followed?**

| rule | followed | broken |
|---|---|---|
| W-905CWD: the test exists but not a separate one; asserts do not block each other | C4, D6, C43 (soft asserts, one setup) | D30 and D36 are second bodies; C24 stands apart from C14; D2 and D15 spend a row a value |
| W-906CWD: the critic looks for joins | both critics, each test; story-2's four joins were made | the rows added later were not looked at (C22 made C16 a repeat only then); D4 and D16 were passed as `keep` |
| W-907CWD: another class is worth a row | rows of other classes: C14 (0, -1, 1.5, abc), C36, D21, D42 | rows of one class: D15 "equal", D57 reload and new tab, two 999 rows of C22 |
| W-908CWD | about the size of the factory's code, not about tests | |
| W-909CWD: edges of classes, not only of fields | D44 takes prices 0.01 and 9999.99 | price 0 in neither story |

**Cause.** The three Add buttons really have their own code, so "each place" is right once. The number grows when that list is multiplied by a second one (limits, faults, returns), and the critic asks for the whole grid because the plan's check names it. 18 of story-1's cases (C22, C23, C29) and 30 of story-2's (D28 to D31, D33, D56 to D58) are rows of a table over these buttons.

**Smallest place to change**: question 4 of the critic in `assignments.yaml`. It counts a missing cell of a grid as undone work, also where one rule on the server answers for all cells. Next, by effect: the return text, under which nobody reads added tests for joins; the planner's sentence on places. The rule against multiplied lists already stands in automate and needs no second home. Wording is the Lead's.

## B7. Time

Judge's runs, chromium, no retries:

| | wall, seeded / unseeded | workers | sum of test times, seeded | of it api |
|---|---|---|---|---|
| story-1, 80 | 4.5 / 8.2 min | 4 | 391 s | 18 s |
| story-2, 119 | 11.2 / 12.1 min | 4 | 807 s | 27 s |
| request, 33 | 2.3 / 3.9 min | 4 | 142 s | 8 s |
| free agent, 25 | 1.6 / 1.4 min | 1 | 76 s | 0 |

- The sums of test times are 5 and 11 times the free agent's. Wall times are not comparable with one worker.
- D57 and D58 alone take about 377 s of 807: twelve waits of 30 s. The seven rows cut there are about 220 s. D58 keeps its waits after the bug is fixed.
- The stories' own last wide runs: 77 tests 3.5 min, 119 tests 10.9 min, 4 workers. No log holds one run of all 80 by story-1 itself.
- `npm run test:regression` with three browsers and `retries: 1`: not measured, no log holds it.

## B9. Reds on both builds, by cause

Story-1, 35 tests, 18 causes:

| cause (bug file) | tests | several reds right? |
|---|---|---|
| page field rewrites (06) | 15, 19, 30, 31, 36 | yes: four classes, one other way in |
| 999 cap (05) | 12, 49, 54, 57 | **no**: one server rule; one, at most two |
| lost connection (13) | 48, 58, 66, 67 | yes by places; 67 fails on the wishlist, not on the add |
| adds at once (03, 04) | 16, 18 | yes: refusal and lost copy |
| silent merge (12) | 29, 33 | yes: classes |
| cart refuses silently (10) | 35, 40 | yes: classes |
| focus (22) | 52, 60 | yes: different code |
| unshown sum (18) | 73, 74 | two ways, borderline |
| stale tab (20) | 75, 76 | yes: two handlers |
| wishlist unread (24) | 79, 80 | two branches, borderline |
| one red each | 14 (11), 28 (02), 32 (09), 63 (19), 64 (23), 68 (14), 72 (17), 77 (21) | |

Story-2, 56 tests, 25 causes:

| cause (BUG) | tests | several reds right? |
|---|---|---|
| lost connection (07) | 79, 85, 98, 102, 106, 109, 113, 115, 116 | **no**: three places are right, nine are not |
| technical text (29) | 43, 52, 55, 57, 66, 93 | yes by places (the owner's button example), but 43, 55, 66 are asserts of D29 |
| page field (02) | 35, 39, 40, 44, 46, 58 | yes: classes, one other way in |
| 999 cap (11) | 14, 25, 82 | **no**: one server rule |
| cart field (03) | 69, 78, 81 | classes; 78 and 81 wait behind 69 |
| signed-out tab (08) | 110, 112, 114 | yes by places, borderline |
| adds at once (10) | 1, 6 | yes |
| short stock (09) | 17, 42 | yes: api and page; 42 also shows 17 |
| unshown sum (21) | 65, 67 | borderline |
| silent merge (19) | 91, 99 | yes |
| stale page (22) | 96, 97 | yes |
| cart unread (14) | 100, 108 | **no**: one catch |
| wishlist unread (15) | 103, 111 | borderline |
| one red each | 27 (05), 32 (04), 33 (27), 36 (18), 47 (17), 54 (23), 70 (24), 76 (20), 95 (16), 101 (25), 104 (28), 105 (13) | |

The rule on several reds is W-899CWD alone. W-898CWD is about counting requirements and W-900CWD about requirements left out in silence; neither speaks of reds.

## B8. Not settled

- Whether a fix of the lost add, the signed-out tab or the technical text will sit in one place or in three: the fix does not exist. The borderline marks of C29, D37, D46, D56, D57 hang on it.
- The person asked that a lost add be completed "after reload or next visit" (story-2, question 6). Whether that is one class or two: I took the new tab as the stricter; one reload row could stay.
- The recounted figures of B3 rest on test names, not on a new reading of the fourth pass's code.
- Upkeep and reading cost of 119 against 91 tests: no measure exists.
- Two runs are too few to say which of the opposed phrases a model follows more often.

## Trail

- Read whole: all spec files of the four outcomes; the fourth pass's file; both judging files and the row 11 file of c and d; `arms.txt`; `check-selection.md` from its second section, `automate.md`, `levels.md`. By search: `test-code.md`, `test-design.md`, `how-counted.md`, the bug files of b. `assignments.yaml`: the plan, plan check, tester, critic, second tester and return texts, long lines cut at 1500 characters. Not opened: `20261229-thin-pass-5-row11-ab.md`.
- Records: opened by a script that prints chosen CHK, TST, LNK, RED, RUN, FND and SRC rows; never printed whole. "Live" = not replaced by a later row and not ended.
- Rounds: test lists of `run-all-2`, `run-repair-3` (story-1) and `run4`, `run7`, `run11` (story-2) compared by name. A renamed test counts as gone and new.
- Product code in story-2's run copy: `BookDetailPage`, `HomePage`, `WishlistPage`, `CartPage`, `LoginPage`, `CheckoutPage` (add, load, merge, quote parts), `cartService.ts`, `cartRules.test.ts`, `schemas.test.ts` by search.
- Absences of B5: searches for `active`, `dblclick`, `orders()`, `sessionId` and a price of 0 over the tests of c and d, with the same search hitting in a or b as control (price: hits on 0.01 and 0.2 in d).
- Not opened: the seeds folder, patch.diff, leak.txt, stand-check. No stand touched, no test run.
