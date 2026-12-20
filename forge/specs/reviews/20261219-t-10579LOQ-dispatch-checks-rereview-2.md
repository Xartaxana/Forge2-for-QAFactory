# Re-review t-10596LOQ of t-10579LOQ (L-518LOQ, dispatch checks): fix round 2, bdcc4c8c..18e1830b on w/t-10579LOQ

verdict: fit_with_fixes -- 0 blocking findings. N1-N5 are fixed, and so is spec item 4. One new non-blocking fix (R1, a copied id tuple in the test file)

## Verdict lines
- N1: fixed. ratchets.py:138-140: ratchets.tracked now calls `journal.git_text(root, ["ls-files", "-z", "--", *tops])`. git_rc (journal.py:209-220) drops every GIT_* variable, runs with timeout=30, and turns an OSError/SubprocessError (TimeoutExpired included) or a non-zero exit into (None, why), which becomes None. The row is test_words.py::test_tracked_ignores_an_inherited_git_dir. It is green, and mutant M1 kills it. Measured: with GIT_DIR set to the main checkout and a one-file repo as root, old ratchets.tracked gives 4730 paths and old refs.tracked gives 0. New gives 1 (`own.txt`) for both.
- N2: fixed. dispatch.py:730 now passes ci_named only the spans that hold no `--local`. The row is in test_dispatch_checks.py::test_ci_only_lines (dir `d`): `ci.py --local --only go-crap` still prints the go-crap line. M2 kills it.
- N3: fixed. There is one parameterised table, FACTS (test_dispatch_checks.py:53), with test_fact_lines. The seven old FIXTURES rows are now rows built by `cat()`, so none was dropped. The old FIXTURES assert `("battery: k: a" in out) == (code == 0 and rows == ["a"])` was false for every old row, and `(KA, 0)` is the same check. The designer rows now also assert the exit code (2 for a refusal). That makes them stronger, not weaker.
- N4: fixed. `input_kinds(a)` (dispatch.py:407-408) is called by battery_problems and battery_lines. `list(dict.fromkeys(` now occurs once.
- N5: fixed. refs.py:109 prints `refs: git ls-files unavailable, walked the tree` to stderr before the walk. The row is test_words.py::test_refs_tracked_says_it_walked_when_git_is_absent: exact stderr, and the walk list includes an untracked file. M3 kills it.
- item 4: fixed. CI_ONLY (dispatch.py:581) holds go-crap, go-cognitive, go-errcheck and go-dead, matching the spec's Item 4 line. All four ids are rows of the real forge/ci-jobs.json (lines 15, 16, 18, 20, all `local: false`). test_ci_only_lines asserts one line for each of the four ids, none when they are named through go_checks.py or through `ci.py --only`, and the N2 case.
- builder's similar:/friction: checked. factory_build.py:91-92 `ls-files -s -z -- out` lists stage entries of one build output, and mutate_once.py:126 is an `--error-unmatch` presence test. Neither lists the tracked files of a root, so "differs" holds. friction n/a: no role-facing tool text changed.
- edges of the brief:
  - refs.tracked and carry.py are unchanged when git answers. Old and new tools on the worktree give 4719 paths, the same hash, and empty stderr.
  - The new stderr line reaches no parsed stdout. Callers of refs.tracked are in-process: carry.Ctx (carry.py:224), words.line_ref_problems via refs.pinned_sources, worklist text_check via refs.line_ref_tokens (which does not call tracked), and refs' own commands.
  - The one subprocess caller that merges stderr, dispatch.carry_line (dispatch.py:293-295), runs `carry.py rows`. rows_cmd (carry.py:699) never builds Ctx; Ctx's only site is carry.py:648, the check path.
  - Hook steps (_io.one_step) merge stderr but read only `WARN` lines. No hook runs refs, words or carry.
  - The late import makes no cycle. Fresh-process imports of ratchets, refs, carry, words, dispatch, `journal,ratchets` and `ratchets,journal` all print `ok`. journal imports only the stdlib at top level.
- tests (Q5): fit_with_fixes, for R1 only.
  - 3 of 3 probes killed: the brief's N1 and N2, plus one on N5.
  - Each kill is an AssertionError, not a collection error.
  - There is no duplicate row, and the new rows sit in existing files.
  - Expected values come from the spec item 4 line, finding N1 (the root's own files) and finding N5 (the line text).
- DUPLICATION AND CONSISTENCY: fit_with_fixes (R1). The lister is now one runner, journal.git_rc, its own docstring's "the one runner". The other `ls-files` sites (grep over forge/tools and forge/hooks: 6 hits) differ, as listed above. words prints its walk line on stdout as a `check` finding (words.py:282), and refs prints to stderr. This is a deliberate split: refs' callers parse stdout.
- CODE QUALITY: fit_with_fixes (R1). input_kinds is 1 line and ratchets.tracked is 5 lines. No function is over 60 lines or 3 nesting levels, and no dead branch was added. `ratchets.git` and `text_of` still have 8 in-file and 11 cross-file uses.
- one road: fit. No language, project or runner branch was added. CI_ONLY is a data tuple read by id against forge/ci-jobs.json, and an absent id prints its own line (test_ci_only_absent_id_and_owns_outside_factory).
- factory node: n/a. This is a forge mechanism.
- VARIETY: fit. When git cannot say (no .git, git absent, a non-zero exit, a timeout), words and refs now both walk and say so, and nothing is blocked or defaulted silently. An inherited GIT_* no longer answers for another tree.
- architecture: n/a. These are forge tools, and no AR-n of the frame is touched.
- ratchets: CI's to judge. The dispatch names no CI run of the branch, so none was read. No ratchet row is in the diff (stat: 5 files, tools and tests only).
- class completeness: I walked these axes:
  - "How a DoD names a CI job under a local run": `--local`, which is N2 and now fixed. The FORGE_CI_LOCAL=1 prefix still counts a span as naming its job while ci.py would skip it (ci.py:7), but that form already draws the L-101 env-prefix warning, which names `ci.py --local` as the door (ENV_DOORS, dispatch.py:526). The `--local` form is the one N2 now covers, so no fix is needed. A span with `--local` plus a second command now under-counts, which prints an extra fact line and refuses nothing: the safe side.
  - "Git lister unknowns": no .git, git absent, non-zero exit, timeout, and inherited GIT_*, all covered. A hook that keeps GIT_INDEX_FILE (secret_scan KEEP, the only one) reaches no tracked() caller.
  - "Carriers of the CI-only id list": grep `go-crap` over md/py/json outside specs and archive finds mechanisms.json, ci-jobs.json, go_checks.py, dispatch.py and 3 tests. No role text lists the CI-only set, so no sibling is left.
- probe: 3 runs, 3 killed (M1-M3), shown in the trail.

## Findings
R1 (fix before merge, not merge-blocking alone): forge/tests/test_dispatch_checks.py:15-16. `IDS = ("go-crap", "go-cognitive", "go-errcheck", "go-dead")` is defined, and the next line, JOBS, repeats the same four-id literal instead of `for i in IDS`. Failure scenario: a fifth CI-only id is added to IDS, the JOBS literal is left alone, and test_ci_only_lines goes red on an `absent from forge/ci-jobs.json` line. The drift is loud, but it is still a copy. Fix: `... for i in IDS]`.

## Seam and class notes
- refs.tracked now prints its stderr line in the no-.git case too, not only when git is absent. The old code was silent in both cases. This matches words' behaviour, and every caller reads stdout only.
- In ratchets.tracked the "late" `import journal` is not load-bearing. ratchets imports words at top level, and words imports journal at top level (words.py:26), so journal is always loaded already. It does no harm, and the comment's reason is the runner, not the cycle.
- When git is absent, `refs.py check` and `carry.py check` stop earlier on other git calls (`cannot judge: [Errno 2] ... 'git'`, exit 1 and 2), so the walk line is only reached through in-process callers.

## Spot-checks
- git answering: old (bdcc4c8c tools) and new give `4719 ''` (count, stderr) for both.
- Inherited GIT_DIR (the main checkout's .git) with a scratch one-file repo as root:
  - old: `{"n": 0, ..., "rt": 4730, ...}`
  - new: `{"n": 1, ..., "rt": 1, "rt_files": ["own.txt"], "stderr": ""}`
- git absent (PATH=/nonexistent):
  - old: `"n": 1 ... "stderr": ""`
  - new: `"n": 1 ... "stderr": "refs: git ls-files unavailable, walked the tree\n"`
- no .git: both give n=1, and only the new one prints the stderr line.

## Trail
- Read:
  - the brief
  - the previous verdict (N1-N5)
  - spec Item 4 (grep, lines 66-67)
  - `git diff bdcc4c8c..18e1830b` (5 files) and its commit message
  - journal.git_rc/git_text
  - ratchets.git/text_of/tracked
  - dispatch ci_named, job_key, ci_only_lines, carry_line, ENV_DOORS
  - ci.py's local handling (grep)
  - carry.py: the Rules/Ctx/rows_cmd sites
  - words.line_ref_problems, worklist text_check (refs use)
  - _io.one_step/run_steps
  - secret_scan KEEP
  - factory_build.tracked
  - mechanisms.json go-* rows (grep)
- Worktree /home/user/wt/t-10579LOQ at 18e1830b: `git status --porcelain` was empty before and after.
- DoD: `python -B -m pytest forge/tests/test_dispatch_checks.py forge/tests/test_dispatch_line.py forge/tests/test_words.py forge/tests/test_refs.py forge/tests/test_carry.py -q` -> `481 passed in 13.51s`.
- Experiments (scratchpad/t-10596-1/exp.py; old tools from `git archive bdcc4c8c forge/tools`; scratch repos small/ and nogit/): output shown in the spot-checks. Imports: 7 of 7 print `ok`.
- Probes: `python -B forge/tools/mutate_once.py --root /tmp/claude-0/s/381213511738/scratchpad/t-10596-1/clone`, on a clone at 18e1830b. Its status was empty before. The control run of the three narrow rows gave `3 passed in 1.64s`.
  - M1 (N1): ratchets.py `out, _ = journal.git_text(...)` -> `r = git(root, ...); out = None if r.returncode else text_of(r)`, test test_words.py::test_tracked_ignores_an_inherited_git_dir -> `1 failed` (test_words.py:534 AssertionError), `outcome: killed`.
  - M2 (N2): dispatch.py `ci_named([x for x in spans if "--local" not in x])` -> `ci_named(spans)`, test test_dispatch_checks.py::test_ci_only_lines -> `1 failed` (:132 AssertionError), `outcome: killed`.
  - M3 (N5): refs.py, the print line -> `pass`, test test_words.py::test_refs_tracked_says_it_walked_when_git_is_absent -> `1 failed` (:541 AssertionError), `outcome: killed`.
  - The clone's and the worktree's status were empty after.
