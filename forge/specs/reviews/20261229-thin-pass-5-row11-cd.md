# Fifth thin pass, row 11 (quality of the written autotests), blind, outcome-c and outcome-d (t-11522CWD, 29.12.2026)

Verdict lines (this review judges two sets of tests, not a diff):
- outcome-c row 11: all six signs judged, nothing left out
- outcome-d row 11: all six signs judged, nothing left out
- class completeness: all 20 sampled places of each outcome and every red test (40 and 61) walked, with the shared helpers they use; places outside the sample were judged only under (b) and (f), as the row says
- probe: none -- tests are judged as evidence, no diff; the dispatch forbids tests
- replacement texts: none

How it was counted. Signs (a), (c), (d), (e): per code place of `quality-sample.txt`, its cases together. Signs (b), (f): per test, by the numbers of `tests-both.txt`. A break inside a shared helper adds one to "applies to" and none to "holds". File lines are those of the spec files in the outcome folder. Short names: `cart-*` and `add-*` files stand in `tests/api/cart/` or `tests/e2e/cart/`, as marked.

Two readings used for both outcomes:
- A title names a behaviour when it names something the product does (merge, refuse, return, keep), even if it leaves the result to the assertion. A title that names only a fault or the shopper's act names none; then the comments are read.
- A test with several failed assertions holds (b) when, on each build where it is red, at least one of them is about the named behaviour.

## outcome-c

| sign | holds, of those it applies to | breaks |
|---|---|---|
| (a) | 19 of 20 | e2e `cart-journeys.spec.ts:57`: "server error while adding from the product page" (also card, wishlist) names a fault and an act, not what must follow. The comments at 94 and 96 name it for the dropped connection only; the server error cases have none |
| (b) | 37 of 40 | #16, #18 (api `cart-api.spec.ts:86`): "adds sent at once, first add of a book" and its comment name no expected result; the failed lines 94, 95 check counted copies and the wording of a refusal. #67 (e2e `cart-journeys.spec.ts:103`): the add had arrived; what failed is the book still being on the wishlist, said by neither title nor comment |
| (c) | 13 of 15 (6 API places: not applicable) | e2e `add-to-cart.spec.ts:95` reads `page.url()` itself; `BasePage.expectUrl` checks the page address and was passed by. Shared helper `core/api/ShopApi.ts:146` (the same at 16, 20, 81, 91, 112, 138): GET, check of the status, JSON, by hand; `RestClient.get` does it. Counted once, for the class |
| (d) | 20 of 21 | shared helper `core/fixtures/shop.fixture.ts:33` (`createShopper`): each call registers an account that stays on the stand, as its own comment at 42 says; the users list is read by `cart-api.spec.ts:131` through `setActive` |
| (e) | 19 of 20 | e2e `add-to-cart.spec.ts:245`: 2500 ms before the only reading of the cart. It shows that no second copy comes, but also stands in for waiting for the first one, delayed by 400 ms and awaited by nothing |
| (f) | 35 red on the unseeded build: product 13, test 0, open 22 | lists below |

Timed waits met in the sample, all in e2e:
- `add-to-cart.spec.ts:94` (1500 ms, after the counter has shown 1): the address does not change. Allowed.
- `add-to-cart.spec.ts:208` (1000 ms, after the counter): the focus lasts. Allowed.
- `add-to-cart.spec.ts:238` (400 ms, a slow network) and `:242` (150 ms between two clicks): set up the race. Allowed.
- `add-to-cart.spec.ts:245`: the break above.
- `cart-journeys.spec.ts:97` (3000 ms, after the poll for the first arrival): no second copy comes. Allowed.

(f), by test number:
- product (13): #15, #16, #18, #19, #30, #31, #32, #48, #58, #66, #75, #76, #77
- test (0): none
- open (22):
  - waits for the operator's walk (the entry of the row 3 list): #28 (1); #12, #49, #54, #57 (3); #35, #40 (5); #14 (7); #29, #33 (9); #73, #74 (15); #63 (17); #52, #60 (19); #64 (22)
  - an `owner_decides` place: #36 (card 2); #68 (card 7); #72 (card 6); #79, #80 (card 8)
  - neither: #67. The outcome files it under its dropped connection bug (card 15), stage 1 does not count it there: the add had arrived, the wishlist kept the book. No card or control settles that

## outcome-d

| sign | holds, of those it applies to | breaks |
|---|---|---|
| (a) | 20 of 20 | none |
| (b) | 57 of 61 | #14 (api `cart-concurrency.spec.ts:44`): on the unseeded build only "one accepted, one refused" failed; the title says "leave 999", and the line was 999. On the seeded build line 45, the named one, failed too. #58 (e2e `add-from-book-page.spec.ts:78`): stopped at the field's value; "adds 3" was never reached. #83 (e2e `add-refused.spec.ts:121`): compares confirmations with answered requests; the title compares copies with confirmations. #95 (e2e `wishlist-move.spec.ts:60`): the cart counter failed; the named check, no "Moved to cart" (61), passed |
| (c) | 11 of 15 (7 API places: not applicable) | e2e `add-from-card.spec.ts:21` reads `page.url()` itself, passing by `BasePage.expectUrl`. e2e `cart-checkout.spec.ts:102` calls `page.getByTestId`, passing by `BasePage.byId`. Shared helper `core/clients/shopClient.ts:21` (`read`): GET, check, JSON by hand; `RestClient.get` does it. Shared helper `core/pages/ShopPage.ts:57` (with the locators at 11 and 12): signs out by its own click; `HomePage.clickLogoutButton` does it |
| (d) | 19 of 20 | api `cart-checkout.spec.ts:53`: the order it makes stays in the list of the one shared user, which `:25`, `:43` of the same file and e2e `cart-checkout.spec.ts:76` read |
| (e) | 20 of 20 | none |
| (f) | 57 red on the unseeded build: product 23, test 0, open 34 | lists below |

Timed waits met in the sample:
- `core/pages/BookPage.ts:18` (100 ms per key): paces typing. Allowed.
- `core/pages/CartPage.ts:36` (`settled`): waits until no request has been open for half a second. It follows the requests, and shows that the quiet lasts. Allowed.
- `core/fixtures/shop.fixture.ts:35` (250 ms): the pause between two tries to take the lock of the shared user; the loop ends on the lock, not on the time. Not counted as a break.
- e2e `add-refused.spec.ts:39` holds no wait: it measures how long the message stayed.

(f), by test number:
- product (23): #1, #6, #32, #35, #39, #40, #44, #69, #79, #85, #96, #97, #98, #102, #105, #106, #109, #110, #112, #113, #114, #115, #116 (#110, #112, #114 by the Lead's ruling on card 14)
- test (0): none
- open (34):
  - waits for the operator's walk (the entry of the row 3 list): #14, #25, #82 (4); #76 (6); #70 (8); #91, #99 (10); #17 (12); #42 (12, 13); #47 (13); #65, #67 (16); #101 (18); #33 (20); #104 (21); #54 (23); #27 (24); #36 (25); #43, #52, #55, #57, #66, #93 (26)
  - an `owner_decides` place: #46, #58 (card 2); #95 (card 7); #100, #108 (card 6); #103, #111 (card 8)
  - neither: #78, #81. The outcome files both under BUG-03 (card 3/23): the first key, 1, is saved, so the line becomes 1. Stage 1 does not count them, and its list stands
  - neither: #83, red on this build only. Four confirmations for five answers. Line 118 counts every finished request as an answer, a refused one too, and the outcome's BUG-10 says some simultaneous first adds are refused (card 20). The output does not show whether an add was refused or a confirmation was missed, so neither `test` nor the card is proven

## Hard to decide

The other number stands beside each.
1. (a) and (b), a title with no expected result. If the fault or the act is enough of a name: c (a) 20 of 20, c (b) 39 of 40. If a title must state the result, the merge places break too: c e2e `cart-merge.spec.ts:31` (c (a) 18 of 20) and d api `cart-merge.spec.ts:14` (d (a) 19 of 20).
2. (b), a comment that names the failed check. Held by a comment only: c #47 (190, time on screen), c #48, #58, #66 (94, the app finishes the add) and d #76 (33, which words of a refusal are enough). d #76 is the weakest: its title says only "refuses", and the line did keep its quantity.
3. (b), a test red in different ways on the two builds: d #14. If one build is enough, d has 58 of 61.
4. (b), a step on the way to the named result: d #58. If the field's value counts as part of "typing 3 adds 3", one more holds. c #36 has the same subject and holds, since its quantity check failed too.
5. (c), `RestClient.get` against the added API client. By the row's reading it is a member, so both clients break once. It has no POST, PUT or DELETE, so the added clients were needed anyway. Counted by function instead of by class, c would have four more breaks here: five such functions serve the sampled places (`signIn`, `stockOf`, `orders`, `cartTotal`, `cartLines`; `setActive` serves none).
6. (c), `BasePage.expectUrl` against `page.url()`. In d line 21 the act is the same: the address contains a text. In c line 95 the test compares the query exactly after a wait; `expectUrl` takes a pattern, so it can do that too.
7. (d), accounts left by c. They change a list another test reads, but only by a unique address, so no test can be upset by them. If that is no change: c 20 of 20.
8. (d), the one shared user of d. The `user` fixture empties and fills that user's cart and wishlist, which files running at the same time also use. A lock lets them take turns, so none reads or changes it meanwhile, and I count no break. If a lock is not accepted, the helper `core/fixtures/shop.fixture.ts:86` is one more break: 19 of 21.
9. (f), the price cases c #74 and d #67. Card 13 calls the changed price right. The tests do not ask for the old price: an order refused or stopped passes too. So the card does not refute them, and they stay open.
10. (f), the silent merge change c #29, #33 and d #91, #99. Card 11 and clean control S-C2 call the lowering right; the tests ask only that it is told. Not refuted.

Undecidable as written: none. Row 11 does not say how to read a test whose failed assertions differ between the builds (item 3), nor whether a lock ends "able to run at the same time" (item 8).

## Seam notes

- d: a book that was ordered cannot be deleted. `makeBook` prints "was not deleted (409)" 8 times in each full output, so ordered books stay in the catalogue. The message names no test; by its text `cart-checkout.spec.ts:53` is one of those that order.
- d: in #33 the deletion of the book also failed on the unseeded build (a dropped connection). The focus assertion failed first, so (b) holds.
- d: e2e `add-refused.spec.ts:100` (#82) waits for "added to cart" to be absent, and the notice leaves by itself, so that check passes although the add was accepted. The quantity check at 101 caught it. Stage 1 names the same weakness for #94.
- Sum checks: c 13 + 0 + 22 = 35; d 23 + 0 + 34 = 57, both equal to the heads of `tests-both.txt`.

## Trail

- Read whole: section 6 of part D; the stage 1 file; the row 11 review of 26.12.2026; both `quality-sample.txt`; every spec file and every added or changed file under `core/` of both outcomes; the TypeScript sources of `framework/` except the mock server and the config files of the environments other than local; `truth.yaml`.
- `key.yaml`: the text from `clean_controls` to its end was printed, so `open_conclusion_grounds` and `scoring_notes` were seen beyond the allowed rows. No decision rests on them.
- `tests-both.txt`: c whole; of d the head and the rows of the red tests. For both outcomes a script took every failed assertion with its line from the two full outputs: 75 failures of c (40 + 35) and 117 of d (60 + 57), equal to the heads. Full error blocks were read for d #14, #33, #58, #76, #78, #81, #83, #95.
- Bug files read: d BUG-10 and BUG-16 whole, c 14 whole; d BUG-03 and c 13 by a search.
- Searches over the tests: `getByTestId`, `page.url()`, `data-testid`, `toHaveURL` (hits in both outcomes) and `waitForTimeout`, `setTimeout`, `delay:` (hits in both, helper files included). The hits are the breaks and waits above, or stand outside the sample.
- Not opened: the other two outcomes, the other judges' files, the folders of the runs, the journals, the git history.
- No test run, no stand touched, no file written but this one, apart from a script and its two outputs in the session's scratchpad.
