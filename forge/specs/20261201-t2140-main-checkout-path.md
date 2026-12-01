# t-2140 spec: `_io.main_checkout` -- the main checkout's path, proven (review-2 N1-N5)

designer: t-2140 d-2140f; base w/t-2140 2523046. Builder manifest (proposed): owns `forge/hooks/_io.py`, `forge/hooks/session_start.py` (F2 sites only; git_hooks_text unchanged), `forge/tests/test_hooks.py`; test: `python -B -m pytest forge/tests/test_hooks.py -q -k "journal or git_hooks or main_checkout_path" -p no:cacheprovider`.

## 1. Frame
- Goal: one answer to "which checkout's `logs/journal` and `forge/hooks/git` does a hook use", never a guessed path (AR-27), never another checkout's journal (AR-14), never a false zero or `unset` (AR-28). B14 rule 4: single-writer tools write only in the main checkout; the linked judgment stays journal.linked_worktree's (L-50); journal.py's linked-worktree refusal stays.
- variety: none -- a forge-side hook helper; no language, project or stage reaches it (as part5 B14: forge-side).
- factory/: not touched; no RULES.md invariant.
- Direction of error: on any doubt main_checkout answers (None, why); journal_root then keeps root and journal.py's own door decides and tells (linked -> refused with its door; unknown -> written on, `journal: worktree not judged:` relayed); git_hooks_text prints `? (<why>)`. Adversarial inputs: rows 5, 6, 7, 8.
- Checks: the path proof (row 4-6, 11) -- owner data (code), class xref; journal routing (rows 6, 7) -- data, safety; git_hooks_text's `?` -- data, presence (advice).

## 2. Contract
`main_checkout(root, wait=None) -> (path, "") | (None, why)`; wait = `wait or DEFAULTS["git_timeout_s"]`, per git call. Never raises.
1. root not a non-empty str/PathLike -> (None, "no root") (an empty string would make `git -C ""` judge the process cwd: F-e).
2. `jr = tool_module("journal")` inside `try/except Exception` -> (None, "main checkout not judged: %r") (G1).
3. `kind, why = jr.linked_worktree(root, wait)`; `unknown` -> (None, why).
4. candidate: `main` -> root; `linked` -> dirname of `jr.git_text(root, ["rev-parse","--path-format=absolute","--git-common-dir"], wait)` (failure -> (None, why)).
5. Proof, one call: `jr.git_text(candidate, ["rev-parse","--path-format=absolute","--git-dir","--show-toplevel"], wait)`. Failure -> (None, why). For `linked`, the candidate is kept only when its git dir equals the common dir (`normcase(realpath)` both, linked_worktree's form), else (None, "main checkout not found: <common> is not under a checkout"). The answer is the proof's `--show-toplevel`, normpath'd. A `main` root in no repository fails here (git's line), so no second NO_REPO test.
- How a linked tree's main is found: the common dir's parent is only a candidate (`git worktree list` block 0 names the git dir, not the checkout, on rows 5-6: F-c); it is proven by its own `--git-dir` (critic's proposal) AND a work tree (`--show-toplevel`; a bare repo named `x/.git` passes the first test alone: F-b).
- journal_root(root): see F1 (rec: main if it holds `forge/tools/journal.py` and root does not hold its own or root is linked; else root). None -> root.
- git_hooks_text: None -> `? (<why>)` (code as is; only rows change).
- N5, the one lazy-import helper: `tool_module(name)` in _io.py -- `forge/tools` beside this file on sys.path once, `importlib.import_module(name)`, raises. is_main_checkout calls it with no except (its G1 raise kept); main_checkout inside its except. Scope beyond _io: F2.
- N4, the flat journal() chain: `root = journal_root(root) if <path type, non-empty> else None`; then one if/elif chain: no root / no session id / `<jp> absent` / else run; `try: r = subprocess.run(...)` `except (OSError, SubprocessError) as exc: r, why = None, str(exc)`; after the chain at one level: the returncode why and the `worktree not judged:` relay loop. Nesting at most 3 (base ffdb9dd form).

## 3. Edge table (each row: one world, one test row)
| # | root (input) | main_checkout | journal line | git_hooks_text | invariant |
|---|---|---|---|---|---|
| 1 | main checkout top | (top, '') | in top | as now | main reads itself |
| 2 | subdirectory of main | (top, '') | in top (sub holds no journal.py) | `hooksPath ok, ...` (base text, E4) | answer = show-toplevel, not root |
| 3 | `--separate-git-dir` main, git dir in `m/sg.git` (N2 world) | (sep, '') | in sep, none in m | `hooksPath ok, ...` | the git dir's parent is never the checkout |
| 4 | linked worktree of a normal main | (main, '') | in main only | reads main's files (row f3_f4_f6) | proof passes: candidate's git dir == common |
| 5 | linked worktree of a separate-git-dir main (E1) | (None, `main checkout not found: ...`) | none in the git dir's parent; journal.py's linked door told | `? (main checkout not found: ...)` | no `unset`, no `0 files` (AR-28) |
| 6 | linked worktree whose separate git dir lies inside another forge checkout `host` (E2) | (None, ...) | none in host; linked door told | `? (` | AR-14: never another checkout's journal |
| 7 | plain folder with its own forge tree, no `.git`, inside `host` | (host, '') -- git's truth | per F1: rec in the folder; (a) in host | host's hooks (git's truth) | AR-14 by F1 |
| 8 | no repository, holds forge/hooks/git (E3) | (None, git's line) | in root (journal.py judges main) | starts `? (`, no `unset` | the base `?` regression fixed |
| 9 | git absent (PATH=""); timeout is the same branch (git_text except) | (None, cause) | in root, `journal: worktree not judged:` on stderr | `? (` | AR-27: unknown told |
| 10 | broken journal.py (tool_module raises) | (None, `main checkout not judged: ...`); is_main_checkout raises | journal.py's own failure told | `? (main checkout not judged:` | G1 |
| 11 | bare repo `b.git`, and a linked worktree of it | (None, ...) both | bare: `<jp> absent`; worktree: linked door | `? (` | a bare repo has no checkout |
| 12 | submodule `sup/mod` | (mod, '') | in mod, none in sup | mod's hooksPath | a submodule is its own checkout |
| 13 | root None, 5, "" | (None, "no root") | `journal(...) == "no root"` | n/a | F6 class, `""` added |

test: `test_main_checkout_path[<row>]` in test_hooks.py, rows ordered 6, 8, 5, 3, 2, 7, 12, 11, 10, 9, 13, 1, 4 (strongest first); each asserts main_checkout's answer (path or why prefix), the places holding the line (== expected) and git_hooks_text's prefix. No duplicates: row 3 replaces test_journal_from_linked_worktree[sep] and test_session_start_git_hooks_separate_git_dir; rows 4, 9 stay in test_journal_from_linked_worktree; row 13 extends test_journal_root_not_a_path. Asserting main_checkout directly kills M1 (linked judgment dropped) on row 3 and M3 (`None -> main = root`) on row 8.

## 4. Readers
Lead's line: `grep -rn 'main_checkout\|journal_root\|git_hooks_text' forge` -> Lead: _io.py, session_start.py, test_hooks.py. Measured here (Grep, case-insensitive, same pattern, specs excluded): 25 hits in 5 files -- _io.py 8, session_start.py 3, test_hooks.py 12, foreign_write.py 1, git/pre-push 1. The two extra are `is_main_checkout` (substring).
- _io.main_checkout: session_start.git_hooks_text -- unchanged code; answers change on rows 2, 5, 6, 8 (this stream). _io.journal_root -- changes here.
- _io.journal_root: _io.journal only -- changes here.
- _io.journal: 12 call sites (`(HIO|io)\.journal\(|^\s+journal\(` over forge/hooks: budget.py 4, foreign_write.py 3, dispatch_line.py, pre_compact.py, session_start.py, _io.py 2) -- unchanged; contract kept; lines move only on rows 2, 6, 7.
- _io.is_main_checkout: foreign_write.py, git/pre-push -- unchanged (contract and G1 raise kept; body uses tool_module).
- test_hooks.py: changes here (rows above); `hooksPath unset` pins at test_hooks.py (parametrize row and f2 row) -- unchanged, both roots are repositories.
- forge/specs (10 review files) -- prose, unchanged.
Blind spots: the pattern over forge/tools 0, factory/ 0, .claude/ 0 (controls: `critic` over .claude 23 in 5 files; `linked_worktree` over forge/tools 4). Transitive: git_hooks_text -> hooks_text -> compose (start text; rows 2, 5, 6, 8). Built name: _io loads by path through hio.py as HIO; `getattr(HIO` 0. Pinned value: why `main checkout not found: ` (1 hit, _io.py) changes here. Short stem: test_main_checkout_* rows are foreign_write's rule, unchanged. Stale base: estimate -- `git -C C:/QAFactory/forge2-wt/t-2140 merge-base --is-ancestor origin/main HEAD`.

## 5. Forks (questions)
- F1 (row 7, kind `main` below another top): (a) journal_root routes to main_checkout's path whenever it holds journal.py -- one rule; a folder with its own forge tree and no `.git` inside a forge checkout writes the host's journal (AR-14 breach on that input); (b) journal_root keeps root when root holds its own `forge/tools/journal.py` and is not linked; needs the kind: a private core `checkout_of(root, wait) -> (kind, path, why)`, main_checkout = its last two (no second git call, no second judgment). Rec (b): AR-14 on every input; cost one private function. Subdir routing (row 2) holds under both.
- F2 (N5 class): (a) tool_module serves _io's two sites only; (b) also session_start's four (`dirty_text`, `checklist` import snapshot; `compose` imports journal; the bare insert in run), each keeping its own except. Rec (b) (Fix the class; session_start.py is already in the round), cost ~6 lines.

## 6. Small choices closed
- wait is per git call, as git_text does; the worst case for a linked root is 3 calls x wait, inside spent()'s gate at git_hooks_text's top (critic seam note).
- the why on no repository is git_text's (git's stderr line), not `git exit 128`; the invariant held is the `?`.
- linked worktree of a submodule and a bare repo named `.git`: (None, why) by the same proof; no own row.
- the returned path is `normpath` of git's `--show-toplevel`.

## 7. Facts and trail
- F-a measured by the Lead (git 2.56.0.windows.2, scratchpad/t-2140-facts): `git -C <empty temp dir> rev-parse --show-toplevel` -> exit 128 `fatal: not a git repository (or any of the parent directories): .git`.
- F-b measured by the Lead: `git init -q --bare b.git` then `git -C b.git rev-parse --path-format=absolute --git-dir --show-toplevel` -> exit 128 `fatal: this operation must be run in a work tree`, AND stdout still carries the git dir line; same for a bare clone at `x/.git` run as `git -C x ...`. So the proof judges by the exit code, never by parsing stdout alone.
- F-c measured by the critic (review-2 N1; scratchpad/t-2140-r2-2): `git worktree list` block 0 names the git dir on E1/E2; E1-E4 outputs quoted there.
- F-e measured by the Lead: `git -C "" rev-parse --show-toplevel` run from the main checkout -> `C:/QAFactory/forge2-repo` (the process cwd's checkout).
- Forks decided by the Lead (technical, recommended option): F1 (b), F2 (b).
- Brief contradictions: Lead's readers count 3 files vs 5 measured (is_main_checkout substring); the brief's `git exit 128` text vs git_text's why (closed in section 6); the critic's proof alone passes a bare `x/.git` (section 2 step 5 adds `--show-toplevel`).
- Read: d-2140f; both reviews; _io.py, journal.py linked_worktree/git_text, session_start.py git_hooks_text/linked_kind/lazy imports, test_hooks.py journal and git_hooks rows, part5 B14 rules 1, 4.
- Grep: readers (above); `.journal(` callers; `sys.path.insert|import journal` over forge/hooks; Glob `*/forge/tools/journal.py`: forge2-wt 12 sibling worktrees, none nested in the main checkout; forge2-repo 1.
