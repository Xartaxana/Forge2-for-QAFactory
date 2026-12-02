# Re-review t-9207 of fix round t-9206 F1-F4, diff 593b007..60dea6d (measure/tools/seeded.py) on w/t-9205

## Verdict lines

- F1 judge_models through prior_rows(base)[0]: fixed -- the second reader is gone. Duplicate run ids: seeded.py::reuse copies only ids from reusable(), which keeps runs that match the arm id (`matches(r, task, row["id"], fp)`), so judge run rows are never copied; a copied arm row is the same dict `ex.prior[0][rid]`, so which folder wins makes no difference. Missing base: table calls latest_rows first, and latest_rows refuses `no finished result folder` before snapshot_line, so the `judges none` branch is unreachable from `--table`. Side effect: judge_models now also reads every folder's scores.jsonl (the result is thrown away). A torn row there now refuses where it was ignored before. This is the same refusal class the old code already had on runs.jsonl of the same folders, and the run path (Exam -> prior_rows) refuses on it already. Not a finding.
- F2 arm_rank: fixed -- same expression as the old lambda. ruler key `(arm_rank(w), w)` equals the old `(index-or-3, who)`; an arm outside old/new/bare ranks 3, then by name, as before. table key `(arm_rank(p[0]),) + p` equals the old tuple. The other use of the arm triple, seeded.py::shown (fixed three-arm listing, no rank), is a different job, not a copy.
- F3 days_of: fixed -- the three old listings had the same filter and order: `sorted(listdir, key=day_key)`, `[]` on a missing base, no finished filter (latest's old form sorted `listdir(...) if isdir else []`, which is the same list). The finished filter stays in latest_rows only. The run path (prior_rows used for reuse, latest used by `score --date`) gets the same days in the same order, so the same runs are reused and the same latest day is picked. seeded.py's other listdir sites (task listing, cleanup) are other jobs.
- F4 tally's set: fixed -- `items` is used only for membership (`mine`) and in sums over `items`. No order is read. Keys are hashable (task, item) tuples.
- overall: fit -- 0 blocking, 0 open fixes; no printed byte changes, by trace and by the builder's cmp layer.
- DUPLICATION AND CONSISTENCY: none found: grepped `listdir|key=day_key|(REFERENCE, CANDIDATE, CONTROL)` over measure/tools and forge/tools. Only days_of and arm_rank remain.
- CODE QUALITY: none found -- each helper is one line, no new nesting.
- class completeness: siblings ruler, latest and prior_rows were walked (above), plus judged_now (reads ex.prior[0], unchanged).
- probe: none -- the fix is a refactor with no new behaviour, and no runner with `--root` exists (tool: none yet).
- failure_class: n/a.

## Spot-checks

1. Before the change: `git diff 593b007 60dea6d` shows the three listings word for word (prior_rows and latest_rows identical; latest with the isdir test inside sorted's argument).
2. Builder's layer taken as given: 407 passed; cmp equal for critic/architect `--date 20261201` and `--set all --table`.

## Trail

- Read: verdict t-9206; fix diff; seeded.py day_key/read_jsonl/days_of/prior_rows/append/record (534-575), judge_parts/reusable/once/reuse (803-847), shown (1083), arm_rank/ruler (1147-1160), latest/latest_rows/tally/judge_models/snapshot_line/table (1199-1305).
- `git status --porcelain` before: empty.
- Control: `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider -k "table_edges or bare_first_then_reused or ruler or reuse"` -> `33 passed, 202 deselected in 49.14s`.
