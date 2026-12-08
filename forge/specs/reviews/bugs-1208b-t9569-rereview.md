# Re-review t-9582: t-9569 fix diff 0698c6e..7b92fdf against bugs-1208b F1 F3 F4 F5 F6 F7 (verdict t-9575)

t-9569 fix diff: fit_with_fixes -- 0 blocking; R1, R2 fix before merge (test rows); R3 the Lead's call
F1 (forced cut survives a resume): fit_with_fixes -- the code is right (traced, row 4 green); its producer half has no killing row (R2)
F3 (one path_form): fit -- moved byte-identical into _io.py, `path_form = HIO.path_form` in foreign_write, budget.norm is the prescribed one-liner; relative stays relative with empty or None cwd
F4 (nt whole-case fold): fit -- `out.lower() if os.name == "nt" else out`, a row each way (posix `rep.md` != `REP.md`, nt ==)
F5 (rows moved into test_hooks.py): fit_with_fixes -- moved onto call_wall/fx/hung/hung_world/wrap, dead block gone from test_budgets.py; one assert lost in the move (R1)
F6 (dead clause): fit -- `and st["t0"] is not None` gone; begin() stamps t0 on the first call before resumed runs
F7 (hung? line names the door): fit -- the line ends `... ends its command with '# forge-long-run' and shows as long run: until 14400 s`; the printed number is `4 * lim["hung_after_s"]`, the same expression hung_lines filters on; row 5 checks it
tests (Q5): fit_with_fixes -- R1 (killing power lost in the move), R2 (new producer with no row); no duplicate row: the dropped `other.md -> 2` assert is still checked by test_hooks.py::test_budget_cut_passes_only_three_moves `("Write", {"file_path": "other.md"}, 2)`
duplication and consistency: fit -- none found: grepped `def path_form|def norm|normpath|normcase` over forge/hooks and forge/tools: one path_form (forge/hooks/_io.py); foreign_write.norm and budget.norm are case-policy wrappers over it; the rest are os.path uses on other inputs (dispatch.py related is F7's analog, dropped by the Lead)
code quality: fit -- none found: no function over 60 lines or 3 nesting levels added; resumed() and own_line() stay short; the long docstring line of resumed (203 chars) is style only
one road: fit -- no language, project or case branch added; the `os.name == "nt"` branch is the host OS, the old normcase reach restored, read the same way on every project
factory node: n/a -- forge/hooks and forge/tests only, no factory/ path
variety: fit -- a state without last_at keeps the clock (gap 0); a lost state becomes a cut with cut_forced; no unknown value is passed silently
architecture: fit -- the commit names no AR-n; the diff adds one `said` mark: producer evaluate(), reader resumed(), both budget.py; state_of() accepts it (said is a list of str); clear_marks (the other said writer, main sessions only) never touches it; no new store, form or seam
class completeness: siblings walked -- forced-cut causes: cause_of() returns only LOST or TAMPERED, both reach the cut_forced append; a shell naming logs/budget/ is a per-call refuse (no cut, no mark, correct); judge() cuts (tokens, wall) are re-derived each call, so lifting them on a resume is right; path normalisers: see duplication line; none left
ratchets / CI: not read -- w/t-9569 at 7b92fdf is not pushed (`git branch -r --contains 7b92fdf` empty, `gh run list --commit 7b92fdf` empty); the batch canon reads CI after the push
probe: none -- no runner with `--root` in forge 2 (tool: none yet); R2's surviving mutant is shown by trace instead
mechanical layer: DoD rerun by me green (427 passed); the builder's red-before tails for the 3 new rows were not attached verbatim (request); by trace each is red at 0698c6e (Spot-checks 4)

## Findings

**R1 (F5 residual, tests, fix before merge, not blocking) killing power lost in the move.** forge/tests/test_hooks.py, test_resume_restarts_clock. The old row in test_budgets.py asserted `(code, "wall clock restarted" in text, st["t0"]) == (0, True, CLK)`. The moved row checks only code and t0. A grep for `wall clock restarted` over forge/tests now finds 0 hits (positive control: `git grep -n 'wall clock restarted' 0698c6e -- forge/tests` -> test_budgets.py, 1 hit). Failure: deleting the `info.append("wall clock restarted ...")` line in budget.resumed() fails nothing now; at 0698c6e it failed row 3601. The edge says "no killing power lost in the move". Fix: `assert got[0] == code and (st["t0"] == 1e9) == (gap == 3601) and ("wall clock restarted" in got[1]) == (gap == 3601)`. call_wall returns err + info, and a cut return carries the info lines, so this holds for all four rows, the forced-cut row included.

**R2 (F1 residual, tests, fix before merge, not blocking) the cut_forced producer has no killing row.** forge/hooks/budget.py evaluate(): `if cause and "cut_forced" not in st["said"]: st["said"].append("cut_forced")`. The only row that reads the mark is test_resume_restarts_clock `(3601, ["cut", "cut_forced"], 2)`, and it seeds the mark itself. Trace of the mutant that deletes the two lines: (a) row 4 still seeds cut_forced -> resumed keeps cut -> verdict -> 2, passes; (b) test_budget_state_fail_closed makes three calls ms apart, so resumed never fires and it reads only codes and journal events, passes; (c) test_hooks.py::test_budget_cut_edges (`"cut" in json.load(open(side))["said"]`, a torn sidecar after a cut) reads `cut` only, passes. `grep -rn cut_forced forge/tests` -> 1 hit, the seed. So the half of F1 that turns a real tamper or a lost state into a mark is unguarded: input = a tamper Write, then a call after a gap over wall_stop_s -> exit 0 with the mutant, and no row sees it. Fix (one assert, no new world): in test_budget_state_fail_closed add `assert ("cut_forced" in json.load(open(root + "/logs/budget/a1.json"))["said"]) == (event == "cut")`. It covers both causes (two LOST rows, one TAMPERED row) and the refuse rows' absence.

**R3 (F3 consequence, the Lead's call, not blocking, drop-ok) budget.norm now takes on path_form's Win32 folds on posix too.** Measured: `budget.norm('/r/rep.md','') == budget.norm('/r/rep.md.','') == 'r:/rep.md'`. On a posix host a cut worker whose handoff is `/r/rep.md` may Write `/r/rep.md.` or `/r/rep.md ` (other files on Linux) and passes. Both sides fold alike, so nothing true is refused. This is what F3 prescribed, and on the owner's Windows host they are the same file. Drop-ok unless the Lead wants posix exactness (`HIO.path_form` would then need a host switch, which is the F4 kind of call).

## Seam and class notes

- foreign_write: the path_form body is byte-identical to the old one (diff of the two `def path_form ... return posixpath.normpath` blocks: no output). foreign_write keeps `import posixpath` for its 3 other uses (lines with basename/dirname). It binds `path_form` at module level after `norm`, which calls it at run time, so the order is safe. Its rows are green: test_hooks.py (427 passed with test_budgets.py) and test_irreversible.py (23 passed).
- The `os.name` branch in budget.norm also makes the drive-letter fold redundant on nt. Harmless.
- t-9570 was not re-reviewed (non-goal). The dispatch.py analog of F7 was dropped by the Lead (non-goal).

## Spot-checks

1. One path_form: `grep -rn path_form forge --include=*.py` -> one `def`, in _io.py:58. The other hits are foreign_write's alias and its callers, plus budget.py:307. Positive control: the same grep finds the alias line foreign_write.py:69.
2. Relative with empty cwd: `budget.norm('x.md', None)` -> `'x.md'`. Drive fold with a cwd: `budget.norm('C:\\R\\a.md','/w')` -> `'c:/R/a.md'` (posix, case kept past the drive).
3. The sibling forced-cut cause: cause_of (budget.py) returns LOST or TAMPERED, and its one caller is followed directly by the cut_forced append. No other cut_once caller exists except tell() (judge events, re-derived).
4. Red at 0698c6e, by trace (not run, the red-before tails being the builder's layer). F1 row: the old resumed drops `cut` whatever is in said -> verdict passes the Read -> 0 != 2. F4 nt row: the old norm has no lower() -> `rep.md` != `REP.md` -> False != True. F7 row 5: the old own_line text ends `(the Lead)` -> want absent.
5. Dropped duplicate: test_hooks.py test_budget_cut_passes_only_three_moves has the row `("Write", {"file_path": "other.md"}, 2)`. A norm that over-matches would let it pass, so it fails there.

## Trail

- Read: bugs-1208b-review.md (verdict lines, F1-F8); `git diff 0698c6e..7b92fdf` (forge/hooks, forge/tests); budget.py judge/tell/cut_once/verdict (around def judge to def verdict), begin/resumed, cause_of, hung_lines/own_line, evaluate, clear_marks; test_hooks.py fx, call_wall, the fail-closed and three-moves rows, the wrap/hung_world/hung helpers, and the moved block at the file's end.
- `git status --porcelain` -> empty (before and after). `git ls-files --eol` on the 5 files -> `i/lf w/lf` each (unchanged).
- `grep -rn cut_forced forge/tests` -> 1 hit (test_hooks.py, the seed row). `grep -rn 'wall clock restarted' forge/tests` -> 0 hits.
- `python -B -c "import budget; ..."` in forge/hooks -> `'r:/rep.md' 'r:/rep.md' 'x.md' 'c:/R/a.md' 'c:/r/a.md'`.
- `python -B -m pytest forge/tests/test_irreversible.py -q -p no:cacheprovider` -> `23 passed in 1.22s`.
- DoD, run in /home/user/wt/t-9569: `python -B -m pytest forge/tests/test_hooks.py forge/tests/test_budgets.py -q -p no:cacheprovider` -> `427 passed in 36.91s`.
