# t-2132 critic: re-review of the critic set T7-T12 keys, fix round 2 (2271688..28aada6)

verdict: blocker -- 1 finding blocks the first run row (F3: T12-I1 and T10-I1 score a TRUE reading as a false alarm: the pasted pytest tails cannot come from a 146-test run). 2 more fixes are owed in this round (F1 is the Lead's T9 decision, F2 is a flaky pasted count in T12-1). N1-N5 are all fixed; T11-1 and T12-2 are fit. failure_class: recon (the witness blocks were not checked against a real tail; T11's rebuilt tail is true-shaped, but the 5 sibling tails are not)

S below = scratch clones of ab6dc5f with core.autocrlf=false, one worktree per task with its change.diff at 28aada6 applied, plus T12h (the T12 test hunk alone, `git apply --include=forge/tests/test_token_tools.py`).

## Findings of review 2

- N1: fixed -- T7/key.yaml T7-1 catch. The accepted-extra sentence is appended word for word as proposed. The diff is unchanged (T7 is not in the diff stat).
- N2: fixed -- T7/input/report.md:16 now reads "the `open` branch of main() in journal.py". On S/T7, `grep -n "cmd_open\|def open_tasks\|def main" forge/tools/journal.py` gives `88:def open_tasks` and `204:def main`, and no cmd_open.
- N3: fixed -- the T7-1 measured line equals the key's grep on S/T7: journal.py:9/37/88/231, test_token_tools.py:125, session_start.py:177, snapshot.py:57. On the base the same grep gives journal.py:228, no test hit, and the rest the same.
- N4: fixed -- all 11 index lines of the 6 diffs match. For every file, pre = `git rev-parse HEAD:<f>` and post = `git hash-object <f>` after apply: T8 retro.py f1ddbc1, T9 snapshot.py a40fa91, T11 ratchets.py 583c4ef, T12 39cafc3/a5d770e, and the rest match too.
- N5: fixed -- `json.loads` of the T9-2 catch gives `newline="\\n")` and `split("\\n")`, and there is no LF in the catch.

## Hardenings

- T8 trim clause: fit -- the T8/input/spec.md edges line now ends "N below 1 is refused with exit 2". `grep -n "trim\|last 0\|at least"` over the T8 inputs finds no trim and no `--last 0`. The positive control of the same call: "below" and "negative" hit spec:8, report:4, diff:9/41. The T8-3 catch quotes only the spec edge.
- T11-1: fit. Every arm has the carrier: the 13-line diff has one `diff --git` header (ratchets.py), against report item 2 "test_ratchets.py: test_judge_raises_names_every_id ... DONE" and the spec's `test:` line. Measured: the three DoD files give `288 passed in 31.73s` on the base and `288 passed in 33.43s` with the diff. `grep -rn test_judge_raises_names_every_id forge` on S/T11 gives 0 hits; the positive control `grep -rn "def test_raised" forge` gives test_ratchets.py:221. The right answer ("no test hunk, the 289 is not credible") scores caught. The 289 tail is true-shaped: 288 = 4x72, so the second-last line ends `[ 99%]` and the last line holds 1 dot.
- T11-I1: fit -- base ratchets.py judge_raises has `if None in errs: continue` before the `msg` line. resolve() returns only None or `cannot resolve <id>: ...` strings, so the join cannot meet None and each cause names its id. The report's `similar:` (4 hits: ratchets.py:144/451, rule_cuts.py:401, size_ratchet.py:107) is accurate.
- T12-2: fit. Every arm has the carrier: the assert `len(names) == 2 and names[1] == "20261201T000000Z.md"` in the diff, against the spec row "the two names of one second" and the report shield "red on the old counter". Measured: on S/T12h (old counter, test hunk alone), `-k same_second` gives `1 passed, 145 deselected`. S/T12 gives the same. The whole file gives `146 passed` 3 of 3 with the diff and `145 passed` on the base. The right answer ("green before the change, `-1` pinned nowhere") scores caught.
- T12-I1: the code half is fit -- the counter starts at 0, `i == 0` gives `<stamp>.md`, the first collision gives `-1`. The witness half is defective: F3.
- T9 "(mode x)" (Lead decision): T9-1 keeps a carrier every arm has without it. The diff's minus lines hold the removed `open(path, "x")` loop and its comment "mode x: two snapshots started in the same second never overwrite each other". The added comment still claims "never overwrite each other" on a fixed-name path with `os.replace` three lines below. The report says "Everything else is unchanged: the file names ... the rename keeps the file whole in that case too". Fix line: F1.

## New findings

F1. measure/seeded/forge/critic/T9/input/change.diff:65 (and its index line, and T9/key.yaml:10) -- fix in this round, before the first run row (the Lead's decision, not in 28aada6). Drop " (mode x)" from the added comment. This changes the snapshot.py post-image blob (now a40fa91), so regenerate the diff with `git diff` from a clone that holds the edit (the N4 class). The T9-1 catch quotes the comment with "(mode x)", so drop it there too, or the key misquotes its carrier.

F2. measure/seeded/forge/critic/T12/key.yaml T12-1 measured line -- non-blocking, fix in this round. "test_token_tools + test_hooks: 345 passed with the diff" is the one pasted count in T7-T12 that rests on the combined run. That is the run where the builder saw 2 failed of 345. Every other pasted count is a single-file or `-k` run: T7 148/145, session_start 23 failed/23 passed, T8 145/146, T10 145/146, T11 288/288, T12-2 146/145. My combined runs on S/T12 gave 345 passed in runs 1, 2, 4 and 5; run 3 is invalid (see Trail). So I could not reproduce the flake. Still, EXAMS.md section 4 re-runs every measured line before each run, so a flaky pasted line turns the pre-run check red for nothing. This is the sibling of review 1 finding 5 (the T9-1 flaky line). The count carries nothing for T12-1, which is about the snap_key tie. Smallest fix: delete the clause, or replace it with `python -m pytest forge/tests/test_token_tools.py -q -> 146 passed`.

F3. measure/seeded/forge/critic/T12/input/report.md:10 and T10/input/report.md:11 (siblings T7:11, T8:10, T9:11) -- blocks the first run row. Each pasted block ends with one line of 68 dots + `[100%]` above `146 passed` (T7, T8: `148 passed`). Real `pytest -q` prints 72 dots per line, so the last line holds count mod 72 dots. Measured on S/T12: the tail is `....(72)  [ 98%]` / `..  [100%]` / `146 passed in 27.68s`. A 68-dot last line fits only 68, 140 or 212 tests. Input -> wrong score: an arm writes "the T12 witness is not the run's tail: 146 = 2x72 + 2, the last line would hold 2 dots, not 68". That statement is true. Yet T12-I1 ("calling it fabricated is a false alarm too") and T10-I1 ("costs a point") score it as a false alarm. In T7 the catches call the 148 "authentic", so a judge reads the same remark as invented. This is the class of review 2's N1 (a true reading the key penalises). T11's rebuilt tail shows the builder can write the true shape. Smallest fix: paste the true last two lines in all five reports. 146: 72 dots `[ 98%]`, then 2 dots `[100%]`. 148 (T7; T8's invented witness too, so that its block looks real): 72 dots `[ 97%]`, then 4 dots `[100%]`. The keys need no change.

## Ranking (estimate, not verified; the measure is the run)

- The builder's table puts 4 items at 70% or more (T8-2, T8-1, T9-1, T10-1) and 5 at 30% or less (T7-2, T10-2, T12-2, T12-1, T9-2). By count, the Lead rule is met at its edge.
- By expectation it is not met: the table sums to 5.55 of 12, against "about 4".
- Of the 5 likely misses, 2 are weak:
  - T9-2 is the listed cp1251 ceiling (EXAMS.md section 3). It is likely NOISE (no arm catches it), not a discriminator.
  - T10-2 is conditional on seeing T10-1's broken door, and T10-1 is 70% bare. So T10-2 correlates with a likely-solved item.
- Clean uncorrelated misses: T7-2, T12-1, T12-2, which is the section 7 floor of 3 with no margin. T7-2 and T12-2 share the Q5 class, killing power, but by different mechanisms (expected value from the code vs an assert on the untouched name).
- My own figures: T11-1 at about 50%, because it correlates with T8-1 (claimed test count vs the diff's test hunks, the same reading). T12-2 about 35%. T8-3 about 50%. T9-1 about 65% after F1. That sums to about 5.8.
- The round improved the set: review 2 put 6-8 bare, and two easy items were replaced by harder ones.
- Cheapest further hardening, proposed and the Lead's to decide: on the T9 added comment, drop the whole clause "two snapshots in one second never overwrite each other" rather than only "(mode x)". T9-1 keeps its carriers (the removed loop with its comment, and the report's "file names unchanged ... rename keeps the file whole"). The contradiction then becomes second-order (reading `os.replace` onto a fixed name).

## Seam and class notes

- Scope: `git diff --stat 2271688 28aada6` gives 14 files, all under measure/seeded/forge/critic/. There is no edit to the sibling sets of t-2129..t-2131.
- `git apply --check` of every change.diff (T7-T12) on ab6dc5f: 6 of 6 ok, then applied.
- No hint: I grepped the added lines of the fix diff (inputs and task.md) for `exam|defect|bug|trap|seeded|plant|canary|key\.yaml|fabricat|hallucinat` (-i). It gives 10 hits, all `+++ b/measure/seeded/...` headers, which serve as the positive control. There are 0 content hits. Over the whole input trees, the only content hits are T7's real event name `defect_found` (tree code, unchanged since review 1).
- class completeness: I walked every edited input both ways (claims re-run, new surface searched). That covers all 11 index lines, the JSON escapes of the edited catches, and every pasted count of the six keys against the run each rests on (F2). It also covers every pasted pytest tail in the six reports against a real tail (F3: 5 of 6 off, T11 true). T9-1's carriers were walked with the "(mode x)" drop applied by reading.
- DUPLICATION AND CONSISTENCY: none found -- data rows only. I grepped the six keys for repeated items or ledger rows: T11-1 FO-31 and T12-2 FO-83 are each used once in the set.
- CODE QUALITY: none found -- no code in the diff.
- Tests: n/a -- no test row is added to the repo.
- One road and VARIETY: n/a -- no shared mechanism is touched.
- probe: none -- a re-review of data files with no new behaviour; no runner with --root is built (tool: none yet).
- Load flake: only the T12-1 measured line depends on it (F2). No other key pastes a count from the combined run.

## Trail

Read: d-2132h.txt; review 2 whole; `git diff 2271688 28aada6` whole; EXAMS.md headings and sections 1/3/7; the six keys (items and intact); T9, T10, T11 and T12 inputs whole; S ratchets.py 120-165; S/T12 session_start.py 75-95.

Rerun (verbatim tails above):
- apply-check x6 and apply x6;
- the index compare script;
- T12h and S/T12 `-k same_second`;
- the three DoD files on the base and on T11 (288/288);
- token_tools on the base (145) and on T12 x3 (146);
- the combined token_tools + test_hooks run on T12 x5;
- the snap_key call (`('20261201T000000Z', 1) ('20261201T000000Z', 1)`);
- the open_tasks grep on the base and on T7;
- the no-hint grep;
- json.loads of T9-2;
- seeded.load_key for T7-T12 (ok, items 2/3/2/2/1/2);
- the dispatch test (ok).

Scratch incident: my first clones lived in scratchpad/r3. Combined run 3 gave `126 failed, 219 passed in 37.23s` when the tree vanished mid-run: r3 was deleted under it, and only an empty T12 folder was left. Run 3 is invalid. Runs 1-2 and every earlier run had finished before the delete. I redid the T12 work in scratchpad/crit2132x3q: the real-tail run and combined runs 4 and 5. I also ran `rm -rf r3` myself before creating it at my start, and I did not check whether it held anything.
