# Review: build of node N13, tests of measuring tools (code gate, t-11259ZSB)

Reviewed: branch `w/t-11254ZSB`, head 8d52045e3260, cut point 430a08256, against `forge/specs/20261227-forge-standalone-n13-tests-spec.md`.

**build of N13: fit_with_fixes -- every test, row and assertion is kept and the exam's answers stay hidden; three text fixes, all in comments and one data text**
blocking: 0 (fixes 1 to 3 belong to this round, before the merge)
Still open, not the builder's: no pull request exists for the branch (`gh pr list --head` is empty), so no CI run was read. The Linux rows and step 2 of section 7 stay with the Lead.

## Findings

1. **`forge/mechanisms.json:12`, row `ci:tests`, field `origin`. Does not block; same round.** The replacement hit a second place and made a false history: "the first file under forge/tests and measure/tests landed and the row left not_built (commit 2f521bb)". At 2f521bb `measure/tests` holds 0 files. The spec's line meant the scope, which is `protects`.
   - `origin` begins again: `the first file under forge/tests landed and the row left not_built (commit 2f521bb)`. `protects` and `cost` stay as built.

2. **`forge/tests/test_home.py`, `expected from:` lines. Does not block; same round.** `forge/TESTING.md`, item 4, wants the true source. Two lines name a wrong one, one points at nothing, and five tests lost the source that stood in their old file. The spec also says "Each test names its file"; two tests do not.

   | Line | Now | Replacement |
   | --- | --- | --- |
   | 63 | `L-76 and the t-10318WAS plan review`. L-76 is the transcript archive; the base said L-457WAS | `# expected from: L-457WAS, the t-10318WAS re-review fixes 1-2 and the t-10332WAS plan review; the five rows read the real logs/retro/ file and logs/journal/` |
   | 72 | `C1-8, C1-9, TESTING rule 7`, copied from the test at 114 | `# expected from: the N1 card of 20261220-ci-groups-draft.md (T1); reads forge/ci-jobs.json` |
   | 81 | "the same spec": no spec is named above it any more | `"""expected from: spec 20261223-board-queue-digest item 2 (data joint: the workflow read as text)."""` |
   | 92 | no source | `# expected from: the N1 card of 20261220-ci-groups-draft.md (T6, T7); the two tests read forge/ci-jobs.json, the second .github/workflows/ci.yml too` |
   | 124 | no source | `# expected from: forge/specs/20261227-release-readme-spec.md, section 8, test 2; reads factory/, forge/product-docs.json and the 1.3.0 notes in forge/specs/` |
   | before 138 | no line | `# expected from: forge/specs/20261227-product-docs-tool-spec.md, section 5.5; reads forge/product-docs.json and the folders its kinds name` |
   | 145 | no source | `# expected from: L-462WAS (the cloud block inside CAP); reads the real checkout through the start text, and forge/budgets.json` |
   | 154 | no source | `# expected from: card C1-5; reads factory/data/secret-patterns.yaml` |
   | 176 | file not named | at the end of the line: `; reads factory/data/secret-patterns.yaml` |

3. **`forge/tests/test_home.py:26`. Does not block; same round.** The comment claims that the two autouse fixtures "keep git's variables off the module's repository". They do not: `leaky` has module scope and is built before them, and its git is cleaned by `test_hooks.run`. One of the two has nothing to do with git.
   - `# the fixtures of other files, by assignment: the two autouse ones run every test here in tmp_path, without GIT_*, FORGE_SESSION and CLAUDE_ENV_FILE`

## Verdict lines

- Q1 spec fit: fit_with_fixes -- moves, splits, section 4 and the 4.5 rows are as written; "each test names its file" is not (fix 2)
- Q2 silent points: fit_with_fixes -- the four deviations:
  - (1) autouse fixtures: right, only the comment is wrong (fix 3). The three moved `test_hooks` tests keep the protection they had; the others pass explicit folders and passed
  - (2) the dropped put-back in `test_scan_staged`: right, no row left writes the table
  - (3) removed imports: right, lint exits 0
  - (4) the docstring of `test_codex_arm.py`: right, the stand-in stays in `forge/tests/fixtures`
- Q3 seams: fit -- `mechanisms.json` has the same 161 ids in both; ten rows changed, texts only
- Q4 class completeness: fit -- see the class line below
- Q5 tests: fit_with_fixes -- three mutants killed, T1 killed by the builder; sources are fix 2. Volume: about 585 added test lines by `--numstat` against 6 code lines, nearly all moved; about 12 are new (T1, T4, T5), as ruled. No duplicate row: T4 is the only link row of the general file, T5 the two split halves
- Q6 DUPLICATION AND CONSISTENCY: fit -- none found: `clone_ratchet.py` exits 0; `from conftest import` stands nowhere, `import universality` in one file; `quiet_git`, `symlink_to` and `wrap` have one definition each. The invented registry text stands twice in `test_quality_ratchets.py`, as the spec orders
- Q7 CODE QUALITY: fit_with_fixes -- none found in code (new functions are short, no dead branch); a false comment is fix 3
- Q8 hygiene: fit -- no package file; `git diff --check` is empty
- Q9 raises: fit -- one: `ties.json forge/tools/lint_ratchet.py::measure`, new, D-165ZSB, named in the commit. 196 rows become 140. `suppress.json` loses five, gains none
- Q10 architecture: fit -- I2 and I4 hold (one helpers module, one `tests` row, one hidden list); no invariant of `factory/RULES.md` is touched
- VARIETY: fit -- no unknown value stops a stage; an unreadable `GIT_CONFIG_COUNT` is left alone, as before
- Q11 judgment in code: fit -- no new check; the three widened ones read shape
- Q12 one road: fit -- project names stand in data rows or project files; the literals in `EXTRA` and `TESTS` have their door in N2
- factory node: n/a -- nothing under `factory/` changes
- otherwise: fit -- cases tried: `quiet_git` with eight environments (below); a refused link (its rows skip, the rest run); an arm built from a commit without `measure/tests` (`tree_per_arm` green on all arms)
- leak: fit -- the first commit holds both the moved tests and `"measure/tests"` in `ALWAYS`; every old path is kept
- ties row: fit -- exactly one new

class completeness: axis 1 walked: helpers (seven users of `symlink_to`), the `tests` row and its reader `crap_ratchet.tests_command` (takes all arguments), `ALWAYS` (one user, `always()`). Sibling the draft does not list: live texts that name a moved test. I checked every `tests/*.py` name with its `::test` in the live files: none points at a missing file or test. The neighbours `ratchets.py:359` and `calibration.commit` tell a test by its `tests` folder, so they hold for `measure/tests`.

## Seam and class notes

- `project.py check` is red at the first two commits, as the builder says and the commit text announces. A bisect sees it; the head is green.

## Spot-checks

- **Bodies.** A script compared every top-level statement of `forge/tests` and `measure` at both commits by exact text. What differs was read side by side:
  - `judge`, `cut_file_check`, `moves_nothing`: the bodies are the old ones; only `READERS[reader]` became `read`, and the `git_link` step went to the caller that has those rows
  - `test_files_absent`, `test_code_root_lists`: each half stands once
  - `test_ci_every_built_row_in_one_entry`: the invented list stays, the real list is in `test_home.py`
  - `test_start_tools.py`: 8 rows are now 3 and 5
  - `test_ratchets_root.py`: 37 rows are now 23 and 15, the one more being T4
- **Ids,** both lists from one folder: 4257 and 4261, LOST 0, NEW 4, the four of the spec. The script follows section 7 line by line. `measure/tests` alone collects 1228. No test file name stands in both folders.
- **`test_ratchets_root.py` rows ran on Windows** in a scratch copy with a plain folder name and a junction for the link: 34 passed, 4 skipped (they need a file link). `USERS[3]`, `[4]`, `[5]` are size, suppress, vulture, and the link row passes. The first try gave 16 failures from the console's encoding only; `PYTHONIOENCODING=utf-8` cleared them.
- **`quiet_git`** against the old code: same result for an empty environment, a blank count, 0, a user's count of 1, `x`, `-1`, a count with its key missing, and the same two settings in reverse order. A second call changed nothing in any. Git itself then read `user.name zed`, `maintenance.auto false`, `gc.auto 0`.
- **Cloud cap test:** the start text of the worktree is 9589 bytes by the base's code and by the head's (cap 9500); of my clones, 9457 and 9258. `forge/hooks` and `budgets.json` do not differ. The worktree's text has longer lines on its hooks path, linked worktrees and merged branches. So the red comes from the checkout.
- **Data files,** compared as parsed JSON: `ci-jobs.json` one command, `project.json` one code row and eight files, `refs.json` three `file` values, all as in 4.5. `EXAMS.md` gains one name.

## Probes

All by `mutate_once.py` on a clean clone at the reviewed head; the narrow tests were green there first.

| Mutant | Test | Outcome |
| --- | --- | --- |
| `calibration.py`: `--no-show-signature` removed | `test_show_signature_moves_no_calibration` | killed, `assert seen[0] == seen[1]` |
| `ratchets.py::resolve`: answer turned round | `test_factory_suppression_recorded_word` (invented registry) | killed, `cannot resolve W-1` |
| `journal.py::secret_gate`: a found secret passes | `test_accept_scans_the_task_branch_for_secrets` (invented table) | killed, row `key` red, four rows green |

Not probed, by the limit of three: `test_suppress_python_drift_names_remedy`, and `gitted` in `test_token_tools.py`. In `gitted` the table is only setup (the scanner must find one); 38 tests chosen by `-k accept` pass.

replacement texts: fixes 1 to 3 re-read; not re-read: none. All were applied in a scratch clone: `refs.py check`, `ties.py --home`, `project.py check`, `lint_ratchet.py`, `rule_cuts.py`, `size_ratchet.py` exit 0; `test_home.py` collects 31.

## Trail

- Read: the spec, the plan review and `TESTING.md` whole; the diff of every changed file, with the two baselines compared by script; the base text of the split tests; `secret_gate`, `resolve`, `git_part`, `tests_command`, `write_rc`, `always`; the named sections of the ci-groups draft, the readme, product-docs and board-digest specs.
- Runs at the head in a clone, last lines:
  - `test_home.py test_universality.py -k "not refused_only"`: `76 passed, 15 deselected in 35.87s`
  - `test_seeded.py -k tree_per_arm`: `3 passed, 409 deselected`
  - `test_calibration_signature.py test_calibration.py test_codex_arm.py`: `88 passed`
  - `test_other_vendor.py test_log_signature.py test_quality_ratchets.py test_board_digest.py`: `66 passed`
  - `test_start_tools.py -k cut_file`: `3 passed`; `test_hooks.py -k "scan or table"`: `33 passed`; `test_journal_dispatch.py -k secrets`: `5 passed`
  - `test_budgets.py test_ratchets.py -k "files_absent or root_lists or every_built or real_feed"`: `3 passed, 1 skipped`
- Exit 0: `project.py check` (`project: green, 23 keys`), `ties.py --home`, `refs.py check`, `lint_ratchet`, `size_ratchet` (`tests: 36800 lines, product: 45184 lines`), `suppress_ratchet`, `clone_ratchet`, `rule_cuts`, `ci.py check --base 430a08256`. Lint reads 119 files.
- Not run: the full set, CI, `ci.py --local`, the 4 rows that need a file link, `test_tree_tools.py`.
- Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11259ZSB-1` (`cmp_ast.py`, `names.py`, `q.py`, `cap.py`, `fix.py`; clones `one`, holding the applied fixes, `two`, `base`). The builder's worktree is unchanged: status empty, head 8d52045e3260.

## Fix round, checked by the Architect (border rule of Acceptance)

Base: the reviewed head 8d52045e3260. Fix commit: 21d552acc on `w/t-11254ZSB`, by a fresh builder that carried only this verdict. `git diff 8d52045e3260..21d552acc`: 2 files, 11 insertions, 10 deletions, read whole. Border 0: every changed line is a comment, one docstring or one data text; no new function, branch, state or write path.

- fixed: fix 1, `forge/mechanisms.json`, row `ci:tests`, field `origin`: "and measure/tests" left the sentence; `protects` and `cost` as built.
- fixed: fix 2, `forge/tests/test_home.py`: the nine rows of the table, each replacement word for word (the lines of 63, 72, 81, 92, 124, 145, 154, 176 replaced or extended, one comment line added before the test of 138).
- fixed: fix 3, `forge/tests/test_home.py`, the comment on the fixtures taken by assignment.
- Q1 spec fit: the diff is the three fixes and nothing else.
- Q2 silent points: none; the builder handed back no `not fixed` row.
- Q3 seams: one text of one row of `mechanisms.json`; ids and row count unchanged.
- Q4 class: the builder searched the words "first file under forge" over `forge`: only that row.
- Q5 tests: no row added or removed; the file collects 31 tests, as the review's scratch clone did.
- Q6 duplication: none added.
- Q7 code quality: no code line changed.
- Q8 hygiene: two files, both in the owns of the fix round.
- Q9 raises: none.
- Q10 architecture: untouched.
- Q11 judgment in code: none.
- Q12 one road: untouched.

Not proven by this walk: that each named source is the true one beyond the review's own reading; the review re-read its replacement texts and applied them in a clone.

## CI canon and the comparison of results, read by the Architect on 28.12.2026

- Pull request 345 (branch `w/t-11254ZSB` at 21d552acc), run 52192572793: `all-green` and every job `success` (`list`, `suite`, `quick-a`, `quick-b`, `quick-c`, `tlc`, `go-cover`, `go-crap4go`, `go-race`, `go-staticcheck`, `go-windows`, `install-smoke`, `install-smoke-windows`).
- Section 7, step 2: the measuring runs 52192572930 (`m/n13-base`, at the cut point 430a08256) and 52192577005 (`m/n13-head`), the `tests` row with `-v`. The builder's `compare_ids.py` over both logs: `read 4257 4261`, `LOST or changed: 0`, `NEW or changed: 4`, each of the four `PASSED`: `test_home.py::test_real_list_every_built_row_in_one_entry`, the link row of `test_ratchets_root.py`, `test_universality.py::test_files_absent`, `measure/tests/test_calibration.py::test_code_roots_hold_the_ratchet_roots`.
- Control: the ids read equal pytest's own last line on each side (`4257 passed`, `4261 passed`); every result on both sides is `PASSED`. The rows that run on Linux only ran there.
