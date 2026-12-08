# Spec walk phase 5 fix draft: five unlike projects (designer t-9674, r2 t-9679, 08.12.2026)

## Revision r2

By verdict t-9677 (`forge/specs/reviews/20261208-spec-walk-five-projects-fix-review.md`) and the Lead's rulings F7-F9 (section 7). Full rewrite (section 1 touched).
- 1 -> F7: the hook opens in a place she set only a new or story-created file; X5 exempts only a story-created file a live row names; K9 gains "existing tracked file a row names -> X5 debt" -> P3, P5, P8, choice 3
- 2 -> F7: a `found:` place under a `product` root opens nothing and rides G6.P; P9 residual rewritten; the class walked (section 2 end) -> P1, P4, P6, P7, P9-P12, P14, P15, P19-P27, P29, P30, P56-P61
- 3 -> F8: both reader sentences gain the places and why they widen no right -> P53, P54
- 4 -> the verdict's wording -> P2
- 5 -> F9: exit 0 with empty output -> `not_reached` -> P55, P39, P41, section 1
- 6 -> the verdict's wording -> P31
- 7 -> (a), (b) section 3; (c) base line
- 8 -> the Lead's file: no edit
- whole-root refusal at `knowledge.py set` withdrawn (F7 leaves a found root nothing to open) -> P19, P21, P22, P28 withdrawn, choice 4

Fixes the blocking F1-F3 and non-blocking F4-F6 of `forge/specs/reviews/20261208-spec-walk-five-projects-walk.md` (critic t-9670). Passage form: target file and card, Old, New, quoted in guillemets. No new gate row, no new card, no code. Each New lands as written; it holds no seam, draft or line pointer.

- designer: this file (t-9674, r2 t-9679). manifest-skip: builder manifest -- a spec-text fix draft, no builder card; the Lead applies the passages.
- base: HEAD `4fa26c03` (the Lead's `git rev-parse HEAD`); this worktree's branch ref reads `186adb59` (`.git/refs/heads/`, no shell). Whether the spec parts differ between the two: environment check is outside this role's tools -- a tier with Bash is needed (`git diff --stat 4fa26c0 186adb59 -- forge/specs/2026112*-spec*.md`). Every Old of this draft was found once by Grep on the working tree in r2 (trail).

## 1. Scope, the one rule, invariants, checks, variety

**The F1 rule (F7)** stands once, in A2 Delivers (P3): a *project place* is the live value of `docs_place`, `evidence_place` or an `accept_target` folder `md:<path>` inside the granted roots (C3-6). It adds rights only under a `product` root (inside `work_root` or a `tests` root all is writable already and never narrowed), and there only when the value is person-sourced: new files the story creates, never another existing file. A `found:` place under a `product` root opens nothing: the default place meanwhile, the place listed in the facts item "Project places" and asked at G6.P (`ask.py ask --about knowledge:<key>`: her yes or her place). X5 exempts a file in a place only when the story created it AND a live `delivery` or `evidence` row of the story names it. Comparison and night open none; outside the roots nothing changes.

**F2.** The probe writes test and mock files on the paths the tests may be written to (a `tests` root or an approved `test_form` path), judged by A2's matcher; never product source, never a project place; a test inside a product source file -> `impossible` (the owner's word).

**F3, F9.** One C4-4 edge: exit 0 with `summary: unknown` -> results by the exit code, marked; the G4.C critic reads the raw output of every such run. Exit 0 with empty output -> every result `not_reached`, `unknown: empty output`, never green.

Variety walk (frame section 1 axes):
- axis 1: touched by F1 only through the roots of `repositories`; no language read; an unknown layout -> the place is judged by the roots as any path.
- axis 2: variety: none -- no surface kind is read.
- axis 3: touched (F2, F3, F9): a runner with no `runner-forms.yaml` row gets its tests beside the code probed at their `test_form` paths; its exit-0 run gets a result by the exit code, marked, its empty exit-0 run `not_reached`; unknown output stays raw for the critic.
- axis 4: variety: none -- readiness untouched.
- axis 5: variety: none -- source routes untouched.
- axis 6: touched (F1, F6): a result folder the project keeps inside `work_root` or a `tests` root is written with no question; under a `product` root after her word (a found one asked at G6.P, the default place meanwhile); outside, or any publication, as before.
- axis 7: touched (F1): new files open under a `product` root only in a place she set; no new root, no outward write, no right from `found:`.
- axis 8: variety: none -- the hook reads places through `knowledge.load` in any host profile.
- axis 9: touched (F1, F4, F5): the found-place and branch questions ride G6.P; the levels question is one per point and project.
- axis 10: variety: none.
- axis 11: variety: none.
- axis 12: variety: none.
- axis 13: held -- the default places work on a first story; a found place under a `product` root waits for G6.P.
- narrows: none (F5 (a) keeps W-314 unscoped; F2 widens the probe).

Invariants touched and their change checks (DoD):
- frame 2e OUTWARD (through A2's `amends:` quote) and frame axis 6 -- check: the outward test is still one test (A2's judge); every write outside the granted roots or any publication still takes the 2e road and X5 (P1, P29).
- frame 2g ADOPTION "a found practice never widens rights ... result places outside the granted roots ... stay the person's word" -- check: no New lets a `found:` value open a write under a `product` root or outside the roots (P3, P27); P53, P54 say why a place widens no right.
- P13 "Product source read-only" (A2 title), P31, P36, P37 and plan section Г -- check: a new file under a `product` root opens only at an approved `test_form` path or in a place she set; every existing product file stays closed and X5 holds it (K9).
- AR-4 (paths relative), AR-9 (a refusal names a usable door) -- check: every refusal added names "permission row from the person", "ask the person (`ask.py ask --about knowledge:<key>`)" or her yes at G6.P.
- AR-28 (the unknown never shown as passed) -- check: the exit-0 row and print carry `summary: unknown: result by exit code`; empty output gives `not_reached`; "story-created" not established (no snapshot, no VCS) -> treated as existing.
- factory/RULES.md Refusals and doors, "every ban names its door" and "no exemption because a file already exists" -- check: A35's branch ban names its door (P42); X5's exemption rests on the story's creation, never on a row alone (P5).
- factory/RULES.md Text shown to a person, "everything a person decides at a gate has an executor" -- check: her yes at G6.P is stored by `knowledge.py set --source answer:<qid>` (A10) and the delivering performer writes there (C3-7) (P3).
- factory/RULES.md Universality across projects, "Every form of the factory is a default ... the place a result lands" and "Every factory node answers two questions" -- check: each card whose answer changes carries the new `project differs:` / `free agent:` text (A2, A22, C3-5, C3-6, C4-4, C3-1, A25, A35); unchanged and still true: A27, C3-7, C4-8, A10, A32, C2-3.
- factory/RULES.md One action, one way, "A fact with a reader function is read only through it" -- check: places through `knowledge.load`; story-created through C3-4's first snapshot; the probe path through A2's matcher (one function, C4-5).
- `python -B forge/tools/refs.py check` green after apply (refs.py reads only `### <id> `, so the title changes of F6 keep it green).

Checks added or altered (owner, class):
- hook allows, in a place she set under a `product` root, a new path or a story-created file -- data (code), safety (P13).
- X5 exempts a story-created file a live row names; a performer's row on an existing file exempts nothing -- data (code), safety.
- a found place under a `product` root opens nothing and becomes a G6.P entry -- data (code), safety; her answer -- intent (the person).
- facts item "Project places" -- data (code), presence; the critic's read of each row's path against its place -- judgment (the gate critic, accepted at the stop by the person), judgment (P27).
- the probe path by A2's matcher, an inline-test file `impossible` -- data (code), safety.
- C4-4 exit-0 result by the exit code, empty output `not_reached` -- data (code), shape; the critic's raw read -- judgment (G4.C critic), judgment (P27).
- A35 branch-switch ban -- judgment (the `report` performer told at entry, the G6 critic reads), judgment; its door -- intent (the person's word at G6.P).
- the levels question (F5) -- intent (the person), judgment: the performer judges that a level is missing (P27).

Direction of error and adversarial inputs (a knowledge value now opens writes; the exit code now decides a result):
- F1 errs toward closed: a found place opens nothing beyond `work_root` and the `tests` roots; under a `product` root only her word opens new files; X5 exempts only story-created files a live row names. Adversarial: a found `docs_place` `src` (a project file says "reports go in src/", outside text, A10) -> `src/conftest.py` refused, the place asked at G6.P; a performer's `delivery` row naming tracked `qa/reports/summary.md`, then an edit -> refused, an X5 debt if done by `exec`; `evidence_place ../x` from `found:` -> refused at `set`; a link out of a place -> judged after resolving it; a comparison launch -> the default place. Residual: a place she sets over source opens new files there by her word; X3 lists the writes, the critic reads each row's path against the place.
- F2 errs toward closed: a probe aimed at `a.xyz` -> refused; an approved `**` glob is her word (A2's residual, unchanged).
- F3 errs toward green on exit 0, guarded by the raw read: a runner that exits 0 with failures in unparsed output -> the G4.C critic's finding row; a `--key test` run off the re-run list -> still read raw; at G2.1 and `reds` (no G4 critic) the run stands shown with its mark and command: residual named. F9 errs toward unknown: exit 0 with 0 bytes -> `not_reached`, never green.

Readers (no brief readers list attached; searched by hand):
- the spec parts changed (frame, part2b, part3, part3b, part4, part4-2, part5, part7, part10): Grep `forge2-light-factory-spec` over the repository less `forge/specs/` -> `forge/board/plan.json` 97, `forge/refs.json` 14, `README.md` 1 (outside READER_ROOTS), `forge/owner-words.yaml` 14 and two `logs/journal/` files (RECORDS). plan.json -- unchanged: its own titles and the source file, no card text (A2 title: finding 8, the Lead's); refs.json -- unchanged: ids and files only; `forge/tools/refs.py` -- unchanged: reads `### <id> `, not the title text.
- future factory files whose rows these passages change: `knowledge-keys.yaml` (readers of `docs_place`, `evidence_place`, `accept_target` gain `outward_write.py`, `exit_check.py` X5) -- changes in the C4-5 and C3-3 builds; `outward_write.py` -- changes in the C4-5 build (A2's reading); C3-4's first snapshot gains readers `outward_write.py`, X5 (`world.py` unchanged) -- changes in the C4-5 build; `run_tests.py` -- changes in the C4-4 build (P38, P55); `critic.py` probe path -- changes in the C4-2 build (P31); `person-docs.yaml` facts list -- changes in the C3-5 build (P15); `ask.py` at G6.P reads "Project places" -- changes with L14-6 (section 3). `factory/` holds only `RULES.md` and `data/secret-patterns.yaml` today (Glob): no code reader exists yet.
- blind spots: transitive -- `forge/tools/dispatch.py context` and `forge/board/check_coverage.py` read plan.json ids only (unchanged); built path -- none; pinned values changed -- `Delivery targets (only` and `export of cases and bugs`: 9 hits over the repository, all in spec parts, drafts and the walk review (records); `Product root read-only`: 3 hits over `forge/` (records); short stem -- n/a; prose out of scope -- drafts and reviews are history, left; stale base -- see the base line.

Project differs / free agent where the answer changes: A2 (P10, P11), A22 (P34), C3-5 (P56), C3-6 (P20), C4-4 (P40), C3-1 (P46), A25 (P59), A35 (P43, P44). A free agent writes reports where the project keeps them, probes the tests where they are, takes an exit code as a result and does not switch the person's checkout unasked; the factory asks once, at G6.P, before writing new files into a product folder it only found: no passage makes the factory worse at the result.

## 2. Passages by finding

### F1 -- one meaning of "granted roots": A2 reads the project places (F7)

**P1** part4, A2 `amends:` (frame 2e quote). Old: «"a write anywhere but under a `tests` root, under `work_root`, or at a path inside a `product` root that matches that root's test-file form (A2), plus any publication"» New: «"a write anywhere but under a `tests` root, under `work_root`, at a path inside a `product` root that matches that root's test-file form, or a new file of the story in a project place (A2), plus any publication"»

**P2** part4, A2 Delivers. Old: «by its longest matching root (`work_root` > `tests` > `product`)» New: «by its longest matching root (`work_root` > `tests` > `product`; a project place adds rights only where the longest root would refuse (under a `product` root); it never narrows `work_root` or a `tests` root)»

**P3** part4, A2 Delivers. Old: «AR-1), else outward; under no root -> outward. Refused: door "permission row from the person".» New: «AR-1), or in a project place whose value is person-sourced (her answer, A10) when the path is new or the story created it (absent from the story's first C3-4 snapshot: not tracked at its head, not among its untracked files; no snapshot or no VCS -> treated as existing, AR-28), else outward; under no root -> outward. Refused: door "permission row from the person". A project place is the live value of `docs_place`, `evidence_place` or a folder of `accept_target` (`md:<path>`) inside the granted roots (C3-6); the hook and X5 read it through `knowledge.load`, the one reader, and judge a path after resolving `..` and links. A `found:` place under a `product` root opens nothing: the factory writes to the default place meanwhile, and the place rides G6.P as one `ask.py ask --about knowledge:<key>` entry of the stop's batch (C4-3); her yes or her own place is stored with that answer (A10), and the delivering performer (C3-7) writes the story's results there; files already in the default place stay, named in the report. The facts item "Project places" (C3-5) lists each place with its source, opened or not, and every file written there; each gate's critic reads it; `context.py`'s write-scope line names the places at entry. A later word of the person on the key supersedes the place (C3-6).»

**P4** part4, A2 edges. Old: «(ruling Г; invariant: no product file opens without the person's word)» New: «(ruling Г; invariant: no product file opens without the person's word; a new file opens only at an approved test-form path or in a project place she set)»

**P5** part4, A2 edges. Old: «invariant: a tracked or unignored product file changed without permission is always an X5 debt)» New: «invariant: a tracked or unignored product file changed without permission is always an X5 debt; X5 exempts a file in a project place only when the story created it AND a live `delivery` or `evidence` row of the story names it -- an existing tracked file a row names stays a debt, and a story-created file no row names is a debt the stage clears with a row or by removing it)»

**P6** part4, A2 edges. Old: «(no autotests planned) -> only `work_root` writable» New: «(no autotests planned) -> only `work_root` writable, plus new files in a project place she set»

**P7** part4, A2 edges. Old: «-> writable only as a registered `tests` root (A7).» New: «-> writable only as a registered `tests` root (A7); a project place under a `product` root (the project's report or evidence folder, W-305) -> new files once she set it, X3 lists every write there and the stage's critic reads them; found -> asked at G6.P, the default place meanwhile; comparison and night -> no project place opens: the default place under the clone's `work_root`, the project place named in the report.»

**P8** part4, A2 keys. Old: «on a fixture it equals the hook's allow set.» New: «on a fixture it equals the hook's allow set; K9 `docs_place` `qa/reports` under a `product` root set by her answer: a new `qa/reports/u.md` allowed and edited again allowed, an X5 debt until a `delivery` row names it, none after; an existing tracked `qa/reports/old.md` refused with its door, and with a `delivery` row of the story naming it, changed by `exec` -> an X5 debt; the same place set `found:<how>` -> `qa/reports/u.md` refused, the document in the default place, the place a G6.P entry; a found `docs_place` `src` -> `src/conftest.py` refused; `evidence_place` the same for `evidence.py`; in comparison the default place.»

**P9** part4, A2 error direction. Old: «a waived G3.P or an answer naming no `where_tests` row (writes nothing).» New: «a waived G3.P or an answer naming no `where_tests` row (writes nothing). A project place (a knowledge value that opens new files): toward closed -- a found one opens nothing under a `product` root, every existing file stays closed, X5 exempts only story-created files a live row names; a found "reports go in src/" -> asked at G6.P, nothing written there; a performer's row naming an existing tracked file -> still an X5 debt; residual: a place she sets over source opens new files there by her word, X3 lists the writes, the critic reads each row's path against the place.»

**P10** part4, A2 project differs. Old: «no tests planned -> only `work_root` until a write needs a root.» New: «no tests planned -> only `work_root` until a write needs a root; the project's document, evidence and result folders -> project places: inside `work_root` or a `tests` root written with no question, under a `product` root new files once she set the place (a found one asked at G6.P), each listed with its source in the facts (W-305).»

**P11** part4, A2 free agent. Old: «a free agent writes tests where the project keeps them; so does the factory, after the approval it already asks at G3.P» New: «a free agent writes tests, reports and evidence where the project keeps them; so does the factory, tests after the approval it already asks at G3.P, reports and evidence in a product folder after her yes at G6.P (one entry of the stop's batch)»

**P12** part4, A2 test. Old: «glob of a runner with no `runner-forms.yaml` row}» New: «glob of a runner with no `runner-forms.yaml` row, project place {her place: new file, story's file with and without a row, existing file with and without a row; found place under a product root; comparison}}»

**P14** part3, C3-5 Where. Old: «is the project's way, followed without a question and recorded `found:<how>`;» New: «is the project's way, recorded `found:<how>`: inside `work_root` or a `tests` root followed without a question; under a `product` root a project place (A2): the default place until her yes at G6.P, then new files there;»

**P15** part3, C3-5 facts list. Old: «Goes outward (per result kind, C3-7); Cost (A30);» New: «Goes outward (per result kind, C3-7); Project places (each place of `docs_place`, `evidence_place` and `accept_target` with its source, opened or not (A2), and every file the factory wrote there); Cost (A30);»

**P56** part3, C3-5 project differs. Old: «a folder found inside the granted roots followed without a question, a place outside them only by the person's word,» New: «a folder found inside the granted roots a project place (A2: under a `product` root it waits for her yes at G6.P), a place outside them only by the person's word,»

**P57** part3, C3-5 edges. Old: «a found folder inside the granted roots -> used, no question;» New: «a found folder inside the granted roots -> a project place (A2: under a `product` root the default place until her yes at G6.P);»

**P16** part3, C3-6 key row `docs_place`. Old: «| person_outside_roots (S2, decision 8) | 1 | context.py, docs_build.py facts |» New: «| person_outside_roots (S2, decision 8) | 1 | context.py, docs_build.py facts, `outward_write.py` and `exit_check.py` X5 (A2) |»

**P17** part3, C3-6 key row `evidence_place`. Old: «| person_outside_roots (S2, decision 8) | 1 | evidence.py, context.py |» New: «| person_outside_roots (S2, decision 8) | 1 | evidence.py, context.py, `outward_write.py` and `exit_check.py` X5 (A2) |»

**P18** part3, C3-6 key row `accept_target`. Old: «| any (an outward write still needs X5's permission row) | 1 | docs_build.py, exit_check.py, context.py |» New: «| any; a folder in it (`md:<path>`): person_outside_roots (an outward write still needs X5's permission row) | 1 | docs_build.py, exit_check.py, context.py, `outward_write.py` (A2) |»

**P19** part3, C3-6 Delivers (the amending rows paragraph). Old: «one outside them is proposed through `ask.py ask --about knowledge:<key>`, never set from `found:` (S2).» New: «one outside them is proposed through `ask.py ask --about knowledge:<key>`, never set from `found:` (S2). `accept_target` may name a folder for a result kind as `md:<path>` (the project's report or case folder), under the same rule. A place so set is a project place: A2's hook and X5 read it (under a `product` root it opens new files only when person-sourced).»

**P20** part3, C3-6 project differs. Old: «a project folder found inside the granted roots -> followed without a question (S2);» New: «a project folder found inside the granted roots -> set with no question, a project place (A2: under a `product` root it waits for her yes at G6.P) (S2);»

**P21** part3, C3-6 keys K11. Old: «the same outside every granted root -> refused, door "ask the person (`ask.py ask --about knowledge:docs_place`)";» New: «the same outside every granted root -> refused, door "ask the person (`ask.py ask --about knowledge:docs_place`)"; `set accept_target --value md:qa/cases --source found:<how>` -> stored;»

**P22** part3, C3-6 edges. Old: «a found place inside the granted roots -> stored with `found:`, outside -> refused with the door to ask the person (S2).» New: «a found place inside the granted roots -> stored with `found:`, a project place (A2); outside -> refused with the door to ask the person (S2).»

**P53** part3, C3-6 ADOPTION (F8). Old: «`stand.py`, `run_tests.py` read only permission rows, `repositories` and person-sourced `stand` fields).» New: «`stand.py`, `run_tests.py` read only permission rows, `repositories`, person-sourced `stand` fields and the project places under A2's limits: inside the granted roots, new files the story created only, under a `product` root only when the place is person-sourced; a found place adds no right, since inside `work_root` or a `tests` root all is writable already and under a `product` root it opens nothing until her word).»

**P23** part3, C3-7 Delivers. Old: «a project folder inside the granted roots is recorded as target `md` with its found `path` (not outward);» New: «a project folder inside the granted roots is set as `accept_target` `md:<path>` with `found:<how>` (C3-6), a project place (A2), and each item's `delivery` row names target `md` with that `path` (not outward);»

**P24** part3, C3-7 edges. Old: «A project place under the write roots -> used, not outward, paths relative (AR-4); outside them or any publication -> the 2e road and X5.» New: «A project place inside the granted roots -> used by A2's rule (under a `product` root new files after her word, a found one asked at G6.P), not outward, paths relative (AR-4); outside them or any publication -> the 2e road and X5.»

**P25** part3b, C4-8 edges. Old: «`md` and a project folder inside the granted roots are not outward (C3-7): no permission, X5 untouched;» New: «`md` and a project folder inside the granted roots (a project place, A2) are not outward (C3-7): no outward permission; what opens there is A2's (an existing project file -> a permission row, X5);»

**P26** part3b, C4-4 project differs. Old: «evidence place -> `evidence_place` (inside the granted roots no question; outside, the person's word);» New: «evidence place -> `evidence_place` (inside the granted roots a project place, A2; outside, the person's word);»

**P27** part4-2, A10 Delivers (3). Old: «(S2: `found:<how>` stands for a place inside `repositories` or `work_root`; for a place outside them the rule below holds)» New: «(S2: `found:<how>` stands for a place inside `repositories` or `work_root`; it records the project's way and opens no write by itself: what a project place opens is A2's, under a `product` root only a person-sourced one; for a place outside them the rule below holds)»

**P54** part4-2, A10 edges (F8). Old: «`stand.py`, `run_tests.py` read only permission rows, `repositories` and person-sourced fields).» New: «`stand.py`, `run_tests.py` read only permission rows, `repositories`, person-sourced fields and the project places under A2's limits (inside the granted roots; new story-created files only; under a `product` root only when person-sourced): a place is no right widened by practice -- a found one opens nothing `work_root` and the `tests` roots do not open already, and under a `product` root only her word opens it).»

**P58** part5, A25 Delivers. Old: «a project evidence folder inside the granted roots is followed without a question)» New: «a project evidence folder inside the granted roots is a project place, A2: under a `product` root the default place until her yes at G6.P)»

**P59** part5, A25 project differs. Old: «a project evidence folder inside the granted roots followed without a question,» New: «a project evidence folder inside the granted roots a project place (A2: under a `product` root after her yes at G6.P),»

**P60** part5, A25 keys K9. Old: «K9 `evidence_place` naming a project folder inside the roots -> the copy lands there» New: «K9 `evidence_place` naming a project folder she set inside the roots -> the copy lands there (a found one under a `product` root -> the default place, A2)»

**P29** frame, section 1 variety walk, axis 6. Old: «a place outside the write roots or any publication -> the 2e road and X5» New: «a place outside the granted roots or any publication -> the 2e road and X5 (a project folder inside them is a project place, A2)»

**P61** frame, Places. Old: «a found project folder there followed without a question;» New: «a found project folder there a project place (A2: under a `product` root it waits for her yes at G6.P);»

**P30** part7, A27 C4-5 node line. Old: «(A2's reading: no write under a `product` root outside its test-file globs, A2 `test_form`;» New: «(A2's reading: no write under a `product` root outside its test-file globs (`test_form`) and the new files of a project place she set, A2;»

Class walk ("a found value becomes a write right", F7 limit), each neighbour with its verdict: A2 judge, X5 and edges (P1-P12): limited; C3-5 Where, facts, project differs, edges (P14, P15, P56, P57): limited; C3-6 key rows (P16-P18): readers only, hold; C3-6 Delivers "set with `found:<how>`, no question": holds (setting records, A2 decides what opens); P19-P22: limited; C3-6 ADOPTION, A10 edges (P53, P54): limited; C3-7 (P23, P24), C4-8 (P25), C4-4 (P26): limited; A10 (3) (P27): limited; A25 (P58-P60): limited; frame axis 6, Places (P29, P61): limited; frame 2g: holds (it scopes rights to the person; P53, P54 say why); part7 (P30, P36, P37): limited; C4-5 K2: holds, its hook rows carried by A2 K9 (P8); A22 probe (P31): never a project place. Search: section 5.

### F2 -- the probe writes where the tests may be written

**P31** part4-2, A22 Delivers. Old: «Written: test and mock files under a `tests` root only, byte copy and hash as C4-2;» New: «Written: test and mock files only, under a `tests` root or at a `test_form` path of a `product` root -- the same paths the tests may be written to, judged by A2's matcher (one function, C4-5); never product source, never a project place; a test inside a product source file (A2's permission row) -> `impossible`, the owner's word (A22); byte copy and hash as C4-2;»

**P32** part4-2, A22 edges. Old: «(invariant: no probe writes under a `product` root, in the project or a copy)» New: «(invariant: no probe writes product source -- under a `product` root only an approved `test_form` path, in the project or a copy)»

**P33** part4-2, A22 keys. Old: «C4-2 K-new a probe path under a `product` root refused;» New: «C4-2 K-new a probe path under a `product` root outside its `test_form` refused, and with `test_form` `*_check.xyz` the probe of `a_check.xyz` beside `a.xyz` allowed, `a.xyz` refused;»

**P34** part4-2, A22 project differs. Old: «test and mock places -> the `tests` roots found and approved (ruling Г);» New: «test and mock places -> the `tests` roots and `test_form` paths found and approved (ruling Г, A2), tests beside the product code included;»

**P35** part4-2, A22 test. Old: «rows probe path {tests, product}» New: «rows probe path {tests root, `test_form` path in a product root, product source}»

**P36** part7, section 1 (A27's invariants). Old: «A22 (no factory launch writes under a `product` root;» New: «A22 (no factory launch writes product source, by A2's reading;»

**P37** part7, A27 edges. Old: «Invariant: no factory launch writes under a `product` root --» New: «Invariant: no factory launch writes product source (A2's reading) --»

### F3 -- C4-4 exit 0 with summary unknown (F9: empty output)

**P38** part3b, C4-4 edges. Old: «exit non-zero with no parse -> `red: unknown cause`, never green (AR-28);» New: «exit non-zero with no parse -> `red: unknown cause`, never green (AR-28); exit 0 with `summary: unknown` (output not empty) -> each linked obligation's result follows the exit code (`green`), the row and the print marked `summary: unknown: result by exit code`; the G4.C critic reads the raw output of every such run, on the re-run list or not (`--key test` included), and a failure it finds there is a `critic_findings` row (rounds spent -> "not proven" in the report) (ruling Е);»

**P55** part3b, C4-4 edges. Old: «output 0 bytes -> summary `unknown: empty output`, never `passed`;» New: «output 0 bytes -> summary `unknown: empty output`, never `passed`; with exit 0 every linked obligation's result `not_reached`, never `green`;»

**P39** part3b, C4-4 keys K1. Old: «K1 unmatched output -> `unknown`, raw kept byte-equal, the run counted;» New: «K1 unmatched output -> `unknown`, raw kept byte-equal, the run counted; with exit 0 the results `green` marked `summary: unknown: result by exit code`, with exit non-zero `red: unknown cause`; 0 bytes with exit 0 -> `not_reached`, `unknown: empty output`;»

**P40** part3b, C4-4 project differs. Old: «none -> `summary: unknown`, run counted, the critic judges (axis 3);» New: «none -> `summary: unknown`, results by the exit code and marked so, run counted, the critic judges the raw output (axis 3);»

**P41** part3b, C4-4 test. Old: «a runner in no row -> `unknown`, counted | axis 3, Е;» New: «a runner in no row -> `unknown`, counted, exit 0 green marked, non-zero `red: unknown cause`, exit 0 with empty output `not_reached` | axis 3, Е;»

A25's "else exit code, said on the run row" now agrees: no passage.

### F4 -- A35 branch-switch ban gets its home and door

**P42** part10, A35 Delivers. Old: «the dearest stage and its cut are one view line (F219 (a)).» New: «the dearest stage and its cut are one view line (F219 (a)). Branches, commits and the MR follow the project's rules (an entry with its link, C3-6), told at entry to `report` (`report`): the factory never switches the branch of a working tree the person or another group works in (their checkout and uncommitted work would change under them) -- door: the branch question goes with the report stop G6.P, where the MR is asked anyway: the person's word names the switch (a scoped permission row, C4-3) or a linked worktree as a new root (the 2e road); meanwhile nothing is committed and the other work goes on.»

**P43** part10, A35 project differs. Old: «branches and commits -> the project's rules (an entry with its link), never a branch switch in a shared tree;» New: «branches, commits and MR -> the project's rules (an entry with its link); a branch switch of a tree the person or another group works in -> her word at G6.P (Delivers);»

**P44** part10, A35 free agent. Old: «and the facts the critic checks the report against.» New: «and the facts the critic checks the report against; before switching the branch of the person's own checkout it asks, as a careful free agent would.»

### F5 -- one wording of the levels question

**P45** part3, C3-6 ADOPTION. Old: «A found practice contradicting testing logic (no e2e level, tests that never fail) -> a question through `ask.py` with the reason,» New: «A found practice contradicting testing logic (the project's levels lack one: no e2e level at all, W-314, or a level a planned check needs; tests that never fail) -> one question through `ask.py` with the reason, once per point and project (the answer is a project entry and the point is not asked again),»

**P46** part3, C3-1 project differs. Old: «a project with no level a check needs (no e2e) -> a question with the reason (C2-3), never a refusal;» New: «the project's levels lacking one (no e2e level at all, W-314, or a level a planned check needs) -> the one adoption question with the reason (C3-6), never a refusal;»

**P47** part2b, C2-3 keys K5. Old: «a project with no level a check needs (no e2e) -> a question with the reason, then the answer is followed and recorded.» New: «the project's levels lacking one (no e2e level at all, W-314, or a level a planned check needs) -> the one adoption question with the reason (C3-6), then the answer is followed and recorded.»

**P48** part10, A32 table row (lowest level). Old: «a project with no level a check needs (no e2e) -> a question with the reason (C4-3), then the answer followed and recorded» New: «the project's levels lacking one (no e2e level at all, W-314, or a level a planned check needs) -> the one adoption question with the reason (C3-6, asked through C4-3), then the answer followed and recorded»

factory/RULES.md keeps the owner's words ("the project has no e2e level at all"): no passage.

### F6 -- titles against bodies (and the A2 sibling)

**P49** part3, C3-7 heading text after the id. Old: «Delivery targets (only `md`)» New: «Delivery targets (default `md`)»

**P50** frame, card index row C3-7. Old: «| C3-7 | Delivery targets (only `md`; tested in C3-2's file) |» New: «| C3-7 | Delivery targets (default `md`; tested in C3-2's file) |»

**P51** part3b, C4-8 heading text after the id. Old: «`.md` export of cases and bugs» New: «Delivery contract of cases and bugs»

**P52** frame, card index row C4-8. Old: «| C4-8 | `.md` export of cases and bugs |» New: «| C4-8 | Delivery contract of cases and bugs |»

**P13** part4, A2 heading text after the id (the same class: the body opens `test_form` paths and project places). Old: «Product root read-only» New: «Product source read-only»

## 3. Siblings (shared passages named)

- t-9671, L-14 draft r2 (`forge/specs/20261208-spec-walk-l14-draft.md`; passages L14-1..14 in C2-2 and C4-3, F1-a C4-1, F1-b C3-1 Delivers, F1-c C4-6, F2-a..c A29): no shared Old (its Grep for `docs_place|evidence_place|project place|granted roots`: 0; control `C4-3` added to the same Grep: 55). C3-1: its F1-b is the Delivers question-row fields, P46 the `project differs:` line: disjoint. Shared meaning, no text overlap: L14-6 rewrites C4-3's G6.P message and names what `ask.py ask --form approve` reads from `docs_build.py facts` (C3-5); P3, P15 put the facts item "Project places" and each found place under a `product` root on G6.P, and P42 the branch question. Whichever lands second adds "Project places" (each such place an `ask.py ask --about knowledge:<key>` entry of the G6.P batch, L14-8) and the branch question to the G6.P read.
- t-9673, reference draft (`forge/specs/20261208-spec-walk-reference-draft.md`; passages P1-P23 in part4-2 A15, part3 C3-8, part4-3 F76, part10 A31, the plan, the rulings, the board): it has no passage in C3-1 or C2-3 -- Grep of it for `C3-1|C2-3|No passage` finds its own words "No passage in C3-1 or C2-3." (its contradiction 4) and "no passage here in C3-1 or C2-3" (its note on t-9677); its C3-1/C2-3 hits are amends of A15 and an unchanged-readers table. So P46 and P47 overlap nothing. Grep for `docs_place|evidence_place|granted roots`: 0 (control `C3-8` in the same Grep: 24).
- No sibling touches part3b C4-4/C4-8, part4 A2, part4-2 A10/A22, part5 A25, part7, part10 A35, C3-5, C3-6, C3-7, or the frame lines above.

## 4. Small choices closed

1. `md:<path>` is the value form of a folder in `accept_target` (the scalar `md` stays the default).
2. A place path is judged after resolving `..` and links, as every root is.
3. "Story-created" = absent from the story's first C3-4 snapshot (not tracked at its VCS head, not among its untracked files); no snapshot or no VCS -> treated as existing (AR-28). The hook opens a new or story-created file in a place she set; X5 exempts it only once a live `delivery`/`evidence` row of the running story names it; never across stories.
4. No whole-root refusal at `knowledge.py set`: under F7 a found place, a whole root included, opens nothing under a `product` root, and inside `work_root` or a `tests` root it adds nothing; her word may set any place (P13).
5. The exit-0 mark reads `summary: unknown: result by exit code`; empty output keeps its own edge, results `not_reached` (P55).
6. A2's title follows F6's class (P13).
7. Her yes at G6.P rides the stop's batch as `ask.py ask --about knowledge:<key>` (the existing road for a place, A10); the delivering performer writes there after G6.P; this story's files already in the default place stay, no copy step.
8. A25, frame 2g and C4-5 K2: verdicts in the class walk.

## 5. Trail

Read (r1): the walk review; the light plan (classes A-L, kept-hard table, Решила сама, phases); the seams file; factory/RULES.md sections; the frame (variety walk, 2e, 2g, card index); part2b C2-3; part3 C3-1, C3-5, C3-6, C3-7; part3b C4-4, C4-8; part4 A2; part4-2 A10, A22; part5 A25; part7 section 1, A27; part10 A32, A35; W-305, W-314; `forge/tools/refs.py`; `forge/tools/dispatch.py` READER_ROOTS and RECORDS; `.claude/agents/critic.md` readers lines; the t-9671 draft.
Read (r2): factory/RULES.md whole; factory-design.md up to "Что проверить до реализации" (code checks bans and permission before a protected action; the permitted write scope holds when a destination changes; tests follow the project's conventions: F7 agrees); this draft; verdict t-9677; the walk's findings; part4 A2 whole; part3 C3-4, C3-6 whole, C3-7 whole, C3-5 Where/project differs/edges by Grep; part4-2 A10, A22 whole; part3b C4-4 edges and results by Grep; part5 A25 lines by Grep; the reference draft passage list and lines 37, 353; L14-6 and the L14 passage list; `.git/HEAD`, `.git/refs/heads/`.

Measured in r2 (Grep, as written, `-o` content mode; positive controls are the hits themselves unless named):
- Old uniqueness on the working tree, one Grep per file, Olds as escaped alternatives: part4 13/13 once; part3 16/16 (P14-P24, P45, P46, P49, P53, P56, P57); part3b 7/7 + P55 1; part4-2 8/8 (P27, P31-P35, P54); part5 3/3 (P58-P60); part7 3/3; frame 3/3 + P61 1. P42-P44, P47, P48 untouched since r1 (critic t-9677: 52/52 once at `ef430066`).
- `read only permission rows` over the spec parts: part3 1, part4-2 1.
- place neighbours: `(inside|under) the (granted|write) roots|roots the person (already )?granted`, case-insensitive, over the spec parts: 14 hits (part3 9, part3b 2, part5 2, frame 1), each passaged or held in the class walk; `without a question|no question`, case-insensitive: 39 hits, place ones as above, the rest practices or other cards (part4-3 F71 a closed fork record).
- `output 0 bytes -> summary` over the spec parts: 1 (part3b). `not_reached|empty output` in part3b: 2.
- `forge2-light-factory-spec` over the repository less `forge/specs/`: plan.json 97, refs.json 14, README.md 1, owner-words.yaml 14, two journal files 6 and 14.
- Glob `factory/**` (r1): `factory/RULES.md`, `factory/data/secret-patterns.yaml`.

## 6. Forks (each with a recommendation)

- **F1** (blocking; plan ruling Г). (a) A2's judge reads the project places (drafted, bounded by F7). (b) The cards say "inside the write roots (A2)" and a folder under a `product` root is confirmed at the first stop like a tests root; cost: the W-305 failure softened, not removed. Recommended: (a).
- **F3** (blocking for the C4-4 build). (a) exit 0 -> green by the exit code, marked, raw read by the G4.C critic (drafted; A25 already says "else exit code"). (b) the result stays `not_reached` until the critic reads; cost: every autotest of an unknown runner is unproven where no G4 critic follows. Recommended: (a).
- **F4** (non-blocking). (a) the door is the person's word at G6.P, the switch or a worktree root (drafted). (b) a linked worktree under `work_root` with no question; cost: A2 opens `work_root` whole, so every product file of the worktree copy would be writable with no guard. Recommended: (a).
- **F5** (the Lead's call). (a) one question for the union, once per missing level and project (drafted). (b) W-314 only; cost: a project lacking another level a check needs is not asked. (c) the narrowed trigger only; cost: contradicts the owner's unscoped words. Recommended: (a).
- **F6** (contradiction with the plan: "the walk changes no card ids or headings"). (a) change the title text after the id (drafted): refs stays green. (b) keep the titles; cost: titles keep contradicting the bodies. Recommended: (a). The board titles (C4-8, and A2 by verdict finding 8) are the Lead's.
- **Brief note**: the brief's "a project folder inside the roots is the project's own way" is written in the plan's Решила сама item 1, not in the kept-hard table; the draft follows both.
- No fork beyond F7-F9 opened in r2.

## 7. Lead rulings (08.12.2026; decided by the Lead, the owner may cancel)

- F1 (a), F3 (a), F4 (a), F5 (a), F6 (a) as recommended. The board title of C4-8 in `forge/board/plan.json` is the Lead's, changed with this ruling.
- F7 (findings 1, 2; one rule): X5 exempts a file only when the story created it (absent from the tracked tree at the story's start, or written first by the story in an untracked place) AND a live delivery or evidence row of the story names it; an existing tracked file named by a row the performer wrote stays an X5 debt. A project place under a product root opens new files only when its value is person-sourced; a `found:` place under a product root opens nothing and goes to G6.P as a shown fact (the person says yes or sets the place). Keeps "Product source read-only" (P13), P31, P36, P37 and plan section Г true. Applied: P1-P12, P14, P15, P19-P27, P29, P30, P56-P61, small choices 3, 4, 7.
- F8 (finding 3): the reader sentences of C3-6 ADOPTION and A10 edges gain the project places under F7's limits, with why a place is no right widening (A10's "project practice governs how to work, never a right" stays true). Applied: P53, P54.
- F9 (finding 5): exit 0 with empty output -> every obligation's result `not_reached`, summary `unknown: empty output`; never green. Applied: P55, P39, P41.
- Findings 4 and 6 take the verdict's wording (P2, P31); finding 7 closes in section 3 and the base line; finding 8 is the Lead's.
