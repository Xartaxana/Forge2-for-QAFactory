# Re-review 2 t-10352PGG: N1 fix (total_usage nesting)

critic, 15.12.2026, standing for the tier (the round ran on the Lead's model). Fix diff `git diff 2060c46a d3deae3f` in /home/user/wt/t-10352PGG (HEAD d3deae3f; `git status --porcelain` empty), measure/tools/arm.py only, 9 added and 4 removed lines. Previous: forge/specs/reviews/20261215-t-10352PGG-arm-launch-rereview.md.

verdict: fit
blocking findings: 0

## Findings

- N1 (total_usage nesting 4): fit -- fixed. The innermost for/for moved verbatim into a new helper, and `total_usage` calls it:
  `def add_tokens(total, t):` ... `row = total.setdefault(m, dict.fromkeys(u, 0))` / `row[k] += v`
  `        for t in toks:` / `            add_tokens(tokens, t)`
  Measured with the same F243-style counter as the previous round (my script, not the ratchet): `total_usage lines 1028-1038 len 11 cx 8 nest 2` (was nest 4, cx 10); `add_tokens lines 1020-1025 len 6 cx 3 nest 2`. Both are under the cap of 3.
- no logic beyond N1: fit -- the four removed lines reappear unchanged in `add_tokens`, and only the dict variable is renamed (`tokens` -> the parameter `total`, which is the same object passed in). The unknown check (`unknown(*toks, *inner)`), the cost sum and the turns sum are unchanged. Nothing else in the file changed (diff stat: 1 file, +9/-4).
- tests (Q5): fit -- the moved sum is covered by the narrow run. `test_score.py` asserts `(row["turns"], row["tokens"]["m"]["in"]) == (6, 20)` after the two-segment launch+answer, so a broken sum fails that row. No new row is owed: `add_tokens` is an internal helper that no door exposes.
- duplication and consistency: fit -- none found: grep `\+= v\b|setdefault\(m,` over measure, forge/tools and factory finds only arm.py:1023/1025. Positive control: the same grep hits the new helper. grep `def add_tokens|dict.fromkeys(u, 0)` over every *.py outside arm.py gives no hits.
- code quality: fit -- the name says what the helper does. Its result is the mutation of `total`, which the caller reads. No dead branch.
- one road / VARIETY / factory node: unchanged by this diff -- the diff is a pure refactor in measure/tools, and an unknown segment still makes the field unknown before `add_tokens` is reached.
- siblings: fit -- `token_field` and `cost_field` are untouched (not in the diff).
- hygiene: fit -- arm.py is ASCII with LF line endings before and after (`file`).
- class completeness: the axes walked were nesting in the other functions changed last round, which I counted then (prepare 2, leaks 0, run_row 0), and nesting in this diff's two functions (2 and 2). No leftover.
- probe: none -- there is no runner with `--root` for Python (forge/tools/mutate_once.py takes a factory package and a Go test name). The diff moves code verbatim, and the two-segment sum row above guards it.

N2, N3 and N4 stay the Lead's (non-goals of this dispatch). I did not re-judge them.

## Spot-checks

- Verbatim move: I compared the diff's `-` lines with the helper body. They match except for the `tokens` -> `total` binding.
- HEAD is d3deae3f and the tree is clean: `git rev-parse --short HEAD` printed `d3deae3f`, and `git status --porcelain` printed nothing.

## Trail

Read: the previous re-review (whole); the fix diff (whole); arm.py 1015-1040; test_score.py 760-780.

Ran in /home/user/wt/t-10352PGG:
```
$ python -B -m pytest -q forge/tests/test_score.py -k "launch or answer or leak"
.............................                                            [100%]
29 passed, 179 deselected in 3.02s
```
```
$ python -B <scratchpad>/t-10352PGG-c2/cx.py measure/tools/arm.py add_tokens
add_tokens lines 1020-1025 len 6 cx 3 nest 2
$ python -B <scratchpad>/t-10352PGG-c2/cx.py measure/tools/arm.py total_usage
total_usage lines 1028-1038 len 11 cx 8 nest 2
```
```
$ grep -rnE "\+= v\b|setdefault\(m," --include=*.py measure forge/tools factory
measure/tools/arm.py:1023:        row = total.setdefault(m, dict.fromkeys(u, 0))
measure/tools/arm.py:1025:            row[k] += v
$ file measure/tools/arm.py; git show 2060c46a:measure/tools/arm.py | file -
measure/tools/arm.py: Python script, ASCII text executable
/dev/stdin: Python script, ASCII text executable
```
Not re-run: the ratchets and CI (the branch's CI run decides those).
