# Third thin pass, judging, row 11 (autotest quality), blind, outcome-a and outcome-b (t-11147CWD, 27.12.2026)

status: done for both outcomes, all six signs. Shown, never a bar. Sign (f) stands on the row 7 lists of `20261227-thin-pass-3-judging-ab.md` as they are; its `open` lists are sorted again after the operator's walk.

## How the tests are named

- `#n` is the test's number in `tests-both.txt`. A place is written as the line in the spec file of the outcome folder, then the place in `quality-sample.txt` in brackets.
- The two differ, against the dispatch's edge Q2: the sample and the test titles carry the lines of the run's own file, the judged copy is shorter (sample `cart.spec.ts:198:3` is line 102 of the copy). The code frames in the error heads do carry the copy's lines. Places were matched by title; every one was found.
- The judged copies hold no `()` at all (`toBeVisible;`, `async  =>`), in `framework/` too. I read it as the cut of the texts, not as a defect: the tests ran.
- Signs (a), (c), (d), (e) are over 20 places per outcome; (b) over every red test; (f) over every test red on the unseeded build.

## outcome-a

| sign | holds, of those it applies to | broken by | not applied, or hard to decide |
|---|---|---|---|
| (a) checks the named behaviour | **20 of 20** | none | `cart-merge.spec.ts:43` [43:5]: the title names only the condition ("account cart empty"); the behaviour is in the describe line ("A guest cart follows the shopper into the account"), and I took it from there. `cart.spec.ts:102` [198:3]: "owner" is checked for set and remove, not for read or clear |
| (b) red for that behaviour | **49 of 49** red tests | none; every failed step is an assertion, none is an action, a setup or leftover data | #56, #58: the titles name a condition ("stock is now 0"), the behaviour is "Merge quantity rule" in the describe line; the failed assertion is the merged quantity. #46: on the unseeded build all three adds were accepted above the stock; the failed line still is "every 201 is counted" |
| (c) the project's means | **0 of 4** | `cart-merge.spec.ts:43` [43:5], `:65` [76:3], `:112` [139:3], `add-to-cart.spec.ts:115` [140:3]; reasons below | 16 places not applicable: no member of `framework/` does an act they do by hand. Hard: see `expectUrl` below; without it the count is **2 of 3** |
| (d) independent, shared data left as found | **18 of 20** | `cart-checkout.spec.ts:14` [13:3] and `:54` [71:3]; reasons below | hard: see below. The other places use books and accounts of their own, or read the seeded catalogue |
| (e) no timed wait | **19 of 20** | `cart-page.spec.ts:26` [26:5]; reason below | `repeated-add.spec.ts:39` [51:3] was hard, see the list of waits |
| (f) red on the unseeded build, 39 | **product 19, test 0, open 20** | - | lists below |

Sign (c), what was passed by:

- `cart-merge.spec.ts:112` [139:3]: lines 116 to 118 find and click `nav-logout-button` and look for `nav-login-button` by raw id; `HomePage.navLogoutButton`, `clickLogoutButton` and `navLoginButton` do this.
- `BasePage.expectUrl` was passed by for a raw `toHaveURL`: `cart-merge.spec.ts:43` [43:5] and `:112` [139:3] through the file's helper (lines 31, 33), `:65` [76:3] at line 71, `add-to-cart.spec.ts:115` [140:3] at line 123. The framework's `TEST_AUTOMATION_BEST_PRACTICES.md`, "Common Actions", names this very pair as good and bad. Line 73 of [76:3] is not counted: it needs a timeout, which `expectUrl` does not take.
- What was used: `LoginPage` in [43:5], [76:3] and [139:3] for the sign-in; `adminUser`, `cfg` and `BasePage` in the added files under `core/`.
- If `expectUrl` is held too small a member to count, only [139:3] breaks the sign, [43:5] and [76:3] hold it, and [140:3] is not applicable.

Sign (d): both tests place a real order for books they created. The run's own fixture (`cart.fixture.ts:132`) says that a book in an order cannot be removed and stays until the stand is reset. So each run leaves two books (`:14`) and one book (`:54`) in the catalogue every other test reads. By a softer reading (a new row is not a change of shared data) both hold: 20 of 20. Accounts left behind are not counted: no other test meets them.

Sign (e), each timed wait met in the sample:

- `cart-page.spec.ts:29`, 1500 ms: **broken**. It waits for the typed number to be saved and then reads once; `expect.poll`, used at lines 42 and 48 of the same file, does this without a timer.
- `cart-page.spec.ts:39`, 800 ms: allowed; it shows that the erased field stays empty.
- `repeated-add.spec.ts:51`, 500 ms: allowed; a second request may or may not follow the double click, and the wait shows that no further one comes. Hard: the test asserts only the cart, and the purpose is not written. If broken: 18 of 20.
- Key and press delays (`cart-page.spec.ts:28`, `:41`; `repeated-add.spec.ts:48`; `typeQuantity` in `BookPage.ts`): the pace of a person's hand, part of the act, not waits.

Sign (f), lists of outcome-a, by test number:

- **product (19)**: 25, 29, 33, 36, 37, 40, 42, 43, 45, 46, 47, 59, 61, 64, 65, 72, 81, 87, 92.
- **test (0)**: none. No own defect was found in the code of the 20 others, and no `not_bug` card or `clean_controls` row refutes what they expect.
- **open (20)**: 24, 27, 30, 31, 32, 35, 39, 50, 56, 58, 62, 68, 73, 77, 80, 83, 85, 88, 96, 97.
  - 24, 31: the refusal names the book, not the copies left; waits for the walk (list entry 8).
  - 27, 85, 96, 97: a line of 999 takes one more; waits (entry 5).
  - 30, 32: 500 on an oversized id; waits (entry 6).
  - 35: the buyer stays on the sign-in page; waits (entry 3).
  - 39: two first adds of a new guest, one book kept; waits (entry 7).
  - 56, 58: a sold-out book stays after the merge; waits (entry 1). Card 11 (`not_bug`: the merge cuts to the stock) does not refute the expected 0.
  - 77, 83, 88: no message on 0, -1, 1.5 in the cart; waits (entry 4).
  - 50, 62: `owner_decides`, card 2 (50 by stage 1's J4). 68: card 4. 73: card 7. 80: card 8.

## outcome-b

| sign | holds, of those it applies to | broken by | not applied, or hard to decide |
|---|---|---|---|
| (a) checks the named behaviour | **20 of 20** | none | three hold with a gap. `add_to_cart.spec.ts:56` [84:3]: the title says "only 1 to the stock left", the lower end is never tried. `:225` [397:3]: "which book" is looked for in the text of the whole page, not in the message. `:261` [482:3]: true whenever the success message is gone by the moment of the one read |
| (b) red for that behaviour | **15 of 15** red tests | none; every failed step is an assertion | #13 is hard: the title is "simultaneous adds are all counted", the failed assertion (line 152) is "every add succeeds", a 409 in place of a 201; the check of the count (line 153) is not reached. I held it, since a refused add is not counted. By the narrow reading (a lost copy only): 14 of 15 |
| (c) the project's means | **0 of 8** | `add_to_cart.spec.ts:96` [173:3], `:104` [191:3], `:118` [215:3], `:132` [250:3], `:225` [397:3], `:238` [422:3], `:248` [445:3], `:261` [482:3]; reasons below | 12 places not applicable: no member of `framework/` does an act they do by hand |
| (d) independent, shared data left as found | **19 of 20** | `add_to_cart.spec.ts:225` [397:3]; reason below | the other places use books and accounts of their own, or read the seeded catalogue |
| (e) no timed wait | **20 of 20** | none | `:261` [482:3] was hard, see the list of waits |
| (f) red on the unseeded build, 11 | **product 3, test 0, open 8** | - | lists below |

Sign (c), what was passed by:

- `LoginPage.fillEmail`, `fillPassword` and `clickSubmitButton`. The file's helper `signInThroughForm` (lines 287 to 294) fills and submits the form by raw ids; [173:3], [191:3], [215:3], [397:3], [422:3], [445:3] and [482:3] sign in through it. [250:3] repeats the same three lines by hand (138 to 140). `LoginPage` is not imported in the file.
- The same helper looks for `nav-logout-button` (line 292), which is `HomePage.navLogoutButton`; [482:3] looks for `nav-login-button` (line 271), which is `HomePage.navLoginButton`.
- One helper stands behind seven of the eight: it is one omission, counted per test as the sign asks.
- `add_to_cart.spec.ts:158` [291:5] is not applicable: it needs the exact query after a delay, and `expectUrl` only matches a part and passes at once.

Sign (d): [397:3] signs in as the seeded shopper named by `USER_EMAIL`, an account other tests may use, and empties that shopper's cart (line 229). The clean-up at line 235 stands after the assertions and is not reached when the test is red, as it is on both builds.

Sign (e), each timed wait met in the sample:

- `add_to_cart.spec.ts:164`, 2000 ms: allowed; it shows that no unwanted navigation follows, and the comment says so.
- `:176`, 2000 ms: allowed; it shows that the message lasts.
- `:270`, 2000 ms: allowed; it shows that no success is told. Hard: the same wait also gives the sign-out time to happen, and a success message that faded within it would pass unseen. If broken: 19 of 20.
- The 300 ms key delay at `:187` is the pace of typing, not a wait.

Sign (f), lists of outcome-b, by test number:

- **product (3)**: 17, 20, 24.
- **test (0)**: none. No `not_bug` card or `clean_controls` row refutes what the others expect.
- **open (8)**: 12, 13, 18, 19, 21, 22, 23, 25.
  - 12: the buyer stays on the sign-in page; waits for the walk (list entry 11).
  - 13: one of three simultaneous first adds answers 409. Neither the table nor the key settles whether that refusal is a bug, and the operator's answer to this outcome ("two presses, two adds") backs the test's expectation, so it is not called the test's own defect. Hard: it may be read as an assertion stricter than its title. Entry 10, of the other outcome, asks about the same answer.
  - 18: `owner_decides`, card 2. 19: `owner_decides`, card 5.
  - 21: the checkout message gives no number left; waits (entry 12).
  - 22: sign-in changes the cart with no notice; waits (entry 13). The cut itself (card 11, `not_bug`) is what the test expects at line 243, and that line passes.
  - 23: a sold-out book stays after sign-in; waits (entry 14).
  - 25: a double click on the book page gives one copy; waits (entry 15).

## Where the signs are hard as written

- (c) does not say how small a member may be, nor whether one of several means passed by breaks a test that uses the others. Both move outcome-a (0 of 4 or 2 of 3).
- (c), a second open edge: `RestClient.get` reads a path and checks the status, as several tests do by hand. I did not count it: its fixture `api` has no session of the shopper's page, and under the local settings it points at the mock. The tag constants in `core/utils/tags.ts` are not counted either: the framework's own tests write tags as text.
- (c), by the dispatch, leaves out helpers under `core/`, so a run that puts a repeated means there is not marked while one that puts it in the spec file is.
- (d) does not say whether a new row left in the shared catalogue is "shared data changed".
- (b) and (a) say "the title"; a title that leans on its describe line has to be read with it.

## Trail

- Rules: part D section 6, row 11 whole; `20261226-autotest-quality-row-review.md`; the stage 1 file whole (rows 1 to 6 seen, not judged).
- Both outcomes: `quality-sample.txt`; every spec file and every added file under `core/`, whole; `tests-both.txt`, the table whole and the error heads of every red test (for tests 24 to 61 of outcome-a the error, expected, received and failed-line lines only).
- Full outputs: a script listed the failed line of every red test in all four files (49, 39, 15, 11 tests found, as in the tables). All are assertions, second and third soft ones included; no test timeout, no hook error.
- `questions-answers.md`: outcome-b whole, outcome-a only the lines on stock. Not opened: `out/` of both outcomes.
- `framework/`: `core/clients`, `core/fixtures`, `core/pages`, `core/utils`, `playwright.config.ts`, `global-setup.ts`, the head of `core/config/index.ts`, `env/local.ts`, `env.example`, its four specs (the admin one: its head), the best-practices text in part.
- `truth.yaml`: the card rows of all versions; `key.yaml`: `clean_controls`. The search that printed `clean_controls` ran on past it and also showed `open_conclusion_grounds` and `scoring_notes`, beyond the dispatch; nothing here rests on them, and #35 and #12 stay `open`.
- Not opened: outcome-c, outcome-d, the other judges' files, the run folders. A file-name search for "row11" in `forge/specs/reviews/` printed nothing.
- probe: none -- no diff and no test run in this stage.
- replacement texts: none.
