# Re-review 2 t-10378LOQ -- NG fix round 2 (diff 72ede617..6a4ff038, w/t-10378LOQ)

verdict: fit -- 0 blocking findings; N1-N4 fixed; the fix introduced no defect
tier: fit -- the round ran on the Lead's model; this gate uses the same standard as a builder diff. The earlier blocker (N1, failure_class capability) is closed
N1: fixed -- `gates.go::gateCheck` returns "names %d checkers, not %d" when `n < 0 || n > len(pl.Checks)`; `gates_test.go::TestGateNumberAbsoluteWhy` walks n = -1, 0, 1, 2, 3
N2: fixed -- `gates.go::readPlan::mustList` treats `v != nil`, so a JSON null counts as absent; `gates_test.go::TestGates` has the row "T1 null lists read as absent (the mock's 'or []')"
N3: fixed -- `gates.go::gatePlan` passes `readRecord`'s own problem as `answerBig string` and `gates.go::checkPlan` appends it as given; the `TestGates` row "T1 answer route, oversized answer" now wants "`rec/answer.md` is larger"
N4: fixed -- `gates_test.go::TestGateNumberAbsoluteWhy::write` calls t.Fatal on each write error; `gates_test.go::project` now checks its fixture read and each delete (same class)
VARIETY: fit -- every n value either reads a checker file or is a problem (walk below)
tests: fit -- probe M1 killed; every new row names where its expected value comes from (review N1-N4, the mock's `or []`)
one road: fit -- T3 still has one door, `Gates[check_form]` with n; the diff adds no branch on a language, project or route word
factory node: fit -- commit 6a4ff038 carries `project differs: n/a -- package-internal` and `free agent: n/a -- a fix inside the gate's input checks`. The node-level answer stays with the NG commit, and N5 is still owed there (Seam notes)
architecture: fit -- the commit names the invariants it keeps (gate boundary; "never a pass on an unknown", RULES Continuity between stages). The `checkPlan` signature changed, and its only callers are `gatePlan` and `TestCheckPlan` (grep `checkPlan(`). No producer was removed
DUPLICATION AND CONSISTENCY: fit -- none found: grep `os.WriteFile|os.MkdirAll|write :=` over the package tests. `write` is the only mid-test writer, and `project` builds the tree before the test (control: 4 hits in `project`). The N3 text now comes from the one problem builder, `readRecord`
CODE QUALITY: fit -- the changed functions stay under 60 lines and 3 levels of nesting. `answerBig` is now a string, but the name is not misleading: it is non-empty exactly when the answer is too big (its doc comment says so). `append` without `add` keeps a `%` in a path from being run through Sprintf
class completeness: surface "the gate's n argument" walked by magnitude: -1, 0, each checker (1, 2), above the count (3), plus the zero-checker plan for any n. Surface "a JSON null in a list field" walked over actions, actions[].pages, checks and executor_pages. Surface "an unchecked fixture I/O in the test" walked over `project` (ReadFile, Remove, WriteFile) and `TestGateNumberAbsoluteWhy` (3 writes). `os.MkdirAll` stays unchecked, but its failure surfaces as the checked WriteFile that follows, so it is not a finding
probe: 1 run via forge/tools/mutate_once.py --root on the new scratch clone t-10378LOQ-5 at 6a4ff038 (status was 0 lines before and after; the control ran green): M1 killed

## Findings
None blocking and none to fix in this round.

## VARIETY walk (`gates.go::gateCheck`, at 6a4ff038)
- If `plan.json` is missing, unreadable or not an object, `readPlan`'s problem is returned whatever n is.
- `len(pl.Checks) == 0`, which covers absent checks, `"checks": null` (now absent) and `[]`: "names no checker". This is checked before n, so it holds for every n, -1 included.
- n < 0: "names 2 checkers, not -1" (traced, and asserted by the row and by M1).
- n = 0: every k is read, so a missing 2.md is a problem (row).
- 1 <= n <= count: only checks/n.md is read (rows n=1 pass and n=2 missing).
- n > count: "not 3" (row).
- Non-object entries such as `"checks":["x"]` still count, because `readPlan` appends a Check per element. The count therefore matches the list, and checks/1.md is read.
- No n value passes without reading a checker file.

## Seam and class notes
- N4a: no non-test caller of `Gates[` exists yet (grep over factory/: 4 hits, all in gates.go comments and gates_test.go). The ruling-(a) contract stated earlier still stands: the runner calls `Gates[row.Exit](root, record, n, ...)` with n = 0 or the group's k. N4a's own row should cover a k outside 1..count, since the gate now refuses it.
- N5 from re-review 1 is not part of this diff. Commit 72ede617 still quotes part B's S8F text. That N5 fix still belongs in the NX squash message, which is the Lead's squash.
- Kept from before, not introduced here: `gatePlan` drops `readRecord`'s non-big problems for answer.md (unreadable, symlink). On an answer route they become "needs the answer itself in `answer.md`", which is a problem, not a pass.

## Spot-checks
- Old-text discrimination (N3): the old string "`answer.md` is larger" does not contain the new wanted text "`rec/answer.md` is larger", so the row would have failed on the old code.
- Hygiene: 0 CR in gates.go and gates_test.go; the diff touches only those two files; the commit message has no Cyrillic (python count 0 of 757 letters).

## Trail
- Read: CLAUDE.md, .claude/agents/critic.md, re-review 1, factory/RULES.md (Universality lines), commit 6a4ff038 message and diff, gates.go `readRecord`, `readPlan`, `gatePlan`, `gateCheck`.
- `cd /home/user/wt/t-10378LOQ/factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/` -> `ok  	factory/tools/free	0.081s`
- clone: `git clone -q -b w/t-10378LOQ /home/user/wt/t-10378LOQ t-10378LOQ-5` -> 6a4ff038, status 0 lines
- M1 `--target factory/tools/free/gates.go --old 'if n < 0 || n > len(pl.Checks) {' --new 'if n > len(pl.Checks) {' --package tools/free --test TestGateNumberAbsoluteWhy` -> control PASS; mutant `gates_test.go:217: n=-1 with 2.md missing: want "names 2 checkers, not -1", got []`; outcome: killed; status after: 0 lines
- grep `Gates\[` over factory/*.go: only gates.go:30 (comment) outside tests
