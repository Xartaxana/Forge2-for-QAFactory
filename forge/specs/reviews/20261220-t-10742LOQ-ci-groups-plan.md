# Review t-10742LOQ: plan gate on forge/specs/20261220-ci-groups-draft.md (L-443PGG, W-681LOQ)

critic: t-10742LOQ, node L-443PGG, kind plan review (a spec that changes CI gates)
base: HEAD fea1c874, origin/main 36a49bab; `git diff --stat origin/main HEAD` over ci-jobs.json, ci.py, ci.yml, dispatch.py, session_start.py, critic.md, mechanisms.json is empty, so the base is fresh for every owned file

verdict: blocker -- 2 blocking findings (F1, F2), both one-line card fixes; failure_class: recon (a DoD selector and a byte ceiling were not measured)
section 1 goal, invariants: fit_with_fixes -- I1-I7 hold against ci.py as read; F3 (tag runs red by construction), F12 (no AR-n named)
section 2 group table: fit -- re-derived from the recon table: 36 jobs 2218 s; quick-a/b/c 386/87/83 = 556 s; work 56/52/46 s; 24 grouped + 10 alone = 34 built rows, so 34 -> 13 entries (12 under b2)
section 3 data keys: fit_with_fixes -- F7 (go-cover missing from the edited rows), F10
section 4 ci.py: fit_with_fixes -- `entry_of`, `entries` and `expand` traced as one road for run_all and dispatch; F10
section 5 ci.yml: fit_with_fixes -- pull_request and push to main resolve as today, workflow_dispatch takes the else-branch to the origin/<default> merge-base (traced); F3, F4, F5
section 6 items b, e: fit -- forked and ruled; L-561LOQ carries item e (worklist.yaml, state open)
section 7 readers: fit_with_fixes -- F6 (two live texts missed), F9
section 8 edges: fit_with_fixes -- F3, F4
section 9 N1: blocker -- F1 (the I4/I5 DoD line selects 0 tests); F7, F11
section 9 N2: fit_with_fixes -- F13; F6 (CI_LINE)
section 9 N3: blocker -- F2 (rules_worker has 2 bytes free); F8
section 10 mechanisms rows: fit_with_fixes -- F8, F9
section 11/13 forks: fit_with_fixes -- Q1 b2, Q2 e2 and Q4 a match the evidence; Q3 a rests on an unmeasured premise (F5)
setup provisioning: fit -- no row is under-provisioned by the planned table: the 12 none-rows' tools import only stdlib (AST scan: only crap_ratchet `coverage` and measure arm.py `yaml` are outside the stdlib; lint and vulture load pyflakes/vulture by importlib and get pip); `go` runs only from go_checks, factory_build (with install_smoke on it) and mutate_once, and every row on them gets go; tests and crap stay keyless (both)
tests: fit_with_fixes -- they catch a red row hidden in a group (test 3 plus test 1) and an unknown `--only` word (test 3); a group named like a row id and a setup value typo are caught only if test 6 survives the volume stop, and the ci.yml side of a setup typo only partly (F11)
one road: fit -- a row reaches an entry by the `group` data key (absent: a group of one) and its setup by the `setup` capability key (absent: both, over-provision); one expander for ci.py and dispatch; no language or project branch
factory node: fit -- not a factory node (forge CI layout); the draft answers `project differs / free agent: not applicable`; no harness reaches it
DUPLICATION AND CONSISTENCY: none found: grep `::error|::warning|GITHUB_STEP_SUMMARY` over forge/tools, forge/hooks, measure/tools -> 0 (control: the same grep for `monotonic` -> snapshot.py); the comma expander is reused by dispatch (N2), not copied
CODE QUALITY: none found in the plan -- card note for N1: the timing, annotation and Q4 tree check inside run_all's row loop reach nesting 3 (for / if actions / if changed); keep the tree check in a helper
VARIETY: fit -- an unknown `setup` item or group spelling is refused as malformed list data naming the row (as `runner` is today), never defaulted; no factory variety passes through
class completeness: axis one-road (expander, entry naming, setup) walked: one site each; the neighbours of the trigger text walked in mechanisms.json (64 values, F8), session_start, critic.md, ratchets.py, dispatch.py (F6); the base-resolution neighbour of a tag trigger (F3) left as a proposed node
probe: none -- plan gate, no code

## Findings

F1 (blocks N1 dispatch). N1 DoD line `pytest forge/tests/test_hooks.py -k "68 or ci_clean"` collects nothing: `no tests collected (351 deselected)` (pytest exit 5). No test name holds `68` or `ci_clean` (`_push68` is a helper). The I4/I5 witness -- ci.py runs alone, pre-push runs per row -- is empty. Smallest fix: `-k "pre_push_ci or pre_push_run_ci or dirty_main"`, which I collected as 5 tests (the two _push68 tests, the FORGE_CI_LOCAL test and the B14 clean-head test).

F2 (blocks N3 dispatch). `size_ratchet.py` prints `rules_worker: 45662 bytes (ceiling 45664)`. N3's critic.md wording adds about 100 bytes, so the `size` row goes red. The card has no way out except a ratchet raise (AR-20). Smallest fix: the card requires the critic.md edit to be byte-neutral. A measured candidate (135 bytes in place of 138): "their result is the PR's CI run (`ci.yml` all-green; no PR: `gh workflow run ci.yml --ref <b>`), which the critic reads, never re-runs."

F3 (non-blocking for this plan; open before the first v* tag). On a v* tag push, on the first push of `release`, and on a dispatch on main, CI is red by construction. Trace: the list step's else-branch sets BASE=`github.event.before` (zeros on a new ref, empty on a dispatch). resolve_base then takes merge-base(origin/main, head), which equals the head for any commit on main's history, and returns (None, None, False). The matrix job passes `--base ""` with no fallback, and default_base returns (None, None) on Actions. `fill` yields None for `{base}`, so worklist, landing and rates exit 3, which is FAIL on Actions, and all-green is red. remote.json has `releases: null`, so the first release tag will hit this. The draft names it in section 8 and leaves it there. Proposed node (the Lead opens it, topic hooks-ci): "CI base for a v* tag, a release-branch birth and a dispatch on main". The design choice is the Lead's.

F4 (fix before merge). A judgment is lost. GitHub does not run `pull_request` workflows while a PR has a merge conflict (GitHub docs, Events that trigger workflows; not measured here). Today the branch-push run still judges such a branch. R3 covers only "no PR". Fix: R3 and the N3 texts say "no PR, or a PR with conflicts: gh workflow run ci.yml --ref <branch>".

F5 (fix before merge). Q3 a's road rests on two premises the draft does not state:
- The session's gh token may lack Actions write. The same token gets 403 on branch protection (recon file), and this sandbox's GH_TOKEN is invalid.
- `workflow_dispatch` works only once the trigger is on the default branch.

Fix: section 12 gains the unknown `dispatch rights | one gh workflow run ci.yml --ref <branch> by the Lead after the merge`, and the texts keep Q3 b's draft PR as the fallback road.

F6 (fix before merge). Two live readers that state the trigger are missing from section 7:
- forge/tools/ratchets.py::drift_line: "CI judges it on push". This is false for a branch push after the change, and no card owns ratchets.py.
- forge/tools/dispatch.py CI_LINE: "CI runs every job on every change". N2 owns dispatch.py.

Neither text is pinned by a test (grep over forge/tests: 0). Fix: N2 owns both, worded "on the pull request".

F7 (fix before dispatch). The cards keep the fork conditionals that section 13 already ruled:
- Section 3's edited rows omit `"group": "go-cover"`; only section 2 says it, yet N1's Do line reads "sections 3, 4, 5 exactly".
- The N1 DoD keeps "count 13 (12 under Q1 b2)".
- Test 8 is marked "(Q4 a only)".
- Section 5's `workflow_dispatch:` carries "# only under Q3 (a)", which a builder may copy into ci.yml.
- N3 keeps its bracketed parts.

Fix: fold section 13 into sections 3, 5 and 9 (go-cover listed in section 3, count 12, test 8 and the trigger unconditional, brackets removed).

F8 (fix before dispatch). N3's DoD greps one shape, `every push and pull request`. Of the 64 field values holding "every push", 21 have another shape. 6 of those are about git pushes and must stay: pre-push pays and skip, remote.json cost, pays and skip, and the first clause of ci.py's skip. The other 15 change: ci:universality cost; the skip of budgets.json, secret_scan.py, owner-words.yaml, refs.json, rule-cuts.json, universality-names.json, worklist-rows.yaml, worklist.yaml, price.py, testpkg, landing.py and install_smoke.py; ci:landing protects; ci:install-smoke protects. Fix: the card lists both sets.

F9 (fix before merge). Section 10's cost text "one row per job (36 today)" is wrong: the list holds 35 rows (34 built plus w1). 36 is the count of Actions jobs including list and all-green. Fix: 35.

F10 (fix before merge, section 4). Two gaps:
- check_fields' refusal text "(and optionally local, runner)" becomes a lying sentence once group and setup are accepted.
- check_groups must compare `r.get("runner", "ubuntu-latest")`. A raw compare refuses a group that mixes an absent runner with an explicit ubuntu-latest.

Fix: one clause for each in section 4.

F11 (fix before merge, tests). Five gaps:
- (a) Under TESTING rule 5's stop, test 6 is sixth. It carries the dispatch's two named catches (a group named like a row id, a setup typo) and can be cut while test 5, a text read of ci.yml, stays. Order: 1, 3, 6, 4, 2, 5.
- (b) Test 3's `g,zz` row gets hasnt `["ok", "FAIL"]`, so a refusal issued after running rows is caught, as the existing `zz` row does.
- (c) Test 6 gains a group named like a not_built id (the spec says "built or not"), and test 3 gains `--only` of an all-not_built group -> 2 (section 8 names it; no test has it).
- (d) Test 5 matches `matrix.<item>` word-bounded on the `if:` lines. A plain substring read passes `matrix.pipx`, or the name standing only in the header comment.
- (e) Test 8 writes x.txt into the module-scoped `ci_repo`, which later rows share. It needs its own repo or a removal.

A key-name typo (`"setpu"`) is already refused by `test_ci_rows_refused` `bad(extra=1)` while the optional set stays closed; no row is owed.

F12 (fix before merge). Section 1 names I1-I7 but no AR-n. Touched: AR-9 (the new refusals name the row and the allowed set as their door) and AR-20 (rules_worker gets no raise, F2). Fix: one line.

F13 (fix before dispatch, N2). In ci_only_lines, `rows` is a dict `{id: row}`. "The ci-only block passes its rows" to `ci.expand` would iterate the id strings. Fix: say `list(rows.values())`.

## Seam and class notes
- I3 and I5 hold as traced. With no `--only`, run_all walks every row as today. `--only` expands to built ids in list order. A group cannot equal a row id, so a word is never ambiguous. An entry's exit is 1 when any row fails, including exit 2, and exit 3 on Actions.
- Release runs: factory-build in quick-a builds every target on a release ref, so quick-a runs longer than about a minute there. Section 2's estimate is for non-release runs.
- N3 changes a role text. Under COORDINATOR (a fix to a role's behaviour is proved by a live run), the item is coded but not verified until a critic next reads a PR run. The Lead names that at the close of L-443PGG.

## Spot-checks
- dispatch.py::ci_named takes the LAST `--only` value as one id: confirmed (the list comprehension, `only[-1:]`).
- forge/BOOT.md holds no CI line: grep `\bCI\b|actions/runs` -> 0; control on COORDINATOR.md -> 5.
- `every push` in mechanisms.json: 60 lines (grep -c), 64 values (F8).
- All 35 `ci:<id>` mechanism rows exist; none is orphaned.
- WHERE after N3's CI line: 858 bytes of 1000 (measured on the module's WHERE).
- Test 5's word-bounded read of the real ids and the four group names over today's ci.yml plus the planned header: 0 hits.
- `ci.py matrix` today: count 34.
- No other parser of `ok   ` / `FAIL` lines exists (grep over tools, hooks, board, measure; control ci.py:207). The suffix keeps every pinned substring.

## Trail
- Read: the draft (whole); recon 20261220-ci-job-seconds.md; the g5 review (verdict lines, F1-F10, CI OPTIMIZATION); ci.yml; ci-jobs.json; ci.py (whole); dispatch.py 575-740; session_start.py hooks_text and WHERE; critic.md Mechanical layer; mechanisms.json ci rows (script); owner-words W-681LOQ; worklist L-443PGG and L-561LOQ; COORDINATOR Cost of a mechanism and line 17; TESTING rules 5-8; remote.json; budgets.json; size_ratchet.ids; ratchets.drift_line; go_checks (GO, go_env, tool_result, findings_for); factory_build (is_release, build_all, main); install_smoke main; release.yml; test_ratchets ci tests; test_hooks _push68 and WHERE test; test_dispatch_checks and test_dispatch_paths ci rows; the spec-part AR list.
- Ran:
  - `pytest --collect-only test_hooks.py -k "68 or ci_clean"` -> `no tests collected (351 deselected)`.
  - `-k "pre_push_ci or pre_push_run_ci or dirty_main"` -> `5/351 tests collected`.
  - `-k "where or hooks_text or hookspath"` -> 7.
  - `python -B forge/tools/size_ratchet.py` -> `rules_worker: 45662 bytes (ceiling 45664)`, exit 0.
  - `python -B forge/tools/ci.py matrix` -> count 34.
  - Table sums (python over the recon file) -> 2218, 386/87/83, work 56/52/46.
  - AST import scan of forge/tools, forge/hooks, measure/tools, factory/tools -> coverage (crap_ratchet), yaml (arm.py), local packages only.
  - `gh auth status` -> GH_TOKEN invalid.
