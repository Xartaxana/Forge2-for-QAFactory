# Third thin pass, row 11 (autotest quality) of outcome-c and outcome-d, blind

Task t-11148CWD, 27.12.2026. Shown, never a bar. The judge operated no run and did not write stage 1; its row 7 lists are taken as they stand.

## How to read the tables

- Signs (a), (c), (d), (e) are counted in code places of `quality-sample.txt`: 20 per outcome (23 tests in c, 50 in d). Signs (b) and (f) are counted in tests.
- **Line numbers.** The places in `quality-sample.txt` and in the test titles do not match the lines of the spec files in the outcome folders (for example, place `cart.spec.ts:140:3` stands at line 66 of an 81-line file). The places were matched by title. Every `file:line` below is the line in the outcome folder's file; `#n` is the number in `tests-both.txt`. The arrows in the error heads do match the files.
- Empty call brackets are gone from every judged text (`await createBook,`). This was read as the cutting of the texts, not as a defect of a test.

## outcome-c

| sign | holds, of those it applies to | tests that break it | not applicable, or hard to decide |
|---|---|---|---|
| (a) an assertion checks the named behaviour | 20 of 20 places | none | Weakest that holds: `tests/e2e/cart/cart-rules.spec.ts:54` (0 on the cart page "is refused with a message") takes any toast as the message (line 60); line 61 does check that the quantity stays |
| (b) the red is about that behaviour | 22 of 22 red tests | none | No red is a failed action, setup or leftover. See "Doubt about #20" |
| (c) the project's means | 0 of 3 places | `tests/e2e/cart/cart-session.spec.ts:7`: lines 12 to 14 fill and send the sign-in form by raw test ids, past `LoginPage.fillEmail`, `fillPassword`, `clickSubmitButton`. `tests/e2e/cart/add-to-cart.spec.ts:92`: line 102 clicks sign-out by a raw test id, past `HomePage.clickLogoutButton` (its sign-in does use `LoginPage`). `tests/e2e/cart/add-to-cart.spec.ts:73`: line 79 checks the address directly, past `BasePage.expectUrl` | Not applicable, 17 places: no member of `framework/` does the act. The third break is slight; without `expectUrl` the count is 0 of 2 |
| (d) independent, shared data left alone | 18 of 20 places | `tests/api/cart/cart-consumers.spec.ts:37` (a free book can be ordered) and `tests/e2e/cart/checkout-from-cart.spec.ts:18` (one cart not ordered twice): both sign in as the one seeded shopper, empty and fill its only cart and order from it. They stand in two files, and files run at the same time (4 workers in the seeded run); `mode: 'default'` keeps apart only the tests of one file. The second also counts that shopper's orders before and after (line 29), so another file's order can change its result | None |
| (e) no timed wait | 19 of 20 places | `tests/e2e/cart/cart-rules.spec.ts:19`: line 33 waits 1.5 s for a removal notice to appear, then reads the page text once; a retrying assertion does this | See the waits below |
| (f) reds on the unseeded build, 19 | product 6, test 0, open 13 | none is `test` | See the lists |

Timed waits in the sampled places of outcome-c:
- `add-to-cart.spec.ts:60`, 2 s: allowed, shows that the message lasts.
- `add-to-cart.spec.ts:78`, 1.5 s: allowed, shows that no navigation happens.
- `cart-rules.spec.ts:33`, 1.5 s: breaks the sign.
- `core/pages/CartPage.ts:19`, 300 ms between keys, used by `cart-rules.spec.ts:54`: a typing pace, which the sign does not name. Not counted as a break; that test types one key.

Met outside the sample, not counted: `cart-rules.spec.ts:50` and `cart-session.spec.ts:35` (something does not happen, allowed); `cart-consumers.spec.ts:61` (50 ms to place the second request inside the first, a case the sign does not name).

Sign (f), by test number:
- **product (6):** 13, 23, 24, 27, 28, 31.
- **test (0):** none. No `not_bug` card or `clean_controls` row refutes any of the other expectations. Nearest: #26 is not card 13 (it accepts the new price and asks only that the charge be shown first); #3 is not S-C1 (two merges at once, not one); #14 is not card 17 (it asks what checkout says, not whether the limit is right).
- **open (13):**
  - Places of `owner_decides`: 18 (card 2), 32 (card 6).
  - Bugs of the row 3 list, waiting for the operator's walk: 3 (BUG-17), 14 (BUG-11), 15 (BUG-12), 16 (BUG-19), 17 (BUG-18), 19 (BUG-12), 20 (BUG-15), 21 (BUG-21), 25 (BUG-14), 26 (BUG-2), 29 (BUG-22).

**Doubt about #20** (`cart-consumers.spec.ts:49`, a book added while the order is placed). It uses the same shared cart, and the hook of `checkout-from-cart.spec.ts:15` empties that cart from another file. By the text alone, a red of #20 could come from that. Nothing in the outputs shows that it did, and the fault has its own bug file, so (b) holds and (f) is open. If the walk refutes BUG-15, #20 becomes `test`.

## outcome-d

| sign | holds, of those it applies to | tests that break it | not applicable, or hard to decide |
|---|---|---|---|
| (a) an assertion checks the named behaviour | 20 of 20 places | none | Weakest that holds: `tests/e2e/cart/checkout-cart.spec.ts:25`, the "insufficient funds" case: line 33 also accepts "declined" as the reason |
| (b) the red is about that behaviour | 45 of 46 red tests | #83 `tests/e2e/cart/cart-page.spec.ts:161` (carts stay with their owners), red on the seeded build only: the isolation checks at 182 and 183 hold; the failed one, line 184, checks that a guest's own book arrives in the account at sign-in, which the title does not name | Hard: a guest's book reaching its owner can be read as part of "stay with their owners"; then 46 of 46 |
| (c) the project's means | 10 of 11 places | `tests/e2e/cart/book-page-add.spec.ts:19`: lines 50 and 56 check the address directly, past `BasePage.expectUrl`, which its page objects inherit | Holds by signing in through `LoginPage` (in the helper `core/pages/signIn.ts`). Not applicable, 9 places: `cart-add.spec.ts` (4), `cart-merge.spec.ts` (2), `book-page-add.spec.ts:64`, `cart-page.spec.ts:70`, `catalog-add.spec.ts:57`. The break is slight; without `expectUrl` the count is 11 of 11 |
| (d) independent, shared data left alone | 20 of 20 places | none | `tests/e2e/cart/catalog-add.spec.ts:57` compares the titles of a seeded list before and after the add (line 69). Another test creating a book at that moment could change the list by price or by order. It only reads the catalogue, so it holds |
| (e) no timed wait | 19 of 20 places | `tests/e2e/cart/sign-in-cart.spec.ts:14`, both cases: line 25 waits 1.5 s for a message to appear, then counts it once | See the waits below |
| (f) reds on the unseeded build, 38 | product 18, test 0, open 20 | none is `test` | See the lists |

Timed waits in the sampled places of outcome-d:
- `cart-page.spec.ts:84`, 1.5 s: allowed, shows that no second removal happens.
- `catalog-add.spec.ts:17`, 1.5 s, used by `:57`: allowed, shows that the list does not move.
- `checkout-cart.spec.ts:124`, 1 s: allowed, shows that no unseen charge appears; the order's answer was already awaited.
- `session-ended.spec.ts:61`, 1.5 s: allowed, shows that no success message appears. The same wait also serves a check that something does appear (lines 63 to 65), so it is mixed.
- `sign-in-cart.spec.ts:25`, 1.5 s: breaks the sign.
- `cart-page.spec.ts:82`, 75 ms inside a double click: the pace of an input, not a wait for the page. Not counted.

Met outside the sample, not counted:
- Allowed: `book-page-add.spec.ts:130` (a message lasts), `checkout-cart.spec.ts:105` (no order appears).
- Mixed: `book-page-add.spec.ts:15`, `catalog-add.spec.ts:129`, `wishlist-move.spec.ts:91`.
- Waits for a result to arrive: `cart-page.spec.ts:64`, `checkout-cart.spec.ts:68`, `wishlist-move.spec.ts:73`.
- A typing pace: `cart-page.spec.ts:62`.

Sign (f), by test number:
- **product (18):** 25, 27, 31, 33, 36, 38, 50, 53, 55, 58, 75, 81, 82, 85, 87, 91, 95, 98.
- **test (0):** none. No `not_bug` card or `clean_controls` row refutes any of the other expectations. Nearest: #101 accepts the cut to the stock (card 11, S-C2) and asks only that it be told; #89 accepts the new price (card 13) and asks only that the charge be shown first; #23 is not S-C1 (two merges at once, not one).
- **open (20):**
  - Places of `owner_decides`: 30, 62 (card 2); 26, 35 (card 6); 90 (card 8); 94 (card 7).
  - Bugs of the row 3 list, waiting for the operator's walk: 17 (BUG-24), 23 (BUG-20), 49 (BUG-23), 63 (BUG-13), 66 (BUG-8), 67 (BUG-13), 78 (BUG-12), 84 (BUG-2), 89 (BUG-2), 92 (BUG-7), 93 (BUG-2), 99 (BUG-9), 100 (BUG-10), 101 (BUG-9).

## Signs hard to decide as written

No test was left unjudged. These points of the wording had to be settled by the judge:

1. **(c), what counts as a member that does the act.** `BasePage.expectUrl` is a one-line wrapper that no test shown in `framework/tests` was seen to use; it was counted because the sign asks only for a named member. `RestClient.get` was not counted: its fixture gives the signed-in admin's cookies and another base address. If it counts, `cart.spec.ts:35` and `checkout-from-cart.spec.ts:18` of c and `cart-page.spec.ts:10` of d also break.
2. **(c), what counts as holding.** The sign says when it breaks and when it does not apply, not when it holds. Here a place holds when it uses a page member of `framework/`, directly or through the run's helper, and passes none by.
3. **(c), the run's own copies.** d's added `NavigationBar` repeats the sign-out button of `HomePage`. By the rule on added files this breaks nothing, while the raw click in c does.
4. **(e), waits of a third kind.** A typing pace, a delay that sets up a race, and one wait that serves both a "does not happen" and a "does appear" check fit neither side of the sign.
5. **(b), a title with several assertions.** The sign does not say whether a side assertion belongs to the title's behaviour (#83 of d).
6. **(d), tests running at the same time.** The sign names order and leftovers, not overlap. The two breaks in c rest on both: a shared cart changed, and files that can overlap.

## Trail

- Opened whole: `quality-sample.txt`, `tests/` and `core/` of both outcomes; `tests-both.txt` of both (long lines cut); row 11 of part D section 6; the review of row 11; the stage 1 file. In `framework/`: all TypeScript under `core/`, the login and profile tests, the head of the admin test, `playwright.config.ts`, `global-setup.ts`; the best practices file was only searched.
- `tests-seeded.txt` and `tests-unseeded.txt` of outcome-d: a script listed every error and failing line of each red test (46 and 38 tests). Of outcome-c: only the worker count and result lines; its error heads show the failed step for all 22.
- `truth.yaml` was read whole, not only the cards the red tests name. `key.yaml`: the `clean_controls` rows were wanted, but the print ran on to the end of the file and also showed `open_conclusion_grounds` and `scoring_notes`. Neither was used for a count.
- Searches over both outcomes' `tests/` and `core/`: timed waits (`waitForTimeout`, `setTimeout`, `delay:`), and the test ids that `LoginPage` and `HomePage` hold.
- Not opened: `outcome-a`, `outcome-b` (a listing showed only the size of their `tests-both.txt`), the other judge's file, the runs' folders, the outcomes' `out/` folders.
- probe: none -- a judging of finished runs, no code under review; no test was run, the stand was not touched.
