# Code re-review: L-460WAS, fix round of builder t-10324WAS (6dc28ae..bd5c007)

task: t-10326WAS (critic, diff gate, re-review). Reviewed: `git diff 6dc28ae bd5c007` (scratchpad t-10324WAS-fix.diff, 3 files, +19 -13) in the worktree scratchpad/wt/t-10324WAS on w/t-10324WAS, against F1-F3 of the first verdict forge/specs/reviews/20261215-l460-code-review.md (t-10325WAS).

verdict: fit -- 0 blocking findings; F1, F2, F3 fixed; store_tools' behaviour unchanged (29 inputs, old vs new, 0 differ); the new T row is red on 6dc28ae's ci_args (measured)
F1 (R10 not selected by the DoD's -k): fixed -- forge/tests/test_dispatch_paths.py, `test_spec_line_stands_after_the_rule_block` renamed `test_retry_spec_line_after_the_rule_block`; `--collect-only -k "ci_jobs or retry or spec_quotes or store_refusals"` collects it; the DoD selection grows 34 -> 36 passed (R10 + the new T row)
F2 (T1 "appears once" not asserted): fixed -- test_dispatch_paths.py, test_ci_jobs_line: `assert want != [LINE] or out.count(LINE) == 1`; only the T1 row has `want == [LINE]`, so the count binds exactly T1; a doubled `ci_lines(...)` in `prepared` gives count 2 and fails (reasoned)
F3 (second python-run reader): fixed -- forge/tools/dispatch.py::python_run, beside PY_TAKES/PY_ENDS, holds store_tools' any-word search, the PY_ENDS cut and the PY_TAKES positional; retro.py::store_tools and dispatch.py::ci_args both call it; the old search lines are gone from both (grep `python\S*` over forge/*.py outside tests: one hit, python_run itself)
store_tools unchanged: fit -- old (6dc28ae body, exec'd from `git show`) vs new on 29 inputs, store_refusals' five rows, the compound row, `do`/`then` heads, `timeout 60`/`env`/`nohup` wrappers, VAR= prefix, PYTHON3 case, .exe, backslash, -m, -c, -W/-X, `--`, echo, uv run: 0 differ
red-before of the new T row: fit -- the T rows run with 6dc28ae's ci_args put into the live module: `1 failed, 15 passed`, the failing row is `timeout 600 python -B forge/tools/ci.py --only lint` (`'2 of 3'` missing); every other T row passes on the old reader
tests (Q5): fit -- one row per behaviour (a wrapper word, distinct from the quoted-path row); the expected value is from F3's scenario and T4's value for the same DoD with no wrapper; no new file, no subprocess, no pin
one road: fit -- one python-run reader now serves both stores of the question; no language, project or role branch added
factory node: fit -- not a factory node; `project differs / free agent: n/a` stands (draft 1.1)
variety: fit -- a segment with no python word -> python_run None -> no run; python with no script -> (None, []) -> skipped by both callers; no block, no silent default
duplication and consistency: fit -- the second reader F3 named is folded; tokenizer: fw.events/fw.parse (one); path resolver: the `\`->`/` basename in ci_args equals store_tools' (unchanged, first verdict); refusal-text builder: none added
code quality: fit -- python_run 9 lines, nesting 1; ci_args shrinks to 5 lines; no dead branch, no unread result (`run[1]` read by ci_args, ignored by store_tools by design, the `[0]` of a pair)
refusal/noqa: fit -- no refusal, no exit change; no noqa added (diff grep)
architecture: fit -- no invariant changed; AR naming is F5 of the first verdict, outside this gate (see N-2)
ratchets: no row of a shrink-only ratchet added or raised in the diff
class completeness: walked the any-word search's neighbours in both callers (wrapper, `do`/`then`, VAR=, case, .exe, -m/-c, -W/-X, `--`, echo, uv run, a second python in one segment); a third python-run reader searched (`python\S*`, `startswith("python`, `== "python`): none
probe: none -- no runner with `--root` for Python (forge/tools/mutate_once.py takes `--package`, `--test`, a Go source); the red-before above is an in-memory substitution of the old function, no file written (status empty before and after)

## Findings

None blocking, none for the fix round.

## Seam and class notes
- N-1 (note, not a finding): the any-word search now also reads a prose mention in a DoD span as a run: `echo python -B forge/tools/ci.py --only lint` -> ci_args yields `['--only', 'lint']` (old: none), so lint is counted as named. This is the trade store_tools took in t-9581 B2 and the first verdict proposed for both readers; draft 1.4 already lets a mention name a job (`lint_ratchet.py.bak`, x13). A `for ...; do python ... --only $j; done` span yields `$j`, no real id, so every job still lists (errs toward printing).
- N-2 (outside F1-F3, not blocking): the fix commit bd5c007 names no AR-n either (`git log -1 --format=%B`); first-verdict F5 (merge or squash message names AR-9, AR-27, AR-29) is still open for the Lead's merge. First-verdict F4 is draft text, the Lead's.
- Seams: retro.py already imported dispatch (foreign_write, PY_ENDS, PY_TAKES); the diff adds one attribute read, no import, nothing reordered. `args.index(script)` cannot raise: fw.positional returns words of args verbatim (foreign_write.py positional: `out.append(args[i])` or `args[i + 1:]`).
- CR: 0 in the diff and 0 in 6dc28ae's dispatch.py; the python_run line is under 200 characters.

## Spot-checks
- Lead's claim "190 passed": not re-run whole (two files, not one); the DoD selection re-run gives 36 passed (trail), consistent with 34 before plus two rows.
- Negative "no other python-run reader": grep `python\\S\*\|python\[` over forge/**/*.py minus tests -> 1 hit, dispatch.py python_run (positive control: the same grep finds that line); `startswith\(.python|== .python` -> only ratchets.py `old.get("python")`, a dict key, not a shell reader.
- Readers of python_run/PY_ENDS: 6 lines over forge/*.py: definitions, python_run's own uses, ci_args, store_tools.

## Trail
- Read: first verdict (whole); fix diff (whole); retro.py store_tools at 6dc28ae and bd5c007; dispatch.py 440-460, 495-515, 539-600; foreign_write.py positional, long_opt, parse; test_dispatch_paths.py 505-552; test_start_tools.py 150-240; mutate_once.py options.
- `git log --oneline -5` -> bd5c007, 6dc28ae, ee8c3f4, ee073bb, f893a30; `git status --porcelain` -> empty before and after every run.
- `python -B -m pytest forge/tests/test_dispatch_paths.py forge/tests/test_start_tools.py -q -p no:cacheprovider -k "ci_jobs or retry or spec_quotes or store_refusals"` -> `36 passed, 154 deselected in 1.13s`.
- `--collect-only` same -k -> `test_retry_spec_line_after_the_rule_block` and `test_ci_jobs_line[`timeout 600 python -B forge/tools/ci.py --only lint`-...]` collected.
- scratchpad/t-10326WAS-1/eq.py -> `store_tools cases: 29 differ: []`; ci_args differs only on `timeout 600 ...` (old [] new [['--only','lint']]), `echo python ...` (same), `do python ... --only $j` (new [['--only','$j']]); store_tools on `do`/`then`/wrapper/env/nohup rows -> journal, words, worklist, dispatch.py, journal.
- scratchpad/t-10326WAS-1/red.py (6dc28ae ci_args exec'd into the dispatch module, pytest -k ci_jobs) -> `1 failed, 15 passed, 118 deselected`; FAILED the `timeout 600` row, `Left contains 2 more items, first extra item: '2 of 3'`.
- `git log -1 --format=%B bd5c007 | grep AR-` -> no output.
