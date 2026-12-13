# Review r2: spec 1b, cost capture by transcript read (t-10264AMX, critic; L-440AMX phase 1b)

Re-review of the fix round t-10262AMX: part B `forge/specs/20261213-dashboard-cost-capture-spec.md`, part A `forge/specs/20261213-dashboard-cost-capture-spec-cards.md`, against review r1 (F1-F8, N1-N6) and `forge/specs/20261213-dashboard-seams.md` "Rulings after the critics r1". Scope: the r1 findings, the rulings, and the seam with 1a. Every decision below is the Lead's.

## Verdict lines

- spec 1b (both parts): blocker -- R1, R2, R3 block; failure_class: spec (R1 and R2: seams G2 and F11 were ruled in 47bf9cd8 and 25e95d43, after this round's draft; R3: my own r1 F1 replacement text)
- r1 findings: F1 fixed (section 1 axis 8, m2, m17, m21, N1; the build defect R3 remains); F2 partly fixed (`printed:` admitted, a start is found; an end is never found: R2); F3 fixed (m8); F4 fixed ((a) m28, (b) m7, (c) m10, (d) m31 and m32, (e) m30); F5 fixed (N4 Delivers, N3 owns and test, section 5 row); F6 fixed (section 2 RECONCILIATION, N2 test, N8); F7 fixed (READ, PRICE, N1 test, section 5); F8 fixed (PRICE, N3 and N7 tests); N1 (a) not fixed (R1), (b)-(e) fixed (BOUNDS, N2 test, N8); N2 fixed (m1-m34); N3 fixed, but the fix round adds a new check of the same class (N-b); N4 partly fixed (N-c); N5 fixed (m24); N6 fixed (section 1 free agent, P11 check)
- seams rulings after r1: ONE identity met (no `session_env` or `session_id()` outside the revision and readers notes); `printed:` met for the charset, not met for the search (R2); one folder creator met (N4); G1 (a) met in m31 and m32, but section 8 still lists it as Open (N-a); G2 (a) not met (R1); F11 (a) not met (R2); split met
- OLDs: fit -- all 35 OLDs of part A (m1-m34; m34 holds two) hit once at HEAD; part B has none; with 1a's 31 pairs on the same files applied first (simulated), each still hits once; `--rates` after both specs: 2 hits, both the "removed" lines (m8, m29)
- seam with 1a: fit_with_fixes -- m22 and 1a p1 share one OLD, and m22 states its order; 1a expects 1b's exit-check line to store its story through `journal.resolve_ticket`, but m21 does not say so (N-d)
- one road (Q12): blocker -- R3 (the build either cannot compile or reads the session a second way)
- DUPLICATION AND CONSISTENCY: none found: grepped `session_env|price_neutral|cache_write_total|dashboard\.place|session_identity` outside specs and archive: 4 hits, all forge's `write_session_env` (control `cache_write_1h|session_id_from`: 19)
- CODE QUALITY: none found -- a spec, no code
- architecture / VARIETY: fit -- an unknown still maps to `unmeasured`/`unknown`; R1 adds `start unknown`
- tests (Q5): fit_with_fixes -- N-c
- class completeness: walked every 1b line writer under F11 (exit_check, story_start, the launch's `caller_session`), every 1a printed-id producer under the search (`free_start` `r-`, `path_end` `e-`), every caller of `journal.session_identity` for the import cycle (only N1 crosses), and the stale Open forks (G1, G2)
- probe: none -- plan gate on a spec, no new code

## Findings

**R1 (blocking, spec) -- seams G2 (a) is not met.** The ruling asks for one `story_start` journal line on C4-1. At HEAD, section 8 still lists G2 as Open, BOUNDS starts only at `free_start` and `launch`, and no pair touches C4-1. Failure: story B starts agent-led at 10:00, and a request at 09:50 in the same session after the previous end bound is labelled S / stage 1. Replacement:
- part A, new pair m35, C4-1 Delivers. OLD ``the agent walking its stages and checks itself (W-403JGZ, W-523PKP);`` (1 hit at HEAD and 1 after both specs apply) NEW: OLD + `` STORY START (spec 1b; seams G2 (a)): `start --route none` appends one `story_start` journal event through `journal.py` (`story`, `at`, `session` = `journal.session_identity(<its id>)`, spec 1a; no profile id -> that id as one stderr line), after the record and journal exist; stdout and exit unchanged; journal not writable -> nothing printed, that story's first span `start unknown`; no gate reads it (D-41);``
- m5 NEW: ```stand_substitute` (A29), `exit_check` (writer `exit_check.py`, C3-3; spec 1b), `story_start` (writer `run_stage.py start`, C4-1; spec 1b));``
- BOUNDS, after "else, when the next bound after `t` is an `exit_check` of story S stage X," insert ``and S's `story_start` in that session lies at or before `t` (none in that session -> as written, the first span named `start unknown`),``
- N6 heading: add `C4-1 clause m35`; owns: add ``one clause in `factory/tools/run_stage/` (m35)``; test: ``start --route none -> one `story_start` line, stdout byte-equal with the journal unwritable; a launch env -> no line``. N2 world: story B gains a `story_start`, plus one request before it -> `no ticket`.
- Section 8: G2 moves to "Ruled".

**R2 (blocking, spec) -- seams F11 (a) is not met, and the r1 F2 fallback still cannot find an end.** Under F11 each process prints and stores its own id, so a start (`r-`) and its end (`e-`, 1a p2) never share one. TRANSCRIPT searches only "the factory start command" and then joins "every line with that same `printed:<id>`", so a printed `path_end` or exit line is never found. In m21, the free-agent line and the P11 check, the exit line prints nothing, which is against F11. Failure: no profile id; `--free` prints `r-1`, `collect.py path` prints `e-1`, then two hours of unrelated work follow. The span runs `open, until <t>` and the two hours go to r-1's ticket, against section 5's direction ("never a guessed ticket"). m21 also calls `journal.session_identity()` with no argument, but 1a's signature takes the printed id. Replacement:
- TRANSCRIPT: ``tool-result record of the factory start command holds `<id>``` -> ``tool-result record of the factory command that wrote that line (`context.py --free`, `collect.py path`, `exit_check --when exit`, `run_stage.py start`, the launcher) holds `<id>```; and ``Every line with that same `printed:<id>` joins that file's timeline; with no end line of it, the span runs`` -> ``Each line so found joins that file's timeline at its `at` (one printed id per process, seams F11: a start and its end carry different ids); a start with no end bound found in that file runs``.
- m21: ```session` = `journal.session_identity()`, spec 1a); stdout and exit unchanged (AR-18);`` -> ```session` = `journal.session_identity(<its id>)`, spec 1a); no profile id -> that id printed as one stderr line (seams F11 (a)), else nothing printed; stdout and exit unchanged (AR-18);``.
- Section 1 free agent: ``nothing printed`` -> ``one stderr id line only when the profile has no session id``; P11 check: ``(exit check 0)`` -> ``(exit check: 0 with a profile id, one stderr line without)``.
- N6 test, add: ``no profile id -> one stderr line holding the stored `printed:` id, stdout byte-equal``. N1 transcripts test, add: ``a `printed:e-<hex>` in `collect.py path`'s result -> found``. N2 world, add: ``the printed session's `collect.py path` id found in the same file -> its span ends there, later requests `no ticket```.

**R3 (blocking, spec) -- an import cycle between `host_adapter` and `journal`.** 1a j1 has `journal.session_identity` read the profile row "as `host_adapter` reads it". 1b m2 and N1 owns have `host_adapter`'s launch parse call `journal.session_identity()`. These are separate Go packages, and the Go compiler refuses the cycle (part2: "import cycles: no row (the Go compiler refuses them)"). A builder routing around it inside `host_adapter` reads the session a second way, which repeats r1 F1. C4-1 writes the `launch` event, so `caller_session` belongs there. Replacement:
- m2 NEW: OLD + `` `transcripts(session)`, `read_transcript(path, form)` (spec 1b: the one transcript reader of factory code); the launch usage parse also returns `session` (the child's, by `result_session`), written whole beside the token fields; `caller_session` is the launch writer's (C4-1, spec 1b);``
- new pair m36, C4-1. OLD ``the launch's attempt id, counted by this code and written on its `launch` event, frame 2f;`` (1 hit at HEAD and 1 after both specs apply) NEW: OLD + `` its `caller_session` from `journal.session_identity(<its id>)` (spec 1a; spec 1b);``
- m6: ``on `launch` also `session` and `caller_session` (C4-5, spec 1b);`` -> ``on `launch` also `session` (C4-5) and `caller_session` (C4-1; spec 1b);``
- N1 owns: ``the launch parse's `session`, `caller_session` by `journal.session_identity()``` -> ``the launch parse's `session```; N6 owns the m36 clause with m35.

**N-a (non-blocking) -- forks already ruled are still listed as Open.** Section 8 replaces "Open:" and its two bullets with ``Ruled after r1 (seams): G1 (a) -- m31, m32; G2 (a) -- m35.``

**N-b (non-blocking; a sibling of r1 N3) -- the AR-5 check is red on a correct tree.** "Grep `factory/` for `session_id_from` read outside `journal` = 0" hits `host_adapter`, which is the profile's one reader (1a h1), and also hits 1b's own probe (m17 (e)) and `claude-code.yaml`. Replacement: ``Grep `factory/tools` for `session_id_from` outside `host_adapter` = 0 (`journal.session_identity` reads it through it, spec 1a); positive control: the same Grep over `host_adapter` > 0; each 1b line writer (m21, m35, m36) calls `journal.session_identity(`: Grep > 0 per clause.``

**N-c (non-blocking, Q5) -- r1 N4 is only partly fixed.** Each new file holds two tables: `capture_test.go` (the world plus (b)) and `price_test.go` (cases plus `rate add`). Replacement: N2 owns adds `reconcile_test.go`, and the (b) line goes there; N3 owns adds `rate_add_test.go`, and the `rate add` line goes there.

**N-d (non-blocking, seam) -- the exit line's story id.** 1a part B (P31) says 1b's exit-check line stores its story through `journal.resolve_ticket`; m21 does not say so. m21: ```story`, `stage`,`` -> ```story` (as `journal.resolve_ticket` gives it, spec 1a), `stage`,``.

## Seam and class notes

- After the joint apply, m22's text sits after its OLD and before 1a p1's text, and the clause states that order (seams 1b F2). 1a's N-R pair (factory/RULES.md) lies outside 1b's file set and was not simulated.

## Spot-checks

- OLDs: script `olds.py` counts each OLD over the nine target files: 35 of 35 hit once. `sim.py` applies 1a's 31 pairs and then 1b's 35 pairs in order: 66 of 66 hit once when applied. 1a's RULES pair was the only miss, because its file is not in the set (control: the same regex extracted 1a c1-c8 and e1-e3).
- Readers claim reproduced: 4 hits in 3 forge files (`session_start.py`, `test_hooks.py`, `test_start_tools.py`).
- The timing of the seams rulings comes from `git log` on the seams file: G1 and G2 landed in 47bf9cd8, F11 in 25e95d43, both after ad512073.

## Trail

Read: review r1, the seams file, both parts of 1b whole; 1a part A whole and part B lines 60-79 and its OLD lines; part3b C4-1 `--route none` and the `launch` event writer (Grep); RULES Go line; part2 import-cycle row.
Run (scratchpad `t-10264AMX-1`): `olds.py`, `sim.py` (outputs above); `grep -c -F` for the new anchors (1 each); the readers grep and its control. Nothing written but this review.
