verdict: fit_with_fixes -- 0 blocking findings, 7 non-blocking (N14-N20); N9-N13 all closed; D-8 conditions (1)-(4) all hold, (2) and (4) with fixes; card C4-11 holds as a card; the move of 5b changed no cited word but dropped one residual and section 1's reach (N19, N20)

# Critic verdict t-2119, round 4: draft r4 (fa45f02)

Reviewed: `forge/specs/20261130-factory-problems-apart-draft.md` (35,905 B), `forge/specs/20261130-collector-card-draft.md` (39,339 B), `forge/specs/20261130-secret-parser-draft.md` (7,960 B), all by `wc -c` at fa45f02. Read against review 3, D-8 (`words.py show D-8`, a `decision` of scope factory, not her word), dispatch d-2119h and `git diff b8b7a97..fa45f02` on these three files. Scope as dispatched (d-2119i). FK10 is decided by D-8 and is not reopened.

Build-ability answer: a weaker builder can code C4-11 and C4-10 from the text. The seven fixes below remove small choices (an import site, a CI-or-witness key, a door text, one missing API name). None stops a build, so nothing goes back to the Architect.

## N9-N13 of review 3

- N9: closed. C4-10 Delivers keeps the API, `load_table` wraps `secret_rows.load(root, None)` and re-raises as `Cannot` with table path and door, finds the parser at `Path(__file__).parents[2]`, never `--root`. The fixture copies `secret_rows.py`, Readers name the three callers with their functions, K6 is the marker grep with its base control, the DoD reads K1-K6, and "unchanged (FK10)" is gone. Residuals: N14 (one API name), N15 (K6 on CI), N16 (the import site).
- N10: closed. FK10's reason now names the dependency ("the forge's live secret gate now runs factory code"), and C4-11 owns the `.next` sentence.
- N11: closed by the designer's stated departure. R1 is unchanged, and the residual is written as measured in R1, AD13 and AD9 (keyword argument plus comma). I re-probed r4's R1 (Trail): a period, `)`, `]` or `}` after the value, or a `.` inside it, gives no match; `<` after it and a keyword argument with a comma give a match. The text is exact.
- N12: closed. The carrier is "the story's last journal line for this stage and group", read for dedupe only. Edge (g) holds: C4-1 (part 3b) already has `next` compute state "from record + journal", and C4-6 `journal.py write` appends to `<story>/runs/journal.jsonl`. K12 adds "a move, then `no_move` again -> a second line". No second store is added.
- N13: closed in substance. C4-11 has no deps and lists its dependants, and C4-9 deps name C4-10 and C4-11. The accepted deps lines are not named as amended: N17.

## D-8 conditions

- (1) pure: holds. Delivers says "standard library only, nothing of the factory imported"; K1 reads the imports by `ast` against a pinned list; SC12 has the caller pass the knowledge rows and `stand` values. The draft is stricter than D-8 (no lazy factory import either), which is consistent.
- (2) API kept, wrapper, parser from own repo: holds with N14 and N16. Edge (b): every `ss.` use in `pre-commit`, `pre-push` and `test_hooks.py` survives the switch except one name the text leaves out of the kept list, `KEEP` (N14). `test_table_real_seed_rows` calls `ss.scan` with rows from `load_table` and a patched `ss.git`. It survives because `scan` keeps reading blobs through the module's `git`.
- (3) C1-5 edge covers the parser: holds. Edge (e): exactly one owner. C4-11 amends carries the sentence. C4-10 owns only `secret_scan.py.next` under the existing edge. FK10 points to C4-11. The insertion reads well after "(an unreviewed hook never gates work)".
- (4) early node, no deps: holds with N17.

## Card C4-11 as a card

- Delivers: fit. `load`, `hits` by `secret_scan.py`'s rule, one refusal type naming file, row and door.
- owns: fit (`secret_rows.py`, `test_secret_rows.py`; the parser at its live path is right, because it gates nothing until C4-10 is placed).
- keys: fit. K1-K4 each map to a row of the test line.
- edges: fit_with_fixes (N18). One clause belongs to callers it does not own.
- deps: fit_with_fixes (N17).
- Readers: fit.

## Edges (a), (c), (f)

- (a): holds. At the base the marker `secret-patterns/1` is in `forge/hooks/secret_scan.py` (the schema check and its refusal text) and not in `factory/tools/` or `factory/hooks/`. After the switch the schema check leaves `secret_scan.py`. `pre-commit`'s "found" door names the file, not the marker. Both statements can be true, at their two commits.
- (c): holds. The fixture repo gets the table from `mkroot` and `hio` from the copied `forge/hooks`. `secret_rows.py` copied to `<repo>/factory/tools/` is exactly `parents[2]` of the copied `secret_scan.py`. The parser imports only the standard library (K1).
- (f): the citations from the two other files match the parser file: Q22, R intro, R12, R21, C4-9 amends/Delivers/deps/DoD/Readers, section 1 AR-15, the check owners, FK8, FK10 and SC12. Against r3's 5b two things are lost: N19 and N20.

## Findings

N14 (non-blocking). `KEEP` is missing from the kept API. `pre-commit` (its `body`) and `pre-push` (its main) pass `keep=ss.KEEP` to `HIO.run_steps`. C4-10 Delivers ("its API stays (`load_table`, ... `DOOR`)") and Readers leave it out. Failure scenario: a builder who reads the list as complete and tidies the module constants (KEYS and KINDS do leave with `check_row`) moves `KEEP`, and every forge commit and push then crashes with an AttributeError. Fix (`secret-parser-draft.md` C4-10 Delivers and Readers): add `KEEP` to the list and to both hooks' function lists.

N15 (non-blocking). K6 cannot be "green on CI". Its control is a grep at the base, and a grep of source in a test is a pin on script source. C4-10's test line has no row for K3 either (a broken table, or a missing parser, under `pre-commit` and `pre-push` -> the table door). Fix (C4-10 test and DoD): add "K3 rows: the fixture without `secret_rows.py`, and a broken table, under both hooks". The DoD becomes "K1-K5 green on CI; K6 the builder's witness: the grep at head and at the base, both outputs in the hand-back".

N16 (non-blocking). The import site is half named. "`secret_rows` is imported inside `load_table`" works for `load_table`, but `scan` "matches through `hits`" and needs the module too. The builder must choose a global set by `load_table`, a second import, or a helper. Fix (C4-10 Delivers): "one helper in `secret_scan.py` imports `secret_rows` from `parents[2]/factory/tools`, called by `load_table` and `scan`; a failed import -> `Cannot`; nothing is imported at module import, so `import secret_scan` in the hooks never crashes".

N17 (non-blocking). Edge (d). The accepted deps lines are C3-2 "C3-1, C2-1 ...", C3-6 "C3-2", C4-4 "C3-1, C3-6" and C4-5 "C1-5 (secret table), C3-6, C4-6" (parts 3, 3b). None names C4-11, and C4-11 amends lists reading texts and K2 rows but not a deps edit. The node table (frame spec, the card list with a phase column) has no row for C4-9, C4-10 or C4-11. C4-11 must precede C3-2 (phase 3) yet carries a phase-4 id, and the amended-by map is silent. Fix (C4-11 amends): "deps of C3-2, C3-6, C4-4 and C4-5 gain C4-11; node-table rows C4-11 (phase 3, before C3-2), C4-10, C4-9; amended-by map rows C1-5, C3-2, C3-6, C4-4, C4-5 <- C4-11", applied by the Lead.

N18 (non-blocking). C4-11 edges keep r3's "a project row matching the factory's own output -> that write refused, door her word or the row fixed (P13)". A pure parser writes nothing and owns no writer, so a builder cannot meet it inside `secret_rows.py`. Fix: move the clause into the amended texts of C4-5 `secrets.py` and C4-9 `collect.py`, or mark it "(callers' edge)".

N19 (non-blocking). The move dropped section 1's reach. C4-11 and C4-10 DoD ask for "the RULES lines of section 1", and the parser file has no section 1. The collector manifest gives their builders only the parser file and the collector file, and BR5 still says "both files". A builder cannot find the lines its DoD names. Fix (collector manifest, BR5): for C4-11 and C4-10, also give the first file (section 1, section 6 FK10, section 8 SC10, SC12). BR5 then says each builder gets the files its card cites.

N20 (non-blocking). r3's C4-10 DoD carried "AR-1 ... key, default and producer in one commit, its interview topic left to onboarding, phase 5: residual". r4 drops AR-1 and that residual from both cards. Yet section 1 still assigns "Universality across projects (... key, default, producer in one commit)" to C4-10 and C4-11, and neither owns the key row now (C3-6's amended text does). Fix: in section 1, give that RULES line to C3-6's amendment, and restore the onboarding residual in C4-11's C3-6 clause.

## Seam and class notes

- N14's surface is "names a caller reads from a rewritten module". I walked every `ss.<name>` in the three callers (Trail). `ss.run`, `ss.PIPE`, `ss.Popen` and similar are `subprocess.` substrings, not reads. Only `KEEP` was unlisted.
- N16 and N15 share the surface "where the new behaviour runs": import time, call time, CI or witness. I walked the module import, `load_table`, `scan` and the hooks' step processes.
- N17 and N19 share the surface "the card set's own index": deps lines, node table, amended-by map and builder manifest. All four were walked.
- class completeness: the axes walked were the callers' names, the import sites, the key carriers (CI or witness), the deps and index rows, and the lost lines of the move. N14-N20 are this round's fixes, with no leftover. They are spec text edits the Lead can fold in at acceptance.
- one road: fit. Every reader of the table, forge or factory, goes through `load`. Project rows come by data (the `knowledge` argument), with no branch on a name.
- VARIETY: fit. A table, row, project row or parser that is unreadable or missing fails closed with a door. Nothing defaults silently. On the door text, a missing parser gets the table's door "restore secret-patterns.yaml (C1-5)". That is fail-closed, but it names the wrong file. The smallest fix goes with N16: the `Cannot` text for a failed import also names `factory/tools/secret_rows.py`.
- DUPLICATION AND CONSISTENCY: none found beyond N14 and N17. Grepped `secret-patterns/1` over `forge/`, `factory/`, `.claude/` (positive control: `secret_scan.py` hits), and `ss\.[A-Za-z_]*` in the three callers.
- CODE QUALITY: n/a (draft).
- Ratchets and exclusions: none added.
- probe: none -- a draft gate with no new code behaviour. The R1 trials are measurements, not mutants.

## Spot-checks

- `git status --porcelain` at fa45f02: empty. `git log b8b7a97..fa45f02`: f3cf4bb (r4 and the move), 8d73619 (a trail line), the merge of main.
- D-8 `open`: "the fourth and last designer round ... then a critic; a blocker after it returns the card to the Architect" -- read through its status fields.
- `test_table_refused` asserts `ss.TABLE` and "restore secret-patterns.yaml (C1-5)" in the refusal. The C4-10 wrapper keeps both (K2).

## Trail

- Read: dispatches d-2119i and d-2119h; review 3 whole; D-8; the parser file whole; the full diff of the other two files; `secret_scan.py` lines 1-32, 60-84 and 113-132; `pre-commit` 1-40; `pre-push` 28-40, 145-160 and 262-270; `test_hooks.py` `mkroot`, `mkrepo`, 196-240 and `test_git_launches_hook_interpreter`; part 2 C1-5 edges; part 3 and 3b deps of C3-2, C3-6, C4-4, C4-5 and C4-1's `next` text; C4-6 `journal.py write`; the frame spec card table.
- Greps: `secret-patterns/1` (non-spec): `secret_scan.py` 2, `test_hooks.py` 2, the table 1; `ss\.` names per caller as above; `secret_scan` readers: `ci-jobs.json`, `foreign_write.py`, `secret_scan.py`, `_io.py`, `test_hooks.py`; the new ids over `forge/`: only the drafts, `owner-words.yaml`, the Architect queue and one recon file.
- R1 probe `scratchpad/t-2119-1/r1probe.py` (r4's R1, `\|` read as `|`, inputs assembled at run time), `python -B -I`: plain True; period after False; `)` after False; `]` after False; `}` after False; `.` inside False; `<` after True; keyword argument plus comma True.
- Byte counts (`wc -c`, fa45f02): 35905, 39339, 7960.
