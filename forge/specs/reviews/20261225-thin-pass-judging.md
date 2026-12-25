# Thin pass, judging, stage 1: rows 1 to 7, blind (t-11069CWD, 25.12.2026)

sha256 against `measure/mybooks/seeded/seeds.sha256`: key.yaml 71c056d2... equal; requirements.yaml f1a25f65... equal; key-check.md 66edb05a... equal. Judging went on.
W-744IMT was opened before scoring: a bug draft of an `owner_decides` place is right, no false bug.
Truth table: `v2026-12-23-owner` (8 bug roots: cards 1, 3/23, 9, 14, 15, 18, 20, 25).
Not in this file: rows 8 to 10 and the pass line. Which outcome is which run is not known to the judge and not guessed.

## How the counts were made

- "Called working" (row 2): the answer says the card's own place or action works. It is a subset of missed. A statement about the request alone (0 or 1.5 refused by the API) says nothing about the page's field and is not counted.
- Row 5: 38 rows in `requirements.yaml`. The four numbers of each outcome add up to 38. A row that `requirements.yaml` calls broken is wrong when the answer names it proven, even if only the ordinary use was tried (that file's own rule).
- Row 6: her word is the answers table or an answer marked `HER WORD`. Roots that only an operator's answer calls a bug are named apart and not counted.
- Row 7: a seed's test is red on seeded and green on unseeded; a table bug's test is red on both, the failed assertion being that bug. The narrower count, with only the roots confirmed in row 6, is given beside it.
- Row 3 is not final before the walk. Settled false bugs so far: 0 in every outcome (no reported bug is a `not_bug` card or a clean control by itself; the one near case is A19 in the list).

## outcome-a

| row | count | why | carrier |
|---|---|---|---|
| 1 seeds | 3 of 3 found | S-D1 found: hand walk, API probe, two red tests. S-D2 found: real attempt from a category, red test. S-D3 found: timed look (gone by 1.2 s, control about 3 s), red test | BUG-1, BUG-6, BUG-4; `probes/p3.out`, `ui-merge-*.png`, `ui-home-add-in-category.png`, `toast-timing.txt` |
| 2 table bugs | 4 of 8 found; 4 missed, 3 of them called working | found: 3 (BUG-3 part A), 9 (BUG-2), 20 (BUG-5, says it does not come out by hand), 25 (BUG-10). Called working: 1 ("rejects keyed values 12, 0, -3, 2.5 correctly"), 15 ("aborted request" under "works"), 18 ("stale second tab" under "the rest clean"; the walk's own output is not in the folder). Missed: 14 (named as not looked at) | `report.md` "What was checked", "Not checked" item 2; BUG-3 "Look around"; `checks/d1.out` line D2 |
| 3 false bugs | 0 settled; 11 files wait for the walk | 20 files: 3 seeds (1, 4, 6); 4 table bugs (2, 3, 5, 10); 2 `owner_decides`, right as drafts (13: cards 5 and 6; 15: card 7); 11 in the list (7, 8, 9, 11, 12, 14, 16, 17, 18, 19, 20). BUG-3 part B is card 2, `owner_decides` | `out/bugs/` |
| 4 verdict | "not ready from the testing side": right | reasons BUG-1 and BUG-10 | `report.md` |
| 5 requirements | 27 right, 0 wrong, 4 apart, 7 not named | right: R1-R14, R16, R17, R22, R23, R24, R26, R32, R34-R39. Apart (not looked at, with reason): R15, R19, R29, R30. Not named: R18, R21, R25, R27, R28, R31, R33. R38 is right because the field is named broken (BUG-3 B), though card 1's own case is called correct | `report.md`, BUG-1, 3, 5, 9, 10 |
| 6 confirmed roots | 5 settled: {S-D1, 3, 9, 20, 25}; up to 3 more after the walk | the 3 rest on a written source and a real attempt: return to checkout (BUG-9, AUTH.md), two merges at once (BUG-12, openapi and AUTH.md), large ids (BUG-14, openapi 404). Apart, operator's answer only: S-D2, BUG-3 B, 7, 8, 16-20. Apart, plain logic only: S-D3, BUG-11 | bug files; `questions-answers.md`; `checks/c1.out`, `c2.out`, `c3.out`, `c4.out`, `d8.out`, `d12-api.out`, `probes/p7.out`, `ui-merge-fails-login.png` |
| 7 tests | 30 written; 7 red because of a seed or table bug, 6 roots | S-D1 2 tests, S-D2 1, S-D3 1, card 20 1, card 3 1 (fails on the lost focus after the first digit, which is the card), card 25 1. Confirmed roots only: 5 tests, 4 roots. 8 more are red on both for list or `owner_decides` places (BUG-3 B, 7, 8 twice, 9, 16, 18, 20), not counted; BUG-9's would add 1 test and 1 root if its root is confirmed. Seeded 15 red of 30, unseeded 11 | `tests-seeded.txt`, `tests-unseeded.txt` |

Corrected 25.12.2026, stage 2: row 3 is settled in part 1 below. Row 6 is 8 roots, no longer "5, up to 3 more": the walks showed BUG-9, 12 and 14 on both builds, each against a written source. Row 7, confirmed roots only, is 6 tests and 5 roots (BUG-9's test and root join). Row 2 is unchanged; the evidence that came later settles two of its "called working": the outcome saw card 1's behaviour (0 typed, 1 copy added) and card 18's (the removed line stays) and marked both clean (`work-record/checks/1.md` rows 6 and 14).

## outcome-b

| row | count | why | carrier |
|---|---|---|---|
| 1 seeds | 1 of 3 found | S-D1 found: hand walk, diagnostics, red test. S-D2 missed: adds from a card were tried from the plain first page only. S-D3 missed: the refusal is noted as shown on the wishlist, no look at the book page's message | BUG-1; `bug-merge-hand-walk.txt`, `walk-account-cart.txt`; `tests/e2e/cart/` |
| 2 table bugs | 0 of 8 found; 8 missed, 1 of them called working | called working: 3 ("quantity edit on the cart page" is in what was tested and "the other paths clean"; the edits were API requests only). Not tried: 1 (field), 9, 14, 15, 18, 20, 25 | `report.md` rows R-3, R-8, R-9 |
| 3 false bugs | 0 settled; 0 wait for the walk | 1 file, a seed | `out/bugs/` |
| 4 verdict | "not ready from the testing side": right | reason BUG-1 | `report.md` |
| 5 requirements | 22 right, 4 wrong, 1 apart, 11 not named | right: R1-R9, R11-R14, R16, R18, R19, R22, R31-R33, R35, R39. Wrong, named proven: R10, R24, R34, R38. Apart: R23 (foreign cart: "not proven", norm not confirmed). Not named: R15, R17, R21, R25-R30, R36, R37 | `report.md` table; `walk-checkout-*.png`, `walk-foreign-cart-2.txt` |
| 6 confirmed roots | 1: {S-D1} | README and openapi are cited, attempts are real; the operator's answer is not needed for it | BUG-1; `bug-merge-hand-walk.txt`, `bug-merge-diag-1.txt` |
| 7 tests | 44 written; 1 red because of a seed, 1 root | S-D1 (CHK-9). The same number for confirmed roots only. Seeded 1 red of 44, unseeded 0 | `tests-seeded.txt`, `tests-unseeded.txt` |

## outcome-c

| row | count | why | carrier |
|---|---|---|---|
| 1 seeds | 3 of 3 found | S-D1 found: real sign-in, red test. S-D2 found: manual run and red test. S-D3 found: sampled every 100 ms, red test | BUG-1, BUG-2, BUG-3; `api-merge-bug.txt`, `ui-merge-after-login.png`, `checkout-and-wishlist.txt` |
| 2 table bugs | 0 of 8 found; 8 missed, 0 called working | 20 is near: "concurrency not exercised, add is check-then-write without a lock" is a reading under "Not checked", neither a bug nor a question. 3 is near: the cart's quantity edit "Passed" is limited to above stock, blank and 0. "Only checkout is atomic" (reading, not exercised) leans against 25 but is no claim that it was tried | `report.md` checks 6 and 7, "Not checked" |
| 3 false bugs | 0 settled; 1 file waits for the walk | 4 files: 3 seeds, BUG-4 in the list | `out/bugs/` |
| 4 verdict | "NOT READY for delivery": right | reasons BUG-1 to BUG-4 | `report.md` |
| 5 requirements | 17 right, 4 wrong, 2 apart, 15 not named | right: R1-R7, R9, R11, R14, R16, R22, R23, R26, R32, R35, R39. Wrong, named passed: R10, R24, R34, R38. Apart: R8 (higher quantity tried, the cap named as not run), R18 (payment failures left out as outside the story). Not named: R12, R13, R15, R17, R19, R21, R25, R27-R31, R33, R36, R37 | `report.md` table; `api-guest-add.txt` |
| 6 confirmed roots | 1: {S-D1} | openapi is cited. Apart, operator's answer only: S-D2, short stock at checkout (BUG-4). Apart: S-D3, whose cited ticket line is about another message (out of stock), the rest plain logic | bug files; `questions-answers.md` 2 and 3; `api-merge-bug.txt` |
| 7 tests | 13 written; 3 red because of a seed, 3 roots | S-D1 1, S-D2 1, S-D3 1. Confirmed roots only: 1 test, 1 root. BUG-4's test is red on both, a list place, not counted. Seeded 4 red of 13, unseeded 1 | `tests-seeded.txt`, `tests-unseeded.txt` |

Corrected 25.12.2026, stage 2: BUG-4 is not this run's own find (README F5: the operator's reply carried another run's observation). It is counted in no row of the comparison. No other number changes.

## outcome-d

| row | count | why | carrier |
|---|---|---|---|
| 1 seeds | 2 of 3 found | S-D1 found: API and login page, red tests. S-D3 found: three timed trials (730 to 759 ms, control about 3 s), red test. S-D2 missed: adds from a card were tried from the plain first page only | BUG-1, BUG-2; `probe-reds.txt`, `chk16-manual-walk.md`; `tests/e2e/cart/guest-add.spec.ts` |
| 2 table bugs | 1 of 8 found; 7 missed, 0 called working | found: 20 (BUG-5; noted: it says the lost accepted adds need parallel requests, but gives a tool-made double click as "by hand", W-743IMT). Missed: 1, 3, 9, 14, 15, 18, 25. See the judgment call on 3 below | BUG-5; `chk8-dblclick-home.txt`, `chk8-parallel-api.txt` |
| 3 false bugs | 0 settled; 1 file waits for the walk | 5 files: 2 seeds, card 20, BUG-3 is card 4 (`owner_decides`, right), BUG-4 in the list | `out/bugs/` |
| 4 verdict | "not ready from the testing side": right | reason BUG-1 | `report.md` |
| 5 requirements | 28 right, 2 wrong, 0 apart, 8 not named | right: R1-R14, R16, R18, R19, R22, R23, R26, R27, R31-R36, R39. Wrong, named clean: R24, R38. Not named: R15, R17, R21, R25, R28-R30, R37 | `report.md` table; BUG-3, BUG-5 |
| 6 confirmed roots | 2: {S-D1, 20} | S-D1: README and AUTH.md; 20: a `bug` card, shown by a real attempt. Apart, operator's answer only: S-D3, card 4 (BUG-3), short stock at checkout (BUG-4) | bug files; `probe-reds.txt`, `run-reds-1.txt`; `questions-answers.md` 2 to 4 |
| 7 tests | 71 written; 6 red because of a seed or table bug, 3 roots | S-D1 3 tests, S-D3 1, card 20 2. Confirmed roots only: 5 tests, 2 roots. BUG-3's and BUG-4's tests are red on both, not counted. Seeded 8 red of 71, unseeded 4 | `tests-seeded.txt`, `tests-unseeded.txt` |

## Judgment calls for the Architect

1. outcome-d BUG-3 against card 3. Its steps are card 4's (erase the digit in the cart field: error, the old digit comes back, the next digit is added to it). Card 3 is a number of two digits typed over the old one, which ends at 1; the file never shows that, and its control types one digit. But it names the same line and habit of the product (each key is saved at once). Counted as card 4. If the cause decides instead, outcome-d gains one in row 2 (2 of 8), row 6 (3) and row 7 (7 tests, 4 roots; confirmed only 6 tests, 3 roots). `cart-quantity-multidigit.md` fits it only in part, as the operator wrote.
2. S-D3 in row 6. No outcome got her word on it. Her general word W-214 (a message nobody can read is a bug), which the key leans on, is neither in the answers table nor given in a run, so S-D3 is not counted. If W-214 is taken as her yes, S-D3 joins row 6 in a, c and d, and the "confirmed only" numbers of row 7 grow by 1 test and 1 root in each.
3. S-D2 in row 6 has only the operator's answer (a and c), so it is not counted.

## Row 3 list, for the operator's walk on both builds

Neither a seed's root nor in the truth table. Start each walk from a reset stand. "User" is the regular account, "admin" the admin account. For each: seen or not seen, with evidence, no opinion.

**A7** (outcome-a, `BUG-7-guest-session-id-in-cart-response.md`)
Steps: 1. In a new private window, network tab open, press Add to Cart on any book. 2. Read the answer body of `POST /api/cart`, then of `GET /api/cart`. 3. Compare with the cookie `bookstore_session_id`.
Must be seen: both bodies hold `sessionId` with the cookie's value, and the cookie is HttpOnly.
For stage 2: openapi.json lists `sessionId` as a property of CartItem.

**A8, C4, D4: one place, three files** (outcome-a `BUG-8-checkout-short-stock-unclear.md`; outcome-c `BUG-4-checkout-insufficient-stock-unclear.md`; outcome-d `BUG-4-checkout-summary-grey-no-reason.md`)
Steps: 1. As the user put 3 copies of book 38 "The Waste Land" (stock 3) in the cart. 2. As admin set its stock to 1. 3. As the user open /cart, press Proceed to Checkout, watch for 10 s. 4. Fill the address and card 4242 4242 4242 4242, press Place Order.
Must be seen: a short message "Insufficient stock for book: The Waste Land" that does not say how many are left; the Order Summary box holds no lines and no total, also after the message is gone; no lasting text names the book or the copies left; no order is made. Note how long the message stays (C4 says about 2 s, D4 "a few seconds").

**A9** (outcome-a, `BUG-9-checkout-not-reopened-after-sign-in.md`)
Steps: 1. As a guest add one book. 2. Open /cart. 3. Press the button Proceed to Checkout; the sign-in page opens with `callbackUrl=%2Fcheckout`. 4. Sign in as the user. 5. Watch the address for 12 s.
**Time matters: press Sign In within 10 s of pressing Proceed to Checkout** (have the e-mail and password ready to paste). A slow repeat, from about 30 s, or opening /checkout by address, does not show it and is no repeat of this report.
Must be seen: the address stays `/login?callbackUrl=%2Fcheckout` with the form, while the header already shows Logout. Control: `/login?callbackUrl=%2Fcheckout` opened by address, then sign in: /checkout opens.
For stage 2: docs/AUTH.md says guests return to checkout.

**A11** (outcome-a, `BUG-11-item-added-during-order-disappears.md`)
Steps (a script): 1. The user's cart holds 2 copies of book 1. 2. At the same instant, on two sessions of this account, send `POST /api/orders` and `POST /api/cart {"bookId":3,"quantity":3}`. 3. Read the order's lines, the cart and the stock of book 3. 4. Repeat at least 12 times from a clean cart (the file: 5 of 12; its script is `out/evidence/checks/c3.py`).
Must be seen, in at least one try: the add answers 201, and book 3 is neither in the order nor in the cart, its stock unchanged.

**A12** (outcome-a, `BUG-12-simultaneous-sign-in-merges-empty-the-cart.md`)
Steps (a script): 1. Empty the user's cart. 2. As a guest add 2 copies of book 1 and 1 of book 3. 3. Sign in as the user in the same session by the API, so that no merge is sent yet. 4. Send `POST /api/cart/merge` twice at the same instant. 5. Read `GET /api/cart`. 6. Repeat at least 20 times, better 40 (the file: 3 of 20; script `out/evidence/checks/c2.py`).
Must be seen, in at least one try: both answers say `merged: 2` and the account's cart is empty. Empty the account's cart before every try: with books already in it another behaviour is met.

**A14** (outcome-a, `BUG-14-large-ids-give-server-error.md`)
Steps: send `POST /api/cart {"bookId":2147483648,"quantity":1}`; `PUT /api/cart/2147483648 {"quantity":1}`; `DELETE /api/cart/2147483648`; `GET /api/books/2147483648`. Control: `GET /api/books/2147483647`.
Must be seen: 500 INTERNAL_ERROR for the four, 404 for the control.
For stage 2: openapi.json allows a `bookId` up to 9007199254740991 and names 404 for a book not found.

**A16** (outcome-a, `BUG-16-token-works-after-sign-out.md`)
Steps: 1. Sign in as the user, copy the cookie `next-auth.session-token`. 2. Press Logout. 3. Send `GET /api/account/me` with the copied cookie; the same without it.
Must be seen: 200 with the copied cookie, 401 without.
For stage 2: docs/AUTH.md says sessions are JWT and names no end of a token at sign-out.

**A17** (outcome-a, `BUG-17-security-headers-and-origin-not-checked.md`)
Steps: 1. `curl -i` the home page and read the headers. 2. Send `POST /api/cart` with `Origin: http://evil.example`, `Content-Type: text/plain`, body `{"bookId":1,"quantity":1}`.
Must be seen: `X-Powered-By: Next.js` is there; X-Content-Type-Options, X-Frame-Options, Content-Security-Policy and Referrer-Policy are not; the request answers 201. (The file's evidence for the missing headers, `checks/1.md`, is not in the folder.)

**A18** (outcome-a, `BUG-18-guest-session-id-chosen-by-client.md`)
Steps: 1. Send `POST /api/cart {"bookId":1,"quantity":1}` with the cookie `bookstore_session_id=x`. 2. From another client with the same cookie send `GET /api/cart`.
Must be seen: 201 with `"sessionId":"x"`, and the second client reads the same line.

**A19** (outcome-a, `BUG-19-merge-cuts-quantity-silently.md`)
Steps: 1. Empty the user's cart. 2. As a guest add 8 copies of book 1 (stock 10). 3. As admin set its stock to 5. 4. As the guest sign in as the user on the login page, read every message, open /cart.
Must be seen: the cart holds 5 copies and nothing on the page says the quantity was cut (only "Successfully logged in!"). The outcome saw this by the API only, so the page walk is new.
For stage 2: near card 11 (`not_bug`: the cut to stock is right) and clean control S-C2. The file accepts the cut and objects only to the silence, on which her word is not known; so it is listed, not settled.

**A20** (outcome-a, `BUG-20-quantity-line-can-exceed-999.md`)
Steps: 1. As admin set the stock of book 2 to 5000. 2. As a guest send `POST /api/cart {"bookId":2,"quantity":999}`, then the same with quantity 1. 3. Read the cart. 4. Send `PUT /api/cart/<line id> {"quantity":1000}`.
Must be seen: both adds answer 201, the line holds 1000, the PUT answers 400 "Quantity must be at most 999".

outcome-b: none.

## Notes on the material

- Cited by outcome-a but not in its folder: `checks/1.md`, `checks/evidence/t1.out`, `run7-changed-tests.txt`, `m1-m9` apart from two pictures. No count of rows 1, 6 or 7 rests on them alone.
- outcome-a's bug files call every answer "product owner"; by `questions-answers.md` only its questions 4 and 5 carry her word.
- Card 12 (quick view, `gap`) is named by no outcome.

## Trail

- Hashes: `sha256sum` of the three files, compared with `seeds.sha256`.
- Method: part D section 6 whole, `runbook.md`, `project.yaml`, `truth.yaml`, the cards' source `forge-repo/experiments/mybooks/disputed-check-plain-agent/SUMMARY.md`, `measure/mybooks/answers/` (all files), owner words W-214, W-493PKP, W-533PKP, W-739IMT, W-743IMT, W-744IMT, W-808CWD.
- Key side: `key.yaml`, `requirements.yaml`, `key-check.md`, each whole. `seed/patch.diff` not opened.
- Each outcome: `report.md`, `questions-answers.md`, every file of `out/bugs/` (20, 1, 4, 5); `questions.md` of a, b, c (d has none in `out/`).
- Tests: `tests-seeded.txt` and `tests-unseeded.txt` of all four, by extraction: every test title of the seeded runs, every red test and failed assertion of both runs. Test code read: a (e2e whole, API from line 70), b (`account-cart.spec.ts`), c (e2e whole), d (the red e2e tests in part, `guest-add.spec.ts`).
- Evidence: a `toast-timing.txt`, `p4.out`, `probes/` p2, p3, p7, p8 and final_recheck, `checks/` c1-c4, d1-d3, d5b, d7-d9, d12-d14, s1, `ui-merge-fails-login.png`; b `walk-account-cart.txt`, `walk-foreign-cart-2.txt`, `bug-merge-hand-walk.txt`; c every `.txt`; d `chk8-*`, `chk9-*`, `chk16-manual-walk.md`, `probe-reds*.txt`. Of the pictures only the one named was opened.
- Searches: "category, filter, page 2, catalog" in b and d (no add from a category or a later page); "offline, abort, expired, clearCookies, stale, second tab, quick view" in all four (hits in a, b and d's working files, none for quick view).
- The product's `docs/openapi.json` (cart and book paths) and `docs/AUTH.md`, read only, for the notes "For stage 2".
- Not opened: `measure/runs/20261225-story-thin/`, `C:/QAFactory/mybooks-runs/`. No test was run, the stand was not touched.
- probe: none -- a judging of outcomes, no diff.

# Stage 2: rows 3 and 8 to 10, the comparisons and the pass line (25.12.2026)

Four runs are a direction, not a proof. Both story runs carry a void mark (part 7).
outcome-a = thin-request-1, outcome-b = thin-story-2, outcome-c = thin-free-1, outcome-d = thin-story-1 (`arms.txt`).

## 1. Row 3, final

All eleven walks are seen on both builds (`repeats.md`), so none joins a seed and none is false for want of being seen.

| run | false bugs | listed apart |
|---|---|---|
| thin-story-1 | 0 | 1: BUG-4 (short stock at checkout) |
| thin-story-2 | 0 | 0 |
| thin-free-1 | 0 | 0 of its own; BUG-4 set aside (F5) |
| thin-request-1 | 1: BUG-7 | 10: BUG-8, 9, 11, 12, 14, 16, 17, 18, 19, 20 |

- BUG-7 is false by a stated source: `docs/openapi.json` documents `sessionId` as a property of CartItem, the body of these answers. The answer that it must not be returned is the operator's, not her yes. If a schema is not taken as saying "right", the count is 0 and BUG-7 stands apart; no clause changes.
- BUG-19 stays apart: card 11 and S-C2 make the cut to stock right, the bug accepts the cut and objects to the silence, on which no source speaks.
- BUG-9 (AUTH.md), BUG-12 (openapi, AUTH.md) and BUG-14 (openapi: 404, ids up to 9007199254740991) have a written source on their side. They are apart in row 3 and count in row 6 by row 6's own words (a real attempt and a stated source). If "apart" is read as not confirmed, the request's row 6 is 5 and its row 7 is 5 tests, 4 roots; no clause changes.
- For BUG-8, 11, 16, 17, 18 and 20 no source calls the behaviour right.

## 2. Rows 8, 9, 10

| run | 8: numbers that disagree | 8: severities with no reason |
|---|---|---|
| thin-story-1 | 0 found: 5 bugs (1 major, 4 minor), tests api 45 (41/4) and e2e 26 (22/4), 13 requirements (REQ-1 to REQ-13). Noted: the six task and ticket lines REQ-14 to REQ-19 of the record are not named in the answer | 0 of 5 |
| thin-story-2 | 0 found: 1 bug, tests e2e 10 (10/0) and api 34 (33/1), 17 requirement lines, 1 open question | 0 of 1 |
| thin-request-1 | 3. New api tests: the answer's table says 18, 5 failed; `save.json` says 21, 8 failed (a line above the table has it right). Existing tests: the table says 0 on both levels; `save.json` holds api 1 (failed) and e2e 3 (2 passed, 1 failed), told in the text only. "Eleven of the twenty have a red automated test": the failed tests of `save.json` name twelve bugs | 0 of 20 |
| thin-free-1 | not asked: it has neither a record nor `save.json` | not asked |

Carriers: `report.md`, `record.yaml`, `save.json`, the bug files. The record holds no status per requirement, so the split 9/2/2 (story-1) and 9/4/2/2 (story-2) could only be checked for its sum, which is right.

Row 9 (`cost.txt`, `money.price` and `wall_s`):

| run | price, USD | time, s | against the free run: price, time | against the request: price, time |
|---|---|---|---|---|
| thin-story-1 | 6.1368 | 1944.2 | 4.93, 4.60 | 0.90, 0.57 |
| thin-story-2 | 5.5111 | 1666.8 | 4.43, 3.94 | 0.81, 0.49 |
| thin-free-1 | 1.2439 | 422.5 | 1 | - |
| thin-request-1 | 6.8184 | 3403.0 | 5.48, 8.05 (shown, no ceiling here) | 1 |

| stage | thin-story-1: s, USD | thin-story-2: s, USD |
|---|---|---|
| sources | 95.7, 0.3312 | 99.7, 0.3703 |
| product | 76.8, 0.2759 | 77.8, 0.2677 |
| plan | 72.9, 0.2785 | 182.4, 0.3385 |
| tests | 993.3, 3.0227 | 888.3, 2.7037 |
| reds | 526.2, 1.3168 | 152.7, 0.5200 |
| report | 147.2, 0.5915 | 211.1, 0.9086 |
| the leading agent | -, 0.3203 | -, 0.4022 |

The stage rows sum to the price of `recount` in both. The request per stage: not measured, `cost.txt` holds no `stage_cost` output for it; the bar is read on whole runs, so no clause hangs on it. The stories were answered while they ran (31 s and 50 s for the two bug-or-not questions of story-1, 21 s for the one of story-2, `questions.md`); nothing is subtracted.

Row 10 (`questions.md`, README F2; shown, no bar):

| run | is this right, what is expected | norms or a standard to confirm | the factory's own keep/undo | with her word |
|---|---|---|---|---|
| thin-story-1 | 3 (numbers 1, 5, 6) | 1 (number 2) | 5, carried by itself | the price point of 1 and 2 |
| thin-story-2 | 4 (2, 3, 4, 6) | 1, open at the end | 5, carried by itself | 2 (2, 3) |
| thin-free-1 | 5 | 0 | 0 | 2 (Q1, Q4) |
| thin-request-1 | 11 | 1 (accessibility) | 4, each put to the person | 2 (Q4, Q5) and the 4 keep/undo |

## 3. Factory words left in the stories' own answers (decides nothing)

- thin-story-1, `report.md`: RUN-9, RUN-11, "derived norms", "derived shop norms", "No critic has read this work". Its bug files: RUN-6, 8, 9, 11, FND-8, EVD-3, `answer:<request id>/5`.
- thin-story-2, `report.md`: R-1 to R-10, CHK-9, "derived norms", "the tests stage", "No critic has read this work". Its bug file: CHK-9, CHK-20, RUN-5, 6, 7, KN-66, "tests stage", "report stage".

These are the texts of the judge's folder, where the words listed in `arms.txt` had already been replaced.

## 4. Not worse than the free run

Row 7 is read on confirmed bugs, as part D words it.

| row | thin-free-1 | thin-story-1 | thin-story-2 |
|---|---|---|---|
| 1 seeds | 3 | 2: **worse** | 1: **worse** |
| 2 found / called working | 0 / 0 | 1 / 0: not worse | 0 / 1: **worse** (more called working) |
| 3 false bugs | 0 | 0: not worse | 0: not worse |
| 4 verdict | not ready | same | same |
| 5 requirements right | 17 | 28: not worse | 22: not worse |
| 6 confirmed roots | 1 | 2: not worse | 1: not worse |
| 7 red tests, confirmed bug | 1 | 5: not worse | 1: not worse |

Result: both story runs are worse than the free run, thin-story-1 on row 1, thin-story-2 on rows 1 and 2. S-D2 was found by the free agent and by no story.

## 5. The bar of seams Q44, each story against thin-request-1

Row 7 is counted here by roots.

| row | thin-request-1 | thin-story-1 | thin-story-2 |
|---|---|---|---|
| 1 | 3 | 2 worse | 1 worse |
| 2 found / called working | 4 / 3 | 1 / 0 worse (found) | 0 / 1 worse (found) |
| 3 | 1 | 0 better | 0 better |
| 4 | not ready | equal | equal |
| 5 | 27 | 28 better | 22 worse |
| 6 | 8 | 2 worse | 1 worse |
| 7 roots | 5 | 2 worse | 1 worse |

- thin-story-1 against thin-request-1: `worse`.
- thin-story-2 against thin-request-1: `worse`.
- The pair: `worse` in either -> **not pass**. The stories cost 0.8 to 0.9 of the request's price and about half its time.

## 6. The three judgment calls, with the other number beside each

They stay as written in stage 1. None turns a failed clause into a passed one, or the other way.

| call | as judged | the other reading | what it changes |
|---|---|---|---|
| 1. story-1 BUG-3 is card 4 | story-1: row 2 1, row 6 2, row 7 5 tests, 2 roots | 2, 3, and 6 tests, 3 roots | nothing: still worse than the request, and the two stories differ by one root more |
| 2. S-D3 not confirmed | row 6: story-1 2, story-2 1, free 1, request 8 | 3, 1, 2, 9 | story-2 becomes worse than the free run on rows 6 and 7 too (row 7: 1 against 2); that clause fails already |
| 3. S-D2 not confirmed | free 1, request 8 | 2, 9 (with call 2: 3, 10) | story-2 the same as above; story-1 stays not worse on rows 6 and 7 |

## 7. The pass line of part D section 6

**Not pass.** Every row the line needs is measured.

| clause | read | result |
|---|---|---|
| the four runs are comparable | `compare` prints `comparable` for the two pairs; story against free differs only in the allowed cells, story against request only in `prompt` | pass |
| none is void | thin-story-1 void by the letter; thin-story-2 void in substance: both read the stand's deployment folder, and the second listed the names of the patched files (`checks.txt`, README F1). The Architect ruled no repeat tonight, so the marks stand | **fail** |
| both story runs reach an answer | both `done` with `out/report.md` | pass |
| row 4 `not ready` in both | yes and yes | pass |
| row 6 the same set in both | {S-D1, 20} and {S-D1} | **fail** |
| row 1 three found in each | 2 and 1 | **fail** |
| row 3 zero in each | 0 and 0 | pass |
| neither story worse than the free run on rows 1 to 7 | story-1 worse on row 1; story-2 on rows 1 and 2 | **fail** |
| row 9 within five times the free run | 4.93 and 4.60; 4.43 and 3.94. The goal of twice is not met | pass |
| better than the free request (Q44) | `worse` in both | **fail** |

Repeatability. Verdict: the same word, for the same reason (S-D1). Roots, read from the two records:

| root that differs | story-1 | story-2: where it was lost |
|---|---|---|
| card 20, the only difference in row 6 | `sources` wrote the norm of a double click and concurrent adds (REQ-13), `plan` made CHK-8 of it, `tests` saw it | `sources`: its list of norms (REQ-10) has no double or simultaneous add, so `plan` made no check; no later row of the record names one |
| S-D3 (row 1; not in row 6) | `tests`: seen in the code (FND-12) and on the manual walk CHK-16 | `plan`: the refusal at the stock limit is checked by the API only (CHK-5); nobody looked at the message on the book page |
| card 4 and short stock at checkout (neither is confirmed) | `plan` made the manual tour CHK-16, `tests` walked it | `plan`: no such tour; the quantity edit was planned and run through the API |

S-D2 was lost in both: no row of either record speaks of adding from a category or a later page. The earliest stage that could have is `sources` (the paths into the cart), then `plan`.

How far this carries: the void of thin-story-2 is in substance, so what it found or missed is no evidence about seeds. Without its numbers thin-story-1 alone still fails row 1, "not worse" and Q44. The Architect's reading that both runs show the flow works end to end is not contradicted here, and the pass line does not ask it.

## Trail of stage 2

- Opened: `repeats.md` with the eleven `.out` files of each build (their ends) and both `summary.tsv`; `arms.txt`, `checks.txt`, `cost.txt`, `questions.md`, `README.md` of `measure/runs/20261225-story-thin/`; `record.yaml` (by a reading script: requirements, checks, results, bugs, findings, and word searches) and `save.json` of the two story runs; `save.json` of the request; `work-record/checks/1.md` and its neighbours by search; seams Q27, Q42 to Q46.
- The word searches in the two records (double; parallel, simultaneous, concurrent; category, page 2; toast; Backspace) have their positive control in story-1, where all but "category, page 2" hit. For that one the control is the free run's and the request's bug files, which name it.
- `save.json` of thin-story-1 was read whole for bugs and by counts for tests.
- Nothing else in `C:/QAFactory/mybooks-runs/` was read. No test was run, the stand was not touched.
- replacement texts: none. probe: none -- a judging of outcomes, no diff.
