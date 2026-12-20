# Re-review t-10593LOQ of t-10579LOQ (L-518LOQ, dispatch checks), fix round 8c966ea3..bdcc4c8c on w/t-10579LOQ

verdict: fit_with_fixes -- 0 blocking findings; F1, F2, F3, F4b-d, S1, S2 fixed; F4a half done; F5 not verifiable; 5 new non-blocking fixes (N1-N5)

## Verdict lines
- F1: fixed -- dispatch.py:409 reads `getattr(a, "input", None) or []`; row forge/tests/test_dispatch_line.py::test_new_refusal_and_missing_values_name_both is green, and a mutant putting `a.input` back is killed by it
- F2: fixed -- dispatch.py:421-427: rows that are not a list of texts print `battery: catalogue unreadable: <kind>: rows not a list of texts`; rows test_dispatch_checks.py FIXTURES (int, str, null, dict, a row that is not a text); the mutant is killed by 3 rows
- F3: fixed -- one lister, ratchets.tracked (ratchets.py:133-143), used by words.py:280 and refs.py:106; words.tracked_files is gone; but the runner it picked loses the GIT_* drop and the timeout words had (N1)
- F4: (a) half done -- the UNKNOWNS rows were folded in, but FIXTURES is a new second table (N3); (b) fixed -- the six kinds are a subset, rows are typed, the refusal runs against a fixture; (c) fixed -- CHANGES row `("forge/tools/other.py",)`; (d) fixed -- FIXTURES
- F5: not verifiable -- no fix-round hand-back is attached to this dispatch; the commit message carries no `similar:`/`friction:` line, and the journal holds only dispatch and prepare events for t-10579LOQ
- S1: fixed -- unknowns_lines (dispatch.py:734-736) prints `unknowns: latency: no `| <how to measure>`` and nothing is refused; row in CHANGES; the mutant is killed
- S2: fixed as asked -- `ci.py --only <id>` now names the job (ci_named, the reading ci_lines uses); row in test_ci_only_lines. A neighbour is open: `--local` (N2)
- deviation 1 (`cases` left a string, checked non-empty only): fit -- the spec's shape is `"cases": "<where it was missed>"` (spec item 2, the registry line), its row asks for "non-empty `rows` and `cases`", and no code reads `cases` (grep of dispatch.py: 0 hits for `cases`; positive control `"rows"`: 3 hits)
- deviation 2 (null rows count as unreadable, an empty list still prints "no rows"): fit -- the spec names only an empty `rows` as "no rows"; null, a missing key and a kind that is not an object (`{"k": 3}`) are a broken shape, and they print a line and refuse nothing (probed below)
- deviation 3 (the merged refusal rows check the problem text, not the exit code): fit -- the refusal rows also assert `measuring step` count 0, and the pass rows assert count 1. DUTY_UNKNOWNS (dispatch.py:58) prints only in an issued brief, so a refusal turned into an exit-0 pass still turns a row red
- shared ratchets.tracked, refs.py and carry.py: unchanged when git answers, and when there is no .git or git exits non-zero; changed in one case: with git absent, the old refs.tracked raised FileNotFoundError and the new one walks silently (N5). Measured below
- tests (Q5): fit_with_fixes -- 3 of 3 asked probes killed (plus 1 invalid run); N3
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N1 (journal.git_rc, which its own docstring calls "The one runner", journal.py:209-220, versus ratchets.git:125-126); N4 (the same line at dispatch.py:409 and :415). The unknowns entry form is read twice (dispatch.py:393-394 refusal, :735-736 fact line): they agree on `none -- <why>`, and the fact line is stricter on `|` (text needed on both sides). That is a fact line and refuses nothing: no fix
- CODE QUALITY: fit_with_fixes -- N3's misleading name (CHANGES/test_changes now hold the designer --unknowns rows); N4 copy-paste; no new function over 60 lines or 3 nesting levels (battery_lines 11, ci_only_lines 16, unknowns_lines 7, ratchets.tracked 5: crap_ratchet --list complexity)
- one road: fit -- no language, project or runner branch added; CI_ONLY is unchanged
- factory node: n/a -- a forge mechanism
- VARIETY: fit_with_fixes -- with git unknown, words still prints its line; refs gained a silent walk on git absent (N5); an inherited GIT_DIR now answers for another tree in words (N1)
- architecture: n/a -- forge tools; no AR-n of the frame touched
- ratchets: no row raised; size_ratchet exit 0; crap_ratchet with python3.12 also did not judge (`not judged: coverage not importable`, exit 3): this is CI's to judge
- class completeness: walked "how a DoD names a CI job" (`--only X`, `--only=X`, ci.py with no --only, `--local`, FORGE_CI_LOCAL) -> N2. Bare ci.py: every=True is ignored and the line still prints. That is a fact line, and a full ci.py in a DoD goes against CLAUDE.md's narrow-local rule, so no fix. Walked "git lister unknowns" (no .git, exit non-zero, git absent, hang, inherited GIT_*) -> N1, N5. Walked "catalogue shape" (rows int/str/null/dict/non-text row, kind not an object, rows key absent, repeated kind) -> all said
- probe: 4 runs: 3 killed, 1 invalid (the role cap is 3 including invalid; the dispatch asked one per F1, F2 and S1, and the F1 rerun is by its word)

## Findings
N1 (fix before merge, not merge-blocking alone) forge/tools/ratchets.py:139 `r = git(root, "ls-files", ...)`. ratchets.git (ratchets.py:125-126) keeps every GIT_* variable and has no timeout. The lister words.py dropped (journal.git_text) ran through journal.git_rc, which strips GIT_* ("an inherited GIT_DIR (a git hook's) would answer for another tree", t-2134) and stops at 30 s. Input: `GIT_DIR=<clone>/.git` with a one-file repo as root. ratchets.tracked -> 4719 paths from the other tree; journal.git_text -> 1 (`own.txt`). Words would then judge the wrong file set, and test_words' tmp-repo rows would go red under a git hook. This is latent today: core.hooksPath is unset and .git/hooks holds only samples. Fix: ratchets.tracked runs through journal.git_text (a lazy import, as words did); refs.py then gains the same drop.

N2 (fix this round, not merge-blocking alone) forge/tools/dispatch.py:726-729 ci_only_lines. `ids` counts `--only` in a span that also carries `--local`. Input: DoD `` `python -B forge/tools/ci.py --local --only go-crap` `` -> ci_only_lines returns `[]`. ci.py with that command prints `not run here: go-crap (local: false; Actions runs it)` (run below). The job the line exists for is silently counted as named (ci.py:7, a local-false row is not run under --local). Fix: ids from a span holding `--local` do not name a local-false row; add a test_ci_only_lines row.

N3 (tests, fix before merge, non-blocking) forge/tests/test_dispatch_checks.py still holds two parameterised tables, CHANGES (:63) and FIXTURES (:99), against the rule of one table per new file. CHANGES and test_changes now also hold the five designer --unknowns rows, so the name no longer says what they hold. Fix: move FIXTURES to its own file, or make it rows of the one table. Rename CHANGES/test_changes to what they hold (e.g. FACTS / test_fact_lines).

N4 (fix before merge, non-blocking) forge/tools/dispatch.py:409 and :415 are the same line `kinds = list(dict.fromkeys(getattr(a, "input", None) or []))`. Fix: one `input_kinds(a)` that both call. The first F1 mutant came back `invalid` because this text occurs twice.

N5 (fix this round or a node with its owner; non-blocking) forge/tools/refs.py:106-113. With git absent (PATH=/nonexistent), the old refs.tracked raised FileNotFoundError. The new one walks silently: 4725 paths, untracked files included, against 4719 tracked. carry.py:224 inherits this. The first verdict's work-list item (refs' silent fallback) is now wider by one case. Fix: refs.tracked says when it walks (one stderr line, as words does), or the Lead opens the node for refs.py's owner. refs.py is in this round's owns.

## Seam and class notes
- ratchets.tracked is a new shared function with two callers. Fixing N1 inside it changes refs.py and carry.py only under an inherited GIT_*.
- The mechanisms.json landing conflict noted in the first verdict still stands (this diff does not touch the file).

## Spot-checks
- refs/words with git answering: old (8c966ea3 tools) and new outputs are equal list for list. refs.tracked: 4719 paths, equal True. words.rule_files: 285 paths, equal True.
- No .git (scratch dir): old and new refs both give 1 (`own.txt`). Words both print `words: git ls-files unavailable, walked the tree`.
- Git absent: old refs `RAISES FileNotFoundError`, new `4725`. Words on old and new both print the walk line, 285/1.
- Catalogue shapes, from direct calls: `{"k": 3}` and `{"k": {"cases": "c"}}` -> `battery: catalogue unreadable: k: rows not a list of texts`, nothing refused. `--input k k` prints once. A namespace with no `input` -> `[]`.

## Trail
- Read: the brief; the first verdict; `git diff 8c966ea3..bdcc4c8c` (5 files) and its commit message; the spec's item 2 lines (grep); dispatch.py unknowns_problems, ci_named, ci_lines, ci_only_lines head; ratchets.git; journal.git_rc/git_text; refs.tracked; carry.py:224; ci.py's head and its local handling; _io.genv; the journal's t-10579LOQ events (owns include ratchets.py and refs.py).
- DoD in /home/user/wt/t-10579LOQ (status empty before and after): pytest of the four files -> `264 passed in 6.45s`; `python3.12 -B forge/tools/crap_ratchet.py --local --list` -> `not judged: coverage not importable`, exit 3, base e0075255d8b9; size_ratchet -> `mechanism rows: 80 of 130 items answered`, exit 0.
- GIT_DIR experiment (scratchpad/t-10593-1/exp.py, repo r): shown in N1.
- `python -B forge/tools/ci.py --local --only go-crap` -> `not run here: go-crap (local: false; Actions runs it)`. scratchpad/t-10593-1/cio.py: both DoDs (`--only`, `--local --only`) -> `[]`.
- Probes: mutate_once.py, run with --root set to the scratch clone /tmp/claude-0/s/381213511738/scratchpad/t-10593-1/clone at bdcc4c8c. Status was empty before. The control was test_dispatch_checks.py + test_dispatch_line.py -> `59 passed`.
  1. F1 `...getattr(a, "input", None) or []))` -> `a.input`: `outcome: invalid` (`--old must occur exactly once`, N4).
  2. F2 `if isinstance(rows, list) and all(` -> `if rows is not None and all(`, test_battery_fixture_catalogue: `3 failed, 4 passed`, killed.
  3. S1: the `not re.search(r"\S\s*\|\s*\S", u) and` clause dropped, test_changes: `1 failed, 13 passed` (a property line passes and prints), killed.
  4. F1 again, with the comment making it unique, test_dispatch_line.py::test_new_refusal_and_missing_values_name_both: `1 failed`, killed (an AttributeError in the test, not a collection error).
  The clone's status and the worktree's status were empty after.
