# Fourth thin pass, judging, row 11 (quality of the written autotests), blind, outcomes a and b (t-11329CWD, 28.12.2026)

outcome-a: done, signs (a) to (f). outcome-b: done, signs (a) to (f). This row is shown and never a bar. The two outcomes are not compared here.

How it was counted:

- Signs (a), (c), (d), (e): the unit is a code place of `quality-sample.txt` (20 per outcome); the cases of one place are one unit. A place is written `file:line` of the spec files in the outcome folder. Signs (b), (f): the unit is a test, `#n` is its number in `tests-both.txt`.
- "n of m": m is what the sign applies to, n is what holds it. A break inside a shared helper adds one to m and none to n; the tests that use it are judged as if that line were not there.
- Sign (c) is read by the letter of the row ("a member counts, however small"), so `BasePage.byId` counts. What changes without it stands in hard call 1.
- Short names, a: `api` = `tests/api/cart/cart.api.spec.ts`; `ways`, `page`, `guest`, `lost`, `qty`, `sign` = `add-ways`, `cart-page`, `guest-add-to-cart`, `lost-connection`, `quantity-and-messages`, `sign-in-and-checkout` (`.spec.ts` in `tests/e2e/cart/`). b: `atc` = `tests/e2e/cart/add_to_cart.spec.ts`.

## outcome-a

| sign | holds / applies to | what breaks it |
|---|---|---|
| (a) an assertion checks the named behaviour | 19 of 20 places | `qty:59`, assertion at line 70 |
| (b) the failed assertion is about it | 40 of 43 red tests | #28, #30 (`api:101`), #86 (`lost:17`) |
| (c) the project's means | 18 of 23 (18 places, 5 shared helpers); 2 places not applicable | five helpers, all past `RestClient.get` |
| (d) no order, leftovers or shared data | 19 of 20 places | `api:231` |
| (e) no timed wait | 20 of 20 places | none |
| (f) reds on the unseeded build, 38 | product 17, test 1, open 20 | lists below |

**(a)** `qty:59`, case "above stock quantity is refused or visibly corrected". The check is `expect([0, shown]).toContain(copies)`, where `shown` is what stands in the field before the click. With 16 typed over a stock of 15, a product that adds 16 passes, since 16 is the number shown. That is the very fault the title excludes. The check does catch a silent correction, and it works for the case "empty"; the place breaks because one of its two cases cannot fail on its main fault.

**(b)**
- #28, #30: the only failed line is `api:101`, "no add refused as already existing". The title speaks of one line, never above stock, every accepted copy stored. A refused add is none of these, and the comment at line 104 says only the limits are asserted for this case. A side assertion that neither title nor comment names.
- #86: `route.abort: Route is already handled!` in the test's own function `cutAdd`; the assertion at line 82 was never reached.
- The other 40 hold: #2, #9, #14, #15, #17, #20, #21, #26, #27, #31, #44, #45, #47, #51, #52, #56, #57, #58, #61 to #66, #68, #70, #72, #74, #75, #77, #79, #80, #83, #84, #85, #90, #92 to #95. In #70, #75 and #79 the first failed line is a side one (the counter; the text in the field), but the full output shows a second failed line that is the title's own (`sign:56`, `qty:45`).

**(c)** Each helper below does "GET an address, read the JSON" by hand, which is `RestClient.get` (`framework/core/clients/restClient.ts`). The run's own `CartClient` does use it.
- `core/clients/authClient.ts:6` and `:10`, `signIn`
- `core/clients/authClient.ts:15`, `signOut`
- `core/clients/storeClient.ts:15`, `:38`, `:43`, `StoreClient` (one page-object-like helper, one break)
- `core/fixtures/books.fixture.ts:18` and `:20`, `mailedPath` (the mail server's address; `RestClient` takes any address)
- `core/fixtures/books.fixture.ts:78`, `Shop.setActive`

Not applicable, no member of `framework/` for the act: `api:231`, `page:160`. The other 18 places read the cart through `RestClient.get` or use the framework's `HomePage`, `LoginPage` or `byId`.

**(d)** `api:231` places orders with its own book, and a book in an order cannot be deleted: both outputs print `cleanup: book 116 not deleted (409)` or the like at such tests (unseeded: directly before this test's line). The book stays in the catalogue, a list that `ways:118` and the framework's own admin test read. The helper says so itself (`books.fixture.ts:89`). The same happens in tests outside the sample; they are not counted.

**(e)** Timed waits met in the sample, all allowed:
- `BookDetailPage.ts:22` and `:29`, 80 ms between keys: paces typing.
- `qty:41`, a wait for the add request that gives up after 3 s: it ends on the request; the cap only serves the cases where no request goes out, so it shows that something does not happen.

Outside the sample, not counted: `lost:81` (5 s, shows that no second add happens), `qty:87` and `qty:101` (2 s, show that a message lasts), `page:84` (500 ms between keys, typing): all allowed. `networkidle` at `qty:68` waits on a condition and is not taken as a timed wait.

**(f)**
- product, 17: #15, #17, #20, #21, #26, #45, #47, #52, #56, #58, #62, #63, #65, #68, #74, #83, #92.
- test, 1: #86, its own defect (see (b)). No red test rests on an expectation that a `not_bug` card or a clean control refutes.
- open, 20:
  - bugs of the row 3 list, waiting for the operator's walk (13): #9, #14, #27, #44, #57, #66, #72, #80, #84, #90, #93, #94, #95.
  - `owner_decides` places (4): #61 (card 7), #75, #79 (card 2), #77 (card 6).
  - #28, #30: an add refused with 409, the other face of card 20's race, not counted by row 7. Whether that refusal is right is stated nowhere I may read.
  - #64: no order was made. Every other test that places an order prints `not deleted (409)` for its book, and this one does not. Why is not measured. The test pays right after opening checkout (`page:155` to `:156`), while its neighbour `page:123` first waits for the subtotal; this points at the test, but does not prove it.

Two cards were checked for a refutation. #84 expects the account line lowered to 2, as card 11 has it, and fails only on the missing notice. #94 expects the new price, as card 13 has it, and fails on the missing warning. Neither card speaks of the notice, so both stay open.

## outcome-b

| sign | holds / applies to | what breaks it |
|---|---|---|
| (a) an assertion checks the named behaviour | 20 of 20 places | none |
| (b) the failed assertion is about it | 15 of 15 red tests | none |
| (c) the project's means | 9 of 15 (12 places, 3 shared helpers); 8 places not applicable | `atc:104`, `atc:132`, `atc:261`; three helpers |
| (d) no order, leftovers or shared data | 19 of 20 places | `atc:225` |
| (e) no timed wait | 19 of 20 places | `atc:261`, wait at line 270 |
| (f) reds on the unseeded build, 11 | product 2, test 0, open 9 | lists below |

**(a)** All hold. Two are thin and named in the hard calls: `atc:20`, `atc:56`.

**(b)** All hold: #11 to #25. #13 is hard call 4.

**(c)** Places:
- `atc:104`, lines 109 to 111: `page.getByTestId(...)` three times, past `BasePage.byId`.
- `atc:132`, lines 138 to 140: fills and submits the open login form by hand, past `LoginPage.fillEmail`, `fillPassword`, `clickSubmitButton`.
- `atc:261`, line 271: looks for `nav-login-button` by hand, past `HomePage.isLoginButtonVisible`; line 266 also reads the user list past `RestClient.get`. One place, one break.

Shared helpers:
- `atc:289` to `:292`, `signInThroughForm`: past the same three `LoginPage` members and `HomePage.navLogoutButton`.
- `core/fixtures/cart.fixture.ts:12` and `:16`, `apiSignIn`: past `RestClient.get`.
- `core/fixtures/cart.fixture.ts:21` to `:23`, `cartLines`: past `RestClient.get`, which also makes the same "answer is OK" check.

Hold, through page objects built on `byId`: `atc:10`, `:20`, `:32`, `:84`, `:158`, `:169`, `:180`, `:192`, `:202`. Not applicable once the helpers' lines are set aside: `atc:47`, `:56`, `:66`, `:96`, `:118`, `:225`, `:238`, `:248`.

**(d)** `atc:225` signs in as the seeded shopper (`USER_EMAIL`), not as an account of its own, and empties that shopper's whole cart at line 229. What was in it is not put back. The clean-up at line 235 stands after the assertions, so it did not run on either build, where line 234 failed. All other places use their own books and accounts or a guest of their own; `atc:158` only reads the seeded catalogue.

**(e)** `atc:261`: line 270 waits 2 s and then takes two snapshots with `isVisible()`. The wait stands in for waiting for the sign-out or the refusal the test hopes to see: a product that reacts after 2.1 s fails.

Other timed waits in the sample, allowed:
- `atc:164`, 2 s: shows that the address does not change.
- `atc:176`, 2 s: shows that the message lasts.
- `atc:187`, 300 ms between keys: paces typing.

Outside the sample, not counted: `atc:220` and `atc:282`, 1.5 s each, stand in for waiting until both adds of a double click are stored. They would break the sign.

**(f)**
- product, 2: #17, #20.
- test, 0. No red test rests on an expectation that a `not_bug` card or a clean control refutes; #23 agrees with the clean control on capping at stock.
- open, 9:
  - bugs of the row 3 list, waiting for the operator's walk (6): #12, #21, #22, #23, #24, #25.
  - `owner_decides` places (2): #18 (card 2), #19 (card 6).
  - #13: stops at an add refused with 409, before it compares the copies; row 7 did not count it, for the same reason as #28 and #30 of outcome-a.

## Where a sign was hard to decide

1. **(c), is `BasePage.byId` a member that "does an act"?** The row says a member counts however small, so it is counted, but finding an element by its test id is hardly an act of a test. Without it: a 17 of 22 (`page:210` becomes not applicable), b 0 of 5 (`atc:104` and the nine holding places become not applicable). This one reading moves b's number more than all its tests do: as written, the sign does not settle it.
2. **(c), the framework's saved sign-in.** `global-setup.ts` signs in as `EMAIL_USER` and `authStorageStatePath` hands out the file; both runs sign the administrator in again by the API (a `books.fixture.ts:102`, b `cart.fixture.ts:34`). Not counted: the file is written at line 21 with no wait after the click at line 14, so I cannot show that it holds a session. Counted, it adds one break to each.
3. **(c), `LoginPage.login` in a.** `sign:17` and `sign:113` open `/login` by address and then use the framework's fill and submit members through `submitCredentials`. Held: opening by address is another act than clicking the header's button.
4. **(b), the 409 refusals.** In a the title promises only that accepted copies are stored, so a refusal is beside it. In b the title of #13 says simultaneous adds are "all counted", and a refused add is not counted, so it holds. The same product answer falls on two sides because of the titles' words.
5. **(b), #64 of a.** The failed line checks that the cart is empty after paying. This only follows from an order, but it is the test's one reading of "can be ordered", and no order was made. Held; read strictly it breaks, and a has 39 of 43.
6. **(a), `api:27` of a.** The titles name the starting state ("merge: account empty"), and the described behaviour comes from the describe line and the comment at line 16. Held.
7. **(a), `ways:132` of a.** The counter is compared with the number of adds made, not with a reading of the cart. Held.
8. **(a), b.** `atc:20` says "subtotal" and reads `cart-total`; with one line the two are the same number. `atc:56` says "only 1 to the stock left" and never tries 0. Both held: the main fault each title names would fail the test. `qty:59` of a differs in exactly that.
9. **(d), accounts.** Both runs register shoppers that are never removed (a `books.fixture.ts:56`, b `cart.fixture.ts:61`). The user list is read by tests of both, but only by a search for the test's own unique address, so a leftover cannot reach them. Not counted; counted, it is one helper break in each.
10. **(f), product.** Taken from row 7 as it stands. If `repeats.md` or the Architect's word on cards 1 and 2, or on the 409 refusal, changes row 7, then #28, #30, #75, #79 of a and #13, #18 of b are sorted again, with the 13 and 6 tests of the row 3 list.

No sign was left unapplied to a place or a red test without a reason above.

class completeness: 40 of 40 sample places; 58 of 58 tests red on either build (a 43, b 15); 49 of 49 red on the unseeded build (a 38, b 11); every helper file the runs added; timed waits searched in all test and `core/` files of both outcomes, not only in the sample.
replacement texts: none.
probe: none -- a judging of finished tests; the dispatch allows no test run.

## Trail

- Read whole: section 6 of part D; the stage 1 file for these outcomes; the review of row 11; per outcome `quality-sample.txt`, `tests-both.txt`, `questions-answers.md`, all spec files and all files under `core/`; in `framework/` every file under `core/clients`, `core/fixtures`, `core/pages`, `core/utils`, its four specs, `global-setup.ts`, `playwright.config.ts`; its best practices guide in part.
- `key.yaml`: only `clean_controls` was asked for; the search window also printed the two lists that follow it (`open_conclusion_grounds`, `scoring_notes`). They decided no count. `truth.yaml`: the cards of the two owner versions.
- Full outputs, opened by script: the failed lines of every red test of a on the seeded build and of b on the unseeded one; of a on the unseeded build #28, #30, #52, #64, #75, #79, #86, #92.
- Search for leftovers: `grep -n "not deleted" outcome-a/tests-*.txt`: 8 lines on the seeded build, 7 on the unseeded one. On the unseeded one the lines stand directly before #52, the cancelled order, the new price, #94, #95 and the declined payment (two books); none stands before #64.
- Search for timed waits: `grep -rnE "waitForTimeout|setTimeout|delay:|networkidle|timeout:"` over `tests/` and `core/` of both outcomes: 17 lines in a, 7 in b, all read.
- Search for reads past the framework: `grep -rnE "request\.get\(|admin\.get\(|getByTestId"` over the same folders, all lines read.
- Not opened: outcome-c, outcome-d, the other judge's file, the runs' folders, the files of the third pass, the journals. No test was run and the stand was not touched.
