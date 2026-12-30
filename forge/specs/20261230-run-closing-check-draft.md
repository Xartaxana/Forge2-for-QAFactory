# The closing check of a measuring run (row F10, node N4): draft

designer: t-11698QAK, `C:/QAFactory/forge2-repo/forge/specs/20261230-run-closing-check-draft.md`

## Revision r1 (the Lead, 30.12.2026): the 16 findings of `forge/specs/reviews/20261230-run-closing-plan-review.md`, its texts taken as they stand

1 -> `resumed` by its choice -> 5. 2 -> R14, `stopped` known -> 5, 6, 8. 3 -> R3 for every run with 0 stops -> 5, 6, 10, 13. 4 -> `--free`, R17 -> 3, 5, 6. 5 -> R15, R16 -> 6. 6 -> how R13 compares -> 6. 7 -> what a group is -> 6. 8 -> tests 1 and 4 -> 10. 9 -> the numbers reach the writer -> 9. 10 -> an unreadable folder is exit 2 -> 3. 11 -> five points closed -> 3, 5, 6. 12 -> the fourth pass's line of the runbook -> 9, 11. 13 -> 4. 14 -> 10. 15 -> 9. 16 -> `stage_cost.py` joins the owns -> 2, 11.

## Revision r2 (the Lead, 30.12.2026): the K18, K19 and K25 lines of the README

The Architect's clause to row F10, from the weekly calibration (its row K25: the fourth pass left none of the three lines). `K18:` and `K19:` are written when the run ends, so the check before the hand-over asks for them (R18). `K25:` is written from the judge's table, so it can stand only after the judge: `--judged` asks for it (R19), in the second run of the command that section 9 names. Places: 3, 6, 7, 9, 10.

## 1. What and why

A hand-over to the judge that is called whole and is not costs a pass. Four times the judge found the hole, not the operator (F10): 8 answers of 18 in a README, one self-closed stop named of two, a story with 0 questions in the judge's folder, an empty folder. One command, run by hand before the hand-over, compares what the factory recorded as asked (`stages.jsonl`) with what the operator wrote (`questions.md`, the replies, `README.md`) and with what the judge will see.

- Invariant: a zero, an unread file or an unmatched stop is never green.
- Error direction: a false red costs the operator a look; a false green costs a pass. In doubt: red.
- Owner served by every check here: data (code). Classes: presence (a file, a row, a folder), xref (numbers against numbers), shape (the form of `questions.md`). Whether an answer is right is judgment and stays with a person.
- variety: none -- a hand-run tool of the measuring bench; it adds nothing to the product's frame.

## 2. Owns of the builder

| path | change |
|---|---|
| `measure/tools/run_closing.py` | new, about 105 nonblank lines |
| `measure/tests/test_run_closing.py` | new, about 85 nonblank lines, never more than the branch's code lines |
| `measure/tools/arm.py` | the reading of one file moves out of `stage_logs` into `log_rows` (3 lines more, no change of behaviour) |
| `measure/mybooks/seeded/stage_cost.py` | `request_rows` ends with `return [r or {} for r in arm.log_rows(files[0])]`: it holds the same line today |
| `forge/project/mechanisms.json` | one row, section 8 |
| `measure/mybooks/seeded/runbook.md` | one new line, one longer sentence and three words, section 9 |

Estimate, not verified: 122 code lines with `arm.py`. Untouched: `thin_outcomes3.py`, the three `judge_questions.py`, every file of a past run.

### `arm.py`

`stage_logs(work)` finds the files only inside a work folder, and the live check keeps its `stages.jsonl` in the results folder. So the reading of one file gets a name and both callers use it:

```python
def log_rows(path):
    """The rows of one stages.jsonl; an unreadable line reads as None."""
    # errors="replace": a file cut inside a character is a torn line, not a traceback
    return [doc_of(line) for line in path.read_text(encoding="utf-8", errors="replace").split("\n") if line.strip()]
```

`stage_logs` becomes `logs = [log_rows(f) for f in Path(work, PKG, "free").glob("*/stages.jsonl")]`, then its two last lines as they are. Its return value does not change.

## 3. The command

```
python -B measure/tools/run_closing.py <results folder> --judge <judge's folder>|none --run <letter>=<run>=<path> [--run ...] [--free <letter> ...]
```

- Run from the repository root. First line of the file: `# card: L-698CWD`; then a docstring with the usage, the exits and the form of section 4.
- `<results folder>` holds `questions.md` and `README.md`.
- `--judge` is required. `none` is for a check with no outcome folders (the live check): the judge's part is skipped and the last line says so.
- `--run` is required, one for each factory run. It is split at the first two `=`. `<letter>` is the outcome letter, `<run>` the name in the first column of `questions.md`, `<path>` a `stages.jsonl` or the run's work folder (the `$w` of the runbook). A letter, a run or a path given twice, or fewer than three parts: argparse error, exit 2.
- `--free <letter>`, repeatable: an outcome that has no log (the free arm). A letter given to `--run` too: argparse error.
- `--judged`: the judge has handed back; R19 is made. Without it, and when R19 would have a line to seek, one note: `note: K25 is asked for after the judge, by --judged`.
- `questions.md` is read as `utf-8-sig`: PowerShell 5 writes a byte order mark.
- Reading `<path>`: a file -> `[arm.log_rows(path)]`, each `None` turned into `{}`; a folder -> `arm.stage_logs(path)[0]`. Not exactly one log -> exit 2, `cannot read: <path>: <n> requests, name one stages.jsonl`.
- The tool writes nothing.

Exits: 0 every check green; 1 at least one `red:` line; 2 `cannot read: <path>: <why>` on stderr and no verdict. Exit 2 covers: the results folder, `questions.md`, `README.md`, `<path>` or a judge's folder other than `none` that does not exist; text that is not UTF-8 (`stages.jsonl` aside, where such a line is a broken line); a folder under the results or the judge's folder that may not be read (`os.walk` with an `onerror` that raises). One `except (OSError, UnicodeDecodeError)` around the reading is enough. A missing `questions-answers.md` or reply file is no exit 2 but a red (R7, R11).

Print order: the count line of each run in the order of `--run`; all `note:` lines; all `red:` lines, by run in the order of `--run`, then by id, the lines of no run last; the last line: `green`, or `red: <n> line(s) above`; with `--judge none` it ends with `; the judge's folder was not checked`. Every red is collected and printed: the tool never stops at the first. Print through UTF-8 (`sys.stdout.reconfigure(encoding="utf-8")`): paths may hold Cyrillic.

## 4. The one form of `questions.md`

The table of the fifth and sixth pass, and the first table of the fourth. The reply writer keeps it (the fresh worker of the runbook, or the Lead when he sends a fixed file); section 9 tells him so where he reads.

`| run | stage | n | question, verbatim | how sorted | file sent | asked at | answered at |`

| what | rule |
|---|---|
| header | the first line that starts with a vertical bar is exactly this header; the next one is the separator; one table in the file |
| outside the table | blank lines and lines that start with `#` only |
| a row | 8 cells; no vertical bar inside a cell |
| `n`, numbers | `factory ` and the factory's own numbers, as they stand under `open` in `stages.jsonl`: `factory 1, 2, 3` or `factory 1 to 3`; after them any words with no digit: `factory 6 (five parts)` |
| `n`, a dead end | `dead_end`, then any words with no digit; the cell `stage` holds the stage of that row of `stages.jsonl` |
| `n`, nothing for the judge | the cell ends with `(nothing for the judge)` when the row's reply holds only a go on, a keep or a choice at a dead end, so that `judge_questions.py` makes no group of it |
| `file sent` | one path, with or without backticks, from the results folder or from the repository root |
| no reply | `file sent` is `none -- <why>`; a stop answered in part has two rows: the numbers with a reply, the numbers without |

Reading `n`: `re.fullmatch(r"(?:factory (\d+(?:, \d+| to \d+)*)|dead_end)\D*", cell)`. A tail with a digit (`factory 8 and 9`) does not match, so no number is lost in silence. A range `a to b` holds both ends; `b` below `a` or above 999 is not of the form.

A file of another form: one red with the form named (R4). When the header is wrong no row is read, R5 to R11 are not made, and the tool says so: `note: questions.md was not read, no question was compared`. No past file is changed to fit.

## 5. What is read out of `stages.jsonl`

Walk the rows in their order.

| kind | meaning |
|---|---|
| `waiting` | a stop; each number under `open` is a question, not answered yet |
| `dead_end` | a stop with one question, named `dead_end <stage>`; the second one at the same stage `dead_end <stage> (2)`; rows of `questions.md` get the same names in their order |
| `resumed` | after a `dead_end` its question is answered. After a `waiting`: choice `answered` answers its questions; `without` answers those that no `carried` row names, and only when a `gate` or `done` row stands after it; any other choice answers none (`handed`: the step is given back and the stop stays open). With no stop before it: nothing |
| `stopped` | ends the request; the stop before it stays without an answer |
| `carried` | its `n` is closed with no answer. If a `waiting` ever held `n`, the question counts as asked and without an answer; if none did, nobody was asked. Decided after the walk: such rows come before and after `resumed` (live check, 5 and 6) |
| `unattended` | a note |
| known, says nothing of a person | `start stage_start stage_session road gate gate_return check_return debt doubted ceiling knowledge_written knowledge_dropped knowledge_staled knowledge_not_written save_note saved done` |
| any other | a red with its name and count, R14 |

A number held by two `waiting` rows is one question; the later row decides. A broken line is one that `arm.doc_of` cannot read, a row with no `kind`, a `waiting` with no list of numbers under `open` or an empty one, or a `carried` with no whole `n`: R2.

The count line of a run (lists in rising order, dead ends last; `none` for an empty list):

`<run>: <s> stops, <q> questions, <a> answered; without an answer: <list>; carried, nobody asked: <list>`

Notes, one line each:

- `note: <run>: <n> carried at <stage>: <why>`, for every `carried` row: a stop that closed itself is named with the factory's own reason;
- `note: <run>: unattended at <stage>`;
- `note: outcome-<x>: free, its questions were not compared`, for each `--free`.

## 6. The checks

Each line is printed after `red: `. "Needed by" names the folder of the three, or the case of F10, that pays for it.

| id | red text | when | needed by |
|---|---|---|---|
| R1 | `<run>: stages.jsonl has no row` | an empty file; the run's other checks go on with nothing asked | the brief's edge |
| R2 | `<run>: stages.jsonl, broken line(s): <k>, ...` | section 5; `k` counts nonblank lines from 1 | the brief's edge |
| R3 | `<run>: no stop in stages.jsonl` | 0 stops, and not R1, for a story and a plain request alike: every request of the first, third, fifth and sixth pass had a stop | F10: a zero is red |
| R4 | `questions.md, line <k>: not of the form; it is: <the header of section 4>; n is "factory 1, 2" or "dead_end"; no other text outside the table` | a wrong header (once), a row that breaks section 4, a line outside the table | live check |
| R5 | `<run>: asked, with no row in questions.md: <list>` | in `stages.jsonl`, in no row | thin5-story-2, thin6-story-2, thin6-request-1 |
| R6 | `<run>: has a row in questions.md, never asked: <list>` | the other way round; a number only `carried` counts as never asked | thin5-request-1, thin6-story-2 |
| R7 | `<run>: questions.md, line <k>: no reply file, or an empty one: <cell>` | the cell is not `none -- <why>` and names no file with a character other than white space | thin6-story-1 |
| R8 | `<run>: closed without an answer, and its row names a reply: <list>` | the row has a file, `stages.jsonl` shows no answer | live check (5, 6), once its table has the form |
| R9 | `<run>: answered, and its row says none: <list>` | the other way round | the twin of R8, the same comparison |
| R10 | `<run>: has rows in questions.md and no --run names it` | once a run; its rows are not examined further | a forgotten story |
| R11 | `<run>: outcome-<x> holds <g> groups of questions, questions.md has <r> rows for the judge` | `g` differs from `r`, or `g` is 0 while the run has any row. A missing `questions-answers.md`: `no questions-answers.md` in place of `<g> groups of questions`, always red | thin5-story-1, thin5-story-2; third and fourth pass |
| R12 | `empty folder: <path>` | a folder with neither file nor folder, anywhere under the results or the judge's folder | F10, 26.12 |
| R13 | `README.md does not hold this line: <the count line>` | the count line of a run equals no line of `README.md` after blanks, backticks and a leading `- ` are stripped | F10, fourth pass |
| R14 | `<run>: <count> row(s) of a kind this tool does not know: <kind>` | section 5 | a new kind of row that asks a person |
| R15 | `<run>: questions.md, line <k>: names the reply file of another row: <cell>` | for files under the results folder only; the fixed files of `measure/mybooks/answers/` are shared lawfully | a lost reply |
| R16 | `<run>: has two rows in questions.md: <list>` | a number or a dead end in two rows of the run | a lost reply |
| R17 | `outcome-<x>: named by no --run and no --free`; or `outcome-<x>: named by --free, the judge's folder has none` | an `outcome-*` of the judge's folder; a letter of `--free` with no such folder; with `--judge none` never | a forgotten story |
| R18 | `README.md has no line "<K18: or K19:>"` | no line of `README.md` begins with it and says something after it, blanks, backticks and a leading `- ` stripped; once for each of the two, for every run of the command, a zero said in words is a line | K18, K19 of the calibration: the fourth pass |
| R19 | `<run>: README.md has no line "K25: <run>;"` | only with `--judged`, for each run whose `start` row holds `flow: story`, when the command also names a run whose `start` row holds none (a story with a request beside it); a line counts when it says something after the `;` | K25 of the calibration: the fourth pass |

`r` of R11: the run's rows less those marked `(nothing for the judge)` and those with `none -- <why>`. `g`: headings `## <k>. ` counted in sequence (`## 1. `, then `## 2. `, and so on); a heading counts when the next line starts with `who answered: ` and a nonblank line follows before the next such heading, so neither a heading inside a reply nor a group with no text counts. A row red by R4 is left out of `r` and of R5 to R9. R11 is judged only for a run with a `--run`; with `--judge none` never.

Adversarial inputs, each with its result:

- every row of a story marked `(nothing for the judge)`: `r` is 0 and `g` is 0 -> R11 all the same;
- `none` with no reason -> R7;
- two dead ends at one stage and one row -> R5 names `dead_end <stage> (2)`;
- the last stop never closed (a price stop) -> without an answer; its row says `none -- <why>`; with no row R5;
- a stop lifted by a standing word after it had waited is `carried`, so it reads as without an answer: a row that names a reply is R8. A false red, one look.

### The README: what the program checks, what stays the operator's

The program can check that the README holds the true counts: stops, questions, answered, and by number the ones that closed without an answer (R13). That catches "one self-closed stop of two".

It cannot check the list "The operator's answers, for the owner". One reply holds many points, numbered in no fixed way, and which of them are the operator's own is judgment. "8 of 18" was such a list. **So the operator himself counts that list against the replies**; the runbook line says it plainly.

## 7. Tried by hand on the three folders

By reading, with sections 4 to 6 as the rule. Not a run: the tool does not exist. The builder runs the three commands after his last edit and puts the output in his hand-back; a difference from this section is a finding, not a reason to change the tool in silence. `<runs>` is `C:/QAFactory/mybooks-runs`, `<w>` is `free+factory/test-automation-framework`.

R12 on all three: estimate, not verified (no tool of this role shows an empty folder). For the Lead, on each folder: `Get-ChildItem <folder> -Recurse -Directory | Where-Object { -not (Get-ChildItem $_.FullName -Force) }`.

### Fifth pass: exit 1, 7 reds

`python -B measure/tools/run_closing.py measure/runs/20261228-story-thin-5 --judge C:/QAFactory/mybooks-judge-thin-5 --run b=thin5-request-1=<runs>/thin5-request-1/<w> --run c=thin5-story-1=<runs>/thin5-story-1/<w> --run d=thin5-story-2=<runs>/thin5-story-2/<w>`

```
thin5-request-1: 1 stops, 1 questions, 1 answered; without an answer: none; carried, nobody asked: none
thin5-story-1: 8 stops, 12 questions, 12 answered; without an answer: none; carried, nobody asked: none
thin5-story-2: 7 stops, 12 questions, 11 answered; without an answer: 12; carried, nobody asked: none
```

| run | reds |
|---|---|
| thin5-request-1 | R6: 2 to 11 (the row says `factory 1 to 11`; the factory asked one question, a list of eleven points); R13 |
| thin5-story-1 | R11: 6 groups, 8 rows (rows 4 and 8 are stops alone, and the marker did not exist: a false red, a look); R13 |
| thin5-story-2 | R5: 12 (true: the price stop left it unanswered and `questions.md` has no row of it); R11: 4 groups, 6 rows (rows 5 and 8, as above); R13 |

Note: outcome-a (the command gains `--free a`, in the sixth pass too).

### Sixth pass: exit 1, 7 reds

`... measure/runs/20261229-story-thin-6 --judge C:/QAFactory/mybooks-judge-thin-6 --run b=thin6-request-1=... --run c=thin6-story-1=... --run d=thin6-story-2=...`, the paths built as above.

```
thin6-request-1: 1 stops, 2 questions, 2 answered; without an answer: none; carried, nobody asked: none
thin6-story-1: 4 stops, 7 questions, 7 answered; without an answer: none; carried, nobody asked: 3, 6
thin6-story-2: 4 stops, 6 questions, 6 answered; without an answer: none; carried, nobody asked: 2, 5
```

| run | reds |
|---|---|
| thin6-request-1 | R5: 1 (the row says `factory 2 and ten questions on the product`; question 1 was that list); R13 |
| thin6-story-1 | R7: `thin6-story-1-4.md` (the cell lacks `answers/`); R13 |
| thin6-story-2 | R5: 7; R6: 9 (true: the factory asked 7 and 8, the row says 8 and 9); R13 |

R11 is green for all three: 1 and 1, 4 and 4, 4 and 4. Notes: four carried rows, outcome-a (with `--free a`).

### Live check: exit 1, 2 reds

`python -B measure/tools/run_closing.py measure/runs/20261229-live-check --judge none --run a=live-story-1=measure/runs/20261229-live-check/stages.jsonl`

```
live-story-1: 4 stops, 6 questions, 4 answered; without an answer: 5, 6; carried, nobody asked: 4, 7
```

R4 at line 3 (another header) and R13. Notes: 4, 5, 6 and 7 carried, each with its reason; unattended at story_report; `questions.md was not read`. The questions are 1, 2, 3, 5, 6 and the dead end at story_check, which has no line in that `questions.md` at all.

R18 and R19 (r2) add no red to the three: the fifth and the sixth pass hold all their lines, the live check holds K18 and K19 and has no request beside its story, so `--judged` asks nothing of it. The two passes get the note of `--judged` when it is not given.

## 8. Row of `forge/project/mechanisms.json`

After the row `measure/tools/collect_rank.py`; `<n>` is the count of nonblank lines at the last edit.

```json
{"id": "measure/tools/run_closing.py", "protects": "a measuring run is handed to the judge whole: every question the factory asked has its row and its reply, the judge's folder holds as many groups of questions as questions.md has rows for it, the README holds the true counts, no folder is empty; a zero or an unread file is never green.", "origin": "row F10 of forge/specs/20261230-retro-sweep-decisions.md: four holes of the passes of 26.12 to 28.12.2026 were found by the judge, not by the operator.", "cost": "<n> nonblank lines; one run by hand for each pass, no model; the reply writer keeps one form of questions.md.", "pays": "the operator of a measuring run, who mends each red or writes why it stands.", "detector": "measure/tests/test_run_closing.py in the CI tests job; none for a new kind of row in stages.jsonl that asks a person something: it is red until the tool knows it.", "skip": "run by hand by the line of measure/mybooks/seeded/runbook.md, on discipline alone; a skipped run shows as a checks.txt with no count line. The README's list of the operator's answers is outside it: the operator counts it."},
```

## 9. `measure/mybooks/seeded/runbook.md`

ASCII only. One new line in "After the fourth run, results in ...", directly after the line that begins `  A story's product questions stand beside a stop of the tool`:

```
  Last, after every remaking of the judge's folder and before the hand-over: `python -B measure/tools/run_closing.py $res --judge <judge's folder> --run <letter>=<run>=<its $w> ... [--free <letter>]`, one `--run` for each factory run, `--free` for the free arm. Its count lines go word for word into `README.md`; then run it again, that output into `$res/checks.txt`. Each `red:` is mended, or its reason is written under it there. It cannot see whether the README's list of the operator's answers is whole: count that list against the replies yourself. After the judge, with the `K25:` lines written, run it once more with `--judged`.
```

In "Questions: each sorted once ...", the line that begins `Each question is a line of` gets these sentences at its end. The reply writer is given this section and not the other, so the form must stand here:

```
 Under `n` stand the factory's own numbers, those under `open` in `stages.jsonl` (the Lead names them to the reply writer, and the stage of a dead end): `factory 1, 2` or `factory 1 to 3`, then, if needed, words with no digit; a stop with no number is `dead_end`. A row whose reply is only a go on, a keep or a choice at a dead end ends its `n` with `(nothing for the judge)`. The file sent is one path from `$res` or from the repository root; with no reply it is `none -- <why>`, in a row of its own. No vertical bar inside a cell, no text outside the table.
```

In the fourth pass's section, the line "Each stop is a line of `questions.md` in its eight columns": after "`factory <n>` under `n`" stands " (a dead end: `dead_end`)".

## 10. Tests: `measure/tests/test_run_closing.py`

First line `# card: L-698CWD`; a docstring; `sys.path` as in `test_collect_rank.py`. `expected from:` is this draft's section or the measured fact named in the row. The tests call `main(argv)` and read the output by `capsys`. No parameterised table: TESTING.md rule 2 refuses one for a function that reads files.

One helper builds a whole hand-over in `tmp_path`: a work folder with one request (`start` with `flow: story`; `waiting [1, 2]`, `resumed answered`; `carried 3`; `dead_end` at story_check, `resumed go_on`; `waiting [4, 5]`, `carried 5`, `resumed without`; `done`), `questions.md` with four rows (`factory 1, 2`; `dead_end (nothing for the judge)`; `factory 4`; `factory 5` with `none -- closed by the person`), three reply files, `README.md` with the count line and the lines `K18: 0 plans read` and `K19: 0 records read`, a judge's folder with `outcome-c/questions-answers.md` of two groups.

Strongest first; write top-down until the test lines reach the code lines:

| # | test | what it holds |
|---|---|---|
| 1 | `test_every_loss_is_named` | Two copies of the whole hand-over, each spoiled in several places, run once each; the list of `red:` lines equals the expected list exactly, exit 1. First copy: `waiting [6]` added at the end and no row, the row `factory 4` turned to `factory 9`, the row of 5 names a reply file of its own, a judge's file with no group, an empty folder deep in the judge's folder: R5 `4, 6`; R6 `9`; R8 `5`; R11 (0 groups, 3 rows); R12; R13. Second copy: a torn line (R2), a row of an unknown kind (R14), `waiting [7]` and `resumed handed` with the row `factory 7 (nothing for the judge)` and its own reply file (R8 `7`), a missing reply file (R7), a row `factory 1 and 2` added (R4), a row of a run no `--run` names (R10), an empty README (R13, R18 twice); this copy is run with `--judged` and one more `--run`, a plain request with one stop answered, so R19 names the story, and the request's own reds stand in the expected list |
| 2 | `test_a_whole_hand_over_is_green` | exit 0, the last line `green`, the first line exactly `<run>: 3 stops, 5 questions, 4 answered; without an answer: 5; carried, nobody asked: 3`; the control that the reds of row 1 come from the spoiling |
| 3 | `test_the_live_check` | the real `measure/runs/20261229-live-check` with `--judge none`: the count line of section 7, exactly two reds (R4, R13), exit 1. Expected from: section 7 |
| 4 | `test_a_zero_is_red` | a story with no stop: R3; an empty `stages.jsonl`: R1; the same with a `start` row without `flow`: R3 too, exit 1 |
| 5 | `test_what_cannot_be_read_is_2` | no judge's folder; no `questions.md`; a work folder with two requests: exit 2 each, the path on stderr |

Not written as rows, held by the code alone: the note of `--judged`, two dead ends at one stage (R9, R15 to R17 got a row after the code review, `test_a_lost_reply_or_outcome_is_named`). If the volume does not fit, the third case of test 5 goes first.

`arm.py`: its present tests of `recount` and `stage_logs` stay as they are and must pass; no new row.

Definition of done for the builder: the new test file and `measure/tests/test_arm_prepare.py` green in one run after the last edit; the three commands of section 7 run, their output in the hand-back.

## 11. Readers

| file | who else reads it | answer |
|---|---|---|
| `arm.py::stage_logs` | `arm.py::session_money` alone (Grep `stage_logs` over `measure/tools`, `measure/tests` and `measure/mybooks`: 2 lines, both in `arm.py`) | unchanged: the same return value |
| `stages.jsonl` | `measure/mybooks/seeded/stage_cost.py::request_rows`, the same line and the same rule "exactly one log" | changes here: it calls `arm.log_rows` |
| `questions.md` of a pass | `thin_outcomes3.py`: takes rows of runs named `thin<n>-`, leaves out those with `factory` under `n` or in the file's name, or `keep` in the file's name | a `dead_end` row has no `factory` under `n`, so for one moment it would make a group; `judge_questions.py` then writes the story's file anew. Unchanged |
| the same | `judge_questions.py`: the file cell up to the first space; skips `none` and the `factory-*` files; writes no group when the body is empty | unchanged; `none -- <why>` is skipped. A `dead_end` reply in the operator's own words may leave a body and so a group: then R11 is red, and the operator takes the marker off or mends the copy |
| the same | the judge, the reply writer | the writer: section 9; the judge is not given the file until rows 1 to 7 and 11 are written |
| `runbook.md` of `seeded` | the operator and the reply writer; `test_trap_scan.py::test_runbook_keeps_output_in_results` reads the runbook of `traps`, another file | changes here |
| `mechanisms.json` | `size_ratchet.py`, `project.py`, `test_home.py`, `test_project.py`, `test_budgets.py`, `test_code_key.py`, `.claude/agents/builder.md` | unchanged: one more row of the same six answers |

The readers list of the Lead was not in the dispatch. Search of this draft: Grep, case ignored, `stage_logs|questions\.md|stages\.jsonl` over `forge/{tools,hooks,tests,project,board,mods}`: 2 hits, both `questions.md` in `carry.py` and `test_carry.py`, a file name of the carry ledger; the hits are the positive control.

Blind spots. Transitive: `session_money` feeds `recount` and the run row, value unchanged. Built path: `<judge>/outcome-<letter>` as `thin_outcomes3.py` builds it. Pinned value: none. Short stem: `arm` is imported by name, nothing is renamed. Prose: the older sections of the runbook call each stop "a line in its eight columns", true but for a dead end, mended in section 9. Base: the branch is cut from origin/main.

## 12. Forks

Ruled by the Lead, 30.12.2026: (a) in each of the five; technical and reversible, so none waits for the Architect or the owner.

| id | question | options | recommended |
|---|---|---|---|
| K1 | What ties the README to the counts | (a) it must hold the tool's count line word for word (R13); (b) the tool only prints, the README is the operator's alone | (a): 3 lines of code; without it nothing in the README is checked and the case of the self-closed stop stays open |
| K2 | How the tool knows that a row gives the judge nothing | (a) the writer's marker `(nothing for the judge)`; (b) the tool copies the cut list of `judge_questions.py`; (c) only a zero is red | (a). (b) is a fourth copy of a list that changes with each pass; (c) lets a story lose five groups of six |
| K3 | A run with no judge's folder | (a) `--judge none`, said aloud in the last line; (b) always exit 2, so the next live check cannot be green | (a) |
| K4 | Two places in the runbook, where the brief asks for one line | (a) the line for the operator, and the form at the line on `questions.md` in "Questions"; (b) one line only | (a): the reply writer is given "Questions" and not the results section; with (b) nobody tells the producer of the file its form |
| K5 | A new free arm in a later pass: it has no `stages.jsonl`, but its rows stand in `questions.md` | (a) one red a run (R10), the reason written into `checks.txt`; (b) `--run <letter>=<run>=none` checks its files and its groups alone | (a) now: the fourth to the sixth pass had no such run; (b) when one is ordered |

## 13. Small choices closed

- The name: `run_closing.py`.
- `log_rows` in `arm.py`, not a second reader in the tool: the owns widen by one file.
- `none -- <why>` is no red: the price stop is a lawful end, and the count line names the number all the same.
- A plain request is not told apart: 0 stops is red for every run (r1, finding 3).
- R11 compares numbers, not texts: the judge's copy has words cut on purpose.
- The count line says `1 stops`: one form, so that a text search finds it.

## 14. Left out, by name

No folder of the three needed these:

- the `compare` outputs in `checks.txt` and the set of files of each outcome folder (F10's "missing outputs" of 26.12): the fifth and the sixth pass had them, the live check has no outcome folders;
- a match of each group's text with its question;
- the times. Seen on the way: thin6-story-1's last row is answered at 17:14:00Z, while `stages.jsonl` was resumed at 17:12:37Z; one `asked at` of thin6-story-2 has no date;
- a row of `stages.jsonl` with no `at` (live check, the operator's own gate row; its `checks.txt` names it);
- the number of points inside a reply against the README's list: the operator's duty, section 6.

## 15. Trail

Read whole: the three `questions.md` and `README.md`; `judge_questions.py` and `plain_questions.py` of the sixth pass; `outcome-c/questions-answers.md` of the sixth pass; `TESTING.md`; both `arms.txt`; `test_talk.py`. In part: `stages.jsonl` of the live check and of the six factory runs (by Grep on the kinds; those of thin6-request-1 and the live check line by line), `arm.py` (`doc_of`, `stage_logs`, `session_money`, the head), `thin_outcomes3.py` (the questions part), `runbook.md`, `ask.go` and `stop.go` (who writes `waiting`, `carried`, `resumed`), `mechanisms.json`, `project.json`.

Measured by this draft, beyond the facts of the brief:

| fact | how |
|---|---|
| thin5-story-2: `[1,2,3,4] [5] [6,7] [8] [9] [10,11] [12]`, the last with no `resumed` | Grep on the kinds in its `stages.jsonl` |
| thin5-request-1: `[1]`; thin6-request-1: `[1,2]`; both answered, neither `start` row holds `flow`; the four stories' rows hold `flow: story` | the same |
| thin6-story-2: question 7 is the open list, question 8 is keep or undo, no question 9 exists | its folder `questions/` |
| every table line has 8 cells: 17 of 17 lines and 11 of 11 | Grep count of `^\|([^|]*\|){8}$` |
| groups in the judge's folders: fifth pass a 1, b 1, c 6, d 4; sixth a 1, b 1, c 4, d 4 | Grep `^## ` over `outcome-*/questions-answers.md` |
| "8 of 18" and "one self-closed stop of two" are of the fourth pass | the retro entry de7766db; the README of the fourth pass now lists the rest |
| the kinds a factory writes | Grep `"kind":` over `factory/tools/free/*.go`; `resumed`, `road` and `stage_session` from the logs and `arm.py` |
