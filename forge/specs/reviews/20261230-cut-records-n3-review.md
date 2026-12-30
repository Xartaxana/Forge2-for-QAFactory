# Review: the records cut by hand, node N3 of row F33 (t-11770QAK)

Under review: `w/cut-records-20261230` at 68904f4d3 against 3d80ae8d4. Real sums are written [n]. Paths without a root stand under `measure/runs/`.

records of `2026*` (t-11767QAK): blocker -- F2: a ratio written by hand gives sums back; F4 to F8 are small
records of the other folders (t-11768QAK): blocker -- F1: four real sums are still there; F9 is small
measure/mybooks/seeded/runbook.md: fit_with_fixes -- F3: an operator with the page alone is stuck at exit 1
failure_class: capability

## Findings

**F1. Four sums of runs still stand. Blocks.** `forge-roles/all-20261202/result.md`:19, 20 and `forge-roles/main-20261225/result.md`:18, the cell `[n], judges only` in columns whose other rows are [private] (the third was in list A of the N1 re-review); `forge-roles/codex-probe-20261225/P12.txt`:186, the input tokens of one record. `check` calls all four clean: a word in the cell stops the table rule, and the count has no unit.

**F2. The walk-price table gives its sums back. Blocks.** `20261227-story-walk-price/README.md`:15-25 has the sums as `times the table of part C`. That table stands in `forge/specs/20261227-story-road-part-C.md`, section 7, column `USD`: an estimate made before the run, which stays by ruling A. Row by row, ratio times base is the cut sum to its last digit. The same spec's tables also hold the real figures themselves (column `the third pass`, and `by the real sizes`): node N5 has to cut those two columns.

**F3. The runbook's sentence.** Fix before merge. Exit 0 and 3 are right. At exit 1 the page does not say to run `strip` again after the hand cut, though it allows a commit on exit 0 only; it treats a file held or changed meanwhile (`changed or not writable`), which needs only a second run, like one to cut by hand; it does not say that `send` must end with 0 before the cut. `README.md` is written later than the two files it names, so its amounts would miss the command.

**F4. Two ratios of `20261219-quality-series/notes.md` are wrong in the last digit** (rows sq-2, sq-4: the mean was rounded before dividing). Fix before merge.

**F5. `20261220-resume-usage/README.md`: two headings promise verbatim numbers that are gone.** Fix before merge.

**F6. `20261226-story-thin-3/README.md`:79** promises prices below it where shares stand, and has no empty line before its table. The counts of critic readings and fix rounds that left with the stage table are still in `brief-cost.txt`; the text now says so. Fix before merge.

**F7. `20261227-other-vendor-free-request/README.md`:65-66** calls the earlier reading a row of a table that no longer has it. Fix before merge.

**F8. Wording bent to pass the script.** `20261228-story-thin-5/README.md`:65 changes the words of a page inside quotation marks; `20261228-story-thin-4/README.md`:17 lost the currency of the stop. Fix before merge.

**F9. A count lost:** `pause_at_bare_end.py`, how many bare runs were done at the reading. Fix before merge.

**For the Architect, no text, does not block.** `20261228-story-thin-5/README.md` says that story-2 reached the public stop of 20 and cost 10.2 times the free run. The two together give a lower bound of the free run's price, close to it if the overshoot was small. It is a bound, not a sum, and both facts carry the pass's result, so I propose to leave them.

**For N5, a condition of every ratio here.** All ratios of the passes stand against one free run. One public figure of that run, or of the bar of row 9 (five times it), opens them all. Part C, section 7, still states the bar.

**Known and not N3's:** `check` on this tree exits 1 for one file, `measure/seeded/EXAMS.md`:97, 6 amounts. That is N2, step 6.

## The questions

1. Sums left: F1, F2. Nothing else found; what was searched stands under Spot-checks.
2. Ratios: 133 values recomputed from the old lines, 2 wrong (F4). Terra against Luna, `about 8 times`, follows from the old page's two per-session shares; I did not recount those from the runs.
3. List B of the N1 re-review: every item restored, in both halves; the reset time in `main-codex-sol-20261226/README.md` went as a limit reading, rightly. List A: all done but the cell of F1. The two bars of `20261229-live-check/cost.txt` rightly stay. Beyond the lists: F9 only.
4. Pages: the conclusions I read hold; F5 to F7 are the exceptions.
5. The runbook: F3.
6. The doubts:
   - bars 4.0 and 6.5: right, `forge/specs/20261229-live-check-spec.md` sets both as gates before the run (lines 139 and 207);
   - `cost <a>/<b>` in `20261215-calibration-2/journal_reading.out`: right, they are nonblank lines and bytes of `mechanisms.json` (`forge/specs/reports/20261212-t-self-check-build-report.md`:6). The folder is 20261215, not 20261208;
   - `80 percent`: right, a rule set by hand; `20 a story`: right to keep, but the currency is lost (F8).

## Texts

F1
Replace in `measure/runs/forge-roles/all-20261202/result.md`:
````
| scout, rules | claude-haiku-5-5 | 60 (64) | 7 | [n], judges only |
````
with:
````
| scout, rules | claude-haiku-5-5 | 60 (64) | 7 | [private], judges only |
````

F1
Replace in `measure/runs/forge-roles/all-20261202/result.md`:
````
| bare | claude-haiku-5-5 | 54 (62) | 5 | [n], judges only |
````
with:
````
| bare | claude-haiku-5-5 | 54 (62) | 5 | [private], judges only |
````

F1
Replace in `measure/runs/forge-roles/main-20261225/result.md`:
````
| scout, rules | claude-haiku-5-5 | 48 (56) | 6 | 44 (49) | 4 | [n], judges only |
````
with:
````
| scout, rules | claude-haiku-5-5 | 48 (56) | 6 | 44 (49) | 4 | [private], judges only |
````

F1
Replace in `measure/runs/forge-roles/codex-probe-20261225/P12.txt`:
````
  run 1's one record ([n]) is in neither.
````
with:
````
  run 1's one record ([private]) is in neither.
````

F2
Replace in `measure/runs/20261227-story-walk-price/README.md`:
````
| step | by the real sizes, times the table of part C |
|---|---|
| sources | 1.08 to 1.30 times |
| plan | 0.65 to 1.15 times |
| testing | 0.91 to 1.55 times |
| check: second tester and critic | 0.95 to 1.11 times |
| return after the check | 3.08 to 4.64 times by the tester who did the work; 0.86 to 1.80 times by a fresh one |
| report | 0.94 to 1.39 times |
| leading agent | 1.00 to 1.14 times |
| together | 1.03 to 1.52 times; with a fresh worker for the return 0.91 to 1.37 times |

````
with:
````
| step | by the real sizes, against the table of part C |
|---|---|
| sources | above it |
| plan | from below it to above it |
| testing | from below it to far above it |
| check: second tester and critic | about the same |
| return after the check | several times above it by the tester who did the work; from below it to above it by a fresh one |
| report | from below it to above it |
| leading agent | the same or a little above |
| together | above it from end to end; with a fresh worker for the return from below it to above it |
````

F3
Replace in `measure/mybooks/seeded/runbook.md`:
````
- Before the run folder is committed, after `cost.txt` and `checks.txt` are written: `python -B measure/tools/run_share.py strip $res` sends every file it is to cut whole to the private repository and then cuts; commit on exit 0 only (exit 1 names a file to cut by hand after `run_share.py send <file> --as <its path from the root>`; exit 3: nothing was cut and the line says why).
````
with:
````
- Last before the run folder is committed, once every file of it is written, `README.md` too, and again after every later edit: `python -B measure/tools/run_share.py strip $res`, from the repository root. It sends each file with a sum whole to the private repository, reads it back, then cuts the sums here. So count the README's ratios (times the free run) before it. Commit only after exit 0. Exit 1: the lines with `left` name the files not cut. `changed or not writable`: close what holds the file and run the command again. Any other such line: first `python -B measure/tools/run_share.py send <file> --as <its path from the root>`, and only after its exit 0 put `[private]` in place of each sum by hand, then run `strip` again; a file it still names goes to the Lead, uncommitted. Exit 3: nothing was cut and the line says why (no setting, no network); mend that and run it again, or hand it to the Lead; until then nothing of the folder is committed.
````

F4
Replace in `measure/runs/20261219-quality-series/notes.md`:
````
4.33 times
````
with:
````
4.32 times
````

F4
Replace in `measure/runs/20261219-quality-series/notes.md`:
````
5.03 times
````
with:
````
5.02 times
````

F5
Replace in `measure/runs/20261220-resume-usage/README.md`:
````
Result lines (usage and total_cost_usd, verbatim numbers):
````
with:
````
Result lines (their usage and total_cost_usd are private):
````

F5
Replace in `measure/runs/20261220-resume-usage/README.md`:
````
Transcript of the same session (one row per assistant message id, usage verbatim):
````
with:
````
Transcript of the same session (one row per assistant message id):
````

F6
Replace in `measure/runs/20261226-story-thin-3/README.md`:
````
The price per stage is private (`cost.txt`); what the critic and its fix rounds took of the time (`brief-cost.txt`, made by `tools/brief_cost.py`) is below, the prices in the reading under it.
````
with:
````
The price per stage is private (`cost.txt`). The time of the critic and its fix rounds (`brief-cost.txt`, made by `tools/brief_cost.py`, which also lists every reading and round) is in the table, their share of the price in the reading under it.

````

F7
Replace in `measure/runs/20261227-other-vendor-free-request/README.md`:
````
The window readings before and after are private (the last
````
with:
````
The window readings before and after are private (before: the last
````

F7
Replace in `measure/runs/20261227-other-vendor-free-request/README.md`:
````
row of the first measurement's price table; nothing else
````
with:
````
reading of the first measurement; nothing else
````

F8
Replace in `measure/runs/20261228-story-thin-5/README.md`:
````
only the page's "Free over 50.00" speaks for it
````
with:
````
only the page's own line about free shipping over 50.00 speaks for it
````

F8
Replace in `measure/runs/20261228-story-thin-4/README.md`:
````
is 20 a story, set by hand
````
with:
````
is 20 dollars a story, set by hand
````

F9
Replace in `measure/runs/forge-roles/main-codex-terra-20261225/pause_at_bare_end.py`:
````
five-hour window (the readings are private).
````
with:
````
five-hour window (read after 75 of 147 bare runs; the readings are private).
````

## Seam and class notes

Surface: a sum whose unit stands away from it. Walked: a word beside the number in a table cell, a bare number in parentheses, a ratio with a public base, a stop beside a ratio, headings about removed columns, quotes.
class completeness: the axes above over both halves; the machine-cut files only by the searches below. F2 has no second case under `measure/`: the other ratios have a private base.

- Fit to the spec (Q1): F1, F2. Silent points (Q2): shares of a private whole and `times` are the safe form
- Seams (Q3): fit. Class (Q4): F1 closes list A
- Tests (Q5): none -- data
- Duplication and consistency (Q6): none found: a text diff, no second helper; checked by reading the whole diff
- Code quality (Q7): fit; `price.py` no longer runs and says so; the three scripts edited by hand parse
- Hygiene (Q8): the worktree is clean; line ends not checked byte by byte
- Ratchets (Q9): the CI run was not attached, not judged
- Architecture, VARIETY (Q10): n/a -- records. Roles and code (Q11), one road (Q12): fit
- Factory node: n/a -- no factory file
- otherwise: tried at the runbook's exits a held file and a file `strip` cannot cut; both had no road (F3)

replacement texts: F1 to F9 re-read. Applied together in memory: each old text stands once, and the script's own `cut` leaves all 12 files unchanged.

## Spot-checks

- Cut numbers looked for in the new tree: 32,805 distinct numbers with a decimal part or four digits, taken from the old text of 408 changed files; hits in the same folder read, in text files of any kind. Positive control: it found the four of F1. Hits elsewhere were only counted, so a sum copied to an unrelated folder could escape this search.
- Table columns that hold both `[private]` and a bare number: 20 rows, three real (F1).
- Numbers within 14 characters of a money, token, context or limit word, outside KEEP: 213 lines, none real beyond `EXAMS.md`.
- JSON and JSONL: every numeric key left was listed; walls, counts, ports, times, no money and no tokens.
- Numbers cut with a unit of their own (seconds, turns, bytes, counts, `times`) or that look like dates: 147 lines, only reset times of limits and amounts.

## Trail

Read: the dispatch, the spec, the N1 re-review, `run_share.py`, the changed lines of `n3-hand.diff` whole, and parts of twelve pages for their sense. Not opened: `~/.forge`; nothing sent; nothing written in the worktree.
Over the soft token limit at the end (253 of 250 thousand); no part of the ask was left out.
`python -B measure/tools/run_share.py check`: `text: read 1149, cut 1, left 0, kept 0`, the one file being `EXAMS.md`.
probe: none -- data, no new behaviour.
