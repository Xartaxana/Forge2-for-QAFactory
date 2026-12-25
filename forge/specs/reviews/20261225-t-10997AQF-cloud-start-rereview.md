# Re-review t-10997AQF: cloud_start.sh (23f4dc4b) and forge/CLOUD.md (37ae6531)

Verdict: fit_with_fixes -- 0 blocking findings, 2 to fix before the merge (N1 a mechanism row, N2 one word on the page). The four blockers of the first review are gone.

## Verdict lines

F1: fit -- cloud_start.sh:116 prints the wanted words; seen in a real run; test row present
F5: fit -- both checks are `if ...: sys.exit(1)`; a 3.13 venv under PYTHONOPTIMIZE=1 is refused (run by hand; the test row covers the pin check only)
F6: fit -- cloud_start.sh:58 carries the wanted door; seen on a single-branch clone (no test row, as the builder says)
F7: fit -- cloud_start.sh:97 and the S8 assertion carry the wanted text
F8: fit -- one helper `bounded` serves the clone, venv and pip steps; the pip step, which has no test row, prints `pip install failed: no answer within 600 s` with a shim
F9: fit -- the offline row is there: exit 1, pip's ERROR line, NOT ready
F14: fit -- both patterns are in MECH, 95 of 143 items answered, exit 0, no `ignored:` line; the new test row kills the probe
F15: fit -- the comment stands at CLOUD_HOSTS word for word; nothing else in session_start.py changed
rows: fit_with_fixes -- protected-roots.json: every field true to foreign_write.py; limits.json: `protects` and `detector` are not true (N1), the other fields are
page: fit_with_fixes -- R1-R9 and the F13 sentence stand word for word, line 20 of the draft is gone, no sentence contradicts another or COORDINATOR.md; line 6 misses one exit-1 line of the script (N2, a gap in R1 itself)
logic beyond the prescription: none -- the clone step's own 124 branch moved into the helper, as F8 asked
tests: fit -- killing power shown by the probe on F14; F8, F9 and F5 rows assert the step's line and the exit code; volume 54 test lines against 132 code lines (the builder's count)
one road: fit -- forge tool and forge data only; no language, project or product case
factory node: n/a -- no file under factory/
otherwise: fit -- interpreter of a wrong version -> refused with its door; pip stopped by the cap -> reason named; origin/main unresolved -> door named; a new shell tool with no row -> red
VARIETY: fit -- an unknown still stops no later step
DUPLICATION AND CONSISTENCY: fit_with_fixes -- the timeout reason now stands once; the limits' values stand twice, in limits.json and `_io.py::DEFAULTS`, held equal by a test, which the new row does not say (N1)
CODE QUALITY: none found -- the changed functions read whole, none over 60 lines or 3 nesting levels
class completeness: axes walked: each `timeout` call (3 of 3 through the helper), both former asserts, every exit-1 line of the script against page line 6, every field of the two rows against the reading code

## Findings

**N1 (fix before merge, does not block) -- forge/mechanisms.json:144, row forge/hooks/limits.json.** The row says the limits "are changed by a data edit, not a code edit", and that the detector is "none for a wrong valid number". forge/tests/test_hooks.py:1508 asserts `hio.io.limits() == (hio.io.DEFAULTS, "")` on the shipped file. Tried in a scratch clone: `rows_max` 5 -> 6 in limits.json alone gives `1 failed` in test_limits_defaults_and_note (1 passed before the edit). So a data edit alone turns CI red, and a wrong number in that file alone is detected.
Replacement `protects`: "the hooks' numeric limits (session start budget, git and process-list timeouts, list row caps, stdin size cap, hung-call thresholds) stand in one data file the hooks read at run time (card B17); a changed value lands together with `_io.py::DEFAULTS`, which forge/tests/test_hooks.py::test_limits_defaults_and_note holds equal to it."
Replacement `detector`: "the line `limits.json missing: defaults` of the session start print for an absent or unreadable file, a missing key or a bad value (read: forge/hooks/session_start.py::apply_limits); a valid number that differs from `_io.py::DEFAULTS` reds forge/tests/test_hooks.py::test_limits_defaults_and_note; none for a wrong number written in both places."

**N2 (fix before merge, does not block) -- forge/CLOUD.md:6.** The sentence lists the words of an exit-1 line: `failed`, `unknown`, `not made`, `no python3.12`. The script has one more, cloud_start.sh:106: `environment: installed, but <venv> still fails the check; remove that folder and run again`. Seen in a real run on a 3.13 venv; none of the four words is in it. The line names its own repair, so the harm is small.
Replacement: "Exit 1: the line that says `failed`, `unknown`, `not made`, `still fails` or `no python3.12` names the step; repair it and run again, a repeat is safe."

replacement texts: the three texts above re-read against the same question (true to the code cited, complete, no contradiction with the page or COORDINATOR.md): they hold; not re-read: none.

## Seam and class notes

- forge/CLOUD.md is still not on the builder's branch, and the pointer line names it: both must land in one pull request.
- Page against the script: the prefix line (page lines 8-9) and the fetch (lines 7, 10) match what the script prints; page line 8 on `crap` is confirmed, `ci.py --local` with the 3.12 environment prints `not judged here: crap`.
- Page against COORDINATOR.md: read against Parallel writers (rules 1-6), Small merges, the `--for architect` rule and the session-end push. Line 19 follows Small merges.
- Ratchet raises: none. Exclusions that stay: none.

## Spot-checks and probe

- Control: `test_start_cloud.py` -> `4 passed in 8.69s`; `test_budgets.py -k mechanism` -> `29 passed, 109 deselected`; size_ratchet.py rc 0; `ci.py --local --head HEAD` rc 0, no FAIL line. Worktree clean before and after.
- Word-for-word check by a script: R1 (both parts), R2-R9 and F13 found in the page. "are cut from" is absent; positive control "travels in" is found by the same script.
- Commits cited by the two rows (f5c7ac14, 97321ff3): both add the file named, and their messages say what the rows say.
- Probe 1, scratch clone: size_ratchet.py without `"forge/tools/*.sh"`, test_mechanism_lines -> `outcome: killed` by an assertion on the x.sh row; unmutated run in the same clone `29 passed`; status clean after.
- probe: none for cloud_start.sh -- the runner takes only .py; real runs instead.

## Trail

Read: both diffs, the first review, cloud_start.sh, CLOUD.md, the header; `_io.py` limits and read_input; session_start.py apply_limits; foreign_write.py header, judge, load_roots, body; test_hooks.py 1488-1512; COORDINATOR.md by grep and line 84.
Ran under scratchpad/t-10997AQF-c2, on a depth-3 single-branch clone: the script twice (first: 4 commits before, 3320 after, environment installed; second: nothing fetched, environment ready; exit 1 both times only because origin/main does not resolve on that clone), with a 3.13 venv under PYTHONOPTIMIZE=1, and with a timeout shim on the pip step.
Not checked: the builder's `similar:` and `friction:` lines (not attached); the CI run of a pull request (none named in the dispatch).
