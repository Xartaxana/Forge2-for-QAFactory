# Plan review: the story's four places (t-11806CWD, L-767CWD)

Spec: `forge/specs/20261231-story-four-places-spec.md`, sha256 `f9e7062e8dc9`. No code exists; nothing was run but reads.

story-four-places plan: blocker -- 5 blocking findings: four in sections 1, 2, 4 and the spec's own answers (F1-F4), one in section 5 (F5)
failure_class: spec

The four causes are real and nearly all numbers reproduce. Every blocking fix is an edit of the spec's text.

## Findings

**F1. Blocks. 1d contradicts the page its reader works by, and can lose a requirement.** `requirements.md`, the core page of `story_sources`, orders of EACH requirement "whether it is new, changed or unchanged". That is where the 114 sentences come from; the cause table does not say so. And "what is true of all of them alike" also fits a behaviour: "nothing typed is ever lost" would go to `understanding`, where no gate asks for a check.
Replace 1d (same place):
> whether it is new or changed said once in `understanding` for all alike and in a row only where it differs (a behaviour that holds everywhere is still a requirement),

And in `requirements.md`, after "is a requirement nobody checks.":
> What is the same for all of them is said once, beside the list.

**F2. Blocks. 4a gives a reason the second reader does not accept.** `story_plan_check` takes four reasons for `auto`: later work likely to break it, a fault seen, a saving, who asked. "Where there is none, that is the reason for one" is none of them, and the page itself says "What the check is about ... is no reason". The planner writes `auto`, "main place, no test"; the reader turns it to `manual`; 4c turns it back. The page also serves free requests: one that wants only a manual look would now owe tests, and with no test base, a proposal of one.
Replace the 4a bullet:
> - No main place is left without a test in silence, where tests belong to the work and nobody said otherwise. When the checks are listed, name for each main part (one the person named, or the one the rest leans on) the test, the project's own or a new one, that goes red when its ordinary path breaks, seen at the place itself: what is drawn, listed or hidden there, not only the data behind it. Where there is none, the place earns one as a behaviour on the user's main path that no existing test defends; its reason names the later work likely to break it. It is a step or an assert of another test where How many tests lets it join, else a test of its own. Where no test can see it, or no later work would touch it, say why and walk it by hand. This earns the ordinary path a test and nothing more.

In its How checked line, 4b, 4c: "why none can" becomes "why there is none".

**F3. Blocks. The `part_ask` text widens permissions and silences doubt.**
- "A reply that gives a rule decides every case of its kind" stands in the same paragraph as the rules on changing files. "Yes, write tests in `a/`" would decide `b/`. The questions page says "Their free words never become a permission".
- "Ask about a like case ONLY when it differs in something the rule does not speak of" leaves no road for "I am not sure it is the same". The run's request says a doubtful place not asked about counts against the tester, and so does the questions page ("asking more is no defect").
- Placed after the first sentence, "look first" follows "ask ... then end". A free request has no record `sources`. "Names the documents you looked in" makes no sense in a question for permission.

Replace, and put it BEFORE the first sentence:
> Before you ask how the product should behave, look for the answer, by search and not from memory: in the request's words, in every reply above, in every document that the request, the project's knowledge or, in a story, the record's `sources` names. A reply that gives a rule decides every case it plainly covers, at another button or screen too: act by it and name that reply where your work rests on it. When you doubt that it covers the case, ask: quote the reply and say what differs. Such a question names the documents you looked in. No reply is stretched into a permission: what may be changed, sent or reached is only what was allowed for that very thing.

In `questions-to-person.md`:
> one that gives a rule decides every case it plainly covers, not only the one it was asked about, but never a permission; in doubt whether it covers the case, ask and quote it;

**F4. Blocks (role page, W-662LOQ). No harness answer and no `otherwise:` table.** Add:
> harness: the print and the texts need nothing of a harness; they work the same on one no package file names.
> otherwise: a `delivery` word nobody knows is kept, shown at the stop, and its path is a place of results; a reply that may or may not cover a case is asked about; a main place no test can see is walked by hand, with why; a request that wants no tests owes none; a set pause of another kind stays when it is named with what it watches for.

**F5. Blocks section 5 only.** See "Section 5".

**F6. Fix before merge. 4e and 4f forbid polling.** The run's `QaHarness.kt::await` sleeps 50 ms between looks at the condition; that is the right wait, and by "Each stands only where something must stay or must not come" it is a fault. Add to 4e after "sleeps and pauses.", and to 4f after "must come":
> (the short step of a loop that looks for the thing itself is no such pause)

**F7. Fix before merge. 4d names a gap that does not go back.** The critic's list of what earns `send_back` holds no missing test unless the plan asked for it. Add there, after "when an assert hides another,":
> when a `main` target has no such test and no row says why,

**F8. Fix before merge. 1c.** Its line on targets reads as if it held only when both rows share a file. "A line each" drops the evidence this request asked for on each line. `report.md` still orders for a flow "last a table from each requirement to its cases and tests", the same list again. With one file by the person's wish (E4), step 6 prints "over their file", that is, over the report.
Replace 1c:
> what was checked stands in the report by its targets, a line each with its outcome and evidence, and the page's table from each requirement to its cases and tests is that file; when `delivery` gives both one file and the person did not ask for that, write the list to a file beside the report and revise that row;

In step 6, after "over their file":
> (over their part alone, when the person wanted one file with the report)

**F9. Fix before merge. 3a: "or the project wants" goes against W-570PGG** (the evidence place: only the person changes it). And everything under the folder is exempt from "keep or undo", so a wide one hides product changes. Replace 3a:
> One more row, `doc` `evidence`, names the folder where the request, or the person's word in what this project knows, wants screens, answers and logs, when that is not under `%(task)s`; a folder for these alone, never one that holds product code: files there are then no question of "keep or undo".

**F10. Fix before merge. E5 is wrong.** `story_gate.go::delivered` asks for a FILE in the folder; an empty one is refused ("holds no file here"). Write: "asks that the folder holds a file; else the row is revised, path null and why".

**F11. Fix before merge. Cause table, Tests.** "No test sees ... a hidden work" is false: `HideAndDimBridgeTest#hiddenRatingHidesOrDims` reads the drawn style, CHK-42 was `auto`, and the row 7 review says "yes" for hiding. Badges and Library tabs hold: CHK-21, 28, 39, 40 were `manual`, "by hand".

**F12. Fix before merge. Tests exceed the volume rule.** Code: 14 lines, estimate; tests: about 14 for E1 to E3 plus 5 for E5 and E6, estimate; the branch is not cut, so it adds 0 on both sides. Cut the E5/E6 case first: `flow_test.go`, case "delivery", already shows a new file under a `delivery` folder not asked about and a deleted file asked about, and no code reads the word `evidence`. The present `want` in `trace_test.go` holds `case: no steps` and must change: extend that world, build no second one.

**F13. Fix before merge. Readers not named.** `factory/docs/story.md`: "The check plan records a place for each of the six" (add the evidence row), "`load --chain` prints each requirement" (reasons once), "for one walked by hand, 'by hand' is enough" (main places). `requirements.md` (F1). For section 5, the comment over `STAGE_MINUTES` in `rows/brief.go`: "the minutes every working stage is told".

## The edges asked

1. E1, E3, E4 (with F8), E6 right. E2: add "reasons equal once flat are one; a reason whose checks print no line is not printed". E5 wrong (F10). E7 right with F3. E8 right with F2. Missing, E9: `free status` lists the first 20 files of the results' places by path, so `out/evidence/...` pushes `out/report.md` out of sight; accept it in words, since `answer` names the report.
2. Contradictions: F1, F2, F3, F8, F9; in section 5, the critic's "while time lasts".
3. Causes: F1 (not named), F11 (false in part); the rest is borne out.
4. 4a against W-981CWD and How many tests: F2. Joining first is right.
5. The owner's wish to be asked in doubt: not met, F3.
6. An `evidence` row: `askDelivery` ignores it; `six_results` wants a file (F10); the plan stop shows it; the schema prints "or your own word"; `storyPlan` opens it; the end print crowds (E9). The second reader asks permission for it where nobody allowed the place, which is right.
7. No sentence is idle. The questions page repeats `part_ask` with use: a free agent has only the page.
8. Section 5: below.

## Section 5: what would be wrong if built

- "This step has no time limit" is not always true: a request may set one ("its limits hold"), and the whole request has a ceiling of 20,100 s of work. "Nobody is waiting for it sooner" is a claim nobody can make.
- The critic's question 3 still says "then others while time lasts".
- The price stood at 4.89 of 5. Longer checkers probably pass five (estimate, not verified); the owner should hear that, not only "grows".
- Four story briefs and the free executor keep the 30 minutes; the second reader of the plan is a checker too. Say why it stays.

For it: W-606LOQ already keeps the allowance out of the free checkers' brief, as measured. Replace the sentence:
> The factory sets no time limit on this step; one the request sets holds. Lack of time alone is no reason to leave a target or a check undone.

In the critic's question 3, "then others while time lasts" becomes:
> then others, as far as the risk is worth it

## Verdict lines

- one road: fit -- no language, project or case in code or texts; story and free request get one `part_ask`
- factory node: blocker -- harness answer missing (F4); `project differs:` and `free agent:` stand
- otherwise: blocker -- tried: an unknown `delivery` word (kept), a doubtful reply (no road, F3), a main place no test sees (said), a request with no tests (F2), a polling pause (F6)
- VARIETY: fit -- no unknown value blocks a stage
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F8 (report table), F12 (`flow_test.go`, "delivery")
- premises: re-run, reproduced, but for F11
- class completeness: axes walked: briefs, pages, critic lines, docs, tests, free road (`free_plan` already names evidence in `outputs`), end print; leftovers: none beyond F13
- replacement texts: F1-F10, section 5 re-read in place; not re-read: none
- probe: none -- plan gate, no code

## Trail

- Read whole: the spec, the eight rows, `trace.go`, `flow.go`, `changes.go`, `story_gate.go`, `automate.md`, `questions-to-person.md`, the judging review, `docs/story.md`, `free-stages.yaml`. In part, by search: `RULES.md` (Universality), `test-code.md`, `report.md`, `requirements.md`, `FACTORY.md`, owner words, row 7 review.
- Run record: report 16,079 words by `split()`, "What was checked" 14,242; the case reason 124 times; 114 of 118 live requirements with the sentence; DEL-1 and DEL-4 `out/report.md`; question 16 lists 216 files, all `out/evidence`; 337 files there, 121 named by a row. Question 14, items 2 and 3 repeat 11, items 1 and 2.
- Second tester: FND-119 leaves 7 targets with the quoted reason; FND-131 names two walked by neither part; parts of 12 and 14 minutes.
- Search for minutes and "time lasts" over `assignments.yaml`, craft and docs; control: the same search finds the seven story sentences.
- `dispatch.py context --all --owns ...`: 1, 18, 12, 13 and 1 readers outside owns.
