# Rework of the story after the fourth thin pass: the brief for the designer (L-714CWD, L-698CWD)

The owner, 28.12.2026 (W-896CWD): not merged now, first a small rework. The work goes into branch `w/story-road` (worktree `C:/QAFactory/forge2-wt/story-road`, head d90cc67d7); draft PR 344 stays a draft.

End state: a story that loses no holding requirement under another fault's label, says what it left out and what a bug kept it from checking, writes about as many tests as it needs, and starts only by its own command. Success is read off the next pass, which the owner has not ordered yet: row 5 not below the free agent's in both stories, tests nearer 50 than 96, price within five times the free agent's (the fourth pass: 5.63 and 5.67), no result of rows 1 to 4 and 6 lower.

Facts, each with its carrier:
- The verdict and the numbers: `forge/specs/reviews/20261228-thin-pass-4-stage2-pass-line.md`.
- Lost requirements: `forge/specs/reviews/20261228-thin-pass-4-lost-requirements.md` (t-11407CWD). One label for a row of several facts: 7 of 14 and 9 of 18 losses. Read and left out in silence: 6 and 6.
- Tests: `forge/specs/reviews/20261228-thin-pass-4-tests-needed.md` (t-11408CWD). Needed 51 of 96 and 44 of 65; the excess is parameter rows (35 and 15). Both plans held about the same number of expected results.
- Prices per stage: `forge/specs/reviews/20261228-thin-pass-4-stage2-rows8-10.md`, Row 9.
- The three roots only one story found came from the second tester, none from the plan: `measure/runs/20261228-story-thin-4/README.md`.

Память: лишние тесты; команда стори; метка требования / extra tests; story command; one label -- W-893CWD replaces W-627LOQ (the factory decides story or free by itself) and closes the choice W-628LOQ kept as a node (L-495LOQ); W-861CWD, W-863CWD, D-149CWD and L-697CWD on extra tests stand: a test is judged by the expected results its asserts prove, not by a count; none on one label per requirement row.

## The items

1. **The command (W-893CWD).** The story runs only by its own command (`qa-story`, already in `factory/data/craft-pages.yaml`). By the ordinary command every request goes free: its text neither chooses the story nor asks which of the two is meant. The story command's `about` and `entry` lines also stop inviting an agent to choose it from the person's words. Every text that says otherwise goes with it: START.md, README.md, `docs/story.md`, the golden files. A harness with no commands needs its road to the story too: the person names it.
2. **Corrected lists (W-894CWD).** When the requirement list or the check plan changes after the person's reply, the story shows the changes only, once more, and waits, also when that reply said to go on. A lift of the stops for good (`stops.*` in project knowledge) stays as it is. Rule which code or text holds this: in the fourth pass one leading agent closed the stop itself by `free said ... --option go_on`.
3. **One fact, one label.** A requirement whose behaviour holds is never shown broken for another fault. The label stands per behaviour: either the row is split when a bug breaks one part of it, or the report names the part that holds and the part that is broken, each with its own word. Choose one, with its cost.
4. **What was left out.** The source step says which behaviours it read in a source and left out of the requirements, and why (another feature, out of the story's reach), in few rows, not one each. The plan's critic already asks whether a source says something no requirement holds; its answer must show in its closing row.
5. **What a bug kept from being checked.** The report names every expected result not checked because of a bug, with the bug, and says whether a test or a written case waits for the fix; where neither exists, the tester writes the case. An unrun part inside a row of the summary counts as unrun in the section on what was not checked. When one road is closed by a bug and another known road leads to the same place, the check goes by the other.
6. **Number of tests.** Two texts contradict each other: `craft/test-code.md` ("each invalid value is its own parameter") and `craft/automate.md` ("none extra"). Values one rule of the product refuses alike are one test, still showing each value's failure by name. The "wrong change" that saves a test is one the code or a look shows, not one that can be imagined. The critic weighs surplus as it weighs gaps: an extra row can be sent back, and a missing row of a value an existing test's rule covers is no gap. The planner names the project's own lower tests that already hold a rule. These pages also serve the free request: say what changes for it.
7. **What the plan did not see.** Two checkouts of one cart, a line removed in another open tab, the return to an interrupted act after a detour. The plan's text already asks for the act twice, two at once and another state. Say why it did not reach these, and change the smallest thing, in general words that fit any product; no list made from this product. No change is a legal answer, with its reason.
8. **Small faults.** L-711CWD (the report step's text contradicts itself on `plan.json`); L-712CWD (`save.json` is older than the last reply); a revised check whose expected results get new numbers loses its results in the join (story-2's CHK-47 and CHK-48: check that it is so first).
9. **The machine's shared tools.** thin4-story-2 ran the project's own browser install, which removed two shared browser builds, and wrote over a file in the shared temporary folder. The free road already names acts that wait for the person's word: say whether the story's steps carry that text and whether it covers this.
10. **Price.** Without the last round after the answers the stories would stand at 4.85 and 4.86 times. Name what in items 1 to 9 costs more and what costs less on every run, and one cut worth making that loses no result.

## Limits

- Texts first; code only where a text cannot hold it. The owner wants little code (W-794CWD), and the branch already stands at about 2,500 net lines.
- Universal: no word of this product, of its language or of its runner enters `factory/`.
- No second road for an act that has one; a rule stands in one home.
- The next pass and the merge are the owner's.
- `craft` page changes reach the free request: its behaviour changes only by items 1, 6, 7 (the page `test-design`) and 9 (`part_safety`); so the next pass has one plain request of the same package beside the two stories (D-173SKE).
- What the designer cannot settle comes back as a fork with options, never decided.

## Added 28.12.2026: the owner's replies (the five words of this date after W-896CWD in forge/owner-words.yaml)

These words rule where they and the items above differ.

**Item 3 becomes the trace.** From EACH requirement (never a row of several) to the test case that checks it (one case may check several when the steps are the same), to the autotest's assert or parameter row, to the report. A requirement comes from a document or from the product's general logic, and the second kind is marked as an assumption everywhere it is shown, the report included.

What holds this back today, measured 28.12.2026 on the live rows of the two records (a row that is ended or replaced left out):

| | thin4-story-1 | thin4-story-2 |
|---|---|---|
| requirements | 50 | 40 |
| checks / expected results | 36 / 84 | 37 / 82 |
| of them in a check that names several requirements | 21 / 57 | 22 / 48 |

`checks.requirements` is a list and `checks.then` is a list, and nothing says which expected result proves which requirement. `factory/tools/record/trace.go::Trace` prints all of a check's requirements beside each of its expected results. From the expected result on, the trace is whole (`links`: test and assert). So a fault in one expected result breaks every requirement of its check. This is the join to close: each expected result names the requirement or requirements it proves; a requirement's word is counted from its own expected results only, by code. The story's results then show the whole chain in the project's words, a line per requirement: its source or "assumption", its cases, its asserts, its outcome.

The old factory had it (`C:/QAFactory/QAFactory/qa-factory/`, read only): `scripts/traceability.py` and `references/artifact-contract-results.md`, "Traceability": one row per requirement, case and group of expected results, rendered by code into the report's appendix; every requirement of the register is present. Take the idea, not the closed lists nor the size.

**Item 4 is stricter.** Leaving a requirement out in silence is not allowed. One that is unclear, contradicts something or is awkward in another way becomes a question to the person. One that belongs to another feature is named with its reason in what the person sees at the first stop, so that they can take it back in; it is never only a row in the record.

**Item 5 is stricter.** A blocked check is seen in the report as blocked, with the bug that blocks it, apart from "failed" and "not run". The case is written, and where possible the autotest too, with its assert for the blocked result: it falls earlier for now, on the other bug. The old factory's form of it: `references/artifact-contract-automation.md`, `blocked_by_check` with `blocking_check`. How a test that falls before its assert is recorded for the results it never reached is part of the ruling.

**Item 6, the reds of one cause.** Several tests may show one cause when it reaches several places or ways of reproducing it: a wrong button caption on ten buttons of different pages is checked in all ten. This is rare. So a second red of one cause is kept when it stands at another place or another way in that can stay broken after the first is mended, and is surplus when it repeats the same place and way with another value. The wording must keep both halves.

**Limit on code.** The items above need some code (a field, the trace, the outcome of a requirement). The ceiling of the story's code is the owner's (W-878JHC, 2500 lines; the branch stands at about 2,512 net). The spec names the net lines of each node, what can be removed to pay for them, and, when it cannot be paid for, returns it as a fork for the owner.

## Added 28.12.2026, second: the owner's words W-903CWD to W-906CWD

Facts: `forge/specs/recon/20261228-old-critics-against-story.md` (the Lead's pass over the old critics, and where the five missed behaviours were lost).

**Item 6, the form of a test.** No repeat at all: another value is a parameter, or one more assert, never another test body. "Each invalid value is its own parameter" is rewritten: every value is tried, not each by a test of its own; what counts is the assert. The rule on placing asserts so that none blocks another stands in one home, whole: the framework's non-stopping form for independent asserts; without one, independent asserts before the one that can stop the test; a soft check never followed by a read that is junk after its failure; what a red still blocks is recorded as blocked (item 5). With it, "a case expected red never shares an instance with another" is judged anew: it is needed only where the red would hide the rest. When a value is a parameter and when an assert is part of the ruling: a parameter where setup and action run again for each value, asserts where one setup serves many.

The numbers of the tests reading say "surplus parameter rows" (35 and 15): they already ARE parameters; the test bodies are 47 and 43. Do not read them as copied tests.

**Item 11, the critic optimises.** For each new test the critic asks: can it be a step or an assert of another test, a parameter of one, or part of an existing one? The answer is `join`, with the place, or `keep`, with the reason, and a `join` can be sent back. The same question is asked where it is cheapest, before the tests are written. The critic also judges the cases by the page they were written by, and the placing of asserts. Take from the table of the recon file what fits; the old machinery stays out.

**Item 12, the plan has no second reader.** The old factory had a critic of the plan. Weigh: (a) a critic of the plan before testing; (b) the planner's own closing look with the questions of the table; (c) the critic at the end asks whether each check still asks what its target asked. Price each per story; the story stands at 5.6 times against the ceiling of 5. This choice is a fork: return it with a recommendation.

**Item 7 grows by the five behaviours of the recon file.** Causes to answer in general words: extremes of the data a feature reads, not only of the field a person fills; a limit on what adds up, not only on one request; "while" kept as "while"; a check that still asks what its target asked; an expected result that says what the person needs to know.

## Added 28.12.2026, third: the owner's words W-907CWD and W-908CWD

They correct two lines above.

**Item 6, values.** A value of another equivalence class is not surplus, also when one cause turns all of them red: for a field where every invalid value becomes 1, the values -1, 0 and a text are three valid parameters of ONE test. So "surplus when it repeats the same place and way with another value" holds only for a second value of the SAME class (the edges of a range are classes of their own, as `test-design` says). The surplus counts of the tests reading (35 and 15) were made without this rule: they are an upper bound, not a target, and "nearer 50 than 96" in the end state goes. What the story owes instead: no second test body for the same setup and action, and no second value of one class.

**Code size.** The number of lines is a guide and must not make the factory work worse. The paragraph "Limit on code" above no longer asks for a fork: state the net lines of each node, prefer the smaller form of two equal ones, and drop no part of the trace, of the blocked checks or of the critic to save lines. W-794CWD (little code, no harness) stands as the direction.

## Added 28.12.2026, fourth: W-909CWD, W-910CWD and the Lead's rulings on the draft

**The plan's critic comes back (item 12, F4).** The owner: this is why a critic stood there before, and perhaps it is worth bringing back whatever the price. Ruled by the Lead: the story gets a critic of the plan, a fresh context between the planner and the person's second stop, so that the person sees a plan already read by a second pair of eyes. The critic at the end keeps its short question (TP2). TP1 falls away where the planner's page already asks the same of itself. To choose in the spec, not as a fork: (A1) the critic puts the rows right itself, in one pass, and each change is shown at the stop with why; or (A2) it returns findings to the planner, which needs a second `back` beside the one `factory/tools/free/back.go` allows. Weigh independence, price, code and what the person sees. Its page is the one the planner worked by, and it opens the sources and the code on its own. What it asks is in the recon file's table: each target has a check as strong as it, each requirement a check or a reason, limits and extremes, the level, what could break, a hypothesis for each row, and whether the requirements leave out something the sources say.

**Boundary values (item 7).** The owner supposes that a text of ours ties boundary values to entry fields, while they belong to equivalence classes. It holds by the text, `factory/craft/test-design.md` at d90cc67d7: the rule under Boundary values opens with "a class is an ordered range", but all that makes it concrete speaks of what is entered: "not every edge of every field", "the field's data type", "edges on an unordered field", "one fixed list of values for every field", the entry "Edges of input: the field's limits", the example with the seats field; and "Where bugs hide" names no data that is only read. So the page is reworded at its root, not by one more clause as T7.3 has it: classes are drawn for every datum the behaviour depends on (entered, read from a store or another service, computed, accumulated, a count, a time), and each ordered class has its edges, zero, empty and largest among them. The example gets one datum nobody enters. Of the four runs only the plain request found the free book (its test in `outcome-c`, `cart-consumers.spec.ts`); it had the same page, and its plan gave it to a separate checker together with concurrency and API pages. The free agent has no test of it.

**F1**: (a), the bullet on shared tools stands in `part_safety`.
**F2** goes to the owner. Until the answer the draft stands on (b), as today; TF2 stays written, ready to be put in.
**CHK-47 and CHK-48**: confirmed by a run of `--trace` on a copy, 28.12.2026: all six expected results have their results. No change.

## Added 28.12.2026, fifth: W-911CWD, W-912CWD

**F2 is (a)**, the owner's yes: the open questions are asked at the end of the check, before the report; TF2 goes in, and its lines in `docs/story.md`.

**The critic of the plan** judges by the page the planner worked by: the recon file's last table compares the old critic line by line. The page already holds almost all of it. Its assignment names the page's self-check and "How checked" and adds three questions: a branch of the change no check walks; a limit with no value at it and beyond it, or a class with no value; a check weaker than its target or its requirement. It repeats nothing the page says.

**After the build** (W-912CWD): the other vendor's critic reads the whole story flow, its findings are mended, then the next pass, without the free agent.

## Added 28.12.2026, sixth: W-913CWD, W-914CWD

**What the plan's critic changed is not shown to the person** (W-913CWD: too much noise; with no question there is nothing to show). The `Plan changed:` rows and the closing row stay in the record, for the later steps and for whoever asks. The second stop shows the plan as it stands now, and questions when there are any. Where the critic doubts something the person said or agreed to, that is a question, never a change with a note. So: `findings` leaves the `stop` list of the second stop; T12.3 loses its sentence on `Plan changed:`, T12.4 its first sentence; T2.4 is judged by the same word: a changed requirement the person agreed to is a question. `docs/story.md` follows.

**Price** (W-914CWD): quality first, then the price is brought down with no loss of quality. Passing over five times the free agent's price in the next pass is no reason to cut a step.
