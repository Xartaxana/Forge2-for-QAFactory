# Review t-11000AQF: tools topic (door, log signature)

Head 931d0799 against origin/main 1d5c06ff. Scratch: `/tmp/claude-0/s/045743435767/scratchpad/t-11000AQF-c1`.

## Verdicts

door: fit_with_fixes -- judgement right in all four tools; the advice fails when origin/main is stale (F2)
sig: blocker -- the five flags are right; their test fails at random, 7 of 60 runs (F1). failure_class: capability
class-door: fit_with_fixes -- both named checks print false findings, and so do rule_cuts.py and ci.py check; the door belongs there in this round (F3)
class-sig: fit -- no unflagged reader whose verdict moves; `git reflog show` output changes, `cut_point` does not
volume: fit_with_fixes -- one file folds with no kill lost (F4); the other rows stay
imports: fit -- no cycle, no reader copies refs.py or price.py without forge/board; F3 makes the import lighter

Blocking findings: 1 (F1). Fix F2 to F4 in the same round.

## Findings

**F1, blocks. forge/tests/test_log_signature.py:39, the stub verifier never reads its stdin.** git pipes the signed payload to the verifier; when the stub exits first, git dies of SIGPIPE.
- Measured on the unchanged tree: 7 of 60 runs of the two signature files failed. The first run of the a13 DoD also failed (`1 failed, 7 passed`), then passed 5 of 5. Both files are hit: rows ci, rule_cuts, calibration, and the pre-push test.
- Error read: `git ... log --format=%B died with <Signals.SIGPIPE: 13>`.
- Consequence 1: the required `tests` job goes red at random.
- Consequence 2: a kill can be false. With the flag removed from ratchets.py, the rows ci, rule_cuts and calibration failed and the row `ratchets` PASSED. `ratchets.git` ignores the return code, so a dead git most likely reads as an empty log (inferred, not traced).
- Fix: the script text becomes `"#!/bin/sh\n[ \"$2\" = find-principals ] || cat > /dev/null\nprintf '%%s' '%s'\nexit 1\n" % PRINTED`. The find-principals call gets no payload, so it must not read stdin.
- Test row: the existing rows. Measured in a clone: 0 of 100 runs failed, and the same mutant is then killed by the row `ratchets` alone.

**F2, not blocking. forge/tools/worklist.py:1477, BASE_DOOR.** It says `git merge origin/main`, then "a finding that stays after the merge is real". The base is often newer than the local origin/main (a PR base sha read from a red CI run).
- Measured: main gained a rate row; a clone with the older origin/main ran `price.py check --base <new main>`: red with the door. The door's command answered `Already up to date.`, and the same false finding stayed, now called real. After `git fetch origin` and the merge: `rates: append-only holds`, exit 0.
- Fix, the whole text: `door: a branch behind its base prints these: merge the base in (git fetch origin, then git merge origin/main), then push; a finding that stays after the merge is real`.
- Test row: test_worklist.py::test_check_base_red, whose door condition also asks for `git fetch origin`. The present condition (`git merge origin/main` in the line) still holds.

**F3, not blocking, this round. The same false finding in the other base checks.** Measured: main dropped a suppress row and a universality allow row, lowered `boot_page`, added a budget row, a rule sentence and a CI job; the branch held one unrelated empty commit.

| check | false finding on the behind branch | after merging main |
|---|---|---|
| ratchets.py `raised()` (suppress, universality run; clone, crap, lint, vulture share `conclude`) | `baseline row added needs ratchet-raise`, `allow row added needs ratchet-raise` | gone |
| size_ratchet.py | `ceiling 6103 -> 6104 needs ratchet-raise`, `row removed needs ratchet-raise` | gone |
| rule_cuts.py | `cut "- A brand new worker rule..." needs rule-cut` | gone |
| ci.py check | `FAIL built row absent ... retire-job` | gone |

These need the door more than the four done: their present text sends the author to write a raise, a cut or a retirement nobody meant. The builder's list of two missed rule_cuts.py and ci.py check. landing.py judges from the merge-base and stayed green.

Fix, tried in a clone:
- Move `BASE_DOOR` to forge/tools/ci.py, which imports only the standard library and is already imported by ratchets.py. worklist.py takes it with `from ci import BASE_DOOR`, so `worklist.BASE_DOOR` still resolves and the text stands once. refs.py and price.py can then use `ratchets.ci.BASE_DOOR` and drop their import of worklist.
- ci.py `check`: print it when `bad`, before the return.
- ratchets.py `conclude`: print it after `judge_raises` when `code` is not 0.
- size_ratchet.py `run`: print it after `owed` when `any(codes[-2:])`.
- rule_cuts.py `run`: print it after `said` when `any(codes + [code])`.

Each prints one door per run, after its last base finding, and none on green or on a red of other findings. `judge_raises` stays as it is: rule_cuts and size_ratchet call it before a second base judgement, so a door inside it could print twice or too early.
Result: each of suppress, universality, size, rule_cuts and ci check printed exactly 1 door on the behind branch and 0 against its own HEAD; 1300 tests passed over nine test files.
Test rows: no new row, one assertion each in test_ratchets.py::test_ci_check, test_budgets.py::test_raises, test_budgets.py::test_universality_raises and test_rule_cuts.py::test_range: the door count is 1 when the code is 1, else 0.

**F4, not blocking. forge/tests/test_prepush_signature.py (16 lines) repeats the loop of test_log_signature.py.** It was a separate file only because another task held the first one; both are now on this branch.
- Fix: delete the file. In test_log_signature.py add `from test_hooks import pp` and the READERS row `"pre-push": lambda d, base: pp.message(d, "HEAD~1"),  # the signed commit`.
- Measured in the clone: 5 passed; with the flag taken out of pre-push exactly `[pre-push]` fails.

## Class and standing lines

- class completeness: axis 1 (one road for one action) walked for both classes: every `--base` / FORGE_BASE reader of forge/tools and measure/tools, and every git log, show, reflog and rev-list call. Leftovers are F3, a fix of this round.
- class-sig detail: with the setting on, `git reflog show --format=%H%x09%gs` prints the verifier's line before the entry. journal.py `cut_point` reads the last line only and answered the same with the setting on and off, so edge E4 of a3 leaves it. `git show <ref>:<path>` and `git rev-list --parents` print the same either way. No Go tool reads git log. arm.py and seeded.py are out of scope; the search showed only blob shows and rev-list there.
- tests: fit_with_fixes -- F1 and F4. The builders' red-before lines are failures of rows, not of collection.
- volume detail: 111 test lines added and 12 removed, against 21 added and 8 removed in the tools and the hook. F4 removes about 14. Kept, weakest first: test_score.py's green line (one line); test_carry.py's repeated-id row (the only guard there against a door on any red); test_worklist.py's `two` (it alone killed probe 1). The four reader rows each guard their own call.
- DUPLICATION AND CONSISTENCY: F4 only. The door text stands once (grep of `BASE_DOOR`: one definition, four uses).
- CODE QUALITY: none found: every function touched gains at most three lines, no new nesting; no CR byte in the diff.
- one road: fit -- no language, project or case name enters a mechanism.
- factory node: n/a -- no file under factory/ changes.
- otherwise: a base that is no commit, no file at the base, and findings that are no base findings all keep today's output; the untried case was a stale origin/main (F2).
- VARIETY: fit -- no judgement and no exit code changes. No AR-n is named in the commits; I found none whose producer or reader changes.
- ratchet raises: none in the diff.

## Spot-checks

- Imports: `import` of refs, worklist, carry, journal, words, price, calibration, arm and seeded from their folders all pass. worklist.py reaches refs.py only by a late import. band.py, which swallows an ImportError of price, still gets price. test_ratchets_root.py copies forge/tools without forge/board but runs the scripts of the real root: green. Import time of price is about 0.07 s with and without worklist.
- Search control: the pattern that found no further reader does find the eight flagged log calls.

## Probes

- probe 1 (reviewed tree): worklist.py `if found:` to `if len(found) == 1:`, test_check_base_red: `outcome: killed`, by `[two]`.
- probe 2 (reviewed tree): the flag out of ratchets.py: `outcome: killed`, NOT counted: wrong rows failed (F1).
- probe 3 (clone with the F1 fix): the same mutant: control 4 passed, `outcome: killed`, by `[ratchets]` only.
- Two earlier calls were refused on the form of `--test` before any mutant was made. The pre-push and ci.py flag checks above were hand edits in my own scratch clone, not runner probes. The reviewed tree is clean at 931d0799 after the probes.

## Trail

- DoD reruns: a1 `11 passed, 266 deselected`; a3 `4 passed`; a13 `1 failed, 7 passed`, then `8 passed` five times; a13r `17 passed, 555 deselected`; test_refs.py and test_score.py whole `353 passed`; test_ratchets_root, test_band and test_dispatch_line `126 passed`.
- `ci.py --local --head HEAD`: no FAIL; `tests` is not run locally and crap is not judged here.
- Not done: no CI run was read. `git ls-remote origin w/t-11000AQF` is empty, so there is no PR; tests, crap and vulture on Actions need a draft PR. The builders' `similar:` and `friction:` lines were not attached, so they were not checked.
- Replacement texts of F1 to F4 were read against the question each answers and run in scratch clones. The F2 text was run as its commands (fetch, then merge) in the stale clone; the F3 test assertions are proposed, not run.
- Read: tools-topic.diff, the four headers, forge/siblings.md, ci.yml, and the touched functions with their callers in the tools named above.
