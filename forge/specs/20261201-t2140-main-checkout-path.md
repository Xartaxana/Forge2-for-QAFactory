# t-2140 spec: `_io.main_checkout` -- the main checkout's path, proven (review-2 N1-N5)

designer: t-2140 d-2140f; base w/t-2140 2523046. Builder manifest (proposed): owns `forge/hooks/_io.py`, `forge/hooks/session_start.py` (F2 sites only; git_hooks_text unchanged), `forge/tests/test_hooks.py`; test: `python -B -m pytest forge/tests/test_hooks.py -q -k "journal or git_hooks or main_checkout_path" -p no:cacheprovider`.

## 1. Frame
- Goal: one derivation for "which checkout's `logs/journal` and `forge/hooks/git` does a hook use" -- the hooks follow git's top, the journal the forge tree the root holds (F1 (b), row 7) -- never a guessed path (AR-27), never another checkout's journal (AR-14), never a false zero or `unset` (AR-28). B14 rule 4: single-writer tools write only in the main checkout; the linked judgment stays journal.linked_worktree's (L-50); journal.py's linked-worktree refusal stays.
- variety: none -- a forge-side hook helper; no language, project or stage reaches it (as part5 B14: forge-side).
- factory/: not touched; no RULES.md invariant.
- Direction of error: on any doubt main_checkout answers (None, why); journal_root then keeps root and journal.py's own door decides and tells (linked -> refused with its door; unknown -> written on, `journal: worktree not judged:` relayed); git_hooks_text prints `? (<why>)`. Adversarial inputs: rows 5, 6, 7, 8.
- Checks: the path proof (row 4-6, 11) -- owner data (code), class xref; journal routing (rows 6, 7) -- data, safety; git_hooks_text's `?` -- data, presence (advice).

## 2. Contract
Core (F1 (b)): private `checkout_of(root, wait=None) -> (kind, path, why)`, kind from journal.linked_worktree or None on steps 1-2; `main_checkout(root, wait=None) -> (path, "") | (None, why)` is its last two. One git judgment, no second call. wait = `wait or DEFAULTS["git_timeout_s"]`, per git call. Never raises.
1. root not a non-empty str holding no NUL (a PathLike is taken through os.fspath and must give such a str; bytes, None, numbers, NUL -> no) -> (None, "no root") (t-2141 review N1: a NUL raised ValueError, a bytes PathLike TypeError) (an empty string would make `git -C ""` judge the process cwd: F-e).
2. `jr = tool_module("journal")` inside `try/except Exception` -> (None, "main checkout not judged: %r") (G1).
3. `kind, why = jr.linked_worktree(root, wait)`; `unknown` -> (None, why).
4. candidate: `main` -> root; `linked` -> dirname of `jr.git_text(root, ["rev-parse","--path-format=absolute","--git-common-dir"], wait)` (failure -> (None, why)).
5. Proof, one call: `jr.git_text(candidate, ["rev-parse","--path-format=absolute","--git-dir","--show-toplevel"], wait)`. Failure on a `main` root -> (None, git's line); on a `linked` root -> (None, "main checkout not found: <common>: <git's line>") (one text for rows 5, 6 and 11-linked; decided by the Lead on plan review G1). Judged by the exit code, never by stdout alone (F-b). Success shape: stdout of exactly 2 lines, else (None, "git answered n lines, not 2") (linked_worktree's form). For `linked`, the candidate is kept only when its git dir equals the common dir (`normcase(realpath)` both, linked_worktree's form), else (None, "main checkout not found: <common> is not under a checkout"). The answer is the proof's `--show-toplevel`, normpath'd. A `main` root in no repository fails here (git's line), so no second NO_REPO test.
- How a linked tree's main is found: the common dir's parent is only a candidate (`git worktree list` block 0 names the git dir, not the checkout, on rows 5-6: F-c); it is proven by its own `--git-dir` (critic's proposal) AND a work tree (`--show-toplevel`; a bare repo named `x/.git` passes the first test alone: F-b).
- journal_root(root) (F1 (b)): main if main holds `forge/tools/journal.py` and (root holds none or root is linked); else root. None -> root.
- git_hooks_text: None -> `? (<why>)` (code as is; only rows change).
- N5, the one lazy-import helper: `tool_module(name)` in _io.py -- `forge/tools` beside this file on sys.path once, `importlib.import_module(name)`, raises. is_main_checkout calls it with no except (its G1 raise kept); main_checkout inside its except. Scope beyond _io: F2.
- N4, the flat journal() chain: `root = journal_root(root) if path_given(root) else None` (path_given = step 1's predicate); then one if/elif chain: no root / no session id / `<jp> absent` / else run; `try: r = subprocess.run(...)` `except (OSError, SubprocessError) as exc: r, why = None, str(exc)`; after the chain at one level: the returncode why and the `worktree not judged:` relay loop. Nesting at most 3 (base ffdb9dd form).

## 3. Edge table (each row: one world, one test row)
| # | root (input) | main_checkout | journal line | git_hooks_text | invariant |
|---|---|---|---|---|---|
| 1 | main checkout top | (top, '') | in top | as now | main reads itself |
| 2 | subdirectory of main | (top, '') | in top (sub holds no journal.py) | `hooksPath ok, ...` (base text, E4) | answer = show-toplevel, not root |
| 3 | `--separate-git-dir` main `m`, git dir in `h/sg.git`, `h` holds `forge/tools/journal.py` and is in no repository (G2) | (m, '') | in m, none in h | `hooksPath ok, ...` | the git dir's parent is never the checkout |
| 4 | linked worktree of a separate-git-dir main `m` whose git dir is `m/sg.git` (inside the checkout; row 3 moved its git dir to `h/sg.git` by G2) | (m, '') | in m only | reads m's files | proof passes through the gitfile: candidate's git dir == common (p1) |
| 5 | linked worktree of a separate-git-dir main, git dir in `e/sg.git`, `e` in no repository and holding `forge/tools/journal.py` (so the row has power over the dirname form) (E1) | (None, `main checkout not found: <common>: fatal: not a git repository ...`) | none in e; journal.py's linked door told | `? (main checkout not found: ...)` | no `unset`, no `0 files` (AR-28) |
| 6 | linked worktree whose separate git dir lies inside another forge checkout `host` (E2) | (None, ...) | none in host; linked door told | `? (` | AR-14: never another checkout's journal |
| 7 | plain folder with its own forge tree, no `.git`, inside `host` | (host, '') -- git's truth | in the folder (F1 (b)) | host's hooks (git's truth) | AR-14 by F1 |
| 8 | no repository, holds forge/hooks/git (E3) | (None, git's line) | in root (journal.py judges main) | starts `? (`, no `unset` | the base `?` regression fixed |
| 9 | git absent (PATH=""); timeout is the same branch (git_text except) | (None, cause) | in root, `journal: worktree not judged:` on stderr | `? (` | AR-27: unknown told |
| 10 | broken journal.py, two injections (G4): monkeypatch `hio.io.tool_module` to raise (in-process; `journal` may already sit in sys.modules), and a fixture root whose forge/tools/journal.py is broken (the subprocess) | (None, `main checkout not judged: ...`); is_main_checkout raises | `journal not written: ` + the broken file's first error line | `? (main checkout not judged:` | G1 |
| 11 | bare repo `b.git`, and a linked worktree of it | (None, ...) both | bare: `<jp> absent`; worktree: linked door | `? (` | a bare repo has no checkout |
| 12 | submodule `sup/mod` | (mod, '') | in mod, none in sup | mod's hooksPath | a submodule is its own checkout |
| 13 | root None, 5, "", a str holding NUL, a bytes PathLike | (None, "no root") | `journal(...) == "no root"` | n/a | F6 class, `""` added; NUL and bytes PathLike by t-2141 review N1 |

test: `test_main_checkout_path[<row>]` in test_hooks.py, rows ordered 6, 8, 5, 3, 4, 2, 7, 12, 11, 10 (strongest first); each asserts main_checkout's answer (path or why prefix), the places holding the line (== expected) and git_hooks_text's prefix. One home per row, no duplicates: row 1 stays test_journal_from_linked_worktree[main-False-main-False]; the normal-main linked worktree stays [wt-False-main-False] plus the git_hooks assert of test_session_start_f3_f4_f6; row 9 stays [wt-True-wt-True]; row 13 extends test_journal_root_not_a_path with `""`; row 3 replaces [sep-False-sep-False] and test_session_start_git_hooks_separate_git_dir. M1 dies on rows 3 and 12 (main down the linked road) and 4-6 (linked as main); M3 (`None -> main = root`) dies on row 8 (measured on plan review p1, p3).

## 4. Readers
Lead's line: `grep -rn 'main_checkout\|journal_root\|git_hooks_text' forge` -> Lead: _io.py, session_start.py, test_hooks.py. Measured here (Grep, case-insensitive, same pattern, specs excluded): 25 hits in 5 files -- _io.py 8, session_start.py 3, test_hooks.py 12, foreign_write.py 1, git/pre-push 1. The two extra are `is_main_checkout` (substring).
- _io.main_checkout: session_start.git_hooks_text -- unchanged code; answers change on rows 2, 5, 6, 8 (this stream). _io.journal_root -- changes here.
- _io.journal_root: _io.journal only -- changes here.
- _io.journal: 12 call sites (`(HIO|io)\.journal\(|^\s+journal\(` over forge/hooks: budget.py 4, foreign_write.py 3, dispatch_line.py, pre_compact.py, session_start.py, _io.py 2) -- unchanged; contract kept; lines move only on rows 2, 6, 7.
- _io.is_main_checkout: foreign_write.py, git/pre-push -- unchanged (contract and G1 raise kept; body uses tool_module).
- test_hooks.py: changes here (rows above); `hooksPath unset` pins at test_hooks.py (parametrize row and f2 row) -- unchanged, both roots are repositories.
- forge/specs (10 review files) -- prose, unchanged.
Blind spots: the pattern over forge/tools 0, factory/ 0, .claude/ 0 (controls: `critic` over .claude 23 in 5 files; `linked_worktree` over forge/tools 4). Transitive: git_hooks_text -> hooks_text -> compose (start text; rows 2, 5, 6, 8). Built name: _io loads by path through hio.py as HIO; `getattr(HIO` 0. Pinned value: why `main checkout not found: ` (1 hit, _io.py) changes here. Short stem: test_main_checkout_* rows are foreign_write's rule, unchanged. Stale base: base 2523046 contains origin/main fe0ca68: yes (`git merge-base --is-ancestor origin/main 2523046` exit 0, plan review G8).

## 5. Forks (questions)
- F1 (row 7, kind `main` below another top): (a) journal_root routes to main_checkout's path whenever it holds journal.py -- one rule; a folder with its own forge tree and no `.git` inside a forge checkout writes the host's journal (AR-14 breach on that input); (b) journal_root keeps root when root holds its own `forge/tools/journal.py` and is not linked; needs the kind: a private core `checkout_of(root, wait) -> (kind, path, why)`, main_checkout = its last two (no second git call, no second judgment). Rec (b): AR-14 on every input; cost one private function. Subdir routing (row 2) holds under both.
- F2 (N5 class): (a) tool_module serves _io's two sites only; (b) also session_start's four (`dirty_text`, `checklist` import snapshot; `compose` imports journal; the bare insert in run), each keeping its own except. Rec (b) (Fix the class; session_start.py is already in the round), cost ~6 lines.

## 6. Small choices closed
- wait is per git call, as git_text does; the worst case for a linked root is 3 calls x wait, inside spent()'s gate at git_hooks_text's top (critic seam note).
- the why on no repository is git_text's (git's stderr line), not `git exit 128`; the invariant held is the `?`.
- linked worktree of a submodule and a bare repo named `.git`: (None, why) by the same proof; no own row.
- the returned path is `normpath` of git's `--show-toplevel`.
- a NON-bare separate git dir named `.git` (`git init --separate-git-dir X/.git M`), seen from a linked worktree (G6): the proof on X passes and answers X, not M -- git itself takes X as the work tree and the git dir holds no record of M. Measured by the Lead (scratchpad/t-2140-facts/g6): common `X/.git`, proof on X exit 0 with `X/.git` and `X`. Journal safe (X holds no journal.py: root kept, linked door); residual named (AR-28): git_hooks_text may count X's hooks. No row; accepted as git's truth.

## 7. Facts and trail
- F-a measured by the Lead (git 2.56.0.windows.2, scratchpad/t-2140-facts): `git -C <empty temp dir> rev-parse --show-toplevel` -> exit 128 `fatal: not a git repository (or any of the parent directories): .git`.
- F-b measured by the Lead: `git init -q --bare b.git` then `git -C b.git rev-parse --path-format=absolute --git-dir --show-toplevel` -> exit 128 `fatal: this operation must be run in a work tree`, AND stdout still carries the git dir line; same for a bare clone at `x/.git` run as `git -C x ...`. So the proof judges by the exit code, never by parsing stdout alone.
- F-c measured by the critic (review-2 N1; scratchpad/t-2140-r2-2): `git worktree list` block 0 names the git dir on E1/E2; E1-E4 outputs quoted there.
- F-e measured by the Lead: `git -C "" rev-parse --show-toplevel` run from the main checkout -> `C:/QAFactory/forge2-repo` (the process cwd's checkout).
- Forks decided by the Lead (technical, recommended option): F1 (b), F2 (b).
- Brief contradictions: Lead's readers count 3 files vs 5 measured (is_main_checkout substring); the brief's `git exit 128` text vs git_text's why (closed in section 6); the critic's proof alone passes a bare `x/.git` (section 2 step 5 adds `--show-toplevel`).
- Read: d-2140f; both reviews; _io.py, journal.py linked_worktree/git_text, session_start.py git_hooks_text/linked_kind/lazy imports, test_hooks.py journal and git_hooks rows, part5 B14 rules 1, 4.
- Grep: readers (above); `.journal(` callers; `sys.path.insert|import journal` over forge/hooks; Glob `*/forge/tools/journal.py`: forge2-wt 12 sibling worktrees, none nested in the main checkout; forge2-repo 1.
