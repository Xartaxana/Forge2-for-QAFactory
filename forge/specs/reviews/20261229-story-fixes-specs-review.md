# Plan gate: story fixes, parts A and B (t-11554CWD, 29.12.2026)

Base read: `w/story-road`, head 9d1f75236, clean before and after. A = part A (texts), B = part B (code).

## Verdict lines

- A: fit_with_fixes -- all 52 old texts stand once in their files; two sentences send a free request to a list its plan has no place for (F9).
- N1: fit_with_fixes -- the return, the reading and the second return run by the table; three texts and one ruling are not ready to copy (F5 to F7).
- N2: blocker -- a change made after a repeat is shown to nobody, and a cut leaves the request waiting on a print that says nobody is waited for (F1, F2). failure_class: spec.
- N3: fit_with_fixes -- the list the number is counted from may be one nobody agreed to (F8); a bug added twice passes (F10).
- question 1 (weaker model): not yet: F1, F3, F5, F6, F8, F11 are the places, each with its words.
- question 2 (the two parts): one passage with two rulings (F6), one order nobody gives (F7), one doc sentence left false (F4).
- question 3 (trace): F1, F2; `carried` breaks no reader, but its reason reads as an open question (F3).
- question 4 (leaning): no language, product or tool; a free request is asked for a list it has no place for (F9).
- question 5 (tests): F12.
- one road (Q12): fit -- `back` and `returns` are data; the free row is refused the key by the table (F1 of B, ruled).
- project differs / free agent / harness: fit -- both parts answer all three; no answer is "not said".
- otherwise: fit_with_fixes -- cases tried: a second change in one step (falls out, F1); a cut between two writes (F2); a free plan with no list (F9); a critic who passes a finding over (named); `rows` absent (named); no agreed list (said in words).
- architecture (Q10): fit -- `rows`, `returns`, `add_only`, `instead_of`, `planned_tests` each have writer and reader; no stage stops on an unknown value.
- duplication (Q6): fit_with_fixes -- 4.5's block is a second `liftStop` (`stop.go::liftStop`: print, `carried`, `endWaiting`) without its last part; F1 joins them.
- code quality (Q7): none found: read: every Go block of B; `checkReturn` is about 40 lines, two levels.
- volume: fit -- branch now 2910 code and 2213 test lines; the plan adds about 209 and 166 (estimate): 3119 against 2379. B's section 10 says 195 and 150; its own nodes sum to 207 and 165.
- class completeness: walked: when the repeat is met (first, second, after a cut, nothing changed, nobody asked, lifted), both stops, both roads, both checkers, older package.

## Findings

**F1. N2, 4.5: a change after a repeat is silent. Blocks.** `stop.go::openStop` returns at once when the step's last stop is carried, and 4.5 carries every repeat. Input: the person corrects the first list, the step revises it and asks its own question beside; the repeat is shown; the answer changes a requirement. Result by the literal block: no question, no print. After the second stop no later stop shows it at all. B's own test "changed to B, shown, changed back to A, shown" cannot pass, nor can the present rows of TestStopHoldsForWhatWasSeen after the second question. The block also stands before the branches for "nobody asked" and "lifted", though the text below says they come first, and it does not print the `question <n>` line that text promises.

Mend, in place of the block:

```go
// in openStop, in place of the condition on last
if last.open() && len(stops) > 1 { // a cut left a repeat open
	return r.showOn(rs, st.ID, last)
}
if last.Carried != "" && last.Carried != shownOn || last.Carried == "" && !last.passed() && !consumed(rs, last) {
	return r.liftStop(rs, st.ID, last)
}
// the check of what still stands
if (last.passed() || last.Carried == shownOn) && stands(d, st.Stop, last.Shown) {
	return nil
}
// before the last statement
if len(stops) > 0 {
	return r.showOn(rs, st.ID, Q{N: n, Text: r.s.RedactText(text)})
}

// showOn prints a repeat and carries it: nobody is waited for (W-953CWD).
func (r *runner) showOn(rs []Row, stage string, q Q) error {
	if unattended(rs) || knowledge.StopLifted(r.s, stage) {
		return r.liftStop(rs, stage, q)
	}
	if _, err := fmt.Fprintf(r.out, "question %d\n%s\n", q.N, q.Text); err != nil {
		return err
	}
	return r.carryStop(stage, q.N, shownOn)
}
```

`carryStop(stage, n, why)` is the tail of `liftStop` (append `carried`, read the rows, `endWaiting`); `liftStop` ends by it too. The first two `if` stand inside `if len(stops) > 0`.

**F2. N2: a cut between `writeQuestion` and `carried`. Blocks; mended by F1.** The next `next` finds the repeat open, `asked` parks, and the person is waited for under "you need not answer"; the agent is told to go on and meets the same wait again. An open repeat of an older package is then shown and carried too, which is W-953CWD.

**F3. N2, text of `part_stop_again`. Fix before merge.** (a) It is printed alone, not through `part_ask_led`, so "show this word for word" shows the person the agent's lines. (b) "the list changed" is false when their words changed nothing (they said "thanks"), and it says again what `lines[0]` says. (c) "The step that starts now does not see them" is false for testing: its parts two to four are new briefs with their words. (d) The print now precedes the next brief's door, which a cut print loses. (e) The reason reaches every later brief as `reply used: not answered: shown again and not waited for`, and `story_report` lists an unanswered question as open. Words:
- first line: `The list you looked at was worked on once more. The work goes on; you need not answer.`
- first agent line, at its end: `; if the way on after this print was cut too, factory free status --task %(task_id)s names the brief.`
- for "The step that starts now ... does.": `Every brief written after that holds your words; the step that has just begun may have started without them.`
- last line begins: ``For the agent only: show the person this word for word, without the lines that begin `For the agent only:`, and go on with what stands after it, without waiting.``
- `const shownOn = "a change shown again; it asked nothing"`.

**F4. N2: texts left on the old rule. Fix before merge.**
- `docs/story.md`, "The two stops": `and you are asked again with what changed, also when your words said to go on.` becomes `and you are shown what changed, and the work goes on.`
- `part_stop` of `story_plan_check`: after a repeat, "all of them when you agreed to no list before" is false, since the second stop leaves out what a repeat showed. Replace `Below are the requirements you have not agreed to yet, if any (the new and the reworded, or all of them when you agreed to no list before; when this stop is shown again, only what changed), and` by `Below are the requirements you have not seen in these words, if any (all of them when you gave no answer to the first list), and`. This takes the place of 4.6's edit of the same bracket.
- 5.5.3 gives "what becomes an autotest and by which tests and what is walked by hand". Replace `what becomes an autotest and what is walked by hand` by `what becomes an autotest and by which tests, what is walked by hand`.

**F5. N1, `part_check_return`. Fix before merge.** The colon of `%(reader)s` leads into the list of findings: "may send something back one last time:" and then the list. Lines:
- `The critic reads your repair once, by the rows you write and the evidence they name, and may send something back one last time. What came back now:`
- `Nobody reads this repair after you, and the report will say so. Repair with care what came back:`

Line 0 is chosen only when the row also has `rows`: with a row of an older package, no reading follows.

**F6. N1: which tests run after a repair has two rulings. Fix before build.** 5.5.5 puts the sentence into N1 "in place of what each says, if it says anything"; F3 of section 11 says "part A's text says it"; section 9 point 4 offers a whole run when a shared part changed. A's TC-8, which the repairer reads, says the whole set runs after the last change. Strike F3's line and point 4; for 5.5.5 write:
- `part_check_return`: `and run again what you changed;` becomes `and run again the tests you changed and those that use a shared part you changed, not the whole set, whatever your page says;`
- `part_answer_list`, the row of `story_test` (the row with `stage` null is the free request's and stays): `and they are run.` becomes `and they are run, with the tests that use a shared part you changed, not the whole set.`

**F7. N1: the critic is told to look for what nobody orders. Fix before merge.** 5.5.6 asks whether a test joined by the repair is named after `Tests changed:`; `part_check_return` never says to. There, `run the joined test, give the links to it, then end the old row.` becomes ``run the joined test, give the links to it, end the old row, and say it in the `findings` row that begins `Tests changed:` (revise it, or add it).``

**F8. N3, 5.3: the first list. Fix before merge.** With F2's ruling `looks` counts a repeat as agreed, so after words alone `agreed[0]` is a list the person was only shown; the texts say "agreed to". Also `addedLine(rs, d)` uses `st` it is not given: the signature is `addedLine(st, rs, d)`, `st` the report's row. Words:
- brief: `Requirements added after the first list the person agreed to, or was shown once corrected:`
- line 1: `no number: the person agreed to no list in this request and was shown none corrected, so say that instead.`
- `story_report`: `Requirements added after the first list are named as such; their number and the list it is counted from are given at the end of this brief, and you count no other.`

**F9. A, AU-1 and AU-2: a free request. Fix before merge.** The page is read by `free_execute` too. "The plan lists the tests" sends it to a list `plan.json` has no field for.
- AU-1: `the tests that carry the checks are listed before the first is written, by the plan or, where it has no list, by you, and a departure from the list has a reason.`
- AU-2, first bullet, for the sentences from "The plan lists the tests" to "it stands in the report.": `The tests are listed before the first is written: how many, and for each the expected results it proves and the values and places it carries. Where the plan holds the list, the person sees it there; where it does not, whoever writes the tests makes it, and it stands in the report.`

**F10. N3: a bug added twice. Fix before merge.** A report step cut after `add` and run again adds the bug anew; rows over defects of one file pass both checks. In the sentence for step 5, after "is one too:" put `look first whether bugs holds it already, from a turn of yours that was cut;`.

**F11. Words a builder lacks. Fix before build.**
- Section 6 does not send the builder to 5.5: add to N1 `and 5.5.5, 5.5.6`, to N2 `part_stop_again, the three rows of part_stop, 5.5.2, 5.5.3`, to N3 `5.5.4`.
- `withReturn` (3.2): `a row with no flow returns the text first; the record is loaded only after that`: a free request has no record.
- `flowRowProblem`: its refusal for a free row names `returns` too.
- 5.4: step 6 stands after the paragraph that ends `%(need)s` and before `%(runs)s`.

**F12. Tests.** Missing in N2, each a row of TestStopHoldsForWhatWasSeen: a change after a repeat in the same step is shown; a repeat left open by a cut is carried by the next `next`; with nobody asked a repeat keeps today's words; `autotests proposed: <n>`. "Present tests that change" must name also TestFlowRefusalsAndCuts "a question and words at a stop" (red in my run). To cut, weakest first: N2 "a row with `instead_of` prints it" (the schema's `shown`, tested already), N3 "`story_test` still changes its own" (existing rows do that).

replacement texts: F1, F3 to F11 re-read in place; not re-read: none. F1's code was run on: a repeat, a change after it, nothing changed, a cut, nobody asked; the lifted branch was read only.

## Seam and class notes

- Trace, nothing sent back: `checkReturn` finds no `SendBacks`, the report is handed; the road is as today.
- Two returns: mend, reading, second mend, report, no third.
- The reading cut: given back once, then a debt; what it did not speak of is named. The reading asking: its answer turn keeps the reading's part, since its gate is not written.
- Words to a repeat: `behind` is true, `said` promises "every brief from the next on", and `askedText` prints them. After the first stop the second reader acts on them ("When their words change a requirement"), after the second the tester's later parts.
- An older request with a return and no `rows`: the report, all named.
- Readers of `carried`: `ask.go`, `changes.go::kept`, `free.go::closeList`, `run.go::listClosed`, `stop.go`; the dashboard and collect read none.
- An assumption seen only in a repeat is not agreed to; the report names it as waiting. Safe.

## Spot-checks

- B's "a free row is refused `back`": `flowRowProblem` over `none()`, reproduced.
- B's "rows are only appended": `Story.add`, `Stale`, reproduced.
- B's "`Plan.Outputs` is read by `madeHere` alone": search over `*.go`: `gates.go` and `flow.go` write, `changes.go` reads. Holds.
- A's "each old text once": script, every count 1; AU-2 is a whole section. The 22 old texts of B I searched stand once each.

probe: none -- a plan gate, no new behaviour in the tree; the blocks were tried on a scratch copy.

## Trail

Read whole: both specs, `back.go`, `stop.go`, `story_gate.go`, `run.go`, `ask.go`, `next.go`, `flow.go`, `record/story.go`, `record/edit.go`, `free_stages.go`, `record-schema.yaml`, `back_test.go`, `stop_test.go`, `story_walk_test.go`, ROLES.md, the story rows and shared parts of `assignments.yaml`. In part: the plan (from its section "What changes"), the paper check ("Mended wording" and the sentences after it), W-894CWD and W-937CWD to W-953CWD. By headings only: `factory/RULES.md`, the plan review. Not opened: the frame plan.

Scratch copy with B's Go blocks (the helpers written by me from the prose): `go vet ./tools/free ./tools/record ./tools/rows`: clean. The narrow test ran twice, not once: the first run had a miscounted step in my own test. Second run:

```
literal=true changed after the repeat: questions 2, printed anew false
literal=true after a cut: last question open true
literal=false changed after the repeat: questions 3, printed anew true
literal=false nothing changed: questions 3
literal=false after a cut: last question open false
literal=false unattended: questions 4, printed false
--- PASS: TestStopHoldsForWhatWasSeen, TestStopAsAQuestion, TestStopLiftedByTheirWord
two returns: tale_build, gate, tale_check/2, gate, tale_build, gate, tale_sum
```

`literal` is 4.5 as written, `false` is F1. The last line is the road my test printed; the test itself stayed red, as I had left its expected list empty.
