critic review, logic | task t-11448CWD | reviewed: 0b77543af26eed6ea11e4fccc587a17dc4cf31be over 7a9affeb0 | spec: 20261228-story-whole-other-vendor-review.md with the Lead's marks

story fixes 7a9affeb0..0b77543af: blocker -- words added to an answer after its step has passed are labelled and promised to a step that will never run (fix 1); two tests of the package are red. failure_class: capability

## Edges

- Y1 (Q1): fit_with_fixes -- 12 of the 14 no longer go wrong in their own case. 1.4 holds while the asking step is in hand and goes wrong right after it (fix 1). 3.2/4.2/5.3 left one text behind (fixes 2, 5).
- Y2: fit -- a cut before, between or after the rows is caught until the row with `closes` stands; the checker's own number is read; an old record gets one hand-back, then a debt, no dead end. Limit, no fix asked: after an answer the earlier `closes` still stands, so a cut answer turn passes. The second reader's changes are shown again; the critic's reply stands in every later brief.
- Y3: fit -- reworded or split: named; a new source alone or an ended row: silent here (`refs` has the ended one). All three asking steps may write `checks`. `tied` compares both sides through `Current`, so revising `requirements` alone is accepted. No loop.
- Y4: fit_with_fixes -- first time, again and after a lifted first stop the rows are right; late words to a passed first stop break it (fix 3); one sentence is untrue after a lifted stop (fix 6).
- Y5: fit_with_fixes -- permission, list, carried and no-`replies` records read right; each turn needs a new reply, so none is endless. Fix 1 for the passed step.
- Y6: fit_with_fixes -- fixes 2, 4, 5, 10. The count of `--chain` and the brief of the report agree.
- Y7: fit_with_fixes -- the bounds hold (`part_safety` takes an answer as the word, in both roads); fix 7 for two documents, fix 8 for a second sending.
- Y8: fit_with_fixes -- "Contracts between code and roles": fix 9. "Continuity": producers and readers of `closes` are complete. `docs:` names story.md alone; README.md and START.md were missed (fix 7).
- Tests (Q5): fit_with_fixes -- 3 mutants killed; no row holds the passed step of an ordinary question, `TestReplyUsedAcrossTheSteps` does once its values are put right.
- DUPLICATION AND CONSISTENCY (Q6): none found: grepped `"question ` over factory/tools (no second reader of `where`), the readers of `consumed` and `behind`.
- CODE QUALITY (Q7): none found: `looks`, `Outdated`, `askClosed` read whole; the Lead's go_checks 0.
- Decisions left silent (Q2), seams (Q3), one road (Q12), judgment in code (Q11): fit, but for fix 9.

## Findings

**1. BLOCKS. `factory/tools/free/stop.go`, `behind`; `ask.go`, `saidNext`, `replyPart`.** Run: question 1 answered "yes", handed on, the step's gate passed, the next step at work, then "for guests alone". `said` prints "the stage gets it when it ends"; the next brief says "their words, waiting for their stage". `partition` looks at the step in hand alone, so nobody takes them. This is 1.4 one step later: the tester or the report's author leaves the words to a critic who has gone. At the base the label was "not taken in", which `part_final_again` tells the author to look for.

The Lead's fix is right, and enough for the code. The list must stay out: it is asked before its step's gate. It does not turn the tests green by itself: four expected values hold the old rule (below). With code and values changed, the narrow run is ok.

Old: `return q.Stop && (last == "gate" || q.Carried != "") // a carried one goes to no step either`
New: `return !q.List && (last == "gate" || q.Stop && q.Carried != "") // a carried stop goes to no step either`

Old (comment): `// behind: the step of this stop has passed its gate`
New: `// behind: the step of this question, not of the final list, has passed its gate`

Old (`saidNext`): `recorded; the stop is passed: every brief`
New: `recorded; the step that asked is passed: every brief`

`ask_test.go`:
- `TestReplyUsedByWhatTheRowsHeld`, rows "words after allow" and "a key over two replies": Old `their words, not taken in:` New `their words, waiting for their stage:` (no gate in those rows).
- `TestReplyUsedAcrossTheSteps`, first `status`: the same Old and New.
- the same test, the last stage's brief: Old `"\ntheir words, not taken in: ### reply 2\ntwo\n"` New `"\nreply used: ### reply 1\none\n\n### reply 2\ntwo\n"` (the planner now gets "two" in a turn). Its last `status` stays as written and passes with the fix.

Other readers of `consumed`: `closeList` is right (it carries unhanded words, else they would start a turn over the person's close; same step as `partition`); `askedText` reads through `replyPart` alone; `takerOf` does not read it and turns on the list only; `openStop` reads stops only.

**2. Fix before merge. `assignments.yaml`, performer `story_test`.** Sibling of 3.2, left out. First stop lifted, the analyst's assumption shown to nobody: the row speaks only of an assumption "the person was shown" and of one the tester adds. The page `automate`, which he holds, says "no test before the person's answer". The planner's brief promises the opposite, but the tester never sees it.
Old: `A requirement on an assumption the person was shown gets its test like any other; for one you add yourself,`
New: `A requirement on an assumption made before your step gets its test like any other, answered or not, whatever the page on automation says of waiting; for one you add yourself,`

**3. Fix before merge. `stop.go`, `looks`.** Run: first stop agreed, gate passed, then "thanks, and the tax goes"; REQ-2 is ended. `passed()` is now false, so the second stop prints the whole agreed list and does not print `REQ-2; ended: not needed`, which it prints without the late words. story.md says such words "open nothing again". With the fix the ended row is printed and nothing is repeated.
Old: `		case q.passed():` (in `looks`)
New: `		case q.Carried == "" && slices.Contains(q.Replies, "option: "+stopOption): // words said after the gate take no consent back`

**4. Fix before merge. `assignments.yaml`, `story_report`, step 3.** report.md says a green test the critic could not verify is "never counted as proven"; the row keeps `holds`. Nothing says which wins, though the mark on 3.6 says the line moves no requirement. With the critic cut there is no closing row to count from.
Old: `by the critic's closing row, and that the rest were only read.`
New: `by the critic's closing row, and that the rest were only read (with no such row, that nobody tried it); this changes no requirement's word or count, whatever your page says of a green test nobody verified.`

**5. Fix before merge. `craft/report.md`, two sentences.** Three assumptions, all agreed at the first stop: `--chain` prints "(3 of them on an assumption)", and the page calls that the number no one confirmed. First stop lifted, the assumption agreed to at the second: the page says "awaiting your word", the brief says it is agreed.
Old: `it stands with what is left with the person, and the count says how many such there are.`
New: `it stands with what is left with the person; beside the number that hold stands how many of them rest on an assumption, confirmed or not.`
Old: `Those written after the test plan was shown, and those of a stop they waived: "awaiting your word".`
New: `Those they were shown at no stop and have not answered: "awaiting your word".`

**6. Fix before merge. `assignments.yaml`, `part_stop` of `story_plan_check`.** First stop lifted: all requirements are listed under "new or read otherwise since you agreed to the list". They agreed to none.
Old: `Below are the requirements that are new or read otherwise since you agreed to the list, if any, and what will be checked`
New: `Below are the requirements you have not agreed to yet, if any (the new and the reworded, or all of them when you agreed to no list before), and what will be checked`

**7. Fix before merge. Documents now false.** README.md, limits. Old: `- A story sends nothing out, and after the check it has` New: `- A story sends nothing out on its own, only on your word, and after the check it has`
START.md, first paragraph (the leading agent reads it, and could stop the tester). Old: `This build sends nothing outside your machine by its own step: no merge request, no tracker write.` New: `The program itself sends nothing outside your machine; a subagent sends a merge request or a tracker write only on the person's word.`

**8. Fix before merge. `assignments.yaml`, `part_answer_list` of `story_test`.** The tester files the ticket and is cut before his row; the step is handed out again and files it twice.
Old: `you send, that and no more, to the place they named; when you cannot reach it,`
New: `you send once, that and no more, to the place they named: look first whether it is there already, for a turn before yours may have been cut; when you cannot reach it,`

**9. Fix before merge. `stop.go`, `stands`.** By reading: a new source whose `where` is "question bank of the wiki, page 3" passes as their own answer, and its `left out:` stays unseen: 1.2 again. RULES.md: code triggers on a form, not on wording.
Old: `!strings.HasPrefix(row.Text("where"), "question ")`
New: `!ownAnswer.MatchString(row.Text("where"))`
and above the comment of `stands`, with `regexp` imported:
```go
// ownAnswer is the form the briefs give `where` of a source that is an answer of the person: `question <n>`.
var ownAnswer = regexp.MustCompile(`^question \d+\b`)
```

**10. Fix before merge. `assignments.yaml`, moment `first_bug`.** The new sentences on `reds` part "Else it stays" from the failed result it speaks of; it now reads as said of the cause.
Old: ``Else it stays: with its bug, or as `unclear`.``
New: ``A failed result that does not go stays: with its bug, or as `unclear`.``

replacement texts: 1-10 re-read; not re-read: none. All were put into a copy; each assignments, page and document Old stood there exactly once. Inputs traced: late words to a passed question, to a passed stop, to the list, to a permission; an ended requirement with and without late words.

## Seam and class notes

class completeness: axes walked: other readers of `consumed`, `behind`, `passed`; both stops; both roads; each text that speaks of a shown assumption, of sending, of green tests. Neighbour named, no fix asked: a source added after the first stop has no place at the second (its sections lack `sources`); the report prints its `left out:`.
The Lead's marks: none found wrong by its source; 3.6 is not yet what the text says (fix 4).

## Spot-checks

- probe, `mutate_once.py --root <copy>`: `consumed` without the count -> TestLaterWordsReachTheirStep `outcome: killed`; `stopShown` without `agreed` -> TestShippedStoryWalk `outcome: killed`; `Outdated` by id instead of text -> TestStoryAsks `outcome: killed`. Copy clean after.
- control, unmutated: TestStoryAsks, TestStoryStep, TestStopHoldsForWhatWasSeen, TestLaterWordsReachTheirStep: PASS.

## Trail

Read: the verdict and marks; the diff whole; stop.go, story_gate.go, trace.go whole; ask.go in the parts on questions, replies and turns; record-schema.yaml, free-stages.yaml; the changed rows of assignments.yaml in full; the changed sections of story.md and report.md; RULES.md by three headings and lines 45-50; START.md. Of the three rework specs, the texts review and the light-factory spec: not opened; the marks were taken as the spec.
Runs in scratchpad/t-11448CWD-1 (a copy; it holds the trial fixes now):
- on the reviewed text: `the stage gets it when it ends, unless ...`; `their words, waiting for their stage: ### reply 2 / for guests alone`.
- fix 1 code alone: FAIL TestReplyUsedByWhatTheRowsHeld, TestReplyUsedAcrossTheSteps (the values named in fix 1).
- fixes 1, 3, 9 with those values: `go test ./tools/free -run 'TestZZ|TestReplyUsed|TestLaterWords|TestStop|TestAsk|TestSaid|TestList|TestAnswer|TestOpenList|TestClose'` ok 39.8 s; go vet clean.
- all fixes, last run: `./tools/free -run 'TestShippedStoryWalk|TestStop|TestLaterWords'` ok 10.9 s; `./tools/rows` ok; `./cmd/factory` ok 24.4 s.
Not run: the whole of ./tools/free, ratchets, product_docs.py on the replacement texts. The worktree was not changed.
