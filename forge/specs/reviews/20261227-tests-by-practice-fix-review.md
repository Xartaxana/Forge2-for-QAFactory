# Re-review: the twelve fixes to tests by the project's means (L-697CWD, L-696CWD)

Task t-11163JHC. Reviewed: `git show ac64a623` only, against 20261227-tests-by-practice-review.md. Every verdict proposes; acceptance is the Lead's.

## Verdict lines

- commit ac64a623: fit_with_fixes -- F1 to F12 are closed, nothing blocks; N1 to N6 are text fixes for this round
- F1: closed -- all three texts in place, two rows out; too wide for a range with one edge (N2)
- F2: closed -- word for word; `bug.md` still orders the other way (N4)
- F3: closed -- word for word; its "could not tell" needs a bound (N3)
- F4: closed -- word for word; the critic line went with F11
- F5: closed -- word for word, golden brief too
- F6: closed -- word for word; one clause forbids a right correction (N1)
- F7: closed -- word for word
- F8: closed -- the three answers stand in the cause file and match the pages
- F9: closed -- K18 judges by `id` and `what`
- F10: closed -- the fact stands in item 2
- F11: closed -- two rows out of craft-pages.yaml, the page regenerated; one sentence of the cause file is now stale (N5)
- F12: closed -- word for word
- E1: fit -- no difference from the prescribed texts
- E2: fit_with_fixes -- N1, N2, N4
- E3: fit_with_fixes -- N3
- E4: fit -- the look is kept, the example runs and counts four
- E5: fit -- whole and in order; the content of one clause is N1
- E6: fit_with_fixes -- the road works; the broken copy should not stay (N6)
- E7: fit -- every reader still meets both questions
- Q1 fit to the words W-859CWD and W-861CWD: fit_with_fixes -- extra tests can come back by N3 and N4
- Q2 silent points: fit_with_fixes -- N1, N6
- Q3 seams: fit -- sentences replaced in place
- Q4 class completeness: fit_with_fixes -- N4: `red-analysis.md` got the pointer, its twin in `bug.md` did not
- Q5 tests: fit -- no new test; golden briefs and How checked blocks match their sources (go test ok)
- Q6 DUPLICATION AND CONSISTENCY: fit_with_fixes -- N1, N2, N4 are second voices; F11 removed two copies
- Q7 CODE QUALITY: fit -- none found: text only
- Q8 hygiene: fit -- 0 carriage returns and no Cyrillic in the added lines
- Q9 ratchets: fit -- no row added or raised in the diff; no CI run of the branch was seen
- Q10 architecture: fit -- no field, reader or writer changes; no AR-n touched
- VARIETY: fit -- nothing stops a stage; an unknown is now said
- Q11 role's judgment in code: fit -- all judgment stays with roles
- Q12 one road: fit -- no language, project or harness branch
- factory node: fit -- all three answers given (F8)
- otherwise: fit_with_fixes -- cases tried: a test that is too strict (N1), a rule with one edge (N2), a stand with no code to read (N3), a runner that takes no copy (fit), a project with no test rules (fit), route `work` (fit)
- class completeness: axes walked: every place in factory/craft and factory/data on three values, one cause, a manifestation's test, and every brief naming the two pages; result: N4
- probe: none -- text only; the page's own example was run in scratch instead (Spot-checks)
- replacement texts: N1, N2, N3, N4, N5, N6 re-read; not re-read: none

## Findings

**N1. Fix before merge, does not block. The last stage may not correct a test that asks too much.** Surface: brief `free_final`, factory/data/assignments.yaml:27 and golden.json. "never by making a test check less or expect what the product does today". Two inputs:

- a test compares the whole object where the requirement says only that the given values are kept. test-code.md:26 calls that "the test's defect: narrow it"; narrowing makes it check less, so the brief forbids it
- a test expects 25.62, the requirement's rule gives 25.63, and so does the product. The right value is what the product does today

In both the false red stays, and no checker comes after. Nor is it said where a removed test is told, while `tests` counts "every autotest any stage ran". Replace from "a flaw a checker shows" up to, not including, "what you changed is run" with:

> a flaw a checker shows in the autotests this request wrote or changed is put right in them, by the source of what the test expects: never by making a test check less than that source asks, or expect what the product does today with no source that says so; a test is taken out only where the answer names the one that catches the same defect, and it leaves the counts of `tests`;

**N2. Fix before merge, does not block. For a range with one edge the third value has a defect of its own.** test-code.md:39: "the third is a row only where its outcome is its own, else a look". Input: "free delivery from 100", rows 99 and 100. With the product line wrongly `== 100` both rows stay green; only 101 turns red. By automate.md:20 the row 101 earns its place; by this line it is out. The page's example is safe: its other edge gives the further value. Replace "and the third is a row only where its outcome is its own, else a look (a wrong edge already turns one of the two red);" with:

> and the third is a row only where its outcome is its own, or where no other row takes a further value on its side of the edge (a limit coded as "exactly equal" leaves the two green), else a look (a wrong edge already turns one of the two red);

**N3. Fix before merge, does not block. "Could not tell" has no bound.** automate.md:20. On a stand with no code to read, a few green looks never show whether two screens share a path. So every screen, role and state gets its own test, with a sentence added. "Three screens by two states is not six tests until each can fail alone" pulls the other way, and the reader cannot tell which wins. Replace "or where you looked for that and could not tell, which you say;" with:

> or where you looked for that and could not tell: then one test for it, added and never multiplied by another list, and you say so;

Three screens by two states, all unknown: one screen with its two states and one test for each other screen, four and not six. No screen loses its test.

**N4. Outside the diff by its file, does not block; the same round should take it.** bug.md:48 orders for each manifestation "its own test", against "keep the plainest" (automate.md:21). The executor must read `bug.md` before its first bug, so the older order does reach it. Replace "its own input, steps from its own start and its own test, and every reproduction path found" with:

> its own input, steps from its own start and its own test (or, where the tests of one cause were folded as the `automate` page says, the output of the red run that showed it), and every reproduction path found

**N5. Fix, does not block. A stale sentence in the cause file.** "What was changed", first item: "Both also as questions to oneself and as lines the critic reads by." After F11 the rule on members has no critic line of its own. Replace with:

> Both also as questions to oneself, which on `test-code` are the critic's criteria too; on `automate` the number of tests is also a critic line.

**N6. Fix, does not block. The broken copy stays where a runner may find it.** Brief `free_check`, assignments.yaml:22. The copy lies below the project root; where the project's runner collects tests from the whole root, the last stage's run takes the broken copy as a red (estimate, not verified on a runner). After "is a copy under `%(task)s/checks/`" add:

> , taken away once the output of its run is kept

## Edges

- E1: a script searched the files for the 13 quoted blocks of the verdict: each found whole in its place
- E2: with test-design: its three values are kept for checks and looks, and its self-check allows "or left with a reason"; test-code gives it. With red-analysis: "how many of its tests stay is on the `automate` page" agrees. With test-doubles: no clash. With the briefs: N1; the Runs part already says a broken copy "is no line", which agrees with F7
- E3: partly: the wrong change must still be named and lists are not multiplied, but on a black-box stand the unknown wins (N3)
- E4: "else a look" keeps it. The example has four rows, says four, and passes on a right product
- E5: read whole; the order is right and nothing of the old sentence is lost
- E6: it works. A copy that cannot load there (relative imports, a runner tied to its folder) is `impossible`, the same word and meaning as in test-code.md:13
- E7: the readers in this tree are the executor and the last stage (told to read the page whole) and the free checker (handed it whole). Both self-check lines stand there, and the page says each is a critic's criterion. No reader takes the critic list alone: only pages_check reads `critic_criteria`

## Seam and class notes

- A test the executor folded may still be counted by the last stage under "every autotest any stage ran": older than this diff; N1 settles only the last stage's own removals

## Spot-checks

- The page's example, run in scratch with a small fake: right product `4 passed`; upper limit 38 or 39: `limit` red; 41: `limit-plus-one` red; lower limit 0: `empty` red; 2: `lower-limit` red; upper check `==`: `lower-limit` red.
- One edge at 100, rows 99, 100, 101: `>=99` turns 99 red, `>=101` turns 100 red, `==100` turns only 101 red (N2)
- "limit-minus-one", "lower-limit-plus-one", "six cases": 0 hits in factory/. Control: "three values" by the same search gives hits in test-code.md and test-design.md

## Trail

- Read: the whole fix diff; automate.md, test-code.md, test-design.md; the briefs free_plan, free_check, free_final, and the autotest clause of free_execute; the cause file; the first verdict; bug.md, red-analysis.md, test-doubles.md by search hits; gates.go 680-790
- Run: `go test ./tools/rows ./tools/pages_check`: both `ok` (cached); `refs.py check`: `refs: green`; `git show ac64a623 | grep -c <CR>`: 0; `words.py show` for both words; `gh run list --branch w/tests-by-practice`: printed nothing
- Not looked at: CI, a live run, the story branch's briefs, the first commit beyond the changed lines
