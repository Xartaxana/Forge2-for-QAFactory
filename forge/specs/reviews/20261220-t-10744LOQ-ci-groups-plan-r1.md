# Review t-10744LOQ: plan re-review of forge/specs/20261220-ci-groups-draft.md r1 (L-443PGG, W-681LOQ, W-682LOQ)

critic: t-10744LOQ, node L-443PGG, kind plan re-review (the fix round of t-10742LOQ; the new base rule F3 in ci.py::resolve_base)
base: HEAD b5b3ee29, origin/main 36a49bab; the diff read is `git diff 7aaec68d b5b3ee29 -- forge/specs/20261220-ci-groups-draft.md`

verdict: blocker -- 1 blocking finding (R1, a one-line fix to N3's DoD); 4 non-blocking (R2-R5); failure_class: capability (the DoD grep is contradicted by the card's own replacement text)
F1: fixed -- the N1 DoD reads `-k "pre_push_ci or pre_push_run_ci or dirty_main"`; rerun at b5b3ee29: `5/351 tests collected`
F2: fixed (lifted) -- W-682LOQ is a `word` record, forge scope ("Можно поднять потолок до 50 000"); budgets.json rules_worker ceiling 50000; size_ratchet prints `rules_worker: 45662 bytes (ceiling 50000)`; N3 adds about 200 B; the DoD keeps it under 50000 and edits no ceiling
F3: fixed (folded, Lead ruling in section 13) -- the rule is fit; traces below
F4: fixed -- R3, the ci.yml header, the N3 WHERE line and the critic.md text name "a PR with conflicts: merge main in" plus `gh workflow run` by hand
F5: fixed -- Q3 ruled (draft PR is the road, dispatch second); the section 12 unknown and the Lead's one dispatch after the merge are written down; both premises (token rights, trigger on main first) are stated in sections 11 and 12
F6: fixed -- N2 owns drift_line and CI_LINE. The designer's correction holds: test_dispatch_paths.py::LINE pins "CI runs every job on every " (grep hit at its LINE). My earlier "0 hits" was wrong (the line wraps before "change"), and N2 edits LINE
F7: fixed -- go-cover in section 3, count 12, T9 and `workflow_dispatch:` unconditional, no N3 brackets; grep for `only under|Q4 a only|12 under|13 (` gives 0 hits
F8: fixed in the sets (section 10 lists the rewritten and the kept values) -- but N3's DoD grep over them is red by construction: R1
F9: fixed -- "35 today: 34 built, 1 not_built"; measured `"id":` 35, `"not_built"` 1
F10: fixed -- the check_fields text names group and setup; check_groups compares `r.get("runner", "ubuntu-latest")`; T3 has an accepted mixed-runner row
F11: fixed -- (a) T1-T7 = old 1, 3, 6, then the base rows, then 4, 2, 5; (b) `g,zz` hasnt ok/FAIL; (c) T3 has a not_built-id group and T2 an all-not_built `--only`; (d) T7 reads `matrix\.<item>\b` on `if:` lines; (e) T9 has its own repo
F12: fixed -- section 1 names AR-9 and AR-20
F13: fixed -- N2 says `list(rows.values())`
F3 rule (section 4, I8): fit -- traced on a scratch repo through today's ci.resolve_base and a model of the r1 rule worded as in section 4 (GITHUB_ACTIONS=true, fallback main), main c0-c1-c2, annotated tag v1 at c2:
- pull_request (base c1 given, head feat ahead of c1): today c1, r1 c1. The early return is untouched.
- push to main (before c1, head c2): today c1, r1 c1.
- v* tag (zeros, head = the annotated tag object): today None (red), r1 c1. merge-base peels the tag; `<tagobj>^1` gives c1.
- release-branch birth at main's tip (zeros, head c2): today None, r1 c1. A birth with its own commit: today and r1 both c2 (the fork point).
- workflow_dispatch on a branch ahead of main (empty before): today and r1 both c1 (the merge-base).
- workflow_dispatch on main (empty, head c2): today None, r1 c1.
- root commit (head c0): today and r1 both None.
pull_request and push to main resolve exactly as today whenever today resolves a base. Only a run that today ends with no base changes: a push whose `before` is zeros or gone, or a PR head already on main. That is I8's declared class. The matrix job passes no fallback, so the rule cannot fire there; it reads the list step's `base=`.
tests: fit_with_fixes -- T4's five rows catch: the rule dropped; the rule off its on_actions gate; the rule placed before the given-base return; a root that invents a base. One gap: R2
readers (siblings: readers the r1 rewrite brought in): fit_with_fixes -- resolve_base is called only from ci.py (grep over forge, measure, factory; positive control: the def line hit). base_for feeds matrix, check and run_all. `check` is a new reader of the new base and is not named: R3. The pre-push premise is misstated: R4. No parser of the `merge-base with` note exists outside ci.py (one test comment). The WHERE line measures 891 B over 10 lines (cap 1000)
one road: fit -- one rule in one function, behind a capability (`on_actions`), with no language, project or event-name branch; the event reaches it only as data (`before`, fallback)
factory node: fit -- not a factory node; the draft answers `project differs / free agent: not applicable`
DUPLICATION AND CONSISTENCY: none found: grep `resolve_base|base_for(` over forge, measure and factory -> ci.py only; `merge-base with|first parent` over tools, tests and hooks -> ci.py plus one test comment. The rule extends the one resolver and copies none
CODE QUALITY: none found in the plan -- the new branch sits after the merge-base line in resolve_base, nesting 2
VARIETY: fit -- an unknown base now resolves to a base (head^1) instead of exit 3 on Actions; a root keeps today's red, a single-commit history only
class completeness: walked the producer (resolve_base) and its three consumers (matrix, check, run_all via base_for), the two callers that pass flags (list step with fallback, matrix job and pre-push without), and the sibling base road default_base (untouched, read by ratchets and refs); the N3 grep shapes over mechanisms.json (64 values) -> R1
probe: none -- plan gate, no code

## Findings

R1 (blocks N3 dispatch). N3's DoD line "Grep `every push` -> only the three git-push rows (pre-push, remote.json, ci.py)" is red by construction. Section 10 rewrites the trigger phrases to "every pull request and every push to main, release or a v* tag", and that phrase contains `every push` (measured: `re.search("every push", new)` is True). Today 64 values hold `every push` and 0 hold `every push to main`. After N3 the grep therefore hits every edited value, not three rows, and an honest builder returns a red DoD. Fix: grep `every push(?! to main, release or a v)` -> only the kept values of the three rows; or grep `every push` minus lines holding the new phrase. The control grep stays as written.

R2 (non-blocking, fix before dispatch, N1 tests). T4 has no on-Actions row where the merge-base differs from the head. The guard "the new branch sits only on the merge-base == head path" is witnessed only by a Read in the I8 DoD line. test_ci_matrix row 4 has the right shape (zeros, head c3, fallback c1 -> c1), but it sets no GITHUB_ACTIONS. On a dev clone the gate keeps the rule unreachable there. On CI the row becomes an on-Actions row: pytest inherits GITHUB_ACTIONS=true through job_env, which copies os.environ. Failure scenario: code that fires the rule whenever the fallback resolves on Actions passes the builder's local DoD. Every dispatch on a branch ahead of main, and every release birth with its own commits, then judges only the last commit instead of the fork point. CI catches it only after the push. Fix: T4 gains the row (True, zeros, head @c3, fallback @c1) -> c1. With it, T4 is enough to catch a wrong base. No row is owed for the no-merge-base case: the rule's text keeps no base, and the I8 Read covers it.

R3 (non-blocking, fix before merge, sections 1 and 7). `ci.py check` in the list step is a reader of the new base, and the draft does not name it. Today, on a tag, a release birth or a dispatch on main, base_for returns None, then default_base returns (None, None) on Actions, then check prints "no base: the list rules were not judged" and exits 0. Under r1 it judges not_built growth and built-row removal over `<head>^1..<head>`. I6 says "unchanged" and section 7 names base_for only. The change is in the stricter direction. It carries the same exposure as the push to main of that same commit, so it blocks nothing. Fix: I8 names matrix, check and run_all as base_for's readers. I6 reads "code unchanged; on the I8 events it judges against `<head>^1` where today it says no base".

R4 (non-blocking, fix before merge, section 7 pre-push line). The premise "off Actions, so the base rule never fires there" is wrong. When test_hooks runs pre-push on CI, the ci.py child inherits GITHUB_ACTIONS: `_io.genv` drops only `GIT_*` names, and `GITHUB_ACTIONS` is not one. The conclusion holds for another reason: run_ci passes only `--base` (pre-push run_ci: `["--base", base] if base else []`) and never `--base-fallback`, and the rule sits inside the fallback branch. Fix: state that reason.

R5 (non-blocking, fix before dispatch, N1 DoD I1). The control "Grep `matrix\.id` -> 1 hit" is wrong: today's ci.yml holds 2 (`name: ${{ matrix.id }}` and `JOB_ID: ${{ matrix.id }}`), measured. The line was carried from r0, and my earlier review missed it. Fix: "-> 2 hits".

## Seam and class notes
- The F3 rule changes what judges on the events I8 names. Every `{base}` row (worklist, landing, rates, and the others) gets FORGE_BASE = `<head>^1` there. Section 1 names this as the ruled exception to the "no change to what any check judges" non-goal. That is consistent.
- For a merge commit at the head, `^1` is main's previous tip, so the range is the whole merged PR (section 8). For a squash or single commit, the range is that commit. Each of them was judged by its PR run.
- `origin/main` on a tag run: actions/checkout with fetch-depth 0 fetches all branches (GitHub docs; estimate, not verified here). If the fallback does not resolve, the rule is not reached and the run is red as today. No new failure.

## Spot-checks
- The F3 traces above were run on a scratch repo through today's ci.resolve_base plus a model of the r1 wording (output in the trail). Positive controls: the push-to-main and PR rows return c1 in both columns.
- Annotated tag: `git rev-parse <tagobj>^1^{commit}` equals `HEAD~1`; `git merge-base main <tagobj>` equals the peeled commit; the root `^1` returns rc 1 with empty output.
- The existing rows stay green unedited: no row of test_ci_matrix, test_ci_base, test_ci_default_base or test_ci_check_and_matrix_default reaches merge-base == head with a resolving fallback. `base-fallback` grep over hooks, tools and tests: test_ratchets lines 478 and 666, plus dispatch CI_TAKES. Line 666's fallback is NONE_REF, which does not resolve.
- T7 on r1: a word-bounded read of the 35 ids and 4 group names over today's ci.yml plus the r1 header -> 0 hits.
- WHERE after N3: 891 B, 10 lines (designer estimate 890).

## Trail
- Read:
  - the t-10742LOQ verdict (whole) and the r1 draft (whole);
  - the diff stat 7aaec68d..b5b3ee29;
  - ci.py: resolve_base, on_actions, default_base, base_for, fill, run_all tail, matrix, check, main;
  - .github/workflows/ci.yml (whole) and release.yml (head);
  - test_ratchets.py test_ci_base, the repo and ci_repo fixtures, test_ci_check, test_ci_matrix, test_ci_run_all head, the default-base tests;
  - pre-push run_ci, `_io.genv`, owner-words W-682LOQ, budgets.json rows 4-7, remote.json.
- Ran:
  - `python -B forge/tools/size_ratchet.py | grep rules_worker` -> `rules_worker: 45662 bytes (ceiling 50000)`.
  - `pytest --collect-only forge/tests/test_hooks.py -k "pre_push_ci or pre_push_run_ci or dirty_main"` -> `5/351 tests collected (346 deselected)`.
  - `grep -c '"id":' forge/ci-jobs.json` -> 35; `grep -c '"not_built"'` -> 1.
  - grep `CI runs every job|judges it on push` over forge/tests and forge/tools -> test_dispatch_paths.py LINE, dispatch.py CI_LINE, ratchets.py:50.
  - grep `resolve_base|base_for(` -> ci.py only.
  - A python walk of mechanisms.json -> 64 values with `every push`, 0 with `every push to main`; the new phrase matches `every push`: True.
  - A python word-bounded T7 read -> [] (control `matrix\.id` -> 2).
  - WHERE bytes via session_start: 823 now, 891 after.
  - Scratch repo /tmp/claude-0/s/381213511738/scratchpad/t-10744LOQ-1 (commit-tree, no checkout) plus the model script t-10744LOQ-1-model.py printed:
    `pull_request today=main~1 r1=main~1 | push main main~1/main~1 | v* tag None/main~1 | release birth at tip None/main~1 | release birth +1 main/main | dispatch branch main~1/main~1 | dispatch main None/main~1 | root None/None`.
