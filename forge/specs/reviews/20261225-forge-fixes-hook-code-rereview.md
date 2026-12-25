# Code re-review: `forge/hooks/foreign_write.py`, fix round 4cb64c75..1d197e70 (t-11087RIL)

## Verdict

fit_with_fixes, 0 blocking. Every refusal of today still refuses, and nothing new passes. G1-G4 stand as written. The two fixes left (G5, G6) concern the hint line and a docstring.

failure_class: spec (G5 follows from the plan's item 1b and from G2 as the first review wrote it).

- G1: fixed: `foreign_write.py`, `unread_line`
- G2: fixed: `foreign_write.py`, `unread`
- G3: fixed: table of `test_foreign_write_unread_value`
- G4: fixed: message of f2a61715
- owner's condition: fit -- 109,088 payloads: exit code and stdout equal origin/main, payload by payload.
- nothing else changed: fit -- G1-G3 applied by script to 4cb64c75 give both files of f2a61715 byte for byte; 1d197e70 adds one docstring line and one test row.
- can the G2 loop raise or change a refusal: fit -- `unread` runs only inside the `except Exception` of `unread_line`, after `main_rule` has refused, and its result reaches only stderr. `c.env` is always a dict (`parse`). It raised 0 times in the 109,088 payloads.
- journal note: fit -- one line each, longest 298.
- tests (Q5): fit -- all three `unread_value` mutants are killed by assertion; no duplicate row (the `~`-only row kills a mutant that the `~/a\n$B` row does not).
- class completeness (Q4): fit_with_fixes -- G5, G6.
- DUPLICATION AND CONSISTENCY (Q6): fit -- none found: the diff calls `git_chain`, `tracks`, `positional`.
- CODE QUALITY (Q7): fit -- nesting falls from five levels to three.
- hygiene (Q8): fit -- no CR. Ratchet rows (Q9): none in the diff.
- VARIETY and otherwise: fit -- tried an empty value, an option with no value, a repeated `--git-dir`, `cd` with no path, `cd -`, NUL, a lone surrogate: none changes a verdict.
- one road (Q12), Q11: fit -- nothing added. Factory node: n/a.

class completeness: walked the inputs that name the place (`cd`, `-C`, `--git-dir`, `--work-tree`, `GIT_DIR`, `GIT_WORK_TREE`, `export`), single and repeated, in both shells.

## Findings

**G5 (not blocking). `unread`, the `git` branch: an absolute `-C` does not silence an earlier `cd`.** From the worktree, `cd "$D"; git -C <main> commit -m x` blames `$D`; writing `$D` out is refused again. This is G2's second bullet with `-C` in place of the second `cd`. Before `raw = ...` add:

```python
                # an absolute -C names the place: the cd did not matter
                cd = None if git_chain(c.args, "/a", {})[0] == git_chain(c.args, "/b", {})[0] else cd
```

Row, red on 1d197e70 and green with the block:

```python
                      ('cd "$D"; git -C "%s" commit -m x' % r, None),
```

Same noise, left as it is: `git -C "$X" -C <main>` (the plan says "the first such -C") and `cd "$D"; git --git-dir=<main>/.git --work-tree=<main>`. Both lines are literally true.

**G6 (not blocking). Module docstring, the sentence "a main-checkout refusal whose -C, ... cd value the hook did not read says so".** Since G2 it is not always so, and the environment forms are missing. Replace that clause with: `a main-checkout refusal may name, in one more stderr line, a -C, --git-dir, --work-tree (or GIT_DIR, GIT_WORK_TREE) or cd value the hook did not read`.

replacement texts: G5, G6 re-read; not re-read: none. G5 was run on a scratch copy: 59 passed; all payloads give origin/main's exit codes; the only text change is 538 lost `cd` lines. It adds one branch to `unread` (complexity 13); the ratchets were not run on it.

## Probes

| probe | origin/main f5b1885c | 1d197e70 |
|---|---|---|
| fw_probe2 | `pppppppppppppppRRpppRpppp` | same |
| fw_probe3 | 24 `p` | same |
| fw_probe4 | `RRRppRpppppRppR` | same |
| first review's generator, 78,188 | 17,930 refused, 60,258 passed | same |
| protected roots, 900 | 780 refused, 120 passed | same |
| new: `cd`/env/option mixes, 30,000 | 11,954 refused, 17,494 passed, 552 raised | same |
| end to end, 50 | -- | 48 same; `session_id` with NUL or surrogate 1 -> 2 (reviewed before) |

The 552 raise in both heads on a NUL inside the command (`embedded null byte`), before any code of this branch.

| mutant of `unread_value` | outcome |
|---|---|
| without the `~` test | killed |
| without the backtick test | killed |
| `"$" in v` alone | killed |

Control: 59 passed; tree clean and sha256 0f81a941 unchanged before and after.

## Trail

Read: the fix diff whole; the first verdict; the plan's item 1 and F1-F7; `foreign_write.py` 300-910.

Ran, in `/tmp/claude-0/s/850366463201/scratchpad/t-11087RIL-3/`: fresh clones of both heads; copies of the first critic's scripts and the lead probes with paths rewritten; own scripts in `bin/`; `mutate_once.py` in the clone `mut`. origin/main moved from 2cb78365 to f5b1885c; `forge/hooks` and `test_hooks.py` are equal in both.

Not verified: CI. `git ls-remote origin w/t-11087RIL` is empty, so no ratchet run exists; `ci.py --local` was not re-run.
