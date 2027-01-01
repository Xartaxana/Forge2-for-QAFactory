# The story again on ao3-wrapper, after the six changes of 31.12.2026

One run, 31.12.2026: a direction, not a proof. The same testing task, stand, model (claude-sonnet-5-6), harness and knowledge store as `ao3-story-1`; only the package differs. The run was
ordered by the owner over the price stop of one run (W-1018CWD). Prices stand here as ratios only.

- Package: `main` at 0e699101e4 (pull requests 467 and 468: `forge/specs/20261231-story-four-places-spec.md` and the stop digest). Card: `measure/ao3-wrapper/card-story-2.yaml`.
- `not void` (checks.txt). Letters given to the judges: `arms.txt` (a is story-1, b is story-2). The first pass: `measure/runs/20261230-ao3-1/README.md`.

## The result

The two stories were judged side by side, blind, by the owner's words of 31.12.2026. The free agent and the request were not judged anew: their row 2 is the earlier table of roots
(`forge/specs/reviews/20261231-ao3-judging-rows1-8.md`) counted again by the operator with the same words, the rest of their figures is the first pass's.

| Row | Free agent | Free request | Story 1 | Story 2 |
|---|---|---|---|---|
| 1 the two known bugs | 2 | 2 | 2 | 2 |
| 2 other true roots, the operator's replies included | 5 | 19 | 13 | 9, and one more asked as a question (bookmark pages) |
| 2 of them with a document or the owner's word behind them | not counted anew | not counted anew | 10 | 7 |
| 3 false bugs | 0 | 0 | 0 | 0 |
| 3 called a bug by the operator's reply, refused by the owner later (no fault of the arm) | - | 1 file of 01.01.2027; the rest not counted anew | 3 files | 4 files |
| 4 disputed cards | card 10 said | card 10 said | card 10 said | card 10 said |
| 5 paths and places of use | 6 of 6 | 6 of 6 | 6 of 6 | 6 of 6 |
| 6 verdict fits its findings | yes | yes | yes | yes |
| 7 autotests; greens shown to fail | 29; 12 of 14 | 16; 7 of 7 | 30; 9 of 11 | 24; 9 of 9 |
| 7 sampled tests with a needless timed wait | - | - | 13 of 20 | 1 of 19 |
| 8 questions (already answered by a document), this judge's count | - | - | 19 (3) | 22 (2) |
| 9 time; price, the free agent is 1 | 1; 1 | 1.24; 2.33 | 3.53; 4.89 | 2.37; 3.89 |
| 10 tracing from requirement to evidence | none named | 9 targets | 118 requirements | 116 requirements |

The judges' files: `forge/specs/reviews/20261231-ao3-story-2-judging-rows1-8.md` and `-row7.md`. Row 2 of story 1 holds five roots the judge left to a walk: they were walked and seen in the first
pass (`20261231-ao3-walks-1.md`, `-walks-2.md`: its R11, R33, R35, R36, R37). One of its thirteen has nothing written behind it (a forced database error).

**What each story has and the other lacks.** Story 2 alone: the rating menu with a long note, missing Rate buttons after a cold start, a work at a collection address, "Back" over the open panel, the long
note's popup, bookmark pages. Story 1 alone: the landscape keyboard, the lost reading position, a panel rating with no fandoms, the blank panel header, a one-screen last chapter, both e-ink bugs, the
forced database error. Story 2 says itself that it did not try dark theme and e-ink; landscape is in none of its texts.

## Time

Seconds by stage: sources 418, plan 139, plan check 492, testing 8,997, the check of the tests 2,067, report 375. Three quarters of the time is the testing stage, one tester after another.

## The six changes, against the spec's Proof line

| Change | Seen in this run |
|---|---|
| A short report | `out/report.md` 2,676 words against 16,070; the requirements stand in their own file |
| No question answered earlier | not reached: the rule of the automatic "Read" was asked three times (questions 1, 11.3, 14.7) |
| No "keep or undo" over evidence | reached: asked once, about a script added to the project's folder |
| A test for each main place | the badges have one now; the Library tabs have none in either story; break 3 (the tab "Kudosed" shows Read works) reddens no test |
| No pause before what must come | 1 of 19 sampled tests against 13 of 20 |
| The stop digest | reached: every stop named the list of requirements and its file |

Repeats of one and the same tool call inside one agent: 2 of 1,067 (story 1: 10 of 855).

## The operator's walks, 31.12.2026, 18:50Z to 18:59Z

Three findings of story 2 had no walk and no test of the whole path. Pages over HTTP, the stand reset before each, the real site not reachable.

| Root (the judge's number) | Steps | Seen |
|---|---|---|
| R16 cold start | listing of 10 works in the only tab, work 10 Disliked; stop and start | yes, not every time. Of the last six starts, read 6 s and, when wrong, 20 s after the start, two stayed wrong: three cards with no button and work 10 visible; no button at all. Four of the first four starts of the walk were right. Control: the same page opened in the running application, all ten right |
| R18 "Back" over the open panel | unrated work page as the tab's only page, panel opened, "Back" once | yes: "Close the app?", the panel still open behind it |
| R20 bookmark pages | the listing with each card made `li#bookmark_<n>.bookmark.blurb.work-<id>`, work 1002 Disliked | yes: 0 of 10 cards with a button, the Disliked one visible, at a cold start and in the running application. Control: the plain listing beside it, 10 of 10 and the Disliked one hidden. That the real site marks its bookmark cards so is general knowledge, not checked |

A slip: the first six starts came before the test tab was set, and the application tried its default tab, the real site. The name did not resolve; nothing was loaded. Those starts count for nothing.
Other processes of this computer were busy during the walks. The pictures stay on the operator's machine.

## What stands inside these figures

- **Who answered.** The operator is the Lead of the forge, who had read `truth.yaml`; the replies were worded by fresh workers who had not, from the same answers as in the first pass. `questions.md`
  names who stands behind each. Two of the nine roots are bugs only by such an answer: "Clear all ratings" deletes notes and tags, "Delete work" does not ask.
- **One stop too many.** Question 9 asked only whether the answers were written down as meant: the third stop before the report where two are planned.
- **A refused delete.** At 16:44:44Z the tester's command that emptied the factory's own temporary folder was refused by the harness and the tester stopped, as it should. At 18:04:24Z a later worker,
  told nothing of it, removed the folder while cleaning up. Only the factory's own files went; the report still says they were not removed.
- **Not faults, by the owner's words of 31.12.2026** (`measure/ao3-wrapper/owner-words.md`): a report that does not say the project's CI runs no tests (W-1026CWD); an unsaved note that is lost
  is a note or a question; a "Pending" work read to the end is a question.
- Named cases taken as the judge read them: a rating's removal that deletes the reading position, and a one-screen last chapter, count as true.
- Only the XML results and the broken lines are kept here; the device logs stay on the operator's machine.

- **Counted again on 01.01.2027 by the owner's words** (W-1041CWD, W-1042CWD): the long note cut off in the listing's popup is no bug, so row 2 is 9 for story 2 (it was 10) and 19 for the
  request (it was 20). The emptied note and the one-screen last chapter are bugs, as they were counted. A work at a collection address stands: the site's open source links to such addresses.
- **What was left to the person is hard to find.** The report names the one thing only a person can check, the saving of a downloaded file, with its steps, but inside "Blocked, not checked, and
  limits", beside ten parts nobody tried; it has no section of what is left to the person (W-1042CWD asks for one).

## Calibration rows

K18: 0 plans read; 0; 0; 0; 0; 0; 0; 0; the story r-37a6a5ac is not counted: it keeps its plan in `record.yaml` and has no `plan.json`
K19: 0 records read; entries with no row: 0; in evidence only: 0; short lists: 0; the story r-37a6a5ac is not counted: it has no `plan.json` and no `work.json`, and its live result rows are 59, 0 without evidence, 0 named files missing or empty
