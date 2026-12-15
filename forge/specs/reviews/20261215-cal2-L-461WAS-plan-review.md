# Plan review: L-461WAS draft (t-10329WAS), critic t-10334WAS

Reviewed: forge/specs/20261215-cal2-L-461WAS-draft.md at 3de5cc6b (HEAD 439f47be differs only by a journal file). Plan gate: no diff.

verdict: blocker -- 2 blocking findings (F1, F2); failure_class: capability (the brief said nothing about an unresolved ref, and the draft picked a silent None, which is not the safe way for this record's class)

## Verdict lines

- draft L-461WAS: blocker -- F1, F2. Both fixes are small; after them the draft is fit_with_fixes
- Q1 ruling (suppress_ratchet.py joins C): fit -- a sibling in the same class; no row of the seam table holds the file
- Q2 ruling (CI_RUN without --base): fit_with_fixes -- with no origin/main, CI_LINE still says "against origin/main" and nothing says otherwise (F1)
- Q3 ruling (exit 2 on a given non-commit --base): fit_with_fixes -- F2 (the fallback case still splits the base), F4 (an Actions race has to be named)
- Q4 ruling (remedy text only): fit_with_fixes -- F3
- Q5 ruling (pre-push reads ci.DEFAULT_REF): fit_with_fixes -- F5
- CI on Actions judges exactly as today: fit_with_fixes -- holds by reading: on_actions() runs before any git call, job_env is unchanged when not local, and the workflow never passes --local. The one change is the race in F4
- default base, stale or wrong ref: blocker -- F1 (an unresolved ref stays silent), F6 (the common wrong-way case is not named)
- printed commands under cmd.exe: fit_with_fixes -- CI_RUN, CRAP_CLAUSE and the envs door carry no prefix; the drift remedy prints a pip command that targets the wrong interpreter (F3)
- one runs-locally predicate: fit -- ci.runs_locally is read by skipped_here and dispatch.ci_lines. Grep `get("local"` finds exactly ci.py:36 (type check), ci.py:140 and dispatch.py:584, plus one test
- brief fact (2): answered -- the designer is right, measured below: universality and suppress print the drift line; crap prints none (no forge/baselines/crap.json), and its exit 3 is `not judged: tests row is local: false; Actions runs it`
- tests (Q5): fit_with_fixes -- F9
- one road: fit -- forge tooling only. The host axis has one carrier (on_actions, which run_all already reads); no language, project or case reaches the base resolver another way
- factory node: n/a -- no factory/ path; `project differs:` / `free agent:` are answered n/a in the draft's section 1
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- default_base (the tip) sits beside resolve_base's fallback road (merge-base, ci.py:106-110). This is justified: it is the same ref pre-push::push_base passes today. drift_line merges two printers; runs_locally merges two copies. Analogs are in the class notes. ENV_DOORS: F10
- CODE QUALITY: fit_with_fixes -- every new function is small with nesting of 1 or less; F7 (an unread result now prints), F10
- VARIETY: blocker -- an unknown host gets the local default and its printed line, which is good. An unresolved default prints nothing (F1)
- Architecture: fit -- F245 kept: ci.py stays the one resolver and base_of reads it. FORGE_BASE has one writer (job_env). FORGE_CI_LOCAL has two writers (job_env, pre-push::run_ci) and one reader (ci.local_run). The AR-n list is the factory frame's (forge/specs/20261125-forge2-light-factory-spec.md section 1), and no factory path is touched
- readers: fit -- section 7 answers every reader line. Stale base, measured: `base d7ed7de is origin/main: yes`
- probe: none -- plan gate, no diff and no new behaviour in a tree

class completeness: walked (a) every base_of caller (rule_cuts, size_ratchet, suppress_ratchet, ratchets.judge, carry check/late_since, refs check/legacy, measure/tools/price.py); (b) every "no base" printer (base_doc, ci.check, rule_cuts, size_ratchet); (c) every spelling of origin/main in forge/tools, forge/hooks and measure/tools; (d) every reader of the `local` key; (e) both printers of the drift line; (f) tests whose expected output depends on there being no base (test_budgets, test_rule_cuts, test_ratchets, test_quality_ratchets, test_hooks::_push68: none sets origin/main except _push68, whose rows keep their result).

## Findings

F1 (blocks) -- draft:92-99 (N1.3 default_base), draft:236 (edge row), draft:265 (T1 row 3). The dispatch edge reads "the local default base resolves or says why". When refs/remotes/origin/main does not resolve (no remote, a fresh clone, git failing), default_base returns (None, None) and nothing prints. ci.py --local prints no base line. Each tool prints its own `raises not judged: no base`, `cuts not judged: no base`, or `mechanism lines not judged: no base or no budgets.json there`: the same text as today, with exit 0. Meanwhile dispatch's CI_LINE tells the builder the jobs ran "against origin/main". Input: a host where origin/main does not resolve, running `python -B forge/tools/ci.py --local --head HEAD`. Wrong output: the run is green, with no line saying the default failed. That is this record's defect again. Fix: off Actions, an unresolved ref returns (None, note) with the note `base: none -- refs/remotes/origin/main does not resolve here (<git's first stderr line or "no such ref">); pass --base <ref> or git fetch origin`. ci.py prints it once. base_of prints it in a direct run. On Actions the result stays (None, None). Add the note to edge row 3, T1 row 3 and a T2 row. The builder greps the exact-output tests of base_of callers. Spot-check: test_carry.py:420 asserts whole output, but on the `late` road with no --since, which never calls base_of.

F2 (blocks) -- draft:111 (`and not a.fallback`), draft:240 (edge row), draft:274 (T2 row 5). The edge row says "--base-fallback given and unresolved: no default". That holds for ci.py alone. ci.py then passes no FORGE_BASE, so every job's base_of (N2) takes origin/main itself. One run ends up with two bases, which is exactly the split the Q3 ruling rejects. Example: `ci.py --base-fallback refs/remotes/none/main --head HEAD` off Actions with origin/main present. ci.py prints no base, so secrets gets `--range HEAD` (fill, ci.py:116). lint, size and universality print `base: <origin/main>` and judge against it. The same happens when the fallback resolves but its merge-base equals HEAD (resolve_base returns None). T2 row 5 checks only FORGE_BASE == "", so it would pass and certify the split. Fix: in the run and check paths off Actions, take the default whenever no base resolved, fallback given or not. matrix keeps its rule. T2 row 5 then expects c1, and the edge row is rewritten. Alternative: name the split as accepted. That choice is the Lead's.

F3 (fix before merge) -- draft:180-186 (N2.3 drift_line). `python -m pip install -r forge/ci-requirements.txt under it` is a command that installs into the default interpreter (3.13 here), not 3.12. Measured: `python3.12 -c "import pyflakes"` gives ModuleNotFoundError, while 3.13 has pyflakes 3.2.0. A builder who copies the printed command still cannot run lint under 3.12. Fix: print the exact commands, `py -3.12 -m pip install -r forge/ci-requirements.txt` (Windows) and `python3.12 -m pip install ...` (elsewhere). Better still, add the tool's own line, `py -3.12 -B forge/tools/<tool>.py` (judge has mod.__file__). T10 and T12 then read that text. Measured: with no base, python3.12 runs universality and suppress to exit 0, so the remedy works once it is spelled correctly.

F4 (fix before merge, text only) -- draft:20, draft:331 (readers row, ci.yml). "A given base is always a resolved sha" is true in the list job. In a matrix job it holds only while the sha is still reachable: a force-push between the list job and the matrix job leaves `--base <sha>` that is not a commit in that clone. Today that run went on with no base. Jobs reading FORGE_BASE were green with `raises not judged: no base`, and {base} jobs (worklist, rates) were FAIL exit 3. Under Q3 every job is exit 2, red. This errs red, so no code change is needed. Add an Actions row to the edge table so that "exactly as today" is not over-claimed.

F5 (fix before merge, text only) -- draft:217-219 (N5.1). "An ImportError of ci.py reaches the hook's guard: the push is refused, as a broken ci.py refuses it today." On the B14 road (a dirty main checkout), today's push_base only peels a ref, and ci.py is the pushed sha's, run in a clean temporary worktree. N5 imports the working-tree ci.py into the hook. A mid-edit SyntaxError in an uncommitted ci.py would refuse a push of an unrelated clean sha, and a dirty DEFAULT_REF would change the base given to the clean tree. The class exists already (dirty_here imports journal.py from the working tree), so this does not block. Correct the sentence and name the dependence. The ruling stays the Lead's; B avoids it.

F6 (fix before merge, text only) -- draft:24-30 (direction of error). The named wrong-way case is a stale ref. The common case under parallel work is not named: HEAD behind origin/main, or main moving ahead after the fork. base_doc at the tip then sees rows that main cut since the fork as "baseline row added". judge_raises reads only tip..HEAD, so the result is a local red. The pre-push's push_base does the same today, and a pull_request run probably does too (estimate, not verified: base.sha is the tip). Name it with its remedy (merge or rebase origin/main). Optionally write the note as `(origin/main as last fetched; ...)`.

F7 (fix before merge) -- suppress_ratchet.py:78 (N6's file). `ratchets.base_of(args.root, args.base)` on the --update road reads nothing from its result. Under N2 it now prints `base: <sha> (origin/main; no --base given)` on a road that judges nothing against a base. Fix inside N6: validate only a given value there (call it only when args.base or FORGE_BASE is set), or name the line.

F8 (non-blocking, name only) -- draft:339 (readers row). `carry.py late --since 0000000` (late_since, carry.py:774) and `refs.py legacy --base 0000000` used to get None, which late_since turns into the Cannot `not a commit here`. Now they judge against origin/main. carry.py and refs.py are in no row. Name it in the readers row; no edit.

F9 (fix before merge, tests) -- cut, weakest first:
- T14 (draft:305): a pin on constant text. T13 and T15 already read CI_RUN and CRAP_CLAUSE through the printed lines.
- T16 (draft:308): a call-graph pin. The one-predicate property is checked by reading the diff. A module-level `import ci` in test_dispatch_paths.py would also need `# noqa: E402` (dispatch.py:579 states this), which adds a suppress baseline row. If T16 is kept, import inside the test.
- T7's added row (draft:286-287): duplicates T2 row 1. Keep only the GITHUB_ACTIONS="true" change on the existing (False, False) row of test_ratchets.py::test_ci_base. That change is needed: the row runs on the real ci.ROOT, where origin/main resolves.
- T8 (draft:288): internal predicates. T5, T6 and T9 cover the behaviour at the doors.
- T4's Actions half (draft:280): duplicates T1 row 2.
Expected values come from the brief part C and the rulings; each new row's `# expected from:` line should cite them.

F10 (non-blocking, quality) -- draft:207-213 (ENV_DOORS). The keys mix a variable (FORGE_CI_LOCAL) and a tool name (size_ratchet). A `FORGE_BASE=x python -B forge/tools/lint_ratchet.py` DoD gets "when it has one", although every ratchets.parser tool has --base. Key by variable: FORGE_BASE -> "--base", FORGE_CI_LOCAL -> "ci.py --local, crap_ratchet.py --local", keeping the size_ratchet text that test_env_prefix_warning reads.

## Seam and class notes

- Analog spellings of the default ref outside row C. forge/tools/journal.py:496-499 (owns check: origin/main, else refs/heads/main) is part D's file. forge/hooks/session_start.py:432 and :764-770 are part E's. Q5's "one spelling" holds for ci.py and pre-push only. Proposed node (its id to be opened by the Lead with worklist.py add, owner Lead): journal.py and session_start.py read ci.DEFAULT_REF after parts D and E merge.
- For lint, clone and crap the default buys nothing today. Measured: with a base given they print `born: d7ed7de301da holds no forge/baselines/<x>.json, raises not judged`, because forge/baselines holds only suppress.json and vulture.json. The default matters for universality, suppress, size, rule-cuts, carry, refs, rates and secrets.
- The ratchets -> ci import is stdlib only. There is no `ci` module on sys.path outside forge/tools (git ls-files and find_spec under 3.12 and 3.13 both report none). session_start loads ratchets lazily (session_start.py:196) and calls no base_of tool.

## Spot-checks

- Premise "crap's exit 3 is coverage, not drift": reproduced (trail). Negative check: crap printed no `not judged here: python` line. Positive control: universality and suppress printed it in the same run shape.
- Premise "`--local` has 0 hits": Grep `"--local"|not judged here: python` (case-insensitive, outside forge/specs) found no `--local`. Positive control: the other alternative hit ratchets.py:540 and suppress_ratchet.py:76.
- ci.yml passes no --local and no FORGE_BASE; the run step gets the matrix's resolved base or "". release.yml runs no ci.py and no ratchet (grep on .github/workflows; positive control: ci.yml holds ci.py).
- test_ratchets ci_repo has no remote, so the real DEFAULT_REF does not resolve there. Existing rows are unchanged; T7's GITHUB_ACTIONS change is needed.

## Trail

Read: the draft (whole); the brief (whole); ci.py (whole); ratchets.py 1-40, 116-160, 192-210, 323-365, 470-566; crap_ratchet.py 1-40, 166-232; suppress_ratchet.py index, 70-85; size_ratchet.py 218-232; carry.py 765-782; price.py 235-264; pre-push 1-20, 170-182, 276-362; _io.py genv and tool_module; dispatch.py 50-60, 450-470, 496-504, 576-592; ci.yml; ci-jobs.json rows; test_ratchets.py 1-80, 370-440, 500-522; test_hooks.py 1825-1866; test_budgets.py 20-40, 120-150; test_rule_cuts.py 240-270.

Commands (this host, python 3.13.18; unset FORGE_BASE and GITHUB_ACTIONS unless stated):
- `git rev-parse origin/main main HEAD`: d7ed7de3..., d7ed7de3..., 439f47be...
- lint_ratchet: `raises not judged: no base`, exit 0. clone_ratchet: the same, exit 0.
- suppress_ratchet: `not judged here: python 3.13, basis 3.12`, exit 3. universality: the same, exit 3.
- `FORGE_CI_LOCAL=1 crap_ratchet.py --list`: line 1 `not judged: tests row is local: false; Actions runs it`, then `raises not judged: no base`, exit 3. With `--base origin/main`: `born: d7ed7de301da holds no forge/baselines/crap.json, raises not judged`, exit 3. Not run without FORGE_CI_LOCAL: coverage 7.17.5 is importable, so that would run the whole forge/tests (CLAUDE.md narrow-target rule).
- lint and clone with `--base origin/main` and with `FORGE_BASE=origin/main`: `born: d7ed7de301da holds no forge/baselines/<x>.json, raises not judged`, exit 0 (four runs).
- suppress and universality with `--base origin/main`: `not judged here: python 3.13, basis 3.12`, exit 3.
- `lint_ratchet.py --base nope`: `cannot judge: base nope: not a commit here`, exit 2.
- `python3.12 -B forge/tools/universality.py`: exit 0. `python3.12 -B forge/tools/suppress_ratchet.py`: exit 0. `python3.12 -c "import pyflakes"`: ModuleNotFoundError.
- control: `pytest forge/tests/test_ratchets.py -k "ci_base or ci_local or ci_run_all or tests_command"`: 27 passed, 155 deselected in 0.46s.
- Not done: a scratch-repo probe of T4's clone exit code. foreign_write refused `git commit` in a Bash call ("rule (c): name your files"), so T4's exit 0 is the builder's to verify.
