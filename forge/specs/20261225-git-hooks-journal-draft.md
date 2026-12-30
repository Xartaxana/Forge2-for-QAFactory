# Draft: a git hook's refusal goes to the session's own journal (L-650BVV)

designer: t-11039BVV, forge/specs/20261225-git-hooks-journal-draft.md. Status: draft for the plan critic. Nothing here was run:
the designer has no shell. Facts marked "read" come from the named file; `estimate` marks the rest.

## 1. Goal, scope, meaning

Today `_io.refuse_git` passes the fixed name `git-hooks` as the session, so every refused commit or push of every session appends to
one tracked file, `logs/journal/git-hooks.jsonl`. The dirty file blocks `git merge origin/main`, and two branches that both appended
conflict.

After the change the line goes to `logs/journal/<FORGE_SESSION>.jsonl` through the existing writer. The old file stays tracked and
frozen: no code of this tree appends to it, readers still read it for old windows.

Verdict on the chosen direction: it holds against every reader, provided the readers land with the writer in ONE pull request. With
the writer alone, five things break (all fixed in N1):

1. `retro.py::place` books an own-file refusal under `refuse: pre-push=n`, not under `refuse (git hooks)`.
2. With no legacy file, `retro.py::render` prints `none journaled` over a real count.
3. With no legacy file, `retro.py::session_counts` adds the stored line to the recount: a double count.
4. `COORDINATOR.md` puts the session's last push after `session_end`. A refusal of that push becomes the file's last line, so
   `session_start.py::neighbours` shows an ended session as live.
5. A file that holds only git refusals enters `retro.py missing` as a session that owes a retro.

One meaning changes, and it is fork F1: `refuse (git hooks)` used to count every session's refusals that fell inside the window; new
lines count only for the session that was refused.

- Variety: axis 8 (harness and host) is touched; it is held by the presence of `FORGE_SESSION`, no harness name is read, and an absent
  value is fork F2. Axes 1-7 and 9-13: not touched, this is forge code and no project data is read.
- Factory invariants: none; nothing under `factory/` changes.
- Direction of error: the refusal's verdict never depends on the journal. A journal fault that answers (no id, an invalid id, a held lock, an
  unwritable file) leaves exit 1 and the door line last, and one stderr line `journal not written: <why>`; a journal.py that hangs
  is cut at 45 s (three git calls of 5 s, then 30 s), under every step timeout once Step 5 raises `remote` and `release` to 60 s. A count errs toward "not counted, and said on stderr", never toward counting twice.
- Checks altered: none refuses more or less than before. `git_refusal` is a reader's classifier: owner data (code), class presence.
- Non-goals: `measure/seeded/`, `forge/hooks/foreign_write.py`, `measure/tools/`, `factory/`; no gate, CI job or registry; the 67
  existing lines are neither rewritten nor moved. Rejected by the coordinator, not designed: untracking the file, a union driver.

## 2. Facts

| fact | source |
|---|---|
| `refuse_git` is the only caller of `_io.journal` with a fixed name | read: grep of `HIO.journal(`, `io.journal(`, `journal(root` in forge/hooks, 12 call sites |
| all 67 lines with `by` or a note prefix `pre-push`/`pre-commit` are in `git-hooks.jsonl`, none in a session's file | Grep over `logs/journal/*.jsonl`: 67, one file. So no old window changes its recount |
| the hooks' steps keep `FORGE_SESSION` | read: `_io.genv` drops only `GIT_*`; `run_steps` passes `env=genv(keep)` |
| the session start writes `export FORGE_SESSION=<id>` into `CLAUDE_ENV_FILE`; with no such file, or an invalid id, it writes nothing and says so | read: `session_start.py::write_session_env` |
| the variable reaches the shell of a cloud session | the Lead's measurement in the brief; also measure/runs/20261212-claude-code-session-env/notes.md |
| on Windows a child process launched from a Claude Code session inherited `FORGE_SESSION` | read: measure/runs/phase4/free-path/safety/e0-hooks-codex.md. It does not measure a git hook, nor the PowerShell tool |
| the value inside a hook that git started, either system | not measured: step M1 |
| `_io.journal` routes a linked worktree's line to the main checkout | read: `journal_root`; pinned by `test_journal_from_linked_worktree` |
| `journal.py` creates a missing session file, refuses an id outside `[A-Za-z0-9_-]{1,128}` with exit 2, exits 1 after 10 s on a held lock | read: `journal.py::write`, `session_id`, `take_lock` |
| the git hooks are `pre-commit` and `pre-push` only | Glob `forge/hooks/git/*` |

## 3. Readers

Search: Grep `"git-hooks"|git-hooks\.jsonl|retro\.GIT` and `journal\.load\(|load\(root` over forge/, factory/, .claude/,
measure/tools/, .github/, CLAUDE.md, AGENTS.md, less the RECORDS of `dispatch.py`. No readers list came with the brief beyond its
four `facts:` lines.

| reader | what it reads | after the change |
|---|---|---|
| `retro.py::place`, `tally` | legacy refuse lines by window; own lines by event | changes: own git refusals counted as `git:<hook>` |
| `retro.py::render` | `git_word` in place of the count | changes: `none journaled` only with no count; `unknown` still wins |
| `retro.py::git_word` | the legacy file's presence and readability | unchanged: its answer for an old window stays byte-identical |
| `retro.py::session_counts`, `git_from_file` | the stored line when no legacy file | changes: the stored pairs replace the own count, never add |
| `retro.py::cmd_check`, `judged_here` | recount against the stored block | changes: with no legacy file a differing git line is "not judged here" |
| `retro.py::cmd_sum` | the same, summed | changes: its own `git_none` line goes, `render` now decides |
| `retro.py::missing_list` | the stems of journal files | changes: a stem with git refusals only owes no retro |
| `retro.py::sessions`, `cmd_write`, `problems` | stems; bad lines | unchanged: legacy exclusions still needed for the frozen file |
| `retro.py::window` | first and last own line | unchanged code; a refusal can now be the first or last own line, as a harness hook's line already can |
| `session_start.py::nb_parts` -> `neighbours` | the last line per file, legacy file skipped | changes: git refusals dropped before the call; the legacy skip stays |
| `session_start.py::last_text`, `calibration_text`, `open_text`, `cards_text`, `tree_state`, `holders` | all files | unchanged: the same lines from another file; a refusal has no task |
| `session_start.py::git_hooks_text` | `core.hooksPath` | unchanged: a like name, not the journal |
| `snapshot.py::journal_text` | last 20 lines of all files | unchanged |
| `journal.py` `open`, `rejects`, `read`; `dispatch.py`, `trail.py`, `worklist.py::unclosed_cards` | lines with a task | unchanged: a git refusal's task is empty. `journal.py read --session <id>` now also shows the session's git refusals |
| `forge/board/serve.py::calibration` | `calibrated` lines, bad lines | unchanged |
| `measure/tools/calibration.py::Window` | all lines; sessions = stems less `retro.GIT` | not editable here. `refuse lines by writer` keeps its count (same `by`). `journals`/`sessions` may gain a stem whose only window line is a refusal: fork F4 |
| `measure/tools/seeded.py::live` | builder accepts and rejects | unchanged: other events |
| `forge/hooks/git/pre-push`, `pre-commit` | docstrings name the file | changes: text only |
| `forge/mechanisms.json` | row `pre-commit` names the file twice | changes: section 7 |

Blind spots. Transitive: `calibration.py` through `retro.GIT`, a name N1 keeps. Built names: `session + ".jsonl"` in retro.py and
`sid` in session_start.py, both in the table. Pinned values: `test_hooks.py::test_pre_push_range` and
`test_pre_commit_judges_git_index_file` open the legacy path (2 sites), both change. `test_calibration.py`, `test_start_tools.py` and
`test_token_tools.py` lay a legacy file down themselves and stay green as they are. Prose: no `forge/*.md`, `.claude/` or CLAUDE.md
text names the file. Stale base: `git rev-parse origin/main` against 10403a39 is the Lead's to run.

## 4. Edges

| # | edge | behaviour | invariant | test |
|---|---|---|---|---|
| E1 | no `FORGE_SESSION` | exit 1, `journal not written: no session id`, door last, no file touched | a session is never guessed; the refusal stands | T2 |
| E2 | malformed `FORGE_SESSION` | exit 1, journal.py's own cause on stderr, door last, no file | no file name is built from an invalid id | T2 |
| E3 | the id names no file yet | the writer creates the file (fork F3) | a refusal with a valid session is never lost | T2 |
| E4 | the hook runs in a linked worktree | the line lands in the main checkout's session file, nothing in the worktree | one journal per clone | T3 |
| E5 | the journal is locked or unwritable | exit 1, one `journal not written:` message (journal.py's answer cut at 200 characters), door last. The lock wait is 10 s and the whole journal call at most 45 s, under the shortest step timeout of 60 s (Step 5) | the verdict does not depend on the journal | T2 |
| E6 | legacy lines in an old window | counted by window as before; no own git refusals exist there | an old retro file checks green | T5 |
| E7 | refusals in both places | the sum of both, each line once | no double count, `refuse:` holds none of them | T4 |
| E8 | no legacy file | write: the own count, or `none journaled` at zero. sum: the stored line replaces the own count. check: a differing git line is not judged | absent is not zero, and never doubled | T6 |
| E9 | the legacy file is unreadable, own count above zero | `refuse (git hooks): unknown`, block incomplete, in write and sum | a part never reads as the whole | T6 |
| E10 | pre-commit and pre-push | one road, `refuse_git`; both are tested through the hook process | one road | T1, T3 |
| E11 | the counts line | name `refuse (git hooks)`, form `k=n` sorted by k, unchanged | stored blocks compare byte for byte | T4 |
| E12 | another session's refusal inside this window | not counted here; counted in that session | one refusal, one session | T4 |
| E13 | a refused push after `session_end` | the ended session stays ended for neighbours | a git refusal is no sign of life, as before | T7 |
| E14 | a made-up id (a worker's `FORGE_SESSION=<task>-critic`) | its file exists, is no neighbour and owes no retro | the readers keep their counts | T7 |
| E15 | a third git hook is added later | T8 is red until its name is in `GIT_HOOKS`; until then its refusal counts under `refuse:` | nothing is dropped silently | T8 |

## 5. Forks (questions, each with a recommendation)

- **F1. Whose refusals does the counts line hold?** (a) The session's own, plus legacy lines by window. (b) Every session's git
  refusals inside the window, as today. Recommended: (a). Retros d1467a3b and 5666bce8 both record that the count held neighbours'
  refusals, and under (b) `sum` counts one line once per overlapping window. Cost of (a): new figures are not comparable one to one
  with those before the landing; legacy windows keep the old meaning.
- **F2. No session id, or an invalid one (a person's plain terminal, a harness that sets none): where does the line go?** (a) No line;
  the hook says `journal not written: no session id` and the refusal stands. (b) A gitignored host file
  `logs/journal/git-hooks-local.jsonl` through the same writer (session name `git-hooks-local`), read by retro like the legacy file;
  cost: one `.gitignore` line, one more name in retro.py, and a false session in `calibration.py`, which this card may not edit.
  (c) Fall back to `CLAUDE_CODE_SESSION_ID`: rejected as a harness name in shared code. Recommended: (a). `journal.py` already refuses
  a line with no session, and no session's retro could own this one. What is lost: such a refusal is in no weekly sum. If M1 shows
  that git on Windows drops the variable, reopen this fork before landing.
- **F3. The id names no journal file yet.** (a) Create it. (b) Treat it as no session. Recommended: (a): every other line of a new
  session does the same, and the first act of a session may be a commit. E14 removes the side effects of a made-up id.
- **F4. `calibration.py` can count a stem with git refusals only as a session.** (a) Leave it. (b) Widen the owns to
  `measure/tools/calibration.py` (one condition, one test). Recommended: (a): the brief excludes the file, only the size line and an
  empty transcript row are affected, and harness hooks' lines already do this.
- **F5. The session's own journal file is itself already on `main`** (its records landed, the session works on). A refusal then
  dirties a tracked file that a later merge of `main` can touch, so the goal does not hold in that case. (a) Accept it. (b) Move all
  session journals off the tracked tree: another card. Recommended: (a): every dispatch, accept and harness-hook line of that session
  already writes the same file, so the refusal adds no new class of conflict.

Small choices closed by the designer:

- The predicate lives in `journal.py`, which both readers already import, and judges the `by` field, not the note's wording.
- The two hook names are a tuple pinned to the folder by a test, not read from the folder at run time: a hook removed later must not
  change the recount of old files.
- `retro.GIT` keeps its name and value; `calibration.py` reads it.
- `FORGE_SESSION=git-hooks` would reach the frozen file; nothing sets it, so no guard is coded.

## 6. Work

### M1. Measuring step (no owns; before N1 lands)

Question: does git pass `FORGE_SESSION` to a hook? Run in the harness's shell tool, not a separate terminal:

```
d=$(mktemp -d) && cd "$d" && git init -q . && mkdir h && git config core.hooksPath h
printf '#!/bin/sh\n[ -n "$FORGE_SESSION" ] && echo set || echo unset\nexit 1\n' > h/pre-commit && chmod +x h/pre-commit
git -c user.name=t -c user.email=t@t commit --allow-empty -m x
```

- Cloud: the builder of N1 runs it and hands back the line `set` or `unset`.
- Windows: the Lead on the owner's computer runs it in the Bash tool; for the PowerShell tool, `git commit` there against the same
  folder. Until then the pull request lists it under Not proven.
- `estimate`: `set` in both Bash tools; `unset` in PowerShell, because the start hook writes a shell `export`.

N1 does not rest on the answer: `unset` takes E1, which is safe and visible. The answer decides only whether F2 is reopened.

### N1. Builder card (one card, one pull request)

owns: `forge/hooks/_io.py`, `forge/hooks/git/pre-push`, `forge/hooks/git/pre-commit`, `forge/hooks/session_start.py`,
`forge/tools/journal.py`, `forge/tools/retro.py`, `forge/tests/test_hooks.py`,
`forge/tests/test_token_tools.py`, `forge/tests/test_start_tools.py`

non-goals: those of section 1. Do not touch `logs/journal/git-hooks.jsonl`.

**Step 1. `forge/tools/journal.py`**: directly above `def states(`, add

```python
GIT_HOOKS = ("pre-commit", "pre-push")  # the files of forge/hooks/git, pinned by test_git_hooks_tuple_is_the_folder


def git_refusal(o):
    """True for a git hook's refuse line (L-650BVV): it stands in the refused session's own file; `by` is the hook's name."""
    return bool(o) and o.get("event") == "refuse" and o.get("by") in GIT_HOOKS
```

**Step 2. `forge/hooks/_io.py::refuse_git`**: the session argument `"git-hooks"` becomes `os.environ.get("FORGE_SESSION")`. Nothing
else in the function moves: the door line is still printed after the journal call. Docstring: the line goes to the session's own
journal; with no session id there is no line and stderr says so.

**Step 3. `forge/tools/retro.py`** (import `git_refusal` from journal):

- `place`: before the branch `elif f == own:`, the git branch, replacing the last `elif f == GIT and ev == "refuse":`

```python
    elif (f == own and git_refusal(o)) or (f == GIT and ev == "refuse"):
        c["git:" + hook_id(note)] += 1
```

- `render`: the condition `if key == "git" and git_none:` becomes
  `if key == "git" and git_none and (git_none == "unknown" or not by):` (`by` is computed on the line above).
- `cmd_sum`: delete the line `git_none = None if total(total_c, "git") else git_none`; `render` now holds that rule, `unknown` included.
- `git_from_file`: when all tokens are pairs, first delete every `git:` key of `c`, then update. The stored line already holds the
  own refusals.
- `judged_here(actual, block, absent=())`: the condition's `marker in block` becomes `(marker in block or label in absent)`.
- `cmd_check`: load once into `loaded`, use it for `counts_block`, and pass
  `absent = ("refuse (git hooks)",) if git_word(loaded, win[1]) == "none journaled" else ()`.
- `missing_list`: leave out a stem all of whose entries are git refusals. A file with a broken line or any other line stays:

```python
    only = {e[1] for e in entries} - {e[1] for e in entries if not git_refusal(e[4])}
```

  and add `s + ".jsonl" not in only` to the list's condition. `sessions` itself does not change, so `write` still accepts the stem.
- Module docstring: the git-hooks sentence says that new refusals are read from the session's own file, and older ones from the
  frozen `git-hooks.jsonl` by window.

**Step 4. `forge/hooks/session_start.py::nb_parts`**: drop git refusals before the call. The filter stands here, not in `neighbours`,
which is already branchy (complexity limit 20):

```python
    journal = HIO.tool_module("journal")
    entries = [e for e in entries if not journal.git_refusal(e[4])]
```

**Step 5. Docstrings** of `pre-push` and `pre-commit`: "journaled into the session's own journal, logs/journal/<FORGE_SESSION>.jsonl
(no session id: no line, said on stderr)" in place of the fixed file name. In `forge/hooks/git/pre-push::STEP` the timeouts of
`remote` and `release` go from 30 to 60 (plan review F2: journal.py's worst case is 45 s, and a step killed first loses the
refusal's text and its door); no test pins the two numbers.

**Step 6. `forge/mechanisms.json`**: NOT done by N1. `dispatch.py new` holds the file for another session's open task
(t-11038JHC), so N1 neither owns nor edits it; the builder reports the cells of section 7 as text under `needed beyond owns:`,
with the nonblank line counts of `forge/tools/journal.py`, `forge/tools/retro.py` and `forge/hooks/_io.py` measured after the
edit (plan review F5: the rows say 311 for retro.py and 365 for _io.py; the files hold 662 and 379), and the Lead opens one
work-list record for the held path.

otherwise:

| choice | a case it does not name |
|---|---|
| `GIT_HOOKS` | a refusal by another writer stays under `refuse:` with its own hook id: kept and shown |
| `FORGE_SESSION` | absent, empty or invalid: no line, stderr says why, the refusal stands (F2) |
| `git_word` | anything but `unknown` and `none journaled` is None: the count is printed |
| a journal fault that answers | `journal not written: <why>`, exit 1, door last |
| a journal.py that hangs | cut at 45 s, under the 60 s of the shortest step (Step 5): the same line, exit 1, door last |

**Tests**, strongest first. T4, T5 and T6 go at the end of the retro tests of `test_token_tools.py`, never near
`test_journal_return_next_line`; T7 carries no `noqa`. Both git-hook tests run the hook as a process. Add to the autouse fixture `cwd_in_tmp_no_git_env` of
`test_hooks.py`: `monkeypatch.delenv("FORGE_SESSION", raising=False)`, so a host inside a session and CI give the same result.

test: T1 `test_hooks.py::test_refused_push_leaves_main_mergeable` (`refuse_git`, pre-push). Repo from `mkrepo` with a committed
one-line `logs/journal/git-hooks.jsonl`. Branch `side` from it; on `main` commit a second line of that file. On `side`, with
`FORGE_SESSION=s1`, push a commit holding `tok()` -> exit 1; `git status --porcelain -- logs/journal/git-hooks.jsonl` is empty;
`git merge main` exits 0; `s1.jsonl` holds one line with `by` `pre-push`. Red on the old code: the merge is refused.

test: T2 `test_hooks.py::test_refuse_git_session_edges` (`refuse_git`), parametrized; root from `mkroot`; each row asserts return 1,
the last stderr line `door: d`, and the listed files under `logs/journal` (`.lock` ignored):

| session | fault | session file | stderr holds |
|---|---|---|---|
| `s1` | none | `s1.jsonl`, 1 refuse line | no `journal not written` |
| unset | none | none | `journal not written: no session id` |
| `bad id!` | none | none | `journal not written:` |
| `s1` | `logs/journal/s1.jsonl` is a folder | no line | `journal not written:` |
| `s1` | fixture `journal.py` replaced by one that prints `journal busy` and exits 1 | none | `journal not written: journal busy` |

test: T3 `test_hooks.py::test_pre_commit_refusal_in_a_linked_worktree` (`refuse_git`, pre-commit). Main repo with the pattern table and
`tools_of(main)` committed, a linked worktree, a staged token there, `FORGE_SESSION=s1` -> exit 1; `s1.jsonl` exists in main only;
no `git-hooks.jsonl` in either.

test: T4 `test_token_tools.py::test_retro_counts_git_refusals_of_both_places` (`place`). `retro_fixture` (2 legacy pre-commit lines in
the window), plus in `s1.jsonl` at 10:00:06 one line `by` `pre-push`, note `pre-push: d`, and one `by` `pre-commit`; the same
`pre-push` line in `s0.jsonl` -> the block holds `refuse (git hooks): pre-commit=3 pre-push=1` and
`refuse: budget=1 foreign_write=2`; `check` exits 0; `sum --since 2026-11-20` prints the same git line.

test: T5 `test_token_tools.py::test_retro_old_window_stays_green` (`place`, `cmd_check`). Write `s1` from `retro_fixture`, then append
to `s1.jsonl` a `pre-push` refusal dated after the window -> `check` exits 0 and the stored line is still `pre-commit=2`.

test: T6 `test_token_tools.py::test_retro_git_line_without_a_readable_legacy_file` (`render`, `git_from_file`, `judged_here`,
`cmd_sum`), parametrized over an own `pre-push` line in `s1.jsonl`:

| legacy file | stored line edited to | write | sum | check |
|---|---|---|---|---|
| absent | not edited | `pre-push=1` | `pre-push=1`, never 2 | 0 |
| absent | `pre-push=3` | - | `pre-push=3`, never 4 | 0, `not judged here: refuse (git hooks)` |
| a folder | not edited | `unknown` | `unknown` | 0 |

test: T7 `test_start_tools.py::test_git_refusal_is_no_sign_of_life` (`nb_parts`, `missing_list`). `nb1.jsonl`: dispatch,
`session_end`, then a fresh `pre-push` refusal; `x-critic.jsonl`: one such refusal only -> the start text holds
`neighbours: 0 live`, and neither stem as a row; `retro.py missing` names `nb1` and not `x-critic`. `block6` writes no `by`: lay the two
files down in the test.

test: T8 `test_hooks.py::test_git_hooks_tuple_is_the_folder` (`git_refusal`): the sorted files of `forge/hooks/git` equal
`GIT_HOOKS`, both names read through `hio.io.tool_module("journal")` (`test_hooks.py` has no name `journal`); `git_refusal` is False for `None`, for `by` `budget`, and for event `accept` by `pre-push`.

Existing tests to change: `test_pre_push_range` and `test_pre_commit_judges_git_index_file` set `FORGE_SESSION=s1` through
`monkeypatch.setenv` and read `s1.jsonl` instead of `git-hooks.jsonl`. No other existing test should change. If one does, hand it back
with its name instead of editing its expectation.

DoD (local, narrow; the full sets run on CI):

1. `python -B -m pytest forge/tests/test_hooks.py -q -p no:cacheprovider -k "refuse or refusal or pre_push or pre_commit or git_hooks or journal"` green
2. `python -B -m pytest forge/tests/test_token_tools.py forge/tests/test_start_tools.py -q -p no:cacheprovider -k "retro or block6 or git_refusal"` green
3. `python -B -m pytest forge/tests/test_irreversible.py forge/tests/test_calibration.py -q -p no:cacheprovider` green
4. For every `logs/retro/*.md`, `python -B forge/tools/retro.py check <file>` gives the same exit code and the same last line before
   and after the change; hand back the two lists' diff (empty)
5. `git diff --stat origin/main -- logs/journal/git-hooks.jsonl` empty
6. `python -B forge/tools/size_ratchet.py`, `clone_ratchet.py`, `lint_ratchet.py`, `refs.py check` green; crap: read from the pull request's CI run (`crap_ratchet.py --list` runs the whole suite: not local)
7. the line of M1 (cloud)

A critic reads N1 before acceptance: the meaning of a counter changes (F1).

## 7. Mechanism answers (`forge/mechanisms.json`)

No new mechanism, so no new row. Changed answers; every other answer stays as it is:

| row | answer | new text |
|---|---|---|
| `forge/hooks/git/pre-commit` | pays | "every committer pays one scan; a refusal is journaled into the session's own journal, or only said on stderr with no session id (read: forge/hooks/_io.py::refuse_git)." |
| `forge/hooks/git/pre-commit` | detector | "none -- no calibration row judges git-hook refusals or a commit made with hooks off; retro.py counts them as `refuse (git hooks)` (searched: forge/calibration.md checks and K rows)." |
| `forge/hooks/_io.py` | origin | append: "; L-650BVV: a refusal line in one file shared by all sessions blocked merges of main" |
| `forge/tools/retro.py` | protects | append: "; a git hook's refusal is counted from the session's own journal, an older one from the frozen git-hooks.jsonl by window (L-650BVV)" |
| `forge/tools/journal.py` | cost | the nonblank line count, measured after the edit |

`forge/hooks/git/pre-push` and `forge/hooks/session_start.py`: no answer names the file. The builder updates a line count in their
rows only if the count changed.

## 8. Not proven, residuals

- M1 on Windows, and the PowerShell tool.
- A branch cut before the landing runs its own older hook and still appends to the shared file until it merges `main`; one such
  conflict per old branch is possible.
- F5: the session's own journal after its records landed.
- The refusals of overlapping legacy windows stay counted once per window in `sum`, as today.

Siblings (reported, not widened): no other hook writes to a shared tracked file. Of the 12 call sites only `refuse_git` uses a fixed
name; the rest pass the hook input's session id. `pre_compact` snapshots are new files with a stamp in the name, and `logs/budget/`
is gitignored.

## 9. Reading trail

Read whole: `_io.py`, `git/pre-push`, `git/pre-commit`, `retro.py`, `snapshot.py`, `calibration.py`, `budgets.json`,
`logs/journal/git-hooks.jsonl`, the session-env notes. Read in part: `journal.py`, `session_start.py`, `seeded.py::live`,
`board/serve.py::calibration`, `mechanisms.json`, `test_hooks.py`, `test_token_tools.py`, `test_start_tools.py`, `critic.md` and
`COORDINATOR.md` by Grep, work-list record L-650BVV. Grep only: `test_irreversible.py`, `test_calibration.py`, retro files, the axes of
the frame spec.

## 10. Rulings of the coordinator (25.12.2026; an Architect session; decided by the Lead, until the owner's word)

- F1: a. The counts line holds the session's own git refusals, plus legacy lines by window.
- F2: a. No session id or an invalid one: no line; stderr says `journal not written:` and the cause (`no session id`, or journal.py's own text for an invalid id), the refusal stands. Reopened if M1 on Windows prints `unset` in the tool the Lead pushes from.
- F3: a. A missing session file is created.
- F4: a. `measure/tools/calibration.py` is left as it is (another session holds measure/tools; the effect is one size line).
- F5: a. Accepted: the session's own journal already on main is the same class as every other line of that session.
- M1, cloud half, measured by the coordinator 25.12.2026 with the draft's own script in a scratch repository (`git -C <scratch> commit --allow-empty -m x`): the hook printed `set`, exit 1. The Windows half stays under Not proven.
- Placement (seam with card t-11041BVV, which adds `LATE_RETURN` right under `LOCK_WAIT_S` in forge/tools/journal.py): `GIT_HOOKS` and `git_refusal` of Step 1 go directly above `def states(`, not beside `CLOSING`, so the two pull requests touch no neighbouring line. In `forge/tests/test_token_tools.py` the new tests go at the end of the retro tests, never near `test_journal_return_next_line`.
- Test volume (ruled after builder t-11044BVV returned the dispatch as a question, reject 1 of cause spec): forge/TESTING.md item 5 holds, no waiver. Measured on the plan critic's build of this plan (`git -C <scratch>/t-11039BVV-2/c diff --numstat HEAD`): 25 added code lines against 117 added test lines, so the table of T1 to T8 cannot fit and was a defect of this draft and of its acceptance. The order, strongest first, is now T1 (the defect row, row 1), T4 (the counter's meaning: both places, each line once), T7 (a refused push after `session_end`, the session's normal last push), T8, T2, T3, T6, T5; rows are written top-down until the branch's test lines reach its code lines, whole rows only, and the rest is reported `tests not written: <row> -- over budget`. The two existing tests that change anyway (`test_pre_push_range`, `test_pre_commit_judges_git_index_file`) assert that the line lands in the session's file: that is E3's guard at no extra row. One-time evidence for the rows not written: the plan review ran all 14 rows on the plan (14 green; 11 red on the old tree).
- Residual named by builder t-11044BVV: a push refused after the session's `retro.py write` is dated past the window and is counted in no window or sum. The legacy file is read by the same window today, so nothing changes; no edit.
