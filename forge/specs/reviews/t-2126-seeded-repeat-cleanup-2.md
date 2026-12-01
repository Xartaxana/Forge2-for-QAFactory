verdict: blocker -- fix round 1 closes findings 1, 2, 4 and 7. Finding 3 is not closed: its new row still passes when the trees are deleted. Findings 5 and 6 are only partly closed. Finding 5's rule lets a repetition with an unmeasured judgment count as a pass (new finding A, blocking). failure_class: capability. Fix commit 711c21b on review bc762f3.

711c21b finding 1 (session sweep): closed -- the prefix is now `<copies_root>/forge-roles` mangled, plus `-`. The folder goes bottom-up by `os.rmdir`, `holds_file` counts a listing error as "not empty", and the listing sits inside the try. The probe kept every earlier victim (quoted in the trail). One residual from lossy name mangling: new finding B.
711c21b finding 2 (prefix row): closed -- M3 killed (`test_two_repetitions_then_cleanup`). The expected names are written by hand, and the kept list holds the bare `copies_root`, `-forge-rolesX`, `-old` and a foreign project.
711c21b finding 3 (exception keeps the trees): not closed -- `test_exception_keeps_the_trees` looks for any `tree` in the module-wide copies_root. The test just before it leaves 6 trees there (measured), so the row passes even when its own exam's trees are gone. Finding C.
711c21b finding 4 (`rep`): closed -- the card and EXAMS.md now say "each arm run row this exam launches"; a reused row keeps its own and a judge row has none. That matches `attempt` (`rep=rep`), `reuse` (prior rows copied) and `keep_judge` (no rep).
711c21b finding 5 (unknown never passes): partly closed -- `every(['caught','unmeasured','unmeasured'])` -> `unmeasured` now, but `every(['caught','caught','unmeasured'])` -> `caught`, with no rerun behind it. Finding A, blocks.
711c21b finding 6 (one road, harness folder): partly closed -- the real `measure/seeded/arms.yaml` launch row carries `sessions_dir` (loaded through `load_arms`: `{config_dir}/projects`), not only the fixture. The env name, its default and the name mangling are still coded for Claude, and a folder that does not exist is skipped silently. Findings D and E.
711c21b finding 7 (AR-n named): closed -- the commit text names AR-27/AR-28 and AR-1.
711c21b tests: blocker -- M3 killed. M4 (`os.rmdir` -> `shutil.rmtree`) survived (finding F). The finding 3 row is vacuous (finding C). M5 was invalid (quoting; it counts against the cap). Control: 93 passed.
711c21b card C2-6 bullet: fit_with_fixes -- "a folder of another project ... is never touched" claims more than a prefix match over a lossy mangling checks (finding B). "at least N measured catches" is not what the code checks: it compares with REPEAT_MIN (finding A).
DUPLICATION AND CONSISTENCY: the new `sessions_dir` key has no type check, although the existing `types` helper in seeded.py does that job for arm rows (finding E). Otherwise none found: I grepped `os.rmdir|removedirs|holds_file|def drop_` and `CLAUDE_CONFIG_DIR|"projects"` over *.py. The hits are seeded.py and test_seeded.py only; the second grep is its own positive control, since it hits the known site.
CODE QUALITY: none found apart from the findings. `holds_file` is 4 lines, `sessions` 15, `drop_empty` 5, and nesting is 3 at most (try/for/if). CRLF: 0 at base and tip for seeded.py, test_seeded.py, EXAMS.md and arms.yaml.
one road / VARIETY: finding D. The `{config_dir}` resolution (`CLAUDE_CONFIG_DIR` or `~/.claude`) and the non-alphanumeric-to-`-` naming stay in code. A second harness's row gets either a printed "unknown" or, with a folder named, a silent no-op. A missing folder prints nothing (finding E). This is a fix of this round.
architecture: AR-27 (an unknown never passes) is touched by `every`, and finding A breaks it. AR-1 is touched by the optional `sessions_dir` key, which is closed by `fields` but untyped (finding E). The commit names both.
class completeness: two surfaces. First, deletion by a lossy name match in a shared folder. I walked the name boundary, a sibling project that mangles to the same name, a broad copies_root, a deep file, a path that cannot be listed, the race between the check and the removal, a non-string row value, a missing folder, and drive-letter case (a lowercase `c:` copies_root yields `c--...` and keeps everything: the safe direction). Second, the item score over repetitions. I walked a rerun after an unmeasured run, an unmeasured judgment with no rerun (adaptive third run, `--repeat 3`), and `--repeat N` above the floor.
ratchets: no CI run on w/t-2126 (`gh run list --branch w/t-2126` printed nothing; the branch is not pushed).
probe: 3 runs through the scratch runner (`mutate.py --root C:/QAFactory/forge2-wt/t-2126`: byte copy, apply, narrow test with -x, restore, sha256 compare). The control beside them, in a clean tree: 93 passed. M3 killed, M4 survived, M5 invalid. Every restore was sha256-equal, and `git status --porcelain` printed nothing afterwards.

## Findings
A. BLOCKS. measure/tools/seeded.py, `every` (`caught >= REPEAT_MIN`), against the card and the Lead's accepted reading ("at least REPEAT_MIN caught when a failed run was rerun with both rows kept"). The count cannot tell a rerun from a repetition that was never measured.
- Input: old and new disagree on a task, so `adaptive` gives the new arm a third run. That run's arm row is measured but its judge fails, so `marks_of` marks every critic item `unmeasured`. `run_once` reruns only when the arm row is not measured, so nothing is rerun. The item's catches are `[caught, caught, unmeasured]`, and `every` returns `caught` (pure call quoted).
- What the rules say: the card asks for "every repetition is measured and caught", and the Lead's reading names a rerun. Both give `unmeasured`.
- The same happens under `--repeat 3` when a key mixes a run-judged item with a critic item: the run item keeps the run "measured", so no top-up follows. The card says "at least N", but the code compares with REPEAT_MIN = 2.
- Smallest fix: `score_rows` copies `rep` from the run row. `outcomes` groups an item's catches by repetition, keyed by run-id stamp and rep; a row with no rep is keyed by its run. `every` then gives `caught` only when there is no miss and every repetition holds a `caught`. Add one row to `test_item_score_over_repetitions_both_ways`: two reps caught plus a rep with only `unmeasured` -> `unmeasured`.
- The other fork is the Lead's: keep the count, and the Lead widens the reading. The card then says "at least REPEAT_MIN (2) measured catches and no miss" and drops "every repetition is measured".
B. Fix before merge. measure/tools/seeded.py, `sessions` prefix, and the card C2-6 clause "a folder of another project ... is never touched".
- The mangling is lossy. The probe DELETED an empty `C--QAFactory-forge2-copies-seeded-forge-roles-backup`, which is also the name of a sibling project at `C:/QAFactory/forge2-copies/seeded-forge-roles-backup`, outside copies_root.
- Smallest fix: take the prefix from `ex.copies` (`<copies_root>/forge-roles/<role>/<stamp>`), mangled, plus `-`. Every arm tree (`fresh`) and judge folder (`ask_judge`) of the exam sits there, and it is the same scope as the tree sweep. Change the card wording and the test's prefix to match.
- Otherwise, reword the card to say that a path mangling to the same name cannot be told apart.
C. Fix before merge (finding 3 again). forge/tests/test_seeded.py, `test_exception_keeps_the_trees`.
- The assertion walks the whole module-scoped `world[1]["copies_root"]`. After `test_deletion_failure_is_printed` alone, 6 trees remain there (measured, trail), so a cleanup moved into a `finally` would still pass.
- Fix: take the set of `tree` folders before the call and assert that new ones exist after it (set difference), or walk only this exam's stamp folder.
D. Fix of this round (one road residual of finding 6). measure/tools/seeded.py, `projects_dir` (`os.environ.get("CLAUDE_CONFIG_DIR") or ... ".claude"`) and the mangling regex in `sessions`.
- Input: a second harness's launch row gives `sessions_dir: "<its home>/sessions"`. The sweep applies Claude's naming there, matches nothing and prints nothing.
- Smallest fix: the row carries the home as data, for example `"sessions_dir": "{env:CLAUDE_CONFIG_DIR|~/.claude}/projects"` (env name and default read from the row, with expanduser), plus `"sessions_naming": "cwd-nonalnum-dash"`. A naming value that the code does not know prints `cleanup: session naming unknown for this launch`.
E. Fix before merge. Same functions, the new key's value.
- `sessions_dir: ["a"]` crashes after scoring: `AttributeError: 'list' object has no attribute 'replace'` (probe). That goes against the card's "never a crash".
- A `sessions_dir` that points to a missing folder prints nothing.
- Fix: `types(doc["launch"], {"sessions_dir": str}, ...)` in `load_arms`, using the existing helper, so the bad value is refused before any run. Print `cleanup: no session folder <path>` when the base is not a directory.
F. Fix before merge. forge/tests/test_seeded.py: M4 (`os.rmdir(here)` -> `shutil.rmtree(here)` in `drop_empty`) survived 93/93. Nothing guards the card's "a file that appears meanwhile keeps the folder".
- Fix with no new world, beside `test_unknown_session_folder_is_printed`: stub `seeded.holds_file` to return False (the file arrives after the check), call `seeded.sessions` on a matching folder that holds a file, and assert that the file stays and `cleanup failed:` is printed.

## Seam and class notes
- The card bullet was edited in place and nothing was reordered. `LAUNCH` became `LAUNCH_REQ` plus an optional key. The only reader is `load_arms`; the test file's `LAUNCH` table is its own name (grep).
- Card part4b-4 (band.py, not built) also says it honours `CLAUDE_CONFIG_DIR`. When it lands it should read the same row form as D, not add a second home resolver.
- The test's hand-written mangling replaces only `\ / : . _`. A temp path holding `~` (an 8.3 name) or a space would give a false red (the safe direction), not a false green.

## Spot-checks
- Real launch row: `python -B -c "...seeded.load_arms('.')..."` printed `real launch sessions_dir: {config_dir}/projects`.
- `every`: `['caught','caught','unmeasured']` -> caught, `['caught','unmeasured','unmeasured']` -> unmeasured, `['unmeasured','caught','caught']` -> caught.
- Judge failure path: `marks_of` returns `unmeasured` for every id when the judge row is not measured, and `run_once` checks only the arm row's status.
- `holds_file(<path that does not exist>)` -> True, so `onerror` counts the folder as not empty.

## Trail
- Read: dispatch d-2126d, review bc762f3, `git diff bc762f3..711c21b` (5 files) and the commit text. In seeded.py I read `ask_judge`..`run`, `fields` and `types`; in test_seeded.py, `world`, `harness_home`, `fake_build` and `stubbed`..the end.
- Control, clean tree: `python -B -m pytest forge/tests/test_seeded.py -q` -> `93 passed in 41.12s`.
- M3, `if name.startswith(prefix) and os.path.isdir(path) and not holds_file(path):` -> `if os.path.isdir(path) and not holds_file(path):`: `FAILED forge/tests/test_seeded.py::test_two_repetitions_then_cleanup` / `1 failed, 88 passed in 52.21s` / outcome: killed / sha256 before=after: True
- M4, `os.rmdir(here)` -> `shutil.rmtree(here)`: `93 passed in 45.16s` / outcome: survived / sha256 before=after: True
- M5, the task loop and `cleanup` wrapped in try/finally: `outcome: invalid (old text found 0 times)` (the multi-line argument did not match). Finding 3 was then judged by the measurement below.
- `pytest -k test_deletion_failure_is_printed --basetemp=<scratch>`: `1 passed`, then `find -name tree` gave count=6 under `seeded0/copies/forge-roles/critic/<stamp>/`. The scratch basetemp was removed.
- Collision probe, re-run in a temp CLAUDE_CONFIG_DIR (scratchpad p2126d/home; `projects_dir` asserted to sit under it; removed afterwards; the real home was not touched). It ran `seeded.sessions('C:/QAFactory/forge2-copies/seeded', {"sessions_dir": "{config_dir}/projects"})`:
  - DELETED: `...-seeded-forge-roles-critic-S-T1-new-1-tree` and `...-seeded-forge-roles-backup`.
  - kept: `...-seeded-forge-roles-critic-S-T1-judge-2` (a deep file), `C--QAFactory-forge2-copies-seeded`, `...-seeded-forge-roles`, `...-seeded-forge-rolesX`, `...-seeded-old`, `...-seededX` and `C--QAFactory-forge2-repo`.
  - With `sessions('C:/QAFactory', ...)` only `C--QAFactory-forge-roles-x` was DELETED, and `C--QAFactory-forge2-repo` was kept.
  - Also printed: `list sessions_dir: crash AttributeError: 'list' object has no attribute 'replace'`. A missing `sessions_dir` folder printed nothing.
