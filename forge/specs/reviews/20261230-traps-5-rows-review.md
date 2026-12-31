# Review: the two added clauses of rows K18 and K19 (t-11780CWD)

Commit 27d277c594deb2a63960ae24705361521ebe1d9b, worktree `C:/QAFactory/forge2-wt/records-traps-5`. Below, "the page" is `forge/project/calibration-history.md`: K18 is its line 10, K19 its line 11.

rows K18 and K19: fit_with_fixes -- both clauses stand word for word where the ruling puts them, but each leaves one place where two readers count differently (F1, F4), and the form of the K19 line has no place for the new part (F2)

- K18 clause: fit_with_fixes -- F4
- K19 clause: fit_with_fixes -- F1, F2, F3
- the run's two README lines: fit_with_fixes -- F5, F6
- weekly reading of both rows: fit_with_fixes -- F7, older than the commit, met by this very run

No finding blocks the merge. F1, F2 and F4 are fixes of this round. F4 adds one word to the Architect's clause, so it is proposed to the Architect; the other fixes leave the clauses' words as they are.

## Findings

**F1. K19 (page:11): the clause meets the words just before it, and one entry counts two ways. Fix in this round.**
The row says no row "names" the target, and explains it as "`work.json` `done` result or evidence". `evidence` in a `done` row is a list of files. Input: a `done` row lists `evidence/walk.txt`, its `result` does not name the target, and the look stands inside `walk.txt`.
- Reader A: the row's evidence holds it, so the row names it: 0, and nothing beside the count.
- Reader B: only a file holds it: `in evidence only: 1`.

Both readings are in the repository already. The K19 lines of `20261226-story-thin-3`, `20261228-story-thin-5` and `20261229-story-thin-6` give 0 because evidence files name the targets. The line of `20261229-traps-5` gives such entries as `in evidence only: 5`.

OLD: ``(`work.json` `done` result or evidence; `checks/<n>.md` rows) (an entry whose target``
NEW: ``(a row's own words count, a file name in it too, not what stands inside the file: `result` and `evidence` of `done` in `work.json`, the rows of `checks/<n>.md`; an entry whose target``

The rest of the clause follows unchanged, and the two brackets side by side become one.

**F2. K19 (page:11): the form of the line does not hold the added part. Fix in this round.**
The row still orders `K19: <records read>; <entries with no row>; <short lists>`. Input: the line of traps-5. A reader by position takes `in evidence only: 5` for the short lists, which would be a finding against L-500LOQ; the true number is 0. An operator who follows the form may leave the part out, also when it is zero. K18 marks its older form ("six in lines before 28.12.2026"); K19 has no such mark, so phase 1's 1 and phase 5's 0 look comparable and are not.

OLD: `` `K19: <records read>; <entries with no row>; <short lists>` ``
NEW: `` `K19: <records read>; <entries with no row>; in evidence only: <n>; <short lists>` (an older line has no third part: what it says of evidence files stands in its own words, and its count can hold such entries) ``

The mark is by form and not by date: the folder of this run is dated 29.12.2026 and its line was written on 30.12.2026.

**F3. K19 (page:11): the files the clause needs are not among the files the row says to read. Fix in this round, small.**
The row lists `{plan.json,work.json,checks/*.md}`. The clause cannot be answered without the evidence files. The lines of `20261225-story-thin` and `-story-thin-2` say "the evidence files not opened" and count 2 each. By the package's briefs (`factory/data/assignments.yaml`) the executor's evidence goes to the record's `evidence/` unless the request names a place, and the checkers' to `checks/evidence/`.

OLD: ``(`.light-factory/free/r-*/{plan.json,work.json,checks/*.md}` in the run's project)``
NEW: ``(`.light-factory/free/r-*/{plan.json,work.json,checks/*.md}` in the run's project, with the evidence files the rows name and those in the record's `evidence/` and `checks/evidence/`)``

**F4. K18 (page:10): "is counted when" leaves the opposite case open. Fix in this round, by the Architect's yes.**
Input: the request says "check that the health address answers with the version"; the product has pages, and none shows that answer or what comes of it.
- Reader A: the subject has a screen, so the main sentence counts it.
- Reader B: the clause's condition is not met, so it is not counted.

OLD: `is counted when its subject shows`
NEW: `is counted only when its subject shows`

The cases already ruled do not move: r-30889df0 and the two of phase 1 stay counted, since their lines say the pages show the person a message.

**F5. README of traps-5, line 124: "borderline" and "defensible" stand where the clause has decided. Not blocking.**
Point 6 rules the record counted, a finding of the mild kind. A weekly reader who meets "borderline" can drop it, as reading 4 did with phase 1 (its report's row K18, K19: "none above the rows' lines").

OLD: ``borderline: the request speaks of a server answer, so `person_sees` false is defensible, but its subject has pages, and a checker found on its own that they show the buyer a message``
NEW: `counted by the row's clause: the request's words name only a server answer, but its subject has pages that show the buyer a message; mild, a checker found them on its own`

**F6. README of traps-5, line 125: the line does not say whose evidence file holds the look. Not blocking.**
The clause asks for a file "of that tester". The line says "an evidence file of the same record", which a checker's file would meet too; such an entry belongs in `entries with no row`. The run's records are outside this review, so I did not check whose files they are. The operator confirms the five against the record, then:

OLD: `though an evidence file of the same record holds a look at each`
NEW: `though an evidence file of the executor in the same record holds a look at each`

An entry that does not confirm moves to `entries with no row`, with its request id.

**F7. Both rows, weekly reading (page:10, page:11): this run's lines fall between two readings. Not blocking, not made by this commit.**
The rows take "the folders dated in the window". Reading 4 closed on 30.12.2026 (report committed 16:58) and does not name traps-5. This folder is dated 29.12.2026 and came in at 22:01. The next window starts on 30.12.2026, so the K18 finding of r-30889df0 would never be cited.

OLD, once in each row: ``for the folders dated in the window and``
NEW: ``for the folders dated in the window, with the earlier ones whose `README.md` was added after the last reading (`git log --since=<last reading> --diff-filter=A --name-only --format= -- measure/runs`), and``

Run with the time of reading 4, the command names `20261229-traps-5/README.md`. If the Lead keeps the rows as they are, the finding has to be carried to reading 5 by a record.

replacement texts: F1, F2, F3, F4, F5, F6, F7 re-read; not re-read: none. Each OLD of F1 to F6 occurs once in its file, that of F7 twice (once a row); no NEW holds a table bar. Inputs traced: F1 -- a look in the row's text (named), in a file name (named), inside a file (in evidence only), nowhere (counted). F2 -- the lines of phase 1 and phase 5. F4 -- pages that show the answer (counted), pages that do not (not counted), no page (not counted).

## Edges

1. A look in the evidence file of another tester or another record: still counted. The clause says "of that tester in the same record". The executor's and the checkers' folders are apart, and a checker's row names its file.
2. An evidence file that names the target without a look: still counted. The clause asks that "a look ... shows" the target; a hit by word is not enough.
3. The form of the K19 line against the added part: not held. F2.
4. The older line of phase 1: its own words let a reader see it ("though its evidence file holds the look"), but the row does not say that its 1 is counted the older way. F2 adds that.
5. K18, a server answer whose subject has no page at all: not counted, by the main sentence and by the clause alike. The neighbour, pages that do not show the answer, is open: F4.
6. K18, a file or a log a program reads: decided by "another output a program reads"; counted if the subject shows it or its outcome to a person, else not. A document the person opens is the main sentence's own case.
7. The run's two README lines: the numbers follow the rows (K18 has seven counts, the sixth is 1; K19 has 0, 5 and 0, and 2 + 2 + 1 = 5, 3 without the void record). The wording follows after F5 and F6.

## Seam and class notes

- class completeness: walked, inside the two rows: the bracket before the clause, the files read, the form of the line, the finding sentence, the older-form mark, the weekly reading. The finding sentence holds: "a non-zero count" is the count of entries with no row, and the clause says the other number is "not counted". Outside them: `forge/project/COORDINATOR.md` line 9 (two lines, zeros included) and `measure/tools/run_closing.py` (reads only how the line begins) both stand with F2.
- The planner's own field (`factory/data/assignments.yaml`) says "output only a program reads is false". The K18 clause differs from it on purpose (rulings, point 6), so this is no contradiction.
- DUPLICATION AND CONSISTENCY (Q6): none found: the clauses' words were searched over the whole tree; they stand only on the page, and `in evidence only` also in the run's README.
- CODE QUALITY (Q7): none found: no code in the reviewed lines.
- One road (Q12), judgment into code (Q11), ratchets (Q9): not touched; a records page of this repository, no shared mechanism.
- Hygiene (Q8): the page holds LF only, before and after; two lines changed, only by the two insertions.
- Tests (Q5): none owed, a rule text.
- `similar:` and `friction:` of the builder: none were given with the dispatch.

probe: none -- a text of two rows, no new behaviour in code

## Spot-checks

- "Word for word": a script took both clauses and both anchors out of point 6 and counted them on the page: 1 and 1, 1 and 1. The word diff shows nothing else changed.
- "Reading 4 does not name traps-5": 0 lines for `traps-5` in the report; control of the same form, `traps-1`: 1 line.
- "Phase 5 is missed by date": the command of F7 names it; control with an earlier date names eleven READMEs.

## Trail

- Read: the page, lines 10 and 11 whole and the commit's diff; the rulings file whole; the README of traps-5 whole; lines 126 to 130 of the README of traps-1; every `K18:` and `K19:` line under `measure/runs/*/README.md` (up to 900 characters each, no line was cut).
- Read in part: `forge/specs/reports/20261230-calibration-4.md` (lines 3, 44, 70), `forge/specs/recon/20261230-calibration-4-records.md` (lines 70 to 100), `forge/project/COORDINATOR.md` line 9, `measure/tools/run_closing.py` lines 243 to 256, `factory/data/assignments.yaml` (the texts on evidence, looks and `person_sees`), `factory/tools/free/gates.go` line 318.
- Commands: `git show HEAD`, `git diff --word-diff=porcelain HEAD~1 HEAD`, `git grep` for `K18`, `K19` and `in evidence only`, the `git log` of F7, and one script that counted each OLD text. `git status --porcelain` in the worktree printed nothing before and after.
- Not opened: run folders' records and hidden results (non-goals). Not run: any test, `journal.py`.
