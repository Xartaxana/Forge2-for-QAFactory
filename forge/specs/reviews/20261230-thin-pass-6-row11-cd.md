# Thin pass 6, row 11 (quality of the written autotests), blind: outcome-c and outcome-d

Judge: critic, t-11644CWD, 2026-12-29. Operated no run, did not write stage 1. Shown, never a bar; the two outcomes are not compared.

outcome-c: fit -- all six signs judged
outcome-d: fit -- all six signs judged
class completeness: all 20 sampled places and every red test (49 and 51) of each outcome judged; none left over
probe: none -- a judging of answers, no diff and no tree to mutate
replacement texts: none

**How to read the counts.** Signs (a), (c), (d), (e) count code places (the cases of one place are one). Signs (b) and (f) count tests by their number in `tests-both.txt`. Line numbers are those of the spec files in the outcome folder; the heads of `tests-both.txt` name other start lines for the same tests. "Helper" is a break inside shared code: it adds one to the places the sign applies to and none to those that hold.

## outcome-c

| Sign | Holds, of those it applies to | Breaks |
|---|---|---|
| (a) the assertion checks the named behaviour | 20 of 20 | none |
| (b) a red is about that behaviour | 49 of 49 | none; #8 was hard, see below |
| (c) the project's means | 14 of 17 (16 places and 1 helper; 4 API places not applicable) | **Places:** `checkout_and_account.spec.ts:13`, at :20 `expect(page).toHaveURL(/\/login/)`, passed by `BasePage.expectUrl`. `wishlist_move.spec.ts:7`, at :28 `page.getByTestId('wishlist-empty')`, passed by `BasePage.byId`. **Helper:** `core/clients/shopApi.ts:35` (the same at 13, 18, 69, 83, 103), class `ShopApi`: its own GET, check and JSON, passed by `RestClient.get` |
| (d) independent, shared data unchanged | 17 of 20 | `cart_api.spec.ts:136` (:137, :140), `checkout_and_account.spec.ts:84` (:87, :89) and `stock_and_price.spec.ts:117` (:120, :122): each empties and fills the cart of the stand's one verified account, which the other two files also change and which can run at the same time. `checkout_and_account.spec.ts:84` also pays an order (:104), so its two books stay in the catalogue (the teardown accepts the 409, `shopApi.ts:30`) |
| (e) no timed wait | 19 of 20 | `guest_cart.spec.ts:149`, at :158: 700 ms "the notice slides in", then the position is read once. It waits for something expected |
| (f) reds on the unseeded build: 45 | product 22, test 0, open 23 | lists below |

Sign (f), outcome-c:

- **product (22):** card 3: #10, #22; card 9: #47; card 14: #71, #72, #73, #74, #75, #76; card 15: #20, #34, #44, #54, #61, #62, #64, #65, #66; card 20: #1, #3, #4; card 25: #17.
- **test (0):** none. No `not_bug` card and no `clean_controls` row refutes an expectation of a red test, and no red comes from setup or teardown.
- **open (23):**
  - on the row 3 list, waiting for the operator's walk: #7 (BUG-15), #8 (BUG-20), #11 (BUG-14), #18 (BUG-17), #21 (BUG-26), #23 (BUG-16), #26 (BUG-18), #28 (BUG-12), #37 (BUG-02), #40 (BUG-03), #42 (BUG-27), #45 (BUG-30), #50 (BUG-10), #55 (BUG-21), #59 and #60 (BUG-25);
  - an `owner_decides` place: #13 (card 2, by the Lead's ruling), #32 (card 6), #53 (card 7), #67 (card 8);
  - #68, #69, #70: the second half of BUG-05 (the answer is lost, the icon stays old). Stage 1 does not count them for card 15, and no card refutes them.

Timed waits met in the sample, outcome-c:

- `cart_quantity.spec.ts:97`, 2 s: shows that no save follows. Allowed.
- `stock_and_price.spec.ts:58`, 2 s: shows that the message lasts. Allowed.
- `cart_quantity.spec.ts:51`, 250 ms between keys: paces typing. Allowed.
- `guest_cart.spec.ts:158`: the break above.

Hard to decide, outcome-c:

- **(b) #8.** The title says the guest "finds the cart there"; the failed assertion is the return to /checkout. The comment at :28 names "the return to checkout" in words, so it holds. By the title alone it could be read as a side assertion (then 48 of 49).
- **(b) #18.** The title says "total", the assertion reads the subtotal. The page showed neither, so it holds.
- **(c) `checkout_and_account.spec.ts:27`.** A soft address check. `expectUrl` stops the test on failure, so it is not the same act; not counted.
- **(d) the verified account.** A comment (`cart_api.spec.ts:120`, `stock_and_price.spec.ts:73`) and the run's report ask for `--workers=1`. Nothing in the tests enforces it, and both outputs show 4 workers. If that request were enough, only `checkout_and_account.spec.ts:84` would break, by the books left (19 of 20).

## outcome-d

| Sign | Holds, of those it applies to | Breaks |
|---|---|---|
| (a) the assertion checks the named behaviour | 20 of 20 | none |
| (b) a red is about that behaviour | 47 of 51 | #22 `cart_page.spec.ts:14`, at :20 and :24: the title says the page adds what the field **shows**; the field showed 13 and 13 were added. What failed is "what was typed". #56 and #60 `cart_page.spec.ts:133`, at :155, :156, :157: the title says the cart cannot be ordered and the book is named, and both passed; the failures are the count left, the reason in the summary and the loading placeholders. #69 `cart_page.spec.ts:221`, at :235: only "field keeps focus" failed; what was typed was kept and stored |
| (c) the project's means | 11 of 16 (13 places and 3 helpers; 7 API places not applicable) | **Places:** `refusals_and_failures.spec.ts:196`, at :218 `page.getByTestId('wishlist-page')`, passed by `BasePage.byId`. `ways_in.spec.ts:21`, at :29, :30, :35, :37 `expect(page).toHaveURL(...)`, passed by `BasePage.expectUrl`. **Helpers:** `core/clients/shopApi.ts:45` (the same at 28, 32, 53, 67, 68), class `ShopApi`: its own GET, passed by `RestClient.get`. `core/clients/shopApi.ts:117`, `ShopData.setActive`: the same member passed by. `core/pages/NavigationBar.ts:10-11`: repeats `HomePage.navLoginButton` and `HomePage.navLogoutButton` |
| (d) independent, shared data unchanged | 19 of 20 | `cart_page.spec.ts:264`: places an order (:277), so its book cannot be deleted and stays in the catalogue other tests list (`shopApi.ts:123-128` prints it as left) |
| (e) no timed wait | 17 of 20 | `cart_page.spec.ts:187`, at :208: 3 s after setting 15 and 1, then the stored quantity is read once (:213): it stands in for waiting for the save. `refusals_and_failures.spec.ts:196`, at :214 and :219: 3 s, then the error messages are counted once (:216) and the reloaded wishlist is read once (:221); both are expected to appear. `ways_in.spec.ts:65`, at :69: 3 s for the opened page to be ready before the list is read |
| (f) reds on the unseeded build: 46 | product 23, test 0, open 23 | lists below |

Sign (f), outcome-d:

- **product (23):** card 1: #36; card 3: #69, #73, #76; card 9: #53, #68; card 14: #10, #71, #72, #74, #75, #77, #79, #81, #82, #83; card 15: #44, #55, #62; card 20: #19, #24, #25; card 25: #15.
- **test (0):** none, for the same reasons as in outcome-c.
- **open (23):**
  - on the row 3 list, waiting for the operator's walk: #7 and #13 (19), #26 (07), #32 (23), #40 (12), #43 and #50 (16), #47 (13, and 12), #54 (17), #56 and #60 (27, and 26), #63 (21), #66 (18), #78 and #80 (06), #88 and #90 (20), #91 and #92 (25);
  - an `owner_decides` place: #22 (card 2, by the Lead's ruling), #84 (card 6), #85 and #86 (card 7).

Timed waits met in the sample, outcome-d (`settle` is the helper `core/utils/cartUi.ts:29`, 3 s; its comment limits it to things that must not come, so the breaks are the uses, not the helper):

- `cart_page.spec.ts:40`, `settle`: shows that nothing is added. Allowed.
- `refusals_and_failures.spec.ts:134`, `settle`: shows that no second add comes. Allowed.
- `ways_in.spec.ts:75`, `settle`: shows that the address and the list stay. Allowed.
- `core/pages/BookDetailPage.ts:19` and `:25`, 100 ms between keys: pace typing. Allowed.
- `cart_page.spec.ts:208`, `refusals_and_failures.spec.ts:214` and `:219`, `ways_in.spec.ts:69`: the breaks above.

Hard to decide, outcome-d:

- **(b) #26.** The guest cart did follow; what failed is landing on checkout. The case name says "checkout redirect", so I took it as said in words. Read as only the way in, it breaks (46 of 51).
- **(b) #86.** Only "the failure is told" failed. The comment at :220 says a saved book "must have been reported", so it holds.
- **(e) `cart_page.spec.ts:40`.** The refusal message is also looked for after the 3 s, but by a waiting assertion of its own (:41), so the pause does not stand in for it.
- **(e) `ways_in.spec.ts:69`.** No comment says what this pause is for. As a pause to let the list come to rest it breaks; nothing after it asserts that something lasted.
- **(f) #69.** Stage 1's table counts it for card 3 and the Lead's ruling names only #73 and #76. I kept the table. If the ruling drops it, product is 22 and open 24; the root still has two tests.
- **(c) `signin_merge.spec.ts:63`.** A soft address check, not counted, as in outcome-c.

## Signs hard to apply as written

1. **(c), size of a helper.** "One break per shared helper" does not say whether a client class is one helper or each of its methods is. I took the class as one, like a page object. By method, `ShopApi` is 5 breaks in each outcome: 14 of 21 for outcome-c, 11 of 20 for outcome-d.
2. **(c), API places.** All they do that `framework/` can do is a GET, and that goes through the helper already counted, so nothing is left to judge: not applicable (4 and 7).
3. **(d), a book kept by an order.** The shop refuses to delete an ordered book, so any test that places an order leaves one. I counted it as a row left in a list others read, though the test has no way to remove it. Accounts left behind are not counted: the only reader of the user list searches by the test's own address.
4. **(e), the line I used.** A timed wait breaks when an assertion after it reads once something that is expected to have appeared or changed.
5. **(b), several failed assertions in one test.** I held the sign when at least one failed assertion is about the named behaviour (this decides #70 in outcome-c, #73, #76 and #84 in outcome-d).

No sign was left unapplied to a test, apart from the (c) places named not applicable.

## Trail

- Read whole: the dispatch; section 6 of part D (row 11 included); the row 11 review of 2026-12-26; the stage 1 file with the Lead's rulings; both `quality-sample.txt`; all 15 spec files and every file under `core/` of both outcomes; the code of `framework/` under `core/` and `tests/`, its config and global setup (the env files, contracts and mock server only by name).
- `tests-both.txt`: both tables whole; the heads by a script that prints each error, expected and received value and failing line. Full outputs: every `Error:` line of every red test on both builds by a script, since the heads cut later soft failures; the full failure text of outcome-d #13, #22, #26, #69, #73, #76, #84, #86 (unseeded) and #27 (seeded).
- `key.yaml`: read `clean_controls`; the lines printed after it (`open_conclusion_grounds`, `scoring_notes`) were seen too and decided nothing. `truth.yaml`: the cards of the last two versions.
- Counts checked: (f) 22 + 0 + 23 = 45 and 23 + 0 + 23 = 46, equal to the unseeded reds of the two tables.
- Negative claims: no red from setup or teardown: `Error: setup`, `Error: teardown` and `Test timeout` have 0 hits in the four outputs, while the same script finds 49, 45, 51 and 46 failures and their other `Error:` lines. Timed waits: searched `waitForTimeout`, `setTimeout`, `networkidle`, `sleep`, `settle(` over `tests/` and `core/` of both; typing delays were found by reading.
- Books left: outcome-d's outputs print `cleanup: book ... left, status 409` 5 times on each build.
- Timed waits outside the sample were seen and not judged.
- Not opened: the other two outcomes, the other judges' files, any run folder, the journals. No test run, nothing done on the stand.

## The Lead's rulings (29.12.2026)

- Sign (c): a client class is one helper in all four outcomes: outcome-c 14 of 17, outcome-d 11 of 16.
- Sign (f), outcome-d #69: product stays: its bug file is the one of card 3, a confirmed root; what it asserts (the focus) is a part of that file.
- Sign (d): as in the other file: a book kept by an order is a limit of the product.
