# Plan review: L-462WAS draft (t-10331WAS) with the Lead's rulings -- critic t-10333WAS

Reviewed: forge/specs/20261215-cal2-L-462WAS-draft.md at 69ffc642, main checkout /home/user/Forge2-for-QAFactory (cloud host, 15.12.2026).

## Verdict lines

- L-462WAS draft (N1 + rulings): blocker -- 3 blocking findings (F1 cap, F2 Q4 not drafted plus an `old` name collision, F3 the never-cut row never reaches cut 4); failure_class: spec
- printed lines true here: fit_with_fixes -- signal, fetch/show road, own-branch road, `not attached` x2 all measured true; the add_repo line omits what this host itself says about the tool (F4)
- off the cloud byte-identical (N1 as drafted): fit -- measured identical, `now:` line masked; under ruling Q4 it no longer holds (F2)
- caps and pins: blocker -- WHERE pin kept, re-read line last, but the cloud start leaves the CAP margin at 80 B at the last cut level and breaks CAP 9500 with a BOOT inside its own ceiling (F1)
- test rows red on today's code: fit_with_fixes -- both red (row 1 AssertionError, row 2 AttributeError at call, not collection); row 2 lacks killing power on the never-cut claim (F3)
- Q1 ruling (CLAUDE_CODE_REMOTE=true): fit -- reproduced: `'true' 'cloud_default'` in a Bash child process; M1 keeps the hook-inheritance measurement
- Q2 ruling (N2 row after a measured host): fit -- the node has a precondition and an executor
- Q3 ruling (read road only): fit -- road measured working; COORDINATOR Parallel writers quote reproduced
- Q4 ruling (old-repo lines on every host): blocker -- accepted but not written into N1, and the sketched code collides with an existing key and function (F2); it also contradicts the dispatch edge "nothing new printed off the cloud", which is the Lead's call
- Q5 ruling (mechanisms.json joins N1's owns): fit_with_fixes -- one writer holds (parts A-D drafts leave the file unchanged); the protects text has to follow Q4, and the cost count goes stale (F6)
- tests (Q5 of the checklist): fit_with_fixes -- 2 rows, one world per test, 0.26 s; F3 blocks
- one road: fit -- the host is a data row (`CLOUD_HOSTS`, read by its variable); Q4(a) puts the host-neutral facts on every host; the other cloud host is node N2 with an executor
- factory node: n/a -- forge hook, no factory/ path
- VARIETY: fit -- an unreadable parent gives `unknown -- <why>`; an unmatched value gives today's output (advice, stated direction of error); nothing blocks a stage
- DUPLICATION AND CONSISTENCY: none found: `os.listdir(parent|listdir(os.path.dirname` over forge/hooks, forge/tools (0 hits; control `os.listdir(`: 9 hits); `add_repo|CLAUDE_CODE_REMOTE` outside specs/logs: 0
- CODE QUALITY: fit -- three functions of 8-12 lines, nesting 1, no noqa, no lambda assigned
- readers: fit_with_fixes -- all 9 non-archive readers `dispatch.py context` names are in section 4's table; replace the Grep estimate with the tool's line (F7)
- base d7ed7de is origin/main: yes (`git rev-parse --short=8 origin/main` -> d7ed7de3; `git ls-remote origin main` -> d7ed7de3...)
- class completeness: walked the never-cut set and the CAP at every cut level (F1), every key of the `compose` parts dict and every module-level name against Q4's sketch (F2), each printed line against this host, the linked-worktree neighbour of `beside` (F5); sibling `hooks_text` t-9637 note: done, fires here (measured)
- probe: none -- plan gate; no runner with `--root` (tool: none yet); red-before runs done on scratch copies instead (trail)

## Findings

F1 (blocks; spec; session_start.py::render/fit, draft N1 (2)-(4)). SURFACE: the 9500-byte start text with a growing never-cut set. Measured on a scratch copy with the draft's exact code: the cloud block is 729 B and never cut. A Lead start here (session id given) today fits at cut 1 (8894 B); with the block it needs cut 4 (9420 B, 80 B slack). Without a session id it is 9475 B (25 B slack). So every cloud start loses the work-list line, and the neighbours line becomes a count (`[cut: 2 live neighbours, dirty hand files]`). The process and worktree rows go too. Input -> wrong output: forge/BOOT.md grown to its own ceiling (budgets.json `boot_page` 6104 B; today 6022), cloud host, resume with a session id -> 9550 B emitted, over CAP 9500. `fit` returns the over-cap text when `bad` is None. The same BOOT off the cloud gives 9442 B. The draft's "the block is small" and edge row 9 (with `boot` = "") never measured a live start. Fix: the block either shrinks to a size that fits, or gets a cut form in `fit`'s order, or both. Two lines of about 350 B would do, with the roads compressed. The cut form would be a last level that leaves one pointer line and keeps the re-read line last. The draft has to state the slack it leaves at BOOT's ceiling and add one row: cloud env, BOOT of exactly the `boot_page` ceiling, then `emitted <= CAP`. Neighbours walked: the hooks line, the `session:` line and the cut markers whose counts change. Each eats the same slack, so the fix has to leave room for them.

F2 (blocks; spec; draft section 5 Q4 and the ruling). Q4(a) was accepted, but N1 still describes Q4(b). Sections 1 and 2 still say "Off the cloud host: nothing new". Edge row 1 still says "byte-equal to today". Test row 1 asserts `sst.WHERE + "\nre-read now" in out` off the cloud. That fails once the old-repo piece stands after WHERE. The exact-output block, docstring item (11), DoD 4 and the Q5 text are all still cloud-only. A weaker builder gets two contradicting specs. The sketch "compose gains `"old": old_text(...)`" collides with names that already exist: `compose` already has the key `"old": old_text(root, now_s, wt)` (process rows), and `def old_text` exists. A literal build either shadows the process function or puts a duplicate key in the dict. With a duplicate key the later value wins. Then `render`'s `p["old"][0]` takes the first character of a string (`-`), and that replaces the `old processes:` line. Fix: redraft N1 under Q4(a) with exact text. That means a new key and function name (for example `"repos"` / `repos_text`), the off-cloud lines and their bytes (about 250, never cut, measured against today's slack of 606 B at cut 1), the edges, both test rows and DoD 4. The dispatch edge "nothing new printed off the cloud" conflicts with Q4(a). Which one stands is the Lead's decision (proposal: Q4(a) stands, and the edge is restated in the redraft).

F3 (blocks; tests; draft N1 test `test_cloud_block_never_cut_and_unknown`). The dict has `boot` = "" and `open` = 9600 B, so `fit` returns at cut 1. The never-cut claim is never exercised at cuts 2-4. A mutant `p.get("cloud") if cut < 2 else None` in `render` survives both rows (traced: row 1's compose fits uncut, row 2 fits at cut 1). Fix: size `boot` from a measured `render(p, -1)`, as test_start_tools.py::test_cards_line_and_cap does, so only cut 4 fits. Then assert the block is whole, a `[cut: ` marker of level 4 is present, and the re-read line is last. This row also carries the F1 limit.

F4 (fix before merge, non-blocking; the attach line). Measured here: `gh api repos/Xartaxana/QAFactory` -> HTTP 403. Its text says "If this session has an add_repo tool (it may be a deferred tool that has to be loaded first), use it to request access ... call add_repo again with access:\"push\"". This confirms the tool name (the draft's section 8 estimate). It also says the tool may be deferred, and a session that does not know that will not find it. Fix: the line reads `... with the cloud host's add_repo tool (it may be deferred: load it by name first); ...`, counted inside F1's size.

F5 (fix before merge, non-blocking; `beside`). In a linked worktree the parent is not the main checkout's parent, so the line prints `not attached` on doubt. Section 6 accepts this, but it contradicts the draft's own invariant (edge row 3: "never `not attached` on doubt"). Fix: when `linked_kind(root)` is not `main`, the state is `unknown -- linked worktree`. `compose` already pays for that call in `linked_line`. Alternatively the spec drops the invariant claim. Which one is the Lead's call.

F6 (fix before merge, non-blocking; forge/mechanisms.json row `forge/hooks/session_start.py`). The Q5 text says "on a cloud host it prints ... the old factory repositories", but under Q4(a) they print on every host. `cost` says "742 nonblank lines of code" (measured 742 today), and that goes stale by about 30 lines. Fix: update both in the same N1 edit.

F7 (non-blocking; section 4). `dispatch.py context --all --owns forge/hooks/session_start.py forge/tests/test_start_cloud.py` gives `113 outside owns` for session_start.py and 0 for the new test file. The draft estimates 16 + 113. Replace the estimate with the tool's line. Every reader the tool names is already answered.

## Seam and class notes

- Part C (L-461WAS draft) adds the transitive import session_start -> ratchets -> ci. Any line another part adds to the start print takes bytes from the same 80 B cloud slack (F1). The redraft should state the slack after all parts land.
- Part A owns forge/tests/test_start_tools.py. N1 only reads its fixture shape. Kept.
- The WHERE pin (`len(sst.WHERE.splitlines()) <= 10`, `<= 1000` B) is kept: WHERE is unchanged. test_hooks.py and test_start_tools.py `-k "session_start or where or cards or merged or block6"` gave 61 passed both ways on the draft code.

## Spot-checks

- Cloud signal: `python -B -c "...os.environ.get('CLAUDE_CODE_REMOTE')..."` -> `'true' 'cloud_default'`. A Bash child inherits it; that the hook inherits it stays M1's measurement.
- hooksPath: `git config --get core.hooksPath` -> exit 1 (unset). The live start line ends `...read CI after each push (gh api actions/runs); merge driver: ok`, so the t-9637 half is done.
- Fetch/show road, run in a fresh shallow scratch repo with the same remote and refspec: `git fetch -q origin claude/land-data-1796856866` took 1.9 s. Then `git show origin/<b>:forge/worklist.yaml | wc -c` -> 617039, owner-words.yaml -> 532029, and `logs/journal/` holds 10 entries. M1 step 2 on the main checkout -> `True`. In foreign_write, `main_rule` and `judge` pass both commands. Positive control: `git switch other` -> refused, letter `b`.
- Old-repo roads: `ls -la /home/user` shows only this checkout, so `not attached` x2 is true. Network check impossible here (403, see F4). The names rest on their carriers: retro 5c534ac3 Q1, owner-words "old forge repository Forge-for-QAFactory (frozen 25.11.2026)", the legacy scenarios report with 18 links to github.com/Xartaxana/Forge-for-QAFactory, and the scout map `/home/user/qafactory` holding `qa-factory/scripts/...`. "lands beside this checkout" rests on carriers: estimate, not verified.
- COORDINATOR Parallel writers: "keeps its records on its own branch; the holder lands it by `git merge <ref>`" -- present.
- Off-cloud identity: today's output and the draft's under `env -u CLAUDE_CODE_REMOTE` are both 9183 B, and `diff` with the `now:` line masked is empty.
- Red-before (draft rows written verbatim into a scratch file). On today's main-checkout code: 2 failed. Row 1 fails with `AssertionError` on the old-factory lines, row 2 with `AttributeError: ... no attribute 'cloud_text'` (raised at the call, not at collection). On the draft code: 2 passed, 0.26 s.

## Trail

Read: the draft (whole); the brief (parts E and every-part, seams lines); session_start.py (docstring and constants, hooks_text, driver_text, old_text, REFUSED/WHERE, render, enc/emitted/fit, linked_kind/linked_line, compose); test_hooks.py (where block, crash_and_cap pad); test_start_tools.py (head, block6); mechanisms.json (session_start row); budgets.json; foreign_write.py (judge, load_roots, main_rule); _io.py (main_checkout); .claude/settings.json and .codex/hooks.json (SessionStart); retro a7f77d62 Q1 (3), 5c534ac3 Q1; the scout map line 3; SOURCES.md line 3; COORDINATOR Parallel writers; the sibling drafts (Grep for mechanisms.json and session_start).

Commands (scratch: /tmp/claude-0/s/474157687736/scratchpad/t-10333WAS-1 and -2, a cp -a copy of the checkout; nothing written to the main checkout):
- `env | grep ^CLAUDE` -> CLAUDE_CODE_REMOTE=true, CLAUDE_CODE_REMOTE_ENVIRONMENT_TYPE=cloud_default
- today's hook on the copy, resume, both ways -> `keep rc=0 bytes=9183 cuts=3`, `unset ... bytes=9183`, `same`
- the draft code applied to the copy -> `keep bytes=9475 cuts=[cut: open list|[cut: work list|[cut: names|[cut: names|[cut: 2 live neighbours, dirty hand files|`; `unset bytes=9183`; `off-cloud identical (now line masked)`
- render per cut level with sid -> `cloud block bytes 729 lines 6`; `cut 1 with block 9624 without 8894`; `cut 4 with block 9420 without 8690`; `slack at cut 4 with block: 80`
- BOOT at 6104 B on the copy -> `keep bytes=9550`, `unset bytes=9442`; BOOT restored from a byte copy, sha256 4a003db405aa34af equal to the main checkout's
- pytest DoD 3 on the copy -> `61 passed, 329 deselected` (as is) and `61 passed, 329 deselected` (`env -u CLAUDE_CODE_REMOTE`)
- the draft rows on today's code -> `2 failed in 0.28s`; on the draft code -> `2 passed in 0.26s`
- `dispatch.py context --all --owns ...` -> `113 outside owns` / `0 outside owns`
