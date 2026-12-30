# Plan review: the local default base is the merge base (L-654BVV)

task: t-11046BVV (critic, plan gate). Reviewed: forge/specs/20261225-local-base-merge-base-spec.md, whole, against 1a9a0474. The plan was built and run in a scratch clone.

**verdict: blocker** -- failure_class: spec. One blocking finding (F1): built as written, the plan adds a new false red to `landing.py --head X`. The direction (merge base instead of tip) is right and strongly confirmed. With the F1-F3 texts below the plan is fit; no redesign is needed. F1's code was built and run green.

Was the tip chosen on purpose? No reason is lost. The L-461WAS draft lists it under "Small choices closed by the designer (no design weight)": push_base used the tip and the brief said "origin/main". Its ruling R6 knew the false red of a behind branch and accepted it, with "merge origin/main" as the remedy. L-68 wanted the push to have a base at all, as CI does.

## Findings

F1 (blocks) -- section 3 ("which is the same commit after the change"), N1 Step 3, section 1 invariant. `landing.py::main` has its own `--head`, but `judge` calls `ratchets.base_of(root, base)`, which knows only the root's HEAD. The new default becomes merge-base(tip, HEAD), then landing takes merge-base(that, X). When HEAD is older than X's fork point, main's own commits enter the range.
Scenario run: main holds a merge that lost `a.txt`; the checkout stands before it; X is cut from the tip with one own commit; `landing.py --root <r> --head X`:
- code of 1a9a0474: exit 0, green;
- the plan: exit 1, `landing: red, 1 path(s) in the base lost with no deleting commit: a.txt (first lacked at merge 6b9820e9)`;
- the plan with the fix: exit 0, green.
The CI row passes both options, so the hand-run road breaks; the usage line offers it. Fix:
- owns, add: `forge/tools/ratchets.py`, `forge/tools/landing.py`, `forge/tests/test_landing.py`.
- Step 3, replace whole: "Step 3: `ratchets.base_of(root, arg, head=None)` passes `head` to `default_base(root, head)`; `landing.py::judge` calls `ratchets.base_of(root, base, head)`, since it judges its own `--head`. The other callers judge the root's HEAD or its working tree and stay as they are."
- "Not touched", replace the last item: "every other tool that reads `ratchets.base_of`."
- section 3, replace the `landing.py::judge` sentence: "`landing.py::judge` takes its own merge base of the base and its `--head`; it is the same commit once `base_of` receives that head (Step 3)."

F2 (fix before the builder) -- section 5: the per-sha base of the dirty road (E11), the judged head (E9) and F1 have no row. A builder who leaves `push_base(root)` without the sha in the loop passes T1-T3. T1 also names its commit `c2`, which in the `repo` fixture is an ancestor of HEAD (c0..c3 are linear), and T2 tests the inner function although a door exists. Replace T1-T3 with:
- "T1 `test_ratchets.py`, red before: `d` is made by `git commit-tree <c1>^{tree} -p <c1>` (HEAD does not move) and is `DEFAULT_REF`. `ci.py` with no `--head` gives the job `FORGE_BASE == c1`; with `--head c0` it gives `c0`; the output holds the new note with both shas. (E3, E4, E9)"
- "T2 `test_ratchets.py`, through `ratchets.base_of`: `DEFAULT_REF` is a commit with no parent, made the same way; the base is that commit and the note is the old one. (E5)"
- "T3 `test_hooks.py`: two branches cut from different commits of main, both behind the tip, `b1` checked out. A clean push of `b1` gives the job `b1`'s merge base; a push of both from a dirty main checkout gives each job its own. (E10, E11)"
- "T4 `test_landing.py`: main holds a merge that lost a file, the root's HEAD stands before it, the head is cut from the tip with one own commit; `--head <that head>` with no base is exit 0. (Step 3; green on the old code, it guards the new one)"
T1 and T2 were run as written on the scratch build: 3 rows green; on the old code both T1 rows fail on the assertion.

F3 (fix before merge) -- "Not touched: `BASE_DOOR` (it stays true for a base a caller names)". The door is printed on every base finding, also on the default road and on the pre-push road, where the base is now an ancestor of the head. There "a branch behind its base prints these: merge the base in" is false: a real loss gets a useless merge as its first advice. Drop `BASE_DOOR` from "Not touched" and add to Step 1:
`BASE_DOOR = ("door: against a base this branch does not hold (a --base you named, a pull request's), merge the base in (git fetch origin, "`
`             "then git merge origin/main), then push; a finding against a base the branch holds, or one that stays after the merge, is real")`
Tests compare with the constant, not its text; with this wording test_ratchets, test_refs, test_carry, test_landing and test_score are green unedited. In section 7, last bullet, replace the last sentence: "The door line names both cases (Step 1)."

F4 (fix before merge, text) -- section 2, "the range holds the branch's own commits and nothing else", and E3. False with several merge bases, a live case: 8 of 65 origin branches. For w/t-10954SDF (bases c0dca12f, b244038b) base..head holds 10 commits, tip..head holds 1. Verdicts were still right (six such branches run: all green). Replace the sentence in section 2: "the range holds the branch's own commits; where the histories crossed (several merge bases) git names one of them, and the range may also hold commits main already has, whose own raise lines are in it too." E3, last cell: "the branch's commits are judged, not main's newer ones".

F5 (fix before merge, text) -- section 2, "never reads red for a change the branch did not make". Two roads remain: E5 (the tip is the base), and `ci.py --head X` in a checkout other than X, where tree jobs read the checkout (run: checkout 10403a39, `--head 1a9a0474`, worklist red, as today). Append: "except where git names no merge base (E5), or `--head` names a commit other than the checkout, whose tree the jobs read (as today)." E9, last cell: "the base follows the named head; tree jobs still read the checkout".

F6 (fix before merge, text) -- E8 says `FORGE_BASE` is used as given. True for `ratchets.base_of`; `ci.py` ignores an inherited `FORGE_BASE` (`job_env`, F245). Replace the edge cell: "`--base` given, or `FORGE_BASE` given to a tool run by itself".

F7 (fix before merge) -- stale texts Step 1 does not name: the `ci.py` module docstring ("take origin/main"), the `DEFAULT_REF` comment, the `default_base` docstring. Add to Step 1: "The module docstring, the `DEFAULT_REF` comment and the `default_base` docstring say: the merge base of origin/main and the head."

F8 (fix before the builder, text) -- Step 2: `peel` returns None, without raising, for a missing ref. The literal composition `branch_base(peel(...), ...)` hands git a None and crashes; my first build did, and test_pre_push_ci_without_origin_main_runs_with_no_base caught it. Append to Step 2's first sentence: "(`peel` returns None there without raising: test it before the call)".

F9 (text) -- section 3 omits a reader, `ratchets.py::judge` (the shared driver of the ratchets), and "21 hits with tests" does not reproduce: the quoted command gives 70 on 1a9a0474, 23 of them in live tools and tests. Add the reader, drop the number.

## Edges

- E1 fit -- run with `--head 1a9a0474`: base = tip, old note.
- E2 fit -- existing rows green unedited; 5 real branches ahead of the tip green.
- E3 fit, text F4 -- measured below.
- E4 fit, right and no hidden green: with no own commit there is nothing to lose, uncommitted changes are still judged (tree jobs read the working tree against HEAD), and absolute ceilings need no base. It equals E1's empty range today. `resolve_base`'s "never an empty range" is the Actions fallback's rule and stays.
- E5 fit -- unrelated history and a non-commit both return the tip; live case origin/board-data (no merge base).
- E6 fit -- test_default_base_unresolved green.
- E7 fit -- the Actions return stands before the new code.
- E8 fit_with_fixes -- F6. E9 fit_with_fixes -- F5, F2.
- E10 fit -- real `--step ci` run: base c1 for a branch cut at c1.
- E11 fit, untested in the plan (F2) -- dirty run, two shas: bases c1 and c2, each its own.
- E12 fit -- F8; run: `unset`, exit 0.
- E13 fit -- a merged-in tip is an ancestor of the head, so it is the merge base.

## Readers (does it need the tip as such?)

- carry.py check: no -- rows at the base must be present at head.
- carry.py late_since: no -- it runs only with a given `--since`; the default is reached only by an all-zero value.
- landing.py judge: no tip needed, but it needs its own head: F1.
- refs.py check: no -- legacy rows only shrink. refs.py legacy: `--base` is required, default not reached.
- rule_cuts.py: no -- base tree against HEAD, lines of base..HEAD; the tip gave false reds here.
- size_ratchet.py: no -- the same; false reds here too.
- suppress_ratchet.py update_with_record: no -- validates a given base only; its check runs through ratchets.py::judge.
- ratchets.py::judge (absent from section 3): no -- raises against base..HEAD.
- price.py check: no -- append-only rows; its root's HEAD is the right head.
- ci.py check: no -- not_built and built rows against the base, `retire-job` lines of base..head.

## Premise

Checkout 10403a39, `ci.py --local --only worklist --head HEAD`: `base: 1a9a0474... (origin/main as last fetched; no --base given)`, `red: L-620IQC: history lost an entry of the base's`, `FAIL worklist (exit 1)`, rc 1. With `--base 10403a39...`: `ok   worklist`, rc 0. Reproduced.
Wider: the eight base jobs on real origin branches, tip against merge base. 18 distinct branches behind the tip: tip red on all 18 (worklist 18, rule-cuts and size on the older ones), merge base green on all 18.
DoD 3 on the scratch build: new note, `ok   worklist`, rc 0. DoD 4's command there: every local job ok.

## Does main rely on the refusal of a behind branch?

No. A direct push to main must be a fast-forward, so its head holds the tip and the base stays the tip. For a branch the gate is the pull request run (`all-green` is required: read from the branch protection API). Two limits to state in section 7: a pull request run is not repeated when main moves later, so a late clash shows first on main's own push run; and the landing and secrets jobs read the pull request's head, not the merge commit (`ci.yml`, HEAD = PR_HEAD). Neither is made worse by the plan.

## Seam and class notes

- one road: fit -- one function read by both callers; F1 closes the third head.
- factory node: n/a -- forge tooling only, no `factory/` path.
- VARIETY: fit -- an unknown (no ref, no merge base) keeps today's verdict and its note; no stage stops.
- otherwise: ref missing -> note, no base; no merge base -> tip; several merge bases -> F4; `--head` that is no commit -> exit 2 in ci.py and landing before judging.
- Invariants: AR-27 (never green on an unjudged base) holds; AR-9 (a door per refusal) is F3. The spec names no AR-n; the builder's commit names these two.
- DUPLICATION AND CONSISTENCY: `resolve_base` and `landing.py::judge` each make a one-line merge-base call with a different answer for "none" (no base; exit 2); no shared helper is owed.
- CODE QUALITY: none found: the scratch diff with F1 and F3 is 22 lines added, 13 removed over four files; no function near 60 lines.
- tests: F2. Existing rows stay green unedited, as the spec claims.
- class completeness: axes walked: judged head other than HEAD, several merge bases, no merge base, missing ref, dirty and clean push, empty range, named base.

Siblings (not fixed here):
- `forge/tools/dispatch.py::CI_LINE` prints "all of them against origin/main" and test_dispatch_paths.py pins it. Text only; take it in this round by widening owns, or as a node.
- `forge/hooks/git/pre-push::step_ci`, clean checkout, pushed sha other than HEAD: the checkout is judged, not the pushed commit (run: HEAD=b1, pushed b2, base of b1). It is so today; the plan removes the accidental red an old checkout gave. Proposed node for the coordinator to open: judge each pushed sha that is not HEAD in the clean worktree.
- Correct already: `journal.py::changed` (three-dot diff) and pre-push's secret scan (its own range). `cloud_start.sh` and `session_start.py` only count ahead and behind. No other hook, tool or workflow step takes the tip as a diff base.

replacement texts: F1-F9 re-read; not re-read: none.
probe: none -- plan gate, no code of the task exists.

## Trail

- First control: `git -C /home/user/Forge2-for-QAFactory merge-base origin/main HEAD` -> 10403a3986111a40a9fa31e67ff07b0ab076eab2.
- base 1a9a0474 is origin/main: yes at the start; it moved to 6afd223c (pull request 222) during the review, with no change to the reviewed files.
- Read at 1a9a0474: ci.py, landing.py, pre-push, ci.yml, ci-jobs.json, the base parts of every reader above, of worklist.py and journal.py, the base tests, the L-461WAS draft (in part).
- Tests on the plan: test_ratchets -k "default_base or branch_base or ci_" 95 passed; test_hooks -k pre_push 45 passed (unchanged code: 45). With F1 and F3 added: test_ratchets, test_refs, test_carry, test_landing and test_score 869 passed; test_dispatch_paths and test_rule_cuts 245 passed; test_hooks -k pre_push 45 passed.
- Sibling search: `git grep` for origin/main, merge-base, "..HEAD" and "diff"; its control found the known sites in ci.py, landing.py and pre-push.
- Not run: the full suites, CI, a Windows host.
- Scratch: /tmp/claude-0/s/784289618776/scratchpad/t-11046BVV-1 (toy.py is the F1 scenario, push.py the pre-push roads, test_rows.py T1 and T2).
