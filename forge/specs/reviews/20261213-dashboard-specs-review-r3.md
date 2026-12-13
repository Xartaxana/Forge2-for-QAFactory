# Review r3: specs 1a and 1b after the joint fix round t-10265AMX (L-440AMX; critic t-10266AMX)

Scope: the findings of review r2 1a (`20261213-free-request-ticket-review-r2.md`) and review r2 1b (`20261213-dashboard-cost-capture-review-r2.md`), and the seam (`forge/specs/20261213-dashboard-seams.md`). Base: HEAD c8d79b43. Every decision below is the Lead's.

## Verdict lines

- specs 1a + 1b (re-review): blocker -- 1 blocking finding (B1, failure_class spec: my tier's r2 R1 replacement did not walk the flow begun from a free request); 1 non-blocking (B2).
- 1a r2 findings: N1, N2, N4, N5, N6, S2, S3 fixed; N3 partly (where below; non-blocking).
- 1b r2 findings: R1, R2, R3, N-a, N-b, N-c, N-d fixed (where below).
- OLDs: fit -- at HEAD 1a 31 OLDs (30 card pairs + N-R), 1b 37 OLDs (m1-m36, m34 holds two) each hit once; applied 1a then 1b, each OLD hits once at its turn; each NEW once after both, except p1 (m22 stands inside it, as both specs state) and m7 (`--all`, a short replacement); 0 non-ASCII in the NEWs. Sizes (`wc -c`): 38695, 15533, 38256, 19744, all under 40,000.
- Go import cycle: none found -- `host_adapter` calls no `journal` function (m2 NEW; `caller_session` moved to C4-1, m36); edges the cards name: journal -> host_adapter, knowledge, record; host_adapter -> knowledge, paths (C4-15); run_stage -> journal, host_adapter; exit_check -> journal; collect -> journal, dashboard; dashboard -> host_adapter. C3-1, C3-6, C4-15 name no `journal.`/`host_adapter` call (grep below).
- seam: fit_with_fixes -- ids, print lines, resolver and session function agree in both specs; B1 (story_start as a bound), B2 (search key).
- one road (Q12): fit -- one session function with an argument in every writer (m21, m35, m36, j1), one resolver (m21, m35 via d1); no residual.
- VARIETY: fit -- no profile id -> `printed:<id>` and the transcript search; `start unknown`, `end unknown`, `ambiguous` never guessed.
- tests (Q5): fit_with_fixes -- B1 adds one N2 world row and narrows one N6 row; no duplicate found (`ticket_prefix` once, K20).
- DUPLICATION AND CONSISTENCY: none found: `session_identity()` with no argument -- 4 hits, all Revision r1 records and the fork F3 record (control `session_identity(` 16).
- CODE QUALITY: none found: plan gate, no code.
- ratchets: none raised.
- class completeness: walked every bound writer (free_start, path_end, exit_check, story_start, launch) for id, print line and resolver; every story_start reader (BOUNDS, SESSIONS READ, m5, m26, N2, N6); every transcript-search producer (B2).
- probe: none -- plan gate (specs), no code to mutate.

## r2 findings, fixed or not

1a: N1 fixed (part A h1 "and proved by C4-13 step 3(e)"; part B section 1 AR-5 line). N2 fixed (j1 SESSION with the id and the print rule; 1b m21, m35, m36 call `journal.session_identity(<id>)` and print `exit line`/`story start`/`launch <id>` only with no profile id; G2 ruled). N3 partly: start-load line cites F10 (a), section 4 "Ruled after r1", contradiction (7) closed; the PR clause is declined as the Lead's -- the dispatch text is not in the repo (journal row of t-10265AMX holds owns and DoD only), so this stays the Lead's to carry by seams F10 (a); non-blocking. N4 fixed (j2, j4). N5 fixed (j1 doors; K10 65-byte row). N6 fixed (k1 door). S2 fixed (m21 story by `journal.resolve_ticket`). S3 fixed (1b section 1 seam line).

1b: R1 fixed (m35, m5, m26, BOUNDS, SESSIONS READ, N6 owns and test, N2 world, section 8) -- with a new defect, B1. R2 fixed (TRANSCRIPT, m21, free agent, P11 check, N1/N2/N6 test rows). R3 fixed (m2, m6, m36; N1 owns holds the launch parse's `session` alone). N-a fixed (section 8). N-b fixed (section 1 AR-5 check). N-c fixed (`reconcile_test.go`, `rate_add_test.go`). N-d fixed (m21).

## Findings (new)

**B1 (blocking; spec; 1b part B BOUNDS, part A m35, N2/N6 tests; sibling of r2 R1) -- a flow begun from a free request never gets stage 1.** The seams ruling 1a F7 makes this the standard road: a flow with no number starts with `--story <the free request's ticket>`, and 1a edges say "stage bounds are 1b's exit-check and `story_start` lines". BOUNDS lists start bounds `free_start` and `launch` only; `story_start` is a condition, not a bound. Trace: 09:00 `free_start` (T), 09:30 `story_start` (T), a request at 09:45, 10:00 `exit_check` T stage 1 met. "A request at `t` takes the label of the last bound at or before `t` when that is a start bound": the last bound is `free_start`, so the 09:45 request goes to T's request row, and stage 1's row reads 0 work (never `unmeasured`). The exit-check rule is never reached. Second part of the same surface: m35 writes `story_start` on every `start --route none`, including a free request's optional record with no `--follows`, which has no stages; with the BOUNDS fix below that request's later work would fall to `no ticket`. Surface: the start-bound order on one timeline. Neighbours walked: a code launch (a start bound, wins as written), a printed session (its lines join the found file's timeline, B1 (c)), no `exit_check` after the `story_start` (falls to `no ticket`, error toward unknown). Replacements:
- (a) part B BOUNDS: ``A request at `t` takes the label of the last bound at or before `t` when that is a start bound; else,`` -> ``A request at `t` takes the label of the last bound at or before `t` when that is a start bound and no `story_start` lies between them on that timeline (a flow begun from a free request takes its stages from its `story_start` on, spec 1a edges; the requests before it stay the request's); else,``
- (b) part A m35: ``STORY START (spec 1b): `start --route none` appends`` -> ``STORY START (spec 1b): this form (with `--follows`) appends``; and ``none under a launch env;`` -> ``none under a launch env or with no `--follows` (a free request's optional record has no stages);``
- (c) part B BOUNDS: ``S's `story_start` in that session lies at or before `t``` -> ``S's `story_start` on that timeline (a printed line joins its found file's, TRANSCRIPT) lies at or before `t```
- (d) part B N6 test: ``- test: `start --route none` -> one `story_start` line,`` -> ``- test: `start --route none --follows <route>` -> one `story_start` line; with no `--follows` -> no line;``. N2 world, after ``story B agent-led, its `story_start` with one request before it, `exit_check met` for 1, 2, 4, none for 3;`` add `` a free request whose agent runs `start --story <its ticket> --route none --follows <route>`, `exit_check met` for 1;``; and after ``the request before its `story_start` `no ticket` | success 2, review r2 R1;`` add `` the flow begun from a free request: requests before its `story_start` on the request row, after it on stage 1 | seams 1a F7, review r3 B1;``

**B2 (non-blocking; seam; 1b TRANSCRIPT vs 1a section 5 and adversarial line) -- the search matches a bare id, 1a built a key.** 1a: "a reprint in another session -> prints `reprinted`, so the search key `request <id> started` stays in one transcript". 1b TRANSCRIPT (r2 R2 text) matches a result that "holds `<id>`"; a reprint is the same command (`context.py --free --request r-x`) and its output holds `r-x`. Input: a reprint of `r-x` in a second session -> two files -> `ambiguous: 2 transcripts`, the request unmeasured (safe direction, a measurement lost that 1a kept). Replacement: ``tool-result record of the factory command that wrote that line (`context.py --free`, `collect.py path`, `exit_check --when exit`, `run_stage.py start`, the launcher) holds `<id>``` -> ``tool-result record of the factory command that wrote that line holds its printed key (`request <id> started` of `context.py --free`, `path end <id>` of `collect.py path`, `exit line <id>` of `exit_check --when exit`, `story start <id>` of `run_stage.py start`, `launch <id>` of the launcher)``; N1 transcripts test add ``a `reprinted` of the id in another file -> not a match``.

## Seam and class notes

- The four print lines and id prefixes agree: 1a j1 lists `request <id> started`, `path end <end>`, `exit line <id>`, `story start <id>`, `launch <id>`; 1b m21, m35, m36 and section 8 (`x-`, `s-`, `l-`).
- 1a Producers line, readers section and P31 bullet name m21, m35, m36; 1b seam line names each kind's fields (S3).
- After the apply, p1's NEW is split by m22's clause (both specs state this order); m35/m36 NEWs start with a padded space inside the code span, which the Lead's apply reads as markdown padding (as m2 in r2).

## Spot-checks

- h1 at HEAD of the spec: "and proved by C4-13 step 3(e)", "alone" and "not probed" gone (Read); after the simulated apply `not probed` 1 hit in part3b, C4-13's own `closed_points` sentence, not h1.
- `session_identity(` after both: part3 1 (m21), part3b 4 (h2, j1, m35, m36); `session_identity()` 0.
- Import edges: `grep` over C3-1, C3-6, C4-15 bodies for `` `journal.``, `journal.py`, `host_adapter` -> C3-1 2 hits, both `host_adapter`'s path string (no call), C3-6 0, C4-15 0; control: the same grep over C4-5 finds `host_adapter` lines.
- B1 trace read on part B BOUNDS (Read) and 1a edges row "the agent-led path"; seams 1a F7 (Read).

## Trail

Read: both r2 reviews, seams file, both 1a parts whole, both 1b parts whole; part3b C4-1 around the m35 and m36 anchors (grep -o with context); C4-5 host_adapter lines; part2 import-cycle row.
Run: `python3 -B scratchpad/t-10266AMX-1/sim.py` -> `pairs: 1a 31 1b 37`; at HEAD every OLD 1; apply: no MISS; `NEW after both`: p1 0, m7 13 (explained above); `bad 2`; `'session_identity()' {}`; `'caller_session'` frame 1, part3b 3; `'story_start'` frame 1, part3b 2. `wc -c` of the four parts (above). Journal grep of t-10265AMX: rows 67-69 (prepare, dispatch, return).
