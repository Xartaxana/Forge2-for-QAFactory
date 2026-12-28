# Review of the phase 2 spec (L-705ZSB, task t-11360ZSB, plan gate)

Reviewed: `forge/specs/20261228-forge-standalone-phase2-spec.md` at cac7bc05. Replacement texts R1 to R13: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11360ZSB-1/replacements.md`.

## Verdict

spec: blocker -- seven blocking findings, each closed by a paste of a few lines; the frame, the order of the nodes and the ten rulings hold
failure_class: spec
N1: fit_with_fixes -- its moves are green in a clone; `visual/**` must join its list (finding 1)
N2: blocker -- pictures of this project would ship, a cost row in the twin is red, the manifest calls two host files changed for ever (1, 2, 3)
N3: blocker -- its two CI rows turn `test_home.py` red, which it does not own (4)
N4: blocker -- the same file, for the row of the core (4); three smaller fixes (8, 9, 10)
N5: blocker -- the moved test needs `arm.py`, `arms.yaml` and a fixture that does not ship (5)
N6: blocker -- a project with a workflow of its own cannot start; a shallow clone can pass as a first commit (6, 7)
forks F1, F2, F3: fit -- none is wrong by what was run: the core alone starts and is green (F1), nothing general needs the model after its move (F2); F3 departs from the goal document's record in the settings, as the spec says, so it stays the owner's

## Findings

1. **`visual/**` ships as core. Blocks (N1, N2).** `visual/README.md` and nine pictures of the factory are covered by no glob of `project_files`, so section 3 step 3 takes them. No check sees it: `ties.py::GENERAL` names the forge's folders, and `visual/` is in none. There are two meanings of "general": the complement of `project_files`, and `GENERAL` minus `project_files`. Any later top-level file repeats the case. Fix R1: the glob, and a refusal in the build.
2. **The cost row of `forge/project/forge-build.json` in the twin is red. Blocks (N2).** `test_home.py::test_each_half_holds_its_own_rows` refuses a twin row whose path matches `forge/project/*.json` (files every project holds). Ran: 1 failed, naming that path. N2 does not own the test. Fix R2: the file stands as `forge/forge-build.json`, beside `forge/factory-build.json`; tried: the test and `size_ratchet.py` green.
3. **The manifest calls `.gitignore` and `.gitattributes` changed in every project that adds a line. Blocks (N2, ruling 9, R5).** Section 7 tells the project to write below the marker; the digest is over the whole file and nothing in the manifest marks these two. Input: the shipped `.gitignore` plus `node_modules/`; output by section 4: "the project changed it". Fix R3.
4. **N3 and N4 do not own `forge/tests/test_home.py`. Blocks.** `test_ci_real_list_local_false_set` holds the exact set of `local: false` rows and the exact list of rows with a runner. With the two rows of N3 added it failed: `release-tree`, `release-tree-windows` extra. N4 adds a third. Fix R4.
5. **`test_codex_arm.py` cannot move as N5 says. Blocks.** The card counts uses of `arm` in the tool only. The test imports `arm`, runs `arm.py` as a program, calls `arm.main`, `arm.collect`, `arm.outcome`, reads `measure/seeded/arms.yaml`, and imports `codex_stand.py`, which `project_files` holds. After the move: `ModuleNotFoundError: No module named 'arm'` at collection; in a release `codex_stand` would be missing too, so `release-tree` is red. The card's "otherwise" (copy a function under ten lines) does not fit. Probed: the four launch rows in a file of `measure/tests/` pass (4 passed); the rest passes in the started release with `codex_stand.py` in the part (with `test_tree_tools.py`: 90 passed, 1 skipped). Fix R5.
6. **A project that has `.github/workflows/ci.yml` cannot start. Blocks (N6, VARIETY).** Ran with the new target: `refused, nothing written: 1 of 9 targets exist`, `door: restore each from git, or remove it yourself`: the person is told to delete her own CI. It is the most common name of a workflow. Section 7's table of other projects has no such row. Fix R6.
7. **"HEAD is a commit with no parent" lets a shallow clone pass. Blocks (N6, Q1).** Git hides the parent at the border: in a clone of depth 1 `git rev-parse HEAD^1` fails, and the natural code printed `not judged: the first commit has no base`, exit 0, on a second commit. Section 10 wants exit 3 there, names no way, and its test rows leave the shallow clone out. The raw commit keeps its `parent` line. Fix R7, tried on four inputs: first commit true; second, shallow and unknown false.
8. **The proof's step 5 never meets the `crap` repair (N3, N6). Not blocking.** `prove` leaves `tests` to step 4, and `ci.py::open_feeds` takes the feed only when both rows run. Alone, `crap` returns before coverage: with the unrepaired `crap_ratchet.py` it printed `ok   crap`. The one red cause Q3 found would come back unseen. Fix R8.
9. **Moved mechanism rows carry project records and names (N4, N5). Not blocking.** The card's list of ids covers files only. With the four rows in the general table: `ties.py` new `measure` on three of them, `words.py` red on W-355 (gateway), W-365 and W-784CWD (adapter). `ties.py` is also red on `calibration.py` and `test_calibration.py` (`factory/`, `measure/`). And the seven vulture keys of `chat_gateway.py` each ask for a `ratchet-raise:` line with a record: "reported as printed" and "exit 0" cannot both hold, and a builder has no record to name. Fix R9.
10. **Row 8 of the calibration goes dark for no reason (N4). Not blocking.** Only row 2 reads `CODE_ROOTS`; row 8 reads `dispatch.mechanism_paths`. As section 7 writes `code`, no new project has a `ratchet` row, so each would lose both. A data file that is absent or broken, as in the scratch repositories of the two tests, is also unanswered. Fix R10.
11. **N6 names two files that do not exist, and misses one record. Not blocking.** There is no `test_ci.py` and no `test_crap_ratchet.py`; `ci.fill` is tested in `test_code_key.py`, the crap ratchet in `test_ratchets.py`. The byte-equal workflow holds W-681LOQ in its head comment: `words.py check` red on `forge/start/ci.yml`. `forge/rule-origins.md` is not owned. The docstring of `ci.py` says a token with no value is exit 3 and must name the exception. Fix R11.
12. **Two second forms (N2, axis 1). Not blocking.** `cut` repeats `ties.py::BLOCKED` and `HEAD_LINE`: two tables of one boundary. `contents` would be the third reader of `git cat-file --batch`, after `secret_scan.py::blobs` and `rule_cuts.py::batch`; the first refuses a missing blob, the second gives empty bytes. `place_of(out)` judges "inside the repository" by the module's own `ROOT`, so a test in a scratch repository would judge the wrong one. Fix R12.
13. **Two states of a part and a release's last look are unsaid. Not blocking.** Section 4 says "absent: its part was left out", but the manifest lists no file of such a part. Section 7 says "some of its files gone" and not "all". Nothing compares the committed release with the build. Fix R13.

## Standing questions

Q1 fit to the brief: not yet -- findings 1, 3, 7; every edge the brief lists has a row in section 8.
Q2 silent points: findings 7, 10, 13.
Q3 seams: N1, N2, N3, N4, N5, N6 in this order find what they need, once the owns are right; findings 4, 5, 11.
Q4 class completeness: axis 1 walked over the factory's package, `install_smoke.py`, the lists of `start_project.py`, the readers of blobs and of the boundary marker; neighbours of finding 1 (tracked top-level names) and of finding 5 (imports of the other four moved tests) walked, none left.
Q5 tests: fit_with_fixes -- rows trace to sections; add the shallow clone (R7) and a general file outside the forge's folders (R1).
Volume, all estimates: N2 170 test lines for 230 code lines, N3 30 for 60, N6 60 for 75, sum 260 for 365; N1, N4 and N5 give no test number. N1 has 3 code lines, so its new rows must stay at 3 lines or go into an existing table.
Q6 duplication and consistency: finding 12; `sha`, `shown` and `strict_loads` copied into the adapter: `clone_ratchet.py` exit 0.
Q7 code quality: none found in the plan; no function planned over 60 lines.
Q9 ratchets: seven vulture keys renamed (finding 9), no other raise.
Q10 VARIETY: finding 6; Codex, an API key, GitHub and English absent: answered by section 7.
Q11 judgment into code: none found.
Q12 one road: fit_with_fixes -- finding 12; nothing under `factory/` changes, so `project differs:`, `free agent:` and the harness answer are not owed; `otherwise:` cases tried: an own workflow (finding 6), a new top-level file (finding 1), a part wholly gone (finding 13).

## Spot-checks

- Core alone (no file of either part, 141 files): started, the eight commands exit 0; `test_other_vendor.py`, `test_calibration.py`, `test_calibration_signature.py`, `test_refs.py`: 154 passed. No file of it names a part's file. Full release (149 files): the eight commands exit 0. Both hold my trial edits of N1, N4, N5, N6 and an empty manifest.
- Rows with `GITHUB_ACTIONS=true` on the first and the second commit of the full release: all exit 0 but `lint`, red on an unused import my own split left. `ci.py check` with a base of zeros: exit 0.
- N1: 4 mechanism rows, 1 CI row, 2 lines moved; ties, refs, words, project, size, rule_cuts, ci check, vulture, clone exit 0.
- `carrier_name` with root on `Z:`: today ValueError; with the spec's line `forge/x.md`, and None outside.
- Line ends: of the general files only the nine pictures hold CR LF bytes, so folding CR LF is safe once `visual/**` is out. Modes: three files at 100755, as Q1 says.
- `arm.py` with `forge/tools` on its path: 152 passed, 3 failed in `test_arm_prepare.py`; the same 3 fail without the move.

Not run: the full test set, anything on Actions or Linux, `product_docs.relink` beyond four links, `seeded.py` tests, the calibration's equal output. The two-minute price is the measurement's, not mine.
probe: none -- a plan gate, no new behaviour in the tree
replacement texts: R1 to R13 re-read; not re-read: none. R2, R5 and R7 were run (inputs above); the others are prose.

## Trail

Read whole: the spec, the brief, both measurements, `ROLES.md` (critic, Worker duties), `siblings.md`, `factory_build.py`, `start_project.py`, `project.py`, `crap_ratchet.py`, `project.json`, `ci.yml`. In part: `ci.py` to `verdict`, `ties.py`, `words.py::carrier_name`, `calibration.py`, `codex_arm.py`, `test_codex_arm.py`, `test_home.py`, `seeded.py::ALWAYS`, `secret_scan.py::blobs`, `rule_cuts.py::batch`, `product_docs.py::relink`, `TESTING.md` item 5.
Runs in `scratchpad/t-11360ZSB-1`: clone `a` (moves and edits of N1, N4, N5, N6), clone `b` (N1, N3 rows, N2 files), `full` and `core` (started releases), `own` (a project with its own workflow), `sh` (the shallow clone); `n1.py`, `build.py`, `prove.sh`. The reviewed worktree is unchanged.
