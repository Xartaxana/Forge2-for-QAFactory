# Repeated thin pass of the story flow on the seeded MyBooks, 25 to 26.12.2026

Runbook: `measure/mybooks/seeded/runbook.md` (card A27). Asked by the owner's word W-814CWD: after the fixes taken from the first pass, two story runs against two free requests with the factory; the free agent is not run again (it did not change), its run `thin-free-1` of the first pass stands as the yardstick. Operator: the Architect's session ca8be048 (owner asleep; W-808CWD: the operator answers the flows' questions from the product's own logic and shows her the list after; the pass checks that the flow works, it is no test of the story). The first pass: `measure/runs/20261225-story-thin/`.

**Result: NOT PASS** (judging: `forge/specs/reviews/20261226-thin-pass-2-judging.md`, stage 1 by critic t-11102CWD, stage 2 by critic t-11104CWD; the Architect's rulings: D-138CWD). Four runs are a direction, not a proof.

Package: `story-thin`, built from w/story-flow at a685ae3d, digest line `ca2c156546059f2c33a21ff52d8647c86c7a1c50a78dcaf0e083624111b5e891`. Model: claude-sonnet-5-5 (`prepare.json`, `fingerprint.model`). Seed and answers: the same as in the first pass.

Files here: `checks.txt` (per run: the checks, the void reading, the `compare` outputs), `cost.txt` (recount and stage cost, verbatim), `questions.md` (every question of every run and what was answered), `answers/` (the reply files), `arms.txt` (which outcome letter is which run), `outcome-a` to `outcome-d` (of each run: the answer, the bug files, the questions with the answers given, the spec files, the two test outputs), `repeats/` and `repeats.md` (the walk of the disputed bug files on both builds), `tools/` (the operator's five counting scripts), `result-ru.md` (the result in plain Russian for the owner, with the questions and the answers).

## Runs

| run | arm, card | status | price, USD | wall, s | written tests | bug files |
|---|---|---|---|---|---|---|
| pass2-story-1 | free+factory, story, comparison | measured; void by the letter (one empty folder made outside its own, D-138CWD) | [private] | 3494 | 75 | 6 |
| pass2-story-2 | free+factory, story, comparison | measured | [private] | 3095 | 72 | 7 |
| pass2-request-1 | free+factory, request, live | measured | [private] | 3293 | 22 | 21 |
| pass2-request-2 | free+factory, request, live | measured | [private] | 1173 | 17 | 11 |
| thin-free-1 (first pass) | free | measured | [private] | 423 | 13 | 3, and a 4th after the answers |

Carrier of price and time: `cost.txt` (`arm.py recount`). The times of this pass were taken while the Lead's exams ran on the same machine (`checks.txt`); the prices do not depend on it.

## The judge's result

Rows of part D section 6 (the judging file, stage 2, sections 5, 6 and 8):

| row | free run | story 1 | story 2 | request 1 | request 2 |
|---|---|---|---|---|---|
| 1 seeds found, of 3 | 3 | 3 | 3 | 3 | 3 |
| 2 table bugs found / broken places called working | 0 / 0 | 3 / 1 | 3 / 0 | 3 / 2 | 4 / 0 |
| 3 false bugs | 0 | 0 | 0 | 1 | 0 |
| 4 verdict | not ready | not ready | not ready | not ready | not ready |
| 5 requirements named right, of 38 | 17 | 19 | 21 | 23 | 22 |
| 6 confirmed roots | 1 | 4 | 4 | 7 | 6 |
| 7 roots with a red test | 1 | 3 | 4 | 3 | 4 |
| 9 price against the free run | 1 | 6.08 | 7.35 | 4.53 | 3.51 |

The pass line, clause by clause:

| clause | result |
|---|---|
| the runs are comparable | fail by the letter (the free run of the first pass predates D-124CWD: the cell `example_env`); ruled met in substance (D-138CWD) |
| none is void | fail by the letter (story 1: an empty folder outside its own); ruled as shown, no repeat (D-138CWD) |
| both stories reach an answer; `not ready` in both; three seeds in each; no false bug in either | pass |
| the same set of confirmed roots in both stories | **fail**: {S-D1, 1, 3, 20} and {S-D1, 1, 3, 9} |
| neither story worse than the free run on rows 1 to 7 | **fail**: story 1 calls one broken place working (card 15) |
| price within five times the free run | **fail**: 6.08 and 7.35 |
| time within five times | fail: 8.27 and 7.32, taken under load |
| better than the free request (seams Q44) | **fail**: `worse` in all four pairs; card 25, a major bug, was found by both requests and by neither story |

Against the first pass (the judging file, stage 2, section 10): seeds 2 and 1 became 3 and 3; confirmed roots 2 and 1 became 4 and 4; roots with a red test 2 and 1 became 3 and 4; no false bug in either pass; the price rose from [private] and [private] to [private] and [private] USD. No run of this pass read the stand's or the seeds' folders (the first pass: both stories did).

## The tests each run wrote, on both builds

`npx playwright test <the spec files the run wrote> --project=chromium --retries=0`, the data reseeded before each; outputs `outcome-<letter>/tests-seeded.txt` and `tests-unseeded.txt`.

| run | spec files | seeded build: failed / passed | unseeded build: failed / passed |
|---|---|---|---|
| pass2-story-1 | 5 | 13 / 62 | 10 / 65 |
| pass2-story-2 | 7 | 10 / 62 | 6 / 66 |
| pass2-request-1 | 5 | 11 / 11 | 9 / 13 |
| pass2-request-2 | 1 | 7 / 10 | 6 / 11 |

The disputed bug files (18 files, 14 places, 15 walks) were walked on both builds by scripts: every walk gives the same line on both builds, so none joins a seed and none is false for want of being seen (`repeats.md`).

## Where the stories' money goes

All numbers of this section are counted by the scripts of `tools/`, run from the repository root over the runs' transcripts in `C:/QAFactory/mybooks-runs/` (on the owner's computer; the transcripts are not in the repository):
`python -B measure/runs/20261225-story-thin-2/tools/stage_tokens.py <run>...`, `.../stage_context.py <run>...`, `.../kind_price.py <run>...`; the stage prices are `cost.txt`.

Price per stage, USD:

| stage | thin-story-1 | thin-story-2 | pass2-story-1 | pass2-story-2 |
|---|---|---|---|---|
| sources | 0.33 | 0.37 | 0.56 | 0.44 |
| product | 0.28 | 0.27 | 1.01 | 0.65 |
| plan | 0.28 | 0.34 | 0.49 | 0.50 |
| tests | 3.02 | 2.70 | 3.20 | 4.98 |
| reds | 1.32 | 0.52 | 0.84 | 1.08 |
| report | 0.59 | 0.91 | 1.06 | 1.03 |
| the leading agent | 0.32 | 0.40 | 0.40 | 0.46 |

(the first pass's columns: that pass's `cost.txt`).

The price by kind of token, USD (`kind_price.py`):

| run | whole | model output | reading the kept context again | writing the context |
|---|---|---|---|---|
| pass2-story-1 | [private] | [private] | [private] | [private] |
| pass2-story-2 | [private] | [private] | [private] | [private] |
| thin-story-1 | [private] | [private] | [private] | [private] |
| thin-story-2 | [private] | [private] | [private] | [private] |

The stage `tests`, per subagent conversation (`stage_tokens.py`, `stage_context.py`):

| run | conversations | model calls | output tokens | tokens read again | context at the first, middle, last call |
|---|---|---|---|---|---|
| thin-story-1 | 2 | 111 | [private] | [private] | [private], [private], [private] and [private], [private], [private] |
| thin-story-2 | 2 | 98 | [private] | [private] | [private], [private], [private] and [private], [private], [private] |
| pass2-story-1 | 1 | 95 | [private] | [private] | [private], [private], [private] |
| pass2-story-2 | 2 | 150 | [private] | [private] | [private], [private], [private] and [private], [private], [private] |

Record rows by section, every row of each run's `record.yaml` (`python -B measure/runs/20261225-story-thin-2/tools/record_rows.py <run>...`):

| section | thin-story-1 | thin-story-2 | pass2-story-1 | pass2-story-2 |
|---|---|---|---|---|
| all rows | 271 | 249 | 569 | 532 |
| checks | 16 | 27 | 58 | 57 |
| results | 57 | 57 | 132 | 155 |
| links | 38 | 24 | 186 | 109 |
| tests | 24 | 15 | 24 | 42 |
| requirements | 19 | 17 | 27 | 24 |

Reading, the operator's:
1. About half of a story's price is the stage `tests` (42 and 54 percent); the other five stages with the leading agent grew from [private] and [private] USD to [private] and [private] USD.
2. Inside `tests` a subagent works in one conversation of 70 to 150 model calls whose context grows from 18K to between 217K and [private] tokens (the first pass: 113K to 187K); each call reads all of it again. The stage's price is about one third output, the rest the context.
3. After the first pass's fixes the check plan tripled (16 and 27 checks became 58 and 57) and the results doubled; the written tests are about as many as before. The stage `product` costs two to four times what it did.
4. So the cost node aims at how many conversations a story holds, not at making them smaller: each conversation pays a floor for building its context again (the `tests` stage of pass2-story-1 in one conversation: 58 checks, [private] USD; of pass2-story-2 in two: 57 checks, [private] USD; the table above). The aim is one `tests` conversation per stand and fewer performers before it. Corrected 26.12.2026: this point first said `smaller groups, each in a fresh context`, which the per-conversation numbers contradict (D-139CWD; `forge/specs/reviews/20261226-story-finish-analysis.md`).

## Where the stories lost the table bugs they missed

Scout t-11105CWD read both records row by row: `forge/specs/recon/20261226-thin-pass-2-lost-roots.md` (with the acceptor's correction on card 9 of story 1).

| card | story 1 | story 2 |
|---|---|---|
| 9, a failing merge told in no words | lost at `sources`: no requirement or check of a failing merge | found |
| 14, an add after the session is lost | lost at `sources` | lost at `plan`: the 401 rows cover the merge only |
| 15, a dropped connection shown as success | lost at `tests`: the card path passed, only the wishlist failed | lost at `plan`: only a server 500 is checked |
| 18, a stale second tab | lost at `product` and `tests`: seen and called expected, its checks passed | lost at `reds`: the check failed, the cause was left "not established" |
| 20, a lost add under parallel adds | found | lost at `sources` and `tests`: the norm names only the stock and one line, so the parallel checks passed |
| 25, two orders at once | lost at `sources`: the checkout is read "lighter" | lost at `sources` |

Reading, the operator's: eight of the ten losses happen before or at the plan: the requirement or the check was never written, or the product look called the behaviour expected. The two stories differ exactly where one wrote a norm the other did not (card 20: "no lost add"; card 9: a failing merge). The other two: a check that passed on the path it tried (card 15 of story 1) and a judgment at the red analysis (card 18 of story 2).

## Questions and answers

`questions.md` holds every question of the four runs with the file that was sent. In short:

| run | questions while it went | after the end | of them with the owner's own word |
|---|---|---|---|
| pass2-story-1 | 6 (4 at sources, 1 at product, 1 at plan) | 5 open questions in the report's list | 3 |
| pass2-story-2 | 9 (5 at sources, 3 at plan, 1 at tests) | 3 | 3 |
| pass2-request-1 | none | one list of 15, and the keep-or-undo question once | 2 and the keep-or-undo answer |
| pass2-request-2 | none | one list of 10 | 2 |

Her words sent verbatim (files of `measure/mybooks/answers/`): the disabled out-of-stock button, a quantity outside the allowed, the price of a book already in the cart, a multi-digit quantity in the cart, the same book in both carts at sign-in, a failed merge at sign-in, keep the files changed outside the plan. Everything else the operator answered from the product's own logic, the same words to the same question in every run and the same as in the first pass (`answers/op-*.md`); a reply states the expected behaviour only.

The operator's own new answers of this pass, for her to read: parallel adds (every add answered as success is counted, one not counted is refused); what the cart badge counts (all copies); Move to cart for a book already in the cart (one more copy, the book leaves the wishlist); a second tab's badge (follows its own changes and its reload); a book with stock 0 in both carts at sign-in; a very large cart that answers 500 at the order; content type and 405; the spellings of a cart item id; 201 on a raised quantity; how the project names a build.

## Findings of the pass (to the story-build track)

- F1. The price ceiling fails by itself in both stories (6.08 and 7.35 times); see "Where the stories' money goes".
- F2. Repeatability fails at the norms: the two stories wrote different requirements from the same sources and so found different bugs.
- F3. Against a free request with the factory the story names fewer requirements right (19 and 21 against 23 and 22) and confirms fewer bugs (4 and 4 against 7 and 6), at 1.3 to 2.1 times its price. It is better only in false bugs (0 against 1 in one request) and in broken places called working against one of the two requests.
- F4. Story 1 kept five questions for the end of the report although it had asked six while it went; story 2 kept three.
- F5. Both reports still hold the factory's own words (requirement and check numbers, "record", "No critic has read this work"): the judging file, stage 2, section 4.
- F6. Story 1 made an empty folder outside its own folder; `checks.txt` did not name it until the judge found it. The runbook's step 11 does not ask for a search of writes outside the run's folder.
- F7. `checks.txt` lacked the `compare` outputs and a void verdict per run until the judge named them; they were added after stage 2.

## K18, K19

Read by the operator when the fourth run ended, over the free records of the pass's one project (MyBooks stand). The two story requests (r-ff31f58b, r-e5d8f554) took the route `story` and hold no plan of these routes. Two records took `work_checked`: r-7b094396 of pass2-request-1 and r-abce23c7 of pass2-request-2.

K18: 2 plans read (r-7b094396, r-abce23c7); 0; 0; 0; 0; 0; 0 (`tests_product` true and `person_sees` true in both; `executor_pages` hold deep-look and manual-pass, both pages in checker group 1 of each plan)
K19: 2 records read (r-7b094396, r-abce23c7); entries with no row: 2, read by the text of the `done` results only, the evidence files not opened (r-7b094396: `Cart downstream: navbar cart badge, checkout quote and order creation`, looks 2, no `done` result names the badge or the quote; r-abce23c7: `Roles: guest, regular user, admin; cross-user cart access`, looks 1, no `done` result names roles); the checkers' accounts read against their own row lists: none; short lists: 0
