fit_with_fixes, 0 blocking

# Code re-review 2: `forge/hooks/foreign_write.py`, 1d197e70..884aa551 (t-11087RIL)

failure_class: spec (G7 comes from the G5 text of the previous re-review, applied word for word).

- 1, diff is G5 and G6 only: fit -- the statement with its comment, the row (table bracket moved, comment added), the docstring clause re-wrapped. No CR.
- 2, payload comparison: fit -- 109,088 payloads, exit code and stdout differ from origin/main (c6e42028) in 0. End to end: see Counts.
- 3, raise or side effect: fit -- `git_chain` and `path_form` are string work on fresh locals. 300,000 random argument lists: 0 raised, 0 audit events (no file, process or network), arguments unchanged. `unread` runs only inside the `except Exception` of `unread_line`; the result reaches only stderr.
- 4, mutants: fit -- both killed by assertion. The new row kills the statement disabled (`cd = cd`); the inverted comparison is killed earlier, by the older `cd "$D"` row.
- hint text: fit_with_fixes -- G7.
- tests (Q5): fit_with_fixes -- no row has a relative `-C` after an unread `cd` (G7).
- DUPLICATION AND CONSISTENCY (Q6): fit -- none found: `git_chain` is reused.
- CODE QUALITY (Q7): fit_with_fixes -- G7 also turns three `git_chain` calls into one.
- VARIETY and otherwise: fit -- tried relative, empty, drive, UNC, NUL and surrogate `-C`: no verdict changes.
- one road (Q12), Q11: fit -- nothing added. Factory node: n/a, a forge hook. Ratchet rows (Q9): none in the diff.

class completeness: walked `-C` absolute, relative, `..`, unread, empty, repeated. The two noise forms are left as they are, by the plan's amendment: `git -C "$X" -C <main>` and `cd "$D"; git --git-dir=<main>/.git --work-tree=<main>`; both still print their line.

## Findings

**G7 (not blocking). `foreign_write.py:798-800`, `unread`: a relative `-C ..` counts as absolute.** `/a/..` and `/b/..` are the same place, so the comparison is equal. From a worktree, `cd "$D"; git -C ../fw commit -m x` is refused as before, but the line naming `$D` is gone, although that `cd` mattered; 1d197e70 printed it. The plan's amendment allows a missing hint, so nothing blocks. Replace the comment, the `cd = None if ...` line and the `raw = ...` line with:

```python
                tree, raw, _ = git_chain(c.args, "", c.env)
                if re.match(r"[A-Za-z]:(/|$)|/", tree):  # an absolute -C names the place: the cd did not matter
                    cd = None
```

End of the docstring of `unread`: `when that path is unread and no absolute -C follows; else None.`

Row after the G5 row, red on 884aa551, green with the block:

```python
                      ('cd "$D"; git -C "../%s" commit -m x' % os.path.basename(r), "$D of cd")]:  # a relative -C: it did
```

replacement texts: G7 re-read; not re-read: none. Run on a scratch clone: 34 `foreign_write` tests pass; 0 of 109,088 exit codes or stdouts change; 20 payloads regain the `cd` line, no other text changes; absolute `-C` stays silent. Ratchets not run on it.

## Counts

| payloads | refused | passed | raised | differ |
|---|---|---|---|---|
| 78,188 | 17,930 | 60,258 | 0 | 0 |
| 900 | 780 | 120 | 0 | 0 |
| 30,000 | 11,954 | 17,494 | 552 | 0 |

The 552 raise alike in both heads (NUL in the command). Against 1d197e70, 538 payloads lose a `cd` line and nothing else. End to end, 50 cases: 48 same; a `session_id` holding NUL or a surrogate goes 1 -> 2, as already reviewed.

## Trail

Read: the fix diff, the previous re-review, the plan's amendment, `git_chain`, `path_form`, `unread`, `unread_line`, `refuse`.

Ran in `/tmp/claude-0/s/850366463201/scratchpad/t-11087RIL-4/`: copies of the earlier generators and drivers on fresh clones; `mutate_once.py --root` in the clone `mut/fw` (control 34 passed; tree clean and sha256 d5ab8047 before and after). 2 mutant runs. The worktree was not written.

Not verified: CI. `git ls-remote origin w/t-11087RIL` printed nothing, so no ratchet run was read.

## Confirmation of the applied G7 (f62dc365)

1. Diff: fit -- exactly the G7 texts (three code lines, the docstring end, one row); both files equal, byte for byte, the scratch copy tested above.
2. Payloads: fit -- 109,088 run, 0 differ from origin/main (c6e42028) in exit code or stdout: 30,664 refused, 77,872 passed, 552 raised alike; 20 regain the `cd` line against 884aa551, no other text changes.
3. Tests: fit -- `59 passed, 337 deselected in 7.20s`.
4. Left to fix: fit -- nothing.

Trail: `git diff 884aa551..f62dc365`; `cmp` of both files; `drv2.py` on a fresh clone `g7/fw` in `/tmp/claude-0/s/850366463201/scratchpad/t-11087RIL-4/`. The 884aa551 text baseline was rerun, because my end-to-end run had since added a journal file to the shared test clone and changed its `changed in` line. No new mutant run: the new row was shown red on 884aa551 above. Worktree clean before and after. CI not verified.
