# Review t-10693LOQ: builder t-10691LOQ (rounds 1-2), measuring tools refuse a foreign cwd (L-538LOQ)

Reviewed head fd3174bd on w/t-10691LOQ, diff 8c1ca991..fd3174bd (ratchets.py, go_checks.py, refs.py, size_ratchet.py, rule_cuts.py, suppress_ratchet.py, new test_ratchets_root.py). Critic tier: every fix below is proposed; the decision is the Lead's.

## Verdict lines

- forge/tools/ratchets.py: blocker -- F1 (checked_root decodes git's answer in the locale encoding and inherits GIT_*: a traceback exit 1 regression, measured, and a false refusal of the own tree), F2 (`--root ""` now measures the script's copy silently)
- forge/tools/go_checks.py: fit_with_fixes -- F2 and F4 (copies root_of's body instead of calling it)
- forge/tools/refs.py: fit_with_fixes -- F2 and F4, as go_checks
- forge/tools/size_ratchet.py, rule_cuts.py, suppress_ratchet.py: fit -- one additive line each, root_of applied before the first read of a.root (rule_cuts.run, size_ratchet.run) or after the early return (suppress_ratchet.update_with_record)
- forge/tests/test_ratchets_root.py: fit_with_fixes -- F3 (2 of 3 probes survived; rows for F1/F2 absent; world built per test)
- tests (Q5): fit_with_fixes -- F3; expected values come from the dispatch edges; no duplicate row (the in-process explicit row and the subprocess --root rows check different wiring); 24 rows, 1.53 s
- CI and pre-push refused by mistake: fit on the hosts measured, F1 open on a non-UTF-8 host -- ci.py runs jobs with cwd=ROOT (ci.py::run, `cwd=ROOT`), the pre-push hook runs the pushed tree's own ci.py with cwd=tree and GIT_* scrubbed (pre-push::run_ci), Actions checks out at the workspace root (ci.yml, no `path:`); measured green below. F1 can refuse every job of a pre-push on Windows when the temp or checkout path is non-ASCII (estimate, not verified: no Windows host here)
- one road: fit -- one refusal for every measuring tool through ratchets.checked_root; no language, project or harness name in the diff
- factory node: n/a -- forge tools only, nothing under factory/
- DUPLICATION AND CONSISTENCY: blocker -- F1: checked_root re-implements journal.py::git_rc, the "one runner" that drops GIT_* and decodes UTF-8 (written for t-2134, an inherited GIT_DIR); F4 the default applied in three places
- CODE QUALITY: fit -- checked_root 17 lines, nesting 1; no dead branch; the lambda `norm` is read twice
- VARIETY: blocker -- an undecodable git answer is a traceback (exit 1 = red under guarded) instead of the spec's pass on "git cannot say" (F1)
- architecture: fit_with_fixes -- the exit-code invariant of ratchets.py ("2 cannot judge") is touched: the refusal keeps exit 2, the F1 crash yields exit 1 in the guarded tools; the commits name no AR-n (both say `axis 1: covered`)
- ratchet rows: none -- the diff touches no ratchet list or budget
- class completeness: fit_with_fixes -- the parser users and the two direct callers are complete (grep below, positive control); residual F5 (install_smoke, factory_build, price, the check modes of carry/words/worklist/landing) as a proposed node
- probe: 3 runs -- 1 killed, 2 survived (Trail T6)

failure_class: capability (F1, F2: the house runner exists; the empty-argument row was in the cli-args battery of the dispatch).

## Findings

**F1 -- blocks. forge/tools/ratchets.py::checked_root.** It calls `subprocess.run(["git","rev-parse","--show-toplevel"], text=True, ...)`: (a) the output is decoded in the locale encoding, (b) the environment keeps GIT_*. journal.py::git_rc is the one runner with `encoding="utf-8", errors="replace"` and `env` without GIT_* (its docstring: an inherited GIT_DIR answered for another tree, t-2134); ratchets.py::tracked already imports journal late for this reason.
- (a) measured: a checkout at `.../т-repo` with LC_ALL=C PYTHONCOERCECLOCALE=0 PYTHONUTF8=0: size_ratchet ends in `UnicodeDecodeError ... ratchets.py ... checked_root`, exit=1. The base 8c1ca991 in the same setup: `cannot judge: forge/budgets.json: absent or unreadable`, exit=2 (T5). A regression: exit 1 reads as red. On Windows with a cp125x locale the bytes decode to mojibake instead, so the own toplevel differs from ROOT and every tool is refused, a pre-push from a dirty main included (B14 worktree under %TEMP%) when that path is non-ASCII (estimate, not verified).
- (b) measured: GIT_DIR set, cwd = the own tree's `forge/`: `refused: this copy of the tool measures <wt>, the cwd is in <wt>/forge`, exit=2 (T4). git with GIT_DIR and no GIT_WORK_TREE takes the cwd as the top.
- Fix: `import journal` late as in tracked; `out, _ = journal.git_text(os.getcwd(), ["rev-parse", "--show-toplevel"])`; `top = (out or "").strip()`; keep the OSError pass for a deleted cwd. Rows: F3 (c), (d).

**F2 -- blocks. forge/tools/ratchets.py::root_of; go_checks.py::run; refs.py::main.** `explicit = args.root is not None`, root = `args.root or ROOT`. Input `--root ""` from a foreign cwd: no refusal, the script's copy is measured. Measured from the main checkout with the review tree's tools: size_ratchet `--root ""` exit=0 with the worktree's figures, go_checks `--root "" fmt` `fmt: 0 findings` exit=0 (T4). At the base, `os.path.abspath("")` measured the cwd. So an unset variable in `--root "$X"` now reproduces L-538LOQ itself. The spec was silent on the empty argument; the safe way is the refusal check. Fix: `explicit = bool(args.root)` in root_of, so an empty value is checked like an absent one, plus F4.

**F3 -- fix before merge. forge/tests/test_ratchets_root.py.**
- Probe M1 survived: suppress_ratchet.update_with_record with its root_of line replaced by the old default. No row runs `--update --record` (suppress and vulture share it), so the refusal on that path is unguarded. Row: a USERS-like pair `suppress_ratchet`/`vulture_ratchet` with `--update --record W-1` from a foreign cwd: exit 2, `refused:`.
- Probe M2 survived: `realpath` dropped from `norm`. The edge "symlink of one folder passes" has no row, and it is not equivalent: the run via a symlinked script path passes only with realpath (T4). Row: the script path through a symlink to ROOT, cwd its subfolder: passes.
- Missing rows for F1 (c) non-ASCII checkout under a non-UTF-8 locale env: passes, no Traceback; (d) GIT_DIR inherited, subfolder cwd: passes; F2 (e) `--root ""` from a foreign cwd: refused.
- World: the `other` fixture is function-scoped and runs `git init` for 22 rows. One module-scoped repo (tmp_path_factory) would do. Its `monkeypatch` parameter is unread.
- No red-before line in the hand-back (Lead's copy: "No red-before run"). Probe M3, the old default in drive, was killed by 6 rows and stands in for it on the drive road.
- Batteries: rows to add to forge/batteries.json, both edges missed here: `git-child: an inherited GIT_DIR/GIT_WORK_TREE (a git hook's) with a subfolder cwd` and `child-output: a non-ASCII path decoded under a non-UTF-8 locale`. Not applicable, with why: the os-error rows (the refusal prints no OS error text); quotes and a flag given twice (argparse; the last --root wins, explicit either way).

**F4 -- fix before merge. go_checks.py::run, refs.py::main.** Each repeats `checked_root(a.root or ROOT, a.root is not None)`. Both `a` carry `.root`, so `ratchets.root_of(a)` is the call. The r2 brief kept "their direct call", but root_of is "the one place the default is applied" (ratchets.py::root_of docstring). The copies already diverge from it on F2's fix.

**F5 -- not blocking this merge; proposed node, owner: the Lead opens the L id.** The same class as L-538LOQ (a tool measures the copy its script lives in, whatever the cwd, and says nothing) stays in:
- forge/tools/install_smoke.py::main: no argv; it reads factory_build.ROOT, and every git and go call runs with cwd=ROOT (factory_build.py::run). This tool was not examined in the hand-back.
- forge/tools/factory_build.py `check|host|build`. The builder's reason "own copy" is equally true of the tools fixed here, so it is no exclusion.
- measure/tools/price.py `check` (the `rates` CI job; RATES under its ROOT).
- The check modes of carry.py, words.py, worklist.py and landing.py, which run in CI as read-only checks. The dispatch's non-goal names them writers.
None of them is refused in CI (cwd=ROOT). A foreign-cwd run measures the wrong tree silently. The r2 brief's "(4) a verdict line per tool of forge/tools and measure/tools" is unanswered for install_smoke, price, seeded, band, arm and chat_gateway ("measure tools left").

## Seam and class notes

ratchets.parser's default moved from ROOT to None. All four parser readers apply root_of before reading `.root` (drive, size_ratchet.run, rule_cuts.run, suppress_ratchet.update_with_record). Grep: 4 hits, and the positive control finds the same lines. The test suite's in-process calls all pass `--root`: 66 hits with `--root`, 0 without. The only cwd-changing tests calling these tools are in the new file. The seeded fixture copy `measure/seeded/.../size_ratchet.py` is input data with no ratchets.py beside it. The refusal is SystemExit, so it passes `except Exception` in entry and vulture/suppress main. No in-process caller of these mains exists outside tests. No nested .git inside the checkout (find: 0; control: ./.git found).

## Spot-checks

- "ci.py runs jobs with cwd=ROOT": ci.py::run `subprocess.run(cmd, shell=True, cwd=ROOT, ...)`. Measured: the review tree's ci.py from the main cwd, `--only refs`: `ok   refs` exit=0.
- "pre-push judges the pushed tree": core.hooksPath is main's forge/hooks/git. run_ci uses `os.path.join(tree, "forge","tools","ci.py")`, cwd=tree, HIO.genv scrub. The toplevel equals the tree's ROOT.
- "24 passed": reproduced, 24 passed in 1.53s.
- Linked worktree of the same repo refused, subfolder and outside-repo pass: reproduced (T4).
- similar:/friction: absent from the attached claims; not checkable.
- Hygiene: all touched files i/lf w/lf, unchanged. No Cyrillic in the diff.
- Base: 8c1ca991 is not origin/main (merge-base ed70127a). The branch is not pushed, so there is no CI run to read; the ratchets are unread.

## Trail

Read: the four brief/claim files; `git diff 8c1ca991..fd3174bd`; ratchets.py (parser, checked_root, root_of, guarded, git, tracked, base_of, drive, entry); suppress_ratchet.py::update_with_record, main; vulture_ratchet.py::main; size_ratchet/rule_cuts main and run; journal.py::git_rc, git_text, linked_worktree; forge/hooks/_io.py (root resolver); forge/hooks/git/pre-push (run_ci, docstring); ci.py cwd; forge/ci-jobs.json; .github/workflows/ci.yml; install_smoke.py::main; factory_build.py run/ROOT; price.py::check; seeded.py::main; L-538LOQ in forge/worklist.yaml.

T1 review tree: `git worktree add --detach .../t-10693LOQ-1/wt fd3174bd`; `git status --porcelain` empty.
T2 `python -B -m pytest -q forge/tests/test_ratchets_root.py` -> `24 passed in 1.53s`.
T3 `ci.py --local --only size --head HEAD` (in wt) -> `ok   size`, exit=0. The wt's ci.py from the main cwd, `--only refs` -> `ok   refs`, exit=0.
T4, from the main cwd: `wt/.../size_ratchet.py` -> exit=2 `refused: this copy of the tool measures .../wt, the cwd is in /home/user/Forge2-for-QAFactory; ...`. From main/forge: go_checks fmt -> exit=2, the same line. From wt/forge/tools: exit=0. Outside any repo: refs check -> `refs: green` exit=0. Via the symlink wtlink: exit=0. GIT_DIR set, cwd wt/forge -> exit=2 `refused: ... the cwd is in .../wt/forge`. GIT_DIR+GIT_WORK_TREE -> exit=0. `--root ""` from the main cwd: size exit=0, go_checks `fmt: 0 findings` exit=0.
T5 `.../т-repo` (a copy of forge/tools at fd3174bd, git init): UTF-8 control `cannot judge: forge/budgets.json: absent or unreadable` exit=2. Legacy locale: `UnicodeDecodeError: 'ascii' codec can't decode byte 0xd1 ...` exit=1, frames `root_of` -> `checked_root` (ratchets.py). Base copy (`git archive 8c1ca991`) in the same setup: `cannot judge: forge/budgets.json: absent or unreadable` exit=2.
T6 probes, `python -B forge/tools/mutate_once.py --root .../wt`, porcelain empty before each, control green in each run:
- M1 suppress_ratchet.py `args.root = ratchets.root_of(args)` -> `args.root = args.root or ratchets.ROOT`, test `test_user_foreign_cwd_exit_2_with_refused_line`: `10 passed`, outcome: survived.
- M2 ratchets.py `norm` without realpath, test `test_own_root_and_subfolder_pass`: `1 passed`, outcome: survived.
- M3 ratchets.py drive `a.root = root_of(a)` -> `a.root = a.root or ROOT`, the foreign-cwd test: `6 failed, 4 passed` (assertion FAILs per tool), outcome: killed. Porcelain empty after.
Greps: parser users (4 hits; control the same shape over tests: none); tool mains in tests without --root (0; control with --root: 66); cwd-changing test files (9, only the new one calls these tools); `show-toplevel` readers (mutate_once, ratchets, _io, session_start, secret_scan); batteries.json GIT_/locale (0; control "spaces": 2).
