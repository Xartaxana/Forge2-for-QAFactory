# Brief: five forge bugs from calibration 2 and the retros, drafted in parallel

Owner's word 15.12.2026 in chat: "берись за L-461WAS и другие баги из калибровки и ретро. Чини в параллель". Base: main d7ed7de (PR 111 merged). Report: forge/specs/reports/20261215-calibration-2.md. One designer per part; each drafts ONLY its own part to its own draft file. L-459WAS (which COORDINATOR sections to re-read after a compaction) is a process trade-off for the Architect, not drafted here.

## Seams (ruled before the drafts; one writer per file)

| part | record | owns (the builder's, later) |
|---|---|---|
| A | L-457WAS | forge/tools/retro.py, forge/tests/test_start_tools.py |
| B | L-458WAS | forge/tools/worklist.py, forge/tools/words.py, forge/tests/test_worklist.py, forge/tests/test_words.py |
| C | L-461WAS | forge/tools/ratchets.py, forge/tools/ci.py, forge/tools/crap_ratchet.py, forge/tools/dispatch.py, forge/hooks/git/pre-push, forge/tests/test_ratchets.py, forge/tests/test_quality_ratchets.py, forge/tests/test_dispatch_paths.py |
| D | L-463WAS | forge/tools/journal.py, a NEW test file forge/tests/test_journal_dispatch.py |
| E | L-462WAS | forge/hooks/session_start.py, a NEW test file forge/tests/test_start_cloud.py |

- A file not in your row is read only. If your part needs another row's file, return it as a fork naming the file and the smallest change; never plan an edit there.
- Function signatures other parts call stay unchanged: journal.py `scan`, `load`, `dod_command`, `CAUSES`, `NODE_RE` (read by dispatch.py, retro.py, worklist.py, the dispatch hook); ratchets.py `base_of`, `base_doc` callers' contract; dispatch.py `foreign_write`, `python_run`, `PY_TAKES`, `PY_ENDS`, `SHOWN`, `capped` (read by retro.py and hooks).
- No new line in forge/COORDINATOR.md, forge/BOOT.md or CLAUDE.md: rules_coordinator has 45 bytes left, rules_worker 25 (`python -B forge/tools/size_ratchet.py`). No new main document (forge/COORDINATOR.md, No extra documents): text a session must read goes into code output or an existing file, named in your fork if it is a document.
- No `noqa` word in new code or comments (suppress baseline). Each function under complexity 20 (crap_limit).

## Part A -- L-457WAS: retro.py check red on a host without the transcript

Facts: `python -B forge/tools/retro.py check logs/retro/339087cb-547c-5ccd-9b78-35a53332a327.md` -> `not judged here: refuse (store tools) (no transcript on this host)` then `check red: the counts block ... differs from a recount`, exit 1 (15.12.2026, this cloud host); 6 of the 7 files under logs/retro/ are exit 0, that one is exit 1. An earlier attempt (t-10316WAS item B: trim both sides to the shorter detail list) hid hand edits and was removed: forge/specs/reviews/20261215-retry-evidence-counter-rereview2.md, fixes 1 and 2, holds the critic's proposal (align only when the store row dropped AND a side holds a `[cut: ` marker; re-cut the recount to the file's room; compare whole, marker included; one marker constant shared by render and detail_cut). Draft: the fix that makes that file green here and keeps every hand edit of the three cases in that review red, each as a test row on a scratch copy.

## Part B -- L-458WAS: one form error per call in worklist.py add and words.py add

Facts: this session one `worklist.py add` took six calls, one refusal each (unknown kind `bug`; unknown topic; text over 500; missing --title-ru; source kind; source path form); three retros of 08..15.12 name it (b7dfdfe3: 8 extra calls). Draft: every form problem of one call reported at once, in one refusal, exit unchanged; the same for `words.py add`. Second question of the record: `set <id> --state done` refuses without `--commit`, which forces a second commit after the work commit (three retros). Rule it in the draft: keep, or accept `--commit HEAD`-style resolution, or another door; give the reason. A question record closes only with `--answer`: keep.

## Part C -- L-461WAS: local gates judge less than CI

Facts: (1) `python -B forge/tools/lint_ratchet.py` and `clone_ratchet.py` print `raises not judged: no base` and exit 0 when neither `--base` nor FORGE_BASE is set (ratchets.py::base_of, base_doc); CI sets FORGE_BASE (ci.py::job_env). (2) On this host (python 3.13) crap, universality and suppress print `not judged here: python 3.13, basis 3.12` (exit 3 in ci.py terms; lint needs pyflakes, `pip install -r forge/ci-requirements.txt`). (3) The printed commands `dispatch.py::CI_RUN` and `CRAP_CLAUSE` carry a `FORGE_CI_LOCAL=1` prefix that cmd.exe on Windows cannot run (L-101; the owner's computer is Windows); ci.py reads FORGE_CI_LOCAL in `skipped_here`; forge/hooks/git/pre-push sets it in the child env. (4) The record's "secrets red and green on one sha" is answered by measurement: the green run is the `factory release artifact` workflow (release.yml), the red one the `ci` workflow on pull_request, whose range base 370d36fb..92f34b5 holds commit 1e5ec0ec with a secret-name row (forge/specs/reviews/20261214-pr101-g1-safety-install.md, row aws-secret-name); the push run's range started later. Not a flake; nothing to build for it, say so in the draft. Draft: a default base for a local gate run (origin/main when it resolves, named in the output), a `--local` flag on ci.py (and crap_ratchet.py if it reads the variable) feeding `skipped_here`, the two printed commands without the env prefix, one runs-locally predicate shared by ci.py and dispatch.py::ci_lines, and what a `not judged here: python X, basis Y` line should print so a builder knows the remedy.

## Part D -- L-463WAS: dispatch lines with no role

Facts (journal reading of 08..15.12, dispatch lines whose note holds no `role:<builder|critic|designer|scout>`): 35 begin `designer: ...`, 33 `critic: ...`, 5 `scout: ...`, 5 `builder: ...` (hand-written through journal.py with the agent-prefix form, no handle); 20 begin `node: ...` with a handle; the rest are prose (`scout verification ... launched as general-purpose`, `role: builder; launched by the Lead ...`, `critic reviewed:... (hook did not parse the role)`). The hook forge/hooks/dispatch_line.py writes `role:<role> handle:<id>` and writes no line on an unknown role. So the gap is the hand-written `dispatch` line through `journal.py --event dispatch`. Draft: journal.py at write accepts a hand-written dispatch only with a role it can read (`role:<role>` or a leading `<role>: `, normalised to `role:<role>`), refuses otherwise with the door in the message; readers that count by role keep working on old lines (no rewrite of the past).

## Part E -- L-462WAS: cloud roads undocumented

Facts: the start print already says `git: hooksPath unset ...; pre-commit and pre-push checks do not run here, read CI after each push` (forge/hooks/session_start.py, t-9637), so the record's "hooks 5 of 5" half is done; say so. Open: three retros of 08..15.12 found by trial (a) how a cloud session reaches another repository (the add_repo tool of the cloud host), (b) where the old factory copy is (named nowhere at start), (c) how a cloud Architect reads the stores of another branch with no legal road. The boot page and the rule files have no room (seams). Draft: where a cloud session reads these at start (a print of session_start.py when it detects the cloud host, by which signal, measured), the exact lines, and what it prints off the cloud.

## For every part

- Each node for a builder on a weaker model: file, `path::symbol`, exact text, edge behaviour, test rows (input -> expected).
- Edges: absent and empty input, limits AT and BEYOND, the other parts' files untouched.
- Readers of every touched file: `python -B forge/tools/dispatch.py context --all --owns <your files>` gives the list (you have no shell: name them from Grep, mark the count an estimate).
- Forks as questions with a recommendation. Hand back with `similar:` and `friction:`.
