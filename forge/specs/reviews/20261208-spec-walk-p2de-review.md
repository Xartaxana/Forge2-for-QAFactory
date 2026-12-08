# Review t-9623: spec walk drafts p2d (A1-A6) and p2e (A7-A23) (critic, 08.12.2026)

Object: `forge/specs/20261208-spec-walk-p2d-draft.md` and `-p2e-draft.md` at 0a0e410 (working tree equals HEAD for both). Brief `20261208-spec-walk-p2-4-brief.md`. Base of the Old quotes: `/home/user/wt/merge-20261208` at cd2b6e0. I read sibling drafts only at the seams T1-T7.

## Verdict lines

- p2d: blocker -- 1 blocking finding (D1, size over the DoD cap); failure_class: capability. D2-D5 are fix before apply; D6 and D7 are non-blocking.
- p2e: blocker -- 1 blocking finding (E1, `refs.py check` red); failure_class: capability (no shell, so refs was never run). E2-E5 are fix before apply.
- p2d whole: fit -- sections 1-9 and Forks F1-F4 are present, and the file ends on F4's route line. There are 35 ruling rows for the 35 t-9212 rows of A1-A6. Each of A1-A6 has its two-question passage.
- Old quotes: fit -- p2d 60/60 and p2e 66/66 each give `grep -F -c` 1 and `str.count` 1 at cd2b6e0. No passages overlap. No New holds another Old. All 15 of p2e's line insertions land at a line end. The fork Olds also count 1 each: p2d F4 in part 4, p2e F1 and F2 in part 3.
- headings: fit -- no heading in either draft starts with a card id.
- line references: p2d fit (0 refs findings); p2e blocker (E1).
- sizes: p2d 40268 bytes, blocker (D1); p2e 38289 bytes, fit.
- two questions and the third: fit -- `project differs:` / `free agent:` appear 6/6 in p2d and 17/17 in p2e. The third question is answered in A1 (`run_stage.py` cap watch), A9 (`stand.py`) and A18 (`after_compaction.py`). Tools owned elsewhere are named in each draft's section 4.
- light rules (every form a default, the practice adopted, minimum code): fit_with_fixes -- D3 adds a second glob matcher; E3.
- one road: fit_with_fixes -- D3 (two matchers for one glob set); E4 (an agent-recorded run passes G2.1 beside C4-4's T5 text).
- VARIETY: fit_with_fixes -- E3 (a waived G3.P in a project that keeps a mock base); D2 and E2 (night).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- D3, D6. Grepped: `night`, `rebuil|report line|What you decided`, `test_form|runner-forms`, `template_missing`, `obtained_by`, `waived`.
- CODE QUALITY: none found: spec text only.
- tests: fit_with_fixes -- D6 is a duplicate row. Every other new K row has its source (a ruling, seam or owner word).
- ruling tables: fit -- p2d 35 rows and p2e 44 rows equal the t-9212 counts per card (A18 and A23 have none).
- class completeness: ruling Ж -- every `night` line of part 4 (6) and part 4-2 (5). T3 -- the `report`/`rebuild` words in both parts. Waived-stop moves -- G1.P and G3.P across A2-A7.
- probe: none -- this is a spec-draft gate; there is no code and no runner with `--root`.

## Findings

D1. BLOCKING (DoD, brief section 5). p2d is 40268 bytes, 268 over 40,000. Smallest fix: cut at least 300 bytes from sections 7-9. The Grep-count prose of the blind-spots line alone is about 600 bytes.

D2. Fix before apply (ruling Ж, brief rule 7; A1). A1-p5 and A1-p6 make night "waits for the night-mode card", but the same card keeps three lines that say otherwise. K2 keeps "`stopped` (night)". K5 keeps "a raise in night mode refused". The test row keeps rung "night". Siblings left untouched: A3 "comparison/night -> the launching model answers from `answers/`", A4 "comparison/night -> answers from `answers/`" and A5 "comparison/night: `arm.py` passes" (each Old found once). Smallest fix: K2 "/ `stopped` (comparison); night: waits for the night-mode card"; K5 "a raise in comparison mode refused"; test rung {1, 2, 3, comparison}. A3-A5 become "comparison -> ...; night: waits for the night-mode card".

D3. Fix before apply (one road; A2-p6). The facts list of "project files each proposed glob matches" and the hook (C4-5) read the same `test_form` globs, but no text says they use one matcher. Input: glob `src/*.ts`. Under `fnmatch` the `*` crosses `/`; under `glob` it does not. The person then approves the 3 files she was shown while the hook opens 300. Smallest fix: "matched by the hook's own matcher (one library function, C4-5)". Add a K row: "on a fixture, the facts list equals the hook's allow set".

D4. Fix before apply (seam T6). T6 says "A3 (p2d) cites" the О1/О3 text, but A3 cites nothing (`О1|О3|supplied|T6`: 0 hits in p2d; control: `T2`, 3 hits). Smallest fix: one clause in A3 Delivers. "A requirement or material the person supplies at a later stage, and a pass she gives at its original step: C4-1/C4-3 О1, О3 (p2a)."

D5. Fix before apply (T3 residue, part 4). Two lines are untouched: A4 "an `exits` row and the report line (r3 M7)" (with its twin in the test line), and the A6 D4 row "re-run at every rebuild". Each counts 1 at the base and 0 in p2d. Smallest fix: "the facts line"; "re-run at every revision".

D6. Non-blocking (tests; A5-p10). The new `test_exit_check.py` D4 rows {same language, other language, rows missing/extra} duplicate A6-p9's D4 rows {same language, covered, missing id, extra id}. Smallest fix: A5's test line says "D4 rows: A6".

D7. Non-blocking (A5-p1). The amends text describes frame 2d as "a repository file and a chat text showing the same record rows". The applied frame 2d no longer mentions a chat text. Smallest fix: "frame 2d (the performer writes the document, C3-5; its chat text: A6)".

E1. BLOCKING (DoD; edge "no line-number reference"). `refs.py check` gives "refs: red, 6 findings", all in p2e: A13 #4 Old and New (a `SKILL.md` line range), A14 #4 (a `SKILL.md` line), A15 #3 (a `qa-requirements-tester.md` line), A21 #1 and section 8 (a `part3` line). The legacy row of part 4-2 holds these tokens, so the applied file stays green, but the draft has no legacy row. Smallest fix: re-anchor each Old on text that avoids the token. Each of these counts 1 at the base: `models.json); plan v1.7.` (A13 #4; New "...; plan v1.7; plan spec-walk ruling К."), `plan v1.10 F3.` (A14), `plan V6.` (A15), and an A21 Old ending at "stand in no exit column," (the token stays in untouched text, as p2e's own section 8 rules). Section 8 also needs rewording. A9 #5 carries a `hardening-gate` line number, a line reference refs' pattern misses; re-anchor it the same way.

E2. Fix before apply (ruling Ж, brief rule 7). Ruling row 38 says A19 "night: waits for the night-mode card", but no passage writes it. A7 #10 writes a new "comparison/night -> `mock_base` as prepared". A12 "comparison/night -> stop named in the report" and A14 "same in comparison/night" are untouched. Smallest fix: an A19 passage: Old «comparison/night -> no question, launch refused, reason in the report» (1 at base), New «comparison -> no question, launch refused, reason in the report; night: waits for the night-mode card». A7 #10 gets "comparison ->" plus the night clause. A12 and A14 get the same, or a one-line reason to keep them.

E3. Fix before apply (VARIETY; seam with p2d A2-p6 and frame 2e). `mock_base` is written only by the approval move. Frame 2e says "a waived plan stop never confirms a root", and p2d A2-p6 writes no knowledge row for a waived G3.P. A7 does not walk this case. Input: `stops_waived: [G3.P]`, and the project keeps `test/mocks/`. Then `mock_base` stays absent. Either every mock fails G4.6 ("under a `mock_base` path"), or F75 asks "no base" for a base that was found. Smallest fix: an A7 edge: "a G3.P waived by `stops_waived` writes no `mock_base` (frame 2e, A2); the found base is named in F75's question as the proposal, and her answer writes the key". Add a K row for it.

E4. Fix before apply (seam T5; L-114 note 08:33). A9 #2 counts "a probe by the project's own health check -> a `runs` row with its `obtained_by`, accepted by G2.1". G2.1 is a presence check (frame 3), and the `product` stage has no critic (part 3 stage row: critic `none`). So a run the agent only `record`ed passes on the agent's word alone, which is the case C4-4's T5 text (p2b) governs. Smallest fix: "the project's health command run through `run_tests.py run --command` (or `stand.py probe`), the tool recording it; a run only `record`ed rests on the agent's word: C4-4's T5 text holds".

E5. Fix before apply (T3 residue, part 4-2). Three lines are untouched: A10 'appear in the report "What you decided"', A16 'report "test changes after red not compared"', and A22 '`impossible`, report "not proven"'. Each counts 1 at the base and 0 in p2e. Smallest fix: make them facts items ("the facts' decisions list", "the facts' unknowns", "the facts' Not proven list").

## Seams T1-T7 and the writer column

- T1: agrees. In p2d A6-p4 and A6-p7, `template_missing` is written by `ask.py` through `record.py`, one row per form and language per story. This matches p2c's kind list and p2a K9. The case with no story is p2a's fork P2A-4. A1-p4 equals p2c's E3 text. p2e names no kind.
- T2: agrees. A3-A5 carry stop ids only, and A3-p4 says `stops_waived` is neither read nor written. A2-p6 follows frame 2e. p2e A10 #5 matches C3-6's S1 text and p2a's waive choice in C4-3. F1 would widen T2 (see Forks).
- T3: two ways -- D5, E5.
- T4: n/a -- neither draft writes delivery text.
- T5: two ways -- E4.
- T6: missing -- D4.
- T7: agrees. The A1 numbers are defaults with key `caps`. `build_identity_timeout_s` (A9) and `test_timeout_s` (A14) are default keys. `fix_rounds_max` and `timeout_runs_max` are frame 8 data rows: work kept, the rest named, the person's word as door.
- Writer column: fit. p2d writes only part 4 and p2e only part 4-2. Changes outside them are forks: p2d F1 (C4-1) and F4 (section 1); p2e F1 (C3-2) and F2 (C3-6).

## Forks

- p2d F1: counter-proposal. Option (a) asks a question per waived stop, which runs against the owner's Q3 answer ("frees her from the same question in every story"). Option (b) runs against ~21:13. Counter (c): a waived G1.P or G3.P confirms no content and asks nothing. Expectations from assumptions stay `none`. Proposed tests stay "approved, no test written". Late REQs stay unconfirmed. Each is listed in the facts as "awaiting your word". G6.P is never waived, so it shows them, and her answer there confirms (A3's existing road). Write this once in frame 2a, beside "moves as on approved" and 2e's root clause; A3-A5 and C4-1 cite it. If the Lead reads this as two owner words meeting, it goes to the owner. The decision is the Lead's.
- p2d F2 and F3: owner forks, untouched.
- p2d F4: agree. p2d writes it, since part 4 has no other writer (brief section 2).
- p2e F1: agree with (a). The frame 3 header says "`X` rules run at every exit", and frame row X7 stands. C3-2's "X1-X6 implied on every row, not listed" counts 1 at the base.
- p2e F2: agree with (a). Both Old quotes count 1 in part 3.

## Spot-checks

- Old-quote script (scratchpad `t-9623-1`, `python3 -I`): 0 BAD lines. Controls: `Turns` 1 in part 4, `X1-X6` 2 in part 4-2 (the miscount path works).
- Base equality: cd2b6e0 is an ancestor of 0a0e410. Part 4, part 4-2, part 3 and RULES are unchanged between them; the frame differs only in its F9 history note.
- `refs.json` legacy row for part 4-2 holds all six tokens E1 names. That is why E1 is red only for the draft.
- Frame 2e "a waived plan stop never confirms a root": present (read). C3-6's `stand` row reads "A9 fields", so p2e's F2 is a precision fix, not a new key home.

## Trail

- Read: both drafts whole; the brief; seams; plan rulings and owner answers; t-9212; t-9587; base C3-6, frame 2d, 2e, 3; base parts 4 and 4-2 at the hits; p2a-p2c at the seam hits.
- Commands: `wc -c`; `refs.py check`; the Old-quote, overlap and insertion scripts; `grep -F -c` of each fix anchor (1 each); two-question counts; `git diff --stat cd2b6e0 0a0e410`.
