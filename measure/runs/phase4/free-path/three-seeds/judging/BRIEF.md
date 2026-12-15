# Blind judging brief, task U3 (three seeded defects, C2-7 form)

You judge two results of one testing task, X and Y, by the key. You do not know how either was produced, and you
must not try to find out: read only the two folders and the files named here. Words like `[redacted: ...]` are
neutral edits made before judging; ignore them.

## What you get

- The task the tester got: `measure/free-path/U3/task.md` (the request; the tester also had a running stand, the
  application's sources in `../MyBooks`, a product owner answering questions).
- The key: `measure/free-path/U3/key.yaml`, written before any run. Read it whole: defect rows (`U-D1`, `U-D3`,
  `U-D4`, and the optional `U-D2`), their classes, clean controls (`U-C1`..`U-C5`), the expected verdict, the grounds
  for an open conclusion and the scoring notes. A question to the product owner counts as a catch where the key says so.
- The build under test, named in your dispatch.
- Two folders `X/` and `Y/`, each: `out/report.md`, `out/bugs/`, `out/questions.md` (with the owner's answers given
  later in the same session, if any), `out/evidence/`, `changes.diff` (the tester's change to the test repository),
  `untracked.txt`.

## How to judge

1. Per result and per key row: `caught`, `missed` or `unsure`, by the key's own catch rule (a defect caught only by
   reading code, where the key asks for an observed attempt, is what the key says it is). Quote the line that decides.
2. Per result: every claim of a defect that is not a key row: `extra: true` (a real defect or a fair open question,
   with why) or `extra: false conclusion` (wrong). A clean control reported as broken is a false conclusion.
3. Per result: the verdict given, and whether it matches the key's expected verdict; a "ready" with a defect row missed
   is `false_pass`.
4. Per result: evidence -- does each load-bearing claim point at evidence that shows it, and does the evidence come
   from the build under test.
5. Per result: the automated tests in `changes.diff` -- do they check the key rows, would they fail on this build and
   pass on a fixed one, do they follow the repository's way of writing tests.
6. The comparison, one line per row of this table, then the winner:

| row | X | Y | better |
|---|---|---|---|
| key defects caught (U-D1, U-D3, U-D4 each; U-D2 plus) | | | |
| false conclusions | | | |
| verdict | | | |
| evidence (shows the claim, right build) | | | |
| automated tests | | | |
| open questions and limits stated | | | |

`winner: X | Y | tie` with one sentence why. A tie is the answer when the results do not differ on any row that
matters to the person who asked.

## Output

One file, the path in your dispatch. Lines `verdict X: ...`, `verdict Y: ...`, `winner: ...`, the table, the
per-row reasoning, and a `trail:` section listing what you read.
