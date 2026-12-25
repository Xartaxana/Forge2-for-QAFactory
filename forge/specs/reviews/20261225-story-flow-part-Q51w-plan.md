# Plan review: story flow, node 5, ruling Q51 as a warning (t-11084JOR)

Reviewed: `forge/specs/20261225-story-flow-part-Q51w.md` at 976a0c70, against `origin/w/story-flow-q51` at 4d33942c with part T r1 (section N2-b) applied in the mind and, for the claims below, in a scratch copy.

verdict: blocker -- the direction is right, but "no further code" (sections 1 and 2) is false in three places: the lines are dropped before they warn, a taken report is returned again, and one path still makes a line a dead end
failure_class: spec
blocking fixes: 1, 2, 3, 4, 5. Not blocking: 6 to 9. No fork needs the owner; fix 5 is the Lead's choice.

## Verdict lines

- fit to the owner's word and D-129CWD: point 1 blocker (fixes 1 to 3, 5); point 2 fit (fix 4 for its words); point 3 fit; point 4 fit_with_fixes (fix 3)
- silent points (Q2): blocker -- an answer turn, `retry`, a ceiling (fixes 2, 5)
- seams (Q3): fit_with_fixes -- `run.go` is shared with part T; node 5 goes in after it. `story_rows.go` joins the owns
- class completeness (Q4): walked: every exit of `gate`, `left`, `overGate`, `giveBack`; retry, answer turn, cut, ceiling, damaged record, both modes; siblings: part T's account debt (fixes 2 and 3 cover it too), the free route (unchanged)
- duplication (Q6): none found: `leftover`, `debt`, `left`, `overGate` are reused; grep `leftover{` and `"kind": "debt"` over `tools/free` shows no second story writer
- code quality (Q7): fit -- the fix code keeps `gate`, `overGate`, `exitProblems` at 38, 35 and 44 lines
- hygiene (Q8), ratchet rows (Q9): none in a plan
- architecture and VARIETY (Q10): fit_with_fixes -- no block on an unknown; the AR ids and the variety walk are not named (fix 9)
- role judgment in code (Q11): fit -- nothing reads the answer's text
- one road (Q12): fit -- no language, project or case is named; story and free route end alike
- factory node: fit_with_fixes -- `project differs` and `free agent` are answered; the harness answer is missing (fix 9)
- otherwise: list question answered -> fix 2; retry -> fix 2; package updated in a cut -> fix 3; ceiling full -> fix 5; group led, its check withdrawn as well -> fix 4
- tests (Q5): fit_with_fixes -- fixes 6 and 7
- replacement texts: 1, 2, 3, 4, 5, 6, 7, 9 re-read; not re-read: none
- probe: none -- a plan gate

## Findings and fixes

**1. blocking. Spec section 2, N5-a: the report's branch throws the leftovers away.** `exitProblems` ends the report in its own branch, `run.go:546-549`: `if pred == pagescheck.SaveForm { ... return append(form, wordProblems(...)...), nil, serr }`. Part T r1 changes only the branch `pred != pagescheck.PlanForm`. So lines appended to `know` at the report vanish: no return, no debt, `done` in silence. Replace "With no further code" in N5-a and enter:

> `exitProblems`: the branch `pred == pagescheck.SaveForm` returns `know` in place of `nil`. The call is one helper of `story_gate.go`, placed after `targetGate`'s, inside `if st.Story != nil`; its lines are appended to `know`:

```go
// groupDebts are the lines of groupsLeft at the last led stage: each is given back once, then stands as a debt.
func (r *runner) groupDebts(st leadStage) (know []leftover, err error) {
	if st.ID != r.led[len(r.led)-1].ID {
		return nil, nil
	}
	lines, err := r.groupsLeft()
	for _, line := range lines {
		know = append(know, leftover{problem: line, debt: true})
	}
	return know, err
}
```

**2. blocking. Section 2, "What then happens", and section 4: the report is returned a second time.** `r.returned` is false again after an answered list (`ask.go::takerOf`) and after `retry` (`leadStory` hands with `returned` false). Run as the spec reads:
- live, a line standing, `questions_open` in `save.json`: `gate_return`, `waiting`, the person answers, `gate_return` again, then taken;
- live, a form problem beside the line, `dead_end`, `retry`, the verdict written: `gate_return` again.

D-129CWD point 1 says the report sent again is taken. In `gate`, replace the block `if all := texts(form, know); len(all) > 0 && !r.returned { return r.giveBack(st, k, all) }` by:

```go
	owed, err := r.owesReturn(st, k, form, know)
	if err != nil {
		return err
	}
	if owed {
		return r.giveBack(st, k, texts(form, know))
	}
```

and in `story_gate.go`:

```go
// owesReturn: the gate's one return is still to be given. In a story a debt an earlier brief of this stage and group was given
// back for is not given back again after a retry or an answer: sent again, the step is taken.
func (r *runner) owesReturn(st leadStage, k int, form []string, know []leftover) (bool, error) {
	if r.returned || st.Story == nil || len(form) > 0 {
		return !r.returned && len(form)+len(know) > 0, nil
	}
	rs, err := readRows(r.s, r.rec)
	var said []string
	for _, row := range rs[:max(0, lastKind(rs, "stage_start"))] { // a return no brief carried yet is still owed
		if kindOf(row) == "gate_return" && row["stage"] == st.ID && num(row, "group") == k {
			was, _ := strs(row["problems"])
			said = append(said, was...)
		}
	}
	return slices.ContainsFunc(know, func(l leftover) bool { return !slices.Contains(said, l.problem) }), err
}
```

A line that is new after an answer or a retry is still returned once. A fresh agent after `retry` meets an old line through `factory exit check`, which its brief orders. This also serves part T's account debt.

**3. blocking. Section 2, the invariant "a line is never in `form`", and point 4.** Two faults, one cause: the gate row does not say that its problems are debts.
- After a cut between the gate row and the debts, `overGate` computes the lines again and `split` puts every recorded text it does not find into `form`. If the words differ (the package was updated between the two calls, or the record was mended by hand), the line becomes a dead end. Run: the same rows with other words after "way out:" gave `dead_end` in live and `stopped` in comparison.
- `story_rows.go::exit` writes the record's `exits` row with `verdict` `stopped` for a report that was taken and a story that is `done`. The schema already has the word `went_on`.

Enter in section 2, with `factory/tools/free/story_rows.go` added to the owns, and take back "no new field" in the point 4 row:

> The gate row of a story passed with debts alone carries `"went_on": true`. `overGate` then writes the debts from the row's own words and computes nothing again; `story_rows.go::exit` writes the verdict `went_on`. A free request's rows keep every byte. Part S2's "`went_on` is written only from N7 on" is amended for this case.

```go
// gateRow is the gate's row; `went_on` marks a story's gate that is passed with debts alone, for overGate and the record's exits.
func gateRow(st leadStage, k int, form []string, know []leftover) Row {
	row := Row{"kind": "gate", "stage": st.ID, "group": k, "problems": texts(form, know)}
	if st.Story != nil && len(form) == 0 && len(know) > 0 {
		row["went_on"] = true
	}
	return row
}

// wentOn are the debts a `went_on` gate row holds, in its own words; nil for any other row.
func wentOn(gate Row) (know []leftover) {
	if problems, read := strs(gate["problems"]); read && gate["went_on"] == true {
		for _, problem := range problems {
			know = append(know, leftover{problem: problem, debt: true})
		}
	}
	return know
}
```

In `gate`: `if err = appendRow(r.s, r.rec, gateRow(st, k, form, know)); err != nil {`. In `overGate` the line `var know []leftover` becomes the first four lines below; part T's condition follows as the `else if`:

```go
	know := wentOn(rs[g])
	if know != nil {
		form = nil
	} else if unread := !read && (!has || raw != nil); unread || (pred == pagescheck.PlanForm || st.Story != nil) && len(form) > 0 {
```

In `exit`, after `verdict = "met"`: `} else if gate["went_on"] == true { verdict = "went_on" }`.

**4. blocking. N5-b: two false sentences.** "Then end again: the report is taken as it stands" is false when a form problem stands beside the line (dead end), and `factory exit check` prints it before the first end, which is returned. "A check that no longer holds you can withdraw" is no way out for a group that was led: the existing case "stale with its check" keeps its line with the check withdrawn, so a step could withdraw a check for nothing. The constant becomes:

> `wayOut` + "this step cannot write that group's row. Name the group and what it lacks in the answer among what is not proven, and claim nothing in the verdict that rests on it. If nobody led the group and its check no longer holds, withdraw the check (factory record stale) and this line goes. This line gives the report back once; it does not hold the report a second time"

**5. blocking (the edge is silent and one invariant is false). Section 4, "comparison mode": "a run of the pass is not stopped by a warning".** The return costs one hand-out, and `hand` looks at the ceilings first. Run with `stages=7` and the report as the seventh hand-out: comparison ends `stopped`, live asks the ceiling's question, both with the report already written; with no line the story was `done`. Recommended: accept it, since any return on either route meets the same ceiling and its `why` names the ceiling, not the line. Add the row, and end the comparison row's invariant with "; a ceiling still can":

> | the return meets a full ceiling | the ceiling's own stop, as for any return: a question in live (`go_on` hands the report once more, then it is taken), `stopped` in comparison | the reason is the ceiling, never the line |

Alternative: take the report without the return when a ceiling is full (about 8 lines, a second reader of the ceilings).

**6. not blocking. Tests that cannot hold or prove less than they say (section 3).**
- N5-2 "no `debt` row" is red as written: a clean story in this fixture has one (no version control, stage `sources`; `TestStoryRoute` counts 1). Say in N5-1, N5-2 and N5-7 "`debt` rows with `stage` `report`".
- N5-2 gives the row back by a direct store call no real step can make (a record verb writes into the step in flight). Use input D instead: the report withdraws `CHK-3` after the return. That also keeps the door that the dropped `retry` tail of N5-4 proved.
- N5-3 says comparison and sets `night`. Use `inMode(t, rec, "comparison")`.
- N5-6: `gate_return` stays 1 in all after `retry` (fix 2).
- N5-7: alter the words after "way out:" in the gate row, so the case fails without fix 3.

**7. not blocking. Edges with no test.** Add to N5-1's table: a live report with one entry in `questions_open`, answered (one `gate_return`, `done`, the debt row). Add to N5-1's assertions: the last `exits` row says `went_on`. A line at the report is reached by every case of N5-1, so fix 1 is held. No test is needed for the unread record (`TestStoryRoute` damages it at `report`) or for the ceiling. Nothing in section 3 is unneeded; if rows must go, weakest first: the `status` line in N5-1, then the second of the two N5-4 debt cases.

**8. not blocking. Section 5, estimate.** With fixes 1 to 3 about 45 code lines, not 10; tests about 35 more. The branch over `main` adds 4338 code and 3840 test lines (net, `git diff --numstat`, part T not counted), so the table fits.

**9. not blocking. Section 6, missing answers.** Add:

> Harness: nothing here reads a harness; rows, record and the printed line are the same on one no package file names. Variety walk: axis 11 (groups): any group word is kept as written; the other axes are untouched. Invariants: AR-9 (the line names a door the step has), AR-25 (the report has a move in every state), AR-27 (the debt is reported by name). The change overrides the invariant of seams Q51 ("a story does not reach `done` while ...") by W-818CWD; the comments that cite Q51 say so.

## Answers to the four questions

1. **Can a line still end a story?** As the spec reads, yes: through `overGate` with changed words (fix 3) and through a ceiling met by the return (fix 5). With fix 3 only the ceiling is left. A plain second end, both modes, is `done`.
2. **"No further code"?** False: fixes 1, 2, 3. The rest of the road holds: `left` writes one row per line, `endNotes` prints it in the end print and in `free status`, also while the list waits (`gateFinds`). `judgedAgain` hides no line of a finished story. Part T's `left` and `overGate` need no other change; its unchanged-words cut is right as it is.
3. **Point 2.** Met with no sentence in the brief: the report's text already orders "not proven with its reason", so the place exists; the return's line and `factory exit check` name the group at the moment of writing. `factory/data/assignments.yaml` stays unchanged.
4. **Tests.** Fixes 6 and 7.

## Edges

| edge | mark |
|---|---|
| no line | decided right |
| line at the first end only | decided right (its test: fix 6) |
| line at both ends | decided right in intent, wrong in code (fix 1) |
| many lines | decided right, one row each |
| form problem beside a line, twice | decided right; after `retry` wrong (fix 2) |
| unreadable record in `groupsLeft` | decided right: `openStory` refuses first, with a door |
| no grouped stage; free request | decided right |
| comparison mode | right at the second end; the invariant is false at a ceiling (fix 5) |
| `next` cut between gate row and debts | right with unchanged words, wrong else (fix 3) |
| answered list; `retry` with an old line | silent (fix 2) |
| debts in status and end print | decided right |
| part T's `left` and `overGate` carry it alone | decided wrong (fixes 1, 3) |

Siblings: free final's debt, unchanged; part T's account debt, gains fixes 2 and 3; seams R1, a form problem of the report is a dead end, unchanged.

## Spot-checks

- "A line at the second end leaves the story `done`": reproduced, live and comparison, once fix 1 is in.
- "`debt` rows reach the prints": reproduced: `debt: test report: tests a: ... findings (withdrawn: FND-1)`.
- The record cannot change by a command between the gate row and the debts: `StepOf` refuses with no step in flight; hence only a package update or a hand edit reaches fix 3.
- Dashboard: `factory.go::row` shows a debt already held by its gate once; the key `went_on` disturbs no reader (grep `"problems"\]` over `factory/tools`: 6 readers, all by key).

## Trail

- Read: the spec, its readers list, the Lead's decisions, `factory/RULES.md` by its choice, node and door lines; part T head and N2; seams R1, Q51 to Q63; on 4d33942c: `story_gate.go`, `story_end_test.go`, `story.go`, `story_rows.go`, `run.go`, and the parts of `next.go`, `ask.go`, `ceiling.go`, `state.go`, `changes.go`, `gates.go`, `assignments.yaml` that a line passes through. The frame plan was searched, not read whole.
- Ran, in a `git archive` copy in the scratchpad (repository and `/home/user/wt` untouched): part T's `left`, `overGate` and the plan-form branch plus fixes 1 to 3, over five worlds (plain, answered list, form problem and retry, cut with other words, ceiling) in two modes. With the fixes: one `gate_return` in all ten, `done` in all but comparison with a form problem and comparison at the ceiling. With fixes 2 and 3 switched off: the faults quoted above. The input of the changed code: a debt alone, form alone, both, neither.
- `go test .` of `tools/free` there: red only in the five cases of `TestStoryEndReadsEveryGroup` and `TestStoryEndAfterAChangeAtReds` the spec rewrites. `go vet` clean. Part T's `targetGate` was not in the copy: how its lines meet fix 2 is read, not run. The text of fix 4 was not run.
