# History taken out of 20261125-forge2-light-factory-spec-part5.md (pass 3, R2 (a), D-57HOU, 09.12.2026)

Moved verbatim; never edited again; answers only "why".

## Revision r1 (t-1967, fix round, 26.11.2026)

- t-1949 and t-1966 findings naming A24, A25, B14 -> one line each in `## Fix round 2026-11-26` at the end (the dispatch's form) -> A24, A25 (status line only), B14 (rewritten whole), sections 1, 3 (F154, F155), 4, 5, 6, 7.
- plan record 26.11 01:58 «счёт строк гейтов» -> the frame holds 39 gate rows, 44 with part 4's five, one under F9's 45; the A24 argument "45 reached" replaced -> sections 1, 4, F108 (c). Spec walk (08.12.2026; apply review t-9607 S-a): after X7 the frame holds 40 gate rows, with part 4-3's five 45, exactly F9's ceiling (`forge/budgets.json` `gate_rules` 45) -> sections 1, 4, F108 (c) carry that count.
- plan records 26.11 01:38, 01:45 -> A25 deferred whole; one status line under its heading -> A25.

Spec part 5: three cards -- A24 r2, A25, B14 (t-1946, F19; r0, 26.11.2026; r1 t-1967). AMENDMENT by pointer to the light-factory spec in `C:/QAFactory/forge2-repo/forge/specs/` (frame, parts 2-4b): each card's `amends:` names the card and key it changes; the Lead applies them at the "amended by" pass and copies this file into forge 2 (C0-1, B13). Intent: the plan's last record `### 25.11.2026 ≈ 23:50` (the owner's replies of about 23:35 and later), its point 1 -> A24 r2, point 6 -> A25, point 4 -> B14; it wins over every earlier text. References by key (card id, fork id, plan record by its heading time), never by line number (B13). Paths relative to `C:/QAFactory/forge2-repo/` unless absolute; `f/` = `factory/`.


## 7. Trail

- Read whole: the plan record `### 25.11.2026 ≈ 23:50` (points 1-6 and the phase-0 lines); spec part 4-3 (A36 r1, F70-F76, F90, fix rounds r1-r4); part 4 (A1-A6); part 4-2 (A7-A23); part 3 (C3-1..C3-8); part 3b (C4-1..C4-8); part 4b (B1-B6); part 4b-2 (B7-B10, F80-F89, F100); part 4b-3 (B11); part 4b-4 (B12, B13, F101-F106); the frame (sections 1-9). Read in part: part 2 C1-1..C1-7 and F15-F23; part 2b C2-1..C2-5; plan records 20:50 (Q9) and 22:12; old forge COORDINATOR.md rule 4, rule 4a, Routing log and SHAPES; PROJECT.md «Командная работа»; docs/TEAMWORK.md whole (the source chosen from: no-silent-reuse, one writer per shared file, ids never reused, a collision counted as two tasks -- carried; piles, takes of batches, freezing, zones, letters, merge validator -- not carried).
- Measured by me: `C:/QAFactory/forge2-repo/forge/tools/journal.py` read (card line C1-4; session from `--session`, else `FORGE_SESSION`, else the newest file -- the residual its docstring names; OS lock on `logs/journal/.lock`; `--task` free text, no issuer); `logs/journal/.gitignore` holds `.lock` only (journal files are tracked); Glob: no `CLAUDE.md`, `forge/COORDINATOR.md`, `forge/BOOT.md`, `forge/worklist.yaml`, `forge/hooks/` in forge 2 yet, positive control the same Glob found `forge/tools/journal.py` and `forge/specs/SOURCES.md`; fork ids `F10[7-9]|F11[0-9]` in `forge/specs`: 0, control `F10[0-9]` same tool and path: 48 hits -> F107 is the next free id; B11 holds no "taken by" field (Grep `taken_by|take |in_work` -i -o: the `take ` hits are "writes take a lock", "`add` and `set` take", "take road 2").
- `facts:` used (the Lead's): A36 r1 home part 4-3; F90 there; C1-1's map carries fr:A7-A11; journal names its session from `FORGE_SESSION`; B11 `--for architect`; no spec file speaks of a replay; last fork F106; the plan's record; the handoff absent.
- Estimates (the Lead's commands or probes): the harness's per-session environment file for SessionStart hooks (B2 K4 live probe); the harness refusing a write of a file changed since read (B14 K7, two live sessions); hooks of a worktree worker resolving to the main checkout's scripts in forge 2 (one dispatched builder, its hook journal line's file); this file's size: `python -B -c "import os,sys;print(os.path.getsize(sys.argv[1]))" docs/tasks/specs/20261125-forge2-light-factory-spec-part5.md` (written to stay under 40000 bytes).
- DoD: `grep -c -E '^### (A24|A25|B14) ' docs/tasks/specs/20261125-forge2-light-factory-spec-part5.md` -> 3 expected.
- r1 (t-1967): read whole the verdicts `reviews/t-1949-forge2-plan-two-looks.md` and `reviews/t-1966-forge2-plan-b14-b16.md`; the plan records 26.11 01:23, 01:38, 01:45, 01:58 (Read from lines 3144, 3237, 3320, 3380 to 3455 only); part 6 (forge-repo copy) A26 lines 26-50 (the `--tried`, `open`, X4 and cut forms this round cites); part 4-3 by Grep `plan:exploration` (the goal row form: `findings` `kind: beyond`, `about: plan:exploration`, no outcome named); part 2 by Grep `pre-push` (the hook file `forge/hooks/git/pre-push`, F14's not-pushed world); `forge/tools/journal.py` lines 37-106 (`open_tasks` reads every file and lets a later dispatch reopen; `pick_session` excludes `git-hooks.jsonl`). DoD of r1: `grep -c -E '^- t-19(49|66) F[0-9a-z]+: ' docs/tasks/specs/20261125-forge2-light-factory-spec-part5.md` -> 14 expected. This file's size after r1 is above 40000 bytes (it was 45560 before); not split, by the dispatch's non-goal.


## Fix round 2026-11-26

- t-1949 F4: fixed at A24, amends (frame 3 X1 reading: a goal row never meets a filter; a new amends line on A36 r1's goal row and, by pointer, A26's X4: the goal carries no outcome, X1 and X4 skip it), EXIT, edges, K9, test (X1 goal row alone; X4 goal row skipped)
- t-1949 F5: fixed at A24, amends frame 2b/3 (the empty outcome counts only when written at the exiting stage), edges, K10, test (a `product` `nothing_beyond` at a filtered `reds` exit)
- t-1949 F6: waits A25 -- deferred whole to the last phase (plan records 26.11 01:38 point 3, 01:45 point 1); the A25 status line names it
- t-1949 F7: waits A25 -- as F6
- t-1949 F8: waits A25 -- as F6 (the `expects` rows are A25's)
- t-1949 F11: fixed at A24, K3 (reason and `--tried`), K4 and the cut close line (each open place revised to `not_done`, reason `stopped at a cap`), the C3-1 amends line, EXIT, TOLD AT ENTRY (A26's line cited), edge "nothing at all lookable", test
- t-1966 F1: fixed at B14 rule 3 (C1-5's one rule for the main checkout, letters (a) dirty tree, (b) always: branch, (c) always: sweep; doors by case; invariant; indirect forms a named residual; the one home of the rollback refusal, B19 points here), rule 5 refusals line, K9, K12, K13, K15, test; the way back to main is fork F154
- t-1966 F2: fixed at B14 rule 3 (TARGET TREE: last `-C`, else subshell `cd`, else the hook input's cwd) and rule 4 (single-writer tools judge their own root), edges, K6, K14, test
- t-1966 F3: fixed at B14 rule 5 (`git-hooks.jsonl` excluded from neighbours) and edges (the id change: self take-over with reason `id changed: <old>`), K8, test
- t-1966 F4: fixed at B14 rule 3 (OVERLAP: B18's check of `owns:` against open dispatches; before B18 a named residual seen at the next start and at the fast-forward), deps
- t-1966 F5: fixed at B14 rule 6 and amends C1-4 (a closing event on a closed task prints `already closed by <file>:<line>: <note>`, exit 0), K17, test
- t-1966 F6: fixed at B14 rule 6 (dead-session paths only with no live neighbour or the person's word naming the session; else rule 4: wait; unknown neighbours read as live)
- t-1966 F7: fixed at B14 rule 1 (FIRST ISSUE: the empty or absent journal; the seed above the old forge's ids and forge 2's tree through `--seed-from`; both worlds), amends C1-4, K16, test
- t-1966 F8: fork F155 -- the card is written for rec (a) at B14 rule 3 PRE-PUSH (a dirty main checkout's pre-push judges a clean detached worktree of the pushed head), owns `pre-push.next`, K18, test
- decisions applied beyond the findings: the gate-row count corrected in sections 1, 4 and F108 (c) (39, with part 4 44, one under 45 -- after X7 40, with part 4-3 45, at the ceiling: spec walk, 08.12.2026; the X1 filter kept because less is told at entry); A25's status line; B14 rule 6's "by hand (no sweep tool)" replaced by B17's session-start sweep, what it leaves listed with its reason and removed by hand after the Lead's check; the rule line "push main before a worktree launch" (rule 3 and RULE TEXT).
- Noticed, not in scope: the C1-4 builder's fix round (t-1942) is open: B14's `journal.py` changes land after it, as its revision; the plan record's B11 line on importing ideas and lessons waits for the scout (non-goal).

