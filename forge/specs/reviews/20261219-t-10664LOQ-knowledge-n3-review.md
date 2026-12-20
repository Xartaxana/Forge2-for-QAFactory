# Review t-10664LOQ: knowledge N3 (L-509LOQ), build t-10663LOQ at 0b5fb0de

Spec: forge/specs/20261219-knowledge-answer-rows-draft.md (r3) node N3, plus the Lead's additions in scratchpad/pk-1/kn3.given.md (R2 `fromAnswer` via `Cited`). Diff: `git -C /home/user/wt/t-10663LOQ diff 196a2942..0b5fb0de`, 9 files, +200 -38.

## Verdict lines
- N3 behaviour 3 (save.go lists and owners): blocker -- the checker groups' blocks are one list stamped with the one CheckForm stage, and `owners` tells lists apart by stage id only, so groups 1 and 2 both write rows from one checker answer. Witness: finding 1.
- N3 behaviour 1 (plan.json `learned`, T1 debts, takeover skip): fit -- `readPlan` fills `Learned`/`LearnedOK`; the debts come before the store reads; `planLeft` writes them as `debt`; `left` counts both kinds in `know` order.
- N3 behaviour 2 (T3 ```learned block, `namedBlock`): fit -- `blockAccount` keeps its signature; absent block = none; unclosed or non-list block = the spec's debt text; probe 2 killed.
- N3 behaviour 4 (texts, golden.json): fit -- `part_answer`, `free_plan` and `free_final` read as the spec says. Grep `any other stage names` over factory/: 0 (base 196a2942: 1, the positive control).
- R2 `fromAnswer` via `Cited` (kn3.given.md): fit -- probe 1 killed; the gate now refuses `answer:<id>/99999999999999999999999` with the form text, as the writer does.
- tests (Q5): fit_with_fixes -- 3 probes: 2 killed, 1 survived (finding 2). The red-before lines are read. One row is a copy of an existing test (finding 5). The row that finding 1 needs is missing.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the `checks/%d.md` read loop exists twice now (finding 3). `namedBlock` is reused by T3 and by the saver (same reader, same verdict). The `learned` rows are checked by `knowledgeRowProblems` (reused). `factOf` is reused.
- CODE QUALITY: fit -- every new function is under 60 lines and 3 nesting levels (`save` is about 49 lines; `checkFacts` reaches 3 levels). `gofmt -l` prints nothing. I found no dead branch, lying name or unread result. `"group": 0` in `planLeft` equals the plan stage's k.
- one road: fit -- no language, project or case reaches a shared mechanism. The planner's list is `r.table[0]`, the convention that `ran()` and run.go (gate-row lookup) already use.
- factory node: fit -- project differs: n/a, package-internal; free agent: answered in spec section 1 and N3. Harness: nothing is read per harness.
- VARIETY: fit -- an unknown `learned` value (not a list, null, a bad row) is a debt at T1/T3 and refused row by row by the writer. Nothing blocks a stage, defaults silently or hands work to a person.
- architecture: fit_with_fixes -- the commit names none of section 1's invariants (finding 4). For "One artifact, one writer", finding 1 is the breach.
- mechanical layer: fit_with_fixes -- the spec DoD's `rows walk --pilot` tail is not attached (finding 6).
- class completeness: walked owners' list identity (save.go owners/answerOwners: `own`, `last` and `f.st.ID` comparisons, all by stage id); the readers of a closing file's knowledge list (state.go leftNotes through `blockAccount`, existingNotes, brief.go results, saveOnboard seam axis 13 unchanged as the spec says); the `leftover` literal users (droppedKnowledge only); the readers of the `checks/%d.md` path (brief.go, gates.go, save.go, state.go). The only sibling of finding 1 is `last` as a stage id in `owners`. It is fixed by the same change.
- failure_class: capability -- the hand-back's deviation "Ownership goes by stage id, so this equals per-group lists" is false. N1 item 2 asked each fact to carry its list's index, and this node is the first with two lists of one stage.
- probe: 3 runs through forge/tools/mutate_once.py --root /home/user/wt/t-10663LOQ, each with a green control. Killed 2, survived 1. Tree clean after.

## Findings
1. BLOCKS MERGE -- factory/tools/free/save.go:95-99 (one stamp for all checker files), save.go:135-146 `checkFacts`, save.go:185-212 `owners` (`own = owner[mine[i]].ID`, `case f.st.ID == own`), save.go:235 `answerOwners`. Surface: list identity in the owner rule. Input: route work_checked; q3 asked by the CheckForm stage; checks/1.md and checks/2.md each hold a ```learned row citing answer 3; save.json `knowledge: []`. Spec edge: "checker groups 1 and 2 both cite a checker's answer -> group 1's list". Output: both rows are written (`G1 stored: true, G2 stored: true, written rows: 2`). That is one answer's rows from two lists, the duplicate N1 removed (W-659LOQ). Fix: give `fact` its list index (N1 item 2: "each fact carries its list's index and stage id"). Stamp each checker file's rows as their own list in group order. Key `owner` and `last` by list index, so a group-2 row is an earlier list's unowned row (no row) and a last-list row is refused with the owner list's stage label. Add the probe below as a save_test.go row (it fails on 0b5fb0de). Neighbours walked: the same stage-id comparison for `last`; a rework executor citing a checker's answer (the asker pass gives the checker; unaffected); one checker's two rows from one answer (same list, both kept: N1 edge "two rules ... two rows").
2. fix before merge -- save_test.go (no row): mutant 3 (checker list moved before plan and work, save.go:98) survived TestCheckerAnswerRowOwned. The order matters only in the fallback pass of `answerOwners` ("the first list citing n"). No row covers the order across the new lists. Row: the planner asked q1 and wrote no `learned` row; the executor and checker 1 cite 1 -> the executor's row is written and the checker's is not. It can share the world of finding 1's row.
3. fix before merge -- save.go:136-137 repeats the loop and name of state.go:513 (`for k := range plan.Checks { readRecord(..., fmt.Sprintf("checks/%d.md", k+1)) }`). gates.go:552 and brief.go:256 build the same name. Fix: extend with one helper that reads checker file k (name plus readRecord), used by save.go and state.go at least. The diff should have reused or extended the existing loop rather than writing another.
4. fix before merge -- commit 0b5fb0de message: it names no invariant of spec section 1 (FACTORY 7, RULES "One artifact, one writer", Continuity "Every field read has a producer", "A fact with a reader function is read only through it", Universality "Closed variety lives in data"). The hand-back names none either. RULES "Changing the factory: each commit names these lines".
5. fix before merge -- run_test.go:1263-1276 `TestTakeoverAtALearnedAndDroppedGate` copies run_test.go:1238-1250 `TestTakeoverAtAKnowledgeOnlyGate` (same `takenOver` world, same kept loop, only the plan patch and the counts differ). The spec asked for "one row" in that test's world. Fold both into one table {patch, debt want, dropped want} (two `takenOver` worlds per row, as now). This is the same budget with no copied function.
6. fix before merge (request, not run by the critic) -- the spec N3 DoD has `go run ./cmd/factory rows walk --pilot`. The hand-back attaches a run of `rows` (exit 2, a usage error) and a run of `rows walk` without `--pilot` (exit 3, "W1 not built: knowledge-keys.yaml"), and no base run. Attach the `rows walk --pilot` tail on 0b5fb0de and on 196a2942.

## Seam and class notes
- `blockAccount` keeps its signature over `namedBlock`; state.go leftNotes is untouched. `leftover` gained a field; its one positional literal (droppedKnowledge) moved to keys. Each change is additive and local, and nothing is reordered.
- `left`'s PlanForm skip now counts `knowledge_dropped` + `debt` after the gate row. Debt rows after T1's gate row come only from `learned` (form problems dead-end), so the count is the written prefix of `know`.
- Outside this node and not a finding: `saveOnboard` does not read plan.json `learned` (spec axis 13, L-512LOQ). The NH node owns the dead final.
- Builder deviations: no testdata file (the `patched` stub serves; accepted as stated). T1 row as a new function (the existing table counts only `knowledge_dropped`, so the reason holds). Group 0 debt rows (equal to k). Merged checker blocks: wrong, finding 1.
- Battery (record-file), against plan.json `learned` and the ```learned block:
  - absent: none. Covered by every existing T3 row and by TestReadPlanLearned `{}`.
  - empty file: the block is absent. Same rows.
  - key absent: `{}`.
  - key null: `{"learned":null}` reads as none (F5b); a `null` block is a T3 debt, and the saver writes none (they agree).
  - wrong type: `"x"`, `{}` and the block `{}`.
  - very large: n/a, `readRecord`'s cap, unchanged reader.
  - duplicate key: n/a, one reader (`readPlan`, `namedBlock` last block; TestGates "T3 last block counts").
  - unknown extra key in a row: `knowledgeRowProblems`, unchanged.
  - out of range: the R2 row.
  - new key through an existing reader: the rows above.
  - Missed edge: the battery has no row for "two record files of one list kind" (finding 1). Proposed for forge/batteries.json: `record-file: the same key in two files of one stage (each its own list)`.

## Spot-checks
- Hand-back "the DoD's go test passes": reproduced (Trail).
- Hand-back DoD grep `doc\["learned"\]` = the two work.json readers: gates.go:505 and save.go:268. Positive control `doc\["knowledge"\]`: 4 hits in 3 files.
- R2 red-before: reproduced as probe 1 (old `fromAnswer` -> "want a source is a place, got []").
- "equals per-group lists": not reproduced; the probe contradicts it (finding 1).
- Cyrillic in the diff and the commit message: 0 by python `[\u0400-\u04FF]` (positive control `абв`: 3). CRLF: 0 in the diff and 0 at base.
- Universality scanner: "not judged here: python 3.13, basis 3.12" -- CI's. The branch is not pushed (`git ls-remote --heads origin w/t-10663LOQ` empty), so there is no CI run to read. The Lead runs the four Go CI jobs.

## Trail
- Read: crkn3.brief.md, kn3.given.md, kn3.handback.md; spec sections 0-3 and N1/N3; the diff of gates.go, run.go, save.go, knowledge.go, assignments.yaml and the three test files; save.go:20-330; run.go:525-560 and 680-810; run_test.go:460-493 and 1236-1276.
- Probe witness, in the scratch copy /tmp/claude-0/s/381213511738/scratchpad/t-10664LOQ-1/factory, file tools/free/probe_crit_test.go `TestProbeTwoCheckerGroupsOneAnswer`: `G1 stored: true, G2 stored: true, written rows: 2` / `group 2's row citing answer 3 written beside group 1's` / FAIL. In the same run TestCheckerAnswerRowOwned PASS (control).
- Probe 1, knowledge.go `fromAnswer` back to `answerRe.MatchString`, TestGates: control pass; mutant `T4 overflowed answer number refused (R2): want "a source is a place", got []`; outcome: killed.
- Probe 2, gates.go `namedBlock` unclosed `return nil, true` -> `return nil, false`, TestGates: control pass; mutant `T3 learned block unclosed: want "ends with a ``` line", got []`; outcome: killed.
- Probe 3, save.go `facts = append(facts, more...)` after `stamp(more, check)` -> `append(more, facts...)`, TestCheckerAnswerRowOwned: control pass; outcome: survived.
- `git status --porcelain` in /home/user/wt/t-10663LOQ: empty before probe 1 and after probe 3.
- DoD, after the last run: `ok factory/tools/free 48.111s` / `ok factory/tools/knowledge 0.444s` / `ok factory/tools/rows 0.532s`.
