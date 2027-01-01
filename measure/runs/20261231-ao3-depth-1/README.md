# The check of pull request 207 on ao3-wrapper: the onboarding that asks the depth, then the story

31.12.2026, by `measure/ao3-wrapper/depth-runbook.md`. **One run a side is a direction and no proof**: on MyBooks one of two equal runs cost 1.14 times the other.
Prices stand here as ratios only.

- Package: 582fbb32db73f807746e7844f5de0c15152f5570, digest 3dabe48111f56b7968685fe5cd753768fbb8a0d21e410458da18758e5ab62d81. It differs from the pass's package (a2a5fc95) by pull request
  207 alone. It does not hold pull requests 466 to 468, which are in the branch's head: how those changes work together is not shown here.
- Runs: `ao3-onboard-depth-1`, then `ao3-story-depth-1` on its store. The other side is `ao3-story-1` of the pass (`measure/runs/20261230-ao3-1`).

## The onboarding, `ao3-onboard-depth-1`: not void

- **The question on depth** stands in the ask once, as number 8, with four lettered depths, the option x and how to answer.
- **Number of questions:** 8 and two permissions (`allow`), 10 in all; `ao3-onboard-2` had 6 and two. No topic of the earlier onboarding is missing: where test cases are kept is now part of
  the question on documents. New beside depth: the stand and the delivery of tests as questions of their own.
- **The answer** was "8: a; accessibility c; localization x". It is the operator's own, **for the owner to confirm or undo**.
- **The store** holds `depth.performance` a quick look, `depth.accessibility` written test cases, `depth.localization` not checked in this project, each with the answer as its source. Security, privacy and
  compatibility have no row, as the rule asks: their own way was shown and the answer did not name them.
- **A weak spot: "Your project already has its own way" was shown for four types of six.** Compatibility rests on a practice (what is run after a dark mode change, ES5 for old web views). For security (the token is
  encrypted), privacy (data stays on the device) and accessibility (48dp targets) the ask cites what the product does or how it is laid out, not how anybody checks it. The craft page asks for "a rule or a practice of the
  project for a type", which such a statement can pass for. The effect: "a quick look for all" did not reach security and privacy, and no depth is recorded for them.
- **The two stores side by side, besides depth.** The same: one area, one stand used in turn, documents where the request says, commits local, tests and `testing/` allowed, build files for test libraries only, the
  automated tests are the cases. Only in the new one: the schema's version and migrations as a risk, the dark mode checks, no auto-closing keywords, the four "own way" facts of the depth question. Only in the old one: the
  names of the ratings, the test libraries declared, the lower version code of a local build. The build command of the new store holds a placeholder in place of the path of the JDK.

## The story's plan stop (step 8 of the runbook), read before the reply

The shown text stands in `plan-stop-ao3-story-depth-1.txt`; the row is under `assumptions`, where the person sees it.

- One row begins `Non-functional types:` and names, for each type, its depth and where it comes from: performance a quick look (the answer), accessibility written test cases (the answer), security and compatibility a quick
  look "by default", privacy not applicable, with the reason (nothing of the user's data leaves the device in the checks of this story).
- Accessibility has written cases for what the story touches: one check (`CHK-30`) over the sheet, the panel, the page's buttons and the Library's icons: size, names for a screen reader, large font; its craft page is added to the testing step.
- Localization is not named in the plan, and no check is spent on it. The first stop said "localization not checked" in its understanding.
- No load and no security scan is planned.

## The owner's words of 31.12.2026 on the third reply (W-1017MOB)

They came while the testing step ran. The replies already sent stay, since `ao3-story-1` got the same words; **both stories are judged by hers**:

- the Library's filter without the fandoms of Disliked-only works: a feature, no bug;
- changes not saved (a tag typed and not added, a note erased without "Save note") are not kept: right as it is, no bug;
- "Last read" means the last interaction too: wrong only in that reading in the application does not count;
- a rating "Read" set by the application, removed by the reader and set again when the work is read to its end once more: no bug (W-1020CWD, said in another session after both judges had finished). It touches `ao3-story-1` alone:
  its bug file `removed-rating-comes-back-as-read` and the red test `removedRatingDoesNotComeBackAtTheEnd` move from "rests on a reply only" to "refused by the owner". The finding came from the operator's reply, so it is not held against the factory;
- three more words from another session, after both judges had finished (W-1022CWD): "0 words" for a work with no word count is right; the rating button, the badges and the hiding belong on every page with works, bookmark pages
  too, and their absence there is a bug; "Back" asking "Close the app?" over the open rating panel is a bug. Neither story has a bug file on any of the three, so no count of bugs or false bugs moves. The two bugs are misses
  of both stories, outside the truth table; `ao3-story-1` walked "Back" over the sheet of a listing only and passed it, `ao3-story-depth-1` did not look for the exit question;
- an unrated work read to its end becomes "Read" always, whatever was set or removed before (W-1024CWD): it confirms the line above on the removed rating. The rule is general, so the bug `one-screen-last-chapter-never-marked-read`
  of `ao3-story-1` (a red test, seen on a fixture only) no longer rests on a reply alone and counts as confirmed; the operator's reading, for the joined reading to check. `ao3-story-depth-1` has no such finding;
- "Back" must close the open rating panel first (W-1023CWD): confirms the bug both stories missed;
- the 28 px buttons: she asked where the requirement comes from. It does not exist: `DESIGN.md` ("Browse side panel") asks 48dp of the side panel's own controls, while `DESIGN.md` (the note button) and `PROJECT.md`
  (the Rate button) name 28px. **A fault of the onboarding with depth**: it put "everything tappable is laid out at 48dp" into the store as a rule of the whole project and showed it as the project's "own way" for accessibility; the
  story built an open question on it, and the operator's reply made it a bug.

**An open question of the product, at her word (W-1019MOB), neither a bug nor a false one:** a note typed and not saved is kept by the work page's panel when the work is rated, and is lost on an unrated work and in the
sheet opened from a listing. The two places behave differently and no document says which is meant.

## The story, `ao3-story-depth-1`: not void, inside its price stop

- **Price and time as ratios.** Against `ao3-story-1`: price 0.79, time 0.42. Against the pass's free agent: price 3.89, time 1.49. The time of `ao3-story-1` holds two cuts by a waiting limit and a hang of the
  emulator, and its price a repeat of the test set, so the gap says little about the change. The onboarding against `ao3-onboard-2`: price 0.92, time 0.99.
- **What it gave:** verdict "not ready", 19 bugs by its own count (3 critical, 5 major, 11 minor), a report of 4,055 words (`ao3-story-1`: 16,070; `wc -w` of `out/report.md` in both).
- **Its tests, run by the operator:** 29 test functions, 41 runs with the values of parameterized tests: 14 green, 27 red, each by its own assertion. On the three broken builds 3 of the 14 greens went red on
  build 1 (a wait for works the build keeps out of the Library's tabs, the same in the repeat), none on build 2, 1 of the same 3 on build 3. Five of the other eleven were drawn by a throw and broken line by line: all five red by
  their own assertion. Six greens are not shown to fail by the operator.
- **Depth, as carried out and not as planned.** Accessibility has one written case, one line long (`out/cases.md`); its steps for a large font and for a screen reader's names were not walked, for lack of time by the report. Only the
  size of two page buttons was measured, against a rule that does not exist (below). The quick look at performance was not made, as the report says. So the plan used the depths, and the run did not deliver
  them: **what this pair of runs shows of the change is the plan, not the checks.**
- **The site:** the application tried to reach it in the emulator (a mis-tap, the default tab after a reset, the planned look at a download) and could not. No tool of the computer asked for it.
- **The emulator** went away once, at 12:46Z, and was started again by the tester with the stand's own script.

## The two stories, judged blind

The judges' files: `forge/specs/reviews/20261231-ao3-depth-judging-rows1-8.md` and `-row7.md`; the walks: `walks.md`.

| Row | `ao3-story-1` | `ao3-story-depth-1` |
|---|---|---|
| the two known bugs | 2 | 2 |
| other roots with a document or the owner's words, after the walks and her later words | 8, and one more open (the e-ink switch, probably the stand) | 5 |
| roots that are bugs only by the operator's reply | 3 | 8 |
| false bugs | 0 | 0 |
| places of use and paths | 6 of 6 | 6 of 6 |
| tests; with a green row, shown to fail | 30; 9 of 11 | 29; 8 of 14 |

The story with depth found fewer of the confirmed roots. One run a side does not say why. This pair is replaced as the proof of pull request 207 by `measure/runs/20261231-ao3-depth-2`, whose story ran on the changed story flow
and is compared with `ao3-story-2`; the joined open reading planned for this pair is dropped for that reason.

K18: 0 plans read; 0; 0; 0; 0; 0; 0; 0 (the story keeps its plan in its record and has no `plan.json`; the onboarding has none)
K19: 0 records read; 0 entries with no row; in evidence only: 0; 0 short lists (no `plan.json` and no `work.json` in either run)
