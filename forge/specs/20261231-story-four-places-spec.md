# The story: report, questions, evidence, tests (L-767CWD)

Words: W-1014CWD (all four before 2.0.0), W-981CWD (a new test needs a reason), W-1011CWD (no rule without use).
State: plan, version 3 of 31.12.2026: the findings F1 to F13 of `forge/specs/reviews/20261231-story-four-places-plan-review.md` and N1 to N10 of `forge/specs/reviews/20261231-story-four-places-plan-rereview.md` are taken in, all of them. Sections 1 to 4 landed (pull request 467). The findings S1 to S7 of `forge/specs/reviews/20261231-story-time-and-states-review.md` are taken into sections 5 and 6. N1 of `forge/specs/reviews/20261231-story-time-and-states-rereview.md` too. Both sections are built on branch w/t-11810CWD; the next story run proves them. The owner gave the word for section 5 (W-1015CWD) and for section 6 (W-1016CWD) on 31.12.2026. estimate: 14 lines of Go.

## What is wrong, measured on `ao3-story-1`, with its cause
| Place | Measured | Cause |
|---|---|---|
| Report | 16,070 words; 14,243 of them the section "What was checked"; one sentence 124 times | the plan's `delivery` gave `requirements` the report's own file (DEL-1 and DEL-4 are both `out/report.md`), so the whole print of `--chain` went into it; the print repeats the one reason why there are no cases on every line (`trace.go::cased`); 114 requirement texts end with the same sentence "New or changed (no earlier version to compare).", since `requirements.md` orders of each whether it is new, changed or unchanged |
| Questions | 17 questions: 2 asked twice, 6 already answered | question 14 of the record says "neither the task nor the documents nor your answers say", yet reply 11 gives the rule ("the reader's own choice wins over the automatic mark"); question 11 says the same of tags with no rating (DESIGN.md says it) and of traffic to the real site (the request forbids it). Only the first step has the questions page among its pages; the text every asker gets (`part_ask`) orders no look |
| Evidence | "keep or undo" over 216 files, all under `out/evidence/` | `storyPlan` (flow.go) opens the places of `delivery` and the files `evidence` rows name one by one; no `delivery` row names the evidence folder, and most screenshots stand in no row |
| Tests | 12 of 20 sampled tests with needless timed waits; no test sees the badges, their colours or the Library tabs (CHK-21, 28, 39, 40 were `manual`; hiding has its test); one planted break left 11 greens green | waits: `test-code` forbids them, but none of its How checked lines asks, and the critic's questions do not; a pause sits in the shared `QaHarness.kt` (500 ms a load, 300 ms a scroll, `settle()` 1.5 s before things that must come). Missing: the plan marked these checks `manual`, "by hand" needs no reason, and nobody looked whether a `main` target ends with no test |

## 1. Report
1a. `trace.go`: a case row with no `path` prints its reason once. After the first line of the print, one line for each distinct reason: `- no case: <why>`; with more than one, `- no case, reason <n>: <why>`. On the lines of expected results: `case: none`, or `case: none, reason <n>`; a `name` is kept after it. A row with a `path` prints as today. The first line (the counts) stays first and unchanged.
1b. `story_plan`, step 6, after "the second reader asks for it.":
> Where the request, the person or the project gives the requirements no place, they get a file of their own beside the report, also when the request names the report alone, unless the person asks for one file: that list is long and the report names it.
1c. `story_report`, step 2, after "the report names it and does not copy it;":
> what was checked stands in the report by its targets, a line each with its outcome and evidence, and the page's table from each requirement to its cases and tests is that file; when `delivery` gives both one file and the person did not ask for that, write the list to a file beside the report and revise that row;

In its step 6, after "over their file":
> (over their part alone, when the person wanted one file with the report)

1d. `story_sources`, step 3, after "what later steps do with the result.":
> Whether they are new or changed is said once in `understanding` for all alike, and in a row only where one differs; a behaviour that holds everywhere is still a requirement.

In `requirements.md`, after "is a requirement nobody checks.":
> When nearly all are new or changed alike, that is said once, beside the list, and in an entry only where it differs.

Its Outcome, "and whether it is new or changed." becomes "and whether it is new or changed, said there or once for all alike." Its How checked line on requirements reads:
> Is each requirement one verifiable statement, its source quoted as written, with the damage if it is broken, and is it said, there or once for all alike, whether it is new or changed?

## 2. Questions
`part_ask`, before its first sentence (it reaches every step and checker of a story and of a free request):
> Before you ask how the product should behave, look for the answer, by search and not from memory: in the request's words, in every reply above, in every document that the request, the project's knowledge or, in a story, the record's `sources` names. A reply that gives a rule decides every case it plainly covers, at another button or screen too: act by it and name that reply where your work rests on it. When you doubt that it covers the case, ask: quote the reply and say what differs. A question about behaviour names the documents you looked in. A permission is no such rule: leave to change, send or reach one thing is not leave for another that its words do not cover.

`questions-to-person.md`, Whether to ask, the bullet "Ask nothing the person's words ...", after "is cited, not asked again;":
> one that gives a rule decides every case it plainly covers, not only the one it was asked about, but never a permission; in doubt whether it covers the case, ask and quote it;

## 3. Evidence
3a. `story_plan`, step 6, after 1b's sentence:
> One more row, `doc` `evidence`, names the folder where the request, or the person's word in what this project knows, wants screens, answers and logs, when that is not under `%(task)s`; a folder for these alone, never one that holds product code: files there are then no question of "keep or undo".
3b. `story_test`, What must be there, a line of its own:
> - Evidence and the output of runs go to the place `delivery` names for evidence, with none, under `%(task)s/evidence/`; when the request wants them elsewhere and no row names it, add one, `doc` `evidence`, for a folder of these alone, never one that holds product code.
No code: `storyPlan` takes every `delivery` row's `path`, a folder with all under it (`madeHere`); a deleted file is still asked about. `known` of `doc` stays the six results, so nobody owes this row.

## 4. Tests
4a. `automate.md`, What to automate, a bullet after the one that begins "A check is automated only when":
> - No main place is left without a test in silence, where tests belong to the work and nobody said otherwise. When the checks are listed, name for each main part (one the person named as mattering most, else the one the rest leans on) the test, the project's own or a new one, that goes red when its ordinary path breaks, seen at the place itself: what is drawn, listed, hidden or answered there, not only the data behind it. Where there is none, the place earns one as a behaviour on the user's main path that no existing test defends; its reason names the later work likely to break it. It is a step or an assert of another test where How many tests lets it join, else a test of its own. Where no test can see it, or no later work would touch it, say why and walk it by hand. This earns the ordinary path a test and nothing more.
Its How checked gets: "Is there for each main place a test that sees its ordinary path at the place itself, or the reason why there is none?"
Its two neighbours that say a walk by hand needs no reason: Outcome, "which needs no reason, save at a main place no test sees;"; the disposition bullet, "walked by the agent, which needs no reason (save at a main place no test sees), unless".
4b. `story_plan`, step 5, after 'For `manual`, "by hand" is enough;':
> but one `findings` row names for each `main` target the test that sees its ordinary path at the place itself, by the line of that page on main places, or why there is none;
4c. `story_plan_check`, step 2, after "becomes `auto`, with its tests in `planned_tests`;":
> a `main` target whose ordinary path no test sees at the place itself gets one the same way, or the reason why there is none;
4d. `critic`, question 2, after "Then say what is missing:":
> a `main` target whose ordinary path no test sees at the place itself,

In the list of what earns `send_back`, after "when an assert hides another,":
> when no test sees the ordinary path of a `main` target at the place itself and no row says why,
4e. `test-code.md`, How checked:
> - Does any test, helper, hook or shared part pause for a set time? Search your files for sleeps and pauses (the short step of a loop that looks for the thing itself is no such pause). Each stands only where something must stay or must not come, or for a need other than waiting (a limit on calls, say); before what must come, wait for that thing itself. Name each that stays with what it watches for, or with that need.
4f. `critic`, question 1, after "names the means and its place.":
> So is a set pause, in a test or in a part they share, before something that must come (no such pause: the short step of a loop that looks for the thing itself, or one with a named need other than waiting, a limit on calls say): name what to wait for; it goes back with whatever else goes back.

## 5. The checkers' time (W-1015CWD)
Measured: the second tester left 7 of 12 targets unwalked in its first part with the reason "the 30-minute limit went to the panel, note, tag and kudos paths"; two targets were walked by neither part. It worked 26 minutes and made 34 looks; the two checkers of the request, whose brief (`free_check`) names no minutes, worked 59 and made 49, and 16 of the request's 25 bug files are theirs. No code cuts a step at 30 minutes: the sentence comes from W-599LOQ, meant to stop agents from inventing a lack of time.
In `story_test`, `second_tester` and `critic` the sentence "This step has %(minutes)d minutes; before that, lack of time is no reason to leave anything undone." becomes:
> The factory sets no time limit on this step; one the request sets holds. Short of such a limit, lack of time is no reason to leave a target, a check or anything else this brief asks for undone.

In `critic`, question 3, "then others while time lasts" becomes "then others, as far as the risk is worth it". The second reader of the plan, the two first steps, the report, `free_onboard`, `free_execute` and `free_final` keep their minutes: nothing they left was measured. The comment over `STAGE_MINUTES` in `rows/brief.go` ("the minutes every working stage is told") names the steps that are told.
The slot `minutes` goes from these three rows; the code fills it for the others as today. The price of a story grows: it stood at 4.89 of the five times allowed and probably passes five (estimate, not verified).

## 6. Many states of one behaviour (W-1016CWD)
Measured on the ao3 runs from the transcripts (the time between a tool call and its result, summed over the calls that run gradlew, adb, a device script or a sleep; story: the four agents of the testing step; a call and a wait beside it count twice, so the figures are rough): the story's tester waited for the emulator about 189 of its 228 minutes, the free agent about 56 of 85; the rest of their work took nearly the same time. One check, the five hiding switches from two places in two tabs, went through about 25 states, each read by scrolling the screen in both tabs; with two tries that broke on their own script it took about 40 minutes and found nothing. The free agent asked the open page once a state which works it hides. No page says when a state may be read and not looked at.
In `manual-pass.md`, Craft, after the bullet that begins "Reach the screen your check is about":
> - One behaviour in many states (each switch on and off, each value) is walked on the screen in one or two of them: the ordinary one and the one most likely to look different. In the other states a quick read may take the place of the look at the result. Do in each the action that is itself under check (the way to it may be another than the person's, said so as the bullet above asks), then read, by the quickest means that holds what the expected outcome speaks of (the page as it stands, a query of the data, an API), the result and that the state was really set: an action that missed can look like a pass. Keep the output of that read: for these states it stands in place of the images and of the look at what a person has. Try the means on a state you walked before you send it over all: it must say what the screen said there, and say otherwise when the state is another. When it disagrees with the screen, find out why: a product that stores one thing and shows another is an observation; with no means that agrees, walk the states. A read that comes out other than expected is looked at on the screen before it is called a failure. A place is no such state: each place that shows the behaviour is looked at on the screen in at least one state where its effect should be seen there (a switch that hides: while it hides, not while all is shown); a browser, a device or a language is walked as its own page says. How a thing looks (its colour, its place, whether it can be read) is still looked at wherever it can differ. The pass says which states were walked and which were only read, and by what.
How checked, a line for the author:
> - Where one behaviour was checked in many states, was each place that shows it looked at in a state where its effect should be seen there, and is it said which states were walked on the screen and which were only read, by a means that agreed with the screen on a walked one?
How checked, the author's line that begins "After each step, did you say" begins instead:
> - After each step, save in a state that was only read, did you say
The critic's list there, and in `craft-pages.yaml`, which the page's list is made from:
> - a state that was only read is named so, by a means that agreed with the screen on a walked one, and is then no breach of the line on presence; each place was looked at in at least one state where the effect should be seen there, and nothing about looks rests on such a read
E10 a behaviour whose states differ in looks only: every state is looked at. E11 no quick means at hand, or it disagrees with the screen: the states are walked as today. E12 the action itself is slow to reach: its road may be another than the person's, said so, as the bullet before asks.

## Readers and docs
`golden.json` and `amend-rows.txt` of the briefs; `factory/docs/story.md` ("The check plan records a place for each of the six": the evidence row; "`load --chain` prints each requirement": reasons once; "for one walked by hand, 'by hand' is enough": main places; "it changes no other step's rows": but the place of a result), `factory/docs/free-request.md` where it says when the person is asked; `factory/docs/craft-pages.md` if it lists the lines. The builder finds the others by search and names each with its count.

## Edges
- E1 no case rows, or all with a `path`: the print is byte for byte as today.
- E2 two reasons, one of them long with line breaks: each once, flat, numbered in the order of the rows; a line carries the number of its own reason; reasons equal once flat are one, and a reason whose checks print no line is not printed.
- E3 a check with one case row with a path and one with a reason: both are printed on its line.
- E4 a person who wants one file: both `delivery` rows may name it, no gate refuses.
- E5 `evidence` is no known result: a story with no such row passes every gate; with it, `six_results` asks that the folder holds a file; else the row is revised, `path` null and why.
- E6 a file changed or added outside `delivery` and `evidence` is asked about as today; a file deleted inside is too.
- E7 a reply applied to a like case wrongly: the row names the reply, so the person sees it at the next stop or in the report.
- E9 `free status` lists the first 20 files of the places of results by path, so a full evidence folder pushes the report out of that list: accepted, since the answer names the report.
- E8 the number of tests may grow by the main places with none: joined first; W-981CWD holds, the reason is said for each.

## Tests
One table test in `trace_test.go` for 1a (E1 to E3), on the present world there, whose `want` holds `case: no steps` and changes; the later `d.Chain()[1]` there moves down a line too. No case for E5 and E6: `flow_test.go`, case "delivery", already shows a new file under a `delivery` folder not asked about and a deleted one asked about, and no code reads the word `evidence`. No test of wording beyond golden.

## Left out, with why
- Two "passed" lines wider than their tests (of 118) and R35 filed without its stand: the critic's question 4 and the bug page already ask for both; one case each earns no new rule.
- A count of report words or a gate on it: forms have no limits.
- A gate on "requirements and report share a file": the person may want it.

axes: 1 the same rule in briefs, page, critic: covered; free request: covered by `part_ask`, the two pages; docs: covered.
project differs: the project's own report form or evidence place wins, as today. free agent: gets the three page lines outside a flow.

harness: the print and the texts need nothing of a harness; they work the same on one no package file names.
otherwise: a `delivery` word nobody knows is kept, shown at the stop, and its path is a place of results; a reply that may or may not cover a case is asked about; a main place no test can see is walked by hand, with why; a request that wants no tests owes none; a set pause of another kind stays when it is named with what it watches for.

## Proof
Text changes are proved only by the next story run (the owner's word): report under a third of today's length, no question answered earlier, no "keep or undo" over evidence, a test for each main place, no pause before what must come.
