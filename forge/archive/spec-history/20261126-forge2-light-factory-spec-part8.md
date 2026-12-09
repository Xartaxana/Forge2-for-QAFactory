# History taken out of 20261126-forge2-light-factory-spec-part8.md (pass 3, R2 (a), D-57HOU, 09.12.2026)

Moved verbatim; never edited again; answers only "why".

## Revision r1

r1 (t-1970, 26.11.2026): verdicts t-1965 (A28-A30, the link F3+F9) and t-1966 (B16), with the Architect's decisions of the plan records 26.11 ≈ 01:23, 01:38, 01:45, 01:58 -> cards A28, A29, A30, B16 rewritten whole in place; section 1 (gate-row count, AR-10 line, checks table), sections 3-7 amended; forks F180-F183 added -> one line per finding in `## Fix round 2026-11-26` at the end.


## 7. Trail

- Read whole: spec part 5 and part 6 (form, A24 r2, A25, B14, A26, B15); the digest (K1-K14 and its trail); the plan record 26.11 00:54 and 01:00; part 3b (C4-1..C4-8); `forge/TESTING.md`; `P/scripts/stand_lease.py`.
- Read in part: part 2 C1-1..C1-4; part 2b C2-7, C2-8; part 3 C3-1..C3-3, C3-5, C3-6; part 4 A1-A6; part 4-2 A9; part 4b B5, B6; part 4b-2 B9; part 4b-4 B13; the frame's invariants (AR-10..AR-29), gate rows X1, X6, G2.1, G5.x, G6.x, axis walk, F9, section 8; `P/design/factory-rules.md` FR-3, FR-7, FR-22, FR-50; `C:/QAFactory/forge-repo/docs/TESTING.md` lines 36-75; old `COORDINATOR.md` rule 10. Not read: `ai-packages/qa-factory/design/architecture.md` (this spec touches forge 2's `factory/`, not the old package; the frame's AR list is cited instead), part 4-3, part 4b-3.
- Measured by me (Read/Grep): C3-2's stage table -- `bugs` is a leave of `reds` only, `reds` reads no `findings` (FR-22's gap in forge 2: F140); C4-3 edge "the same question already answered -> not asked, the answer cited" and common field `tried`; C3-1 lock `record.yaml.lock`, retry 0.2 s, `record_lock_wait_s` 10, break after 60 s with a dead pid; C3-6 key `stand` (default none, asked at first run need); `forge/TESTING.md` rule 7 "exit 3 ... red on Actions" against C1-2's edge "`stage_start_load: null` -> exit 3" (F150); old `stand_lease.py`: `DEFAULT_WAIT_S = 1800`, modes `exclusive|walk`, `max_shared`, dead holder by pid + birth, unknown keeps, release by person clears all, broken file -> unprotected run; FR-7 line 146, FR-22 line 332, FR-50 line 98, FR-3 line 47 of `P/design/factory-rules.md`; `amend:` id edge last bumped to A26 (part 6), Grep `amend:\` ids valid` over `forge/specs`: 3 hits.
- `facts:` used (the Lead's): last cards A26, B15, last fork F122 (this part from F140; the sibling F123-F139); 14 verdict lines; no `AGENTS.md` in any spec file (control `CLAUDE.md` 41); TESTING's "Two, no third"; 10 `parametrize` in `test_token_tools.py`; the old third layer; "never a sum over calls"; "and N more (ask to see them)"; "build not identified"; the C2-7 worse-run bar; `stage_start_load: null`; `stand_lease.py` with 7 `max_shared`; FR-22's line; the record lock present, no launch claim; the handoff absent.
- Estimates: readers above; Codex reading `AGENTS.md`; a harness command call's own timeout (A29's busy print instead of a blocking poll); the loader ignoring unknown columns; this file's size -- the Lead measures: `python -B -c "import os,sys;print(os.path.getsize(sys.argv[1]))" docs/tasks/specs/20261126-forge2-light-factory-spec-part8.md` (written to stay under 40000 bytes).
- DoD: `grep -c -E '^### (A28|A29|A30|B16) ' docs/tasks/specs/20261126-forge2-light-factory-spec-part8.md` -> 4 expected.
- Fix round r1 (t-1970): read whole: the two verdicts `docs/tasks/specs/reviews/t-1965-forge2-plan-a27-a30.md`, `t-1966-forge2-plan-b14-b16.md`; the plan records at lines 3144-3236 (≈ 01:23), 3237-3319 (≈ 01:38), 3320-3379 (≈ 01:45), 3380-3455 (≈ 01:58) only. Read in part: the frame section 3 (lines 160-206: 39 rows X1..W1, G5.2 "red with cause `test` has a later run", G5.3, D1, X4); part 3 C3-1 lock line and C3-2 table, `context.py` line, owns (test file `test_rows.py`); part 3b C4-1 (lines 5-26: the return runs the exit check, so `next` waits); part 2 C1-2 (lines 97-104: `stage_start_load: null` -> exit 3; the gate-rule ceiling 45); part 2b C2-7, C2-8 (lines 75-87); part 7 Grep (`thin node` lines 26-37: "Every other A-card: lands with the host part it amends and waits with it"; C4-4 thin keeps `status: timeout`); part 6 (old forge copy) Grep `X4|hand` (A26's X4 door outcomes matched, asked, not_done, bug); part 4b-2 Grep (B9 `retro.py` "after her yes"). Measured by me: lines here counting the frame's gate rows as 45 were two (section 1 and section 6's "(45)") -- both corrected; t-1965 findings that name A28, A29 or A30 in their heading: F13 (A30 (a), A29's `stand_wait`), F14 (A30), F16 (A28 (d)) besides F17-F34 -- 21, plus the link; t-1966 section B16: F20-F27, 8. Not opened: any `experiments/**/runs/` file; A25's text (deferred).
- Noticed, not in scope: (1) C1-2's existing `stage_start_load` exit 3 already collides with TESTING rule 7 today, before B16 -- F150 fixes both; (2) the sibling A27 may also bump A21's `amend:` id range: the Lead keeps the larger at the "amended by" pass; (3) C4-3's edge "`bug_or_not` with no bug drafts -> not asked" stays, but G5.P now waits on drafts from `product`/`tests` too (A28 (d)); (4) B15's `package-design` ledger rows for FR-3/FR-7/FR-22/FR-50 can cite A28's keys as proof once accepted. (r1) (5) t-1965 F13, F14, F16 name A28-A30 beside A27 and need their A27 half in part 7 (sibling t-1969): A27's interval subtraction (union), K8's money grep, the seed walk's `no_test` reading; (6) the link's points (1), (4) wait for A26's X4 text in part 6 (sibling t-1968): until both land, A28's hand has no `reds` X4 reader -- the Lead joins them at the "amended by" pass; (7) A29's lock order goes to the narrow re-review (plan ≈ 01:58 p.4): S1-S7 are its object.


## Fix round 2026-11-26

Decisions: plan records 26.11 ≈ 01:23 p.2, ≈ 01:38 p.3, ≈ 01:45 p.1, ≈ 01:58 sections 1-3. Gate-row count: corrected in section 1 and section 6 (frame 39, with part 4's five 44, budget 45).

- t-1965 F3+F9: fixed at A28 (d) HAND TO `reds` -- points (2), (3), (5) written there (verdict section F30; plan ≈ 01:58 table row on the link), points (1), (4) named as A26's X4 (part 6, sibling t-1968) by pointer; the word `handed`: fork F182 (card written for its rec); K10, section 1 checks row, test rows in `test_record.py`, `test_rows.py`, `test_run_stage.py`.
- t-1965 F13: fixed at A30 (a) TEST TIME (a union) and A29 amends (A1 `story_wall_s` minus the union of `test_run` and `stand_wait` intervals); A29 K9, A30 K1; A27's own subtraction is part 7's (sibling t-1969).
- t-1965 F14: fixed at A30 amends, a pointer line to A27 K8 -- spend is a metric in forge 2 (the owner's word 26.11; decision ≈ 01:58 section 3), so no key refuses the `Cost:` line, which stays; the key's text is part 7's (sibling t-1969).
- t-1965 F16: not applicable -- the seed walk and its outcome lines are A27's (part 7, sibling t-1969); A28 (d) keeps a `no_test` draft a legal catch form and decides nothing about how A27's seed check reads it.
- t-1965 F17: fixed at A28 (a) -- `unclear` removed from the non-blocking list, named as A25's (deferred; decision ≈ 01:58 section 3).
- t-1965 F18: fixed at A28 (d) TOLD AT ENTRY, by invariant -- G5.3 in the `product` and `tests` exit columns, the bug pointer line from `craft_ref`, G5.3 over the exiting stage's own rows; amends C3-2, C3-3; K7, K9; the pointer-vs-whole choice and its cost: fork F183 (card written for its rec).
- t-1965 F19: fixed at A28 (b) -- in comparison/night the factory causes offer "stop" only (`source_unreadable` keeps FR-50's three); K6; test row.
- t-1965 F20: fixed at A28 (b) WHO WRITES `tried` -- code writes it for `cut`, `tool_error` after a host launch error and `stand_unknown`, one entry per way or `not reached -- <why>`; K6; test row in `test_run_stage.py`.
- t-1965 F21: fixed at A28 (c) -- WHICH APPLIES is page guidance, never a refusal; settled defined for non-blocking questions; `answered:` prints `changed since: <ids>`; K3.
- t-1965 F22: fixed at A28 (a) FOLLOW-UP LIMIT -- `follows` holds the root, a link of the chain stored as its root, the count per root; K4.
- t-1965 F23: fixed at A28 (d) -- the suspicion rule names the third road (HAND TO `reds`), written with the link.
- t-1965 F24: fixed at A29 (b) LOCKS AND ORDER, steps S1-S7 -- under the locks only `resetting` and the claim (S5 (iv)); the reset unlocked (S6); the locks re-taken to record the result (S7); order L1 record -> L2 stand -> L3 journal; L2 tried, never waited for, under L1; edges: reset dies, two launches on `resetting`, timeout AT 600 / at 601; K10, K12; for the narrow re-review (plan ≈ 01:58 p.4).
- t-1965 F25: fixed at A29 (b) S2, S4, the holder text and (c) -- a takeover of a dead holder whose launch ran the stand, and a stand claim broken as process gone, mark the state unknown first; her release marks unknown too; K6, K11.
- t-1965 F26: fixed at A29 (a) LIVENESS -- (1) the claim names `next`, which waits for the return, and the `launch` event adds the child's pid: gone = every named process gone; (2) the last sign of life counts an open run's start + timeout; (3) a stale break keeps the lease and the busy print names the story's own earlier launch; K3.
- t-1965 F27: fixed at A29 WORLDS -- A27's thin `next` carries none of A29 (part 7's amends: "every other A-card ... waits"); A29 lands whole with C4-1's full node and A9.
- t-1965 F28: fixed at A30 (c) -- the identified-build condition closes only a `product_bug` red; `test` and `environment` reds keep G5.2's later run; no cause read as `product_bug`; K5.
- t-1965 F29: fixed at A30 (d) -- truth bugs found >= the baseline's better run, seeded catches >= the `without` arm, other countable rows no worse than the worse run; one reference with A27's F129 bar; K6.
- t-1965 F30a: fixed at A30 (b) D1 READING -- a surplus of decision rows only is met with the `over budget` line; AT and one beyond stated; amends frame 3 D1; K4; test rows in `test_exit_check.py`.
- t-1965 F31: fixed at A30 (b) -- the `bug_or_not` form never cuts a draft awaiting G5.P; K4.
- t-1965 F32: fork F181 -- per-project warn values; the card is written for its rec (a), knowledge keys, at A30 (a) WARN VALUES PER PROJECT (not set, unreadable value, new project stated).
- t-1965 F33: fixed at A30 (d) -- a run row without `variant` reads `plain`; K7; section 6 reader line.
- t-1965 F34: fixed at A30 (a) -- one `wall_full_s` with A27: `start` through the final checked report, minus `stop_wait` (0 in comparison); `so far` before completion, `no report` if stopped without one.
- t-1966 F20: fixed at B16 PHASE, amends, owns, deps -- (a), (b), (c) phase 1, deps C1-1, C1-2, C1-6, B13; (d) an amendment to C4-6 and A30, no card of its own; C1-2's `not set` edge in phase 1: fork F180 (card written for its rec).
- t-1966 F21: fixed at B16 (d) NO SILENT UNSET -- set -> unset red against the base (door: the raise line); `null` beside a committed run file red `measure it or name why`; edges: no base, a dropped card; K6.
- t-1966 F22: fixed at B16 (b) CHECK -- `forge/*.yaml`, every file under `forge/hooks/git/`, hook entries of `.claude/settings.json` counted; ledger parts a named GREEN residual (edges); K2.
- t-1966 F23: fixed at B16 (b) PREDICTIONS -- the B9 promise dropped, the `none -- prediction` lines listed in the Lead's phase-close record; `card <id>` parts allowed in the line.
- t-1966 F24: fixed at B16 (b) TOLD AT ENTRY -- one builder line in `CLAUDE.md` (C1-1), inside F16's ceiling; owns + `CLAUDE.md`; K1.
- t-1966 F25: fixed at B16 (a) KEPT LIST -- the kept tables' reason lines counted by `layer3_kept`, shrink-only; the function list a named judgment residual; K4.
- t-1966 F26: fixed at B16 (c) WORLDS -- each pointer line written by its target's builder (BOOT's by B1); class (4) never reds an unwritten pointer; K3.
- t-1966 F27: fixed at B16 (d) KEY SHAPE and WORLDS -- (a) no `measure/runs/` in the tree -> `not judged`, judged at pre-push; (b) `behaviour.<card id>.<figure>` objects, `stage_start_load` scalar -> object at (d)'s landing with `context.py`'s reading both ways.

## Forks and small choices, moved after their choices were stated in the cards (pass 3, L-203HOU)

## 3. Forks

None is decided by the designer; each card is written for the recommended option.

**F140** (A28 (d), the road from a confirmed breach with no test to a bug draft): (a) `bugs` an optional leave at `product` and `tests` (as A3 did for requirements); G5.3's shape at the `reds` exit, debtor the row's stage; G5.P asks it; cost: two stage-row edits and one G5.3 reading; (b) the breach travels as a finding; `reds` reads `findings` and writes the draft -- one bug writer, but the `reds` performer drafts what it never saw; (c) report line only (FR-22 stays uncarried). Rec (a).

**F141** (A28 (b), factory-owned failures before a question): (a) `causes` rows with `ways_out` in `questions.yaml`; `ask.py` refuses a factory-cause question missing a way's entry; (b) told at entry only (pages and context say "try X first"): no code layer, nothing on the path of the question. Rec (a): one table, one presence check, no new tool. Closed (b) by D-54HOU (5), 09.12.2026: the check left; `--tried` stays free words.

**F142** (A28 (a), an answer that settles nothing): (a) her words to the asking stage's performer (D-54HOU (1)), then follow-ups, at most `follow_up_max` 2, then the target `stopped` and named; (b) no limit: follow-ups until she settles it (her time unbounded). Rec (a).

**F143** (A29 (b), the default for a project whose key `stand` says nothing of sharing): (a) `one`: stand launches go one at a time; cost: the two `tests` groups and two stories wait for each other; a project opens it by one knowledge row; (b) `free`: no lease until the project says so -- the TP1-15045 incident (five runs, one account) stays possible; (c) ask her at the first second stand launch -- a question to the person on every project. Rec (a): the free agent also runs one thing at a time.

**F144** (A29 (b), the lease unit): (a) the launch, taken with its claim (walks = manual-only group launches); (b) each `run_tests.py` call, as the old suite lease; manual walks unleased (the performer's own driver is on no factory path), and a launch's critic probes and replays queue inside the call. Rec (a): the launch is the one moment the factory holds both the record lock and the knowledge of a group's modes.

**F145** (A29 (c), which torn runs leave the stand unknown): (a) any torn run on a stand launch; cost: a reset or a question after a torn read-only run; (b) only runs whose check the plan marked data-changing (a new typed field on checks; a missed mark leaves a corrupt stand read as known). Rec (a).

**F146** (A30 (a), the warn numbers): (a) set from C0-5's baseline at 2x its mean (the plan's 2x target), `null` before; (b) temporary numbers now, replaced after a run (A1's form) -- a number with no measurement under it. Rec (a). Closed by D-54HOU (5), 09.12.2026: no warn values; the figures stay on her dashboard.

**F147** (A30 (d), where the three variants run): (a) C2-8 only (the floor named by the digest K12); (b) C2-8 and C4-7: two more runs per project per arm at the main measurement. Rec (a); (b) by her word after C2-8's result.

**F148** (A30 (d), a third unfamiliar project; the owner's open question of the record 01:00): (a) none until her word, every result names `two familiar projects`; (b) a third project she names: its truth table, baseline and runs as written in A30 (d). Rec (a) until she answers; the Lead keeps the question open.

**F149** (B16 (b), what makes the cost rule unskippable): (a) `size_ratchet.py` counts mechanisms; growth needs a `mechanism:` line per item (machine presence; meaning by the reviewer); (b) rule text only, checked at acceptance (discipline; the old rule 10 failed this way, digest K2). Rec (a).

**F150** (B16 (d), C1-2's unset rows): (a) a named row state `not set`, counted and listed, never green, the job's exit from set rows only; (b) exit 3 as C1-2 says now -- by TESTING rule 7 exit 3 is red on Actions, so `all-green` stays red from the day the rows land to the first measured run (phase 2 or later). Rec (a); it also changes C1-2's existing `stage_start_load` edge.

**F151** (A30 (c), which greens need an identified build): (a) any green that follows a red on the same obligation (G5.2, any cause); (b) only after a product change (`wrong_version`, a bug re-check). Rec (a): code cannot tell a redeploy from a test fix.

**F152** (B16 (c), what keeps `AGENTS.md` from drifting): (a) `refs.py` class (4) (pointer form, paths exist) + a 1024 B row; (b) C1-1's one-time key script only. Rec (a).

**F153** (A28 (c), how code knows "the same question"): (a) identity = form + section or cause + row ids, never the text; (b) text equality: a reworded repeat passes. Rec (a); cost: a new matter on the same rows needs `--follows` with one clause.

Fix round r1 (open; each card is written for the recommended option):

**F180** (B16, phase 1 vs part (d); arises from the decision on t-1966 F20): the decision lands part (d) with C4-6 (phase 4), but C1-2 (phase 1) already says `stage_start_load: null` -> exit 3, red on Actions (TESTING rule 7), so `all-green` would be red through phases 1-3. (a) the `not set` row state (F150 (a)) lands in phase 1 with (b)'s `size_ratchet.py` change, for C1-2's scalar only; the behaviour rows, the object form and their checks stay with C4-6; cost: one edge of a file phase 1 edits anyway; (b) all of F150 waits for phase 4: C1-2 is changed by its own fix in phase 1, outside B16; (c) as decided literally: red until phase 4. Rec (a).

**F181** (A30 (a), where per-project warn values live; t-1965 F32 named two forms, no decision speaks): (a) two knowledge keys (C3-6), per project by their store, written by `knowledge.py` with the baseline run as `source`; cost: two key rows, no project id needed (`estimate`: comparison runs read the project's knowledge as C0-4 prepares it); (b) `launches.yaml` rows keyed by a project id -- factory data names projects, and the factory holds no project id today. Rec (a). Closed by D-54HOU (5), 09.12.2026: no warn keys.

**F182** (A28 (d), the hand word; the plan record ≈ 01:23 leaves the word to the Lead): (a) `outcome: handed` with field `why`; (b) another word the Lead names. Rec (a); renaming is one enum value and its prints.

**F183** (A28 (d), how the `bug` page reaches `product` and `tests`; the decision on t-1965 F18 leaves it to the Lead by start load): (a) a pointer line from a `craft_ref` column (about 80 B per launch, one Read by a drafter); (b) the page whole in `craft` (its bytes on every `product` and `tests` group launch). Rec (a) while `stage_start_load` is not set; the switch is one data row once a measured run shows room.

## 4. Small choices closed

- A28: follow-ups and causes live in `questions.yaml` and `ask.py` (the one question writer); identity is computed, not stored by the performer; FR-3, FR-4, FR-7, FR-22, FR-50 cited as carried lines (B15 ledger `package-design` rows get `carried`, proof `A28 K<n>`).
- A29: the claim is a journal event, not a new store: states are already computed from record + journal (C4-1); the lease lives in `stand.py` (A9 owns the stand); `next` on busy exits 0 (work in progress is no error).
- A29 limits: `claim_stale_s` 7200 (a launch's wall cap 1200 s plus test runs bounded by their timeouts, A1); `stand_wait_s` 1800 carried; walks: any positive integer (the project's sharing policy, ruling К).
- A30: one `cost` facts item replaces A1's separate test-time line; `tail_by` left (spec walk A30).
- B16: the third layer's list sits under the rule in `forge/TESTING.md` (one home); `AGENTS.md` is written by C1-1's builder (its rule files' owner).
- r1: A29's liveness uses existing journal events as signs of life (no heartbeat kind); the `launch` event carries the child pid (no new store); L2 is tried, never waited for, under L1 (so the C3-1 wait of a performer is never spent on our lock chain). A28: `follows` stored as the root instead of refusing a link of the chain (never hinders a right action). B16 F23: the critic offered amending B9 or dropping the clause; chosen: the clause dropped and the listing put in the Lead's phase-close record (B9's `retro.py` reads the journal only "after her yes", part 4b-2's readers list -- a promise there would hang on it). B16 F22: three globs widened (cheap, each a registry or hook), ledgers kept as a named GREEN residual (a ledger part is a row set, not a mechanism). A30 D1: no decision-row reading (left, spec walk A30).
