# Code re-review: N2 of the exam-prices spec, fix commit 47ec00903 (t-11766QAK, critic)

Asked only: does each fix close its finding, and does it open anything new. All sums are made up.

## Verdict lines

- 47ec00903: fit_with_fixes -- the blocker F1 is closed; three clauses of EXAMS.md give a command that fails when copied as it stands (R1 to R3, all loud, none blocks)
- F1: fit -- the cap counts this exam's runs alone, and no figure never passes
- F2, F3, F5, F7, F8, F9: fit -- the texts answer them; F5 and F7 with R1
- F4: fit -- the printed command ran in bash and in PowerShell with a space in the path; the false retry promise is gone
- F6: fit_with_fixes -- R3
- Q5 tests: fit -- the new row is green, and red with the cap's scope removed
- class completeness: walked every place that prints or quotes a `send` or `strip` command (seeded.py, EXAMS.md steps 10 to 12, section 6, 10.5), and every reader of the cap's output (EXAMS.md step 6 alone)
- replacement texts: R1, R2, R3 re-read; not re-read: none

## Findings (fix before merge; none blocks)

**R1. The printed command runs only from the root of the tree, and Part B says the opposite.** measure/seeded/EXAMS.md, Part B step 12. The line prints `python -B measure/tools/run_share.py ...`, a relative path; the head of Part B promises that every command "runs right from any shell location". From another folder: `can't open file`, exit 2, nothing sent. Only 10.5 names the root. Replace
> and run the command each line of the second kind prints;

with
> and run, from the root of `<task worktree>`, the command each line of the second kind prints (done at `sent: 1 file`);

**R2. Same command, section 6, Price fields.** On a cloud host the line goes on after the command; copied to its end it gives `unrecognized arguments: before this session ends, ...`. The spec fixes the line's form, so the text says it. Replace
> prints `prices not sent (<why>): ...` with the command to run;

with
> prints `prices not sent (<why>): ...` with the command to run from the root of the tree (on a cloud host the command ends before the words `before this session ends`);

**R3. The hand send after exit 1 of `strip` does not find the file.** Part B step 11. `strip` names a file by its path from the root; `send` opens it from the shell's folder. From another folder: `absent or empty`, exit 1. Replace
> send it whole (`python -B <task worktree>/measure/tools/run_share.py send <file> --as <its path from the root>`), take

with
> send it whole (`python -B <task worktree>/measure/tools/run_share.py send <task worktree>/<file> --as <file>`, `<file>` as the line names it, `measure/...`), take

Each old text stands exactly once in the file at 47ec00903. Applied in a scratch clone: `strip --dry` finds nothing to cut. R3's command, run from another folder in bash and PowerShell, got past reading the file and stopped at `no setting` (none was given).

## The cap, run on made-up exams (cap 9)

| Input | Result |
|---|---|
| no run yet; or only an earlier priced exam | `cap not judged`, exit 9 |
| first step at 23:59:59 UTC, the next after midnight, `SINCE` the first day | both counted |
| a run stamped 00:00:00 of `SINCE` | counted |
| an earlier exam's run reused | not counted |
| this exam's run reused in its second step | counted once |
| arm unpriced, judge priced | judge's price counted, 1 with no figure |
| sum equal to the cap | exit 9 |
| two exams on one UTC day, `SINCE` longer | the later one alone |

Limits of `SINCE`, no fix asked, since E1 states the form and the printed line shows the value: a local date one day ahead of UTC leaves out the first step; `2026-02-02` with dashes, or the old value left in the copy, lets earlier exams in. A set with no result folder at all ends in a traceback, exit 1, as before the fix. A resumed step takes the same path as a reused run; I did not run it apart.

## Trail

- Real rows: 11715 run rows under measure/runs/forge-roles/*/*/runs.jsonl, 3827 of them judge rows; every id begins with a full UTC stamp, none stands twice in one file.
- Control in a clean clone of 47ec00903: `pytest measure/tests/test_seeded.py -k "cap_judges or priced_step"`: 6 passed.
- Probe: `mutate_once.py` refuses a target under measure/runs (`outcome: invalid`). In a second scratch clone I committed a byte copy of status.py as measure/tools/cap_probe.py and pointed the test at it: control 3 passed; with the `>= SINCE` condition removed 3 failed, `outcome: killed`, status empty after.
- Read, not run: a successful send (`sent: 1 file`), `fetch`, the 20 minutes of F9, anything on a cloud host.
- Not known to me: whether the full EXAMS.md of 3a82c96bd was sent to the private repository. E3 is true only after that, so it comes before the merge (F8, landing order).
- Not attached: the CI run of the branch; attach it before the merge.
- No real remote, no `claude` launch, no setting file opened; HOME and USERPROFILE were an empty folder. Nothing was written in the reviewed worktree.
