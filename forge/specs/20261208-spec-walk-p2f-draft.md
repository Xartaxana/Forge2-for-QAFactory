# Spec walk phase 2, row p2f: the explore launch (part 4-3) and the thin pass (part 7) -- designer draft (t-9613, 08.12.2026)

Brief `forge/specs/20261208-spec-walk-p2-4-brief.md` row p2f: A36 (`...-spec-part4-3.md`), A27 (`...-spec-part7.md`). Base: worktree `/home/user/wt/merge-20261208`, commit cd2b6e0; every Old quote was counted there with Grep: 1 each. Rulings А-Л, phase-1 decisions, D-38 and S1-S12 stand; brief seams T1, T3, T7 applied. No heading or card id changes. Part 7 holds only A27: its sections 1, 4 and 6 are edited where the card changes (small choice 1).

## 1. Scope, invariants, variety, checks

Scope: every inventory row of A36 (t-9212, 6 rows) and A27 (t-9213, 15 rows) gets a ruling (section 4); every amend line of brief section 3 for A36 and A27 is taken (section 5); each card gains `project differs:` and `free agent:`. Not here: the bodies of C3-x and C4-x (phase 1 and p2a-p2c), A1, A21, A24, A26, the frame (forks Q3), `factory/RULES.md` (p2c rewrites PL16-PL19).

Frame invariants touched and how kept: P31 (route and the explore step one for all; the thin pass still one road through `arm.py` -> `run_stage.py`); AR-27/AR-28 (a report not written is `not reached`; an unbuilt file is never read as empty); AR-29/P27 (code gives facts and the `delivery` hash, the critic judges the document; the thin pass names its report "not critiqued"); P9 and W-235 (no factory defect in a person document: PL12, PL13); AR-9 (the refusal of a test write without a launch-time root names its door; the explore cut names the person's raise); P13 with ruling Ж (no `passes`, no raise and no new root in a comparison); AR-1 (`other` rows stay rows of the one loader).

`factory/RULES.md` lines touched (DoD section 10 holds the check each demands):
- Universality: every form is a default (report form and place, bug form, levels); open variety (an `other` word stored and printed, never refused); `project differs:` and `free agent:` per node.
- Delivery and reporting: a factory-owned fact never in the story's report (PL12, PL13; RULES text by p2c, PL17-PL19).
- Continuity: every field read has a producer -- the `delivery` row (report performer through `record.py`), the `not_built` row (`run_stage.py start`, C4-1 thin node), `knowledge_given:` (`context.py`, journalled by C4-1), the clone's knowledge (`arm.py prepare`, S12).
- Refusals and doors: the `repositories` edge and the explore cut name a door.

Variety walk (frame section 1 axes): axis 3 touched -- `runner-forms.yaml` rows a parse helper in the C4-4 thin node (ruling Е); axis 6 touched -- the test report in the form taken at `docs_place`, recorded by its `delivery` row (ruling А); axis 9 -- no stop in the thin pass (`stop: none`), the explore cut asks nothing (unchanged); axis 10 -- document language only by the person's word (C3-5, unchanged); axis 13 -- knowledge prepared before launch for both arms (S12); axes 1, 2, 4, 5, 7, 8, 11, 12 -- not touched: neither card reads a value of these axes differently.

Checks added or altered (owner served, class):

| check | card | owner | class |
|---|---|---|---|
| X7 in the thin gate file (an outcome row per given entry) | A27 (C3-3 thin node) | data | presence |
| reach bar = a live `delivery` row of `test_report` with its file (was "built") | A27 (3) | data (the Lead reads the record) | presence |
| facts item "Looked at beyond the requirements" with `stale: <why>` (was printed by the builder) | A36 | data (numbers, mark); the document's agreement: judgment (critic, P27) | presence; judgment |
| unbuilt card file -> operator line + `not_built` row (was a report line) | A27 (C3-2, C4-1 thin nodes) | data | presence |

Error direction and adversarial inputs (the reach bar now reads `record.py`'s `delivery` row): in A27-37; also a row for another document -> no `test_report` row, `not reached`.

## 2. A36 passages (part 4-3)

**A36-1** amends line. Old: "C3-5 test_report "Looked at beyond the requirements" + the mark `stale: <why>` (r4); frame 2a + the explore outcome is recorded as `exits` rows, no stage state; C3-5 test_report "Looked at beyond the requirements" (stopped at the cap)."
New: "C3-5 + the `docs_build.py facts` item "Looked at beyond the requirements" (each look with its outcome, its reason and the code-computed mark `stale: <why>`, r4; the explore `exits` outcome, `stopped at <cap>` included) and the same default-form item of `test_report` (spec walk p1a: a facts item; the report performer writes it in the form taken); frame 2a + the explore outcome is recorded as `exits` rows, no stage state."

**A36-2** Delivers, caps. Old: "its caps (A1 row `explore`: temporary 600 s, 100000 context tokens and a 30-turn watchdog)"
New: "its caps (A1 row `explore`: temporary defaults 600 s, 100000 context tokens and a 30-turn watchdog until a measured number replaces them; the person raises them as A1 "Raise" says, comparison no raise; ruling К)"

**A36-3** Delivers, the looks in the report. Old: "`docs_build.py` prints every look in "Looked at beyond the requirements" with its outcome, its reason and a code-computed mark `stale: <why>` when the row went stale after the look (a stale look is never counted as a look done)."
New: "`docs_build.py facts` lists every look under the facts item "Looked at beyond the requirements" with its outcome, its reason and a code-computed mark `stale: <why>` when the row went stale after the look (a stale look is never counted as a look done); the report performer writes the item in the form taken and the critic judges it against the facts (C3-5, P27)."

**A36-4** edges, the cut. Old: "no relaunch and no question (invariant: exploration never delays the route by more than its cap row; owner 20:50 Q9 "does not get carried away")"
New: "no relaunch and no question; the rows written stay and the facts item names the look `stopped at <cap>`; a longer look comes from the person's raise of the `explore` row (A1 "Raise"), never from a relaunch (invariant: exploration never delays the route by more than its cap row; owner 20:50 Q9 "does not get carried away"; ruling К check: the cut keeps the work and adds no launch, so it never makes the factory dearer than a free agent)"

**A36-5** edges, modes. Old: "comparison/night -> launched the same, questions answered from `answers/`"
New: "comparison -> launched the same, questions answered from `answers/`, no raise of its caps (ruling Ж); night -> waits for the night-mode card (ruling Ж)"

**A36-6** keys, K2. Old: "K2 explore cut at 600 s -> no relaunch, `plan` launches, the report says "stopped at the time cap""
New: "K2 explore cut at its time cap (600 s by default) -> no relaunch, `plan` launches, the facts item "Looked at beyond the requirements" names `stopped at the time cap`"

**A36-7** keys, new K7. Old: "an explore change to a tracked product file -> explore's X5 debt, then the conductor (r4)."
New: "an explore change to a tracked product file -> explore's X5 debt, then the conductor (r4); K7 a raise of the `explore` row from the person's answer (A1 "Raise", project-wide through key `caps`) -> the next explore launch carries the raised numbers; in comparison mode -> the row's defaults."

**A36-8** test. Old: "X5 change by explore -> explore's debt then the conductor (r4)}; `f/tests/test_docs_build.py` row an explore row staled after its exit -> printed stale (r4)"
New: "X5 change by explore -> explore's debt then the conductor (r4), a person's raise -> carried, comparison -> defaults (K7)}; `f/tests/test_docs_build.py` row an explore row staled after its exit -> listed in the facts with `stale: <why>`, not counted as a look (r4)"

**A36-9** new bullets before the stage-5 line. Old: "- Stage-5 exploration (F90 (a), decided by the Lead 25.11 ~21:47; the owner may cancel):"
New:
"- project differs: the explore step and its places (after `product`; at `reds` on a named goal) -> one for all (P31; a launch, not a stage); what is looked at -> the performer's goal row and the stage's knowledge entries (an exploration practice the project keeps is an entry, followed without a question); caps -> A1's temporary defaults, raised by the person's word, replaced by a measured number (ruling К); one look per `reds` stage -> a bound of the step (F74 (a), F90 (a)), a second goal listed `not_done: one look per stage`, never lost; no stand -> `not_done` with the attempt; where the look writes -> `work_root`, the person's place (decision 8); how the looks reach the person -> the facts item, written in the form taken (C3-5); env names, the `explore` launch row, the `exits` row words -> n/a -- package-internal.
- free agent: no -- a free agent explores when and as long as it likes and may drift from the story; here the look has its own capped launch that never holds the route, every look is a row with its outcome and staleness, and `plan` reads them; a cut keeps the written rows. Cost: one launch per story, two with a stage-5 goal (`estimate, not verified`: no run measured it).
- third question: A36 owns no tool; it adds a move to `run_stage.py` (C4-1: kept by the owner, W-353), the `--launch` mode to `exit_check.py` (C3-3: a gate) and a facts item to `docs_build.py facts` (C3-5: a helper); each stays for its card's reason. К check (A1 and A36, plan ruling К): a cut ends the look with its rows kept and no relaunch, so no cut makes the factory dearer than a free agent; no finding for the owner.
- Stage-5 exploration (F90 (a), decided by the Lead 25.11 ~21:47; the owner may cancel):"

**A36-10** stage-5 edge. Old: "Edges: no goal row -> no launch, the report line "Looked at beyond the requirements" says `not done at stage 5: no goal named`;"
New: "Edges: no goal row -> no launch, the facts item "Looked at beyond the requirements" lists `not done at stage 5: no goal named`;"

## 3. A27 passages (part 7)

**A27-1** section 1, told at entry. Old: "AR-10 told at entry (the one exit rule of the thin pass is printed by `context.py`"
New: "AR-10 told at entry (the two exit rules of the thin pass, X1 and X7, are printed by `context.py`"

**A27-2** section 1, gate count. Old: "Gate rows: the frame's 39 (X 6, G 29, D 3, W 1) and part 4's five make 44, one under F9's budget of 45 (recount: plan record 26.11 01:58 section 3); unchanged in content; the thin pass holds TWO of them (X1 at exit, W1 at CI), each portion adds its rows back,"
New: "Gate rows: the frame's 40 (X 7, G 29, D 3, W 1; X7 added by the spec walk, decision 7) and part 4's five make 45, AT F9's budget of 45 (recount: plan record 26.11 01:58 section 3; X7 counted 08.12); unchanged in content; the thin pass holds THREE of them (X1 and X7 at exit, W1 at CI), each portion adds its rows back,"

**A27-3** section 1, checks table. Old: "| X1 over the thin required leaves (only sections a later stage reads) | A27 (C3-2 rows, C3-3 row) | data | presence |"
New: the Old row, then the row "| X7 over the knowledge entries given to each thin stage (`knowledge_given:`) | A27 (C3-3 row; S6) | data | presence |".

**A27-4** amends C3-1. Old: "`record.py` whole (writer-bound sections and mode refusals included)."
New: "`record.py` whole (writer-bound sections and mode refusals included; the default `levels` with the open `level` word and `rung` a row or `other: <words>`, K8; foreign bytes kept as `.bin`, K9; the `delivery` row with `sha256` by `record.py add`, K10; `about: knowledge:<id>` with its `outcome`, K11). Built readers bring in the `delivery` fields (`docs_build.py facts`; the reach bar of (3)) and the knowledge `outcome` (`exit_check.py` `knowledge_outcome`, X7); `critic_findings.doc_sha256` lands with C4-2 (`portion:critic`)."

**A27-5** amends C3-2, report reads. Old: "the `report` row's `reads` = the sections its thin template prints (C3-5 line below)."
New: "the `report` row's `reads` as C3-2 (all live sections; the report performer takes what the form taken needs)."

**A27-6** amends C3-2, unbuilt files and context (PL12). Old: "a file of a card not yet built is not expected and is printed once in the report's "Factory defects" as `not built: <file> (<card>)`, never read as empty. Frame section 6 row "any `factory/data/*.yaml`" reads so."
New: "a file of a card not yet built is not expected and is printed once by `run_stage.py start` as `not built: <file> (<card>)` (an operator line, never a person document) and written as a `factory_findings` row `kind: not_built` once C3-1's typed fields are in (the L-15 collector card, p2c; kinds by p2c's list, T1); never read as empty. Frame section 6 row "any `factory/data/*.yaml`" reads so. `context.py` as C3-2: the fenced knowledge block, `knowledge_given:` and the X1 and X7 lines; per result kind the form taken, the default form's path, the facts path and the destination (S6, S7); `stops_waived` finds no stop to skip (every row `stop: none`)."

**A27-7** amends C3-3, row count. Old: "thin node = `gate-rules.yaml` with TWO rows: X1 (all frame 2c fields:"
New: "thin node = `gate-rules.yaml` with THREE rows: X1 (all frame 2c fields:"

**A27-8** amends C3-3, the X7 row. Old: "door: the row, an `empty:` row, or `passes`) and W1 (`when: ci`"
New: "door: the row, an `empty:` row, or `passes`), X7 (`when: exit`, debtor the exiting stage, `protects` "every knowledge entry given to a stage is acted on or named", `origin` "frame 3 X7; spec walk decision 7", door: the outcome row, `not_applicable` with why closing it; S6) and W1 (`when: ci`"

**A27-9** amends C3-3, predicates and `other`. Old: "`reasons.yaml`, `red-causes.yaml` whole; `exit_check.py` with predicate `row_or_empty` and the AR-18 output shape;"
New: "`reasons.yaml`, `red-causes.yaml` whole (their `other` rows stored and printed as written; the `provisional` reading of X6 lands with `portion:hygiene`); `exit_check.py` with predicates `row_or_empty` and `knowledge_outcome` (X7, S5) and the AR-18 output shape;"

**A27-10** amends C3-5 (p1a, PL13). Old: "C3-5: thin node = `person-docs.yaml` row `test_report` only; template sections: Look first (brief), Verdict (three outcomes), Sources read, Proven (per requirement its obligations' results), Product bugs (each with the C3-5 bug-draft fields), Not proven, Open questions, Not critiqued (`whole story: thin pass`), Factory defects, Appendix traceability; counts by code; `and N more` rendering as C3-5. Other documents and the bug form wait."
New: "C3-5: thin node = `person-docs.yaml` row `test_report` only, with its default form (the C3-5 `test_report` items, printed by `context.py`, never filled by code) and `docs_build.py facts --doc test_report`. The report performer writes the report in the form taken (the person's word, a project form found, else the default) at key `docs_place` and records its `delivery` row through `record.py` (`target: person`, `doc: test_report`, `path`, `form`; `sha256` by `record.py add`). An item whose record section waits gets the facts' `not recorded: <section>` line (C3-5 K5); Not critiqued names the whole story (no critic round exists in the thin pass); Product bugs carry the record's `bugs` fields in the project's bug form found, else the `export-bugs.md` items. No section list, no tail marker, no factory-defects item (PL13; W-235). D1 and `doc_seen` wait with `portion:report` (D1 at G6 compares the critic's `doc_sha256`; the thin pass has no critic). Other documents, the `bug_or_not` body and the cases and bugs results wait."

**A27-11** amends C3-6, C3-8 and the waiting cards. Old: "C3-6, C3-8: whole in the thin pass. C3-4, C3-7, C4-2, C4-8: wait (rows of the table)."
New: "C3-6, C3-8: whole in the thin pass (C3-6 K1-K12, its keys and entries written before launch by `arm.py prepare` for both arms, S12; C3-8 with `other`). C3-4, C3-7, C4-2, C4-8: wait (rows of the table; the C4-8 export tool leaves, spec walk decision 3)."

**A27-12** amends C4-1, the producer of PL12. Old: "the launch step list follows the rows:"
New: "`start` prints the `not built` lines and writes their rows (C3-2 line above; PL12); the launch step list follows the rows:"

**A27-13** amends C4-4. Old: "C4-4: thin node = `run_tests.py run|record`, `runner-forms.yaml` rows the measuring project needs,"
New: "C4-4: thin node = `run_tests.py run|record` (key `test_timeout_s`, S2; a run by the project's own tool recorded with `obtained_by`), `runner-forms.yaml` rows as a parse helper only, never a condition of a run or a write (ruling Е),"

**A27-14** amends C4-5. Old: "(A2's reading: no write under a `product` root outside its test-file form)"
New: "(A2's reading: no write under a `product` root outside its test-file globs, A2 `test_form`; in comparison mode the roots and globs `arm.py prepare` wrote before launch, S12, ruling Ж)"

**A27-15** contour table, C3-1. Old: "`record.py` whole; K1-K7 |" New: "`record.py` whole; K1-K11 |"

**A27-16** contour table, C3-2. Old: "`context.py`; K1-K5 | critic, stop, exit columns, filtered leaves (each portion) |"
New: "`context.py`; K1-K5, K8 | critic, stop, exit columns, filtered leaves (each portion); K6, K7 with the stops (`portion:person`) |"

**A27-17** contour table, C3-3. Old: "| C3-3 gates | X1 and W1 rows; `reasons`, `red-causes`; `exit_check.py` `row_or_empty`; K2, K3, K7 (X1 part) | every other row and predicate (portiones); K1 at the last portion | none |"
New: "| C3-3 gates | X1, X7 and W1 rows; `reasons`, `red-causes` (`other` included); `exit_check.py` `row_or_empty`, `knowledge_outcome`; K2, K3, K7 (X1 part), K11 | every other row and predicate (portiones; `doc_seen` with D1); K5, K9 with X6 (`portion:hygiene`); K12 with D1 (`portion:report`); K1 at the last portion | an `other` row printed as written, not judged |"

**A27-18** contour table, C3-5. Old: "| C3-5 documents | `test_report` thin template, `docs_build.py`; K1, K2, K5 | understanding, test_plan, manual_pass_report, bug form, D1 (`portion:person`, `portion:report`) | nothing |"
New: "| C3-5 documents | row `test_report`, its default form, `docs_build.py facts`; K1-K3, K5-K7 | other documents' rows, the `bug_or_not` body, K4, D1 (`portion:person`, `portion:report`) | nothing |"

**A27-19** contour table, C3-6. Old: "| C3-6 knowledge | whole; K1-K3 | - | - |" New: "| C3-6 knowledge | whole; K1-K12 | - | - |"

**A27-20** contour table, C3-7. Old: "| C3-7 targets | - | `portion:report` | `rows.py` prints `not built` |"
New: "| C3-7 targets | - | `portion:report` | `run_stage.py start` prints `not built: <file> (C3-7)`, an operator line (PL12) |"

**A27-21** contour table, C4-2. Old: "| C4-2 critic | - | `portion:critic` (with A13, A22) | report "Not critiqued: whole story" |"
New: "| C4-2 critic | - | `portion:critic` (with A13, A22) | the facts' Not critiqued names the whole story; the report says so |"

**A27-22** contour table, C4-8. Old: "| C4-8 export | - | `portion:report` | nothing (the report is `.md`) |"
New: "| C4-8 export | - | `portion:report`: what its phase-2 body keeps (the export tool leaves, decision 3) | nothing: the thin pass delivers the report only; bug drafts reach the person in it |"

**A27-23** (2) `launches`. Old: "Previews and intermediate report builds do not end the measurement;" New: "Intermediate versions of the report do not end the measurement;"

**A27-24** (2) run folder. Old: "`test_report.md` per run" New: "the test report per run (the file at its `delivery` row's `path`)"

**A27-25** (3) reach bar. Old: "| reach | test_report built | - | not built -> outcome `not reached` (below) |"
New: "| reach | the test report written: a live `delivery` row `target: person`, `doc: test_report`, its file at `path` (`sha256` not `none`) | - | none -> outcome `not reached` (below) |"

**A27-26** (4) portion membership. Old: "Every gate row of the frame and parts 4-6 except X1 and W1 belongs to exactly one portion"
New: "Every gate row of the frame and parts 4-6 except X1, X7 and W1 belongs to exactly one portion"

**A27-27** keys K1, K2. Old: "K1 the thin contour launches all six stages of the owner's MyBooks story in `mode: comparison` and builds `test_report.md` with no critic, stop or gate row but X1 (and W1 at CI); K2 `gate-rules.yaml` holds two rows, X1 and W1, each with `protects` and `origin`; the C1-2 count reads 2;"
New: "K1 the thin contour launches all six stages of the owner's MyBooks story in `mode: comparison` and ends with the test report written and its `delivery` row recorded, with no critic, stop or gate row but X1 and X7 (and W1 at CI); K2 `gate-rules.yaml` holds three rows, X1, X7 and W1, each with `protects` and `origin`; the C1-2 count reads 3;"

**A27-28** keys K9. Old: "K9 every page's generated How checked holds X1 and no absent row during the thin pass;"
New: "K9 every page's generated How checked holds X1 and X7 and no absent row during the thin pass;"

**A27-29** keys, new K12, K13. Old: "K11 `wall_minus_tests_s` over two overlapping test runs subtracts their union."
New: "K11 `wall_minus_tests_s` over two overlapping test runs subtracts their union; K12 a thin stage given a knowledge entry exits only with its outcome row (`not_applicable` + why closes it), else an X7 debt with its door, relaunch, counted in `returns`; K13 a data file of an unbuilt card -> one `not built: <file> (<card>)` operator line at `run_stage.py start`, nothing about it in the test report or its facts (PL12)."

**A27-30** edges, told at entry. Old: "`context.py` prints the stage's thin required leaves and X1's line;"
New: "`context.py` prints the stage's thin required leaves, the X1 and X7 lines and the knowledge block with `knowledge_given:`;"

**A27-42** edges, both worlds of the gate file. Old: "after it, two rows (X1, W1);" New: "after it, three rows (X1, X7, W1);"

**A27-31** edges, no launch-time root. Old: "`repositories` unknown at launch (F127 not done) -> every test write refused in comparison mode (N9) -> `not reached at tests: no launch-time tests root`."
New: "`repositories` unknown at launch (F127 not done: `arm.py prepare` wrote no tests root, S12) -> every test write refused in comparison mode (N9; ruling Ж: no new roots in a comparison) -> `not reached at tests: no launch-time tests root`; door: the owner's words in `answers/tests-root.md`, then both arms prepared again."

**A27-32** edges, record words (new). Old: "Portion size AT 8 / BEYOND above."
New: "Portion size AT 8 / BEYOND above. RECORD WORDS (spec walk): an `other` red cause, kind, rung or reason -> stored and printed as written, never refused, not judged before X6 lands (`portion:hygiene`); a project level word outside `levels` -> accepted, the performer maps it to a rung (C3-1 K8); a story file or answer of any size or encoding -> kept byte for byte (ruling Л, S11), the performer reads it."

**A27-33** edges, lightness. Old: "no new gate (X1 and W1 exist;" New: "no new gate (X1, X7 and W1 exist;"

**A27-34** test, dashboard row. Old: "`tokens_to_report` stops at the build event;" New: "`tokens_to_report` stops at the report stage's exit event;"

**A27-35** test, rows and launcher rows. Old: "{a file named by a built reader absent -> refused; an unbuilt card's file absent -> not expected, printed} (C3-2's file) | frame 2b, 6."
New: "{a file named by a built reader absent -> refused; an unbuilt card's file absent -> not expected, reported to the caller} (C3-2's file) | frame 2b, 6; `f/tests/test_run_stage.py` row {an unbuilt card's file -> one `not built` operator line at `start`, none in the test report or its facts} (C4-1's file, its thin node) | PL12."

**A27-36** test, exit check. Old: "`f/tests/test_exit_check.py` row {zero rules due -> exit 3 `unknown`}"
New: "`f/tests/test_exit_check.py` rows {zero rules due -> exit 3 `unknown`; a given entry with no outcome row -> X7 debt, `not_applicable` + why -> met}"

**A27-37** new bullets before owns. Old: "- owns: C:/QAFactory/forge2-repo/measure/runs/thin-pass/;"
New:
"- project differs: the measuring run itself (project MyBooks by the owner's word, her story, the seed, the bars, the portion rules, `portion_rows_max`, `thin_spread_max_share`, the run folders) -> n/a -- forge measuring, package-internal (ruling И; the spec walk leaves C0 cards). Inside the run each thin node answers as its card: report form and place -> the person's word, a project form found, else the default at `docs_place` (C3-5); levels -> the project's word, mapped to a rung (C3-1); tests roots and test-file globs -> written before launch from the owner's words by `arm.py prepare` (S12, ruling Ж); runner -> any, `runner-forms.yaml` rows a helper (ruling Е); content size and encoding -> kept (ruling Л); a factory file not built yet -> an operator line, never the person's document (PL12).
- free agent: no -- the thin pass measures exactly this question: both arms read the same seeded bytes and the same prepared knowledge, and a factory run worse than the free pair on any bar is a loss returned to the Architect before any portion ((3)).
- third question: A27 adds no factory tool: view `thin` in `dashboard.yaml` (C4-6's `dashboard.py`: a helper no role reads; stays); `arm.py --seed` (forge measuring, C0-4); `exit_check.py` over kept records (C3-3: a gate; stays).
- error direction (the reach bar reads `record.py`'s `delivery` row where it read a build): toward `not reached` -- no row, `sha256: none` or no file at `path` is `not reached`; a row naming an empty file or the facts file -> `reached`, and the seed judge reading that file finds no catch (`reached, seed missed`).
- owns: C:/QAFactory/forge2-repo/measure/runs/thin-pass/;"

**A27-38** section 4, small choice. Old: "- Thin exit = X1 over the narrowed required leaves;"
New: "- Thin exit = X1 over the narrowed required leaves and X7 over the knowledge entries given;"

**A27-39** section 6, gate file readers. Old: "`exit_check.py` -- one row, C3-3 thin node; `pages_check.py` -- present X rows, A21 line; `size_ratchet.py` -- counts 2 of 44 (budget 45), unchanged;"
New: "`exit_check.py` -- three rows (X1, X7, W1), C3-3 thin node; `pages_check.py` -- present X rows, A21 line; `size_ratchet.py` -- counts 3 of 45 (budget 45), unchanged;"

**A27-40** section 6, person-docs readers. Old: "`f/data/person-docs.yaml` (C3-5): `docs_build.py` -- one row, thin node;"
New: "`f/data/person-docs.yaml` (C3-5): `docs_build.py facts` and `context.py` (default form path, S7) -- one row, thin node;"

**A27-41** section 6, knowledge and record readers. Old: "The clone's `knowledge.yaml` (F127): `context.py`, the `outward_write` hook -- launch-time values; `world.py` unbuilt."
New: "The clone's `knowledge.yaml` (F127; written by `arm.py prepare` through `knowledge.py`, S12): `context.py`, `exit_check.py` (X7), `run_tests.py` (`test_timeout_s`), the `outward_write` hook -- launch-time values; `world.py` unbuilt. The record's `delivery` rows: `docs_build.py facts`, the reach bar ((3), the Lead). `factory_findings` rows (PL12): the collector card's view, unbuilt in the thin pass."

## 4. Rulings, one row per inventory row

| inventory row (file, card, item) | ruling | kept / changed: why |
|---|---|---|
| t-9212 A36 Delivers "once per story, after `product` exits" | P31; decision 8 | kept: the route and its steps are one for all; a project's order inside a stage is an entry |
| t-9212 A36 Delivers "600 s, 100000 context tokens and a 30-turn watchdog" | К | changed: temporary defaults, the person's raise (A1), measurement replaces them (A36-2, A36-7) |
| t-9212 A36 edges "no relaunch and no question" | К | changed: rows kept, the rest named, door the person's raise; not dearer (A36-4) |
| t-9212 A36 Delivers "at most once per `reds` stage" | К | kept: a step bound (F90 (a)), not testing policy; a second goal listed (small choice 3) |
| t-9212 A36 amends "the route stays six stages" | P31 | kept: explore is a `kind: launch` row |
| t-9212 A36 Delivers "writes only under `work_root`" | Г | kept: `work_root` is the person's (decision 8); elsewhere hook `outward_write` with its door (A2) |
| t-9213 A27 amends C3-5 thin template | А; PL13 | changed: row, default form and facts; no section list, no tail marker, no factory-defects item (A27-10) |
| t-9213 A27 amends C3-5 "Product bugs (each with the C3-5 bug-draft fields)" | А | changed: the project's bug form found, else the `export-bugs.md` items; the record's `bugs` fields stay (A27-10) |
| t-9213 A27 C4-8 row "nothing (the report is `.md`)" | А; decision 3 | changed: the export tool leaves; the report in the form taken at `docs_place` (A27-22) |
| t-9213 A27 amends C4-4 "`runner-forms.yaml` rows the measuring project needs" | Е | changed: a parse helper, never a condition; key `test_timeout_s` (A27-13) |
| t-9213 A27 amends C4-5 "no write under a `product` root outside its test-file form" | Г | changed source only: test-file globs (A2), roots written before launch (S12); the hook stays (A27-14) |
| t-9213 A27 edges "`repositories` unknown at launch ... refused in comparison mode" | Ж; S12 | kept: no new root in a comparison; the door is named (A27-31) |
| t-9213 A27 amends C4-5 "profile `hosts/claude-code.yaml`" | И (axis 8) | kept: the measuring run's harness; another harness, another profile |
| t-9213 A27 amends C0-2 "the owner's story file in the project's `story/` folder" | И | kept: forge measuring; the walk leaves C0 cards |
| t-9213 A27 amends C0-4 "`arm.py prepare --seed` ... applies `patch.diff`", HEAD fold | И | kept: forge measuring; a non-applying patch -> a new seed (edges "Seed") |
| t-9213 A27 K3 / edges "X1 debt with its door, relaunch, counted in `returns`" | К; Ж | kept: bounded by data row `refusal_relaunch_max`, exit `stopped` named; no `passes` in a comparison |
| t-9213 A27 edges "`sources` records "source unavailable" with the attempt" | Л | kept: the pass goes on; story bytes kept whole (A27-32) |
| t-9213 A27 edges "silence is no answer"; "with an assumption row" | Ж (V8) | kept: answers from `answers/` only; the question in the facts' Open questions |
| t-9213 A27 (4) "at most 8 rows per portion (data row `portion_rows_max`, temporary)" | И; К | kept: the Lead's procedure value; BEYOND splits, nothing lost |
| t-9213 A27 (3) bars "target 2, ceiling 5"; `thin_spread_max_share` 0.25 | И | kept: the plan's success bars; temporary data row |
| t-9213 A27 (2) "Project: MyBooks -- the OWNER'S word"; `measure/...` folders | И | kept: the owner's word; forge measuring folders |

## 5. Amend lines of brief section 3, taken

- p1a A36 ("Looked at beyond" + `stale: <why>` -> facts item): A36-1, A36-3, A36-6, A36-8, A36-10.
- p1c A36 ("unchanged beyond `other`"): taken with no text -- A36 holds no closed vocabulary of its own; the look outcome is A24's record word (ruling И, its free words are the reason; A24 is p3a's).
- p1a A27 (thin node = row, default form, facts, D1; sections = default-form items; no tail marker): A27-5, A27-10, A27-18, A27-21 to A27-25, A27-27, A27-34. Adapted: D1 waits with `portion:report` -- frame D1 at G6 compares the critic's `doc_sha256` and no thin stage has a critic, so D1 in the thin node would refuse every thin report; fork Q1.
- p1b A27 (C3-6 K1-K12; X7 with C3-3 as p1c writes them): A27-11, A27-19; X7 in the thin gate file: A27-1 to A27-3, A27-6 to A27-9, A27-17, A27-26 to A27-30, A27-42, A27-33, A27-36, A27-38, A27-39; placement confirmed by fork Q2.
- p1c A27 (levels/rung, `other` rows, open `level`, `delivery.sha256`, `outcome`, X7, `doc_seen`): A27-4, A27-8, A27-9, A27-17, A27-25, A27-32; `doc_seen` waits with D1 (A27-10).
- PL12: A27-6, A27-12, A27-20, A27-29 (K13), A27-35. Adapted: PL12's id of the collector card is written "the L-15 collector card, p2c": that card has no heading until p2c's cards land, and a heading-less card id in a scanned spec file is red in `refs.py check`; the Lead may restore the id once the heading exists.
- PL13: A27-10.
- Brief seams: T1 (kind `not_built` named by p2c's list), T3 (every "template", "builds", "prints" -> facts item or default form), T7 (A36 caps a default with a door; `refusal_relaunch_max`, `portion_rows_max` data rows with an exit).

## 6. Third question (ruling З)

A36 owns no factory tool (A36-9). A27 owns no factory tool; its factory files are the view `thin` in `dashboard.yaml` and its test (C4-6's `dashboard.py`: a helper no role reads; stays); `arm.py` and `test_score.py` are forge measuring (C0-4), outside the plan (A27-37).

## 7. Edges and invariants added or changed

- explore cut -> rows kept, `stopped at <cap>` in the facts, door the person's raise (invariant: a cut never makes the factory dearer than a free agent; К) -- A36-4.
- night -> waits for the night-mode card (Ж) -- A36-5.
- unbuilt card file -> operator line + `not_built` row (invariant: no factory defect in a person document, W-235) -- A27-6, K13.
- `repositories` unknown in a comparison -> refused with its door (invariant: every refusal names a door, AR-9; no new root in a comparison, Ж) -- A27-31.
- `other` and project level words -> stored, printed, never refused (invariant: open variety never blocks, RULES Universality) -- A27-32.
- report missing -> `not reached` (invariant: an unknown never passes, AR-27) -- A27-25, section 1 error direction.

## 8. Readers of every touched file

Lead's line, quoted: "code readers of the spec files | python -B forge/tools/dispatch.py context --all --owns <spec files> | forge/board/plan.json, forge/refs.json (ids and headings stay)". `forge/board/plan.json` -- unchanged (no card id changes). `forge/refs.json` -- unchanged (the A27 and A36 headings stay byte-identical; no heading added).
Blind spots (critic.md readers line), Grep on the base worktree, case-insensitive:
- pattern `spec-part4-3|spec-part7`, count mode: 23 hits in 18 files; in READER_ROOTS less RECORDS (`forge/tools/dispatch.py`) only `forge/board/plan.json` (2) and `forge/refs.json` (1) -- unchanged; the rest are under `forge/specs/` (RECORDS).
- pinned values: `Looked at beyond|thin template|portion_rows_max|thin_spread_max_share|stale: <why>|not built: <file>`, glob `!forge/specs/**`, count mode: 0; positive control, same tool, glob and flags with `|READER_ROOTS` added: 10 hits in 8 files.
- transitive readers: none (the factory has no code; Lead fact `ls factory`: RULES.md, data). Built path or name: none. Short stem: n/a.
- prose out of scope: part 4-3 section 6 (shared by A1-A23, p2d and p2e) says `person-docs.yaml` -> `docs_build.py`: still true of `docs_build.py facts`, unchanged; part 8 (A30, p3c) reads `wall_full_s` and the final checked report boundary, unchanged in meaning.
- stale base: environment check is outside this role's tools -- a tier with Bash is needed (base cd2b6e0 as the dispatch names it).
Factory files the changed cards name (no code exists; readers from the cards, `estimate`): `gate-rules.yaml` thin node -- `exit_check.py`, `pages_check.py`, `size_ratchet.py`, `rows.py walk` change in the C3-3 thin node (A27-8, A27-39); `person-docs.yaml` -- `docs_build.py facts`, `context.py` (A27-40); `stages.yaml` `report` reads -- `context.py`, `rows.py`, `exit_check.py` (thin values, A27-5); the clone's `knowledge.yaml` and the record's `delivery` rows (A27-41); `dashboard.yaml` view `thin` -- `dashboard.py`, `test_dashboard.py` (`tokens_to_report` boundary, A27-34, A27's own owns); `test_run_stage.py` (C4-1's file) gains the K13 row (A27-35).

## 9. Small choices closed

1. Part 7 sections 1, 4 and 6 belong to A27 (the file holds one card) and are edited where the card changes, so the file never says "TWO rows" beside a three-row card.
2. A36's new bullets go before the stage-5 bullet, which stays the card's last line (F90 note).
3. "One look per `reds` stage" stays a step bound, not a data row: T7 names loop thresholds; this is no loop (a second goal is listed, the reds performer may look inside its own launch).
4. The reach bar reads the `delivery` row (no build event exists); `tokens_to_report` ends at the report stage's exit event.
5. New keys take the next free ids: A36 K7, A27 K12, K13 (A27 K8 stays withdrawn).
6. Not critiqued in the thin pass = the whole story, derived from "no critic round", no new reader.

## 10. DoD for the applying dispatch

- `test:` (strongest first) `python -B forge/tools/refs.py check` green after the edit; each Old above `grep -F -c` 1 at cd2b6e0, and 0 after except where its New keeps it (A36-9, A27-3, A27-12, A27-32, A27-37: 1); `grep -c -E '^### A27 '` part 7 = 1 and `'^### A36 '` part 4-3 = 1, byte-identical (diff); after the edit, in part 7: `Factory defects`, `thin template`, `and N more`, `TWO rows` 0 hits each (control: `X7` >= 8); in part 4-3: "`docs_build.py` prints" 0 (control: "`docs_build.py facts`" >= 2).
- RULES change checks: `project differs:` and `free agent:` once in each card (Grep; control `- keys:`); every producer of section 1 named by an owning node (Read: C4-1 thin node line A27-12, A27-10, S12); no person-document line names a factory defect (Read of A27 C3-5 line).
- `designer:` this file once accepted; owns: part 4-3 (A36 only) and part 7.

## 11. Trail

Read: the brief; plan "Что меняется", "Решила сама", "Развилки первой фазы"; S1-S12; p1a, p1b, p1c section 5 (and p1a section 3); PL12-PL24 rows (Grep); t-9212 A36 and t-9213 A24-A27 rows; part 4-3 whole; part 7 sections 1-7; part 3 C3-1 to C3-8; frame 2g, section 3, section 8; A1 "Raise" (Grep); `factory/RULES.md` whole; `refs.py` scan, card-id and tracked-file logic, `forge/refs.json`.
Measured: frame section 3 gate rows by Grep `^\| (X\d|G\d\.[0-9A-Z]+|D\d|W\d) \|` -> 40 lines (X1-X7, G 29, D 3, W 1); the hits are their own control. Old quotes: 52 strings counted (Grep escaped regex, count or `-o` mode) -> 1 each. Class sweep of part 7 for stale words (`Factory defects|thin template|and N more|TWO rows|test_report built|build event`, then `docs_build|report builds?|preview|template|test_report\.md|X1 and W1|two rows`, `-o`): every hit is covered by a passage except the fix-round history line on t-1965 F34 ("end at the test_report build"), a dated record left as written.
Not read: part 8 bodies (A28-A30), A24 and A26 bodies, part 3b bodies, the L-15 card drafts beyond PL rows.
Size: `estimate, not verified` -- the designer has no shell; the Lead runs `wc -c forge/specs/20261208-spec-walk-p2f-draft.md` (written to stay under 40000).

## Forks

**Q1** (p1a A27 names D1 in the C3-5 thin node; frame D1 at G6 compares the critic's `doc_sha256`, and every thin stage row has `critic: none`): (a) D1 and `doc_seen` wait with `portion:report`; the thin node writes the `delivery` row, so D1 finds its data when it lands, and the reach bar reads the row -- written; cost: none beyond today's A27; (b) D1 in the thin node -- every thin report becomes a D1 debt and every run `not reached`, unless the frame D1 row is split into a presence half and a critic half (a frame edit, phase 1's file) and the thin file holds four rows. Rec (a). Owner: the Lead (p1a's line).
**Q2** (p1b A27 "X7 with C3-3"; taken as given, placement confirmed here): (a) X7 in the thin gate file -- written: C3-6 is IN whole (K1-K12) and X7 is presence like X1; cost: three thin rows, the frame plus part 4 total AT F9's 45, one outcome row per given entry per stage; (b) X7 in `portion:hygiene` with X2-X6 -- the thin file stays two rows and X7's cost is measured as a portion; cost: a thin run may drop a given entry unseen, so the measured factory is not the one that ships knowledge. Rec (a).
**Q3** (frame section 6 row "any `factory/data/*.yaml`", phase 1's file; A27 says the row "reads so"): recommended text for the Lead: "| any `factory/data/*.yaml` | its card | `rows.py` refuses the launch by name; a file of a card not yet built is not expected: one `not built: <file> (<card>)` operator line at `run_stage.py start` (A27, PL12) |". (a) apply with phase 5 -- rec; (b) leave the pointer in A27 only -- the frame then still says "refuses" for an unbuilt card's file.
