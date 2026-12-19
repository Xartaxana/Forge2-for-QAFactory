# Re-review t-10378LOQ -- NG fix round 1 (diff 0cf253cb..72ede617, w/t-10378LOQ)

verdict: blocker -- 1 blocking finding (N1, a defect the fix introduced); failure_class: capability
F1-F9: fit -- all nine fixed (table below); F2's fix over-reaches on JSON null (N2, my F2 text caused it)
Lead's rulings (a)-(c): fit -- every Gate takes n and CheckFile is gone; readRecord goes through ReadBounded; checkPlan is split and keeps its order
Plan.Malformed: fit -- it is needed and is not a second road (see Spot-checks)
tests: fit_with_fixes -- M1b killed, M2 killed, M1 invalid; N1 has no row; N4
one road: fit -- T3 has one door, `Gates[check_form]` with n, and `CheckFile` is removed; no stage id or route word in code
factory node: fit_with_fixes -- `project differs:` and `free agent:` are carried, but the S8F quote is part B's text, which part C section 1 replaces (N5)
VARIETY: blocker -- N1: an unexpected n gives a T3 pass with nothing read
architecture: fit -- AR-1 is named in the commit and kept (`routeSets` tells words by place); F3 gives NS `save.go::Doubt` the `why` it sends to collect from the one reader
DUPLICATION AND CONSISTENCY: fit -- `local.Store.ReadBounded` is reused. none found: grep `os\.(Open|ReadFile|Stat)|io\.ReadAll|ReadBounded` over gates.go shows only `isFile`/evidence `os.Stat` on project paths, outside the record (control: store.go 3 hits). N3 is a text inconsistency
CODE QUALITY: fit -- `checkPlan` now spans 55 lines (func to brace); `routeSets`, `checkerProblems` and `doubtProblems` are each under 40 lines; nesting is at most 3
class completeness: surface "the gate's n argument" walked by magnitude: -1 passes (N1), 0 reads all, 1 reads one, 3 > count is a problem. Surface "a plan field present with the wrong JSON type" walked over actions, actions[].pages, checks, checks[].pages, executor_pages, knowledge and route_doubt.between, with values string, null and absent; null is refused (N2). Surface "a record file through the store" walked: missing, oversized, empty, symlink (now refused as "cannot be read (work path requires ordinary directories and a regular file)", the store's one rule, safe; noted, not a finding)
probe: 3 runs via forge/tools/mutate_once.py --root on the new scratch clone t-10378LOQ-3 at 72ede617 (status was empty before and after; the control ran green in each run): M1 invalid (compile), M1b killed, M2 killed

## F1-F9
- F1 fixed -- `gates.go::under` takes an absolute path as given; `gates_test.go::TestGateNumberAbsoluteWhy` covers absolute T2 evidence and an absolute T4 answer
- F2 fixed -- `gates.go::readPlan` (`mustList`, `Plan.Malformed`) feeds `gates.go::checkPlan`; there are three `TestGates` rows; see N2
- F3 fixed -- `gates.go::Doubt.Why` is read in `readPlan`; there is a row
- F4 fixed -- `gates.go::checkPlan` names `answerBig` only on a plan-only route; row "T1 stray oversized answer.md on a work route"
- F5 fixed -- `gates.go::gateCheck` reports zero checkers as a problem; row "T3 plan names no checker"
- F6 fixed -- `gates.go::checkPlan` is 55 lines, with helpers `routeSets`, `checkerProblems`, `doubtProblems`
- F7 fixed -- `gates_test.go::TestGates` row "T1 answer route, answer present"; the M1b re-probe was killed
- F8 fixed -- `gates.go::readRecord` uses `errors.Is(fs.ErrNotExist)` and `PathError.Err`, and names the file relative to the project root; `TestGates` asserts no problem names the temp dir (B-11)
- F9 fixed -- the commit names AR-1 and quotes S8F whole; but the quote is stale (N5)

## Findings

N1 (blocks merge; introduced by ruling (a)) `gates.go::gateCheck`: when n is negative, no k matches `n == 0 || n == k+1`, so `out` stays empty and T3 passes without reading a checker file. Witness (scratch module t-10378LOQ-4 importing the clone): plan with 2 checkers, no `checks/` -> `T3 n=-1: []`, `n=0: [1.md missing, 2.md missing]`, `n=3: ["`rec/plan.json` names 2 checkers, not 3"]`. If the runner has a bug, a check group passes with no checker run, and that is the independent check the road is measured on. Fix: `if n < 0 || n > len(pl.Checks)` -> the same "names %d checkers, not %d" problem. Row: n = -1 -> problem.

N2 (fix this round, non-blocking) `gates.go::readPlan::mustList`: a JSON `null` counts as present and not a list. Witness: `{"actions":[{"id":"a1","pages":null}],"checks":null,"executor_pages":null}` on route work -> three "must be a list" problems. The mock reads `plan.get(...) or []` and passes this plan. A null carries no page, so nothing unknown passes, and refusing it only costs the planner its one return. My F2 text ("a present non-list") caused this. Fix: `has && v != nil && !isList`. None of the measured plans has a null (grep `null` over scratchpad `plan-u3-*.json`: 0 files; control `"checks"`: 3 per file).

N3 (non-blocking) `gates.go::checkPlan`: the oversize text is now "`answer.md` is larger than 1 MiB". Before this diff it read `rec/answer.md`, and every other gate text names the file from the project root. `readRecord`'s own problem string, which carries that path, is thrown away. Fix: pass that string to `checkPlan` instead of the bool.

N4 (non-blocking) `gates_test.go::TestGateNumberAbsoluteWhy`: the `os.WriteFile` errors are not checked. If a write fails, the fixture's relative paths stay in place and the absolute-path rows pass without testing F1. Fix: `t.Fatal` on the error.

N5 (fix before the NX squash, non-blocking for NG) commit 72ede617 `free agent:` quotes part B's S8F word for word (it matches the nodes S8F line). Part C section 1 says its A 8 text replaces B's S8F quote where they differ, and the S8F line in the nodes file itself defers to it. Two clauses differ: "Without launch (all hosts today)" should be "Without a confirmed launch", and "above 5x in cost, no gain claimed" should be "above 5x in cost, accepted by W-614LOQ with one checker". So the commit text must change. It must not land on main as it is: either amend it in the N1 round or write the part C text in the NX squash message.

## Seam and class notes
- N4a: the nodes card NG `build:` still reads `func(project root, record dir, index, table)`. Ruling (a) adds n: 0 = all checkers, k = group k. The card text is the Lead's. Proposed: N4a's dispatch quotes ruling (a), so the runner calls `Gates[row.Exit](root, record, n, ...)` for every row. Pass `record` as an absolute path: `Store{Work: record}` runs `Lstat` against the cwd.
- NS/NB read `Plan`. `Doubt.Why` is new and `Malformed` is extra; nothing was removed.

## Spot-checks
- Plan.Malformed: one writer (`readPlan`) and one reader (`checkPlan`). That keeps `checkPlan` pure while the shape facts come from the one parser. `gateCheck` ignores it and on `"checks":"x"` reports "names no checker", which agrees. `Plan` comes only from the unexported `readPlan`, so exporting the field opens no outside road.
- Ruling (c): the problem order (2)-(17) is the same as at 0cf253cb. The only additions are `Malformed` (after (7)) and the (5) switch. `add` appends to the same `out` the helpers append to. `TestCheckPlan` rows are unchanged and green.
- CheckFile: grep over factory/ and forge/ finds it only in the earlier review (3 hits, which is the positive control).
- LF endings (0 CR in either file); owns: only gates.go and gates_test.go are touched.
- Ratchets: not read; there is no branch CI run.

## Trail
- Read: CLAUDE.md, .claude/agents/critic.md, the earlier review, the fix diff, the commit message, `local/store.go` (`access`, `validate`, `ordinaryPath`, `ReadBounded`), nodes S8F and NG lines, part C section 1 (A 8 line, revision r3 seams), `stages.py` at fd35e9c `gate_plan`/`collect_doubt`.
- `cd /home/user/wt/t-10378LOQ/factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/` -> `ok  	factory/tools/free	0.070s`
- clone: `git clone -b w/t-10378LOQ` -> scratchpad/t-10378LOQ-3 at 72ede617, status 0 lines
- M1 `--test TestGates --old 'return checkPlan(pl, answer, big, index, table)' --new '...(pl, nil, big, ...)'` -> `declared and not used: answer`, outcome: invalid
- M1b `--test TestGates --old 'readRecord(root, record, "answer.md")' --new '..."answer.txt")'` -> "T1 answer route, answer present: want "", got [route answer needs the answer itself...]", outcome: killed
- M2 `--test TestGateNumberAbsoluteWhy --old 'if n == 0 || n == k+1 {' --new 'if true {'` -> "n=1 with 2.md missing: [`rec/checks/2.md` is missing]", outcome: killed
- witness `go run .` in scratchpad/t-10378LOQ-4 (replace factory => clone): output quoted in N1, N2 and the symlink note
