# Code review: L-461WAS part C (builder t-10343WAS), critic t-10348WAS

Reviewed: branch w/t-10343WAS at c0a585cc (base 3db2d1c4), worktree scratchpad/wt/t-10343WAS, against draft forge/specs/20261215-cal2-L-461WAS-draft.md (r1 plus round r2) and the plan re-review t-10340WAS.

verdict: blocker -- 1 blocking finding (F1: a new test is red under CI's own tests-job environment); failure_class: capability. F2-F4 are fixes for this round and do not block on their own.

## Verdict lines

- N1 ci.py: fit -- default_base, base_for, on_actions, runs_locally, local_run, skipped_here, job_env and run_all are built as N1 says. main calls base_for. The docstring matches N1.7
- N2 ratchets.py: fit -- base_of reads ci.default_base and prints its note. drift_line produces the R3 text, measured: `py -3.12 -m pip install -r forge/ci-requirements.txt, then py -3.12 -B forge/tools/lint_ratchet.py (Windows); python3.12 ...`
- N3 crap_ratchet.py: fit_with_fixes -- the code is as specified, but no row reaches the `--local` pass-through (F3)
- N4 dispatch.py: fit_with_fixes -- CI_RUN, CI_LINE, CRAP_CLAUSE and ci_lines are as specified. env_door is keyed by variable (r2 F13), but it matches the variable anywhere in the run (F2)
- N5 pre-push: fit -- push_base reads `HIO.tool_module("ci").DEFAULT_REF`. Both docstrings are as specified. No other code change
- N6 suppress_ratchet.py: fit_with_fixes -- drift_line is used and R7 is in place. The guard restates base_of's input rule without its zeros clause (F4)
- tests (Q5): blocker -- F1 (a red row on CI); F3 (one load-bearing mutant survives by trace; a duplicate line)
- one base per run (F2 of the first review): fit -- base_for takes the default whenever no base resolved, with or without a fallback. T2 row 5 checks it
- unresolved default note (F1 of the first review): fit -- the text is R1's byte for byte (ci.py:131). ci.py prints it once. base_of prints it on a direct run. On Actions it returns (None, None)
- Actions behaviour: fit -- the only change is the named race. Measured `ci.py check` with GITHUB_ACTIONS=true: `no base: the list rules were not judged (pass --base <ref>)`, exit 0, as today. Off Actions: `base: d7ed7de3... (origin/main as last fetched; no --base given)`, then `ok   not_built did not grow ...`. ci.yml uses fetch-depth 0 in both jobs, so a run-job base that is no commit happens only in the force-push race
- edges (draft section 4, r2): fit -- walked row by row (spot-checks). Non-commit DEFAULT_REF reads `(no such ref)`; that is the designer's closed choice (section 8)
- one road: fit -- DEFAULT_REF is spelled once in code. ci.py is the default; base_of and push_base read it. FORGE_BASE has one writer (ci.py:170, Grep `FORGE_BASE"\] =`). FORGE_CI_LOCAL has two writers (ci.py:172, pre-push run_ci). Residual of the earlier verdict, still unopened: journal.py:496-499 and session_start.py:432, 764 spell origin/main themselves. This is a proposed node (owner: the Lead; id from `worklist.py add`): read ci.DEFAULT_REF after parts D and E merge. Grep `DEFAULT_REF` in forge/worklist.yaml: 0 hits; positive control `L-461WAS`: 1 hit
- factory node: n/a -- no factory/ path
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- runs_locally replaces the two copies (Grep `get("local"`: ci.py:40 is the type check, ci.py:178 the predicate). One drift printer remains (Grep `not judged here: python`: ratchets.py:50 only). One on_actions (Grep `GITHUB_ACTIONS` over forge/tools, forge/hooks, measure/tools: ci.py only). F4 is a second form of "is a base given"
- CODE QUALITY: fit -- complexities measured by `crap_ratchet.py --local --list` on the branch: base_for 4, default_base 4, base_of 7, drift_line 2, env_door 2, envs 6, run_all 16, main 10, update_with_record 16, tests_command 6, ci_lines 13, push_base 2, run_ci 6. All are under 20. No new function is over 60 lines or 3 levels deep
- VARIETY: fit -- an unknown GITHUB_ACTIONS value gets the default and its line. An unresolved ref gets the note. Nothing blocks, defaults silently or is handed to a person
- Architecture: fit -- F245 is kept and named in code (ratchets.py import comment, base_of and job_env docstrings). TESTING rule 7 is unchanged (exit 3 is `not judged here` off Actions). No frame AR-n is touched
- readers and seams: fit -- the nine owned files only. carry.py late and refs.py legacy change behaviour with no edit, as section 7 names
- hygiene: fit -- 0 CR in the nine files (positive control: a scratch CRLF file counts 1). Base ci.py also has 0, so nothing was converted
- test lines vs code lines: fit -- 112 added test lines against 113 code lines (`git diff --numstat 3db2d1c4 c0a585cc`). T4 is reported over budget; it is weaker than the written rows, because judge's use of base_of's sha is unchanged code
- probe: none -- no runner with `--root` (tool: none yet). The dispatch's hand mutants on `cp -a` copies are the by-hand road the critic card forbids (FH-4020). Killing power was traced instead (spot-checks); F1 is an empirical red, not a mutant

class completeness: walked (a) every new test of the diff under CI's tests-job env (GITHUB_ACTIONS=true plus FORGE_BASE set), and `monkeypatch.undo()` across forge/tests (2 hits: the new one, and test_hooks.py::the step_ci test, which calls no base_of after it); (b) both env doors, with a prefix and with a variable named outside the prefix; (c) both drift printers; (d) every base_of caller (carry 2, refs 2, rule_cuts, size, suppress, judge, price) for the zero and empty value; (e) the Actions side of each new branch.

## Findings

F1 (blocks merge; tests; forge/tests/test_ratchets.py:644-645). test_default_base_unresolved calls `monkeypatch.undo()`. That also undoes the autouse `clean_env` fixture, so the shell's FORGE_BASE comes back. On Actions the `tests` row runs through `ci.py --only tests --base "$BASE"` (ci.yml:71), and job_env sets FORGE_BASE to that base. `base_of(str(tmp_path), None)` then reads FORGE_BASE and refuses. Measured: with `FORGE_BASE=<HEAD~1 sha> GITHUB_ACTIONS=true`, the DoD narrow set gives `1 failed, 137 passed`, `FAILED ...::test_default_base_unresolved`, `ratchets.Refuse: base c0a585cc...: not a commit here`. Control: FORGE_BASE unset, 15 passed. The pre-push never shows it because the tests row is local: false; CI goes red. This is the L-68 class that clean_env exists for.

Exact fix: delete lines 644-645 (`monkeypatch.undo()` and the repeated delenv). Put `monkeypatch.setattr(ci, "DEFAULT_REF", "refs/remotes/origin/main")  # expected from: ruling R1 (the real ref's text)` before line 646. Net test lines -1.

F2 (fix this round, not blocking alone; spec-class: N4.5 as written; forge/tools/dispatch.py:461-462). env_door tests `var + "=" in run` over the whole command. The warning fires on another segment's leading word, so the two conditions sit on different carriers (an unscoped pair detector). Measured with `dispatch.envs`:
- `` `VAR=1 python -B x.py --opt FORGE_CI_LOCAL=1` `` gives `use the tool's own flag (ci.py --local, crap_ratchet.py --local)`, the wrong door.
- `` `MY_FORGE_BASE=1 python -B x.py` `` gives `(--base)`.
- `` `FORGE_BASE=x FORGE_CI_LOCAL=1 python -B forge/tools/ci.py` `` names only `--base`.

Fix: match the variable against the leading ENVWORD words of each segment only. For example, collect `[w.split("=", 1)[0] for ev in foreign_write().events(run) if ev[0] == "seg" for w in itertools.takewhile(ENVWORD.match, ev[1])]` once in envs, pass the set to env_door, and join every matching flag. Add one T17 row, `` `VAR=1 python -B x.py --opt FORGE_BASE=1` `` -> `when it has one`.

F3 (fix this round; tests; forge/tests/test_ratchets.py:349). The added line sits in test_clean_inputs, which is parametrized over `name` (crap, lint, clone). The same crap call runs 6 times over 2 inputs, so 4 are duplicates. It builds the world twice. The world has no function needing coverage, so it proves only that `--local` is registered. Traced mutant: crap_ratchet.py:223 `default_road(root, a.local)` -> `default_road(root)` survives every row. That pass-through is the whole effect of `crap_ratchet.py --local`, which CRAP_CLAUSE now tells every builder to run. Without it, a cmd.exe run with no env prefix would run the full tests row under coverage locally.

Fix: replace the line with one door row, for example in test_crap's neighbourhood:
- `monkeypatch.delenv("FORGE_CI_LOCAL", raising=False)`
- `monkeypatch.setattr(crap, "check_coverage", lambda: None)`
- the world is `dict(H5, **{"forge/ci-jobs.json": json.dumps([{"id": "tests", "command": "python -B -m pytest forge/tests", "card": "x", "state": "built", "local": False}])})`
- `run(crap, root, "--local")` -> code 3, and `"tests row is local: false"` in out

This does not reopen the T9 cut, because it goes through main, not the internal function. If the count goes over the item-5 cap, cut test_ci_default_base row 3 (`--base @c2`) first: test_ci_base[True-True] already checks that a given base reaches the job.

F4 (fix this round, not blocking alone; spec-class: N6.2 as written; forge/tools/suppress_ratchet.py:78). `if args.base or os.environ.get("FORGE_BASE")` restates base_of's input rule (ratchets.py:145-146) without its zeros clause. Input: `suppress_ratchet.py --update --record W-388 --base 0000000`, off Actions, in a repo. base_of treats zeros as no value, so it takes the default and prints `base: <sha> (origin/main as last fetched; no --base given)` on the road R7 says judges nothing. Fix: `if (args.base or os.environ.get("FORGE_BASE") or "").strip("0"):`.

## Seam and class notes

- carry.py late `--since 0000000` now judges against origin/main's tip but still prints `late since 0000000: ...`. refs.py legacy prints the `base:` line before its JSON line. Both are named in section 7 and both are sibling-owned; no edit.
- The dispatch's note on the refs and carry reds from spec headings (aabe424b) was not checked; the review needs neither.

## Spot-checks

- Mechanical layer: the builder's verbatim tails are not attached to this dispatch. The Lead's return line (journal 9866fdd0, line 182) says 348 passed and test_hooks 334 passed. My control: the section-6 DoD narrow set gives 138 passed / 210 deselected, both off and on GITHUB_ACTIONS=true. test_hooks `-k "pre_push_ci or run_ci"` gives 4 passed both ways. A first run with `--basetemp` under my t-10348WAS folder went red in test_refusal_under_worktree_base_shows_no_id: the regex `\bt-\d+` matched my own path. That was an environment artifact; it is green with the default basetemp.
- Mutants by trace (not run), each with the killing row:
  - on_actions `== "true"` loosened: killed by the T1 row `True`.
  - default_base's Actions return dropped: killed by T1 `true` and T2 row 2.
  - base_for's matrix guard dropped: killed by T3's matrix half.
  - base_for's `invalid` Refuse dropped: killed by T2 row 4.
  - base_for's default dropped: killed by T2 row 1.
  - job_env's local dropped: killed by T6 `--local`.
  - suppress's R7 guard removed: killed by recorded_word's `"base:" not in stdout`.
  - env_door returning None: killed by T17 rows 1-2.
  - crap's `a.local` pass-through dropped: survives (F3).
- The built code against the draft text: N1-N6 match. The only intended departure is env_door, following r2 F13.
- Live default in a real tool: `crap_ratchet.py --local --list` prints `base: d7ed7de3... (origin/main as last fetched; no --base given)`, then `not judged: tests row is local: false; Actions runs it`, exit 3.

## Trail

Read: the draft (whole); the plan re-review (whole); the diff (whole); ci.py:95-116 (resolve_base); ratchets.py check_basis and judge; carry.py:762-790; refs.py:606-620; dispatch.py ENVWORD and env_prefix; test_ratchets.py:34-172, 336-525, 609-680; test_quality_ratchets.py:13-30; test_hooks.py:1812-1826; ci.yml (fetch-depth, ci.py lines); ci-jobs.json tests row; journal lines for t-10343WAS.

Commands (python 3.13.18; worktree `git status --porcelain` empty before and after):
- `git diff --numstat 3db2d1c4 c0a585cc`: tests 12+15+85, code 4+67+9+14+16+3
- DoD pytest set, GITHUB_ACTIONS unset and `true`: `138 passed, 210 deselected` each time; test_hooks narrow `4 passed, 330 deselected` each time
- the same set with `FORGE_BASE=$(git rev-parse HEAD~1) GITHUB_ACTIONS=true`: `1 failed, 137 passed`, which is F1
- `-k default_base` with FORGE_BASE=HEAD sha, GA off and on: `1 failed, 14 passed`; control with FORGE_BASE unset: `15 passed`
- `python3 -B -c` over `dispatch.envs` (F2) and `ratchets.drift_line('3.12', ...lint_ratchet.py)` (R3 text)
- `ci.py check` off and on Actions (above); `crap_ratchet.py --local --list` (complexities, exit 3)
- Greps with hits: `FORGE_CI_LOCAL`, `GITHUB_ACTIONS`, `get("local"`, `not judged here: python`, `origin/main`, `FORGE_BASE"\] =`, `monkeypatch.undo`, `base_of(`, CR counts with a positive control
