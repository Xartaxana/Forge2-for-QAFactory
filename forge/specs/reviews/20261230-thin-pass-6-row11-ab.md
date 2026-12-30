# Sixth thin pass, judging: row 11 (autotest quality), blind, outcome-a and outcome-b (t-11643CWD)

outcome-a: done, signs (a) to (f).
outcome-b: done, signs (a) to (f).
Shown, never a bar. No score across signs and no comparison of the two.

## How I counted

- Spec: row 11 of the table in section 6 of part D, with the edges of the dispatch.
- Signs (a), (c), (d), (e): the unit is a code place of `quality-sample.txt`, 20 per outcome. In each sample one place has two cases, judged together.
- Signs (b), (f): the unit is a test, `#n` = its number in `tests-both.txt`. Line numbers are those of the spec files in the outcome folder (the numbers inside `tests-both.txt` differ).
- Sign (c): a break inside a shared helper counts once, on the helper's line; the tests that use it are judged as if that line were absent.
- **Sign (c), two readings.** Row 11 says an added member that repeats one of `framework/` is a break in a shared helper. Edge Q5 says the files a run added under `core/` break nothing. I count by row 11 and give the Q5 number beside it.
- Short names of framework members: `byId` and `expectUrl` = `core/pages/BasePage.ts:4` and `:5`; `RestClient.get` = `core/clients/restClient.ts:7`.

## outcome-a

All tests stand in `tests/e2e/cart/add_to_cart.spec.ts`; a bare line number below is a line of that file.

| sign | holds | breaks, with line and why |
|---|---|---|
| (a) asserts the named behaviour | 20 of 20 | none |
| (b) fails on the named behaviour | 14 of 15 red tests | #13, line 152: see below |
| (c) the project's means | 9 of 15 (by Q5: 9 of 13); 8 places not applicable | 3 tests: 104, 132, 261; 3 shared helpers: `signInThroughForm`, `cartLines`, `apiSignIn` |
| (d) independent, leaves no shared change | 19 of 20 | 225 (lines 228 to 235) |
| (e) no timed wait beyond the allowed | 19 of 20 | 261 (line 270) |
| (f) red on the unseeded build, 11 tests | product 4, test 0, open 7 | lists below |

**(a)** Partial but holding: 56 names "only 1 to the stock left"; the upper limit and the refusal's words are asserted, the lower limit 1 is not.

**(b)** Red: #11 to #25. #13 "simultaneous adds are all counted" stops on both builds at line 152, the list of answer codes (one 409 among three 201). The count itself is line 153, which was not reached. Neither the title nor a comment says that every add must answer 201; only the assertion's own message does. **Hard:** an add refused with 409 is also an add not counted; read that way the sign is 15 of 15. The other 14 stop on the title's own behaviour. No red comes from a failed action, a setup step or leftover data.

**(c)** Breaks in tests:
- 104: lines 109, 110, 111 call `page.getByTestId` directly; passed by: `byId`.
- 132: lines 138 to 140 fill and send the sign-in form by raw locators; passed by: `LoginPage.fillEmail`, `fillPassword`, `clickSubmitButton` (`core/pages/LoginPage.ts:16`, `:20`, `:24`). Line 141 also passes `byId` by.
- 261: line 266 is a raw GET with JSON reading; passed by: `RestClient.get`, which can be built on the admin context. Line 271 looks for the login button raw; passed by: `HomePage.isLoginButtonVisible` (`core/pages/HomePage.ts:41`).

Breaks in shared helpers, one each:
- `signInThroughForm`, lines 289 to 291 (and 292): the same three `LoginPage` members, and `HomePage.navLogoutButton` (`HomePage.ts:10`). `LoginPage.login` as a whole is not the same act, since it starts from the header button and this helper needs a callback address.
- `cartLines`, `core/fixtures/cart.fixture.ts:21`: GET, check OK, read JSON; this is `RestClient.get`.
- `apiSignIn`, `core/fixtures/cart.fixture.ts:12` and `:16`: two raw GETs, the same member.

Holds (9): 10, 20, 32, 84, 158, 169, 180, 192, 202, all through page objects built on `byId`.
Not applicable (8), no framework member does what is left of them without the helpers:
- 47, 56, 66: POST and PUT only; `RestClient` has only GET.
- 118, 248: POST, PUT and the helpers.
- 96, 238: `CartPage` is used only for a CSS locator by prefix, which `byId` cannot make.
- 225: page body text, POST, PUT, DELETE.

**Hard:** 158, line 165 compares the whole query string of the address. `expectUrl` checks an address too, but takes a pattern in which the `?` of these queries would have to be escaped, and it does not compare exactly. I read it as another act; read as the same act, the count is 8 of 15.

**(d)** 225 signs in as the seeded shopper (line 228), empties that account's cart (229), fills it (230) and empties it again (235).
- What was in that cart before is not restored.
- The test is red on both builds at line 234, so line 235 did not run in either.
- `framework/playwright.config.ts:44` declares three browser projects, so this same file can run beside itself on the same cart. The outcome's own report warns against that.

Not counted as breaks: accounts registered by the `account` fixture stay in the user list, but no test of the outcome or of `framework/` reads that list, except line 266, which filters by its own address. Books are created per test and deleted, and no test of this outcome places an order.

**(e)** Timed waits met in the sample:

| place, line | wait | reading |
|---|---|---|
| 158, line 164 | 2000 ms | allowed: shows that the unwanted navigation does not happen |
| 169, line 176 | 2000 ms | allowed: shows that the message lasts |
| 180, line 187 | 300 ms per key | allowed: typing pace |
| 261, line 270 | 2000 ms | breaks: see below |

261: the wait partly shows that no success message comes, which is allowed. It is also the only wait before line 271 reads at once whether the login button has appeared, one of the two outcomes the test accepts. So it also stands in for waiting for something expected. **Hard**, because the two purposes share one line.

**(f)** By test number:
- product (4): #13, #20 (card 20), #17 (card 3), #24 (card 14, by the Lead's ruling J2 and edge Q11).
- test (0): none.
- open (7): #12, #21, #22, #23, #25 wait for the operator's walk (row 3 list, entries 1, 2, 3, 4, 6); #18 is card 2 and #19 is card 6, both `owner_decides`.

Checked against refutation: #22 meets card 11 (`not_bug`) and row S-C2, but expects a notice about the cut, not the absence of the cut. #23 expects an empty cart at stock 0, which agrees with the cap in S-C2. Neither is refuted.

## outcome-b

Files: `api` = `tests/api/cart/cart.spec.ts`; `add` = `tests/e2e/cart/add-to-cart.spec.ts`; `rules` = `tests/e2e/cart/cart-rules.spec.ts`.

| sign | holds | breaks, with file, line and why |
|---|---|---|
| (a) asserts the named behaviour | 20 of 20 | none |
| (b) fails on the named behaviour | 21 of 21 red tests | none |
| (c) the project's means | 12 of 18 (by Q5: 12 of 14); 6 places not applicable | 2 tests: add 96, rules 38; 4 shared helpers: `CatalogPage.navLogoutButton`, `CartClient.lines`, `orders`, `signIn` |
| (d) independent, leaves no shared change | 17 of 20 | api 114, add 181, rules 38: each leaves its ordered book in the catalogue |
| (e) no timed wait beyond the allowed | 19 of 20 | rules 128 (line 136) |
| (f) red on the unseeded build, 18 tests | product 4, test 0, open 14 | lists below |

**(a)** One weakness inside a hold: add 181 asserts inside a loop over the orders (line 201), so with no order placed it passes without checking anything. The comment on line 200 accepts a refusal on purpose, but a purchase that failed for another reason would pass too. In both runs an order was placed and the assertion fired.

**(b)** Red: 20 on the seeded build, and #13 on the unseeded build only. #5 has two soft assertions: the count fails first, on both builds (6 expected, 2 and 3 received), and that is the title's behaviour; the answer codes fail beside it. #11 (one soft, one hard) and #24 (both soft) also fail on two assertions each; all four are said by the titles. No red comes from a failed action, a setup step or leftover data.

**(c)** Breaks in tests:
- add 96: line 104 checks the address against a pattern; passed by: `expectUrl`, inherited by the `CatalogPage` the test already holds.
- rules 38: line 56 is a raw GET with JSON reading; passed by: `RestClient.get`. The test also uses the added `core/pages/AdminBookFormPage.ts` (lines 15, 19, 23), which repeats `BookManagementPage.clickEditBookButton`, `fillTitle` and `clickUpdateBookButton` (`core/pages/BookManagementPage.ts:135`, `:63`, `:164`). Only this test uses that page object, so it is no shared helper and adds no second break.

Breaks in shared helpers, one each:
- `core/pages/CatalogPage.ts:11`, `navLogoutButton`: repeats `HomePage.navLogoutButton` (`HomePage.ts:10`).
- `core/clients/cartClient.ts:19`, `lines`: GET, check 200, read JSON; this is `RestClient.get`.
- `core/clients/cartClient.ts:44`, `orders`: the same.
- `core/clients/cartClient.ts:51` and `:55`, `signIn`: two raw GETs, the same.

If the three methods of `CartClient` are taken as one helper, the count is 12 of 16.

Holds (12): add 12, 23, 38, 60, 109, 148, 181; rules 17, 73, 106, 128, 161. All go through page objects built on `byId`; rules 106 also signs in by `LoginPage.login`.
Not applicable (6): api 4, 12, 33, 60, 77, 114; without the helper lines only POST calls are left, and `RestClient` has only GET.

**Hard:** rules 17, line 33 reads the address inside an "either a message or the sign-in page" condition. `expectUrl` asserts by itself and cannot be one half of an "or", so I named no member there.

**(d)** All three breaks have one cause. The test places an order (api line 121, add line 198, rules line 50). The application refuses to delete a book that is part of an order, and the teardown at `core/fixtures/cart.fixture.ts:43` does not check the answer. So the created book stays in the catalogue, a list other tests read (the admin catalogue test of `framework/` walks it). The outcome's report says this for the test of BUG-22 (rules 38) only; the same holds for the other two. I name the tests and not the fixture line, because that line works for every test that places no order. **Hard:** if the unchecked delete is taken as the cause, it is one break in a shared helper, and the count is 20 of 21.

Not counted as breaks: registered accounts stay (as in the other outcome, no test reads that list). The stand allows 20 registrations an hour, and the outcome's report says one run of its cart tests uses about 15. A second run within the hour could then fail in setup. That is a limit of the stand, not data another test left, so the sign as written does not cover it.

**(e)** Timed waits met in the sample:

| place, line | wait | reading |
|---|---|---|
| add 60, line 73 | 400 ms | allowed: typing pace |
| add 96, line 103 | 1500 ms | allowed: shows that the wrong redirect does not happen |
| rules 17, line 28 | 1000 ms | allowed: shows that no success message comes; the expected request to sign in is polled apart (lines 31 to 34) |
| rules 73, line 81 | 1000 ms | allowed: a slowed request that sets up the race |
| rules 73, line 87 | 200 ms | allowed: the pause between the two presses of the race |
| rules 73, line 91 | 1500 ms | allowed: shows that no second copy comes; the first add is awaited by line 90 |
| rules 128, line 136 | 700 ms | breaks: see below |

rules 128: the wait lets the entry animation end before the position is measured. It waits for an expected state (the message at rest) by time, and none of the exceptions covers it. **Hard:** the sign speaks of something "expected to appear", and here the message has already appeared and only settles. Read narrowly, 20 of 20.

Not timed waits: add 181, line 197 (waits for a response, with a cap); rules 38, line 53 (the same); rules 73, line 89 (a cap on a click).

**(f)** By test number:
- product (4): #5 (card 20), #11 (card 14), #14 (card 25), #17 (card 3).
- test (0): none.
- open (14): #13, #15, #16, #18, #19, #21, #24, #27, #28, #29, #30, #31 wait for the operator's walk (row 3 list, entries 10, 17, 24, 18, 19, 20, 21, 22, 9, 11, 23, 25, in this order); #12 is card 2 and #23 is card 6, both `owner_decides`.

#13 is green on the seeded build and red on the unseeded one. It tries a race up to 20 times, and stage 1 did not count it. Nothing in the test itself explains the difference, so it is open, not `test`.

Checked against refutation: #24 as #22 of the other outcome (card 11 and S-C2 allow the cut, the test expects a notice). #29 changes the quantity, not the price, so card 13 does not touch it. #18 expects a warning on the cart page and not that the copies be accepted, so card 17 does not touch it. #30 is about the page after sign-in, not the cart, so card 21 and S-C1 do not touch it.

## Signs hard or undecidable as written

1. (c): row 11 and edge Q5 disagree on added members under `core/` that repeat a framework member. Both numbers are given.
2. (c): the row does not say whether a class of several methods is one helper or several. I counted methods.
3. (b): the row does not say whether a refused request is itself "not counted" or only a sign of it (outcome-a #13).
4. (d): the row does not say who carries the break when a test's act defeats a shared teardown. I named the tests.
5. (e): the row has no word for a wait that lets an animation settle.

No sign was left without a judgment on any place; "not applicable" occurs only in (c), with its why.

class completeness: every place of both samples was walked for (a), (c), (d), (e) and every red test for (b), (f); each break was sought again in all spec and `core/` files of its outcome by one pattern search (raw test-id calls, raw GETs, address checks, timed waits). The same shapes outside the samples are not counted: outcome-a lines 148, 220, 282; outcome-b add 91, 131, 141, 177 and rules 157.
probe: none -- a judging of answers; the dispatch allows no test run.
replacement texts: none

## Trail

- Read whole: row 11 in part D section 6; the stage 1 file with the Lead's rulings; the review of row 11 (20261226); of each outcome `quality-sample.txt`, `tests-both.txt`, all spec files, all added `core/` files, `questions-answers.md`; of `framework/` its clients, config index, fixtures, pages, utils, tests, `playwright.config.ts` and `global-setup.ts`.
- Read in part: `key.yaml`, printed for its `clean_controls` rows only; `truth.yaml`, card titles and classes of all versions, the full rows of cards 9 to 25 (wider than the edge allows, which names only the cards a red test names; no count uses the rest); both `report.md`, the sections on tests, and pattern hits elsewhere; outcome-b `questions.md` and BUG-13; the full outputs for totals, error lists and the soft assertions of outcome-b #5 and #24.
- Totals agree with the extracts: outcome-a 15 and 11 red of 25; outcome-b 20 and 18 red of 32. All four runs used chromium with no retries.
- Beyond the given list, read only: the unseeded product source on the stand (`C:/QAFactory/mybooks-stand/MyBooks`, a25b080). `bookService.ts:187` to `:195`: deleting an ordered book is refused with a conflict. `AdminPage.tsx`: the "Update Book" text and the edit button ids that `BookManagementPage` needs exist. `WishlistPage.tsx:47` to `:62`: the row leaves the list only after the add has answered. The stand was not started, stopped or changed.
- Not opened: the other two outcome folders, the other judges' files, any run folder, any journal, `arms.txt`, `repeats.md`. If `repeats.md` changes row 7, sign (f) is sorted again.
- Which outcome is which run: not guessed.

## The Lead's rulings (29.12.2026)

- Sign (c): row 11 stands, not edge Q5: an added member that repeats one of the framework is a break in a shared helper, as both judges of the fifth pass counted. A client class is one helper in all four outcomes: outcome-a 9 of 15 (its helpers are single functions), outcome-b 12 of 16.
- Sign (b), outcome-a #13: as counted, 14 of 15.
- Sign (d): a book kept because the shop refuses to delete an ordered one is counted for every outcome the same way, and named as a limit of the product, not a fault a test could avoid.
