verdict: blocker
failure_class: spec (the test table of A1.6 is about 3.6 times the node's code; the code itself is fit)
reviewed: forge/specs/20261215-cal2-L-457WAS-draft.md at 87e5248f (draft t-10327WAS with the Lead's rulings); the draft's code applied verbatim (fenced blocks extracted by script) to a scratch tree from `git archive HEAD`

draft code (A1.1-A1.5, constants, render, recut, judged_here, docstring): fit -- real file `check ok` here, hand edits (a) (b) (c) and the store-line deletion red, 87 passed
gate C1 (re-cut after any host-local drop): fit -- a superset of the review's gate; every extra run is the identity or a true red (Spot-checks 3)
F1 (real-file row kept): fit -- F2 (no change for a file-side NO_TX): fit
tests (A1.6): blocker -- 120 added test lines against 33 added code lines (TESTING.md item 5; designer.md: a table longer than the node's code can carry is a spec defect); duplicates are ordered above the rows that guard new doors (fix 1)
one road: fit -- the re-cut runs after either HOST_LOCAL row by one function; no language, project or OS branch
factory node: n/a -- no `factory/` path (the draft's manifest-skip line); no `project differs:` / `free agent:` answer is owed
variety: fit -- a recount with no marker takes total = shown lines; a room of 0 or below never raises; no block, no silent default, no hand-off
duplication and consistency: none found beyond the draft -- CUT_FMT/CUT_RE follow the existing WINDOW_FMT/WINDOW pair in retro.py; Grep `\[cut: ` over forge/tools, forge/hooks, .claude found only write-only markers (dispatch.py retry cut, snapshot.py, session_start.py, retro.py cmd_missing), none parsed back
code quality: none found -- crap_ratchet.function_rows on the patched file: recut c=9 (15 lines), judged_here c=14 (17 lines), render c=15 (unchanged); nesting at most 2
class completeness: walked both HOST_LOCAL rows x (no cut, file cut, recount cut later, recount cut earlier, equal rooms) x edits (last line deleted, line added, lines swapped, task value, marker deleted, marker edited, total alone, store line deleted, store line added, store value, git line deleted, junk head lines); two leftovers are wording, fix 2
probe: none -- plan gate; no mutation runner with `--root` in forge 2. The draft's code was run as the dispatch asks, and red-before was measured with the new rows on the base code

## Findings

1. forge/specs/20261215-cal2-L-457WAS-draft.md, section A1.6 (test rows) -- blocking (a spec edit before dispatch; no code change).
   Measured: retro.py diff +33/-5 lines, test_start_tools.py +120 lines (98 nonblank). TESTING.md item 5 says a branch carries no more test lines than code lines. designer.md says a table longer than the node's code can carry is a spec defect. builder.md says a dispatch whose rows plainly cannot fit is returned as a question. As ordered, the builder's budget runs out after the real-file table and the fixture duplicates of (a) (b) (c). The rows that guard the only new doors the real file leaves open then go unwritten: the recount-cut-earlier path (positional fill plus PAST note) and the git-only drop.
   Fix (the decision is the Lead's), strongest first:
   (i) Real-file table: untouched 0, (a), (b), (c). The brief asks for each as a row. Add one row there: `("refuse (words.py): 31\n", "")` -> 1. It is DoD 4's store.md, red here, and it guards C3 at a cost of 1 line.
   (ii) Recount cut earlier: untouched -> 0 plus the PAST note; one line deleted -> 1. At base both are red-before, so they kill a dropped fill or note.
   (iii) Git-only drop with the marker edited -> 1 (the review's named case).
   Anything past the budget goes to `tests not written: <row> -- over budget`.
   Rows to cut, weakest first:
   - test_retro_cut_marker_is_one_carrier. It pins an internal constant; the bytes render writes are already pinned by test_token_tools.py test_retro_edges "many" (38 passed with the patch).
   - test_retro_recut_rows. recut is an internal function no door exposes. Its only unique kill is `max(room - 1, 0)`, and that is unobservable at the door: a room of 0 or below comes only from junk head lines, which are red anyway, and a negative slice does not raise.
   - The junk-head row (red with or without the max).
   - The uncut table and transcript-host rows 1-2. These are pre-existing behaviour: green at base.
   - The fixture (a), (b), (c). They duplicate the real-file rows: same store drop, recount cut later.
   - The store-value row. It is the unchanged residual.
   Also: every fixture row builds its own world with 2 subprocesses. Cutting the rows answers this as well.

2. Draft section 1, "Direction of error" -- non-blocking (wording; no code change). Two sentences claim more than the mechanism does.
   (a) "nothing on a host with the transcript (no drop, the re-cut never runs)" is false on a transcript host with no git-hooks journal. That is this host for a file holding `pre-push=k` (a9e39d3d shape), and for any file whose git line differs. The git row drops there and the re-cut runs. It is the identity on an untouched file. Measured on a fixture cut file with the transcript, git line deleted: exit 1, plus the notes `not judged here: refuse (git hooks) ...` and `not judged here: 1 detail lines past the recount's cut`. Main and the review's gate give exit 0 here. The red is true, but the PAST note fires on a hand edit. Fix: say the re-cut runs after a git drop too, and that a git line deleted from a cut file is now red, with that note beside it.
   (b) "a store line deleted or added by hand in a cut file ... goes red" fails when the details and marker are re-cut to match. Measured on a real copy: a second `refuse (dispatch.py): 1` added, `  task t-9784JGZ: 2` deleted, marker `11 of 29`: `check ok`, exit 0. The room the store lines imply is unjudged with them. Fix: name it under residual (i) as "a store-line count edited together with a matching re-cut". No node is proposed: with no transcript, a fake store line cannot be told from a real one.

## Seam and class notes
- Owns stay inside the brief's row A. The bytes render writes are unchanged: test_token_tools -k retro gives 38 passed with the patch. cmd_missing's marker is untouched.
- The base holds: `git rev-parse --short=8 origin/main` -> d7ed7de3, so d7ed7de is origin/main: yes. `git diff --stat d7ed7de HEAD -- retro.py test_start_tools.py test_token_tools.py` is empty. The checkout's branch is 7 ahead and 2 behind origin/main, but no owned file differs.
- Ruling on C1 against the proposal (store row dropped AND a marker present). The designer's gate adds three kinds of run:
  - A git-only drop with equal rooms (one git line each side): identity. The transcript-host rows pass.
  - A store drop with no marker on either side: total <= room, so identity.
  - A git-only drop where the file's head changed: a true red the proposal's gate would miss (finding 2a).
  No false red was found. One gate with fewer branches, and it is stricter: fit.
- Ruling on F1. CI runs `python -B -m pytest forge/tests` (forge/ci-jobs.json row `tests`), so the row is a CI witness. The window is recorded, so later journal lines stay outside it. If the file moves, open() fails and names the path.
- Ruling on F2. Grep `no transcript` over logs/retro gives 0 in each of the 7 files. The positive control `^refuse (git` gives 8 hits over 7 files. Fit.

## Spot-checks
1. The draft's numbers, derived by reading, are confirmed by a run. The file block has 18 head lines, 19 tasks and `10 of 29`. The recount (counts_block on the scratch tree) has 38 lines: 14 head lines with NO_TX last, 23 tasks and `  [cut: 6 of 29 detail lines]`, last task `t-9823JGZ`.
2. Live and hand edits, run with the patched retro.py:
   - The real file gives exit 0 with the store note and `check ok`. The same holds with `--root /home/user/Forge2-for-QAFactory`.
   - del, mark, both and store give exit 1 with the red line each.
   - All 7 logs/retro files give exit 0.
   - Control on the base code: 339087cb exit 1, the other 6 exit 0.
3. More edits on the real copy:
   - Red (exit 1): marker deleted; total alone (`10 of 30`); task value changed; two tasks swapped; a store line duplicated; git line deleted.
   - Green (exit 0), the declared residual: a store value edited; a store line added with a matching re-cut (finding 2b).
4. Tests: the base tree gives 56 passed in 11.84s; the patched tree 87 passed in 19.21s. The draft's derived fixture literals all held: no `assert old in text` fired.
5. Red-before: the new rows run on the base code give 14 failed and 17 passed. The failures are the untouched/residual exit-0 rows, the 4 recount-earlier rows, 6 recut rows and the round-trip row; the last 7 fail on a missing attribute, so they are not reds. The red-expected rows pass at base. They guard against over-hiding (the item-B shape), not against the false red.

## Trail
- Read: the draft (whole); rereview2 (whole); the brief (seams, part A, "for every part"). Also retro.py: docstring, constants, render, counts_block, HOST_LOCAL, judged_here, cmd_check; the counts block of 339087cb; test_start_tools.py helpers retro_store_fixture, retro_run and blind; builder.md, designer.md and TESTING.md on test volume.
- `git status --porcelain` in the main checkout lists only files of other sessions (a journal and three cal2 drafts); this review wrote only this file.
- Scratch tree /tmp/claude-0/s/474157687736/scratchpad/t-10332WAS-1:
  - `git archive HEAD | tar -x` into base/ and tree/.
  - apply.py extracts the draft's 8 fenced blocks: `blocks: 8`, `applied`. The diff shows the four edits as written.
- `python -B forge/tools/retro.py check logs/retro/339087cb-...md` (main checkout, unpatched): `not judged here: refuse (store tools) (no transcript on this host)` then `check red: ...`, exit=1.
- Patched: `check ok: logs/retro/339087cb-...md` exit=0. ed/del.md, mark.md, both.md and store.md each gave exit=1 with `check red: the counts block of ... differs from a recount`.
- `pytest forge/tests/test_start_tools.py -q -p no:cacheprovider`: base `56 passed in 11.84s`, patched `87 passed in 19.21s`. test_token_tools -k retro: `38 passed, 214 deselected in 10.53s`.
- Red-before (redbefore/ = base code + new tests): `14 failed, 17 passed, 56 deselected in 5.03s`.
- Fixture transcript host, git line deleted: exit 1, notes git + `1 detail lines past the recount's cut`. With `pre-push=4` set: exit 0, git note only.
- crap_ratchet.function_rows on the patched retro.py: render c=15, recut c=9, judged_here c=14.
- `diff base tree`: retro.py +33 -5, test_start_tools.py +120 (98 nonblank).
