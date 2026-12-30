# Re-review of the N4 fix round (t-11336ZSB, L-705ZSB)

N4 fix diff 4b80811e6..703ba4f90: fit_with_fixes -- F1 to F6 stand as written (plus one blank line in F1's test), nothing beside them; F7 and F8 are new, neither blocks
failure_class: none (F7 is a gap in my own F1 text)
class completeness: twin `codex_hook.py` run; `project.py`, `ratchets.py`, `words.py` broken, through both hooks

- F1 fixed: `session_start.py:209`, `test_start_cloud.py:84-94`
- F2 fixed: `foreign_write.py:667-670`, `test_hooks.py:611-612`
- F3 fixed: `test_home.py:172`
- F4 fixed: `test_journal_dispatch.py:124`
- F5 fixed: `test_home.py:157`
- F6 fixed: `mechanisms.json`, 863 and 786, both equal to `grep -c .` at the head

## Findings

**F7. Not blocking. `session_start.py:209-210`: the wider `except` drops a name the start used to print.** With `ratchets.py` = `def (`: before, `session_start not checked: invalid syntax (ratchets.py, line 1)` alone; now the start stands but says only `harness ?`. Broken `project.py` and `words.py` are still named on other lines. Replace the two lines by:
```python
    except (OSError, ValueError, AttributeError, TypeError, ImportError):
        return "harness ?"
    except Exception as exc:  # the start never fails: ratchets.py, or project.py, which it imports, may not even parse
        return "harness ? (%s: %s)" % (type(exc).__name__, clip(exc))
```
Test, the last line of `test_project_lines` (red on the head, green after):
```python
    assert seen() == [w + "forge/tools/project.py: broken" for w in lost] and "\nhooks: harness ? (SyntaxError: broken); " in sst.compose(root, "resume")
```
`mechanisms.json` then says 865 for `session_start.py`.

**F8. Not blocking. `_io.py:37`:** "each caller's guard judges that" is false for `load_roots` and `project_lines`, which catch it themselves. Write: `each caller, or its guard, judges that.`

replacement texts: F7, F8 re-read; not re-read: none. F7 run in a clone: three broken tools each named; both existing `harness ?` rows green; the cap test's world with a 4,000-character fault gives 9455 of 9500.

## Edges, each by a run, old hooks against the head

- `project.py` unparsable, raising, absent; protected write: exit 0 with one line, both versions. `hook_failed`: 1 before, 0 now. Codex: budget ran 0 before, 1 now.
- Main-checkout commit and pane `owner-set`: exit 2 in all seven states (one sound), both versions; judged before `load_roots`.
- `ratchets.py` or `words.py` broken: a protected write is still refused.
- Unchanged: a `project.py` calling `sys.exit(3)` ends both hooks silently with 3. No fix asked.

## Verdict lines

- Q1, Q2 spec and silent points: fit_with_fixes -- F7
- Q4 class: fit -- F2's twin runs
- Q5 tests: fit -- the four rows guard their fixes
- Q6 duplication: none found: `project_keys` callers grepped (four)
- Q7 quality: fit_with_fixes -- F8
- Q3, Q8, Q9, Q11, Q12: fit
- Q10, VARIETY: fit -- nothing new stops a stage
- otherwise: fit_with_fixes -- tried a broken `ratchets.py` (F7)

## Trail

- Head, four changed tests: 22 passed, 1 failed (`test_cloud_start_script`, the known red).
- Old hook text, new tests: 11 failed; `SyntaxError: broken` (F1), `ZeroDivisionError` in all ten rows (F2).
- `mutate_once.py`: `tail = ""` killed (F3); note before the verdict killed (F4).
- Not seen: CI.
- Scratch `t-11336ZSB-1`: `run.py`, `f7.py`, clones `head`, `old`, `f7`. Reviewed worktree: clean, head unchanged.
