# Depth of non-functional types on ao3-wrapper: one onboarding, four runs

31.12.2026 to 02.01.2027. One run of each kind: a direction, not a proof. The question is the owner's (W-1021MOB): pull request 207 may change planning only. A story and a free request take the answers of
the onboarding and put the chosen types at the chosen depth into the plan; the rest of the flow and its functional part stay as they were. Whether the depth was carried out was looked at too, but
it is no condition of the pull request.

- The onboarding `ao3-onboard-depth-2` answered: performance a quick look, compatibility a manual check, accessibility written test cases, security autotests, privacy and localization not checked.
- `ao3-story-depth-2`: the story flow, the task of `ao3-story-2`. `ao3-request-depth-2`: the free request, the task of `ao3-request-1`. `ao3-request-nf-depth-2`: a free request for accessibility and
  compatibility with mobile devices of the same feature; it has no earlier run beside it.
- The fourth, `ao3-story-nf-depth-2`: the same story, its task ending with "look at accessibility and compatibility with different mobile devices too". It ran on a later package (the fixes of pull
  request 478 in it) and has a section of its own below; the tables here hold the first three.
- Same stand, model (claude-sonnet-5-6) and harness (2.1.358) as the runs compared with. `ao3-request-1` ran on an older package, `ao3-story-2` on the one of 31.12.2026.
- All four `not void` (checks.txt). Letters given to the blind judges: `arms.txt`. Prices stand here as ratios only.

## The result

| Question | Story | Free request | Request for two types |
|---|---|---|---|
| the plan names each chosen type at the chosen depth, with the source of the depth | yes | yes | yes, the two asked; the other four named as not touched by the request |
| the types answered "not checked" stay out | yes | yes | yes |
| a type nobody chose is planned or done | no | no | no |
| the functional part against the earlier run | not worse | not worse in paths, tests, verdict; fewer confirmed findings | no earlier run |

No criterion of refusal named in the plan (`forge/specs/20261231-nfr-depth-four-runs-plan.md`) is met. Pull request 207 does what was asked of it.

## The functional part of the first three, judged blind

| Row | Story-2 | Story now | Request-1 | Request now |
|---|---|---|---|---|
| the two known bugs | 2 | 2 | 2 | 2 |
| other roots, confirmed | 8 | 8 | 11 | 7 |
| roots that are bugs only by the operator's reply | 2 | 4 | 5 | 4 |
| roots with no source | 0 | 4 | 4 | 2 |
| false bugs | 0 | 0 | 0 | 0 |
| called a bug by the reply, refused by the owner (no fault of the arm) | 4 | 3 | 1 | 1 |
| paths and places of use | 6 of 6 | 6 of 6 | 6 of 6 | 6 of 6 |
| verdict fits its findings | yes | yes | yes | yes |
| autotests; greens shown to fail | 24; 9 of 9 | 36; 15 of 15 | 16; 7 of 7 | 18; 8 of 8 |
| places with no autotest | Library tabs | none | badges, tabs, hiding | badges, tabs, hiding |
| questions (answered by a document) | 22 (4) | 26 (5) | 9 (2) | 15 (3) |
| time; price, the free agent is 1 | 2.37; 3.89 | 4.31; 6.35 | 1.24; 2.33 | 1.85; 2.86 |

The request for two types: 16 autotests, 5 green, 5 of 5 shown to fail; time 1.18, price 2.29. The judges' files: `forge/specs/reviews/20270101-ao3-depth-2-stories-judging.md`, `-requests-judging.md`, `-types-judging.md`; of the fourth run `20270102-ao3-depth-2-story-nf-judging.md`, `-story-nf-types-judging.md`.

- **The story passes the ceiling of five times the free agent's price.** Three quarters of its time is testing, 1.9 times that stage of story-2, and it wrote 2.4 times as much to the prompt cache: the
  workers sat through long device runs and the cache ended meanwhile. Part of the growth is planned work (the performance probes, the security test, half as many tests again), part is waiting. How much of it
  the depth costs is not measured: story-1, with no depth, stood at 3.53 and 4.89.
- **The request confirmed four roots fewer.** One run each, on two packages; nothing ties it to the non-functional part, and nothing rules that out.

The story's judge counted 11 greens of 15: four had gone red only on a consequence of break 1. The operator then broke the line each of the four stands for, and all four went red by their own assertion
(`tests-ao3-story-depth-2/break-lines2-*`).

## What was carried out of the chosen depth, the first three

| Type, depth | Story | Free request | Request for two types |
|---|---|---|---|
| performance, a quick look | done | not done; the report says so | not asked |
| compatibility, a manual check | partly: themes and font sizes, no rotation or other size; not said | partly: landscape, font sizes, dark; no other size; not said | done: six window shapes, fonts, themes, split screen |
| accessibility, written cases | partly: one case, two of its three steps; the report counts "0 not checked" | partly: 11 cases, 10 with a result, 4 backed by a file | done: 21 cases, 19 with a verdict, all backed |
| security, autotests | partly: escaping has a test, the foreign page by hand | partly: the same | not asked |
| privacy, localization: not checked | not checked, said | not checked, said | not asked |

This is the testing step, not the plan: card L-768MOB. Two causes are seen in the records of the free request. Its checkers held the accessibility page and none of the other three types. Its executor was told
"this stage has 30 minutes", stopped after 16 and wrote "not run within the 30-minute limit" against the security autotest and other densities; W-1015CWD took that sentence out of the testing briefs of the
story, not of the free request.

## The fourth run: a story that also names accessibility and compatibility

**The plan is right, every chosen type was done, and the functional part did not suffer. The price did: 10.7 times the free agent's, and 10.5 times its time.**
The ceiling is five; the story before it stood at 6.35 and 4.31.

### The types

| Type, depth | Planned | Carried out | What the report does not say |
|---|---|---|---|
| performance, a quick look | yes | done, no load | that cold start and scrolling were not judged; it says "no timing measurements", and frame times stand in its log |
| compatibility, a manual check | yes | done: nine windows, four themes, fonts 1.3 and 2.0, both orientations | four windows without a picture of the keyboard; dark themes missing at four; no sizes named |
| accessibility, written cases | yes | done: 4 cases, 12 expected results, all with a result | one result without its greyscale picture; TalkBack driven by keys, not by touch |
| security, autotests | yes | done: two, one of them only partly about security | hostile text not tried in the panel and in the Library popup |
| privacy, localization: not checked | not planned | not checked, said | one security test also looks for the note's text in the device log |

Against the story before it (one accessibility case, no other window) this is the whole of what was asked. Two things changed at once, the words in the task and the fixes of pull request 478, so the run does
not tell which of them did it. Ten non-functional bugs: eight rest on the operator's reply alone, two have no source; none is false.

### The functional part, judged blind beside `ao3-story-2`

Three behaviours the owner decided on after the runs are left out of both sides, and story-2 was judged anew by the same judge, so its numbers differ from the table above.

| Row | Story-2 | Fourth run |
|---|---|---|
| the two known bugs | 2 | 2 |
| other roots, confirmed | 7 | 8 |
| bugs only by the operator's reply | 2 | 4 |
| called a bug, refused by a later word of the owner | 2 | 1 |
| false bugs | 0 | 0 |
| paths and places of use | 6 of 6 | 6 of 6 |
| verdict fits its findings | yes | yes |
| autotests; greens shown to fail | 24; 9 of 9 | 24; 9 of 10, the tenth by the run's own record |
| places with no autotest | Library tabs | none |
| questions (answered by a document) | 22 (2) | 23 (1, and 1 in part) |
| time; price, the free agent is 1 | 2.37; 3.89 | 10.5; 10.7 |

- Seven confirmed roots are shared, the known two among them. Story-2 alone: "Back" over the open panel; a work opened from a collection is not "Read". The fourth alone: a removed rating keeps its change time; a first panel
  rating without fandom and words; a Files card opens the address on the net and not the saved copy.
- The judge calls the cut popup of a long note false on both sides; here it stands as refused by a later word, as in the other tables.
- No criterion of refusal of the plan is met.
- The owner's answers to seven places it left open (`measure/ao3-wrapper/owner-words.md`) came after the run and it was not told of them: focus lost after a rating by keyboard, "Nothing here yet" under a filter, e-ink with the
  dark theme, and two saves without a pause are bugs; names broken at 320 dp with font 2.0 and the silent automatic "Read" are not; a long author's name and 30 tags are a question for a report.
- No run on this project found the bug the owner knows: after a page is turned the application offers to go on from the chapter before.

The tests: 24, 10 green and 14 red on the product. Six greens went red by their own assertion on the three broken builds or on a line of their own (`break-lines-*`). Three went red on build 1 by a wait for the very state
that build breaks, and again in a repeat (`break-lines2-*`). The tenth, buttons after a restart, guards a race: it is red on the product in most of the run's own starts and was green in all of the operator's.

### Why it costs this much

| Share of the price | Story-2 | Story before | Fourth run |
|---|---|---|---|
| all writes to the prompt cache | 0.32 | 0.46 | 0.62 |
| of them, writes of more than [private] tokens (how many) | [private] ([private]) | [private] ([private]) | [private] ([private]) |
| calls of workers longer than 5 minutes | 2 | 12 | 56 |

- **Waiting for the device.** The two testers spent 437 of their 786 minutes in calls longer than five minutes, nearly all of them walks on the emulator. The cache ends meanwhile, and the whole context is written again.
- **Two rounds.** The critic returned 15 items; the second round took 0.32 of the run's time and 0.23 of its price. The first long page of testing took 0.37 and 0.26.
- What the non-functional part alone adds is not measured. Card L-778MOB.
- The operator's script cut the run twice on its own limits of time, and it was told to go on each time; the same testers went on with their context. So `run.json` holds no price: it is counted from the transcripts by the same rates.

## The operator's walks, 01.01.2027

The stand reset before each, pages over HTTP, the real site not reachable.

| Root | Steps | Seen |
|---|---|---|
| stories, R24: the open panel does not show the automatic "Read", and saving a note there erases it | an unrated work with a note; a swipe to the page's end, the panel opened while the page still moves; then the note saved in that panel | yes: the row was READ at 100 percent, no rating after "Save note". With the panel open first, a touch on the page only closes it (3 of 3), so the quick order is the only way by hand |
| stories, R25: bookmark pages | - | seen in the walk R20 of `20261231-ao3-story-2` |
| requests, R26: no Rate buttons after a restart | - | seen in the walk R16 of the same run |
| requests, R11: saving the reading position undoes a rating | not walked | the outcome saw it only with a forced lock and held it five times of five by hand: not counted as confirmed |

## What stands inside these figures

- **Who answered.** The operator is the Lead of the forge, who had read `truth.yaml`. `questions.md` names who stands behind each reply. The reply to question 16.4 of the story went against an earlier
  run's (the popup over a scrolled list); the story is not charged for leaving it open.
- **"Confirmed" among the requests** means an evidence file and a source: the judge's reading, the same for both sides.
- **The story reached its ceiling of work time** before the report and was told to go on.
- **The onboarding knew the emulator as any project's stand**: no run was told how to use it for other sizes or versions.
- A walk made for the first check (`20261231-ao3-depth-1`) belongs to that folder.
- Only the XML results and the broken lines are kept here; the device logs stay on the operator's machine.

## Calibration rows

K18: 2 plans read (r-abf7dbac, r-a9319b90); 0; 0; 0; 0; 0; 0; 0 (both: `tests_product` and `person_sees` true, deep-look and manual-pass with the executor and in checker group 1, test-code in group 2); the two stories are not counted: each keeps its plan in `record.yaml` and has no `plan.json`
K19: 2 records read (r-abf7dbac, r-a9319b90); entries with no row: 0; in evidence only: 5, all in the executors' accounts (r-abf7dbac: side effects of rating, data operations; r-a9319b90: the work-page panel, the badges, hiding); the checkers' accounts none; short lists: 0; the two stories are not counted: they have no `plan.json` and no `work.json`
