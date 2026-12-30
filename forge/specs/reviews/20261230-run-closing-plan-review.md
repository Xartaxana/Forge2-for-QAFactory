# Plan review: the closing check of a measuring run (F10, N4), t-11710QAK

Reviewed: `forge/specs/20261230-run-closing-check-draft.md`. Tried with a throwaway reading of sections 4 to 6 in temp (`t-11710QAK-1/rc.py`), on the three folders and on 13 invented hand-overs.

`forge/specs/20261230-run-closing-check-draft.md: blocker -- seven kinds of input pass green and should not (1 to 7), and one test row expects a wrong list (8); each has a small fix, the design stands`
`failure_class: recon` (the kinds of rows were searched in the factory's code, the choices of `resumed` were not)

Forks K1 to K5: kept as ruled. Finding 4 is beside K5, not against it.

## Findings

Every fix is in the draft. "Green" = shown by the throwaway.

1. **Blocks. Section 5, `resumed`.** The rule lets every choice but `stop` answer the questions.
   - `factory/tools/free/next.go` writes `choice: handed` when a step is given back at an open stop: "the wait ends and the stop stays open". Input: `waiting [4,5]`, `carried 5`, `resumed handed`, nothing after -> 4 "answered", green. Not seen in the logs I read (0 of 57 `resumed`), but the present code writes it.
   - `without`, then the run is cut before its `carried` rows -> 4 and 5 "answered", "without an answer: none".
   - `resumed` with `stop` does not exist: a stop is a row `stopped` (`endRequest`).
   - Fix, the row's text: "`resumed`: after a `dead_end` its question is answered. After a `waiting`: choice `answered` answers its questions; `without` answers those that no `carried` row names, and only when a `gate` or `done` row stands after it; any other choice answers none. With no stop before it: nothing."
2. **Blocks. Section 5, "any other: a note".** A new kind of row that asks a person passes green (tried: `asked_aloud`). Fix: a red, R14 `<run>: <count> row(s) of a kind this tool does not know: <kind>`; add `stopped` to the known kinds with the words "ends the request; the stop before it stays without an answer". Drop the note and the words "it is printed as unknown, not counted" in section 8 (there: "it is red until the tool knows it").
3. **Blocks. R3 and test 4: a plain request with 0 stops is green.** F10 says "a zero is red", section 1 says "never green". The tool cannot see questions asked in the chat, outside the factory. The requests of the first, third, fifth and sixth pass each had a stop, so the red is rare. Fix: R3 is `<run>: no stop in stages.jsonl`, for every run with 0 stops and not R1; the note goes; test 4 expects red and exit 1 for both starts.
4. **Blocks. Section 5, last note: a forgotten story is green.** `outcome-d` in the judge's folder, no `--run`, no row in `questions.md` -> a note, `green`. R10 needs a row, so it does not catch it. Fix: option `--free <letter>`, repeatable, for an outcome with no log; an `outcome-*` named by neither is R17 `outcome-<x>: named by no --run and no --free`. The note stays for `--free`. A whole pass still reaches green.
5. **Blocks. One reply in two rows; one number in two rows.** Rows `factory 1, 2` and `factory 4` both naming `answers/1.md`: green, and the reply to 4 is lost. A number with two rows, one `none`, one a file: red or green by their order. Fix: R15 `<run>: questions.md, line <k>: names the reply file of another row: <cell>`, for files under the results folder only (the fixed files of `measure/mybooks/answers/` are shared lawfully); R16 `<run>: has two rows in questions.md: <list>`.
6. **Blocks. R13 does not say how the line is compared.** As a text search, `...nobody asked: 3` is found inside an old `...nobody asked: 3, 8`: green. Fix: "equals one line of `README.md` after blanks, backticks and a leading `- ` are stripped".
7. **Blocks. R11 counts headings, not answers.** A group with no text under it counts. `plain_questions.py` of the sixth pass cuts words after the groups are made, so it can leave one. None is empty today (22 of 22 groups of the two judge's folders hold text, the shortest 109 characters). Fix: "a heading counts when the next line starts with `who answered: ` and a nonblank line follows before the next such heading". All 22 have that line; it also makes the counting in sequence safe against headings in a reply.
8. **Blocks. Section 10, test 1, first copy: the expected list is incomplete.** `waiting [6]` changes the count line, so R13 is red too. Expected, with a reply file of its own for the row of 5: R5 `4, 6`; R6 `9`; R8 `5`; R11 (0 groups, 3 rows); R12; R13. Second copy: add a row of an unknown kind (R14), and `waiting [7]`, `resumed handed` with the row `factory 7 (nothing for the judge)` and its own reply file (R8 `7`): these guard findings 1 and 2.
9. **Blocks. Section 9: the reply writer cannot know the numbers.** He is not given `stages.jsonl` (runbook, "It is given"), and three of six factory runs have wrong numbers (that this is the reason: my reading, not measured). Fix: in the second text, after "those under `open` in `stages.jsonl`", add " (the Lead names them to the reply writer, and the stage of a dead end)".
10. **Before the build. An unreadable folder.** `os.walk` and `rglob` skip a folder they may not read: R12 green on something unread. Fix: section 3, exit 2 also covers it ("`os.walk` with an `onerror` that raises").
11. **Before the build. Left to guess:**
    - whether a row red by R4 counts in `r` and in R5 to R9: no, it is left out of all of them;
    - the order of the reds: by run in the order of `--run`, then by id; lines of no run last;
    - `open` as an empty list, or a `carried` with no whole `n`: a broken line, R2 (an empty `open` is green today);
    - the same `<path>` given to two runs: argparse error, as for a letter;
    - `questions.md` is read as `utf-8-sig`: PowerShell 5 writes a byte order mark, and the header would be red.
12. **Before the build. Runbook, fourth pass, "Each stop is a line of `questions.md`".** It says `factory <n>` for every stop; the writer reads it beside the new text, and a dead end is a stop. Section 11 says it "stays true": it does not. Fix: after "`factory <n>` under `n`" add " (a dead end: `dead_end`)".
13. **Small. Section 4, first line**: true of the first table of the fourth pass only (see Siblings). Say "of the fifth and sixth pass, and the first table of the fourth".
14. **Small. Section 10, test 3**, `expected from:` the Lead's reading: not one of the three sources of TESTING.md rule 4. Name section 7.
15. **Small. Section 9, first text**: `thin_outcomes3.py` deletes the judge's folder. Begin "Last, after every remaking of the judge's folder and before the hand-over:", and add `[--free <letter>]` to the command.
16. **Before the build. A reader of `stages.jsonl` the draft did not find.** `measure/mybooks/seeded/stage_cost.py::request_rows` holds the very line that moves into `log_rows`, and the same rule "exactly one log". Fix: owns gain that file, one line: `return [r or {} for r in arm.log_rows(files[0])]`; section 11 gains its row.

replacement texts: 1 to 9, 11, 12, 15, 16 re-read; not re-read: none. The rules of 1 to 6 and the empty `open` of 11 were run in the throwaway: the whole hand-over stays green, each bad input turns red, the three folders give the same counts and the same 7, 7 and 2 reds. 7, 10 and 16 were read, not run.

## The order of events, aloud

- **First** comes `start`, then `waiting`, then the replies, then `resumed answered`. The factory writes that row only when nothing is open (`endWaiting`), so it is a sound witness.
- **`carried` before `resumed`** (live check, 5) and **after** (6, 7): deciding after the walk is right, both ways give "5, 6".
- **Two waiting rows with one number:** the later decides. Never closed -> without an answer: red or named. Right.
- **A stop never closed** (thin5-story-2, 12): R5 with no row; with `none -- <why>` green, and the count line names it. Right.
- **One that never comes:** `carried` after `without`, or the second wait after `handed`: finding 1.
- **A dead end ended by `stopped`:** without an answer; a row naming a reply is R8, a false red, one look.

## The questions

- Q1 fit to the spec: blocker -- findings 1 to 7; every clause of F10 has a check but "missing outputs", left out by name in section 14, acceptable.
- Q2 silent points: blocker -- 2 and 4 chose a note where the invariant wants red; 11 lists the rest.
- Q3 seams: fit -- `arm.py` changes by one extracted function, same return value; `stage_logs` has one caller (searched: 2 lines).
- Q4 class: fit_with_fixes -- see class completeness.
- Q5 tests: blocker -- finding 8. Each of the five can fail. Not kept by a row: R9, R15 to R17; R9's twin R8 is.
- Q5 volume: fit -- code about 110 of the plan plus 12 for the fixes, tests about 85 plus 8 (estimates); the branch is not cut and adds none. If it does not fit, cut test 5's third case first.
- Q6 duplication: fit_with_fixes -- 16. Searched `stages.jsonl` over the Python files of `measure/tools`, `mybooks`, `tests`: `arm.py`, `stage_cost.py`, `trap_scan.py` (copies the file, does not read it) and four tests.
- Q7 quality: fit -- walk, table and checks apart; Q9 ratchets: none named.
- Q10 architecture and VARIETY: fit_with_fixes -- a hand tool of the bench, no stage is stopped; an unknown kind is finding 2.
- Q11 judgment in code: fit -- the README's list of answers stays with a person, and the runbook says so.
- Q12 one road: fit -- finding 3 removes the one split of story and request.
- Readers: fit_with_fixes -- 12 and 16. Base: `base 6053c0ff5 is origin/main: no`, it is `e465e9067`. The live check's files are there; `runbook.md` differs by one line. Cut the branch from origin/main.
- Whole and right reaches green: yes, by the rules and in the throwaway, before and after the fixes.

class completeness: surface = "a row or file the reader does not understand"; walked: empty, torn, unknown kind, unknown choice, doubled, missing pair, order, stale text, unreadable folder, encoding. Not caught and acceptable: two letters swapped between runs with equal group counts (sixth pass, c and d, 4 and 4); the operator reads `arms.txt`.

Siblings, the form of section 4: **third pass, no** (another header, plain numbers under `n`, text outside the table): R4 once. **Fourth, in part**: header right; its second table (lines 18 to 22) and `none: no person was asked` (lines 4 and 6) are not of the form. No past file needs a change.

## Spot-checks: section 7 on the three folders

Differences: none. Fifth pass 3 count lines, 7 reds, 1 note; sixth 3, 7, 5; live check 1 count line, 2 reds (R4 at line 3), its notes: each as the draft says, the numbers in the lists included. R12: none found, as the Lead measured.

## Repeat review

No full repeat. If the texts above are taken as they stand, the code gate is enough. If findings 1, 4 or 7 are solved another way, a short re-read of sections 5, 6 and 10 alone.

## Trail

probe: none -- a plan gate, no code yet.
Read: the files under given; `plain_questions.py`; the live check's `questions.md`, `README.md`; in part `thin_outcomes3.py`, `next.go`, `free.go`, `ask.go`, `stop.go`, `state.go`, `run.go`; commit 390b91ed1.
Run: a count of `"choice"` over the logs of thin*, story-* and live-story-1: 57 rows, `answered` 55, `go_on` 1, `without` 1. `rc.py` on the three folders; `adv.py`, 13 worlds:

before the fixes GREEN: 0 whole, 1 handed, 2 without and cut, 3 unknown kind, 4 one file in two rows, 5 forgotten story, 6 zero, 7 stale README, 10 number twice, 11 empty `open`; red: 8 dead end and `stopped` (R8), 9 number twice in the other order (R9), T1 (R5 R6 R8 R11 R13). After the fixes: 0 GREEN, all others red.
