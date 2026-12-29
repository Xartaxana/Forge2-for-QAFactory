# Spec: an autotest needs a reason, a walk by hand does not (L-748CWD, 29.12.2026)

Ground: the owner's words of 29.12.2026, W-981CWD: the reason is there to write an autotest, not to leave one out; without a reason no new autotest may be added. W-964CWD names the reasons: what later stories need in regression, every bug, what is quicker or cheaper as code; what only a person can judge stands apart.

Measured on thin6-story-2 (its `record.yaml`, live rows of `checks`): 34 of 37 checks are `auto`. 29 carry a reason, 5 none (all five added while testing; the record refuses such a row since L-744CWD). About 7 of the 29 say what the check is about and no reason for code ("Access rule.", "Each screen handles errors itself."). The page asks a reason of every way alike, so a walk by hand has to defend itself and a test does not stand out.

designer: skip -- eight sentences in three files, their wording is the work
estimate: 0 lines of code
variety: none -- no language, runner or project is named; the project's definition of "tested" still calls for automated coverage where it says so, and that is a reason

`->` separates what stands from what replaces it. Base: `w/t-11650CWD` at b345d4e6c.

## `factory/craft/automate.md`

**P1**, first paragraph:
Everything else is walked by hand, handed to a person, or set aside, each with a reason.
-> That reason is said for each test before it is written. A check with none is walked by hand, which needs no reason; one handed to a person or set aside says why.

**P2**, What to automate, second line:
Give every check one disposition with a reason, never without one: automated; walked by the agent; handed whole to a person; not tested on purpose, with the reason; or unverifiable (no observable check exists, which goes back as a defect of the requirement, or the check waits for a question). A disposition with no reason is a guess with a label.
-> Every check has one disposition: walked by the agent, unless another is earned; automated, with its reason, also for a test added on the way; handed whole to a person, with what only they can judge; not tested on purpose, with the reason; or unverifiable (no observable check exists, which goes back as a defect of the requirement, or the check waits for a question). The reason for a test names the later change that would turn it red, the bug it holds, what it saves against a walk, or who asked for it. What the check is about ("access rule", "this page has its own code") is no reason.

**P3**, How this work will be judged, second question:
Has every other check its disposition (by hand, to a person, set aside) with its reason?
-> Is that reason said for each test, one added on the way among them, and has each check handed to a person or set aside its why?

**P4**, the criterion, and its twin in `factory/data/craft-pages.yaml`:
every other check walked by hand, handed to a person or set aside, each with a reason
-> its reason said for each; every other check walked by hand, or handed to a person or set aside with why

## `factory/data/assignments.yaml`

**B1**, `story_plan`, step 5:
Give each check its `mode` by What to automate of your page on automation, and its reason in `mode_why`: for `auto`, which later change would turn it red, why code is cheaper, or who asked for it; for `manual`, why one look is enough or no test can; for `person`,
-> Give each check its `mode` by What to automate of your page on automation: `manual`, unless `mode_why` can say what earns a test. For `auto` it names the later change that would turn it red, the bug expected, why code is cheaper, or who asked for it, not what the check is about; for `manual`, "by hand" is enough; for `person`,

**B2**, `story_plan_check`, step 2:
An `auto` for which neither `mode_why` nor you can name a later change that would turn it red, a saving, or who asked for it becomes `manual`
-> An `auto` whose `mode_why` only says what is checked, and for which you cannot name a later change that would turn it red, a bug, a saving, or who asked for it, becomes `manual`

**B3**, `story_test`, the line on `planned_tests`:
each one added, split, joined or dropped stands with why in one `findings` row that begins `Tests changed:`
-> each one added, split, joined or dropped stands with why in one `findings` row that begins `Tests changed:`; for one added, the why is what earns a test by What to automate there, and without it the check is walked by hand

**B4**, `factory/data/record-schema.yaml`, `checks.mode_why`:
why this way, by What to automate of `pages/automate.md` in the request's folder
-> for auto what earns a test, for person what only they can judge, by What to automate of `pages/automate.md` in the request's folder; for manual "by hand" is enough

Not touched: `needs` of the section `checks` (a needed `mode_why` is what refuses an `auto` with none; the code has no condition by value and gets none); the critic's question 2 (it drops a test What to automate does not earn, and keeps one that holds a bug); the free request's briefs (the page reaches it).
Edges: a bug found by hand -> the test that holds it has its reason; a check the project's rules want as code -> who asked is the project; a check of many values -> the saving; the planner writes "by hand" for a check that earns a test -> the second reader's own reading of the page, as today.
project differs: a project whose definition of "tested" is automated coverage names that as the reason for all. free agent: it writes tests with no reason named; the person cannot tell what a test is for.
otherwise: a tester with no plan names the reason in `Tests changed:`; a reason that says nothing is caught by the second reader or the critic, not by code.
Proof: `go test ./tools/rows ./tools/record`; the live check (L-329JGZ) and the run on the second project: the share of `auto` and the reasons read.
