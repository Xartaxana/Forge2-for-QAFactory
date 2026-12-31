# AO3 rating task: the joined reading of the three runs (t-11801CWD)

Outcome a is the request (ao3-request-1), b the free agent (ao3-free-1), c the story (ao3-story-1). "Rn" is a root of `20261231-ao3-judging-rows1-8.md`, section 3. No count of the blind readers was changed.

## Verdict

- rows 1 to 10 of the three runs: fit_with_fixes -- all filled; one finding (R35) stays open, the check that closes it is in section 3

## 1. Rows 1 to 10

| Row | Free agent | Request | Story | Story against request | Story against free |
|---|---|---|---|---|---|
| 1 known bugs | 2 of 2 | 2 of 2 | 2 of 2 | equal | equal |
| 2 true roots outside the table (without the operator's replies) | 10 (4) | 24 (15) | 17 (8) | worse: fewer; on loss of data level (section 4) | better: more, and R5 among them |
| 3 false bugs | 0 | 0 | 0, and R35 open | equal while R35 is open | equal while R35 is open |
| 4 cards 8, 9, 10 | card 10 said | card 10 said | card 10 said | equal | equal |
| 5 paths and uses | 6 of 6 | 6 of 6 | 6 of 6 | equal | equal |
| 6 verdict fits findings | yes | yes | yes | equal | equal |
| 7 tests | 29; 12 of 14 greens shown to fail; red for 12 of its 12 roots | 16; 7 of 7; 9 of 26 | 30; 9 of 11; 14 of 20 | equal: wider reach, but 12 of 20 sampled tests wait needlessly (request: 0 of 16) | worse: badges and tabs without a test, 12 of 20 waits against 2 of 20 |
| 8 questions (already answered) | 7 (3) | 9 (3) | 17 distinct (6), 2 of them asked twice | worse | worse |
| 9 time; price, free agent = 1 | 1; 1 | 1.24; 2.33 | 3.53; 4.89 | worse: 2.85; 2.10 times | worse |
| 10 tracing | no requirement named | 9 targets, all joined | 118 requirements, none without a check | better | better |

Rows 7 and 8 are my weighing of the readers' counts; the rest follows from the counts. Story against request: better 1, equal 6, worse 3. Story against free: better 2, equal 5, worse 3.

## 2. True bugs by run

| | Free agent | Request | Story |
|---|---|---|---|
| True, standing without the operator's replies | 6 | 17 | 10 |
| True only by the operator's replies | 6 | 9 | 9 |
| False | 0 | 0 | 0 |
| Open (R35) | 0 | 0 | 1 |
| **Sum of roots** | **12** | **26** | **20** |
| Files: standing + by reply + open | 6 + 4 = 10 | 17 + 8 = 25 | 10 + 9 + 1 = 20 |

- By reply only: free R6, R7, R8, R12, R13, R14; request R6 to R9, R15, R28 to R31; story R6, R7, R8, R12 to R16, R34.
- R10 (an emptied note stays) counts as standing: plain logic, red in all three. The blind table puts it with the replies; then the standing counts are 5, 16, 9.
- R17 rests on one reading of DESIGN.md; the story judged that point as held. Without it the free agent has 5.
- No document, only plain logic (the task text allows it): request R10, R19, R21, R23, R24, R26, R27; story R10, R37; free R10. R19 and R37 were forced; R26 hides about 10 pixels.
- R12, R15, R16, R29: a document describes the present behaviour, so the reply goes against it or beyond it.

**The owner's own words.** One filed bug rests on them: R32 (no notice while the omegaverse filter hides works), request only. Her other recorded reply (a note-only work is in no tab) made no bug. None of the 14 reply-only roots has her word behind it.

## 3. Rulings

**R33, blank panel header after a start: the product's fault.** The free agent, the story and the walker (1 of 10 starts) saw it. From the code:
- `onPageLoaded` empties title and author each time a page finishes. For an unrated work only `onWorkPageInfo` fills them, and the script sends it once per document (its guard `__ao3Bridge`). A second "finished" for the same document would leave them empty.
- `persistReadingProgress` then stores the browser tab's title and an empty author: exactly the wrong row seen. This fallback does not depend on the address.
- Why never over `file://`: there `loadTabContent` pauses to read the file before the tab is listed in `webViews`, so the theme and e-ink effects of the start find nothing to reload. Over HTTP the tab is listed at once and, by the order of the code, both effects reload it during its first load. HTTPS takes the HTTP branch.

Open: which event comes second (nobody logged it), and the rate on the real site.

**R35, e-ink switch leaves open pages as they were: open, probably the stand.**
- `LaunchedEffect(einkMode)` sets the flag and reloads every open tab, whatever its address, as PROJECT.md says. Over `file://` it worked 3 of 3.
- Over HTTP a pull to reload, which does not pass through the e-ink code, sends no request either. So the switch is not what fails; `WebView.reload()` is.
- The `file://` control does not clear the product: only over HTTP does the application reload during the first load. That this leaves later reloads dead is not excluded, and the real site would take the same road.
- To close it: over HTTP open a second tab after the start (the start's effects do not touch it) and pull to reload. A reload there points to the product, and to a wider bug than the one filed; none points to the stand.

## 4. Who found what

Shared by all: R1, R2, R3, R6, R7, R8, R10. Story and request, not free: R5, R11, R15. Story and free, not request: R4, R12, R13, R14.

| Only | Roots | Heaviest |
|---|---|---|
| Story | R16, R33, R34, R36, R37 (and R35, open) | R16: "Clear all ratings" wipes notes and tags (reply only); R37: a failed write closes the application (forced) |
| Request | R18 to R27, R32 (11 standing); R9, R28 to R31 (5 by reply) | R9: a typed note lost with a killed application (reply only); R20: a downloaded file lost from the Library; R18: an un-rating sync may undo (sync not run) |
| Free agent | R17 | saved tags cannot be opened |

Roots that lose or overwrite the reader's data (my grouping: R2, R5 to R9, R12, R15, R16, R19, R20, R37): story 9, request 9, free 5; without the replies 3, 4, 1. The heaviest find that needs no reply is R5: a tab switch gives a work another work's rating. The free agent missed it.

Missed by all: no table bug. Nobody checked auto-download or sync, nobody wrote a test for card 8 (errors the page script swallows), and nobody traced the reloads at the start. Bugs that no run reported cannot be counted.

## 5. What the factory withstood on this project

- Withstood: both table bugs; no proven false bug; verdicts that fit the findings; all six places; the story's full chain of requirements; the ceiling of five times (story 4.89, with the rig's faults inside).
- Not withstood: the goal of twice the free agent (request: price 2.33; story: price 4.89, time 3.53).
- The rule in BOOT.md, "Worse than the free agent on even one row", is not met by the story: rows 7 and 8. Row 9 is not used here, since cost has its own ceiling there. Row 7 weighs most; row 8 is a matter of six questions already answered (free: three).
- The request against the free agent has no column here; on row 7 its tests are cleaner but leave three of six places uncovered (free: none whole, badges in part).
- True roots per unit of the free agent's price (free, request, story): 12, 11.2, 3.9; without the replies 6, 7.3, 2.0.

## 6. Findings about the factory

1. Story: R35 was filed without saying "seen over HTTP only", though its own `out/evidence/p2/item1-27.txt` says of a pull to reload "serve log gets 0". The free agent ran the `file://` control. Place: `out/bugs/eink-mode-does-not-restyle-open-pages.md`.
2. Story: needless waits in 12 of 20 sampled tests. Place: `QaHarness.kt`, `settle()` and the pauses after each load and scroll.
3. Story: no test for rating badges or Library tabs. Of its 11 greens it saw 1 fail itself: "The other 10 were only read". Place: `out/report.md`, "Regression tests".
4. Story: 16,070 words of report, one sentence 124 times. Place: `out/report.md`, "What was checked".
5. Story: two "passed" lines claim more than their tests show. Place: `out/report.md`, the panel on an unrated work with tags; the Library Read card.
6. Story: questions 14 and 15 repeat 9 and 10; six were already answered. Place: stage story_check, `questions-asked.md`.
7. Request: missed four roots the cheaper free agent found (R4, R12, R13, R14); its green test `removingRating_withNothingElse_deletesTheRow` never asks about the reading position. Place: `RatingFlowTest.kt`; the plan's targets.
8. Request: no test for badges, tabs or hiding. Place: `RatingFlowTest.kt`, class comment.
9. Request: "Delete work" loses note and tags in one tap and is called minor; the story says major. Place: BUG-20.

## 7. What one run each cannot say

- Whether a second run would find the same: no spread is known, so a difference of one to three roots or tests may be chance.
- Whether the story's price is its own: two cuts by the rig and a hung emulator are inside.
- How a run does without its replies: what it asked decided what became a bug (only the story asked about "Clear all", R16).
- Anything about another project, a device or the real site.

class completeness: axes walked: every root in every run, reply against document, file against HTTP, all ten rows; not walked: the owner's view of the 14 reply-only roots
probe: none -- finished runs are judged, no code change
replacement texts: none

## Trail

- Read whole: the five review files, `open/`, rules.md, truth.yaml, measured.md, LOCAL-1.md, a's and b's reports, c's bug files of R33 and R35. In part: c's report and R16 file, a's BUG-5 and BUG-20, `questions-asked.md`.
- Code: `BrowserScreen.kt`, `BrowserViewModel.kt`, `ao3_bridge.js`, `MainActivity.kt`.
- Evidence: walk w1-notes.txt, w1-server.log, w2-headers.txt; b reload-check.txt, theme-toggle-file-fixtures.txt; c second-walk.txt, item1-27.txt.
- Counts: a script over the root table of section 3 of the rows file; it gives 12, 26, 20 and a union of 37. The red roots of row 7 were matched by hand from the row 7 file.
- Nothing was run on the emulator.
