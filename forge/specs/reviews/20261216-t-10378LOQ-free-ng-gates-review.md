# Review t-10378LOQ -- NG, free gates T1-T4 (diff a94c8b79..0cf253cb, w/t-10378LOQ)

verdict: blocker -- 7 blocking findings, all small; failure_class: capability
NG gates.go: blocker -- F1 absolute paths falsely refused, F2 non-list page fields pass silently, F3 `Plan` starves NS's doubt reader, F4 a stray oversized answer.md dead-ends a work plan, F5 T3 passes with no checker
tests: blocker -- probe M1 survived (the gate-level answer.md read has no row, F7); M3 killed; other rows hold
one road: fit_with_fixes -- `Gates` keyed by predicate, no stage id or route word in code; `CheckFile` is a second road to T3 (F10a, the Lead's decision)
factory node: fit_with_fixes -- `project differs:` present; `free agent:` cites S8F by key, Common asks for it whole (F9)
VARIETY: blocker -- F2 and F5: an unexpected value passes, it is not named
architecture: blocker -- F3: the one parser of plan.json has no `route_doubt.why`, which NS `save.go::Doubt` must send to collect
DUPLICATION AND CONSISTENCY: fit_with_fixes -- the bounded confined reader `local.Store.ReadBounded` exists; the gates use raw `os.Open` (F10b); `str`/`obj`/`list`/`strs`: none found (grep `func str(|func obj(|func list(|func strs(` over factory/, one unrelated `host_adapter.list` CLI hit); path resolver `paths.Rel` reused; no tokenizer, no refusal-text builder involved
CODE QUALITY: blocker -- `free.checkPlan` is 84 lines (F6)
fork CheckFile(root, record, n) for N4a: fit_with_fixes -- it is needed, because the runner gates group by group; see F10a
fork T3 checks every checker the plan names: blocker -- F5 (zero checkers passes)
fork {} fails through ordinary checks: fit -- T1 `{}` gives goal/route/route_why; T2 gives "both empty"; T4 gives answer and path; T3 reads no JSON of its own (F5 covers `{}` plan)
fork own texts for missing/empty/oversized: fit -- each names the file; F8 (absolute path inside the OS error) is non-blocking
mechanisms.json row for factory/tools/free owed by N4a: fit -- N4a's card builds "`mechanisms.json`: row for `factory/tools/free`", shared-files line `forge/mechanisms.json` R1 -> N4a; NG does not own it; the integration head is judged at NX
ratchets size, refs, rule-cuts red on the base: not verified -- non-goal "no CI run"; no branch CI run to read; the diff touches no ratchet file and raises no row
class completeness: surface "a plan.json field of the wrong type" walked over every field `readPlan` reads (goal, route, route_why, actions, actions[].pages, risks, checks, checks[].pages, route_doubt.between, request_masked, executor_pages, knowledge): pages lists and executor_pages fail open (F2), checks[].pages/between/knowledge are named; surface "a record-named path" walked over T2 evidence, T4 answer and defect files (F1, all go through `under`); surface "an empty set the gate iterates" over T2 done, T3 checks (F5), T4 defects/knowledge
probe: 3 runs via forge/tools/mutate_once.py --root on a scratch clone at 0cf253cb (clean status, control green in each run): M1 survived, M2 invalid (compile), M3 killed

## Findings

F1 (blocks merge) `gates.go::under`: `filepath.Join(root, rel)` glues an absolute path under the root. Measured: `filepath.Join("/repo/app", "/repo/app/out/a.png")` -> `/repo/app/repo/app/out/a.png`. Input: work.json evidence `["<abs project>/out/a.png"]` with the file present -> "evidence ... is not a file here". This is false and the text lies. The mock's `os.path.join(work, ev)` accepted an absolute path. The same applies to T4 `answer` and defect `file` (`isFile`). The briefs say only `"<file>"`. Fix: `p := filepath.FromSlash(strings.TrimSpace(rel)); if !filepath.IsAbs(p) { p = filepath.Join(root, p) }`, then the `paths.Rel` inside check as now. Rows: T2 evidence as the absolute path of `app/out/a.png` -> pass; T4 `answer` absolute -> pass.

F2 (blocks merge) `gates.go::readPlan`: `ac.Pages, _ = strs(...)` and `pl.ExecutorPages, _ = strs(...)` discard `ok`. A present non-list reads as no pages. Input: `"actions":[{"id":"a1","pages":"zz"}]` -> no (10) problem, and the mock flags it. `"executor_pages":"nope"` -> no (17) problem. So an unknown page passes. In the same artifact, a present non-list `checks` on an ungrouped route (`"checks":"x"`, route work) skips (8), which the mock flags. Fix: when a present `actions[].pages`, `executor_pages`, `actions` or `checks` is not a list, put a problem "`<field>` must be a list" (keep (12) for `checks[].pages`, as now). Row: action pages "zz" -> problem.

F3 (blocks merge) `gates.go::Doubt` has no `Why`. NS `save.go::Doubt` sends collect `{between, why, request_masked}` (NC card, mock `collect_doubt` reads `doubt.get("why")`) "after T1 with `route_doubt`". The plan reader must be the only one, and NS does not own gates.go. NS would have to send an empty `why` or write a second parser. Fix: `Why string`, `str(d["why"])`.

F4 (blocks merge) `gates.go::gatePlan`: an oversized `answer.md` is a problem on every route. Input: route `work_checked`, valid plan, a stray 1 MiB+1 `answer.md` -> a T1 problem. This is `plan_form`, so after the one return it is a dead end (A 2). On a non-plan-only route the spec reads no answer.md. Fix: give `checkPlan` the "oversized" fact and name it only where (5) applies. Row: work_checked + big answer.md -> pass.

F5 (blocks merge) `gates.go::gateCheck`: a plan with no `checks` gives no problems, so the gate passes. Input: plan.json `{}` (or rewritten later; every stage can write the project) and no `checks/` -> pass. The card's edge says "empty object -> a problem, never a pass". T3 runs only on a grouped route. Fix: zero checkers -> "`<plan>` names no checker in `checks`". Row: T3 with plan `{}` -> problem.

F6 (blocks merge) `gates.go::checkPlan` runs 84 lines (from `func checkPlan` to its closing brace), over the 60-line rule. Fix: move the route-place derivation (the `table[1:]` loop) to a helper, and the page checks (10), (12)-(14), (17) to another helper. Nesting is 3 at most, which is fine.

F7 (blocks merge, probe M1 survived) `gates_test.go::TestGates` has no gate-level row for route `answer` with `answer.md` present. Mutant `answer, _ = readRecord(...)` -> `_, _ = readRecord(...)` (the gate drops the answer) survived. Every answer-route T1 would then dead-end. Fix: row `{"T1 answer route, answer present", PlanForm, plan {"goal":"g","route":"answer","route_why":"w"} + answer.md "the answer"}, ""` (expected from: A 2 (5)).

F8 (fix this round, non-blocking) `gates.go::readRecord`: "`%s` is missing (%v)" embeds `*PathError`, so the text carries the absolute path ("open /.../rec/plan.json: no such file..."). B-11 says every path a gate names is relative. Fix: `errors.Is(err, fs.ErrNotExist)` -> "is missing"; else print only `PathError.Err`.

F9 (fix this round, non-blocking) commit 0cf253cb: `free agent: S8F; node: ...`. Common: "S8F ... carried whole in every code commit". The diff touches AR-1 (route words by place), but the commit does not name it. Fix: amend the message to quote S8F whole and name AR-1 and how it is kept. Checked for Cyrillic: 0 (positive control "Замер" -> 5).

F10 (the Lead's decisions; non-blocking for NG; owner Lead, failure_class spec)
a) T3 has two roads. The runner gates group by group (N4a "group n+1 launched only after group n's gate row"). So `Gates[check_form]` (all checkers) fails group 1 on a missing `checks/2.md`, and N4a must call `CheckFile` for a row that has `groups_max`. A grouped row bound to another predicate would then still be gated by `CheckFile`. Proposed: `Gate` takes the group `n` (0 = whole stage), so the runner always calls `Gates[row.Exit]`. Decide before N4a's dispatch, while NG has the only caller.
b) The gates read the record through `os.Open`. The confined bounded reader `local/store.go::Store.ReadBounded` exists, and the record lives under `s.Work`. Reusing it means the card's `Gate` signature takes the store or the `Record`. Reuse or keep, with its reason.
c) TESTING.md rule 2 refuses tables for unlisted pure functions. `free.checkPlan` and `free.checkKnowledge` are not listed (Q8 recommended the Lead lists `free.checkPlan`; checked at main HEAD and in the worktree, files identical). `TestGates` is a table over I/O. The file holds three tables and builds its world per row (37 TempDirs; 0.06 s). The card's `test:` line and owns force this layout. Proposed: list both functions, and fold `TestCheckKnowledge` into `TestCheckPlan` as rows with a `live` column.

## Seam and class notes
- N4a: pass `root` and `record` absolute, because a relative `record` is opened against the process cwd. `checkKnowledge` gets `live` and `indexEmpty` from the store. The missing "stale id" row is equivalent here to [KN-999] (the caller supplies `live`); the stale-ness belongs to N4a/NK. Leftover `check_form` "go on without" must not be gated by the all-checkers gate.
- NB: `Plan` gives checks[].Pages, ExecutorPages and Knowledge. `Risks` is a bool (non-empty), and the risks text is not kept. No NB slot reads it.

## Spot-checks
- Texts against `git show fd35e9c:...stages.py::gate_plan`: (2)-(16) are word for word, except that (5) names `answer.md` where the mock has `.task/answer.md`. Order (1)-(17) matches A 2. (8)'s route words come from the table.
- checkKnowledge texts and signature match part C NG and K11.
- Route words come from the table's place, not from names. M3 (`table[1:]` -> `table`) was killed by row "5 plan-only route, no answer", a valid assertion fail, not a compile error.
- Owns: the diff touches only gates.go, gates_test.go and testdata/gates/. LF endings (`file`: ASCII text, 0 CR).
- Builder report with `similar:`/`friction:` not attached; not checked.

## Trail
- Read: CLAUDE.md, .claude/agents/critic.md, nodes "Common", "R1", "NG", N4a/NS lines; plan A 1-3a; amend K11, part C NG/N4a/NS; forge/TESTING.md; gates.go, gates_test.go, testdata; stages.py at fd35e9c (gate_plan, gate_work, gate_final, gate_second, collect_doubt); paths.Rel; local/store.go::ReadBounded; data/assignments.yaml free_execute/free_final templates.
- `cd /home/user/wt/t-10378LOQ/factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/` -> `ok  	factory/tools/free	0.062s` (builder: 0.069s)
- scratch clone /tmp/claude-0/s/381213511738/scratchpad/t-10378LOQ-1 at 0cf253cb, `git status --porcelain` empty before and after
- M1 `--test TestGates --old 'answer, _ = readRecord("answer.md", name)' --new '_, _ = readRecord("answer.md", name)'` -> control: TestGates / mutant: TestGates / outcome: survived
- M2 `--test TestGates --old 'return p, in && err == nil &&' --new 'return p, err == nil &&'` -> outcome: invalid (`in` unused, compile)
- M3 `--test TestCheckPlan --old 'for _, st := range table[1:] {' --new 'for _, st := range table {'` -> `gates_test.go:86: 5 plan-only route, no answer: want "route answer needs the answer itself in `answer.md`", got ["route answer has no `checks`; ..."]` outcome: killed
- `go run` j.go (scratchpad t-10378LOQ-2): `filepath.Join("/repo/app", "/repo/app/out/a.png")` -> `/repo/app/repo/app/out/a.png`
