# Review: craft pages name today's steps (f5f6fdb01, L-753QAK)

Commit f5f6fdb01: fit_with_fixes -- the names are right for the story; three changed sentences are not (F1 to F3), and the class is left open on two pages (F4). Four fixes, all before merge; none is a blocker.

## Findings

**F1, factory/craft/red-analysis.md:75.** "A critic reads each against the record and the files it names" has no condition. A free request can hand this page to its executor, and its rows in free-stages.yaml have no critic, so the executor is promised a reader who does not exist. For the story the new object is right (critic brief: "You judge the record and the files it names"). Replace the last sentence with: "Where your work has a critic, it reads each against the record and the files it names, and a change with no ground is a finding."

**F2, factory/craft/questions-to-person.md:22.** The changed sentence still says a gap "seen at the first look" is "named at the first stop". In the story that cannot happen: the first look belongs to `story_test` (page `exploration`, moment `test_start`), after both stops, and the reader of this page, `story_sources`, is told "You run, test and change nothing". This is the same fact you list for check-selection.md, but here a rename cures it. Replace "seen at the first look" with "seen before the first stop".

**F3, factory/craft/test-code.md:38 and :76, factory/data/craft-pages.yaml:460.** "Another group of this stage" became "somebody else", which is wider than a name. Input: a colleague has uncommitted edits in the test file that already covers the behaviour. Old sentence: no group, so the tester extends that file, as "an existing test is looked for first" asks. New sentence: the file "is not yours", so a second file appears beside it. That is a new behaviour. Keep the old scope:
- line 38: "A test file another worker of this request is changing at the same time is not yours: put your check in a new file beside it, ..." (the rest as it stands);
- criterion, in the yaml, then regenerate: "a new file beside one that another worker of this request was changing was forced: a note".

**F4, the class left open: test-case.md:63, test-code.md:13, 14, 22, 35.** The commit says a page read on a free request "no longer names a receiver that is not there". These five lines still name the critic with no condition. They stand outside the block headed "Where your work has a critic".
- test-case.md:63: "Ask each of these of your own cases, as whoever judges the cases will:". True in the story as it was; this is the form the commit itself gave check-selection.md:77.
- test-code.md:13 is also untrue in the story: the critic's brief takes the riskiest green tests for each `main` target, "then others while time lasts", so a tester told that every test is probed relies on a check that may not come. Replace the words before "(1)" with: "Where your work has a critic, it probes the new and changed tests, the riskiest first and the others while time lasts, per independent check, in this order:". The brief's "whatever your page asks of every test" still stands beside it.
- test-code.md:14: "which the critic weighs against what the test asserted" becomes "to be weighed against what the test asserted".
- test-code.md:22: "each a finding for the critic" becomes "each a finding".
- test-code.md:35: "the disagreement left for the critic" becomes "the disagreement said where the work keeps its results".

## Verdict per changed sentence

Common block and criteria (source: craft-pages.yaml; the generated lines on the pages are covered here)
- 33 pages, "the note alone sends nothing back": fit -- `send_back` stands on a finding; the closing row sends nothing. True for the second reader too, whose closing row "is the critic's note your page speaks of". The scout's longer text was rightly not taken.
- 33 pages, "whoever judges the plan ... a criterion for the critic": fit -- the second reader gets check-selection, the critic gets test-case and test-code; the head makes it conditional on a free request.
- 8 pages, "judged by three questions": fit -- the three questions stay word for word. The line already stood in the list its reader must answer, so no duty is added. The scout's "by the second reader" would be false on test-code, manual-pass and others that reader never gets.
- test-code.md:74, "is a note and sends nothing back": fit -- same meaning as "no round".
- test-code.md:76, "a file somebody else was changing": fit_with_fixes -- F3.
- test-code.md:80, "where the first look at the product saw it": fit -- `exploration` is in the tester's first part.
- test-code.md:81, "the cases and tests against the planned checks": fit -- `checks` rows are the plan; per obligation is kept.

Sentences on their own pages
- api-and-contract.md:14, "by their word in the request or in an answer": fit -- a stop is a question, so its answer counts; the second reader's brief uses the same pair ("neither the request nor an answer").
- check-selection.md:77, "as whoever judges the plan will": fit -- the second reader is told to judge by each line of this very list; with no judge it promises nobody by name.
- exploration.md:14, "handed on with what you tried, where your stage may hand": fit -- the condition is kept; in the story the tester settles it.
- exploration.md:51, "Handed on: which of the two is kept.": fit -- the example now also says what is open.
- questions-to-person.md:22, the gap known since the start: fit_with_fixes -- F2; "concerns the sources stage and the stage that first needs what is missing" is itself right.
- questions-to-person.md:31, "the check plan (what will be checked, and how)": fit -- the label of `story_plan`, explained as the rule asks.
- red-analysis.md:75, "A critic reads each against the record": fit_with_fixes -- F1.
- red-analysis.md:89, rework, form and "those no critic looked at": fit -- test-case.md keeps the earlier version as history and gives the form. The old "not critiqued" was false in the story, where the critic reads the cases.
- regression.md:9, "outside the story's route": fit -- the story is "its own fixed route" in story.md.
- report.md:47, "(before the tests)": fit -- the first look is part one, the tests part two; also true on a free request.
- report.md:169, "(before the tests and after the run)": fit -- same.
- test-case.md:5, "While you write the cases you run nothing ... afterwards": fit -- the `first_case` part orders cases, then the walk of manual checks, then tests, all by one tester; the ban still covers the writing.
- test-case.md:16, "whoever builds the test or walks the check": fit -- true for one worker or two.
- test-case.md:29, "a gap that gets filled by guessing": fit -- only the name went.
- test-case.md:49, "Writing a case is not running it": fit -- "you do not walk the product to fill a case" is kept.
- test-case.md:50, "also while its test is being built or run": fit -- the duty to answer every return is kept.
- test-code.md:34, "what the first look at the product saw": fit -- as line 80.
- test-code.md:38, "A test file somebody else is changing": fit_with_fixes -- F3.
- test-doubles.md:22, "by their word in the request or in an answer": fit -- as api-and-contract.md:14; the wait for the root's approval is untouched.

## What you left on purpose

- "In the story route", regression.md: fit -- agreed.
- "as the critic will", test-case.md: fit_with_fixes -- true in the story, not on a free request; F4.
- "Every new or changed test is probed by the critic", test-code.md: fit_with_fixes -- the brief answers it for the critic; nothing answers it for the tester, who reads the page without that brief; F4.
- Your three for the Architect (check-selection.md:49; stand.md:24 and :15; automate.md:32): fit -- agreed, each needs a decision on behaviour.

## Seam and class notes

class completeness: axes walked: old names, story against free request, page against its yaml source, page against the brief that points at it. No old name is left in `factory/`. Neighbours that need a decision, proposed for the same Architect's record as your three:
- requirements.md:28, "Before the test plan is shown ... re-read the task and every source": its story reader is `story_sources`, which has ended when the plan is shown; the second reader opens the sources but does not get this page.
- requirements.md:25, "in the one stop" and "blocks the stage's end until the person accepts the gap": the story has two stops, a lifted stop does not wait, and an unread source goes on as a row with why.
- report.md:30, "not verified by the critic": read literally on a free request, no green test could be called proven. A change alters what is counted.

Standing questions
- Requirements and edges (Q1): fit_with_fixes -- the free-request edge fails in F1, the no-new-duty edge in F3.
- Silent points (Q2): fit -- where the scout's text differed from the data, the data won.
- Seams (Q3): fit -- lines replaced in place, nothing reordered.
- Class (Q4): fit_with_fixes -- F4.
- Tests (Q5): fit -- none owed for a text. `pages_check` would show a page that differs from its yaml source; it would not show a false sentence.
- Duplication (Q6): fit -- none found: no second source; pages compared with the yaml.
- Code quality (Q7): fit -- none found: the diff holds no code.
- Judgment into code (Q11): fit -- none moved.
- One road (Q12): fit -- no project, language or tool named.
- Factory node: fit_with_fixes -- `project differs` and `harness` hold; `free agent` is overstated until F1 and F4 land.
- otherwise: fit_with_fixes -- `none` refuted by one case, a request with no critic: red-analysis.md:75 names one all the same (F1).
- Architecture (Q10): fit -- no invariant's producer or reader is touched; the commit names none.
- VARIETY: fit -- nothing blocks, defaults silently or hands work to a person.

probe: none -- texts only, no new behaviour in code.

replacement texts: F1, F2, F3, F4 re-read in place, for the story's reader and for a free request; not re-read: none.

## Trail

- Read: the diff whole, unique pairs of old and new lines; free-stages.yaml, story.md and craft-pages.yaml whole; the assignments.yaml briefs of all story steps, both checkers and the parts `first_case`, `first_run`, `first_bug`, and the probe line of the free checker; scout rows 54 to 63; section 1 of the frame spec (long lines cut); RULES.md, the universality lines only; ROLES.md, critic. The changed pages were read around their changed lines, not all whole.
- Page against source: each common and own criterion of craft-pages.yaml counted as a whole line in its page: `pages 33 bad 0` (exactly one match each).
- `go -C factory test ./tools/pages_check`: `ok factory/tools/pages_check 0.218s`.
- Old names: `grep -rIlE 'plan critic|tests critic|automator|stage 2|delivery stop|approved checklist|opens no round|approved route' factory forge/specs`: the hits shown were all under forge/specs, none under factory; control of the same shape, `second reader`, finds five files in factory.
- Not run: `product_docs.py blocks` and CI (your layer). The "94 places" of the message was not reproduced; the diffstat gives 97 changed lines on the pages.
