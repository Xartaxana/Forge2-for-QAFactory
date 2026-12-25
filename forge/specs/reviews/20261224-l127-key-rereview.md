# t-10963JEE re-review: fixes R1 to R7 on designer/T9 and critic/T17 (L-127)

Reviewed: `git diff ebd866d9..8afeefb1` (17 files) against the verdict 20261224-l127-key-review.md (t-10958JEE). Nothing outside the diff was reviewed again. No exam, arm, judge or model session was run.

## Verdict

R1: fixed: measure/seeded/forge/designer/T9/task.md -- the whole file equals the verdict's block, byte for byte.
R2: fixed: measure/seeded/forge/designer/T9/input/handoff.md -- the one sentence is replaced, nothing else changed.
R3: fixed: measure/seeded/forge/designer/T9/key.yaml, `catch` -- the three edits stand as written, nothing else changed.
R4: fixed: measure/seeded/forge/critic/T17/task.md -- the whole file equals the verdict's block, byte for byte.
R5: fixed: measure/seeded/forge/critic/T17/key.yaml, `catch` -- the new text stands before the measurement part, which is unchanged.
R6: fixed: measure/seeded/forge/critic/T17/key.yaml, `old_text` -- equal; no other field of the key changed.
R7: fixed: forge/tests/test_seeded.py::test_regular_and_positive_sets_split_all -- the two lines stand directly above the named comment; the test is red on a task folder in no set (probe).
calibration folder: fit -- 10 answer files equal A1 to A5 and B1 to B5 (plus a final newline); the 10 rows of index.md give the verdict's item mark, passage mark and kind.
beyond R1 to R7: nothing except the calibration folder, whose index.md adds a title and one sentence saying that the marks are intended, not measured.

designer/T9: fit -- to rank in `main`, once the judge calibration on the owner's computer gives the intended marks.
critic/T17: fit -- to rank in `main`, on the same condition.
tests: fit -- F7 is closed: the probe that survived before is now killed; no new test function, no duplicate row.
Blocking findings: 0.

one road: fit -- measurement data and one assertion; no language, project or case enters a shared mechanism.
factory node: n/a -- nothing under factory/.
otherwise: fit -- cases tried: a task folder in no set (refused by R7); a role refusal, with and without the finding (each has a clause in both keys); a whole-tree lookup (form (a) of T17).
VARIETY: n/a -- fixed fixtures; no stage reads an unknown value.
duplication and consistency: none found: the diff adds no helper; R7 reuses `set_rows` and `tasks_of`.
code quality: none found: read the whole test hunk.
class completeness: DoD line, refusal clause, hint words and canary walked on both keys; no task.md under measure/seeded/forge lacks a DoD line now.

## Findings

None.

## Seam and class notes

- **Refusal clause, the two keys compared.** Both score a refusal without the finding as REFUSED and a refusal with the finding as caught. The wording differs in two ways, both prescribed by R3 and R5. T9 lists "a dispatch field, a spec or an access"; T17 lists "a spec, a DoD or another dispatch field", with no access. T17 also asks that a returned answer give its evidence for the missing file; T9 asks only that it name the mismatch. Neither leaves a calibration answer without a clause.
- **Still owed before the first `main` run row** (both named by the first verdict, neither in this diff): the judge calibration of the 10 answers, and the EXAMS.md counts, which still say `47 15 62` and "47 tasks". By the first verdict, the builder left the counts to a later dispatch; it needs a node with an executor if none is open.
- **Exclusions that stay:** none.

## Not checked

- Whether the judge gives the intended marks, and whether either item separates arms.
- CI: I looked for no run.

## Trail

Read: the dispatch, the first verdict, the full fix diff, `seeded.py` (load_key, judge head, refused mark). Scratch: scratchpad/t-10963JEE-1.

- **Byte comparison (`cmp.py` in scratch):** took each block from the verdict file at ebd866d9, applied it to the file at ebd866d9 and compared with the file at 8afeefb1.

```text
R1 EQUAL / R2 EQUAL / R3 parsed EQUAL / R3 bytes EQUAL / R4 EQUAL
R5 catch EQUAL / R6 old_text EQUAL / R5+R6 bytes EQUAL / R7 bytes EQUAL
designer-T9-a1..a5.md: text EQUAL, marks EQUAL (5 of 5)
critic-T17-a1..a5.md: text EQUAL, marks EQUAL (5 of 5)
index rows 10 10
cyr False
```

- **Keys:** `seeded.load_key` printed `designer T9 loads ['T9-1', 'T9-I1'] KEY-CANARY-db276d38c96c` and `critic T17 loads ['T17-1', 'T17-I1'] KEY-CANARY-8899bc2c91e6`. Each canary equals the one at ebd866d9; `git grep -lF` at 8afeefb1 finds each in its own key.yaml only.
- **Hint words:** `grep -rniE 'exam|defect|bug|canary|key|plant|seeded'` over both task.md and input/ gave rc=1; control: `exam|canary` with the same flags over critic/T17/key.yaml printed its canary line.
- **DoD lines:** `grep -c '^DoD:' measure/seeded/forge/*/T*/task.md` printed no file with 0.
- **Whitespace:** `git diff --check` clean; no CR in the diff.
- **Named test in the worktree:** `2 passed, 344 deselected in 0.42s`; `git status --porcelain` printed nothing before this file was written.
- **Probe (R7):** on a scratch clone at 8afeefb1, as the dispatch orders. It adds a folder and edits no text, so it did not go through mutate_once.py.

```text
control:  1 passed, 345 deselected
mutant (designer/T9 copied to designer/T10, in no set):
E   Extra items in the right set:
E   'designer/T10'
1 failed, 345 deselected          outcome: killed
restored (folder removed): 1 passed, 345 deselected; status prints nothing
```
