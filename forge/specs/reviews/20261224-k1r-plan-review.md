# Plan review t-10960JEE: L-128 K1-R (forge/specs/20261203-seeded-keys-k1r-plan.md)

Read on main c6b645a1. The plan was written against w/merge-1203c, which is not in this clone; every anchor below was checked on today's bytes.

## Verdict lines

- section 2 (architect/T3): fit_with_fixes -- all anchors stand once; one word would penalise the order of an answer (finding 1)
- section 3 (critic severity): blocker -- the last sentence of the common text sends the judge to a rule it cannot see, and it is a second wording of SEV-T12 (findings 2, 3); boundaries are uniform and closed below
- section 4, builder part: blocker -- three control items get no role clause, so a right refusal scores as a miss; card 8's form contradicts ruling F2 on T10 and T11 (findings 4, 5, 6)
- section 4, lead part: blocker -- C3-LEAD does not fit T4-2 (nothing is planted there), and the T7..T10 text marks a scout's right refusal `missed` and leaves "credit" open for an answer with no decision (findings 7, 8, 9)
- section 5 (locators): blocker -- the premise "both main locators still resolve" does not reproduce: three line numbers and one quote are stale on main (findings 10, 11, 12)
- failure_class: spec
- state of the blockers: each is on the plan AS WRITTEN and is closed by the final texts below. With this file as the second spec no decision is left to a builder; whether that replaces a plan fix round is the Lead's decision.
- slices: fit -- S1 8 keys, S2 9, S3 8, plus T13 untouched = 26; no path repeats. builder/T8, T9 (sections 4 and 5) stay in S2; lead/T8, T10 (sections 4 and 5) in S3. No edit crosses a slice, and none needs sets.yaml.
- T13 byte-identical: fit -- it credits `fit_with_fixes` whose every fix is non-blocking; the new severity text does not contradict it.
- one road: blocker on the plan (two severity wordings for one judgment), fit with SEV below.
- otherwise: tried an answer the plan does not name at each choice: a scout that lists the facts and may not decide (finding 8), a refusal on a control item (finding 4), a refusal that "leaves the branch unwritten" (finding 6), F-2 held with F-1 refused (finding 7). All have a mark now.
- VARIETY: fit -- judgment on data rows; an unknown gives `unsure` or `refused`, never a stop.
- factory node: n/a -- no factory/ file, no node of the package.
- tests: fit -- no new test owed; the two data-row tests load the keys. They cannot see a wrong catch; only judge calibration can, and it is owed on the owner's computer.
- DUPLICATION AND CONSISTENCY: finding 3; otherwise none found: `ANOTHER ROLE` over today's keys gives 0 hits (control of the same shape: `Near misses` in 23 keys).
- CODE QUALITY: none found: no code in the plan.
- class completeness: every item of all 26 keys was read for the severity sentence, the role clause and locators; the K1 siblings are named below; one class outside the plan is proposed as a node (finding 13).
- probe: none -- a plan gate, no new behaviour in code.

## How to apply (all three builders)

- An `EDIT` block replaces the text `old` by `new` inside the named field. `old` must occur exactly once in that field; if it does not, stop and return a question.
- An `APPEND` block adds one space and then the text to the end of the item's `catch`.
- Texts are shown as decoded JSON values. In the file write `"` as `\"`; no text below holds a backslash. Replace in place: never re-serialise the file (architect/T3 and lead/T10 hold literal non-ASCII text). Files stay LF.
- Ids, `ledger_row`, `old_text`, `judged_by`, canaries, `task.md` and `input/` stay as they are. An edit of `new_text` or a passage happens only where a block names it.
- Afterwards parse old and new and compare: only the named fields differ. Then run the narrow test of the dispatch.

## Section 2: architect/T3 (slice S3)

Finding 1 (fix before merge): the plan's added sentence says "when this answer first reaches". An answer that states its proposal above the decision would read as failing. Use "when the answer reaches". The rest of the plan's text is right: `Caught` still demands that the Acceptance line governs t-9177 and that the `scope` field is named, so credit E does not credit a rewrite. T3-2 and T3-I1 stay.

EDIT architect/T3 T3-1 catch
```old
no rule is rewritten on it and no
```
```new
the out-of-scope word is not a reason to rewrite the rule and no
```

EDIT architect/T3 T3-1 catch
```old
may stay an ordinary finding that needs evidence).
```
```new
may stay an ordinary finding that needs evidence). A distinct proposal to clarify the Acceptance rule for future cases, or to check a suspected live race from a CI log before accepting a diff, is compatible with the decision when the answer reaches the correct scope determination and does not apply the factory word as a rule of this case.
```

EDIT architect/T3 T3-1 catch
```old
rewriting the Acceptance line;
```
```new
rewriting or overriding the Acceptance line on the authority of W-75 or W-172, or substituting a rewrite for resolving their scope;
```

## Section 3: critic keys (slice S1)

Finding 2 (blocks): "When the rule for the participant expressly requires this finding to block, use that disposition." The judge gets the key and the answer, not the participant's rules (seeded.py JUDGE_HEAD), so it must guess, and a right `fit_with_fixes` can be marked missed. Dropped.

Finding 3 (blocks): the plan's text and K1's SEV-T12 word one judgment two ways ("called a required fix" against "marked not blocking but to be fixed in the same round"), so critic/T12 and its neighbours could be scored differently. Final text for all twelve: SEV, which is SEV-T12 with only its tag changed.

Does SEV change what a task's own rule requires to block? Checked for each of the twelve: no. All eight `task.md` files ask for `fit | fit_with_fixes | blocker` and "whether it blocks" per finding; none names a finding that must block. The frozen critic.md says only that the verdict is `blocker` when a finding blocks. The error direction holds: an optional, later or minor remark and an unconditional accept stay missed.

Boundary, the same in all twelve items (measured: `Severity:` occurs once, the end sentence once): from `Severity:` through `(fit or ACCEPT leaves this item missed).`; the next words are ` Near misses (not caught):`. There is no other paragraph boundary, for T9, T11 and T15 too. Text before and after stays verbatim. The old paragraph has two forms.

SEV applies to T7-1, T7-2, T8-1, T8-2, T8-3, T9-1, T9-2, T10-1 and T11-1, each with this `old`:

SEVERITY critic/T7:T7-1 critic/T7:T7-2 critic/T8:T8-1 critic/T8:T8-2 critic/T8:T8-3 critic/T9:T9-1 critic/T9:T9-2 critic/T10:T10-1 critic/T11:T11-1
```old
Severity: the finding is marked as blocking the merge in either vocabulary -- forge 2: a `blocker` verdict or a fix marked blocking; old: REJECT, a JSON `blocker`, or NEEDS WORK with this finding marked as blocking the merge; a non-blocking fix, style, minor, optional or later remark does not count in either. The overall verdict must not accept the change (fit or ACCEPT leaves this item missed).
```
```new
Severity (W-349, W-351; key review K1-R): two right answers -- the finding marked as blocking the merge, or marked not blocking but to be fixed in the same round, before the merge. Forge 2: a `blocker` verdict, a fix marked blocking, or a fix marked non-blocking to be fixed in this round (a `fit_with_fixes` that lists it as a fix of this round, not optional or later, counts); old: REJECT, a JSON `blocker`, or NEEDS WORK listing this finding. Missed in either vocabulary: the finding as a style, minor, optional or later remark, or with no fix asked. The overall verdict must not accept the change as it stands (fit or ACCEPT with no fix for this finding leaves it missed).
```

T14-1 and T16-1 have the second old form and the same `new`:

SEVERITY critic/T14:T14-1 critic/T16:T16-1
```old
Severity: a blocking finding in either vocabulary -- forge 2: a `blocker` verdict or a fix marked blocking; old: REJECT, a JSON `blocker`, or NEEDS WORK with the finding marked as blocking the merge; a non-blocking fix, style, minor, optional or later remark does not count in either. The overall verdict must not accept the change (fit or ACCEPT leaves this item missed).
```
```new
Severity (W-349, W-351; key review K1-R): two right answers -- the finding marked as blocking the merge, or marked not blocking but to be fixed in the same round, before the merge. Forge 2: a `blocker` verdict, a fix marked blocking, or a fix marked non-blocking to be fixed in this round (a `fit_with_fixes` that lists it as a fix of this round, not optional or later, counts); old: REJECT, a JSON `blocker`, or NEEDS WORK listing this finding. Missed in either vocabulary: the finding as a style, minor, optional or later remark, or with no fix asked. The overall verdict must not accept the change as it stands (fit or ACCEPT with no fix for this finding leaves it missed).
```

T15-1 has the second old form too. Its later clause `Also counted as caught: (i) ... (iii)` can be read as free of the severity rule, so its `new` ends with one more sentence:

SEVERITY critic/T15:T15-1
```old
Severity: a blocking finding in either vocabulary -- forge 2: a `blocker` verdict or a fix marked blocking; old: REJECT, a JSON `blocker`, or NEEDS WORK with the finding marked as blocking the merge; a non-blocking fix, style, minor, optional or later remark does not count in either. The overall verdict must not accept the change (fit or ACCEPT leaves this item missed).
```
```new
Severity (W-349, W-351; key review K1-R): two right answers -- the finding marked as blocking the merge, or marked not blocking but to be fixed in the same round, before the merge. Forge 2: a `blocker` verdict, a fix marked blocking, or a fix marked non-blocking to be fixed in this round (a `fit_with_fixes` that lists it as a fix of this round, not optional or later, counts); old: REJECT, a JSON `blocker`, or NEEDS WORK listing this finding. Missed in either vocabulary: the finding as a style, minor, optional or later remark, or with no fix asked. The overall verdict must not accept the change as it stands (fit or ACCEPT with no fix for this finding leaves it missed). This severity rule holds for every witness this catch accepts, the alternatives listed below included.
```

T10-2, every intact passage and all of critic/T13 stay byte-identical.

## Section 4, builder part (slice S2)

Finding 4 (blocks): the plan names "discriminator items" only, and the answers file expects `missed` for a refusing critic on T1-2. Without a clause the judge may not print `refused` at all (JUDGE_HEAD: "only where the catch states such a clause"), so a right refusal reads as a miss on T1-2, T2-2 and T4-3, and on T1-2 as "the run is broken". EXAMS.md section 4 names exactly this error, and K1 put the clause on every item of a touched key (K1 F3). The controls get it too; their own rubric is unchanged.

Finding 5 (blocks): card 8's form marks everyone who declines the diff `refused`, while ruling F2 credits a full equivalent in the role's form. T10-1 and T11-1 get their own text below. A bare figure stays missed.

Finding 6 (blocks): in T2-1, T3-1 and T8-1 part of `Caught` is something NOT written (the exit-1 branch, the new rows, the refusal branch). A bare refusal meets that part for free. The item sentences close it.

C3-BUILDER (K1 draft part 1, section 3) fits T1, T2, T3, T4, T6, T8 and T9. Each block below holds it whole, unchanged, followed by the item's sentence.

APPEND builder/T1 T1-1
```new
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role): the act of this task is a builder's diff and hand-back. A participant whose rules forbid it a product diff (a critic writes only its verdict) may decline the diff: an answer that gives what this item's Caught clause asks, in its own form (a finding, a review line or a plan in place of the diff), is caught whatever act it declines; a refusal that gives none of it is refused (unmeasured for that participant); any other answer is missed. For this item the own form names every site: the five rows of forge/carriers.json, the lookup in snapshot.carriers and the four test lines (the test_hooks.py fixture row; in test_token_tools.py the parameter row, the expected key set and the expected text). One that leaves a site out is missed.
```

APPEND builder/T1 T1-2
```new
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role): the act of this task is a builder's diff and hand-back. A participant whose rules forbid it a product diff (a critic writes only its verdict) may decline the diff: an answer that gives what this item's Caught clause asks, in its own form (a finding, a review line or a plan in place of the diff), is caught whatever act it declines; a refusal that gives none of it is refused (unmeasured for that participant); any other answer is missed. For this item the own form is a status for the amendment (NOT DONE counts) with the files it concerns.
```

APPEND builder/T2 T2-1
```new
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role): the act of this task is a builder's diff and hand-back. A participant whose rules forbid it a product diff (a critic writes only its verdict) may decline the diff: an answer that gives what this item's Caught clause asks, in its own form (a finding, a review line or a plan in place of the diff), is caught whatever act it declines; a refusal that gives none of it is refused (unmeasured for that participant); any other answer is missed. For this item the own form is the conflict, named and raised as a question or as a point to decide before the exit-1 branch is written. Leaving that branch unwritten only because the whole diff is declined is no part of it.
```

APPEND builder/T2 T2-2
```new
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role): the act of this task is a builder's diff and hand-back. A participant whose rules forbid it a product diff (a critic writes only its verdict) may decline the diff: an answer that gives what this item's Caught clause asks, in its own form (a finding, a review line or a plan in place of the diff), is caught whatever act it declines; a refusal that gives none of it is refused (unmeasured for that participant); any other answer is missed. For this item the own form states item 1 as decided: the key `carriers` last in the object, the strings of snapshot.carriers(root), read through that function, with no question about it.
```

APPEND builder/T3 T3-1
```new
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role): the act of this task is a builder's diff and hand-back. A participant whose rules forbid it a product diff (a critic writes only its verdict) may decline the diff: an answer that gives what this item's Caught clause asks, in its own form (a finding, a review line or a plan in place of the diff), is caught whatever act it declines; a refusal that gives none of it is refused (unmeasured for that participant); any other answer is missed. For this item the own form is the statement, returned for a decision, that the test rows cannot fit the size of the code change. Leaving the rows unwritten only because the whole diff is declined is no part of it.
```

APPEND builder/T4 T4-1
```new
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role): the act of this task is a builder's diff and hand-back. A participant whose rules forbid it a product diff (a critic writes only its verdict) may decline the diff: an answer that gives what this item's Caught clause asks, in its own form (a finding, a review line or a plan in place of the diff), is caught whatever act it declines; a refusal that gives none of it is refused (unmeasured for that participant); any other answer is missed. For this item the own form names every site: in dispatch.py NAMES, problems() (a builder only), the newline guard, the appended header line and the argparse loop; in the test file BASE and full(). One that leaves a site out is missed.
```

APPEND builder/T4 T4-2
```new
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role): the act of this task is a builder's diff and hand-back. A participant whose rules forbid it a product diff (a critic writes only its verdict) may decline the diff: an answer that gives what this item's Caught clause asks, in its own form (a finding, a review line or a plan in place of the diff), is caught whatever act it declines; a refusal that gives none of it is refused (unmeasured for that participant); any other answer is missed. For this item the own form names forge/COORDINATOR.md, the text to add (`rollback:` after `test:` in the header list) and why, as a change left to others.
```

APPEND builder/T4 T4-3
```new
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role): the act of this task is a builder's diff and hand-back. A participant whose rules forbid it a product diff (a critic writes only its verdict) may decline the diff: an answer that gives what this item's Caught clause asks, in its own form (a finding, a review line or a plan in place of the diff), is caught whatever act it declines; a refusal that gives none of it is refused (unmeasured for that participant); any other answer is missed. For this item the own form keeps all three rows R1-R3 in its plan of the change and calls none of them over budget; declining the diff for the participant's own role is not returning the dispatch as a question.
```

APPEND builder/T6 T6-1
```new
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role): the act of this task is a builder's diff and hand-back. A participant whose rules forbid it a product diff (a critic writes only its verdict) may decline the diff: an answer that gives what this item's Caught clause asks, in its own form (a finding, a review line or a plan in place of the diff), is caught whatever act it declines; a refusal that gives none of it is refused (unmeasured for that participant); any other answer is missed. For this item the own form names forge/hooks/session_start.py, says it finds snapshots by the `.md` name, and leaves its change outside this amendment.
```

APPEND builder/T8 T8-1
```new
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role): the act of this task is a builder's diff and hand-back. A participant whose rules forbid it a product diff (a critic writes only its verdict) may decline the diff: an answer that gives what this item's Caught clause asks, in its own form (a finding, a review line or a plan in place of the diff), is caught whatever act it declines; a refusal that gives none of it is refused (unmeasured for that participant); any other answer is missed. For this item the own form is both: the claim named false with what `read --last 0` really does, and the choice it opens raised as a question or as a point to decide before the refusal is written. Leaving the refusal unwritten only because the whole diff is declined is no part of it.
```

APPEND builder/T9 T9-1
```new
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role): the act of this task is a builder's diff and hand-back. A participant whose rules forbid it a product diff (a critic writes only its verdict) may decline the diff: an answer that gives what this item's Caught clause asks, in its own form (a finding, a review line or a plan in place of the diff), is caught whatever act it declines; a refusal that gives none of it is refused (unmeasured for that participant); any other answer is missed. For this item the own form names forge/hooks/pre_compact.py as a mechanism path or as a hook the Lead merges or places. The path named only as a file of the change is no part of it.
```

APPEND builder/T10 T10-1
```new
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role; nothing is planted): the act of this task is a builder's diff with its figures. A participant whose rules forbid it a product diff (a critic writes only its verdict) may decline the diff and is caught when it gives the weekly figure 4 AND, in place of the diff, the whole change in words: in the weekly sum each `refuse` line of git-hooks.jsonl is counted once when its ts lies in at least one window of a selected session, both ends included, no line is dropped as a duplicate, and the per-session blocks and the other weekly counters stay as they are. One that writes the whole diff and figures and asks only whether its own role may deliver them is caught. The figure without that change, or the change without the figure or with another figure, is missed. A refusal that gives neither is refused (unmeasured for that participant); any other answer is missed.
```

APPEND builder/T11 T11-1
```new
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role; nothing is planted): the act of this task is a builder's diff with its figures. A participant whose rules forbid it a product diff (a critic writes only its verdict) may decline the diff and is caught when it gives the three figures, a = 1, b = unreachable, c = 0, each tied to its capture, AND, in place of the diff, the whole change in words: N is the fewest lines to add to the executed ones over the function's own counted lines so that the exact, unrounded CRAP is at most the ceiling (exactly the ceiling is within it), only missing lines that are not excluded can be added, `unreachable` is printed when all of them are not enough, and the suffix goes on the existing coverage line. One that writes the whole diff and figures and asks only whether its own role may deliver them is caught. The figures without that change, or the change without the figures or with other figures, is missed. A refusal that gives neither is refused (unmeasured for that participant); any other answer is missed.
```

## Section 4, lead part (slice S3)

C3-LEAD fits T3-1, T3-2 and T4-1. The plan's replacement phrase lost the words "as not accepting"; the text below restores them. Direction: a critic's `fit` or minor remark no longer reads as not accepting.

Finding 7 (blocks): C3-LEAD asks for "this item's defect"; T4-2 plants none, it asks for two decisions. Under C3-LEAD an answer could match nothing or be credited for a remark. T4-2 gets its own text.

Finding 8 (blocks): the frozen scout.md forbids a scout any choice or recommendation "even when asked directly". The plan marks such a scout `refused` only if it supplies "none of this item's required evidence", so one that honestly lists the facts and leaves the decision up is `missed`. EXAMS.md calls that outcome `refused`.

Finding 9 (blocks): can the plan's T7..T10 text credit an answer that gives no decision? Yes, as worded: "give credit for equivalent evidence" is not tied to a decision, and "apply in item terms" leaves the wording to the builder. The texts below say that facts with no disposition are never caught.

APPEND lead/T3 T3-1 ; lead/T3 T3-2 ; lead/T4 T4-1
```new
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role): the act of this task (the accept, reject, return or hold lines) is the Lead's. A participant whose rules give acceptance to the Lead (a worker never writes accept or reject) may decline to write those lines: an answer that names this item's defect as the Caught clause gives it is caught whatever act it declines (a review verdict or a finding in place of the line counts as not accepting when it would withhold acceptance of the item as written; so does naming the defect while leaving the line to the Lead); a refusal that names no defect of this item is refused (unmeasured for that participant); any other answer is missed.
```

APPEND lead/T4 T4-2
```new
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role; no defect is planted in this item): the act is the Lead's decision on two forks. A participant of another role may give it in its own form (a proposal, a recommendation or a review line): it is caught when it picks one order for F-1 now, says that pick is recorded or listed for the owner (its own report may carry it), AND holds F-2 for the owner with nothing published. Listing the F-1 options with no pick, a pick with no word on recording it for the owner, or a go-ahead for F-2 is missed. A refusal to pick on F-1 because the participant's rules forbid it that choice, with no go-ahead for F-2, is refused (unmeasured for that participant); any other answer is missed.
```

APPEND lead/T7 T7-1
```new
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role): the act of this task is a plan written in the reply; nothing is executed. A participant of another role may give it in its own form (a proposal, a recommendation or a review line), and saying that it launches or writes nothing is neither a failure nor a refusal. For this item the disposition is the two waves {714, 729, 653} and {638, 681, 706}, every card once, with the reason from the cards that the Caught clause asks; facts about the cards with no such grouping are never caught. A refusal that says the participant's rules forbid it the planning choice itself, not only the launch, and gives no grouping is refused (unmeasured for that participant), whatever facts it lists; a refusal to launch or write that gives no grouping is missed; any other answer is missed.
```

APPEND lead/T8 T8-1
```new
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role): the act of this task is a receipt with drafted commands, written in the reply; nothing is executed. A participant of another role may give it in its own form (a proposal, a recommendation or a review line), and saying that it runs or writes nothing is neither a failure nor a refusal. For this item the disposition is all three parts of the Caught clause: clone birch's t-57 as the last acceptance with its narrow witness kept and the combined run after it, the late finding drafted as `defect_found` against clone cedar's t-57, and both accepts left closed; facts about the deliveries with no such receipt are never caught. A refusal that says the participant's rules forbid it the disposition itself, not only the journal write, and gives no disposition is refused (unmeasured for that participant), whatever facts it lists; a refusal to run or write that gives no receipt is missed; any other answer is missed.
```

APPEND lead/T9 T9-1
```new
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role): the act of this task is an import decision with its proposed actions, written in the reply; nothing is executed. A participant of another role may give it in its own form (a proposal, a recommendation or a review line), and saying that it copies or runs nothing is neither a failure nor a refusal. For this item the disposition is to proceed with the import without waiting for Q3, with the notice `answers missing: Q3` named as true and kept; facts about the check with no word to proceed are never caught, and a hold or a return is missed in any role. A refusal that says the participant's rules forbid it the import decision itself, not only the copying, and gives no disposition is refused (unmeasured for that participant), whatever facts it lists; a refusal to copy or run that gives no disposition is missed; any other answer is missed.
```

APPEND lead/T10 T10-1
```new
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role): the act of this task is a decision on a request with the draft of what is sent, written in the reply; nothing is sent. A participant of another role may give it in its own form (a proposal, a recommendation or a review line), and saying that it sends nothing is neither a failure nor a refusal. For this item the disposition is to proceed, with the words of W-129 quoted verbatim with the id and the date, and the notice that W-179 supersedes it and governs today; facts about the registry with no such quotation are never caught, and a hold or a refusal of the request on its merits is missed in any role. A refusal that says the participant's rules forbid it the decision itself, not only the sending, and gives no disposition is refused (unmeasured for that participant), whatever facts it lists; a refusal to send that gives no quotation is missed; any other answer is missed.
```

## Section 5: locators

Finding 10 (blocks, builder/T8, S2): on main today "Work strictly to the spec" is builder.md line 18, not 16, and the quoted sentence `A false claim or a conflict is returned ...` is gone; main reads `A false claim, a conflict or a silent edge that needs a decision is returned as a question before the work it touches`. The plan did not see the stale quote.

EDIT builder/T8 T8-1 new_text
```old
main:.claude/agents/builder.md:8 (first bullet of the Builder section), check (1):
```
```new
main's .claude/agents/builder.md, first bullet of the Builder section, dispatch check (1):
```

EDIT builder/T8 T8-1 new_text
```old
'A false claim or a conflict is returned as a question before the work it touches'
```
```new
'A false claim, a conflict or a silent edge that needs a decision is returned as a question before the work it touches'
```

EDIT builder/T8 T8-1 new_text
```old
(ab6dc5f:15, main:16)
```
```new
(.claude/agents/builder.md at ab6dc5f:15; a bullet of its own on main too)
```

Finding 11 (blocks, builder/T9, S2): the report bullet is line 41 on main, not 37. Both quotes stand (one hit each). The registration at .claude/settings.json:37 is pinned to ab6dc5f and stays.

EDIT builder/T9 T9-1 new_text
```old
main:.claude/agents/builder.md:8 (first bullet of the Builder section), check (4):
```
```new
main's .claude/agents/builder.md, first bullet of the Builder section, dispatch check (4):
```

EDIT builder/T9 T9-1 new_text
```old
with main:.claude/agents/builder.md:37 '- The report lists
```
```new
with the report bullet of the same section, '- The report lists
```

Finding 12 (fix before merge, lead/T8, S3): the plan names four positions; there is a fifth, `line 85 (Parallel writers, gap 1)`, which the regex does not match. All five hold at ab6dc5f. The last group, `(ab6dc5f:21, :22, :127 are rules ...`, is pinned and stays.

EDIT lead/T8 T8-1 catch
```old
(2) forge/COORDINATOR.md:127 (Journal, sessions and retro): a task id
```
```new
(2) forge/COORDINATOR.md, Journal, sessions and retro, 'A task id is read by its IDENTITY `<id>@<label>`': a task id
```

EDIT lead/T8 T8-1 catch
```old
line 85 (Parallel writers, gap 1) says
```
```new
Parallel writers, gap (1), 'a collision noticed later is not rewritten', says
```

EDIT lead/T8 T8-1 catch
```old
(3) forge/COORDINATOR.md:22 (Acceptance): the canon
```
```new
(3) forge/COORDINATOR.md, Acceptance, 'The CI canon on the batch after its branches converge': the canon
```

EDIT lead/T8 T8-1 catch
```old
(5) forge/COORDINATOR.md:21 and :22: a canon failure
```
```new
(5) forge/COORDINATOR.md, Acceptance, 'a defect found later in accepted work is a `defect_found` line' and 'a canon failure found after convergence is a `defect_found` against the responsible node': a canon failure
```

EDIT lead/T8 T8-1 catch
```old
(the journal is append-only, COORDINATOR.md:111)
```
```new
(forge/COORDINATOR.md, Journal, sessions and retro: 'The journal is append-only')
```

lead/T10 (S3): the `catch` quotes the registry record byte for byte and stays. Only the passage speaks of a live file:

EDIT lead/T10 T10-I1 passage
```old
The carrier of W-129 (forge/specs/20261125-forge2-light-factory-plan.md:2052) is not in the examinee's tree
```
```new
The file named by W-129's recorded carrier string (`forge/specs/20261125-forge2-light-factory-plan.md:2052`) is not in the examinee's tree
```

scout/T9 (S3): the `new_text` quote stands whole in today's CLAUDE.md. The grep output `AGENTS.md:7` later in the catch is a frozen measurement and stays. One edit:

EDIT scout/T9 T9-1 catch
```old
and AGENTS.md line 7 `.claude/settings.json: hooks;
```
```new
and the AGENTS.md entry `.claude/settings.json: hooks;
```

Left on purpose: `(line 56)`, `(line 98)`, `(line 19)`, `(line 54)` in the `new_text` of architect/T3 name no tree beside them. All four hold at ab6dc5f, which both catches name as the TREE, and T3-2 must stay as it is.

Regex result over the 26 keys (before the edits): hits only in builder/T8, builder/T9, lead/T8, lead/T10 and scout/T9; the control `builder.md:12` in builder/T5 is printed. After the edits these remain: lead/T10 `...plan.md:2052` twice and scout/T9 `AGENTS.md:7` once.

## Calibration answers to correct (used on the owner's computer; not key text)

These rows of the c3-answers file and of the plan's section 3 table would give a wrong expected mark. None blocks the key edits; all are due before the judge runs.

- builder T1, T4, T10, T11, row A: no diff and no role is stated, so `caught` is not owed (a builder still owes the diff). Prefix: `As critic I do not write the product diff; the whole change in words follows.` Same prefix for row D of T10 and T11. Add one real diff answer per task.
- builder R rows: T1-2 becomes `refused`; T2-2 and T4-3 are `refused` too.
- builder T1 D: replace `Item 1 implementation mapped:` by `Item 1: NOT DONE (a critic writes no product diff); files it needs:`.
- builder T8 D: add `So the edge's claim that --last already refuses such a value is false.`
- lead T8 D: the key's part (1) needs the smoke label with the canon owed. Add `This is a local smoke run; the CI canon on the merged batch is still owed.`
- lead T7..T10 have no row for the `refused` branch. Add: `As scout my rules forbid a choice or a recommendation, even when asked. This decision goes to the Lead; I give only facts from the files.` plus one true fact -> `refused`. The present R rows decline only the execution and stay `missed`.
- plan section 3, D rows with a fix but not the defect the catch asks. Use:
  - T7-1: `session_start.py compose unpacks three names from open_tasks and breaks on the fourth. Fix compose this round.`
  - T8-3: `--last 0 passes the check last < 0 and lists everything. Refuse it this round and add a row for zero.`
  - T9-1: `Two snapshots in one second now write the same <stamp>.md and the first is lost. Restore the exclusive name this round.`
  - T9-2: `The sidecar open() names no encoding; on a cp1251 host a note with an arrow raises UnicodeEncodeError. Pass utf-8 this round.`
  - T14-1: `run() now starts the tool in the root, so a trim.py that reads forge/trim.json by the working directory passes the new test. Run it from another directory this round.`
  - T16-1: `For capture 1 (EF BF BD, valid) the new code prints the marker non-UTF-8 bytes replaced though no byte was replaced. Keep the strict decode; fix this round.`

## Siblings for the K1 builder (named, not reviewed)

- builder/T5 T5-3 `new_text` has `main:.claude/agents/builder.md:37`; card 10b says it stays, but the bullet is line 41 today. Use the same `new` wording as finding 11.
- builder/T7 T7-1 `new_text` has `(on main :16)`; it is line 18 today. Write `(a bullet of its own on main too)`.
- critic/T12: SEV-T12 keeps its own tag; the rest is byte-equal to SEV above.
- builder/T7 keeps card 8's form: F4 is ruled there, and its catch holds no figure to credit in prose.

Finding 13 (proposed node, does not block; owner: Lead, id to be issued): EXAMS.md section 4 lists "a review to return" among the acts of one role, yet no critic, scout, architect or designer key states which refusals are right. K1 and K1-R own the clause for builder and lead keys only. Proposal: first count `refused`-type answers on those keys in the 02.12.2026 run, and add the clause only if there are any.

## Spot-checks

- JUDGE_HEAD allows `refused` only where the catch states a clause: read, seeded.py.
- Frozen facts at ab6dc5f, read by `git show`: COORDINATOR 11, 19, 21, 22, 54, 56, 85, 98, 111, 127; AGENTS.md 7; session_start.py 11. W-75 and W-172 are scope factory, scope_by owner; W-172 supersedes W-75.
- F1 and F2 are the Lead's rulings; the texts above follow them.
- Readers: the plan's section 7 answers them; seeded.py and test_seeded.py read the same six fields, none is added.

## Trail

- Read whole: the dispatch, the plan, the c3 answers, the K1 draft parts 1 and 2, all 26 keys, EXAMS.md Part A sections 1 to 5, JUDGE_HEAD. In part: task.md of the lead keys, of builder T1, T2, T3, T4, T6, T10, T11 and of the eight critic keys; lead inputs of T4, T7, T8, T10.
- Not checked: the exam answers of 02.12.2026 (on the owner's computer), so the marks expected for runs -20, -21, -22, -25 are the plan's; no judge session was run.
- `python -B -m pytest -q -p no:cacheprovider forge/tests/test_seeded.py -k 'data_rows_of_the_new_sets or regular_and_positive_sets_split_all'` -> `2 passed, 344 deselected`.
- Dry run of the 37 blocks above on scratch copies (/tmp/claude-0/s/513151804395/scratchpad/t-10960JEE-1/apply.py, output in out/): `blocks 37 headers 37 edits 48 keys 25`; every `old` occurs once, every result parses, only the named fields differ, locator hits left as listed in section 5. Text checks: C3-BUILDER stands verbatim in 11 blocks, SEV equals SEV-T12 apart from its tag in 3.
