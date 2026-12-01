# t-2140 critic re-review 2: fix rounds b2c4a63 (F1-F6) and e772c4a (sibling git_hooks_text via _io.main_checkout), over ffdb9dd

_io.main_checkout / journal_root / journal + session_start.git_hooks_text: blocker -- main_checkout's "never a guess (AR-27)" holds only for the linked judgment; the PATH it returns is unverified on three measured inputs, and git_hooks_text regresses from `? (git exit 128)` to a false `hooksPath unset` on a root with no repository (N1). failure_class: spec (d-2140d prescribed "linked -> dirname of the common dir if <main> exists, main -> root")
F1 (linked only by journal.linked_worktree; separate-git-dir row): fit_with_fixes -- routing asks journal.linked_worktree only (lazy import, except -> None -> root as given); the separate-git-dir main checkout keeps its line (measured, row green); but the journal [sep] row has no killing power over the linked judgment: M1 survived it (N2)
F2 (relay of `worktree not judged:`): fit -- relayed on stderr on exit 0 as `journal: worktree not judged: ...`; row [wt-True-wt-True] asserts it; M2 killed that row
F3 (timeout source): fit -- `wait or DEFAULTS["git_timeout_s"]`; git_hooks_text passes GIT_WAIT_S (limits.json override kept at start); other hooks read DEFAULTS as before
F4 (AR keys): fit_with_fixes -- b2c4a63 names AR-14, AR-27, L-50; e772c4a names AR-27, L-50 but its door cites AR-28 too ("never a zero", git_hooks_text docstring) and N1 E1 prints `0 files`: name AR-28 in the N1 commit (not blocking)
F5 (split asserts): fit -- one assert for where the line is (the list of places == [line_in]), one for the stderr line
F6 (non-path root): fit -- `journal(None|5, ...) == "no root"`, row test_journal_root_not_a_path; the check stands before journal_root
sibling git_hooks_text: blocker -- separate-git-dir MAIN checkout fixed (row green, M1 killed it); `? (why)` on None has no row (M3 survived, N3); the linked-of-separate-git-dir and no-repo inputs give a guessed path (N1); spent() at the top keeps the budget (row test_session_start_f2_git_failure_is_unknown, `? (not collected: start budget)`, green)
linked_kind vs main_checkout (two forms of one rule?): fit -- no: both delegate the judgment to journal.linked_worktree (session_start.py linked_kind; _io.py main_checkout); they differ only in wrapper (spent() gate vs lazy import with except). Note: a startup now runs linked_worktree three times (linked_line, can_sweep, git_hooks_text), by reading; each within spent()
tests: fit_with_fixes -- 4-row table + 2 rows + 1 row, one world each; M1 and M2 killed, M3 survived (N3); the journal [sep] row kills none of the three (N2); no duplicate row (grep `separate-git-dir` over test_hooks.py: 4 hits -- an unrelated foreign_write row, a comment, and the two init calls, one per door)
DUPLICATION AND CONSISTENCY: fit_with_fixes -- main_checkout's lazy import (_io.py:209-212) copies is_main_checkout's (_io.py:26-29) (N5); the git runner and the linked rule are journal.py's (reused); none other found: `git-common-dir|dirname(common` over forge/hooks -> _io.py main_checkout and session_start.py take_sweep_lock (by design, d-2140d)
CODE QUALITY: blocker -- journal() nesting rose from 3 to 5 (_io.py:238-259) (N4); main_checkout 20 lines, nesting 2
one road: fit -- no language, project or case reaches the mechanism; added lines matching `python|pytest|node|java|ruby` -> 2, both `@pytest.mark.parametrize` (positive control: `main_checkout` over the diff -> 5)
VARIETY: blocker -- on an unknown PATH (no repository; a separate git dir whose parent is not the checkout) main_checkout returns a path, not (None, why): a silent default, told as `hooksPath unset` / `0 files` (N1); stops no stage by itself, blocking here with N1 because the round's own contract is AR-27
architecture: AR-14 (E2 below writes the line into another checkout's journal), AR-27, AR-28 touched
ratchets: none raised; forge_code is the owner's (L-31)
hygiene: CRLF kept -- head blobs every line CR: _io.py 290/290, session_start.py 809/809, test_hooks.py 1393/1393
class completeness: axes walked -- the main path for each linked_worktree answer (main top, main subdir, no repository, linked of a plain main, linked of a separate-git-dir main, separate git dir inside another checkout), both users (journal_root, git_hooks_text), the budget gate, the relay; take_sweep_lock out (git common dir by design)
probe: 3 runs of 3 on the byte copy scratchpad/t-2140-r2-1 (`git archive e772c4a`), scratch runner scratchpad/t-2140-r2-tools/probe.py (forge 2 has no runner with `--root`; the dispatch allows byte copies); M1 killed, M2 killed, M3 survived

## Findings

N1 -- blocks -- forge/hooks/_io.py:203-221 (main_checkout). The docstring says "unknown ... -> None and why, never a guess (AR-27)"; the body checks only `os.path.isdir(main)` for linked and returns root as given for every `main` answer, which linked_worktree also gives for "root is in no repository". Measured (scratchpad/t-2140-r2-tools/edges.py on the head copy; base ffdb9dd copy t-2140-r2-3):
- E1, a linked worktree of a `--separate-git-dir` main checkout: main_checkout -> `('...\e1', '')`, the git dir's parent, no checkout; git_hooks_text -> `hooksPath unset, 0 files, tracked ? (git exit 128)` ("unset" and a zero, both false); journal: line lost with journal.py's linked door (tolerable).
- E2, the separate git dir inside another forge checkout `host`: main_checkout -> `host`; journal_root -> host; `journal why: None`, the line written in `host/logs/journal/s1.jsonl` (another checkout's store, AR-14); git_hooks_text reads host's hooks: `0 of 2 tracked executable (1 untracked)`.
- E3, a root with no repository holding forge/hooks/git: base `? (git exit 128)`, head `hooksPath unset, 1 files, tracked ? (git exit 128)` -- a regression at the start block (a forge tree extracted without .git reaches it).
- E4, a subdirectory root (argv `--root` only): base `hooksPath ok, 0 of 1 tracked executable`, head `hooksPath wrong: forge/hooks/git, 0 of 0 tracked executable`.
`git worktree list` block 0 also names the git dir in E1/E2 (measured), so git has no direct answer: verify instead. Smallest fix (in _io.py): `main` -> `journal.git_text(root, ["rev-parse", "--show-toplevel"], wait)`, its failure -> (None, why) (journal_root keeps root on None, so the journal is unchanged for temp roots); `linked` -> keep the dirname candidate only when `git_text(candidate, ["rev-parse", "--path-format=absolute", "--git-dir"])` equals the common dir (realpath, normcase), else (None, "main checkout not found: <common> is not under a checkout"). Rows: git_hooks_text on a no-repo root -> starts with `? (`; journal and git_hooks_text from E2 -> no line in host, `? (`. Name AR-28 in the commit (F4).

N2 -- fix in this round -- forge/tests/test_hooks.py test_journal_from_linked_worktree, row [sep-False-sep-False]. M1 (`if kind != "linked":` -> `if kind == "unknown":`, i.e. the linked judgment dropped) left this row green: in its world the git dir's parent (tmp_path) holds no forge/tools/journal.py, so journal_root's isfile guard masks the mutant. Smallest fix: `--separate-git-dir` into `main + "/sg.git"` (its parent then holds journal.py); after N1 re-probe, and keep the row only if it kills a guard the git_hooks row does not, else cut it (weakest first).

N3 -- fix in this round -- forge/hooks/session_start.py git_hooks_text `if main is None: return "? (%s)" % why` has no row: M3 (that return -> `main = root`) survived all 21 rows. N1's no-repo row kills it; no separate row needed.

N4 -- fix before merge -- forge/hooks/_io.py:238-259 (journal): nesting went from 3 (else/try/if at ffdb9dd) to 5 (else/else/try/for/if). Smallest fix: keep the base's flat chain -- `root = journal_root(root) if isinstance(root, (str, os.PathLike)) else None` before it, `elif not os.path.isfile(jp)` as a branch of the same chain, the relay loop after the try at one level.

N5 -- fix before merge -- forge/hooks/_io.py:209-212 copy the three lines of is_main_checkout (_io.py:26-29: tools path, sys.path insert, import). Smallest fix: one helper returning the journal module; is_main_checkout keeps its raise (G1), main_checkout its except.

## Seam and class notes
- journal_root's wait is DEFAULTS, not limits.json (apply_limits rebinds session_start's globals only); same as before for every hook but session_start. Not a finding.
- N1's fix adds one git call for the main answer inside the start budget; spent() at git_hooks_text's top still caps it.

## Spot-checks
- Builder: "a --separate-git-dir checkout keeps its line" -- reproduced (row green; E-runs). "both users share one path derivation" -- true, and N1 is in that one derivation.
- "budget kept": the budget row passes at head (DoD run) and asserted the same text at ffdb9dd (test_hooks.py there).
- Negative "no second form of the linked rule": `linked_worktree(` over forge/hooks -> 3 hits: _io.py is_main_checkout, _io.py main_checkout, session_start.py linked_kind, all calling journal's (positive control: the same grep over forge/tools/journal.py -> its def and linked()).

## Trail
- Read: dispatches d-2140e, d-2140b, d-2140d; review t-2140-hook-journal-root; `git diff ffdb9dd e772c4a`; commit messages b2c4a63, e772c4a; _io.py 15-45 and 200-262; journal.py 185-235; session_start.py 115-130, 218-262, 530-545, 675-725; test_hooks.py 61-110, 453-478, 640-772.
- DoD re-run in the worktree: `python -B -m pytest forge/tests/test_hooks.py -q -k 'journal or git_hooks' -p no:cacheprovider` -> `21 passed, 243 deselected in 11.74s`; `git status --porcelain` empty before and after.
- Control in the byte copy: same command -> `21 passed, 243 deselected in 12.29s`; old texts found once each (CRLF-aware) before probing.
- M1: `FAILED forge/tests/test_hooks.py::test_session_start_git_hooks_separate_git_dir`, `1 failed, 20 passed`, sha256 76ba1beb1d71e599 before and after, `outcome: killed`.
- M2 (`if x.startswith("worktree not judged:"):` -> `if False:`): `FAILED ...::test_journal_from_linked_worktree[wt-True-wt-True]`, `1 failed, 20 passed`, sha256 76ba1beb1d71e599 both, `outcome: killed`.
- M3: `21 passed, 243 deselected`, sha256 afb461907afd04bf both, `outcome: survived`.
- Edge runs: edges.py (E1, E2, E3-subdir) on t-2140-r2-1 with repos in t-2140-r2-2; the no-repo and subdir comparison on t-2140-r2-3 (ffdb9dd) vs t-2140-r2-1 with fixtures in t-2140-r2-4; outputs quoted in N1.
- EOL: `git show e772c4a:<file> | grep -c $'\r$'` vs `wc -l`, numbers above.
