# Re-review t-10016JGZ: N5 fix round 2, branch w/t-10015JGZ, 6b25d80..23c6262

Answers: review t-10014JGZ (forge/specs/reviews/20261209-t-10013JGZ-n5-fix-rereview.md), findings A and B. Only the fix diff is reviewed (4 files, +37/-5). Spec: forge/specs/drafts/20261209-one-tracker-p1-3-draft.md, N5 change() line, now amended by the Lead to "at most len(known)".

## Per finding

- A (milestones cap counted the live order): fixed. serve.py milestones_arg now checks `len(chosen) > len(known)`. The rows follow the Lead's edges:
  - Good row: `["a","b","z"]` (z is done, order has 2) passes as `--milestones a,b,z`.
  - The duplicates row is now `["a","b","z","a"]`, 4 long against known 3, and is refused.
  - `["a"]*30` is still refused.
  - Dropped keys are still outside known (known_milestones excludes state dropped).
- B (rows file read twice; wrong text for a missing rows file): fixed.
  - (i) worklist.rows_of_bytes(raw) holds the old load_rows body. load_rows opens the file, reads it, and returns rows_of_bytes(raw). read_work reads `rows_raw` once, parses those bytes with rows_of_bytes, and hashes the same bytes into the stamp.
  - (ii) A missing or unreadable rows file now gives `rows file forge/worklist-rows.yaml: <strerror>`. A missing work list keeps "Список работ ещё не создан.", and the list is checked first.
  - (iii) The open of the store stays in serve. That shape was prescribed and accepted under finding 4. The fix copies one new text into serve, which is finding D below.

## Verdict lines

- forge/tools/worklist.py: fit_with_fixes -- the split keeps load_rows' behaviour for every caller (Spot-checks). The except tuple of rows_of_bytes keeps a dead OSError/strerror arm (finding E).
- forge/board/serve.py: fit_with_fixes -- A and B are fixed. The refusal text of the rows read is copied from load_rows (finding D).
- tests (Q5): fit -- the new rows kill the reverts of A and B by reading (Spot-checks). Expected values come from review t-10014JGZ A/B and the amended spec line. There is no duplicate row: the rows_of_bytes equality row is the only one on the new function, and test_missing_rows_file_names_it is the only missing-file row in test_serve.py. One world is built per test. Both new rows sit in their existing files with no new file. Not testable at a door: whether serve parses the very bytes it hashes. A mutant calling load_rows(ROOT) instead passes every row, because it differs only under a concurrent write. That is an internal boundary, so it is no finding.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- finding D. Grepped `rows file %s` over forge/*.py: 3 hits (serve.py:69, worklist.py:169, worklist.py:188). The positive control is the same grep shape, which finds the two worklist sites. `load_rows|rows_of_bytes` over the repo: the only new reader is serve's. budget.py has an unrelated load_rows of its own that the diff does not touch.
- CODE QUALITY: fit_with_fixes -- finding E (a dead branch). rows_of_bytes runs 16 lines and load_rows 7, at 2 levels. The rest of milestones_arg is unchanged.
- one road: fit -- no language, project or case branch. Exclusions that stay: none.
- factory node: fit -- not a factory node (spec section 1); no `project differs:` or `free agent:` owed.
- VARIETY: fit -- a done key is now a known value at every write door. A rows file that is missing, unreadable, not UTF-8, or the wrong shape is refused loudly with the file named (witness), with no silent default.
- architecture: fit -- the commit names I1, I2 and I7.
  - I1: writes are still only owner-set argv, and the row asserting unchanged store bytes stays.
  - I2: the rows are parsed only by worklist (rows_of_bytes is load_rows' own body).
  - I7: the revision still covers the rows bytes.
  - I8 is untouched and correctly not named. No producer is removed and no reader is starved.
- class completeness: walked the cap class at both milestone write doors. On the list path the cap now counts known. The group path has no cap and moved_keys refuses a target outside the order. Walked every load_rows caller (siblings line): check_coverage.py:17, carry.py:279, and worklist.py:233, 1046, 1379, 1419. All go through the unchanged load_rows, so their text and exception type are identical. Walked the neighbours of the rows read in read_work: missing, unreadable, bad UTF-8, wrong shape and None (witness). Walked the refusal-text class: finding D.
- probe: none -- forge 2 has no mutation runner with `--root` ("tool: none yet"). Killing power is judged by reading below. The tree is clean (`git status --porcelain` printed nothing).
- overall: fit_with_fixes, 0 blocking findings.

## Findings

D. Fix before merge, not blocking. serve.py:66-69 against worklist.py:165-169.
   - The fix adds a second builder of the rows-file refusal text in serve: `"rows file %s: %s" % (worklist.ROWS, exc.strerror or exc)`. load_rows carries the same text, and the comment admits the copy ("the same text load_rows gives").
   - Surface: the refusal-text builder of the rows read.
   - Failure scenario: a later edit of load_rows' text (say, naming the root) leaves the board on the old wording. test_missing_rows_file_names_it matches only `rows file .*worklist-rows`, so it would not see the drift.
   - Fix: one worklist reader of the rows bytes, e.g. `rows_bytes(root)` (open, read, the one Refuse). load_rows becomes `rows_of_bytes(rows_bytes(root))`. read_work calls `worklist.rows_bytes(str(ROOT))` inside its existing `except worklist.Refuse`. That leaves one text, one reader and one parser. The behaviour at the door is unchanged, so the existing rows keep it.
   - Neighbours: the store read in read_work keeps its own texts, as finding 4 accepted. No other copy was found (grep above).

E. Fix before merge, not blocking. worklist.py:187-188, rows_of_bytes.
   - The except tuple still lists OSError, and the message still takes `getattr(e, "strerror", None)`. No read happens inside rows_of_bytes any more, so neither arm can fire.
   - Witness: `b'\xff'`, `b'{}'` and None all reach the text through `e` (Trail).
   - Fix: drop OSError from the tuple and use `% (ROWS, e)`. The messages stay identical, since strerror was None on every reachable exception.

## Seam and class notes

- worklist.py: rows_of_bytes sits right after load_rows and nothing is reordered. The tests are one row edit plus rows appended at the end of each file. CRLF count is 0 in all four files. The commit message has 0 Cyrillic characters. The Cyrillic in serve.py is the board's pre-existing UI text under forge/, not factory/.

## Spot-checks

- 209 passed: the DoD, reproduced. This matches the builder's hand-back.
- load_rows behaviour for callers:
  - The old read error text was `getattr(e,"strerror",None) or e`. The new one is `e.strerror or e`, and every OSError has a strerror attribute, so the text is the same.
  - The exception type stays Refuse, and the set of caught exceptions is the same.
  - Witness: load_rows on an empty dir gives `rows file forge/worklist-rows.yaml: No such file or directory`.
- Killing power by reading:
  - A reverted to `len(order)`: the good row `a,b,z` (3 > 2) raises, killed.
  - The cap dropped: `["a","b","z","a"]` and `["a"]*30` reach the subprocess, so `len(seen) == count` fails, killed.
  - `>` turned into `>=`: the good row raises (3 >= 3), killed.
  - B(ii) reverted (the rows read back under the list's try): the first raises in test_missing_rows_file_names_it get the list text, killed.
  - rows_of_bytes losing its Refuse wrap: the `b"{"` row gets a JSONDecodeError instead, killed.
- Spec: draft N5 change() line now reads "at most len(kn[own])" (grep `at most`), which matches the code.
- CI: no run of the branch named; ratchets not read.

## Trail

- Read: review t-10014JGZ (whole); `git diff 6b25d80 23c6262` (whole); the commit message of 23c6262; worklist.py read_store, load_rows, rows_of_bytes, known_milestones; serve.py read_work, milestones_arg; test_serve.py test_change_goes_through_owner_set; draft I1-I9 and the N5 change() line.
- `git status --porcelain` in /home/user/wt/t-10015JGZ printed nothing.
- `python -B -m pytest forge/tests/test_serve.py forge/tests/test_worklist.py -q` in /home/user/wt/t-10015JGZ: `209 passed in 14.75s`.
- Scratch witness (scratchpad t-10016JGZ-1, read-only import of the worktree's worklist.py):
  - `Refuse: rows file forge/worklist-rows.yaml: No such file or directory`
  - `... 'utf-8' codec can't decode byte 0xff in position 0: invalid start byte`
  - `... 'kinds'`
  - `... 'NoneType' object has no attribute 'decode'`
- Greps:
  - `rows file %s` over forge *.py: 3 hits.
  - `load_rows|rows_of_bytes` over *.py: the callers listed above.
  - `\r` count: 0 in each of the four files.
  - `at most` in the draft: line 151 says len(known).
