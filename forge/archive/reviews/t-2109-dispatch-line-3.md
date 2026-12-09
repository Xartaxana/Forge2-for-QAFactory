verdict: fit_with_fixes

# t-2109 critic verdict, round 3: dispatch-line hook (W-210)

reviewed: a67b173..4566e27 (forge/hooks/dispatch_line.py, forge/tests/test_dispatch_line.py, forge/specs/20261126-forge2-light-factory-spec-part6.md), judged against G1, G2, G3 and T1 of t-2109-dispatch-line-2.md and against defects the commit introduced
blocking findings: 0

## Status lines

- G1: fixed. `ROLES = load_roles()` no longer runs at module load. plan() loads the table under `try/except Exception` and returns a note, which body passes to tell(). I re-ran my round-2 probe on a fresh scratch byte copy with `def (` appended to dispatch.py: `exit=0`, one additionalContext object reading "dispatch line NOT written: dispatch_line: role table not loadable (forge/tools/dispatch.py): SyntaxError(...)", and no traceback. The copy was restored and its sha256 matched (df2083a8fb114427). The row `test_unloadable_role_table_is_said_not_raised` covers both a broken file and an absent one.
  On the `from hio import io` import that stays at load time: acceptable. hio/_io is where the guard and the journal writer live, the base of every hook in the family (budget.py loads it the same way). A hook cannot catch a failure of the module that provides its own guard without copying the guard. That is a hook-family property, not a residual of this node.
- G2: fixed. A dict `agentId` is taken only on `HEX.fullmatch`; otherwise the code falls through to `content`. The rows "a1\nevent" and "x node: evil" write no line and tell the Lead. Fall-through probes:
  - non-hex key, content string "report: Async agent launched successfully. agentId: dead (internal ID x": no line, told (the `\A` anchor holds against quoted text);
  - non-hex key, content block whose text starts with the real launch message: handle `beef`. This is the measured harness carrier, not a quote, so it is correct.
  - uppercase hex `ABCdef` is accepted; the text path has the same alphabet, so this is consistent.
- G3: fixed. `git diff --numstat` shows 1 line changed in spec part6, the F117 integration paragraph. The new sentence agrees with D-4: no dispatch on a failed launch, and the prepared owns stay held until a relaunch or a tooling reject. It points to D-4 by its carrier.
- T1: fixed. There is one edge table, `test_edge_table`, with three outcome branches (line, told, silent). Every row present at a67b173 is still in the table: the 4 line or no-line rows, the 4 told rows, the 2 ignored rows, and the role row (now one case, `dispatch_roles()[-1]`, read by path with no sys.path change). No assert is weaker: the two F6 rows used to assert only "no journal line" and now also assert the told note; the line rows now also assert empty stdout. The run gives 18 passed in 3.66 s, with 18 tests in total.
  The builder's count of "12 rows" is wrong: the table has 13 rows. 13 + 2 + 3 = 18 matches the run, so this is a counting slip in the report, not a defect.

## Findings

N1 -- not blocking -- forge/tests/test_dispatch_line.py::test_unloadable_role_table_is_said_not_raised. The new parametrize (`"def ("`, `None`) is a second parametrized table in a new file, and it builds a second world (a copytree of hooks/). Both cases reach the same `except Exception` branch, so the absent case adds no killing power over the broken one. Smallest fix: drop the parametrize and keep the broken-file case only. The separate world is legitimate, because the hook resolves dispatch.py next to its own file, not under `--root`.

No other defect introduced: load_roles runs once per launch, only after a task id is found. dispatch.py has only stdlib imports at module level and calls no main at import, so loading it per launch has no side effect.

## Gate lines

- tests (Q5): fit_with_fixes -- N1. The expected values come from the dispatch edges and the measured launch shapes. No duplicate row. The run is inside the 10 s budget.
- one road (Q12): fit, unchanged since round 2. The journal is reached only through HIO.journal -> journal.py.
- DUPLICATION AND CONSISTENCY: none found, by grep `spec_from_file_location` over forge/hooks and forge/tools. The hits are dispatch.py::caps_line and dispatch_line.py::load_roles (the same pattern, now both guarded); dispatch_line.py is the positive control.
- CODE QUALITY: none found. plan() stays under 60 lines and 3 nesting levels, and no result goes unread.
- VARIETY: fit. An unloadable role table is now said to the Lead.
- probe: none -- forge 2 has no mutation runner with `--root` (tool: none yet). The input probes ran on a scratch byte copy only.

## Trail

- `git status --porcelain` (worktree): only untracked __pycache__ dirs. Tip 4566e27.
- `git diff a67b173..4566e27` (3 files); `--numstat` on spec part6: `1 1`.
- `python -B -m pytest forge/tests/test_dispatch_line.py -q -p no:cacheprovider`: `18 passed in 3.66s`.
- Scratch copy c2109b of forge/hooks and forge/tools: the 4 probes above. The journal tail shows lines only for `handle:beef` and `handle:ABCdef`.
