verdict: fit -- fix round 4 (d87adfa on review 3 d07e5f1) does G, H, I and J as D-16 wrote them. No row, mutant or closed finding A-F is broken: control 107 passed, mutants m1-m8 all killed on a byte copy. Blocking findings: 0. Two lines go to the work list.

d87adfa finding G (marker of a finished run): fixed -- in `run`, `put_file(ex.out, FINISHED, ex.stamp...)` sits once, after the `for task` loop and before `cleanup(ex)`. Nothing in `run_task`/`repeated`/`run_once`/`attempt` catches an exception, so any exception, KeyboardInterrupt included (BaseException goes past the loop just the same), leaves no marker. `next_dir` gives each exam a fresh folder, so an old marker cannot carry over. `score` checks the folder that `day_of` picked (the latest, or `--date`) before it reads any row. It refuses `measure/runs/forge-roles/<set>/<day>: incomplete exam (run did not finish)` with exit 2 and never falls back to an older folder. The probe shows the latest refused while an older finished folder exists, and `--rule majority` refused the same way.
d87adfa finding H (no reuse of a run with an unmeasured catch): fixed -- `reusable` drops every prior run id that has any score row with `catch: unmeasured`. The repetition is topped up fresh under this exam's stamp (the row: A-1 reused, B-2 launched, outcome caught). Pure probe: a run with one unmeasured item out of two is dropped while its same-rep sibling A-3 stays; two caught runs are both reused, as before; the `new` arm still gets [].
d87adfa finding I (unresolved session home): fixed -- `projects_dir` returns None (the `folders unknown ... kept` line) in these cases: an unset name with an empty default, `{env:X}` with no default, an env set to empty with an empty default, a missing `}`, `{config_dir}`, `{ENV:..}`, and an env value that itself holds a brace. A set name resolves, and so does an unset name or empty env with a default (`~/.claude`, `~/x`). The SESSIONS rows cover three of these.
d87adfa finding J: fixed -- `rows = doc["arms"]` in `load_arms`.
both worlds (old folders refused): stated, but only in general terms. Card C2-6 says "a folder written before the marker refuses the same way (rerun it)", and EXAMS.md section 6 says "A folder written before this marker existed refuses the same way: rerun the exam". The committed world has TWO such folders, 20261126 and 20261126-2, and the builder's report names only the first. Both are refused now, and `score --set critic` with no date refuses on 20261126-2 (probe). Neither text names the two folders: work list 1.
tests: fit -- G rows: a marker-less latest folder beside a finished older one gives exit 2 with no fallback (`test_three_exams_with_reuse`); an exception run that is then scored refuses with the folder named (`test_exception_keeps_the_trees`). H: `test_a_run_with_an_unmeasured_catch_is_not_reused`. I: three SESSIONS rows. Expected values come from D-16 and review 3. No duplicate row. No new file. The edge "a default still resolves" has no row (only the home that is set gets a row, and testing the default would touch the real home): not a finding, the probe covered it.
DUPLICATION AND CONSISTENCY: none found -- grepped `FINISHED|finished.txt|incomplete exam` (-i) over *.py: hits in seeded.py and test_seeded.py, plus forge/tools/journal.py (the prose word "unfinished" in `append_bytes`, unrelated). `ENV_REF` has one resolver, `projects_dir`. No second reader of `scores.jsonl` outside seeded.py (`RUNS_REL|scores.jsonl|forge-roles` over *.py: seeded.py only).
CODE QUALITY: none found -- `projects_dir` is 8 lines, `reusable` 5, nesting 1. The dense `any(...)` guard reads correctly (traced on the 13 probe forms). Hygiene: the blobs at d87adfa are CRLF on every line in all four files, the same as at d07e5f1 and origin/main: kept. No Cyrillic in the diff outside the verbatim owner's words that were already there.
one road / VARIETY: fit -- this is not a language or project branch. An unknown home is now kept and printed instead of becoming a path: no block, no silent default.
architecture: AR-27 is named in the commit and holds (an unfinished exam is never ranked, an unmeasured reuse never counts). AR-1 (`sessions_dir` read from the row) is touched only in how it handles an unknown value; its producer and reader are unchanged: holds.
class completeness: surface G, scoring a result folder: walked the latest folder, `--date`, `--rule majority`, a folder from the old code, an empty task set (marker written, then `no score rows`), a missing folder, and reuse reading marker-less folders (seam note). Surface H: walked a partly unmeasured run, a same-rep rerun, the `new` arm, and all caught. Surface I: 13 template forms (probe). Deleting outside the exam's folders: `sessions`/`cleanup` are untouched, and m2/m3 are killed.
ratchets: no CI run on w/t-2126 (not pushed).
probe: 8 runner calls through the builder's runner `t-2126-3/runner.py --root <byte copy t-2126-4/tree>`, all killed (trail). The dispatch's DoD asked for 8, while the critic cap is 3: friction, as in review 3.

## Findings
none blocking; no fix asked for this round.

## For the work list
1. EXAMS.md section 6 (and the card's both-worlds clause) names neither committed marker-less folder. The folders are measure/runs/forge-roles/critic/20261126 and 20261126-2. Both now refuse `score`, and plain `score --set critic` refuses on 20261126-2. Smallest fix: name both folders on the "Finished or nothing" line as the ones to rerun. EXAMS.md's opening paragraph keeps citing 20261126/result.md (a hand-written result that is still readable), which is fine.
2. `prior_rows` still reads runs.jsonl/scores.jsonl from marker-less folders for reuse. `record` writes the run row and then the score rows in two appends, so a Ctrl-C between them leaves a measured run row with no score rows. That row is reused with zero rows, `measured_runs` does not count it, and a fresh repetition is launched: it is not read as scored (traced). Smallest fix, if wanted: the card says that reuse is per run and reads unfinished exams too.

## Seam and class notes
- The card C2-6 bullet was edited in place, the EXAMS.md lines were edited in place and one was added, and the module docstring got its Results line. Nothing was reordered. `FINISHED` is a new constant that only `run` and `score` read.
- Earlier findings A-F: m1 (A), m2 (B), m3 (F) and m4 (E) are killed on d87adfa. C's row now asserts more (score refuses after the exception). D's rows are unchanged, plus the three I rows.

## Spot-checks
- Builder claim "score refuses the committed 20261126": reproduced, and the same for 20261126-2 (the positive control: in the probe world, a folder with the marker went past the gate and reached `report`).
- Builder claim "`reusable` skips a prior run whose rows hold unmeasured": reproduced by a pure call and by m7.
- Builder claim "projects_dir None for empty default or leftover brace": reproduced on 13 forms; m8 kills it on the empty-default row.

## Trail
- Read: dispatch d-2126j, D-16 (`words.py show D-16`: kind decision, scope forge, by architect), review 3, `git diff d07e5f1..d87adfa` (4 files), the commit text. In seeded.py: `Exam`..`record`, `attempt`..`repeated`, `run_task`, `cleanup`, `run`, `latest`..`score`, `main`.
- Byte copy: tar of the worktree without .git into scratchpad/t-2126-4/tree, `git init` + commit there. `git status --porcelain` printed nothing. seeded.py sha256 43c765f3... is the same in the copy and the worktree. CLAUDE_CONFIG_DIR=t-2126-4/home.
- Control, `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider` -> `107 passed in 90.96s (0:01:30)`.
- m5 (marker before the loop): `FAILED ...test_exception_keeps_the_trees` / `1 failed, 106 passed` / sha256 before=after: True / killed
- m6 (score gate `if False:`): `FAILED ...test_three_exams_with_reuse`, `...test_exception_keeps_the_trees` / `2 failed, 105 passed` / True / killed
- m7 (`rid not in failed` dropped): `FAILED ...test_a_run_with_an_unmeasured_catch_is_not_reused` / `1 failed, 106 passed` / True / killed
- m8 (env guard dropped): `FAILED ...test_session_cleanup_lines[change5-...D-16 I: empty default]` / `1 failed, 106 passed` / True / killed
- m1: `FAILED ...test_item_score_by_repetition[by_item0-...]`, `[by_item2-...]` / `2 failed, 105 passed` / True / killed
- m2: `FAILED ...test_two_repetitions_then_cleanup` / `1 failed, 106 passed` / True / killed
- m3: `FAILED ...test_session_cleanup_lines[change3-...os.rmdir, never rmtree]` / `1 failed, 106 passed` / True / killed
- m4: `FAILED ...test_refusals[change11-launch: field sessions_dir must be a str-...]` / `1 failed, 106 passed` / True / killed
- After all runs: `git status --porcelain` in the copy printed nothing, and the sha256 was 43c765f3... again. The worktree status was clean throughout.
- Probe t-2126-4/probe.py (imports the worktree's seeded.py, writes only under t-2126-4): the projects_dir lines listed above, `reusable` -> `['A-1', 'A-3']`, `['A-1', 'A-2']`, `[]`; `refused: measure/runs/forge-roles/critic/20261201: incomplete exam (run did not finish)` for the latest, `--date` and `--rule majority`; on the worktree, 20261126 -> 2, 20261126-2 -> 2, latest -> 2.
