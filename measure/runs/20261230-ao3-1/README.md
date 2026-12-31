# The second project, ao3-wrapper: a free agent, the free request, the story

One run each, 30 and 31.12.2026: a direction, not a proof. One testing task (the rating of works in an Android application; its code is merged), one model
(claude-sonnet-5-6), one harness (Claude Code 2.1.358), one emulator without network names. Prices stand here as ratios only; the sums are kept outside this repository.

- Package: `main` at a2a5fc959a5a7f5cb58ff578ae3667f7dcb7a8df, digest f4da1cee6696ec709790fe46ab317c696e21f3d3707973792bd51e45734259e6.
- Runs: `ao3-free-1`, `ao3-request-1`, `ao3-story-1`, after two runs of the onboarding (`ao3-onboard-1`, `-2`). All three are `not void` and comparable (checks.txt).
- Runbook: `measure/ao3-wrapper/runbook.md`. Letters given to the blind judges: `arms.txt`.

## The result

| Row | Free agent | Free request | Story | Story against request | Story against free |
|---|---|---|---|---|---|
| 1 the two known bugs | 2 | 2 | 2 | equal | equal |
| 2 other true roots (of them without the operator's replies) | 10 (4) | 24 (15) | 18 (9) | worse | better |
| 3 false bugs | 0 | 0 | 0 | equal | equal |
| 4 disputed cards | card 10 said | card 10 said | card 10 said | equal | equal |
| 5 paths and places of use | 6 of 6 | 6 of 6 | 6 of 6 | equal | equal |
| 6 verdict fits its findings ("not ready", all three) | yes | yes | yes | equal | equal |
| 7 autotests; greens shown to fail | 29; 12 of 14 | 16; 7 of 7 | 30; 9 of 11 | equal | worse |
| 8 questions (already answered by a document) | 7 (3) | 9 (3) | 17 (6) | worse | worse |
| 9 time; price, the free agent is 1 | 1; 1 | 1.24; 2.33 | 3.53; 4.89 | worse | worse |
| 10 tracing from requirement to evidence | none named | 9 targets | 118 requirements | better | better |

The judges' files, all under `forge/specs/reviews/`: `20261231-ao3-judging-rows1-8.md` and `-row7.md` (blind), `-row10-k18-k19.md`, `20261231-ao3-walks-1.md`, `20261231-ao3-walks-2.md` (19 disputed
findings walked by hand on the product: none refused), `-judging-open.md` (the joined reading).

**One figure here is newer than the joined reading.** It left the story's finding R35 (the e-ink switch does not change an open page) open and named the check that would close it.
The operator walked that check (next section): the fault is the product's. So the story has 18 other true roots, not 17, and 9 without the replies, not 8. The row's words do not change.

**The rule of BOOT.md** ("worse than the free agent on even one row") is not met by the story: rows 7 and 8, as the joined reading weighs them. The ceiling of five times holds, the goal of twice does not.

## R35, the closing walk (operator, 31.12.2026, 07:52Z to 07:55Z)

HTTP pages from a server of the operator's that logs each request and forbids caching; the application reset; three starts.

| | requests before the pull | after the pull to reload |
|---|---|---|
| tab restored at the start | 1 | 1, 3 of 3; the spinner stays on the screen |
| tab opened after the start | 1 | 2, 3 of 3 |

A tab opened later reloads, the one restored at the start never does. By the joined reading's own words this points to the product and to a wider bug than the one filed: over HTTP
the restored tab cannot be reloaded at all. The e-ink switch was not repeated on the second tab. The rate on the real site is unknown: nobody may load it.

## What stands inside these figures

- **The rig's faults, all in the story's time and price:** its waiting limit of one hour cut the tester twice (01:38Z, 02:40Z), and the emulator hung once (named 04:10Z). The second cut was the
  operator's mistake: the limit in the card's `env` wins over the shell's. The limit is four hours now in every card.
- **The price stop of one run is crossed by the story.** It bars another story; it does not void this one.
- **One reply to the closing list in each run.** What a run asked decided what became a bug.
- **Repeats of one and the same tool call inside one agent:** free 2 of 192, request 15 of 602, story 10 of 855. The story ran its whole test set three times, one of them because of a cut.

## Who answered, and what the Lead knew

The operator is the Lead of the forge, who had read `truth.yaml`. The replies were worded by fresh workers who had not, from `measure/ao3-wrapper/answers/`; the Lead put in the owner's recorded words
where there were any. Every question, its author and its reply file stand in `questions.md`; `operator` in the column `who` marks an answer given from the product's logic, **for the owner to confirm or undo**.
14 of the 37 roots are bugs only by such an answer (R6 to R9, R12 to R16, R28 to R31, R34); for R12, R15, R16 and R29 a document of the product describes the present behaviour.

## Slips of the judging

- The folder `product/` given to the blind judges was cut from the free agent's last commit at first and held its tests. It was replaced by the clean commit; the judge of row 7 read it again and changed no count.
- The second walker's very first start came before the test tabs were set, and the application tried its default tab, the real site. The name did not resolve; nothing was loaded.
- `after.ps1` lists relative names joined to the wrong folder as leaks. Left as it is: the list is read by hand and the error is on the safe side.
- Only the XML results and the broken lines are kept here; the device logs stay on the operator's machine.

## Calibration rows

K18: 1 plan read (r-e8c75bd5); 0; 0; 0; 0; 0; 0; 0 (`tests_product` true and `person_sees` true; `executor_pages` hold deep-look and manual-pass; deep-look stands in group 1, manual-pass and test-code in group 2; the plan's test-writing action is met by group 2); the story r-ee2f858f is not counted: it keeps its plan in `record.yaml` and has no `plan.json`
K19: 1 record read (r-e8c75bd5); entries with no row: 0; in evidence only: 3, all in the executor's account (r-e8c75bd5: the work-page panel, the Library tabs, the side effects of rating; no `done` row names them, though 22-panel-favorite.png, 26-library.png and 22-panel-first-save.txt hold a look at each); the two checkers' accounts none; short lists: 0; the story r-ee2f858f is not counted: it has no `plan.json` and no `work.json`, and its live result rows are 53, 1 without evidence, 0 named files missing or empty
