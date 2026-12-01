# t-2135 critic: B14 block (6) in session_start.py (7ddf4b8 over fa38d6f)

forge/hooks/session_start.py block (6): blocker -- an unknown journal prints `neighbours: 0 live` (F1), a prose carrier prints `dirty hand files: none` (F2), second readers of carriers.json and worklist.yaml (F3), the linked-worktree line and FORGE_SESSION write owed and buildable now (F4, F5)
forge/tests/test_start_tools.py rows: fit_with_fixes -- a hidden +1 in one expected value (F9), the cut level of block (6) not killed (F10)
tests (Q5): fit_with_fixes -- a row per behaviour present for every built edge; expected values sourced from the fixture but F9; F10 a surviving mutant by trace; no duplicate row (test_hooks.py has no block (6) row); file budget 2.2 s + 1.4 s of 3 rows, under 60 s
left item (1) open list `<task>@<session>`: owed (rule 5 last sentence, rule 2 before-world) -- F6, fix round after t-2134 lands, needs test_hooks.py
left item (2) worktree state `closed`: owed, and the builder's reason does not reproduce -- F8, buildable now without test_hooks.py
left item (3) FORGE_SESSION: write owed (Delivers SESSION ID), read already built -- F5, buildable now
not listed by the builder: block (4)'s previous-session line kept although rule 5 replaces it -- F7, needs test_hooks.py
keys: K3 fit (test_worklist.py rows take + lock); K4 fit; K5 fit; K6 worklist part fit (refusal row asserts the exit code only, text checked by reading worklist.py); K8 fit_with_fixes (neighbour, git-hooks no neighbour, worktree open@, dirty BOOT, refusals line asserted; F1, F2 unknown edges missing); D-1 fit (takes read from the record, no takeover event); D-4 seam S3
DUPLICATION AND CONSISTENCY: blocker -- F3 (snapshot.py:40 carriers, worklist.py:104 read_store); holders() vs t-2133's coming journal.py open reader (S2)
CODE QUALITY: fit_with_fixes -- F11 docstrings of the module and render() no longer state the order or the cut order; no function over 60 lines or 3 levels
one road: none found -- grep of the diff for language, runner, project names; the only literal name `git-hooks` is the card's own (rule 5)
VARIETY: blocker -- F1 (unknown journal -> 0), F2 (carrier no path -> none); the other unknowns are named (`session: unknown`, `takes ?`, `dirty hand files: unknown`, unparsable ts -> count line, git failure -> unknown)
architecture: AR-13 (one reader) touched by F3 and not named (commit says `AR lines touched: none`); AR-27 touched by F1, F2
ratchets: no row of a ratchet in the diff; no CI run of the branch (no push, non-goal); forge_code 6038 > 6000 waits for the owner (L-31), not a finding
class completeness: surface = an outside value turned into a block (6) line; axes walked: absent store, unreadable store, malformed store, value of the wrong shape (carrier prose, ts), source (startup vs other sources), session id absent; neighbours in the artifact: open list, previous line, worktree rows, linked-worktree line
probe: none -- no mutation runner with `--root` in forge 2 (tool: none yet; forge/tools holds no mutate tool); F10 is a mutant by trace
failure_class: capability

## Findings

F1 (blocks merge) session_start.py:426-436 `neighbours()` ignores the journal status. Input: no `logs/journal` (status unknown) or a neighbour file `journal.load` cannot open (`unreadable file X` in bad) -> `neighbours: 0 live in the last 24 h`. Witness: `neighbours('.', [], [], 'me', now)` returned `'neighbours: 0 live in the last 24 h'`. Card rule 6: the Lead commits uncommitted main-checkout paths "only when block (6) shows no live neighbour"; "neighbours unknown (an unreadable journal) -> wait and re-read". So an unknown becomes the pass that lets a live half-edit be committed. Fix: pass `status, bad` from compose (:664) to neighbours; unknown -> `neighbours: unknown -- no journal`; an `unreadable file` in bad -> `neighbours: unknown -- <that item>`; unparsable lines -> the count line plus `(incomplete)`, as open_text does (:107). One row in test_start_tools.py.

F2 (blocks merge) session_start.py:445-456 `dirty_text()` hands every `writer: hand` carrier to `git status --short --` verbatim. carriers.json carriers are prose for several rows (`the plan or spec files in forge/specs/`, `forge/worklist.yaml, written through ...`); git exits 0 with no output on a pathspec that matches nothing (measured: `git status --short -- "the plan or spec files in forge/specs/"` -> exit 0, empty). Once B7 marks the plan's row `hand` (rule 4 lists the plan's records), a dirty spec file prints `dirty hand files: none`. Fix: a hand carrier that is not an existing path under root -> `dirty hand files: unknown -- carrier is no path: <c>` (the dirty ones still listed). Sibling of the card's "no writer column -> unknown" on the same surface. Row: a prose hand carrier -> unknown.

F3 (blocks merge, AR-13) second readers. `dirty_text` json-loads carriers.json while snapshot.py:40 `carriers()` says it is "The one reader of forge/carriers.json (... session_start.py is the second caller)"; `takes()` (:411-423) json-loads forge/worklist.yaml while worklist.py:104 `read_store` / :80 `parse_store` is its reader (conflict markers, schema `worklist/1`, REQUIRED fields). Divergence: a store with `"schema": "worklist/2"` or a record missing a REQUIRED field -> worklist.py says unreadable, takes() lists takes as fact. Fix: extend snapshot.carriers with the raw rows (or a sibling function in snapshot.py that both callers use) and call `worklist.read_store(root)` (None, None -> {}; error -> None). Name AR-13 in the commit.

F4 (blocks merge, owed) card edge: a session started inside a linked worktree -> block (6) prints `this session runs in a linked worktree: single-writer tools refuse here`. The kept line `worktrees: not swept -- this session runs in a linked worktree` comes from `can_sweep` (:485-491), which returns `(False, "")` for every source but startup: on resume, clear and compact nothing is printed, and the line never says the tools refuse. Fix: one line in compose on every source when `words.linked_worktree(root)` (words.py:330, the one resolver) is true; row: compose on a worktree root, source resume. test_hooks.py:1095 stays untouched.

F5 (blocks merge, owed) Delivers SESSION ID: B2 writes `FORGE_SESSION=<id>` into the harness's per-session env file on every source. session_start.py has 0 hits for `FORGE_SESSION|CLAUDE_ENV_FILE` (positive control: worklist.py 2, journal.py 2). The read half is built (worklist.py:189 `session_of`, journal.py:124), so only the write is left. Fix in `body()` (:703): with a valid `session_id` (journal.SESSION_RE) and the env file named by the harness (`CLAUDE_ENV_FILE`, estimate per the card, the Lead's live K4 measures), append `export FORGE_SESSION=<id>`; no file -> a line `FORGE_SESSION not written: <why>`, never silent. Row via body() with a monkeypatched env in test_start_tools.py.

F6 (blocks the card, fix round after t-2134) rule 5: "Block (2)'s open list prints `<task>@<session>`". open_text (:102-107) prints bare ids. Fix: open_text takes the holder map and prints `t@s`; test_hooks.py:521-525 rows `open: a (result pending)` and `t9 and 2 more` change (the other strings stay substrings). Use the journal.py reader t-2133 builds for `open`, not a second one (S2).

F7 (blocks the card, fix round after t-2134; not in the builder's left list) rule 5: neighbours "replace block (4)'s single previous session line, which parallel sessions make false". compose (:677) still prints `previous(...)` on startup. Input: session A ended last, session C still live -> `previous session: closed <ts>` beside a live neighbour. Fix: drop `prev` from compose/render and `previous()`; test_hooks.py:514, 524-525, 567 change.

F8 (blocks merge, owed) rule 5: worktree rows carry the task state `open@<session> | closed | unknown`. Closed tasks print only `branch not in main`, `removable (not swept: ...)` or a git refusal. The builder's reason (an exact assert) does not reproduce: test_hooks.py:1083 asserts the substring `"(w/done) -- " + want`, and :1094 the substring `-- removable (not swept: resume)`. A suffix keeps both: tree_state (:390-392) `branch not in main; task closed`, and in sweep_row (:476-482) `; task closed` for every row of a closed task. Row in test_start_tools.py.

F9 (fix before merge) test_start_tools.py:70 `text.count("- n") == 5 + 1`: the +1 is the `-- no writer column` substring of the dirty line, not a sixth row. Fix: count the lines that start with `- n` == 5.

F10 (fix before merge) the cut level of block (6) is not killed. The mutant `p.get("nb", ("", ""))[cut >= 1]` at :586 (block (6) cut before the checklist, against the card's "after the checklist") survives by trace: test 1 is under the cap (cut 0), test 2 calls render(p, 4) only. Fix: `assert "neighbours: 0 dirty" in sst.render(p, 3)`.

F11 (fix before merge) the module docstring (:6-25: order (1)-(10), the cut order) and render's docstring (:579-580) do not name the refusals line (never cut), the session line, the neighbours and the dirty hand files and their cut at level 4; test_start_tools.py:2 says it only tests snapshot.py. Fix: add them.

F12 (blocks merge before t-2133 and t-2134 land; the order is the Lead's) REFUSED (:571-575) matches the card byte for byte, but on fa38d6f the code does not refuse what it claims: journal.py:122-131 `pick_session` still guesses the newest file with no session id, and no invented-id or main-checkout refusal exists yet (t-2133, t-2134). Merged alone, the line claims more than any body checks. Fix: merge after both, or in one batch with them.

## Seam and class notes

S1 the REFUSED line and F6 depend on t-2133's journal.py; F6/F7 need test_hooks.py (t-2134 owns it this round): one fix round after t-2134 lands, owns session_start.py, test_start_tools.py, test_hooks.py.
S2 holders() (:397-399) is a session-of-task reader; t-2133 builds `journal.py open` printing `<task>@<session>` (forge/tools/journal.py). After both land one reader stays, in journal.py; F6 calls it.
S3 D-4 (wl-23) adds `prepare` with `issued`; holders() and tree_state's `sent` (:382) read `dispatch` only, so a prepared, not yet launched task would read `state unknown: task never dispatched` and holder `?`. The D-4 designer amendment names both readers (proposed node, owner: the designer of the D-4 amendment, opened by the Lead).
S4 analog outside the diff: words.py:330 `linked_worktree` returns False on a git failure with no `worktree not judged: <error>` line (card rule 4 edge); zone B3/B11, file named for the Lead.

## Spot-checks

- REFUSED equals the card's fixed line: python compare True, 504 bytes; placed after `hooks`, never replaced in render; BOOT never cut (fit :601-617 unchanged).
- git-hooks.jsonl never a neighbour: `not in (sid, "git-hooks")` (:428); row asserts `git-hooks last` absent.
- More than 5 -> 5 and `and N more`: ROWS_MAX 5 (_io.py:22, limits.json); row asserts `- and 2 more`.
- carriers.json with no writer column -> unknown: KeyError path (:453-454); live carriers.json has 0 `writer` hits; row asserts it; absent -> `unknown -- no carriers.json (B7)`, row asserts it.
- Journal file name = harness session id: the live file logs/journal/0e4776ae-....jsonl; `e[1]` is the basename (journal.py:65), ts always a string (journal.py:80), so recent() cannot raise.
- K3/K4/K5: test_worklist.py:311-320 (take, second take refused naming the holder, take-over without reason refused, with reason written, old holder refused naming the new holder and reason, no session id refused), :127, :341 (the lock serialises). K6: :362 refusal; text naming the main script at worklist.py:156-158; cwd never read (ROOT from the script, worklist.py:34, 818).
- D-1: journal.py EVENTS holds no `takeover`; takes() reads `by` from the record.
- CRLF kept: session_start.py 728 lines / 728 CR, test_start_tools.py 76 / 76.
- Builder claim "test_sweep_keeps asserts the exact reason": not reproduced (F8).

## Trail

- Read: dispatch d-2135c.txt; card b14.md; architect queue wl-20, wl-23; session_start.py :1-60, :160-180, :360-720; test_hooks.py :505-534, :1068-1099; journal.py :28-30, :50-135; worklist.py :66-200, :420-460; snapshot.py :40-51; words.py :330-341; carriers.json head; test_worklist.py :338-373; plan AR list (AR-13, AR-27).
- `git diff origin/main...HEAD` (+134 -5, 2 files); `git status --porcelain` empty; merge-base = origin/main = fa38d6f.
- `python -B -c` neighbours('.', [], [], 'me', now) -> `'neighbours: 0 live in the last 24 h'`; REFUSED == card -> `True 504`; ROWS_MAX -> 5.
- `git status --short -- "the plan or spec files in forge/specs/"` -> empty, `exit 0`.
- `grep -ic "claude_env_file|FORGE_SESSION"` session_start.py -> 0; worklist.py 2, journal.py 2.
- `python -B -m pytest forge/tests/test_worklist.py forge/tests/test_start_tools.py -q` -> `88 passed in 22.01s`.
- `python -B -m pytest forge/tests/test_start_tools.py -q --durations=3` -> 2.17 s, 1.38 s, 0.36 s; `3 passed in 5.89s`.
