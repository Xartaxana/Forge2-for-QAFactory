# History taken out of 20261125-forge2-light-factory-spec-part2.md (pass 3, R2 (a), D-57HOU, 09.12.2026)

Moved verbatim; never edited again; answers only "why".

## Revision r1
- r1.1 -> part 1 r1 (12a00c2c8), plan v1.3, part 3 named; part 1 section numbers cited are unchanged in r1; C3-*/C4-* bodies -> part 3; C0-1 copies part 3 at acceptance -> line 1, 1, C0-1, C2-1, C2-5
- r1.2 -> new body C2-8; fork F51 -> C2-8, 3
- r1.3 -> F15-F23 taken as (a) by the Lead, section 3 shortened; owns per (a) in C0-5, C1-1, C1-6, C2-4, C2-7; F18 hook definite; C1-2 budget counts role files -> 3, C0-*, C1-1, C1-2, C1-4..C1-6, C2-4, C2-7
- r1.4 -> one table `factory/data/secret-patterns.yaml` owned by C1-5; absent -> both hooks fail closed -> C1-5
- r1.5 -> one job list `forge/ci-jobs.json` for `ci.yml` and `ci.py` -> C1-6
- r1.6 -> `seeded.py` launches only via `arm.py launch --task`; no seed from a truth table; seed source F50 -> C2-6, C0-4, 3
- r1.7 -> both truth tables frozen at their acceptance commit before any page or seed; C2-2..C2-6 deps name it -> C0-2, C0-3, C2-2..C2-6, 1
- r1.8 -> `score.py` counts `passes`; every run in `mode: comparison` -> C0-4, C0-5
- r1.9 -> swept owns of the 20 index rows, order line, section 6 rows: only the r1.3-r1.5 mismatches; order gains C2-8 -> 1; small choices -> 4; `- Delivers:` label made uniform -> C0-2, C0-3, C1-3, C1-5
- size -> 50343 bytes as returned, over the cap; F52 (a): C2-* bodies moved to part 2b by the Lead's script -> 2, 3


## 5. Trail
- Read: part 1; plan 16-45, 170-215, 927-983, 1062-1263; the five given digests; mybooks truth, `judgment.yaml`, `factory-vs-free-agent.md`, `free-agent-prompt.md`, `answers/README.md`, `RUN-INSTRUCTIONS.md:1-80`; ao3 `RUN-INSTRUCTIONS.md`, `factory-vs-free-agent.md`, `answers/README.md`, `notebook.md:470-494`; `stand.ps1` heads; `docs/TESTING.md:36-125, 217-256`.
- Read for r1: part 1 r1 lines 1-369 (Revision r1, section 1, 2a-2g, 3, index of 4, 5, 6, 7); plan v1.3 headings, «Фазы» 1078-1095, «Цена» 1186-1201, "Reshila sama" 1226-1265; verdict t-1915 lines 70-121 (fixes 9-19), 220-234.
- Measured: Glob listings (mybooks `factory-vs-free-agent/{answers,stand,story}/**`: 31 files; ao3 folder top: 3; `judgment*.yaml`: 1); `XPANBFLFA-44.xml` named at `RUN-INSTRUCTIONS.md:97-98` (Grep); old ratchets non-blank lines (Grep `.` count: lint 337, crap 483, dup 520) and imports (Grep `^(import|from)`); old lint ratchet = pyflakes (`lint_ratchet.py:1`).
- Lead facts (t-1918 `facts:`): r0 at 3b6da0190, 39183 bytes; no C2-8; index 20 rows `| P2 |`; the two one-file run results named twice each (now 0); `secret-patterns` 0.
- Not read: every file under `experiments/**/runs/` (names seen in Glob only).
- Estimates (Lead commands): `XPANBFLFA-44.xml` location (`Get-ChildItem C:/QAFactory/mybooks-stand -Recurse -Filter XPANBFLFA-44.xml`); `coverage` tracer (F17); carried calibration count (C1-7); this file's size, `estimate`: Grep line-length bands (`^.{N,}` counts for N = 50..1500 step 50; 268 lines) on the first r1 write gave at least 45 KB of characters, about 51 KB with a 25-character mean remainder per line; the revision block and section 3 were then shortened (about 2.5 KB) -- `python -B -c "import os,sys;print(os.path.getsize(sys.argv[1]))" <this file>`.
- Readers (rule 7): every file is new in an empty repository. Shared files inside this spec: `secret-patterns.yaml` -- written by C1-5 only; read by C1-5's pre-commit, C4-5 `secrets`, `rows.py` (part 3), unchanged there; `ci-jobs.json` -- written by C1-6; read by `ci.yml`, `ci.py` (C1-6) and the pre-push hook through `ci.py` (C1-5), unchanged; `arm.py` -- written by C0-4; called by C2-6, C2-7, C2-8, C4-7, unchanged there.
- Plan vs part 1: r0 disagreements F18, F19 closed by (a); plan "phase 2 parallel to 1" vs part 1 section 6 decided by part 1 (C2-1 code waits); plan v1.3 extends the F5 seed rule to both truth tables (C2-6).

## Forks and small choices, moved after their choices were stated in the cards (pass 3, L-203HOU)

## 3. Forks

F15-F23 (plan v1.3 "Reshila sama"): bodies apply (a). F50-F52: taken as option (a) by the Lead until the owner's word.

**F15** (C0-3, C0-5): which free prompt (the used one is under `runs/`, ao3 `RUN-INSTRUCTIONS.md:18`)? (a) Past filled prompts, money-checked by the Lead, ao3 placeholders restored: continuity with 12.11, 24.11. (b) One new template. Status: taken as option (a) by the Lead until the owner's word.

**F16** (C1-1): typed agents need `.claude/agents/`; plan 3.4 says one file. (a) Thin role files inside the 12 KB. (b) None: no per-role tool limits. Status: taken as option (a) by the Lead until the owner's word.

**F17** (C1-3): which ratchets? (a) New at zero: `ast`, pyflakes, `coverage` (tracer `estimate`: `python -c "import coverage, pyflakes; print(coverage.__version__)"`). (b) Old tools (337, 483, 520 non-blank lines, Grep `.` count, `C:/QAFactory/forge-repo/tools/{lint,crap,dup}_ratchet.py`). Status: taken as option (a) by the Lead until the owner's word.

**F18** (C1-4, C1-5; plan 3.3 vs 3.5): snapshot trigger? (a) Fifth hook, pre-compaction, writes only, fails open. (b) By hand: auto compactions missed. Status: taken as option (a) by the Lead until the owner's word.

**F19** (C1-6; part 1 F14): `forge/tools/ci.py` unowned. (a) C1-6 owns it, door in `test_hooks.py` push rows. (b) The hook parses `ci.yml`. Status: taken as option (a) by the Lead until the owner's word.

**F20** (C0-1): spec home after the copy? (a) `forge/specs/`, forge-repo copies frozen. (b) Mirror: drift. Status: taken as option (a) by the Lead until the owner's word.

**F21** (C0-5, C2-7; part 3 C4-7): where run outputs live? (a) Run folders `measure/runs/baseline/`, `measure/runs/craft-pages/`, money stripped, raw logs in `copies_root`. (b) Outside, by sha256 (fr:A24). Status: taken as option (a) by the Lead until the owner's word.

**F22** (C2-4): stage 2 had no page (refs:A29, A30; slices:A9, A22, A25). (a) `factory/craft/stand.md`. (b) Fold into `exploration.md`: W1 names stage 2 missing. Status: taken as option (a) by the Lead until the owner's word.

**F23** (C2-7): what accepts the pages? (a) No worse than the baseline's worse run per countable row; seeded catches >= `without`, no more false alarms; wall, tokens within 5x (over 2x a finding). (b) Seeded sets only. Status: taken as option (a) by the Lead until the owner's word.

**F50** (C2-6; plan v1.3: truth-table bugs never seeds, both projects): where seeds come from instead. (a) Inputs authored for each set, incl. a small static fixture product with planted roots for manual-pass/exploration -- costs authoring the fixture, never touches a measured product. (b) Faults planted into a measuring copy of MyBooks at places no truth card names -- cheaper, realistic, but the pages arm meets the measured product before C2-7 and C4-7. Rec (a); C2-6 is written to (a).

**F51** (C2-8; plan phase 2 row says "six stages"; part 1 section 3 puts a critic in G3, G4, G6): (a) Walk the three critic contexts too (nine contexts) -- the "within 2x" ceiling covers the whole story, so leaving them out errs green. (b) Six stage contexts only, critics named unmeasured -- cheaper, but the outcome can then only be `incomplete`. Rec (a); C2-8 is written to (a).

**F52** (rule 8 size cap vs the brief's "one body to part 3"): this file, complete, is over 40000 bytes (estimate, section 5); no single body frees enough (largest C2-1, about 4.6 KB). (a) Phase 2 bodies C2-1..C2-8 move whole to `...-spec-part2b.md` (owns disjoint from C0-*, C1-*); the part 1 index column `P2` reads `P2b` for them -- two documents under the cap, nothing cut. (b) C2-1 and C2-8 move to part 3 -- fewer files, but phase 2 bodies split across two parts. (c) The cap is raised for this file -- not the designer's call. Rec (a). Decided (a): the Lead's script moved the bodies byte for byte at acceptance; nothing cut.

## 4. Small choices closed
- Digest-scoped ids `refs:`, `slices:`, `fr:`, `fp:` (all digests use `A<n>`).
- One test file per tests-owning card, one table each (TESTING.md «Бюджет / Файлы»); `arm.py` rows live in `test_score.py`, its docstring names both tools.
- The English check is the second scan of `universality.py` (scope all of `factory/`; names scan `factory/tools/`, `factory/hooks/`).
- Snapshots in `logs/journal/snapshots/`; `protected-roots.json` in `forge/hooks/` (inside owns).
- `score.py`'s rule table is a constant citing its source lines (same for both projects: one home).
- Stand scripts byte for byte; machine paths restated as `project.yaml` rows.
- ao3 truth version `v2026-11-25-hand`; `judgment/2` (closed verdicts), `judgment/1` kept as history.
- Ratchet exits 0/1/2/3 as the old forge (`crap_ratchet.py:30-36`).
- Freeze = the card's acceptance commit, its hash in the hand-back and journal line (a commit cannot carry its own hash).
- C2-8: the MyBooks story (stand and answers in place); ratio against the baseline mean, spread beside it; run rows as a table in its one owned file, stub and raw logs in `copies_root`.
- `secret-patterns.yaml` and `ci-jobs.json` row shapes as in C1-5, C1-6; run results named `result.md` inside the run folder.
- Part 3 copied into `forge/specs/` at its acceptance (C0-1).
