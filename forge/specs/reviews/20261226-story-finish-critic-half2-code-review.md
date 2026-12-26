# Code review: the story's critic, second half (t-11117PEF, node N8, L-335JGZ)

Reviewed: `git diff 93702497..0ac2cef6`, against `forge/specs/20261226-story-finish-critic-spec.md`.

whole diff: blocker -- F1: after an answer turn and a gate return, the report's critic is told to take the person's answers in and rewrite the report. One small branch fixes it. The step itself holds in every other walk.
failure_class: spec (silent on what a critic's brief says of the list; the builder named the case as untested)

A tested patch with all code and test fixes is at `/tmp/claude-0/s/673870711827/scratchpad/t-11117PEF-critic-1/fix.patch` (`git apply` on 0ac2cef6). With it, `go test ./tools/free` is ok (45.4 s) and `gofmt` is clean. The same tests on the old code fail in TestCriticSilent and TestCriticAtReport.

## Findings

**F1 (blocks). A critic is told to do the performer's work.** `run.go::listPart`.
- Input: the report has `questions_open`, the person answers the list, and the answer turn leaves `save.json` with no `answers`. The gate returns the report, the performer repairs it, and the critic is handed (probe P1, `briefs/12-report.md`, `critic:1`).
- Wrong output: that critic's brief ends with `part_answer` and `part_answer_list`: "You did the work, so you take the answers in ... Bring the report, the list of questions and the verdict in line ... Write in the record file". `part_critic` says "change nothing else". `MayWrite` does not guard files, so the critic may rewrite the report it then calls `independent` (against 1.2).
- The critic loses nothing without the part: it reads every section, and the replies stand in `questions`.
- Fix, one branch, first statement of `listPart`:
```go
	if r.critic > 0 { // the replies stand in the record it reads; the performer takes them in
		return "", nil, nil
	}
```
- `takenProblems` also calls `listPart`, but at the gate, where `r.critic` is 0. `withWords` stays: a `go_on` word binds the critic too.

**F2 (does not block; same round). An open finding of the report's critic is lost after a dead end and a retry.** `story_critic.go::namedAtEnd`.
- Input: the critic leaves `open`, the fix round breaks `save.json`, the one return fails, dead end, `retry`; the new critic leaves only a note (probe P2).
- Wrong output: `state: done`, `report: independent 0`, and no line on the finding. The filter `f.Seq > rd.first` starts anew at the retry. This follows the words of spec 4.4 but breaks 1.1 ("What is unsettled travels") and E11.
- Fix: OLD `if f.Stage == st.ID && f.Seq > rd.first {` followed by `line :=`; NEW `if f.Stage == st.ID {`. The filter in `readingOf` stays, so an older mark still opens no round.
- Accepted effect: an older performer's own mark at `report` is named too, which is the safe direction.
- Spec 4.4, `left`: OLD "one debt leftover per unsettled finding of this stage above the first critic's `seq`"; NEW "one debt leftover per unsettled finding of this stage, one left before a retry included".

**F3 (does not block; needs a small new branch). A silent critic is handed the same brief, byte for byte.** `story_critic.go::handCritic`.
- Probe P4: the two briefs are equal. The door says to send the file to the same subagent, which "reads only what stands at the file's end that it has not seen"; nothing there is new.
- A fresh worker is not told that a `tests` critic before it may have been cut in the middle of a probe, with a broken test still in place. The sibling `handCut` appends `part_cut` for this.
- Fix: append `part_cut` when `r.cut`. To pay for it, one helper replaces the repeated "shared part, error, append" in both hand-outs. Whole new text:
```go
func (r *runner) handCritic(st leadStage, k int, rd reading) error {
	r.critic = rd.rounds + 1
	text, err := r.brief(st, k)
	if err == nil && r.critic > 1 && len(rd.open) > 0 { // with no finding to name, "read only these" would leave the rewrite unread
		text, err = r.withPart(text, "critic_again", map[string]string{"ids": idsOf(rd.open), "seq": strconv.Itoa(rd.before)})
	}
	if err == nil && r.cut {
		text, err = r.withPart(text, "part_cut", map[string]string{"task": r.rec.Rel})
	}
	if err != nil {
		return err
	}
	return r.hand(st, k, 1, text, false)
}

func (r *runner) handFix(st leadStage, k int, rd reading) error {
	r.fix = rd.rounds + 1
	text, err := r.brief(st, k)
	if err == nil {
		text, err = r.withPart(text, "critic_return", map[string]string{"ids": idsOf(rd.open), "task_id": r.rec.ID})
	}
	if err != nil {
		return err
	}
	return r.hand(st, k, 1, text, false)
}

// withPart is a brief with one more part at its end.
func (r *runner) withPart(text, kind string, slots map[string]string) (string, error) {
	part, err := r.shared(kind, slots)
	return text + "\n\n" + part, err
}
```

**F4 (fix before merge). Three load-bearing behaviours have no killing test** (three probes, all survived):
- (a) `criticWord`: one `not_independent` beats an `independent` (spec 1.2, row 4). Lines 136-137 are not covered. Row: in TestCriticSilent's second case, `tests/all?` leaves both notes; want `"tests": "not_independent 0"`.
- (b) The builder's decision 1 (no `critic_again` with nothing open). Row: TestCriticAfterReturn's second reading marks the finding `fixed` and breaks the file; the last brief must not hold "This is a later reading".
- (c) `storyText`'s `r.bugs = nil`: without it a person's reply counts as delivered though no performer saw it. Row: in the same test `ask --bug` and `said` at the first `report`; no critic's row holds `bug_answer`.

**F5 (fix before merge). A lying name.** `story_critic.go::readRow` reads no row: it takes the critic's step and builds the gate row. Rename to `rowAfterCritic` (its comment, its definition, the one call in `run.go::gate`).

**F6 (fix before merge). A test helper repeats one.** `story_critic_test.go::firstBrief` against `story_gate_test.go:29` `briefOf`. Use `briefOf(t, rec, rs, "reds", 0)` in both places (`reds` has no critic and its performer gets `part_travels`) and delete `firstBrief`.

**F7 (does not block). The spec lags behind the code**, 4.4, "Handing the critic".
- OLD: "Above round 1, `critic_again` (5.5) is appended with the ids of `open` and the `seq` of `last`."
- NEW: "Above round 1, when a finding is open, `critic_again` (5.5) is appended with the ids of `open` and the `seq` of the critic the work was last rewritten after. A critic handed again after silence gets `part_cut` at the end. A critic's brief never holds the person's list or the order to take answers in."

## Verdict per thing

leader's step (readSteps, criticStep): fit -- order, bounds and the second hand-out are as 4.4; it runs before `beforeRow`, so the list never goes out over an unread report
direction of error, criticWord (Q1): fit_with_fixes -- the code follows every row of 1.2; one is unpinned (F4a)
returned and fix rows owe a new reading: fit -- walked in TestCriticAfterReturn
next while the critic works, critic cut: fit_with_fixes -- the state is right, the second brief says nothing new (F3)
cut fix performer (unproven by the builder): fit -- `handCut` sees earlier rows through `stepWorked`; probe P5 gives `tests/a! tests/a?`, no second fix. Row: TestCriticRounds' first case returns nil at `plan!`
ceiling at the critic's hand-out (unproven): fit -- `hand` stops before any row; after `go_on` the first step is `plan?`, the plan is not run again (P3). Row: TestCriticAtACeiling in the patch, 11 lines
dead end after a fix, then retry (unproven): fit_with_fixes -- a new critic comes with full rounds as spec 3 says; the old finding is lost at the end (F2). Row: a `readingOf` call over an appended critic row in TestCriticAtReport
wait at report, then next: fit -- the same reading from the same rows; status and end print carry the line
grouped stage: fit -- P5 with groups a and b: critic and fix repeat the group, none added, b is led after a
report's critic, debts: fit_with_fixes -- open and silent are debt lines and never a dead end, but for F2
gate row, exits, older rows: fit -- an absent `critic` reads `none`, rounds 0
one cell removes a critic: fit -- `story()` sets the three cells to `none` and the older story tests keep their steps
free request: fit -- guarded by `st.Story != nil` in `gate` and `waitingGate`; `r.critic` and `r.fix` are set only in story_critic.go
Stage.doors and the brief-row check: fit -- an empty family is refused when the routes are read, so `Family(...)[0]` and `*FixRounds` cannot panic later
critic's brief maker: fit_with_fixes -- no ask, no open_bug, no travels part; the list part leaks in (F1)
W-834CWD: fit -- briefs get ids alone; a finding's text goes only to the end print, status, debt and exits rows, through `OneLine`
storyBlock: fit -- marked rows are passed over, tested
texts of section 5: fit -- compared by script: seven blocks equal, the eighth stands inside the report row, both lines equal
unfilled slots, golden: fit -- no `%(` in the nine pinned briefs; `RenderBrief` refuses an unfilled slot
plan critic's brief as read: fit -- what to read, the write command, the marks and the end are all there
tests critic's brief as read: fit -- the group's checks are named; its probe order agrees with the test-code page
report critic's brief as read: fit_with_fixes -- good on the first pass; F1 after an answer
fix performer's brief as read: fit -- ids, the load command, answer by `about`; a `from` is refused by the first half's door, which names the way
door: fit -- a critic's worker never gets a performer's step, nor the reverse
decision 1, no `critic_again` with nothing open: fit_with_fixes -- right; unpinned (F4b), spec to follow (F7)
decision 2, `seq` of `before`: fit -- `last` would hide the fix's rows after a silent hand-out; spec to follow (F7)
decision 3, the skip inside handCut: fit -- one condition, the same effect
decision 4, no inherited `returned`: fit -- as E15; `owesReturn` does not send the same debt text back twice; a critic that breaks the form each time is bounded by the step ceiling, as E4 says
decision 5, list and replies in a critic's brief: blocker -- it must not carry them (F1)
decision 6, three briefs in the golden: fit -- as 4.6 intends
seams (Q3): fit -- additive; `gateRow` is built a little earlier from the same inputs
other readers of stage_start and gate rows: fit -- the dashboard shows a silent critic as its stage handed again, which is true; `groupsOf`, `stepRow` and `returnKept` see the same stage and group; status names the stage and the critic's own brief
tests (Q5): fit_with_fixes -- F4, F6. After the patch this half is 269 code and 297 test lines; the whole branch before it is 5336 code and 5214 test lines (numstat), so it stays within TESTING item 5. If lines must go: TestCriticAtACeiling first
DUPLICATION AND CONSISTENCY (Q6): fit_with_fixes -- F6 and the repeated append (F3). Also seen: id-joining loops in `groupSlot` and `withdrawn`; each filters differently, so `idsOf` is no copy
CODE QUALITY (Q7): fit_with_fixes -- F5; no function over 60 lines or 3 levels; cognitive 0 findings, on the patched tree too
size audit: fit -- 262 nonblank lines (25 are comments) against 185. The excess is mostly error returns and the three-way split forced by the limit of 15. `first`, `before` and `left` each carry a case. Nothing else to cut but F3's helper and F6; the size is earned
CRAP and cover: fit -- every new function is entered; uncovered are error returns and line 137 (F4a)
hygiene (Q8): fit -- gofmt clean, no Cyrillic seen
ratchets (Q9): fit -- the diff touches only `factory/`; no ratchet, allow or `default_of` row added
architecture (Q10): fit -- `critic`, `fix`, `rounds` each have one writer and a reader (`StepOf`, `readSteps`, `exit`); 4458b4c7 names the invariants
VARIETY: fit -- an unknown mark or method never stops a stage
judgment in code (Q11): fit -- code reads marks and counts rounds; soundness stays with the critic
one road (Q12): fit -- no language, project or case in the code; the critic is a cell
factory node: fit -- the spec's 1.6 answers project differs, free agent and an unnamed harness; the door has its road with no subagent
CI run: not judged -- no run exists for this branch yet; go-crap4go and go-cover are the pull request's to show

otherwise: fit -- tried at each choice: method `Independent` (capital) gives `not_independent`; mark `critical` in an older record is unsettled and named; no mark at all, twice, gives `silent`; a stage_start that is an answer turn owes no reading (E8); a cell naming no row is a package defect; two rows in a critic family take the first row's `fix_rounds`; a finding older than the retry was lost (F2)

class completeness: surface of F1 is parts written for a performer that reach a critic through the shared brief maker. Walked: part_ask and part_ask_bug (absent), open_bug (dropped), part_travels (absent), part_answer_list, part_answer and part_final_again (F1 closes all three), ceiling words (wanted), retry words (kept: the critic must know them), safety, factory and language parts (fit). Surface of F2 is seq windows: `open`, `word` and `before` are right. Siblings of a hand-out inside the gate: giveBack, sendBack, answerTurn fit; handCut gave F3.

probe: three runs of `mutate_once.py --root <scratch clone>`, each with its control green: `return "not_independent"` to `word = "independent"` (TestCriticSilent) survived; `&& len(rd.open) > 0` dropped (TestCriticAfterReturn) survived; `r.bugs = nil` dropped (TestStoryGolden) survived. Tree clean after.
replacement texts: F1, F2, F3, F4, F5, F6 compiled and run, F7 re-read; not re-read: none. Inputs traced: first reading, later reading with and without an open finding, silent at plan and at report, fix, cut fix, answer then return, dead end then retry, ceiling.

## Trail

- Read whole: the spec; the Lead's decisions; `story_critic.go` and its test; `next.go`, `story_brief.go`, `story_rows.go`, `story_gate.go`, `story.go`, `ceiling.go`, `record/edit.go`. In part: `run.go`, `state.go`, `ask.go`, `rows.go`, the dashboard's `capture.go` and `factory.go`, `assignments.yaml`, the craft pages' critic lines.
- Not read: the plan review and the first half's reviews (accepted), the frame spec.
- Run at 0ac2cef6: `go test ./tools/free -run 'Critic|StoryGolden|StoryBriefs'` ok, with coverage. Probes P1 to P5 as a throwaway test file in the clone.
- Run on the patched tree: `./tools/free` ok; `./tools/rows`, `./cmd/factory`, `./tools/dashboard` ok; `go_checks.py cognitive` 0 findings.
- Taken from the mechanical layer, not re-run: staticcheck, size_ratchet, the builder's eight mutants.
