# Re-review t-11055JHC: the fix diff of t-11043JHC (08c95196..36521cf7) against review t-11050JHC F1 to F6

fix diff (forge/tests/test_seeded.py, measure/seeded/EXAMS.md): fit -- F1 to F4 and F6 fixed as prescribed; 0 blocking; 3 of 3 probes killed.
F1: fit -- row `("new", [23, 0, 0, 0], None)` of test_a_limit_ends_the_arms_loop expects exit 0, finished.txt and 4 `new` launches. The builder's 4 and 3 are right; the verdict's 3 and 2 were not (Spot-checks).
F2: fit -- all three proven-hole rows are written, and each kills its mutant: the bool row in test_limit_exit_of_the_endpoint_row_wins, `("new", [7] * 12, None)` and `("bare", [23, 23], 1)`. No edge row was cut, because the freed lines covered the new rows.
F3: fit -- cut_run runs main once and takes `made`, so it serves R5 and row 7. limited loses `code`. runs_of keeps `arm_id`, which is fine: the bare row passes it (`runs_of(folder, who)`).
F4: fit -- the EXAMS.md section 6 sentence matches the verdict's replacement byte for byte.
F5 (outside this dispatch's edges, read only): draft PR 262 is open at 36521cf7. CI run 51733963127 had suite, go-race and go-windows pending when read. The Lead reads it before the merge.
F6: fit -- commit 36521cf7 says "Invariants guarded: I-a, I-b, I-c, I-d (AR-1)".
tests: fit -- every probe killed, each beside a green unmutated control. One row per behaviour, no duplicate. Each row's comment names the source of its expected value (part 17 F1, t-11045JHC F3/F5, t-11044JHC F1).
volume: fit -- 140 test lines added against 141 seeded.py lines added (origin/main...36521cf7). The fix diff is 30+/30-, so the count is unchanged and holds (D-108CWD; added lines per D-114CWD).
no squeezed statements: fit -- the five added `;` hits all sit in comments or docstrings. `assert (code, marker) == (...)` is a single expectation with two branches (a cut or a finish). The line lengths follow the file's existing form, which has no configured limit and many lines over 130.
no code changed: fit -- 5a69f3f6..36521cf7 touches only the two files.
class completeness: the three proven holes of F2 plus F1's no-stop half are walked as the set. R1, R6 and R8 were already kept, so no proven-hole row is left open.
DUPLICATION AND CONSISTENCY: none found -- cut_run now replaces R5's inline copy of the same world. I grepped `seeded.main(\["run"` in the --resume and limit sections.
CODE QUALITY: none found -- the dead parameters and the double run are gone, and the docstrings match the bodies.
one road / factory node / VARIETY: n/a -- a test file and an exam guide.
otherwise: an unlisted exit (7) ends in a finish; a limit on bare alone ends in a cut; a limit then a measured retry carries on. All three are rows now.
probe: 3 run, 3 killed; the tree was clean before and after.
replacement texts: none.

## Findings

None.

## Seam and class notes

- The verdict's F1 suggestion `([23, 0], None)`, "3 `new` runs", was wrong for this world: the table runs `--arm new --arm bare`, and Q5's top-up adds a fourth launch. The error is the verdict's, not the diff's.
- Row 7 now asserts `folders(root) == [cut]` in place of the old before/after listdir. It is the same check: no folder is written. The dropped aside folder never fed the refusal.

## Spot-checks

- F1, traced. run_once at rep 1: exit 23, then a measured retry. `statuses & limit` is true, but measured_runs is 1, so the arm does not stop. repeated then runs rep 2 (measured). In adaptive, ref = bare and its outcomes differ from new's: with no top-up there would be 3 launches and the row would be red, but it is green with 4. new is topped up to RUNS = 3 by one more measured launch. That is 4 launches, 3 measured. Under the verdict's mutant 1 (the measured check dropped), new stops after rep 1 with 2 launches, and cut_runs is empty. The run gives exit 0 and finished.txt, and `len(runs_of) == 4` fails: killed by trace. This mutant was not run, because the cap of 3 went to F2.
- `[7] * 12`, traced: 2 attempts × (1 + 2 in repeated + 3 in adaptive, since measured stays 0) = 12. The comment's arithmetic holds.
- The bool row: `json.dumps(True)` gives `true`, so the Refuse text matches `match="limit_exit true"`.

## Trail

- Read: review t-11050JHC; the fix diff whole; commit 36521cf7's message; seeded.py ::check_limit_exit, ::cut_runs, ::run_once to ::run_task; test_seeded.py ::stubbed and cut_run to row 7; D-108CWD and D-114CWD (forge/owner-words.yaml, main checkout).
- `git status --porcelain` -> empty before the witness and after each probe.
- Witness: `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider -k "resume or limit or cut or measured or repetition or reuse"` -> `67 passed, 321 deselected in 41.45s` (64 before, plus 3 rows).
- Probes: `python -B forge/tools/mutate_once.py --root C:/QAFactory/forge2-wt/t-11043JHC --target measure/tools/seeded.py ...`. The runner refuses a red control and reports a hash mismatch on restore:
  1. `type(c) is not int or not c` -> `not isinstance(c, int) or not c`; ::test_limit_exit_of_the_endpoint_row_wins -> `DID NOT RAISE Refuse`, `1 failed`, `outcome: killed`.
  2. `r["status"] in limit}` -> `r["status"].startswith("unmeasured")}`; ::test_a_limit_ends_the_arms_loop -> control `7 passed`; `FAILED ...[new-exits1-None]`, `outcome: killed`.
  3. `if r["arm"] != "judge" and r["status"] in limit` -> `if r["arm"] == "new" and r["status"] in limit`; same test -> control `7 passed`; `assert (0, []) == (3, ['critic/T1 bare 1'])`, `FAILED ...[bare-exits2-1]`, `outcome: killed`.
- `git diff --numstat origin/main...36521cf7 -- measure/tools forge/tests` -> `140 1` test, `141 20` seeded.py. origin/main 3fed20e9 = merge-base.
- CRLF: `grep -c $'\r'` on the fix diff and on both base files -> 0, 0, 0.
- `gh pr checks 262`: the quick, go and install jobs pass; suite, go-race and go-windows are pending.
