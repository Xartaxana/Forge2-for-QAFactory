# t-2135 critic re-review: B14 block (6) fix round 1 (9658f19 over 1b4cb2f)

forge/hooks/session_start.py fix round 1: blocker -- F3 half open (carriers.json second reader, needs snapshot.py), N1 an all-unparsable neighbour file reads `0 live`, N2 `changed since read: task open@s; task closed`
forge/tests/test_start_tools.py rows: fit_with_fixes -- F9, F10 fixed; N3 the body() wiring of F5 not killed; N1 `(incomplete)` not killed
F1: fit_with_fixes -- no journal and an unreadable file -> `neighbours: unknown`, rows present; residual N1
F2: fit -- a hand carrier that is no existing path -> `unknown -- carrier is no path: <c>`, the dirty ones still listed; row present; a deleted hand file also reads unknown (safe side)
F3: blocker (half) -- takes() now calls worklist.read_store (fixed, row: schema worklist/2 -> `takes ?`); dirty_text still json-loads carriers.json (second reader, AR-13); next round below
F4: fit_with_fixes -- the line prints on every source from words.linked_worktree, the same test the tools refuse by (worklist.py:156, words.py:384); N4 the call runs outside START_BUDGET_S
F5: fit_with_fixes -- `export FORGE_SESSION=<id>` appended on every source, invalid id and no env file each a note on the session line, never silent; N3
F8: blocker -- the tag is right for open, closed, unknown and the git-failure row, wrong after a re-read (N2)
F9: fit -- counts lines starting with `- n` == 5
F10: fit -- `render(p, 3)` keeps `neighbours: 0 dirty`; the mutant `[cut >= 1]` now fails that assert (by trace)
F11: fit -- module docstring (8b) and the cut order, render's docstring, the test file docstring
held fixture (worklist/1 with REQUIRED fields): fit -- the reader changed to read_store, the fixture is now a store read_store accepts, and `takes L-7` still traces to the record `by: nb1`; the row stays a true test
test_hooks.py env-file risk (builder's finding): not reproduced today, latent -- 0 session_start rows pass a session_id (S5); the fixture fix goes in the round that owns test_hooks.py
tests (Q5): fit_with_fixes -- N1, N3 surviving mutants by trace; no duplicate row; budget: 3 block (6) rows, file 89 passed with worklist in 14.29 s
DUPLICATION AND CONSISTENCY: blocker -- F3 half (session_start.py dirty_text vs snapshot.py:40 carriers); `; task closed` written in two places (tree_state :396 and sweep_row :501), folded into N2
CODE QUALITY: fit_with_fixes -- sweep_row :500-501 a two-level conditional expression over a backslash continuation (N2 fix makes it a function); no function over 60 lines or 3 levels
one road: none found -- grep of the diff for language, runner and project names: none; `git-hooks` is the card's own name
VARIETY: blocker -- N2 (an unknown after the re-read printed `task closed`), N1 (a neighbour with no parsed line counted as none); N4 a hung git delays the start past its budget
architecture: commit names AR-13, AR-27 (checked); AR-13 still touched by F3 half; AR-27 by N1, N2
ratchets: no ratchet row in the diff; forge_code 6094 > 6000 waits for the owner (L-31), named in the commit; no CI run (no push)
class completeness: surface = an outside value turned into a block (6) line; axes walked: absent, unreadable, partly and wholly unparsable journal; carrier prose, carrier deleted, carrier non-string, carrier `""`; store absent, broken, wrong schema; sid absent, invalid, env file absent, unwritable; re-read after the first read; git slow or failing in the new call
probe: none -- no mutation runner with `--root` in forge 2 (tool: none yet); N1, N3 mutants by trace, N2 by a direct call
failure_class: spec (F3 half: snapshot.py not in owns) and capability (N1-N4)

## Findings

F3 rest (blocks merge, AR-13; next round) the smallest fix is in forge/tools/snapshot.py: a function beside carriers(), e.g. `carrier_rows(root) -> (rows | None, error)` returning the raw dicts, absent and malformed told apart by error text (`forge/carriers.json absent (B7)` / `... malformed: <exc>`); carriers() formats from it, so one reader stays. session_start.py dirty_text calls it: absent -> `unknown -- no carriers.json (B7)`, malformed or a row without `writer` -> `unknown -- no writer column ...` (the KeyError per row stays in dirty_text). Owns: forge/tools/snapshot.py, forge/hooks/session_start.py; the row is in test_start_tools.py (snapshot rows already live there). The docstring at snapshot.py:41 changes to name dirty_text as the third caller.

N1 (blocks merge; fix before merge) session_start.py:439-449. A neighbour file with lines but none that parse (one broken line written by a killed session) has no entry with an object, so it never reaches `last`. Input: `neighbours('.', [], [], 'me', now, 'incomplete', ['unparsable line 1 in nb.jsonl'])` -> `'neighbours: 0 live in the last 24 h (incomplete)'` (run, Trail). Card rule 6 lets the Lead commit main-checkout paths only on no live neighbour; a session nobody can read is unknown, not 0. Fix: a file named in an `unparsable line N in <name>` item whose stem has no parsed entry (and is neither sid nor `git-hooks`) -> `neighbours: unknown -- no readable line in <name>`. The ` (incomplete)` suffix has no row (mutant: the suffix dropped survives: the F1 row returns early on its unreadable item, block6 fixtures are clean); add one assert for each.

N2 (blocks merge) session_start.py:500-513. The tag is computed from the first read and kept when the re-read changes the state. Witness: sweep_row with the re-read returning `task open@s2` -> `- C:/x/wt (w/t-5) -- changed since read: task open@s2; task closed`; returning `state unknown: journal incomplete` -> `... changed since read: state unknown: journal incomplete; task closed`. test_hooks.py:1093 drives exactly this path (a dispatch between reads) and asserts only the substring. Fix: one function `task_tag(why)` (open@ -> "", state unknown but git failed / folder gone -> `; task unknown`, else `; task closed`), applied to `again` in the changed branch, and tree_state :396 back to `branch not in main` so the tag is written once (the endswith strip at :511 goes). Row in test_start_tools.py: sweep_row with tree_state stubbed for the re-read.

N3 (fix before merge) test_start_tools.py:97-104 tests write_session_env alone; the door is body(). Mutants by trace: body() passing `""` for env_note, or the write_session_env call dropped, survive every row (no row calls sst.body with a session id; test_hooks.py rows send no session_id). Fix: one row `sst.body({"source": "resume", "session_id": "s-1"}, "", root)` with CLAUDE_ENV_FILE monkeypatched to tmp: env file holds the line and capsys shows `session: s-1`; with the variable deleted the output holds `FORGE_SESSION not written: no CLAUDE_ENV_FILE`. The four direct asserts can then shrink to the invalid-id one.

N4 (fix before merge) session_start.py:692-695 linked_line calls words.linked_worktree: two `git rev-parse` with timeout 20 s each and no `spent()` check, while the module docstring says "Every call shares START_BUDGET_S; a call past it prints `not collected: start budget`". A hung git adds up to 40 s past the budget, against K1. Fix: `if spent(): return "linked worktree: not judged: not collected: start budget"` before the call. The silent False on a git failure is S4 (words.py, already named).

F5 judged: append on every source is right: identical lines on compact are harmless and the last line wins when `clear` or `resume` brings a new id (card edge "a session whose harness id changed"); an overwrite would drop other hooks' lines. The invalid-id case prints the clipped id with ` (FORGE_SESSION not written: no valid session id)`; the absent id prints `unknown -- no session id ... (FORGE_SESSION not written: ...)`; an OSError names the error. No finding beyond N3.

## Seam and class notes

S1 F6, F7, F12 stay for the round after t-2133 and t-2134 land (the Lead's order); F3 rest joins it or goes alone, owns snapshot.py.
S5 test_hooks.py env-file risk: write_session_env runs only with a valid session_id; test_hooks.py start() (:497-498) sends `{"source": ...}`, :591 `body({})`, :1141 `{'source':'startup'}`: 0 rows reach the write today (positive control: `session_id` has 12+ hits in other hooks' rows of the same file). CLAUDE_ENV_FILE is unset in this worker's Bash (measured). Latent for the first row that adds a session id (the F6 round may). Fixture fix: an autouse fixture in forge/tests/test_hooks.py `monkeypatch.delenv("CLAUDE_ENV_FILE", raising=False)`; it reaches the subprocess rows too, since run() copies os.environ at call time (test_hooks.py:59). Executor: the round that owns test_hooks.py (F6/F7).
S4 still open (words.py linked_worktree silent False on a git failure, zone B3/B11).

## Spot-checks

- F1 rows: `neighbours(..., "unknown", [])` and the unreadable item; journal.py:72 writes `unreadable file <name>`, the prefix matched.
- F3: read_store (None, None) on an absent file -> data None -> `{}`; any error -> None -> `takes ?`; parse_store checks schema, REQUIRED, conflict markers (worklist.py:80-101), no seal, so the fixture without a seal is valid.
- F4: tools refuse by words.linked_worktree (worklist.py:156, words.py:384), so the line claims what the tools do; render never cuts `lw`.
- F8: git-failure row after merge-base is a closed task (tree_state :392-397 reaches merge-base only with journal ok and the task closed and dispatched): tag `; task closed` correct.
- CRLF kept: session_start.py 788/788, test_start_tools.py 104/104.

## Trail

- Read: dispatch d-2135g.txt; verdict t-2135-b14-start-block.md; card b14.md (Delivers, rules 4-5, edges); `git diff 1b4cb2f 9658f19` (+119 -31, 2 files) and its commit message; session_start.py :375-560, :567-572, :692-789; test_start_tools.py whole; journal.py :59-96; worklist.py :78-113; snapshot.py :40-51; words.py :330-341; test_hooks.py :58-70, :497-498, :545-556, :686-725, :1136-1150.
- `git status --porcelain` empty before work; head 9658f19.
- `echo ${CLAUDE_ENV_FILE:-unset}` -> `unset`.
- `grep -n "session_start|sst.body" test_hooks.py`: start() payload source only; `grep "task unknown|task closed|changed since read"` -> test_hooks.py:772, :1093, test_start_tools.py:96.
- `python -B -c` sweep_row with tree_state stubbed -> `'- C:/x/wt (w/t-5) -- changed since read: task open@s2; task closed'`, `'... changed since read: state unknown: journal incomplete; task closed'`, `'... state unknown: no task in branch name; task unknown'`; neighbours incomplete -> `('neighbours: 0 live in the last 24 h (incomplete)', '[cut: neighbours, dirty hand files]')`.
- `python -B -m pytest forge/tests/test_worklist.py forge/tests/test_start_tools.py -q` -> `89 passed in 14.29s`.
