# Review: tests by the project's means and none extra (L-697CWD), the model of a cloud coordinator (L-696CWD)

Task t-11162JHC. Reviewed: `git show a1862bf1`; the merge d3066f54 on top is not reviewed. Every verdict proposes; acceptance is the Lead's.

## Verdict lines

- commit a1862bf1: blocker -- F1, F2, F3 and F8 block; `failure_class: capability`. The direction is right, the fixes are text only
- automate.md: blocker -- F1 (two orders for boundary values), F2 (the fold can drop a test with its own defect to catch), F3 (an unknown gives no test)
- test-code.md: fit_with_fixes -- F1 (its own example breaks the new line), F4, F11
- check-selection.md, red-analysis.md: fit -- pointers only; right once F2 is in
- brief free_plan: fit_with_fixes -- F5
- brief free_execute: fit -- the order stands at the right moment; it costs nothing where no autotest is written
- brief free_check: fit_with_fixes -- F7
- brief free_final: fit_with_fixes -- F6
- COORDINATOR.md, rule-origins.md: fit -- the one who starts reads this file; five cases moved, no rule text lost
- CLOUD.md: fit_with_fixes -- F12
- calibration.md K18: fit_with_fixes -- F9
- cause file: fit_with_fixes -- F10, and F8 lands there
- Q1 fit to the words W-859CWD and W-861CWD: fit_with_fixes -- both halves are answered; "cover the needed scenarios" is weakened by F2 and F3
- Q2 silent points: fit_with_fixes -- the silent cases are F3 (cannot tell), F6 (last stage disagrees)
- Q3 seams: fit -- additive lines, no order changed
- Q4 class completeness: fit_with_fixes -- the page's own two examples were not walked (F1)
- Q5 tests: fit -- no new test; the golden briefs carry the four texts
- Q6 DUPLICATION AND CONSISTENCY: fit_with_fixes -- F11; the contradiction with `test-design` is F1
- Q7 CODE QUALITY: fit -- no code; the longest new line (automate.md, "As many tests as") is about 1,000 characters and each sentence is used
- Q8 hygiene: fit -- 0 carriage returns in the diff
- Q9 ratchets: fit -- no row added or raised; the CI run of the branch was not seen (`gh run list` printed none)
- Q10 architecture: fit -- no field, reader or writer changes; the commit names no AR-n and touches none
- VARIETY: fit_with_fixes -- nothing stops a stage; F3 is a silent default on an unknown
- Q11 role's judgment in code: fit -- all judgment stays with roles; no phrase list
- Q12 one road: fit -- no language, project or harness branch; web words in one line, widened in F4
- factory node: blocker -- F8: no `project differs:`, `free agent:` or harness answer in the commit, card or cause file
- otherwise: fit_with_fixes -- cases tried: a value that may or may not share a path (F3), a person who wants one test per case (F3), a member that hides the red (F4), route `work` that renames a test (F5), a flaw the last stage thinks wrong (F6), a project with no rules file (F4)
- class completeness: axes walked: the neighbours in both pages, the feed rows, onboard, levels, test-design, check-selection, regression, test-case; result under Seam and class notes
- probe: none -- text only, no new code behaviour

## Findings

**F1. Blocks. The new line forbids rows that `test-design` orders and that the page's own example shows.** automate.md: "a row of a parametrised test counts as a test ... where you find none, drop it". test-design.md: "at each edge of the range, three values: just below, at and just above". In the test-code example (1 to 40 characters) a limit wrongly set to 38 turns rows 39 and 40 red; a limit of 39 turns 40 red; no wrong edge turns 39 alone red, nor `aa`. So the critic line files a finding on the page's own example, and one executor drops what another writes.

Replace in test-code.md "The values a test takes come from its check, which chose them by the `test-design` page;" with:

> The values a test takes come from its check, which chose them by the `test-design` page; of the three values at an edge, the two between which the outcome changes are rows, and the third is a row only where its outcome is its own, else a look (a wrong edge already turns one of the two red);

In the example delete the rows `limit-minus-one` and `lower-limit-plus-one`, and begin its introduction:

> One setup and action, four cases, one parametrised test; each parameter id names its case, the count is asserted before unpacking, and the refusal check carries a control (a profile form whose display name takes 1 to 40 characters; at each edge the two values between which the outcome changes, the empty name being the value below the lower one):

automate.md, Examples, has the same fault ("five cases that differ only by the entered term"). Replace that clause with:

> five cases that differ only by the entered term and the expected date, each term with a rule of its own, are one parametrised test with five parameter names;

The other way, the Lead's choice: keep the three values as one set. That needs an exception in five lines.

**F2. Blocks. The fold can remove a test that guards something else.** "another stays only where its scenario could stay broken after that cause is fixed". Input: a broken session cookie turns red both "the cart survives sign-in" and "the order total is right". The total is right once the cookie is fixed, so by this line its test goes, and a later fault of the total has no test. The line before it judges by a defect of its own; this one judges by today's cause. The folded test's red output is also the evidence of its way in the bug, and nothing keeps it. Replace the whole line with:

> - One cause, one red. When your new tests are red by one confirmed cause, keep the plainest, at the lowest level that shows it, before you hand them over. Another stays where it has a defect of its own to catch, and you name it: a wrong change that would turn it red once this cause is fixed, or a place a partial fix would leave broken. The bug still lists every way the fault shows, with the output of the red run that showed it. It is folding your own new tests, never hiding a red: the kept test asserts the requirement and stays red.

**F3. Blocks. "I could not tell" becomes "no test".** "gets a test of its own only where a source, the code path or a look shows that the product treats it apart". Input: three screens, no access to the code, one look on each, all green: nothing shows a difference, so two screens lose their test and nobody is told. The number is also fixed with no road for the person's word ("a test for each case, please"). Replace the first three sentences of the line with:

> - As many tests as cover the scenarios that matter, none extra, unless the person or the project sets the number (a test for each case); a row of a parametrised test counts as a test. Each one earns its place by a defect none of your others would catch: name the wrong change that turns this one red and leaves the others green, and where you find none, drop it or fold it into the one that catches it, and say in your account what is then looked at by hand only. One more entry point, role, state or value gets a test of its own only where a source, the code path or a look shows that the product treats it apart, or where you looked for that and could not tell, which you say; ways in that share one path are automated once, at the lowest level that shows the path.

**F4. Fix before merge, does not block. No room for a said deviation, and none for a project without rules.** "What a member there does, your tests, helpers and hooks do through that member, however small". The same page's last example is a deviation past a member that "retries on 5xx and would hide the red"; the new critic line makes it a finding. "raw ids, routes and address checks" are words of a web page only. Replace the last two sentences of that line with:

> What a member there does, your tests, helpers and hooks do through that member, however small it is: one click, a one-line address check. Only a member that would hide the red, or is itself under test, is passed by, as a said deviation. Where the project has no such rules or classes, say so and follow its existing tests. When the tests are written, search your own files for raw locators, routes, requests, commands and address checks, and put the member in place of each that has one and no deviation said.

In the self-check line, and in the critic line (craft-pages.yaml, then regenerate), put after "in a test, a helper or a hook" or "however small)": `with no deviation said`.

**F5. Fix before merge, does not block. The plan rule contradicts route `work` and may push out a look at the product.** "A plan with an action that writes or changes autotests also has the page `test-code` among the pages of one checker group". Input: "rename this test", route `work`: `checks` must be empty, and `gates.go::checksProblems` refuses a plan that has them. And with "about 3 pages a checker" the new page can take the place of, say, `concurrency`: fewer looks. Replace with:

> A `work_checked` plan with an action that writes or changes autotests also has the page `test-code` among the pages of one checker group, added to the pages about the product and in place of none: that checker reads the tests the executor wrote.

**F6. Fix before merge, does not block. The last stage has no move for a flaw it thinks wrong, and no limit on "put right".** "a flaw a checker shows in the autotests is put right in them and what you changed is run". Input: a checker calls a test extra, wrongly: the last stage deletes it, and no list shows that (`existing` holds only older tests). Replace that clause, up to "and an autotest you write", with:

> a flaw a checker shows in the autotests this request wrote or changed is put right in them, never by making a test check less or expect what the product does today; a test is taken out only where you can name the one that catches the same defect; what you changed is run and the output kept; a flaw you do not agree with is left as it is and named in the answer with your reason;

**F7. Fix before merge, does not block. The new kind of row reads as part of "a question for the person".** "a question for the person, on a page about writing a flaw of what the first tester wrote (...)". Also, test-code.md says every new test "is probed by the critic", and this checker may not edit. Replace with:

> a question for the person, a flaw of what the first tester wrote (on a page about writing: the file and the place, what is wrong, how it should stand), or clean. A test you break on purpose to see it fail is a copy under `%(task)s/checks/`; where the runner takes none from there, the probe is `impossible`.

**F8. Blocks by the factory's own rule (RULES.md, Universality across projects).** Add to the cause file, after F3 and F4 are in:

> project differs: how many tests -- the person's or the project's word is followed; where the project's test rules and classes stand and what they are called -- the performer finds them; a project with none -- its existing tests are followed and that is said; a surface with no screens -- the page speaks of any interface.
> free agent: no worse: the same rights and tools, two pages read and one checking step more, only when autotests are written. Harness: text of pages and briefs only, no harness named.

**F9. Fix before merge, does not block. K18 cannot see a plan that forgot the page twice.** "plans with an action whose `pages` hold `test-code` and no checker group that holds it": an action `write-test` with `pages: ["automate"]` is not counted. The count also reads the plan, not the two faults the owner named. Replace with:

> and last plans with an action that writes or changes autotests, judged by its `id` and `what` and not by its `pages`, and no checker group that holds `test-code`

Add to the cause file: "K18 reads only the plan; extra tests and passed-by members are read by rows 7 and 11 (c) of the next comparison."

**F10. Fix before merge, does not block. The cause file leaves out a fact against its first cause.** The executor printed `core/pages/BasePage.ts` with `expectUrl` in it, then checked the address by hand. So reading alone did not help in the request either, as item 8 says of story-2. Add to item 2:

> The executor did print `BasePage.ts`, where `expectUrl` stands, and still checked the address directly: seeing the member was not enough here either, so the search of one's own files and the checker carry the weight.

**F11. Fix, does not block. One sentence stands in too many homes.** On test-code each self-check line already is "a criterion for the tests critic" (its own critic list), so its two new critic lines repeat the two new self-check lines. Drop those two rows of craft-pages.yaml and end the second self-check line with "Name the test that already catches it." If dropped, F4's words go into the self-check line only.

**F12. Fix, does not block. What the cloud session does after its first message is unsaid.** "the starter then restarts it on the Lead's model or lets it go on": a session may wait for a reply that cannot come. Replace with:

> On the Architect's model with a Lead-class task its first message says so, naming the model, and it goes on without waiting: the starter restarts it on the Lead's model or lets it run.

replacement texts: F1 to F10, F12 re-read in place; F11 has no block of text. Inputs followed: limits 38, 39, 41 and lower limits 0 and 2 on the four rows; a price step 99/100/101; the cookie case; six session tests on one path (one stays) and on three handlers (three stay); routes `work`, `work_checked`, a tests-only request with one group. not re-read: none

## Edges

- E1: yes, by F2 and F3; F5 for looks. "This limits tests, never looks" is clear and holds
- E2: the guard "confirmed cause" agrees with red-analysis (a suspected cause keeps separate bugs), and "stays red" agrees with "not turned off"; the gap is F2
- E3: contradiction, F1. Invalid values are safe: each is its own class and fails alone
- E4: no framework or rules, F4; no page objects or an API: "every screen or interface" covers it; a command line: F4; a rule against the page: the page's opening paragraph settles it, except the number of tests, F3
- E5: no cost: all three orders hang on writing an autotest. A tests-only request: one group with `test-code` passes the gate; the tied pages are not asked
- E6: no clash with "no page goes to both" or the tied pages: r-89cd1e10 would hold 3 and 3 pages. F5 for the rest. Each page is one step, as the cause file says
- E7: it may weaken one, F6. Its rerun is recorded: `runs.jsonl` when `tests_product` is true, `tests[].run` of save.json always
- E8: clear that the checker edits nothing ("Do not edit them", "You write nothing outside"); disagreement is F6
- E9: met by the one who starts (COORDINATOR, Tiers and roles). First message: F12. Five cases: each stands in rule-origins.md under the same heading, whole
- E10: both claims hold; see Spot-checks and F10

## Pass by factory/RULES.md

- Minimal code: craft lines and briefs, no tool; right order
- Refusals and doors; Text shown to a person: no refusal and no question added
- Contracts between code and roles: `pages/automate.md` and `pages/test-code.md` are given by path and stand in the record (33 pages in r-89cd1e10); F5 meets a gate
- Identity and evidence: F2 (the output of a folded red)
- Delivery and reporting: F6 (a removed test is said)
- Measurement and money: price named as an estimate; F9
- Writing factory code: added tersely but for F11; the cause is named; no model bound
- Universality across projects: F3, F4, F8
- One action, one way: the count has one home, automate.md, with pointers; F1 is the second voice
- Continuity between stages: the row "flaw" has a reader, the last stage; F6 completes it
- Changing the factory: the commit names no invariant and no pass; this list serves

## Seam and class notes

- levels.md joins checks, not tests, and stays. regression.md, test-case.md: no line on the number of tests. test-design.md needs no edit with F1: its three values stay for looks
- feed rows `feed_first`, `feed_next`: the second already says "on what the first tester wrote by it"; onboard writes no tests
- The answer turn runs the free_execute brief again, so its tests are covered by the same order (7 tests of the last stage and 5 of the answer turn came after the checkers)
- The change of behaviour is not proved until a live run; the cause file says so honestly

## Spot-checks

- Claim 1, the executor opened neither test page: holds. Its one call on craft names `bug.md`, `report.md`, `questions-to-person.md`. Control: the same search finds `deep-look.md` opened by the planner and `test-design.md` by a checker; the headings of both test pages are in no worker's tool result
- Claim 4, 12 of 33 after the last checker: holds. save.json counts 15 and 18 new tests; runs.jsonl shows 21 before the checkers, then 7 and 5 launched for the first time; the last stage wrote `cart-session` and `cart-consumers`, the answer turn `cart-rules`
- Claim 3: plan.json groups are as quoted; "spec.ts", "test-code", "expectUrl" occur 0 times in both check files, while "the first tester" occurs 7 and 5 times (control)
- The rules file: named by the planner only when it wrote the plan; opened by nobody. KN-19 names the file and not `expectUrl`
- F1 twins: "limit-minus-one" stands in the factory once, in test-code.md

## Trail

- Read whole: factory/RULES.md, factory/craft/automate.md, factory/craft/test-code.md, the cause file; the four briefs and the feed and part rows of factory/data/assignments.yaml
- Read in part: factory/craft/test-design.md, levels.md, check-selection.md, red-analysis.md, factory/data/craft-pages.yaml, factory/data/free-stages.yaml, factory/tools/free/gates.go, factory/tools/free/brief.go, forge/COORDINATOR.md, forge/CLOUD.md, forge/calibration.md (K18), forge/rule-origins.md, forge/worklist.yaml (two cards), measure/runs/20261226-story-thin-3/README.md
- Request record: plan.json, work.json, save.json, runs.jsonl, stages.jsonl, 1.md, 2.md; raw-0.jsonl and raw-1.jsonl by tool inputs and by yes/no searches of results
- `words.py show` for both words; `refs.py check`: `refs: green`; `git show a1862bf1 | grep -c <CR>`: 0
- Not looked at: the story runs' records (claims 5 to 8), the two cloud probes (only the card's note), CI
