# Build report t-11592ZSB: `forge/tools/to_main.py` (L-709CWD)

Branch `w/t-11592ZSB`, worktree `C:/QAFactory/forge2-wt/t-11592ZSB`, base 8edec601b. Not pushed. No live gh call.
Commits: 26e68d094 (the work), a1164995c (lint, suppress), 3fbc1bf53 (reuse of `journal.branch_in_main`).
The wall cap (2880 s) was passed at the end, by about one CI wait.

## dispatch check
1. Claims. `child.run_child` takes `err`: holds. No tool in `forge/tools` or `forge/hooks` merges a pull request: holds (only the
`gh pr create` line `worklist.py` prints; control: the same search finds `worktree_blocks`, `ls-remote`). `rules_coordinator`
63071 of 63187: holds (now 63116). gh flags: not checked (no live call; the card's section 8 reads).
`journal.own_tip` behaves otherwise than the card needs: it answers "" also when git cannot say and for a tip the local main holds.
2. Fit: three points, each settled the safe or literal way, none asked beforehand.
   - "A crash: exit 3" against `otherwise:` "exit 2 when this call has sent nothing out": a crash is 3 (the card's section 2).
   - "a draft (`<title>`)" against the step 1.5 field list with no `title`: `title` added to that query.
   - Silent: a call that finds the merge done asks no accept, and its span is empty, so it has no "carried tasks". It prints no
     `carries:` and no per-card `owed:` line. If the first call died between merge and tidying, that reminder is lost.
3. Outside owns: none.
4. Mechanism paths: `dispatch:` line not printed. Touched: `forge/tools/to_main.py`, `forge/mechanisms.json`, `forge/calibration.md`,
`forge/rule-origins.md`, `forge/COORDINATOR.md` (all in 26e68d094; `to_main.py` also in a1164995c and 3fbc1bf53), per the card's list;
`mechanism_paths` itself was not run.

## Plan
| item | state | files |
|---|---|---|
| steps 1-5, exit table, owed lines | DONE | `forge/tools/to_main.py` |
| section 3 tests | DONE (see the time limit below) | `forge/tests/test_to_main.py` |
| section 4 rows and texts, K27 | DONE | mechanisms.json, calibration.md, rule-origins.md, COORDINATOR.md, docs/road.md, docs/README.md |

## Verification (on 3fbc1bf53's content)
- `pytest -q forge/tests/test_to_main.py`: `5 passed in 162.97s`.
- `size_ratchet.py`: exit 0. `refs.py check`: `refs: green`. `rule_cuts.py` (on the first commit's content): `0 fragments, 0 ids gone`.
- `ci.py --local --head HEAD`: exit 0, `not built: 0`, 16 `ok` rows. It was run three times, not once: the first was red (lint:
  an unused name in the test; suppress: a `noqa`), the last followed the reuse change. CRAP and coverage are not judged locally.
- Can the tests fail: with `--match-head-commit` removed `test_the_merge_names_the_commit` fails; with the second `accepts()`
  removed `test_what_never_merges` fails at "a defect_found at the second look". Both changes were rolled back by byte copy (hash equal).
  No red run existed before the code: a new tool, not a defect item.

## Differs from the card
- The open or pending task check does not call `journal.own_tip`: it refuses when the tip of `w/<task>` is in the span and is not
  `journal.cut_point`. This also stops when git cannot say and on a tip the local main holds.
- That check runs before the bare-commit check, so a returned task merged beside is named by its id.
- A pull request state other than OPEN, MERGED or CLOSED stops.
- **The test file takes 100-165 s here (over 500 s once, on a loaded machine), against the card's and TESTING.md item 5's 10 s.**
  The cost is real git processes on Windows over the card's rows. Time on CI (Linux): not measured.
- **Size: 417 nonblank lines against the estimate of 210-230.** Branch count: 469 code lines added, 313 test lines.
- Test rows beyond the card's list: not a `w/` branch, `--wait` 0 and 3601, an unparsable journal line. Not tested: the `--wait` 3600 edge.
- argparse's own usage errors (exit 2) go to stderr without the `to_main: ` prefix.

## Effect claimed
An accepted branch lands only at the exact commit whose checks are green. Least refutation: the two mutations above, or a first
real landing. Unproven: every gh flag and answer shape on a live host, `git push` through this repository's hooks from a branch's
worktree, the strict-protection race (the card's unknown).

## Functions (complexity from `crap_ratchet.py --local --list`; coverage not importable here, so CRAP itself is not measured)
`accepts` 14, `data` 14, `found` 13, `runs` 12, `bare` 10, `main` 10, `look` 9, `tidy` 9, `drop_tree` 8, `push` 8, the rest 7 or less
(`ancestor` is now 1). At limit 20 a function of 14 needs about 70 per cent coverage.

## Similar
`grep -rnE 'worktree_blocks\(|branch_in_main\(|--is-ancestor|ls-remote|run_child\(|"--ignored"|worktree", *"remove|add_paths\(|gh pr (create|merge)' forge/tools forge/hooks`
- reused: `worktree_blocks`, `branch_in_main`, `run_child`, `add_paths`, `cut_point`, `task_of`, `record_path`, `door`.
- `journal.task_tree` against `linked_tree`: differs (it answers root when there is no tree and raises on a prunable one; here the HEAD
  is needed and the main checkout is excluded).
- `session_start.py` tree_state and remove_tree: differs (the card, section 4).
- `spend_share.py`, `replay.py`, `pre-push`: other questions (another remote, another root).

## Hand-back lines
- carry: L-709CWD -> none (the dispatch names no carry row)
- friction: n/a -- no tool a role calls before this; `to_main.py` is new, one call for the coordinator
- choices and their otherwise: an unnamed answer of gh, git or the host -> stop, words shown, exit 3 (2 with nothing sent)
- new config keys: none
- axis 1: covered; tier: builder
- beyond `given` needed: `forge/project/ROLES.md`, `forge/COORDINATOR.md`, `forge/rule-origins.md`, `forge/start/ci.yml`
- left running: nothing of mine; all waits were bounded and have ended
- snag: the 10 s limit for a new test file cannot hold for a git story file on Windows -> the card's test line and TESTING.md item 5
  disagree with the machine -> the Lead reads the CI time and rules
