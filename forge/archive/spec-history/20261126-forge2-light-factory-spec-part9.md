# History taken out of 20261126-forge2-light-factory-spec-part9.md (pass 3, R2 (a), D-57HOU, 09.12.2026)

Moved verbatim; never edited again; answers only "why".

## Revision r1

One line per finding or decision: `<id> -> change -> section`. Every card and section 1 are touched, so the file is rewritten whole (designer rule 8 (d)); the forks F190-F196 stand as written.
- t-1973 F1 -> `read_input` takes a form (`json`, `lines`, `none`); a missing session id only skips `hook_failed`; session start runs as `startup` on no payload; pre-commit reads no stdin; pre-push empty = nothing to push -> B17 (a), K1, K2, edges, test; B19 Delivers
- t-1973 F2 -> key `start_budget_s`, a timeout on every git call, the sweep last and stopped before the budget with its line -> B17 (c), (e), limits, K7, K8, edges
- t-1973 F3 -> step (0): a `prunable` worktree kept `folder gone` before any removal -> B17 (e), K7
- t-1973 F4 -> ignored paths counted on the removed row, residual named -> B17 (e), K7, edges
- t-1973 F5 -> the task state and the branch re-read right before the removal (FH-3109 carried) -> B17 (e), K7, edges, section 4
- t-1973 F6 -> the 24 sweep rows FH-3090..3113 re-judged, each with a reason -> B17 rows
- t-1973 F7 -> parent mark per row, head = executable basename + arguments cut at 64, linked-worktree roots matched with a separator, a COORDINATOR duty line -> B17 (d), K6; B21 line 10
- t-1973 F8 -> both amends of B14 rule 6 and section 1 dropped -> B17 amends
- t-1973 F9 -> one fallback text for session start, B2's edge amended to it -> B17 (a), amends
- t-1973 F10 -> steps get the stdin text, the hook's argv and a per-step timeout; release step before `ci.py` -> B17 (b), K3
- t-1973 F11 -> key `stdin_max_bytes` AT/BEYOND; a terminal stdin is never read -> B17 (a), limits, K1, edges
- t-1973 F12 -> `worktrees:` rows on `resume|clear|compact` evaluated read-only -> B17 (e), K7
- t-1973 F13 -> rule (1b): refuse a push publishing commits reachable from `local/*` or `refs/original/*` and not from main; B8's `cb9d29e` push struck -> B19 Delivers, amends, K6
- t-1973 F14 -> K3 accepts `rev-parse` empty or is-ancestor exit 1; 3 roots measured -> B19 K3, amends
- t-1973 F15 -> one wrapper clause amending B14 rule 3 (ten heads, 8 deep, deeper refused); H9 rows corrected -> B19 amends, H9 paragraph, rows
- t-1973 F16 -> B14 rule 5's `refused here:` line names the push refusals -> B19 amends
- t-1973 F17 -> the door of (1) is the cherry-pick rebuild -> B19 Delivers
- t-1973 F18 -> FH-1070 reason and residual; FH-1071 carried differently by B20 (d) -> B19 rows
- t-1973 F19 -> a shallow clone is refused, cannot judge -> B19 Delivers, K7, edges
- t-1974 F1 -> `--run` required when any dispatch in the window is `role:builder` or of unreadable role; window per F198 -> B18 (a), K1; section 3
- t-1974 F2 -> the witness runs in the worktree of `w/<task>` (else `--root`), gains `tree` and `head`; acceptance before the fast-forward -> B18 (a), K7; B21 line 4
- t-1974 F3 -> held owns: exit 1 with a door, component comparison, ` (new)` stripped, journal line before `check`, accepted-not-merged still held -> B18 (e), K5, edges
- t-1974 F4 -> URLs and path-plus-description entries, exit codes and doors, the 200 door; FH-6046 carried differently -> B18 (d), K4, rows
- t-1974 F5 -> width cut is new in `trim.py`, a block reader bounds memory, stderr merged, background door, test row resized -> B18 amends, edges, test
- t-1974 F6 -> no new rule lines: cases on fr:A13, fr:A7 and B14 rule 3's push line; builder rejects only -> B18 (c), (f), amends; B21 lines 6, 9
- t-1974 F7 -> `dod` stored on `dispatch`, a differing run printed at accept -> B18 (a), K7
- t-1974 F8 -> dead scanner judged before the stale rule; `--update` empties a file only with `--record` -> B20 (d), K4
- t-1974 F9 -> repo-root absolute paths resolved repo-relative (key `local_roots`), other absolute paths not judged -> B20 (e), amends, K6
- t-1974 F10 -> the reason rule on `allow` and baseline rows only -> B20 (c), amends
- t-1974 F11 -> scan roots in the basis, one basis raise line, another Python minor exit 3 -> B20 (b), K2
- t-1974 F12 -> closed suffix list, bare names by basename, judged word by word -> B20 (e), K6
- t-1974 F13 -> `budget-raise:` alias dropped; W-id residual named; FH-6083 red with its hint, carried differently -> B20 amends, (c), edges, rows; section 4
- t-1974 F14 -> line 7: the readers clause, the door `seventh: <why>`, the world-1 case, the record as the first landing step -> B21 line 7, tempo paragraph, K5, edges
- t-1974 F15 -> fr:B3 moves to CLAUDE.md in C1-1's carry map -> B21 amends, line 5
- t-1974 F16 -> the BOOT pointer line dropped -> B21 amends, owns; B17's own pointer per F197
- t-1974 F17 -> five records, B11's `add`/`set` form, FH-4047 and FH-4048 in R3 -> B21 title, records, rows, K4
- t-1974 F18 -> H20's 14 rows accounted; line 8's case FH-2093; FH-6049 carried differently -> B21 rows, line 8
- t-1974 F19 -> C1-1 admits `FH-<n>` as a case -> B21 amends; table total
- F197 (new) -> B17's start pointer line goes to CLAUDE.md (B21 line 11), not BOOT -> B17 amends, B21 table; section 3
- F198 (new) -> the witness window ends at the task's last `accept` -> B18 (a); section 3


## 7. Trail

- Read whole (r0): the themes file (40 themes, verdicts); spec part 5 (B14, rule 6); part 8 (form, B16); part 4b B1-B6; part 4b-4 B12-B13; part 4b-2 B7-B9; plan records 01:23, 01:38, 01:45, 01:58 (from the named heading lines); `forge/tools/journal.py`, `dispatch.py`, `snapshot.py`, `ci.py`, `trim.py`.
- Read in part (r0): part 2 C1-1..C1-7 (lines 80-152); `forge/specs/recon/20261125-forge2-recon-forge-rules.md` rows A1-A32, B1-B4 (to find which rules C1-1 already carries: fr:A1, A4, A7, A11, A13, A30, B3); the six ledgers by row id only (Grep `^\| FH-(ids)` with the first five cells, per theme): every not-found row of H3, H4, H7, H13, H17, H32, H34, H6, H8, H23, H35, H36, H40, H9, H38, H10, H21, H30, H37, H1, H15, H18, H26, H27, H2; the `tools/worktree_sweep.py` rows FH-3090..3113. Not read: the rows of H11, H14, H39 (work-list themes: carried whole into records by their ids from the themes file); any `runs/` folder.
- Measured by me (r0): Glob `forge/hooks/**` in forge 2 -> no files, positive control the same Glob form `forge/tools/*.py` -> 5 files; `journal.py`: `EVENTS`, `NEEDS_TASK`, `CLOSING`, `NOTE_MAX` 300, `SESSION_RE` 1-128, `take_lock` fixed 10 s wait, `ts` UTC by the tool; `snapshot.py`: per-call `timeout=60`, mode x, "no journal lines" for an absent journal; `trim.py`: no importable function (only `main`); `dispatch.py`: `ROLES`, fence and quote skip, no path existence check; F86 (a) fast-forward merge road (part 4b-2).
- r1 read: verdicts t-1973 and t-1974 whole; plan headings `^### 26.11.2026` (Grep: 17 records) and records 01:58, 02:07, 02:13, 02:24 (lines 3380-3527); old forge `PROJECT.md` item 12 of «Командная работа» (lines 185-191 only); part 5 B14 (lines 66-81); part 4b-2 B8 (12-22); part 4b B2, B3 (62-79); part 2 C1-1..C1-5 (83-131); part 4b-3 B11 (41-49); part 4b-4 B13 (13-20); themes H9 (85-91) and H20 (184-190); ledger rows by Grep: FH-3090..3113 (`forge-hooks.3.md` 101-124), H20's 14 rows (`forge-hooks.2.md` 94-107, `forge-hooks.4.md` 140), FH-1070, 1071 (`forge-hooks.1.md` 81-82), FH-6053, 6105, 6113-6117, 6122-6124 (`forge-hooks.6.md` 64, 116-135); `journal.py` Grep `def take_lock|LOCK_WAIT|def open_tasks` -> `LOCK_WAIT_S = 10` (line 34), `take_lock(path)` (line 108, no wait parameter yet).
- r1 measured by me: Grep `FH-3090|FH-3112|FH-2083|FH-4129|FH-6053|FH-1070` over the themes file (ids are upper case; the call is case-sensitive) -> FH-2083, FH-4129 (line 189), FH-6053 (333), FH-1070 (351), and no line for FH-3090 or FH-3112: the sweep rows sit in no theme (positive control: the same call found the other four ids), hence B17's separate sweep rows line.
- `facts:` used (the Lead's, r1): 19 findings in each verdict; their verdict lines; 7 `## ` sections in r0; last fork F196; plan record line 3486 (02:24); forge 2 refs `refs/heads/local/pre-email-rewrite`, `refs/heads/local/pre-name-rewrite`, `refs/original/refs/heads/main`. Measurements quoted from t-1973 (not re-run by me, no shell): 3 old roots and exit 128 x3; `git worktree remove` on gone, locked, untracked, ignored, clean worktrees; pre-push stdin of sha and `refs/original` pushes; `main` = `origin/main`, root `c19d2ff`, `cb9d29e` the root of `local/pre-email-rewrite`.
- Estimates (the Lead measures): the harness showing a PreToolUse/SessionStart context line; the harness's SessionStart hook timeout (60 s) and hence the 30 s start budget; a large Write payload under 16 MiB; the process-list time per start (B17 K8); the harness's background mode for a long accept run; rule-line bytes; the record texts under 500 characters; this file's size: `python -B -c "import os,sys;print(os.path.getsize(sys.argv[1]))" docs/tasks/specs/20261126-forge2-light-factory-spec-part9.md` (over 40000 bytes; not split, by the dispatch).
- DoD (r0): `grep -c -E '^### (B17|B18|B19|B20|B21) ' docs/tasks/specs/20261126-forge2-light-factory-spec-part9.md` -> 5. DoD (r1): `grep -c -E '^- t-197(3|4) F[0-9]+: ' docs/tasks/specs/20261126-forge2-light-factory-spec-part9.md` -> 38 expected.
- Noticed, not in scope: (1) H20's verdict names B21 but the brief's list omits it (F194); (2) H5's verdict names B16's `AGENTS.md` and H19's names B3 -- both already in their cards; (3) C1-1's carry map already holds fr:A4, A7, A11, A13, A30 -- B21 extends them; (4) `journal.py`'s `pick_session` guess at the newest file is B14's to withdraw (sibling); (5) r1: B8's Order phrase, once `cb9d29e` is struck, reads "no push but of `main` before C1-5's scan and `ci.py` are placed" -- t-1973 measured `main` = `origin/main` with 30 commits, so pushes of main already happen; whether B8's order should say so in other words is the Lead's reconciliation at the "amended by" pass; (6) r1: the old forge's door name was `budget-skip:`; line 7's `seventh: <why>` is the Lead's choice in the dispatch of t-1975.


## Fix round 2026-11-26 (r1)

- t-1973 F1: fixed at B17 (a) input forms and `guard` (session start runs as `startup`, missing session id only skips `hook_failed`, pre-commit form `none`, pre-push `[]` passes), K1, K2, edges, test; B19 Delivers (form `lines`, empty passes)
- t-1973 F2: fixed at B17 (c) start budget and `git_timeout_s`, (e) step (3) and the sweep last, section 4 defaults, K7, K8, edges
- t-1973 F3: fixed at B17 (e) step (0) `prunable` -> kept `folder gone`, K7; section 4
- t-1973 F4: fixed at B17 (e) ignored paths counted on the removed row, K7, edges residual
- t-1973 F5: fixed at B17 (e) step (2b) re-read of task state and branch, K7, edges residual; section 4
- t-1973 F6: fixed at B17 second rows line (FH-3090..3113 re-judged, each with a reason)
- t-1973 F7: fixed at B17 (d) parent mark, head basename cut at 64, worktree roots with a separator, WHO ACTS; B21 line 10; K6
- t-1973 F8: fixed at B17 amends (both B14 amends dropped; section 5)
- t-1973 F9: fixed at B17 (a) the `session_start` line and B17 amends of B2's edge
- t-1973 F10: fixed at B17 (b) `run_steps` with stdin, argv and per-step timeouts, the release step before `ci.py`; K3
- t-1973 F11: fixed at B17 (a) `stdin_max_bytes` and the terminal rule, section 4, K1, edges (the 64 MiB edge replaced)
- t-1973 F12: fixed at B17 (e) OTHER SOURCES read-only rows, K7
- t-1973 F13: fixed at B19 Delivers (1b) CONTENT and its invariant, amends of B8 (`cb9d29e` struck), K6, test, cost
- t-1973 F14: fixed at B19 K3 (empty `rev-parse` or exit 1) and amends (3 roots measured)
- t-1973 F15: fixed at B19 amends (B14 rule 3 wrapper clause, 8 deep, deeper refused; B14 K9 rows), the H9 paragraph, rows line
- t-1973 F16: fixed at B19 amends of B14 rule 5's `refused here:` line
- t-1973 F17: fixed at B19 Delivers (the cherry-pick rebuild door of (1) and (1b))
- t-1973 F18: fixed at B19 rows line (FH-1070 reason and residual; FH-1071 carried differently by B20 (d)); section 4
- t-1973 F19: fixed at B19 Delivers SHALLOW, K7, edges; section 4
- t-1974 F1: fixed at B18 (a) WHEN REQUIRED and K1; the window is F198 (b), the recommended option (fork F198)
- t-1974 F2: fixed at B18 (a) WHERE IT RUNS, `tree` and `head`, acceptance before the fast-forward, K7; B21 line 4
- t-1974 F3: fixed at B18 (e) ORDER, component comparison, ` (new)` stripped, accepted-not-in-main held, exit 1 and its door; K5; edges
- t-1974 F4: fixed at B18 (d) URL and first word, exit codes and doors, the 200 door; rows (FH-6046 carried differently); K4
- t-1974 F5: fixed at B18 amends (`trim.py` width cut is new, `read_lines`), (a) stderr merged, edges (background door), test row (10^6 lines plus one 10 MB line)
- t-1974 F6: fixed at B18 (c) builder rejects only, (f) and amends (cases on fr:A13, fr:A7, B14 rule 3's push line; no new rule text); B21 lines 6 and 9
- t-1974 F7: fixed at B18 (a) DOD MATCH (`dod` stored, differing run printed), K7
- t-1974 F8: fixed at B20 (d) DEAD SCANNER before the stale rule and `--update --record`, K4, test
- t-1974 F9: fixed at B20 (e) absolute paths (`local_roots` and this root resolved, others not judged), amends of B13, K6, edges
- t-1974 F10: fixed at B20 (c) reason rule on `allow` and baseline rows only, amends of B13, K6
- t-1974 F11: fixed at B20 (b) `roots` in the basis, one basis raise line, another Python minor exit 3; K2
- t-1974 F12: fixed at B20 (e) closed suffix list, basename resolution, word by word; K6
- t-1974 F13: fixed at B20 amends and section 4 (alias dropped), edges (W-id residual), (c) and rows (FH-6083 carried differently)
- t-1974 F14: fixed at B21 line 7 (readers clause, door `seventh: <why>`), the tempo paragraph (record first, 2026-11-16, carrier naming both dates, world-1 case from 02:24 item 3), K5, edges
- t-1974 F15: fixed at B21 amends (C1-1 carry map: fr:B3 to CLAUDE.md without "verdict JSON") and line 5's home
- t-1974 F16: fixed at B21 amends, owns and cost (BOOT pointer line dropped); B17's own BOOT pointer moved to CLAUDE.md per fork F197
- t-1974 F17: fixed at B21 title (five records, H30), records R1-R5 in B11's `add`/`set` form, R3 rows with FH-4047 and FH-4048, rows line, K4
- t-1974 F18: fixed at B21 rows line (H20 14 carried differently), line 8's case FH-2093, FH-6049 carried differently
- t-1974 F19: fixed at B21 amends (C1-1 case list and K3 admit `FH-<n>`) and the table total (3090 B, about 3.1 KB)

