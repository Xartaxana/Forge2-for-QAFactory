# Review t-9201 (critic): spec t-9198 r1, the single exam as one set (plan re-review)

Spec: forge/specs/20261202-single-exam-one-set-spec.md at w/single-exam 52e3096 (fix diff 2ec059e..52e3096). Verdict under re-review: t-9200 (forge/specs/reviews/t-9198-single-exam-spec.md).

## Verdict lines

- F1 (order, folder race): fixed with a new defect -- N2.2, item 2 (claim_dir), guard 3, table A, test lines 1 and 3 carry the replacement; the bare step leaves order dependence back in after an outage or a failed judge (R1)
- F2 (key, harness): fixed -- item 4 keyed, item 5 key_digest and snapshot, guard 2, test line 1, table B
- F3 (unmeasured column): fixed -- item 5 `um`, the header, guard 1, test lines 1 and 2, table A
- F4 (existing tests): fixed -- DoD names both rows with `doc`, `keys`, the key on the score rows; judge_parts reads `(s.get("judge") or "")`
- F5 (judged_now fails open): fixed -- an unfound part is false; the test row has `J9`
- F6 (sort): fixed -- `(stamp, int(seq))`, the A-9/A-10 row; one test-row gap opened by the designer's keyed (R2)
- F7 (estimated): fixed -- section 2, N2.1, check_set_rows, guard 5, by-step cell, table B
- F8 (judges): fixed -- item 5 reads the judge parts in every runs.jsonl under base, `unfound <id>`
- F9 (test rows): fixed -- argv tail column, `--rule majority` in test line 2, "never an edited expectation"
- F10 (calibration): fixed -- calibration.md in N1's owns (item 6), out of N2's, R1 in two steps, R2 replaced, section 6 and DoD agree
- F11 (passage_marks): fixed -- one helper for ruler and tally, ruler bytes checked by the DoD
- the designer's deviation (keyed fails closed with no score row): fit -- see Spot-checks
- class completeness: walked the bare reuse path (step 1 alone, then participants, sequential and parallel), what counts as measured versus reusable (measured_runs versus `failed`), every place one fix touches (guards, checks table, table A and B, test lines 1 to 3, DoD rows, owns of N1 and N2), and the deleted lines of Forks, Contradictions, Edges, Readers and Small choices
- one road: fit -- unchanged by the fix round; the bare step is the same `seeded.py run`
- VARIETY: fit -- a run with no score row and a judge part with no run row are both refused for reuse, never passed
- probe: none -- plan gate, no code
- overall: blocker, failure_class: spec; blocking findings 1 (R1)

## Findings

**R1 (blocking; N2.2 line "The single exam", item 6 R1). The bare step stops at finished.txt, which does not mean three reusable bare runs.**
seeded.py::repeated computes its loop count once (`range(max(0, ex.repeat - measured_runs(scores)))`); seeded.py::run_once retries an unmeasured run only once. So a rate limit that hits a run and its retry leaves a task with 2 measured bare runs, and finished.txt is still written. Second case: a run whose judge failed on one item counts in measured_runs (its other rows are caught or missed), but seeded.py::reusable puts it in `failed`, so participants reuse only 2.
Trace, opus task X, bare at 2 reusable runs, critic and lead started in parallel as N2.2 allows: each run's repeated() launches its own third bare run. Critic gets caught, so bare reads (c, c, c). Critic new is caught 2/2, the outcomes agree, there is no third run, and X is solved. Lead's bare run misses, so bare reads (c, c, m), which is missed. Lead new is caught 2/2 and disagrees, adaptive gives it a third run, and that run may miss. This is F1's mechanism again, and the table's bare row is whichever folder came last. With one participant per model the count holds. Guard 3's "so order changes nothing" holds only once every task has 3 reusable bare runs.
Fix, N2.2 (blocks), replace `Once that folder holds finished.txt, one run per participant,` with:
`Once it has finished, rerun it until a rerun launches no run (its runs.jsonl holds only run ids of earlier folders; at most twice, else no participant runs): an outage or a failed judge leaves a task under 3 reusable bare runs. Then one run per participant,`
(a rerun reuses the reusable runs through reusable(), since bare has `reuse: true`, and repeated() tops up only the missing ones.)
Fix, item 6 R1 (blocks), replace `then, once it has finished,` with `then, once a rerun of it launches no run,`.

**R2 (non-blocking, fix before merge; item 4 test).** keyed() fails closed for a run with no score row. The row "matching runs `A-1`, `A-2`, `A-9`, `A-10` -> `["A-1", "A-2", "A-9"]`" names only A-1's score row in the preamble. A builder who adds only run rows gets `["A-1"]` and would have to guess whether the code or the row is wrong. Replace `matching runs `A-1`, `A-2`, `A-9`, `A-10` -> ` with `matching runs `A-1`, `A-2`, `A-9`, `A-10`, each with a score row as A-1's -> `.

**Size.** The file is 39,997 bytes, and R1 and R2 add 266. These cuts pay for them; each is a duplicate or carries no load:
- N2.1 test: delete ` (the tree holds 62 key files, 88 plants, 61 intact passages: verdict t-9200 spot-check)`. The Reading trail's "Cited, not re-measured" line carries the same counts.
- Section 1, factory/: delete ` The 13 axes of the plan's section "What is touched" stay untouched.`
- Small choices: delete the bullet `- At most RUNS (3) reused per task and arm, earliest first by (stamp, int(seq)).` Item 4 and guard 3 state it.
- r1 section: `- F6: item 4 sort; Small choices; item 4 test.` becomes `- F6: item 4 sort; item 4 test.`
Measured result of all seven replacements, applied in memory to the file: 39,987 bytes.

## Seam and class notes

- Owns: N2 holds sets.yaml and EXAMS.md; N1 holds seeded.py, test_seeded.py, arms.yaml, and calibration.md R1/R2. They are disjoint, and section 3's "not touched" names calibration as N1's. Section 6 and the DoD agree.
- Consistency of the touched places, checked one by one. Checks table rows 1, 3, 5, 6, 7, 8 match items 1, 2, 4, 5. Guards 1, 2, 3, 5 match items 4 and 5. Table A has 27 rows; all 23 old rows are kept and the 4 new ones (claim, unmeasured, differing key/harness, 4 bare runs) each have a test line (3, 2, 2, 4). Test line 1's snapshot, header and `| 0 |` cells match item 5's formats. Its by-step `0 estimated` matches the step row (no `estimated` field means the default `[]`). Test line 2 covers unmeasured, key, harness, estimated, majority and unfound.
- The R1 fix is protocol text, so it needs no test row (N2.2 test: none, read at acceptance).

## Spot-checks

- Lead's question 3, today's code path. `--arm bare --repeat 3` alone: rows = [bare], seeded.py::reference returns `bare` (old absent, bare present), and run_task returns before adaptive (`CANDIDATE not in got`). repeated() launches 3 bare runs per task, given each run is measured. Then `--arm new --arm bare`: bare is reused (at most RUNS, so repeated() and adaptive() add 0), new gets 2 runs plus a third on disagreement, which is the same for every participant. The fingerprint is equal across roles: built_role gives `worker` and task_dir does not depend on the role. prior_rows reads base `all/` for every participant (Exam name). One model with one participant gives the same count. The only order dependence left is R1.
- Lead's question 2, the deviation. A measured run always has score rows, because score_rows emits a row per all_items(key) entry. So "no score row" happens only in type-built fixtures, and failing closed costs only a relaunch. test_three_exams_with_reuse: every exam runs the new code, so the old arm's score rows carry `key`. Its judge rows sit in runs.jsonl of the folder where the run was launched, and prior_rows reads every folder. arm.py::fingerprint sets `model`. So the old arm is still reused. Its expected `bare 0/2` holds because the world fixture's bare gets no `reuse`. Fail-closed is right.
- DoD rows of F4, traced against the code. test_a_run_with_an_unmeasured_catch_is_not_reused: A-2 is in `failed`; A-1 is keyed, judge_parts is empty (so true) and matches holds, so the result is `["A-1", "B-2"]`. test_only_the_old_arm_is_reused: `{"id": "bare"}` returns [] before `jm`; the old row has `reuse` and a keyed score row, so `["A-1"]`. jm short-circuits on `doc.launch.judge_model`, so `row["model"]` is never read. test_score_rows_copy_price_fields_and_invent_none reads only price/agree/rate_rows, so the new `key` field leaves it green.
- Dropped content (point 4). Python over both versions: table A dropped none of its 23 rows; bullet counts of section 5 are 9 and 9, section 6 13 and 13, DoD 6 and 7, Small choices 7 and 8. The Forks lost their (b) options and their reasons. The decided (a) texts remain, and the F5 axes/tier duty is kept in item 6 and the DoD. C1 lost the quoted descriptions; its claim and carrier remain. Nothing load-bearing was dropped.
- Parallel reads: prior_rows reads other participants' unfinished folders once, at Exam init. A half-written line there makes read_jsonl raise Refuse before claim_dir, so the run fails loudly and does not corrupt anything. new is never reused, and bare copies are deduplicated by run id and once().

## Trail

- Read: the verdict t-9200 whole; the spec at 52e3096 whole; seeded.py 170-186, 440-514, 597-832, 917-937; test_seeded.py 232-241, 336-366, 700-759; arm.py Grep `fingerprint|"model"` (231-234: model in the fingerprint).
- `git status --porcelain` -> empty; `git log --oneline -3` -> `52e3096 One-set exam spec: header trimmed ...`, `3b56c5a ... fix round r1 ...`, `194e82f Plan review ...`.
- `git diff 2ec059e 52e3096 -- <spec>`, deleted lines Grep'd for fork/edge/reader/DoD/test; python over `git show 2ec059e:<spec>` and the new file: `23 27`, `dropped: []`, `## 5. 9 9`, `## 6. 13 13`, `## 8. 6 7`, `## Small 7 8`.
- `wc -c <spec>` -> 39997; the file is LF. Python applying the seven replacements above in memory -> `39987`.
- Grep over forge/tests `reusable|seeded\.reuse\(|"reuse"|score_rows\(` -> 4 hits (lines 239, 718, 724, 726), all answered above.
