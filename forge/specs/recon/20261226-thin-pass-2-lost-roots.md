# Where the two story records of the repeated thin pass lost each missed root (scout t-11105CWD, 26.12.2026)

The scout's final message, verbatim, below the line. The acceptor's note: the scout had no key, and in table 1 it took BUG-3 of story 1 (a guest book dropped at sign-in when the account holds a book: the seed S-D1) for card 9 (a failing merge call told in no words). The judge's stage 2 and the acceptor's own search of the record (`merge` near `500` or `fail`: no check of a failing merge; control `merge` 79 hits) say: story 1 holds no requirement, check or finding on a failing merge, so card 9 was lost there at `sources`. Every other cell stands as the scout wrote it.

---

Digest t-11105CWD (scout, read only; no file changed, so no verification run is owed; no journal.py accept or reject run).

Format note: both records are one-line JSON, not YAML. Read refuses them (about 111k tokens), so all reading was by Grep windows. Section names seen: sources, requirements, understanding, questions, findings, checks, cases, tests, results, links, reds; bug rows are BUG-n with stage reds. Stage words below follow the section (E4). Some rows carry a stage that differs from their section (FND-26: stage plan, section findings; RED-1: stage tests, section reds).

Table 1, pass2-story-1 (r-ff31f58b); judging file outcome-b

| card | judging file | stage where lost or carried | rows |
|---|---|---|---|
| 9 | missed | carried to bug: reds | REQ-9 (sources); FND-13 (product, handed to red analysis); CHK-40..45 (plan; CHK-41.1 breaks "guest book lost at sign-in"); RES-73 (tests, CHK-41.1 failed in RUN-5: "guest's book A is gone, only the account's B stays"); RED-7 = BUG-3 (reds, cause product) |
| 14 | missed | sources | no row. Sources REQ-5 and REQ-9 speak of the cookie and the merge only. Searches found no expiry, 401 or logged-out add |
| 15 | called working | tests: card path passed | REQ-12 (sources); FND-19 (product: "Network/server error not looked"); CHK-55 (plan, variant T18 abort/500 on card, detail, wishlist, quantity); RES-95 (CHK-55.1: card, book page and cart quantity "show the error", passed; wishlist failed); RED-16 = BUG-6 (wishlist moveToCart only) |
| 18 | missed | reds: no row, after tests passed | REQ-2 (sources, stale page 2c); FND-14 (product: "A second open tab keeps its stale badge until reload (expected). Seen fine."); CHK-12 and CHK-48 (plan); RES-20, RES-21 (CHK-12.1/.2 passed); RES-123 (CHK-48.1 passed); no red row |
| 20 | found (BUG-1, BUG-2) | carried to bug: reds | REQ-13 (sources); FND-8 (product, target "no lost add, no stock overrun"); CHK-13 and CHK-36 (plan, parallel adds); RES-101 (CHK-36.2 failed: five adds answered 201, cart held 2); RED-5, RED-6 (BUG-1); BUG-2 (reds) |
| 25 | missed | sources | no requirement names two order requests at once. Scope row "Lighter on the checkout, only that it reads what was added"; CHK-54 (plan, one order); searches found one order only (FND-18) |

Table 2, pass2-story-2 (r-e5d8f554); judging file outcome-d

| card | judging file | stage where lost or carried | rows |
|---|---|---|---|
| 9 | found (BUG-5) | carried to bug: reds | CHK-34 (plan; variant (c) account holds other books, failed in RUN-11, RES-? CHK-34.1); RED-4 = BUG-4 (mergeGuestCart deletes a guest line); CHK-36 (CHK-36.2 failed: merge answers 500, page still toasts "Successfully logged in!"); RED-7 = BUG-5 |
| 14 | missed | plan | 401 rows cover the merge only: CHK-38 (plan), TST-35 (tests, "no session -> 401 UNAUTHORIZED", passed). No check of an add after session loss |
| 15 | missed | plan: no dropped connection checked | SRC-8 R15 ("A failed add (refusal, network or server error) is never shown as success"); CHK-5 and CHK-18 (plan, server 500 only); CHK-5.1, CHK-18.1 (tests, passed); no red |
| 18 | missed | reds: RED-11 "not established" | No source row on tab sync (RED-11 text says so). CHK-31 (plan, two tabs); CHK-31.2 failed (RES-121, tab 2 badge stays none); RED-11 (cause "not established", "Not judged a bug") |
| 20 | missed | tests: parallel checks passed | R7 (sources: "must not put more in the cart than stock and must not create duplicate lines"; no lost-add term); CHK-6 (breaks "double count or lost add"; variants are double click, CHK-6.2 passed); CHK-30.1 (RES-75, passed: 10 parallel on stock 1, 6 on stock 7); repeat run 20 passed; no red |
| 25 | missed | sources | no requirement names two order requests at once (REQ-3, REQ-16 cover quote and single order); CHK-49 (RUN-11, passed, one order); no red |

Three lines, cards 9 and 20:
1. Card 9: story-1 reached BUG-3 through one failed check (CHK-41.1). Story-2 reached two merge bugs (BUG-4 via CHK-34 variant c, BUG-5 via CHK-36.2 merge 500). No merge-500 check row was found in story-1.
2. Card 20: story-1 asserted the count of successful adds (CHK-36.2 failed, expected 6, cart held 2 or 3) and became BUG-1 and BUG-2. Story-2 asserted only stock and duplicate lines (R7, CHK-30.1 passed) and never counted successful answers.
3. The sources differ: story-1 FND-8 names "no lost add"; story-2 R7 names only the stock bound and duplicate lines.

Flag: the judging file has card 9 missed for outcome-b, yet story-1 holds BUG-3 (RED-7) on a guest book dropped when the account already holds a book. Reported as found in the record; not judged as a bug.

Trail (all on the two record.yaml files, Grep unless noted; patterns case-insensitive where marked):
- Read: measure/mybooks/truth.yaml; forge/specs/reviews/20261226-thin-pass-2-judging.md. Read of each record refused (too large).
- Grep top-level-key patterns "^[A-Za-z_]...:" and "^[a-z_]+:": no match (single-line JSON). Count "card": 1 line.
- merge; expired|timed out|401|UNAUTHORIZED|logged out|signed out|no session; network|offline|unreachable|cannot reach|abort|not tried|not looked; stale|other tab|two tabs|second tab; parallel|concurrent|race|at once|twice|same instant; POST /api/orders|double order|two orders|order request; order|checkout|payment (story-2 only, -i).
- "breaks":"[^"]{0,120}" (all checks, both records); "bug":"BUG-n" rows; "cause":"not established" (story-2).
- Row windows: FND-11..FND-19; CHK-2, CHK-12, CHK-48, CHK-55, CHK-31, CHK-34, CHK-36, CHK-38; RES-20, RES-21, RES-70..73, RES-95, RES-97, RES-101, RES-121, RES-123; RED-5, RED-7, RED-11, RED-16; REQ-2, REQ-5, REQ-9, REQ-12, REQ-13, REQ-14; story-2 R7 text.
- Positive controls: "another session" hits (story-1, same shape as the card 14 search); "UNAUTHORIZED" hits (story-2); "POST /api/orders" hit (story-1 FND-18; story-2 EMAIL_NOT_VERIFIED); "Lighter on the checkout" hit (story-1); "not tried" and "Network/server error not looked" hits (both).

Not done:
- Windows capped at 30 to 120 hits, so a generic keyword (for example "stale") may have hits past the cap. Negative cells rest on the searches above, not on a full read.
- The row id of BUG-1 and BUG-2 in story-1 and of the story-2 merge requirement were not captured; cited by bug name.
- Card 9 in story-2 and card 20 in story-1 were traced through their checks, not through every result row.
- Cards 1, 3 and the seeds were not traced (out of scope). Nothing was judged as bug or not-bug.
- Critic t-11104CWD's stage 2 was not read (sibling; no shared file).
