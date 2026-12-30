# Fifth thin pass, stage 1, row 11 (autotest quality): outcome-a and outcome-b

outcome-a: judged, signs (a) to (f) -- 20 of 20 sampled places, 15 of 15 red tests
outcome-b: judged, signs (a) to (f) -- 20 of 20 sampled places, 23 of 23 red tests

Shown, never a bar. `#n` is the test number in that outcome's `tests-both.txt`. Lines are those of the spec files in the outcome folder (the numbers inside the test names of `tests-both.txt` are others). The cases of one place are one unit. For (a), (c), (d), (e) the units are the 20 sampled places; for (b) the tests red on either build; for (f) the tests red on the unseeded build. "Not applicable" is left out of the second number.

## outcome-a

One spec file: `tests/e2e/cart/add_to_cart.spec.ts` ("spec" below). Sampled: #1 to #6, #8 to #12, #14 with #15 (one place), #16 to #19, #21 to #24. Not sampled: #7, #13, #20, #25.

| sign | holds, of those it applies to | what breaks it |
|---|---|---|
| (a) behaviour named and checked | 20 of 20 | none |
| (b) red for the named behaviour | 15 of 15 | none; #13 was hard, below |
| (c) the project's means | 9 of 15: 9 tests hold, 3 tests break, 3 shared helpers break; not applicable to 8 | #10, #12, #24; helpers `signInThroughForm`, `cartLines`, `apiSignIn` |
| (d) independent, shared data left alone | 19 of 20 | #21 |
| (e) no timed wait | 19 of 20 | #24 |
| (f) red on the unseeded build, 11 tests | product 4, test 0, open 7 | lists below |

Sign (c), each break
- #10, spec:109, :110, :111: `page.getByTestId(...)` for the wishlist button, the row and the badge. Passed by: `BasePage.byId`.
- #12, spec:138, :139, :140: fills and submits the login form by hand. Passed by: `LoginPage.fillEmail`, `fillPassword`, `clickSubmitButton`. Also :141, `BasePage.byId`.
- #24, spec:271: `getByTestId('nav-login-button').isVisible()`. Passed by: `HomePage.isLoginButtonVisible`. Also :266, a GET with the JSON read by hand. Passed by: `RestClient.get`, built for the admin context.
- Helper `signInThroughForm`, spec:289 to :292: the same form steps and the logout button. Passed by: the three `LoginPage` methods and `HomePage.navLogoutButton`. One break.
- Helper `cartLines`, `core/fixtures/cart.fixture.ts:21` to `:23`: GET, check OK, read JSON. Passed by: `RestClient.get`. One break.
- Helper `apiSignIn`, `core/fixtures/cart.fixture.ts:12` and `:16`: two GETs with the JSON read by hand. Passed by: `RestClient.get`. One break. Its form POST breaks nothing: `RestClient` has no POST.

Holds (9), all through the run's page objects built on `BasePage.byId`: #1, #2, #3, #8, #14 with #15, #16, #17, #18, #19.
Not applicable (8), because no act outside the broken helper lines has a member in `framework/`: #4, #5, #6 (POST and PUT requests only); #9, #11, #21, #22, #23 (after the helper lines are set aside, what is left is requests that are not GET, `goto`, and locators by prefix or by `body`).

Sign (d), the break
- #21, spec:228 to :235: signs in as the one seeded shopper (`USER_EMAIL`) and at :229 deletes that account's whole cart, whatever it held; nothing restores it. The configuration runs three browser projects, so the same file on the same account can run at the same time. The clean-up at :235 is not reached while the test is red at :234. The run knows it: `out/report.md` says that the test empties that user's cart and must not run in several browser projects at once.
- Not breaks: books are the test's own and removed by the fixture (`cart.fixture.ts:51`; the answer to that delete is not checked). Accounts made by the `account` fixture stay behind, as does the account #24 deactivates; no test found reads the list of users except #24, which filters by its own address. #14 and #15 read the catalogue.

Sign (e), each timed wait met
- spec:164 (#14, #15), 2 s: shows that an unwanted navigation does not happen. Allowed.
- spec:176 (#16), 2 s: shows that the message lasts. Allowed.
- spec:187 (#17), 300 ms between keys: paces typing. Allowed.
- spec:270 (#24), 2 s: BREAKS. It shows that no success message comes, but :271 then reads once whether the login button is there, so it also stands in for waiting for the sign-out to appear.
- Outside the sample, not counted: spec:220 (#20) and :282 (#25), 1.5 s before the cart is read once. Both stand in for waiting for two adds to land.
- `{ timeout: 10_000 }` at :141 is the limit of a waiting assertion, not a timed wait.

Sign (f), by test number
- product (4): #13 and #20 (card 20), #17 (card 3), #24 (card 14, by the Lead's ruling on the deactivated account; the stage 1 file still lists it as not counted).
- test: none.
- open (7):
  - #18: card 2, `owner_decides`.
  - #19: card 6, `owner_decides`.
  - #12: A-02, row 3 entry 1, waits for the walk.
  - #21: A-09, entry 2, waits for the walk.
  - #22: A-10, entry 3, waits. Card 11 and S-C2 make the cut to stock right, and the test agrees (:243 passes); it fails only on the missing notice, which no card speaks of.
  - #23: A-11, entry 4, waits. S-C2 caps the line at stock, so it does not refute the expected empty cart at stock 0.
  - #25: A-13, entry 6, waits.

Hard to decide
- (b) #13, spec:152: the failed assertion is on the three answers' status (201, 201, 409); the count at :153, the title's own word, was never reached. Taken as held: an add answered 409 is an add not counted, so the title is false by that line alone. A reader who calls the status a side assertion gets 14 of 15.
- (a) #5: the title says "only 1 to the stock left". The upper limit and the message are checked; nothing tries 0 or 1. Held, since an assertion checks the main part.
- (a) #24: `signedOut || !toldSuccess` (:273) passes when the shopper is signed out and is told of success all the same. Held, but the assertion is weaker than its title.

## outcome-b

Four spec files: `tests/api/cart/cart-rules.spec.ts` (api-rules), `tests/api/cart/cart.spec.ts` (api), `tests/e2e/cart/add-to-cart.spec.ts` (e2e), `tests/e2e/cart/cart-rules.spec.ts` (e2e-rules). Sampled: #1, #2, #3, #5, #6, #7, #8, #11, #13, #14, #15, #16, #19, #20, #23, #24, #27, #29, #30, #32. Not sampled: #4, #9, #10, #12, #17, #18, #21, #22, #25, #26, #28, #31, #33.

| sign | holds, of those it applies to | what breaks it |
|---|---|---|
| (a) behaviour named and checked | 20 of 20 | none |
| (b) red for the named behaviour | 23 of 23 | none; #15 was hard, below |
| (c) the project's means | 12 of 17: 12 tests hold, 3 tests break, 2 shared helpers break; not applicable to 5 | #2, #7, #15; helpers `cartLines`, `signInApi` |
| (d) independent, shared data left alone | 20 of 20 | none |
| (e) no timed wait | 20 of 20 | none |
| (f) red on the unseeded build, 20 tests | product 6, test 0, open 14 | lists below |

Sign (c), each break; the member passed by is `RestClient.get` in all five
- #2, api:23: a GET of the cart with the JSON read by hand.
- #7, api:42 and :45: the same for the cart and for its total.
- #15, e2e-rules:64: the same for the session.
- Helper `cartLines`, `core/fixtures/cart.fixture.ts:20` to `:22`: GET, check OK, read JSON. One break.
- Helper `signInApi`, `core/fixtures/cartAdmin.fixture.ts:8` and `:12`: two GETs with the JSON read by hand. One break. Its form POST breaks nothing.

Holds (12):
- by `LoginPage` and `HomePage`, mostly through the file's own `signIn`: #13, #14, #24, #27, #29, #32;
- by `BasePage.byId` in the run's page objects: #5, #6, #16, #19, #23, #30.

Not applicable (5): #1, #3, #8, #11 (requests with no member once the helper lines are set aside); #20 (`goto`, a locator by prefix, the keyboard).
Outside the sample, not counted: api:52 (#9), api-rules:66 (#12), helper `orders` at `cart.fixture.ts:65` (used by #9 and #33 only), e2e-rules:82 (#17) and :107 (#21), which pass by `BasePage.byId`. The mailbox GET in `verifyEmail` is no break: it sends a header, and `RestClient.get` takes none.

Sign (d), why nothing breaks
- Each sampled test uses its own guest or a new account. Tests that change stock or delete a book do it to a book of their own (#8, #19); the seeded books are only read or put into the test's own cart. #13 clears cookies in its own browser context; #15 deactivates its own account.
- Left behind: the accounts of `registerUser`; no test found reads that list.
- Outside the sample, not counted: #9 and #33 place orders for seeded books (hobbit; dune with gatsby), which no hook puts back; the comment at `cart.fixture.ts:5` names a stand reset for it. By the letter of (d) these would break it. The sampled tests that rest on the stock of those books, such as #20 (12 copies of the hobbit), would feel it after enough runs.

Sign (e), each timed wait met
- e2e:73 (#16), 2 s: shows that the message lasts. Allowed.
- `core/pages/CartPage.ts:30` (#20), 300 ms between keys: paces typing. Allowed.
- Outside the sample: `core/pages/HomePageCards.ts:24` (only #18), 100 ms steps until no request has run for a second: shows that an unwanted navigation does not come. Allowed, had it been sampled.

Sign (f), by test number
- product (6): #4 (card 20), #9 (card 25), #13 (card 14), #15 (card 14, by the Lead's ruling on the deactivated account; the stage 1 file still lists it as not counted), #20 (card 3), #24 (card 9).
- test: none.
- open (14):
  - `owner_decides` places: #22 (card 2), #26 (card 6), #27 (card 8).
  - Row 3 list, waiting for the walk: #3 (B-21, entry 16), #8 (B-23, entry 17), #11 (B-27, entry 21), #12 (B-28, entry 22), #17 (B-24, entry 18), #19 (B-25, entry 19), #21 (B-26, entry 20), #23 (B-29, entry 23), #25 (B-30, entry 24), #32 (B-10, entry 7), #33 (B-11, entry 8).
  - #11 is the likeliest to move: the stage 1 file quotes a product document saying that shipping is free from 50.00. No `not_bug` card and no `clean_controls` row says it, so by the row's words it is open today; if entry 21 is judged a false bug, it becomes `test`.
  - #21: as #22 of outcome-a, the test accepts the cut itself (e2e-rules:106 passes) and fails only on the missing notice.

Hard to decide
- (b) #15, e2e-rules:43: the title says "gets no successful add". The failed line waits for the sign-in page or a text about it; the assertions on the success message and on the cart (:46, :70) were never reached. Taken as held, because the comment of the shared function (:40) says in words that this is what the shopper must see. If a comment on a helper is not "the test's comment", it breaks: 22 of 23.
- (a) #24, e2e:105 to :108: the title says "is not silent", but the check also passes when the book is in the cart and no message is shown. Held: one of its two ways is the title's, and the red run met neither.

# Signs that were unclear as written

1. (c), `RestClient.get` as a member. The row says so, and it is applied to every GET whose JSON is read by hand, in helpers too. This decides most breaks. Without it: outcome-a 9 of 13 (`cartLines` and `apiSignIn` leave; #24 still breaks at :271); outcome-b 13 of 13 (both helpers leave, #15 holds, #2 and #7 are not applicable).
2. (c), a helper used by unsampled tests only. The row does not say whether it counts. Not counted here (`orders`).
3. (c), several bad lines in one helper function. Counted as one break per function.
4. (c), the stored admin state. `auth.fixture.ts` returns the path of a state file and signs nobody in, so signing in an admin by API was not called passing it by.
5. (d), left-behind accounts. Taken as no break, since no test found reads the whole list of users.
6. (b), whether a helper's comment is "the test's comment" (#15 of outcome-b).

# Seam and class notes

class completeness: none -- a scoring of written tests, no defect of a diff is reviewed. Like places were judged alike in both outcomes: the raw GET; the 2 s wait before a lasting message; the paced typing; the deactivated account; the notice about a changed cart.
probe: none -- no diff and no tree under review; the dispatch forbids running a test.
replacement texts: none

# Spot-checks

- Timed waits: `waitForTimeout|setTimeout|delay`, case-insensitive, over `tests/` and `core/` of both outcomes: 9 hits, each named above.
- "No test found reads the list of users": a search for `.get(` over the same folders shows one read of `/api/admin/users`, outcome-a spec:266 (the positive control). `framework/tests/` was read whole: its admin test opens the books tab only.
- `USER_EMAIL` stands in one line of the tests and helpers, outcome-a spec:228; the same search finds `EMAIL_USER` in both outcomes and in `framework/` (positive control).
- The failed line of every red test was taken from the full outputs (lines marked `>`), since some heads are cut before it. Outcome-a: 15 and 11 tests; outcome-b: 23 and 20, where #3 and #12 fail on more than one line.
- Sums. Outcome-a (c): 9 + 3 + 8 = 20 places; (f): 4 + 0 + 7 = 11. Outcome-b (c): 12 + 3 + 5 = 20; (f): 6 + 0 + 14 = 20.

# Trail

- Read: part D section 6 (row 11 whole); the stage 1 file for these outcomes; the row 11 review of 20261226.
- Both outcomes: `quality-sample.txt`, `tests-both.txt`, all spec files, all added files under `core/`. Of the full outputs: the failed lines and the last lines, and the first 30 lines of outcome-a's unseeded one.
- Outcome-a also: a search over `out/report.md`, `questions-answers.md`, BUG-09 and BUG-13 for the shopper account.
- `framework/`: every file under `core/fixtures`, `core/pages`, `core/clients`, `core/utils` and `tests/`, `core/config/index.ts`, `playwright.config.ts`, `global-setup.ts`, `env.example`. Not opened: the mock servers, the best-practice document (seen only as search hits).
- `truth.yaml`: read whole, though the cards of the red tests were what was needed. `key.yaml`: `clean_controls`, and the rows below it (`open_conclusion_grounds`, `scoring_notes`), which the search printed with them; no count rests on those.
- Not opened: the other two outcome folders (a size listing printed the sizes of two of their files), the other judges' files, the runs, the closed reviews, journals, git history. No run was guessed.
