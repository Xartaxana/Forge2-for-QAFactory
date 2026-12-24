# Review: verdict by rule, lost checks, the project's own documents (t-10934IMT)

Reviewed: 3c980367..c8c26b42 of `w/verdict-forms`. A = `factory/data/assignments.yaml`. At 18:38, during the review, uncommitted edits to onboarding.md and A appeared in the tree (not mine, not judged): one more ask for a documents folder, which adds to F13.

verdict: blocker -- 6 blocking (F1-F6), 13 to fix before merge (F7-F19)
failure_class: spec (the rule's wording; the code works)

- delivery word (report.md:38-44): blocker -- two testers still part on ten kinds of record (table)
- lost check (report.md:56-58, `existing`, state.go): blocker -- F5, F8, F9
- project's documents (onboarding.md:20,25, A free_plan, free_execute): fit_with_fixes -- F10-F13
- gate and end print (gates.go:737, state.go:586): fit
- `(discipline)` marks of RULES.md: fit_with_fixes -- F15, F16
- tests: fit -- mutant killed; expected values from W-761IMT; one table, no duplicate row
- one road: fit -- no project, language or harness is named; a project's form comes as data
- factory node: fit_with_fixes -- `project differs:` holds except F10-F12; the commit gives no `free agent:` or harness answer (F17); nothing is profile-bound
- VARIETY: fit -- a missing verdict is returned once, then a debt; the request ends
- DUPLICATION AND CONSISTENCY: blocker -- F6; repeats in F18
- CODE QUALITY: none found: both Go hunks read, 3 lines each, no new function
- class completeness: craft pages, part rows, START.md, part_final_again and dashboard.yaml walked. Out of line: RULES.md:44, P21, the `existing` definitions

## Records on which two testers still part

| Record | One says | The other says | Fix |
|---|---|---|---|
| a bug marked "blocker" or "P1" | not ready | ready: the word is not "critical or major" | F1 |
| the only main part checked in part, or left out though it could be checked | ready, or not decided | after your checks | F2 |
| main parts clean, an ordinary part not checked (the sample's reminder email) | ready | after your checks | F2 |
| a small promised thing is absent (a sort icon), filed as low | not ready, "not there at all" | ready, "below major" | F3 |
| exit criteria with an item unknown, or not about testing | not ready | after your checks, or ready | F4 |
| a critical bug of another feature, new, caused by the change under test | not ready | ready with a note | F2 |
| a critical bug filed earlier inside the tested scope | not ready, it stands | ready, it was not "found" now | F2 |
| a red test with cause "not known", or an unconfirmed grave finding | after your checks | ready | F2 |
| an open question whose option (b) says only "this becomes a bug" | ready | after your checks | F7 |
| a template with "Pass / Fail" only | Fail for "after your checks" | Pass with a note | F12 |

They agree on: all checked and no bug; only medium bugs; no main part could be checked; a critical bug beside unchecked parts.

## Findings

**F1. Blocks. report.md:39,43.** The lines say "critical or major", but the factory's own default words are blocker, critical, major, minor (bug.md:131), and a project may write P1. `scale` of save.json already holds the common step; the page never points to it. Fix: in F2's text.

**F2. Blocks. report.md:38-42.** "Main part" is not tied to the plan's `weight`. "Could be checked" and "was not checked" leave a hole between lines 2 and 3. An unchecked ordinary part moves nothing and need not be named, though L-636IMT says "targets not checked" and P21 gives the middle word whenever cases went to the person. Failures without a cause and new faults outside the request have no line. Fix, replace lines 38-42:

> - The delivery word speaks for the testing only, and the release decision stays with the person. A request to test a product always gets one: the first line that fits the record. Severity here is the step of the common scale (critical, major, medium, low) the project's word stands for. The parts are the plan's targets and those a tester added; the main ones are those the plan weighs `main`.
>   - "not ready from the testing side": a critical or major bug stands in what this request tests, or elsewhere through the change under test, whoever found it and whenever;
>   - "not decided": no main part was checked; say what would decide it;
>   - "ready from the testing side once you finish the checks left with you": a part, or a check of it, stands under not checked; or a failure nobody explained, a finding nobody confirmed or an open question could turn out a critical or major bug; name each;
>   - "ready from the testing side": none of these.

The Lead's choice: if an ordinary part must not move the word, write "a main part, or a check of it" and add to line 43 "and each ordinary part not checked stands beside it".

**F3. Blocks. report.md:39 against :43.** "Something its sources promise is not there at all" has no size, so a missing trifle gives "not ready" while line 43 says bugs below major do not move the word. Fix: drop the clause (done in F2) and add to line 43: "A promised thing that is not there is a bug with its own severity; a main part missing is at least major."

**F4. Blocks. report.md:44.** "They decide the word where they say otherwise" gives no word for "not known", and an item outside testing ("product owner accepted") would make testing "not ready". Nobody is told to look for the criteria: onboarding.md:23 forbids collecting a definition of done and free_plan does not name it, so one run finds them and the next does not. Fix:

> - Where the project keeps a Definition of Done or exit criteria, the verdict lists each item as met, not met or not known, with the witness. An item about testing replaces the line above on the same thing; one not met gives "not ready", one not known "once you finish the checks". An item outside testing is listed and moves nothing.

And in A free_plan, after the document sentence: "The project's exit criteria, when it keeps them, stand in `sources`."

**F5. Blocks. report.md:56-58, state.go:566.** The owner's word on this very list is "в чате (не в отчёте)" and "Не хочу лишних вопросов от фабрики" (W-649LOQ). The new section puts lost checks in the report and asks whether the person accepts them. W-761IMT accepts "the reason and lost check" and names no place. The page also contradicts itself: "named here when a check was lost" against line 98, where an empty section "is never dropped". The regression section already names a place nothing checks. Fix: delete lines 56-58; restore the old header in state.go:566 and state_test.go:142; keep the `-- lost:` print, which reaches the chat. If the owner did choose the report, quote her words in the commit, drop the "accept that or want it back" sentence and write "no section when nothing was lost".

**F6. Blocks. factory/RULES.md:44**, a file this diff edits. It still says "the verdict has three words" and that `after_checks` "is never reached while a failure or a product gap stands". There are four words, and a medium failure no longer stops the middle one. Fix: "the verdict has four words and one reader; its word follows the lines of the delivery word in `craft/report.md`; ...". P21 says `no` on any bug or gap, so it now differs too. L-636IMT speaks of low bugs only; medium is the Lead's step. Proposed: the owner is told that medium bugs alone read "ready", and P21 changes on her word.

**F7. Before merge. A, `questions_open` of free_execute and free_final.** After "each with what it would mean for the result" add "(a bug: with its severity)"; in the sample (report.md), "(b) It must be refused: this becomes a medium bug."

**F8. Before merge. A, `lost` in both rows.** The field is also filled when nothing was lost ("or what makes it now"), and the print then reads "-- lost: TestB makes it now". A test deleted with its feature reads as a loss too. Fix: `how` gets "for one deleted or switched off: why, and what makes its check now"; `lost` is "<the check nothing makes any more and still needed, and how to make it by hand; else null>".

**F9. Before merge. A, both definitions of `existing`** list "changed, extended, merged or deleted", so a switched-off test may never be listed and its loss never said. Fix: add "switched off" to both, and to `action`.

**F10. Before merge. A free_plan and free_execute.** Onboarding allows the form to be the person's words (W-761IMT's own case), but the plan takes only "a template or a past one" and the executor obeys only a form in `sources`. Fix: "(a template, a past one, or the knowledge row with their words)".

**F11. Before merge. A free_plan.** A report the project wants with every task turns a `work` request into `work_checked` ("an artifact that will live on") and has no place in an `answer` plan, which holds no actions. Fix: add "It never changes the route, and an `answer` plan names none." A report as an action is also written twice, by the executor and by the last stage. Fix: "the final report is the last stage's: name only its form in `sources`".

**F12. Before merge. A free_execute, report.md:98.** A form that forbids additions, or has its own verdict words, is not covered; "keep its words" against the four words gives different answers. Fix in the executor row: "is added in its style where the form allows, else stands in the answer" (bug.md:13 already says "where it allows"). In report.md:98: "A form with verdict words of its own gets the nearest of them, never a pass for 'not decided' or for checks left, with the factory's word beside it."

**F13. Before merge. onboarding.md:25.** The named questions can now reach 11: eight topics, two test-file patterns, one on the split. The cap is ten. Fix: one question: "where cases, bugs and results go and which documents a task must leave, in what form".

**F14. Before merge. A free_plan, `tests_product`.** On the `work` route ("one observation asked for as such") it may be true, but no last stage runs and the gate is silent, against "always gets one". Fix: add "one observation asked for as such is false".

**F15. Before merge. RULES.md:3.** "A duty no code holds ends `(discipline)`" is not so: of 69 bullets 54 carry no mark, and they would now read as held by code. Fix: "`(discipline)` marks a duty a tool could hold and none does; an unmarked line says nothing of it".

**F16. Before merge. RULES.md:76.** The named test finds a verb no instruction names, which is line 77's rule. A subcommand outside the table is caught by the reverse test. Fix: merge 76 into 77 and name `TestNamedVerbsAreShipped` beside it. Lines with a partial holder, in line 82's form "(tool, in part: ...)":
- :17 `TestNextReturnsOnceThenDeadEndsDebtsAndDrops`
- :32 `TestStopAtEveryState`
- :91 `TestOneWriterPerRow` (knowledge rows)
- :101 the unreadable-input rows of `gates_test.go`

True as `(discipline)`: 13, 46, 65, 73, 74, 92, 106. Lines 13 and 46 name a null-outcome table that exists nowhere: drop those clauses.

**F17. Before merge. The commit** names no invariant and no walk of RULES.md headings, which RULES.md:106 and the new line 3 both demand. Fix: put both, with the `project differs:`, `free agent:` and harness answers, in the pull request text.

**F18. Before merge. Text that can go** (+2.2 KB, nothing removed; RULES.md:74). In free_final the rule "when is a verdict owed" stands twice: replace "Leave `verdict` out only when ... test the product" with "`verdict` is out only when step 2 gives none". The final row's long `lost` and `how` can read "as in work.json". F5 and F16 remove more.

**F19. Before merge. A free_final.** Only the executor is told where the project's form stands. Fix: "or in the form the request or the project sets (the plan's `sources` name it)".

## Spot-checks

- Old records: a save with no verdict is met only when a last stage ends; one return, then a debt (`TestWordProblemsAreReturnedOnce`, read).
- No tool for control bytes: a search for `IsControl` and `\x0N` over factory, forge tools, hooks and tests hits only input checks (that is its positive control). No tracked factory file holds such a byte today.
- "null-outcome table": only RULES.md:13 and :46; the same search finds `gate-rules` in data and code.

## Trail

- Read: the whole diff (golden.json by its stat only); report.md; onboarding.md:20-25; bug.md severity lines; A rows free_plan to free_final and the part rows; gates.go:283-305, 660-775; run.go:370-470; state.go:535-592; testing.go:180-275; verbs_test.go; the named records.
- Rerun: `go test ./tools/free -run 'TestVerdictIsOwed|TestWordProblems|TestExistingNotes'` -> `ok factory/tools/free 11.946s`.
- probe: gates.go `plan["tests_product"] == true` -> `!= nil`, `TestVerdictIsOwed`: control PASS, `outcome: killed`; status clean after. Two runs before it were `invalid` (my wrong `--package` path), so the cap of three is spent and the `lost` print was not probed.
- CI: no pull request found for the branch, so no CI run was read; the Lead opens one before merge.
