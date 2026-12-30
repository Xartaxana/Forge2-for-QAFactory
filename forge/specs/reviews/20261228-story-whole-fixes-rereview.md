critic re-review, logic | task t-11450CWD | reviewed: afbe4b5ba431e0eeae255afc164a3b90208a1a3c over 0b77543af | spec: 20261228-story-whole-fixes-review.md

story fixes 0b77543af..afbe4b5ba: fit_with_fixes -- the ten findings are answered and the blocker is closed; six small fixes, none blocks. failure_class: capability (2, 4 and 5 come from the first verdict's own ready texts, 3 in part)

## Edges

- Z1 (Q1): fit -- all ten stand where asked, word for word; the four test values too.
- Z2 (Q2): fit_with_fixes -- a checker's step, a step handed out again (its `stage_start` comes after the gate), the last step, an old record (its gate rows are the same): right. A dead end after the plan's gate: fix 1. A carried question, a ceiling: fix 6.
- Z3: fit_with_fixes -- consent and late words right; consent taken back before the gate, and consent to a carried stop, wrong: fix 2.
- Z4: fit_with_fixes -- fixes 3, 4, 5. The rows of the tester, `first_bug`, `part_answer_list`, README.md and START.md: no clash, each order can be done.
- Z5 (Q5): fit_with_fixes -- the changed values state the rule and hide no fault; no row holds the cases of fixes 1 and 2.
- otherwise: a dead end (fix 1), a carried stop (fix 2), a `where` of another form (one more stop, the safe way).
- DUPLICATION (Q6): none found: grepped every caller of `behind`, `looks`, `consumed`, `passed`. CODE QUALITY (Q7): none found. One road (Q12), seams (Q3), VARIETY (Q10), judgment in code (Q11), project differs / free agent: fit.

## Findings

**1. Fix before merge. `stop.go:51`, `behind`.** The plan fails its form twice: the gate row is written, then `dead_end`. More words to the planner's question now print "the step that asked is passed", labelled "not taken in". But `retry` hands that step out again; before this diff the print named that command.
Old: `(kind == "gate" || kind == "stage_start") {`
New: `(kind == "gate" || kind == "stage_start" || kind == "dead_end" && !isCeilingStop(row)) { // a dead end after its gate hands it again`

**2. Fix before merge. `stop.go:65`, `looks`.** Two runs:
- `go_on`, then before the gate "I do not agree to the tax"; the new stop is carried (lifted meanwhile). The second stop hides both requirements: the consent taken back counts.
- First stop carried, then `go_on` to it: the second stop prints the whole agreed list as "not agreed to yet". Before this diff it did not.

Old: `		case q.Carried == "" && slices.Contains(q.Replies, "option: "+stopOption): // words said after the gate take no consent back`
New: `		case q.passed() || slices.Contains(q.Replies, "option: "+stopOption) && askedAgain(qs, q) == nil: // words said after the gate take no consent back, those before it led to a new stop`

One row each for fixes 1 and 2: the cases stand ready in `zz_test.go` of the copy (TestZZDeadEnd, TestZZWithdrawn, TestZZCarriedStop); they log, asserts are to be added.

**3. Fix before merge. `craft/report.md:47`.** The person was shown the assumptions and chose `without`. The row says they wait for their word; the page now says only those shown at no stop do. The old text had this case.
Old: `Those they were shown at no stop and have not answered: "awaiting your word".`
New: `Those with no word of theirs, at a stop or in an answer (a stop they waived holds none): "awaiting your word".`

**4. Fix before merge. `assignments.yaml`, `story_report`, step 3.** A critic cut after breaking two tests leaves no closing row; the report then states that nobody tried.
Old: `(with no such row, that nobody tried it)`
New: `(with no such row, that it is not known whether any was seen to fail)`

**5. Fix before merge. `assignments.yaml`, `part_stop` of `story_plan_check`.** First stop lifted, words at the second: the repeat promises "all of them" and shows only the change.
Old: `or all of them when you agreed to no list before)`
New: `or all of them when you agreed to no list before; when this stop is shown again, only what changed)`

**6. Fix before merge. Two promises left beside the first blocker.** `stop.go:55`: words to a carried ordinary question while its step works print "the stage gets it when it ends"; `partition` never takes them.
Old: `(last == "gate" || q.Stop && q.Carried != "") // a carried stop goes to no step either`
New: `(last == "gate" || q.Carried != "") // a carried one goes to no step either`
`ask.go:608`, at a ceiling after the gate:
Old: `the stage gets these words after go_on"`
New: `after go_on the next brief carries these words"`

replacement texts: 1-6 re-read in place; not re-read: none. All put into a copy, each Old there once. Traced: late words to a passed step, a dead end, a ceiling, a carried question; a stop with consent, late words, consent taken back, carried.

## Seam and class notes

class completeness: axes walked: kinds of rows after a gate; orders of replies at a stop; every reader of `behind` and `looks`; texts on assumptions and on sending. No fix asked: `question 4 of the team's FAQ` still passes `ownAnswer`; the briefs give no such form.

## Spot-checks

- `mutate_once.py`, clean copy: `behind` for stops alone -> TestReplyUsedAcrossTheSteps `outcome: killed`; `looks` without `q.Carried == ""` -> TestStopLiftedByTheirWord `outcome: survived` (fix 2 removes that condition).
- control, unmutated: TestReplyUsedAcrossTheSteps, TestStopHoldsForWhatWasSeen ok 4.9 s.

## Trail

Read: the verdict, the patch whole; stop.go, back.go whole; ask.go, run.go, free.go in the parts on questions, gates, dead ends; the changed rows of assignments.yaml; report.md lines 20-60; story.md in the lines on stops.
Runs in scratchpad/t-11450CWD-1 (it holds the trial fixes) and -2 (mutants):
- reviewed text: `DEAD: recorded; the step that asked is passed: ...`; `LATE=false n=2 second stop: []`; `CARRIEDSTOP LATE=false second stop: ["requirements" "REQ-1; ..." "REQ-2; ..."]`.
- fixes 1, 2, 6: `go test ./tools/free -run 'TestZZ|Stop|Story|Shipped|Blocked|LaterWords|ReplyUsed|Ask|Ceiling|Unattended|Said|Answer|List|Dead|Carr'` ok 81.5 s.
- all fixes, last run: `./tools/rows` ok 2.6 s; `./tools/free -run 'TestZZ|TestShippedStoryWalk|TestStop|TestLaterWords|TestReplyUsed'` ok 12.5 s; go vet clean.
"Before this diff" in fixes 1 and 2 is by reading the removed lines, not a run. Not run: the whole of ./tools/free, ci.py (the Lead's). The worktree was not changed.
