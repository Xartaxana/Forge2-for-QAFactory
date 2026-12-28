# Fourth thin pass, row 11: quality of the written autotests, blind, outcomes c and d (t-11330CWD, 28.12.2026)

outcome-c: signs (a) to (f) done
outcome-d: signs (a) to (f) done

Shown, never a bar. No score across signs, no comparison of the two outcomes.

How it was counted
- (a), (c), (d), (e): one unit is one code place of `quality-sample.txt` (20 in each outcome; its cases are judged together). (b), (f): one unit is one test number of `tests-both.txt`.
- A break inside a shared helper adds one to the tests the sign applies to and none to those that hold it; the tests that use the helper are judged as if that line were not there. One helper function is one break. Only helpers a sampled place reaches are counted.
- (c) is read by the letter of the row ("a member counts, however small"). Three members of `framework/` need that letter: `BasePage.byId` (core/pages/BasePage.ts:4), `BasePage.expectUrl` (:5), `RestClient.get` (core/clients/restClient.ts:7: GET, check OK, return JSON; the class takes any request context and address, so the same user and address can be given). The other counts stand under each table.
- File names are shortened: no folder, no `.spec.ts`. Line numbers are those of the files in the outcome folder.

## outcome-c

| sign | tests that hold it, of those it applies to | tests that break it |
|---|---|---|
| (a) assertion checks the named behaviour | 20 of 20 | none |
| (b) red for the named behaviour | 22 of 22 | none |
| (c) the project's means | 3 of 14 (11 places and 3 helpers; 9 places not applicable) | 8 places, 3 helpers, list below |
| (d) independent, shared data unchanged | 18 of 21 (20 places and 1 hook) | cart-consumers:37, checkout-from-cart:18, hook checkout-from-cart:15 |
| (e) no timed wait | 19 of 20 | cart-rules:19 (line 33) |
| (f) red on the unseeded build, sorted | product 6, test 0, open 13, of 19 | lists below |

(a) Notes, no break:
- add-to-cart:20: "the right subtotal" is read from `cart-total` (line 30), not from the line's own subtotal. With one book in the cart the two are equal, so a wrong line subtotal beside a right total would pass.
- cart-rules:54: any toast satisfies "with a message" (line 60).
- cart-rules:19: the notice is searched in the whole page text (line 39), as its comment says.

(b) Each of the 22 red tests (3, 13 to 33) fails at an `expect` on what its title names, on each build where it is red. The failed lines are the same on both builds. No action, setup or leftover failed.

(c) Breaks, each with the member passed by:
- cart:35, line 40: GET of the cart total and its JSON by hand; `RestClient.get`.
- checkout-from-cart:18, line 21: GET of the orders and its JSON by hand; `RestClient.get`.
- cart-session:7, lines 12 to 14: the sign-in form by raw test ids; `LoginPage.fillEmail`, `fillPassword`, `clickSubmitButton`. Line 16: `HomePage.navLogoutButton`. Line 17: `expectUrl`.
- add-to-cart:92, line 102: the logout click; `HomePage.clickLogoutButton`. Lines 100 and 110: `HomePage.navLogoutButton`. The form itself goes through `LoginPage`.
- add-to-cart:73, line 79: `expectUrl`; line 76: `byId`.
- By `byId` alone: add-to-cart:10 (lines 13, 14, 16), cart-rules:19 (line 36), cart-session:39 (line 43).
- Helpers, core/fixtures/cart.fixture.ts, each a GET with JSON by hand that repeats `RestClient.get`: `signIn` (lines 16, 20), `cartLines` (line 25), `updateBook` (line 61).
- Hold: add-to-cart:20, :43, :51 (their page objects extend `BasePage` and take elements by `byId`).
- Not applicable, no member does an act of the test itself: cart:5, :14, :43, :66; cart-consumers:9, :24, :37; cart-rules:9, :54.
- Other counts: without `byId` 0 of 8; without `RestClient.get` 3 of 9; without both 0 of 3 (add-to-cart:73, :92, cart-session:7).

(d) Breaks:
- cart-consumers:37, lines 40 to 43 and 46: signs in as the one seeded shopper, empties that shopper's cart, adds and orders. checkout-from-cart does the same with the same shopper and can run at the same time: `mode: 'default'` orders tests inside one file only, the framework's config sets no limit of workers, and both judged runs used 4. If the order goes through, the free book also stays in the catalogue (next point).
- checkout-from-cart:18, lines 26 to 29: the same shared cart, and orders counted before and after: an order placed meanwhile by cart-consumers (:37, :49) changes the count. It also leaves orders and a book behind: the shop refuses to delete an ordered book, and `createBook` (cart.fixture.ts:54) does not look at the answer.
- Hook checkout-from-cart:15 (`beforeEach`): empties the same shopper's cart, which can take away the cart cart-consumers is about to order.
- No break: accounts registered and never removed (no test reads that list); books created and deleted by the same test; add-to-cart:73 reads the shared catalogue only.

(e) Timed waits in the sample:
- cart-rules:19, line 33 (1500 ms): BREAK. It stands before the page text is read for a notice that is expected to appear.
- add-to-cart:51, line 60 (2000 ms): allowed, shows that the message lasts; the comment says so.
- add-to-cart:73, line 78 (1500 ms): allowed, shows that a wrong navigation does not happen.
- core/pages/CartPage.ts:19 (300 ms a key, used by cart-rules:54): allowed, pace of typing.
- Outside the sample, not counted: cart-consumers:61 (50 ms, sets up a race), cart-rules:50 (1500 ms) and cart-session:35 (1000 ms), both to show that something does not happen. All three are of the allowed kinds.

(f) By test number:
- product (6): 13, 23, 24, 27, 28, 31.
- test (0): none.
- open (13):
  - 3 (BUG-17), 14 (BUG-11), 15 and 19 (BUG-12), 16 (BUG-19), 17 (BUG-18), 20 (BUG-15), 21 (BUG-21), 25 (BUG-14), 26 (BUG-2), 29 (BUG-22): the bug is on the row 3 list and waits for the operator's walk.
  - 18 (card 2) and 32 (card 6): owner_decides places. No walk settles these two.
- Near a refutation, looked at and left open: 26 is not card 13 (`not_bug`). That card is the price in the cart following the book; the test asks that the sum charged be the sum shown. 28 is product on stage 1's reading J1; without J1 it would be open.

## outcome-d

| sign | tests that hold it, of those it applies to | tests that break it |
|---|---|---|
| (a) assertion checks the named behaviour | 20 of 20 | none |
| (b) red for the named behaviour | 30 of 31 | test 24, cart-sign-in:12 (line 41) |
| (c) the project's means | 11 of 17 (15 places and 2 helpers; 5 places not applicable) | 4 places, 2 helpers, list below |
| (d) independent, shared data unchanged | 19 of 20 | cart-network-checkout:114 |
| (e) no timed wait | 20 of 20 | none |
| (f) red on the unseeded build, sorted | product 16, test 0, open 11, of 27 | lists below |

(a) Notes, no break:
- add-to-cart:9: "keeps the view" is checked as the page address (line 30), not as the books shown.
- cart-page:12, case "zero does not change the order": the poll (line 20) is met at once by the old value; what proves the case is the field after the reload (line 22).

(b) Break: test 24, "the guest cart follows sign-in via proceed to checkout". The cart assertions (lines 39 and 40) pass on both builds. The failed one (line 41) asks for the checkout address: a second behaviour that neither the title nor a comment says; the title names checkout only as the route to sign-in. The other 30 red tests (4, 5, 10, 15, 17, 23, 29, 30, 31, 34, 35, 36, 39, 41, 43, 44, 46, 47, 50, 52, 53, 54, 56 to 62, 64) fail at an `expect` on what the title names, on each build where they are red.

(c) Breaks, each with the member passed by:
- add-to-cart:9, line 16 (the category case): `expectUrl`.
- cart-sign-in:12, line 41: `expectUrl`.
- cart-api:103, line 110: GET of the cart total and its JSON by hand; `RestClient.get`.
- cart-network-checkout:114, line 124: GET of the orders and its JSON by hand; `RestClient.get`.
- Helpers, core/clients/cartClient.ts, each a GET with JSON by hand that repeats `RestClient.get`: `signIn` (lines 14, 21), `lines` (line 31).
- Hold: add-to-cart:82, :149, :188; cart-network-checkout:33, :62; cart-page:12, :26, :71, :122 (page objects on `BasePage.byId`); cart-sign-in:64 and :119 (`LoginPage` and `HomePage`).
- Not applicable, no member does an act of the test itself: cart-api:8, :23, :57; cart-merge:9, :69.
- Not counted as repeats: `savedBookIds` (cartClient.ts:54) returns the raw text, not JSON; the mail calls of the `signedIn` fixture (cart.fixture.ts:46, 51) go to the mail service, not to the app.
- Other counts: without `byId` 2 of 8; without `RestClient.get` 12 of 14 (cart-network-checkout:114 then holds by its page object); without both 2 of 4 (hold cart-sign-in:64, :119; break add-to-cart:9, cart-sign-in:12).

(d) Break: cart-network-checkout:114, line 122: the paid order makes its books undeletable, so they stay in the catalogue, a list add-to-cart:9 and others read. The clean-up knows it and accepts the refusal (cart.fixture.ts:104 and 105). The account, the cart and the orders are the test's own. No other sampled place touches data another test reads: each makes its own books, visitors and accounts, and `setBook` is called on the test's own books. The six views of add-to-cart:9 press the first enabled button of the shared catalogue: reading, no break.

(e) Timed waits in the sample: only the pace of typing, allowed: core/pages/ShopPages.ts:36 (80 ms a key, used by add-to-cart:82) and :58 (400 ms a key, used by cart-page:12). `waitForLoadState('networkidle')` (cart-page:19) waits for a state, not for a time, and is not counted. Outside the sample: add-to-cart:116 (2000 ms) shows that a message lasts, allowed.

(f) By test number:
- product (16): 17, 23, 29, 31, 35, 36, 44, 46, 47, 50, 52, 56, 57, 60, 61, 62.
- test (0): none.
- open (11):
  - 5 (file 16), 24 (file 03), 30 (file 18), 53 (file 07), 59 (file 02), 64 (file 11): the bug is on the row 3 list and waits for the operator's walk.
  - 39 and 43 (card 6), 41 (card 7), 58 (card 8): owner_decides places. No walk settles these four.
  - 54 (the deactivated account of file 17): not on the row 3 list and on no card; only the operator's answer to this outcome calls it a bug. Nothing planned settles it.
- Near a refutation, looked at and left open: 59 against card 11 (`not_bug`) and clean control S-C2. The test accepts the lowered quantity (lines 180 and 183 ask for it) and asks only that the shopper be told.

## Where a sign was hard to decide

- (c), what is "an act". By the letter, `BasePage.byId` is a member that takes an element by its test id, so every raw `page.getByTestId` in a test breaks and every page object holds. If taking an element is no act of its own, many places become not applicable; the counts move most here, so the other counts are given. `RestClient.get` is the second doubt: the framework's ready `api` fixture is bound to another user, only the class fits. The row should say whether `byId` counts and whether a class counts when its ready fixture does not fit.
- (c), a reused address check. `expectUrl` takes text and makes a pattern of it, so it does the same check as `toHaveURL` with a pattern; it was not counted where a test compares the whole address (outcome-d, add-to-cart:30).
- (d), a hook and a test that touch one shared cart. By the letter the hook is one break and the test, judged without it, still breaks by its own lines. Without the hook the count of outcome-c is 18 of 20.
- (d), ordered books. Any test that places a real order breaks the sign on this product, since such a book cannot be deleted.
- (f), "open" holds two kinds: a bug that waits for the walk, and a place no walk decides (c: 18, 32; d: 39, 41, 43, 54, 58).
- No sign was impossible to apply to a test.

## Trail

- Read whole: row 11 in section 6 of the spec, the stage 1 file, the row review, `truth.yaml`; both `quality-sample.txt`, `tests-both.txt` and `questions-answers.md`; every test file and every added or changed file under `core/` of c and d; of `framework/`: all of `core/` except the env files, contracts and mock server, which were not needed, its four tests, the config, the global setup.
- `key.yaml`: `clean_controls`; the printed window also showed the lines after it (`open_conclusion_grounds`, `scoring_notes`). No count rests on them.
- Failed lines: a script listed the marked line of every error block in the four full outputs of c and d; 22, 19, 31 and 27 tests, equal to the heads of `tests-both.txt`. The lists of (f) add up: 6 + 0 + 13 = 19; 16 + 0 + 11 = 27.
- Timed waits: a search for `waitForTimeout`, `setTimeout(`, `delay:`, `networkidle`, `setInterval`, `sleep` over tests and `core/` of c and d; it found the waits named above in both, which is its positive control.
- Ordered books cannot be deleted: the comment in outcome-d's cart.fixture.ts:104, and `deleteBook` in `src/lib/services/bookService.ts` (lines 186 to 190) of the product's sources in the stand folder, read only.
- Slip against the dispatch: one search with the pattern `outcome-?` also ran over the other two outcome folders and printed lines of their tests, helpers and seeded output. None was opened further and none is used here; the reading of (c) had been set before it. The names of copies inside the stand folder (`arm-factory`, `arm-free`) were also printed; nothing ties them to an outcome letter.
- Not opened: the other judges' files, the run folders and measure folders the dispatch names, the journals. No test was run; the stand was not touched.
- probe: none -- a scoring of outcomes, no code under review; the dispatch forbids tests.
- replacement texts: none.
- class completeness: each sign was walked over all 20 places and every red test of its outcome; breaks seen outside the sample are not counted.
