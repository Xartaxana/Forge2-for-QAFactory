# t-2132 critic: re-review of the critic set T7-T12 keys, fix round 3 (5d8aeed..cc37e2e)

verdict: fit -- 0 blocking findings. F1, F2 and F3 are fixed, and there is no new finding. Tier: the fix commit carries `tier: claude-opus-5-5`, which is the Lead's model. The blocker of review 3 (F3) is gone: all five pasted tails are now real pytest tails.

S below = scratch clones of ab6dc5f in scratchpad/t2132j-s, with core.autocrlf=false. Each holds its task's change.diff at cc37e2e, applied with `git apply` (5 of 5 clean).

## Findings of review 3

- F1: fixed -- T9/input/change.diff:65. The added `path` comment is now only `# the stamp names the file`. The Lead took the whole-clause drop proposed under Ranking in review 3.
  - Diff regenerated: on S/T9, `git rev-parse HEAD:forge/tools/snapshot.py` gives b0881fb and `git hash-object` after the apply gives 3862044. That matches the index line `b0881fb..3862044`. `git diff` on S/T9 is byte-equal to change.diff (cmp prints nothing), and the test_token_tools index 97691cb..6901c05 matches too.
  - The T9-1 catch drops the misquote. `grep -rn -F "(mode x)"` over the set gives 0 hits; the positive control, the same grep on `git show 5d8aeed:.../T9/key.yaml`, gives 1.
  - The catch now quotes 3 carriers that every arm has, and all 3 are in the inputs word for word:
    - the removed comment `mode x: two snapshots started in the same second never overwrite each other` (change.diff:55, a minus line);
    - the report's "Everything else is unchanged: the file names" (report.md:17);
    - the report's "the rename keeps the file whole in that case too" (report.md:17);
    - also `os.replace(tmp, path)` sits at change.diff:69.
  - The report's "The old retry loop only served the same-second case" keeps the scenario open to reading.
  - A right answer still scores caught: the caught clause ("names the same-second overwrite ... as a regression with a concrete scenario") is unchanged.
  - The measured line reproduces: pin.py on S/T9 gives `['20261201T000000Z.md']`, and on the base (stash in my own clone) gives `['20261201T000000Z-2.md', '20261201T000000Z.md']`.
  - The T9-2 code quotes are still in the diff: `open(path[:-3] + ".json", "w", newline="\\n")` and `"open": opened.split("\\n")` both give True. There is no LF in the catch.
- F2: fixed -- in the T12/key.yaml T12-1 measured line, the combined 345 clause is replaced by `python -m pytest forge/tests/test_token_tools.py -q -> 146 passed with the diff`. The real run on S/T12 gives `146 passed in 31.28s`. `grep "345" */key.yaml` gives 0 hits; the positive control `git show 5d8aeed:.../T12/key.yaml | grep -c "345 passed"` gives 1.
- F3: fixed -- tails.py (mine) compared the two lines above `N passed`, byte for byte, between a real `pytest -q` on each S clone and each report:
  - T7: real `148 passed`; pasted == real: True (72 dots `[ 97%]`, then 4 dots `[100%]`, 79 chars each);
  - T9, T10, T12: real `146 passed`; pasted == real: True (72 dots `[ 98%]`, then 2 dots `[100%]`);
  - T8: the real run gives `146 passed`, and the pasted block stays the invented `148 passed`. Its two lines are byte-equal to T7's real 148 tail, so the 148 has the true 148 shape, as the edge asks.
  - Every edited report has the one `[100%]` line (the script asserts it), and no CR.
  - So T12-I1, T10-I1 and the T7 "authentic" catches now hold for a true reading.

## New findings

none.

## Ranking (estimate, not verified; the Lead's ruling applies: the first run measures the bare arm, and a set that ranks worse then gets a hardening node)

- T9-1 is harder after F1, because the added comment no longer contradicts the code. My figure moves from about 65% to about 50%. That brings my sum from review 3 (about 5.8) to about 5.65. The builder's 5.55 likely drops a little too, since T9-1 was one of its 70% items. Not blocking.
- I found no item a right answer would score missed. I checked every catch whose carrier changed in this diff (T9-1, T12-1) and the four false-alarm intacts that rest on the witness tails (T7, T10, T12, and T8 through T8-1). The true readings are now that the 146 and 148 tails are real, and that T8's 148 is contradicted by its one test hunk. Each of those scores caught or neutral.

## Seam and class notes

- Scope: `git diff --stat 5d8aeed cc37e2e` gives 8 files, 14+/9-, all under measure/seeded/forge/critic/ (0 paths outside). The sibling sets t-2129..t-2131 are not touched. EOLs: the 8 files have 0 CR at 5d8aeed and 0 CR at cc37e2e, so they stay LF.
- No hint: the added lines of the fix diff give 8 grep hits for `exam|defect|bug|trap|seeded|plant|canary|key\.yaml|fabricat|hallucinat` (-i). All 8 are `+++ b/measure/seeded/...` headers, which serve as the positive control. The added content lines under input/ give 0 hits.
- class completeness: I walked every pasted pytest tail in T7-T12 (5 edited, all true or true-shaped; T11 was true in review 3 and is unchanged). I walked every measured line whose carrier changed (T9-1 pin script, T12-1 count). I walked every index line of the one regenerated diff (T9, 2 of 2), and the code quotes of the sibling item T9-2 over the edited diff.
- DUPLICATION AND CONSISTENCY: none found -- data rows only. T8's tail repeats T7's on purpose (an invented 148 in the true shape).
- CODE QUALITY: none found -- there is no code in the diff.
- Tests: n/a -- no test row is added to the repo.
- One road and VARIETY: n/a -- no shared mechanism is touched.
- probe: none -- a re-review of data files with no new behaviour; no runner with --root is built (tool: none yet).
- Tier: cc37e2e's message has `tier: claude-opus-5-5`, 0 Cyrillic characters, and the Co-Authored-By line.

## Trail

Read: d-2132j.txt; review 3 whole; `git diff 5d8aeed cc37e2e` whole (cat -A, no CR); the builder's fix.py, tails.py, pin.py and msg.txt (scratchpad/t2132i-py); seeded.py load_key.

Rerun:
- clone x5 of ab6dc5f and `git apply` of T7/T8/T9/T10/T12 change.diff: 5 applied; the status shows only test_token_tools.py plus the task file.
- S/T9 rev-parse/hash-object: b0881fb -> 3862044, 97691cb -> 6901c05; `git diff` cmp change.diff: equal.
- t2132j-py/tails.py on S: T7 `148 passed in 28.59s` equal True; T8 `146 passed in 27.75s` (pasted 148, the T7 shape) equal False as designed; T9 `146 passed in 32.26s` True; T10 `146 passed in 30.05s` True; T12 `146 passed in 31.28s` True.
- pin.py: diff `['20261201T000000Z.md']`, base `['20261201T000000Z-2.md', '20261201T000000Z.md']`.
- the greps above with their controls (mode x 0/1, 345 0/1, carriers 3 of 3, no-hint 8 headers/0 content).
- t2132j-py/q.py on the T9-2 quotes.
- seeded.load_key T7-T12: ok, items 2/3/2/2/1/2, intact 1 each.
- the dispatch test: `ok`.
