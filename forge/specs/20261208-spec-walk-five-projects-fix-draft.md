# Spec walk phase 5 fix draft: five unlike projects (designer t-9674, r2 t-9679, 08.12.2026)

## Revision r5 (the Lead, verdict t-9709)

- 1 -> section 1 executor line; 2 -> AR-28, K9 row -> P8; 3 -> part 1b; 4 -> base

## Revision r4 (the Lead, verdict t-9705)

- 1 -> K9 rows reordered -> P8; 2 -> "no listing" -> AR-28 line; 3 -> C3-7, C4-8 -> section 1 list
- 4 -> a walk that cannot read a path, non-UTF-8 names -> P3; 5 -> this story's results stay in the default place -> P3; 6 -> section 3

## Revision r3 (the Lead, 08.12.2026; Architect on L-153: prescribed fixes, a resubmission of t-9679)

- 1 -> place listing, one `world.py` function, K9 row, residual -> P3, P8, P65, choice 3, readers
- 2 -> "a project place A2 opens" -> P1
- 3 -> C3-7, C4-8 answers -> P62, P63, P64, section 1
- 4 -> the G6.P entry -> P3; 5 -> with 1; 6 -> P31; 7 -> section 3 cut

## Revision r2

By verdict t-9677 and rulings F7-F9 (section 7), a full rewrite; its line map per finding stands in this file at 77a5a4b.

Fixes F1-F6 of the walk `forge/specs/reviews/20261208-spec-walk-five-projects-walk.md` (critic t-9670). Passages: target, Old, New in guillemets; no new gate row, card or code; a New holds no seam, draft or line pointer.

- designer: t-9674, r2 t-9679; no builder card: the Lead applies the passages.
- base: every Old once at `209c6bd` (critic t-9709); r1, r2 at 77a5a4b.

## 1. Scope, the one rule, invariants, checks, variety

**The F1 rule (F7)** stands once, in A2 (P2, P3, P5): a *project place* (`docs_place`, `evidence_place`, an `accept_target` folder `md:<path>`, inside the granted roots) adds rights only under a `product` root and only when person-sourced: new files the story creates. A `found:` place there opens nothing (default place meanwhile, asked at G6.P). X5 exempts a file only when the story created it AND a live row names it. Comparison and night open none.

**F2.** The probe writes where the tests may be written (a `tests` root, an approved `test_form` path), by A2's matcher; never product source or a project place; an inline-test file -> `impossible` (owner's word).

**F3, F9.** C4-4: exit 0 with `summary: unknown` -> results by the exit code, marked, the G4.C critic reads the raw output; exit 0 with empty output -> `not_reached`, never green.

Variety walk (frame section 1 axes):
- axis 1: touched by F1 only through the roots of `repositories`; no language read; an unknown layout -> the place judged by the roots as any path.
- axes 2, 4, 5, 10, 11, 12: variety: none -- no surface kind, readiness, source route or other axis value is read.
- axis 3: touched (F2, F3, F9): a runner with no `runner-forms.yaml` row: tests beside the code probed at `test_form` paths; exit 0 -> result by exit code, marked; empty exit 0 -> `not_reached`; output raw for the critic.
- axis 6: touched (F1, F6): a project result folder inside `work_root` or a `tests` root -> no question; under a `product` root -> after her word (found: asked at G6.P, default place meanwhile); outside or publication -> as before.
- axis 7: touched (F1): new files under a `product` root only in a place she set; no new root, no outward write, no right from `found:`.
- axis 8: variety: none -- the hook reads places through `knowledge.load` in any host profile.
- axis 9: touched (F1, F4, F5): the found-place and branch questions ride G6.P; the levels question is one per point and project.
- axis 13: held -- the default places work on a first story; a found place under a `product` root waits for G6.P.
- narrows: none (F5 (a) keeps W-314 unscoped; F2 widens the probe).

Invariants touched and their change checks (DoD):
- frame 2e OUTWARD (A2's `amends:` quote), frame axis 6 -- check: the outward test stays one test (A2's judge); outside the granted roots or any publication -> the 2e road and X5 (P1, P29).
- frame 2g ADOPTION "a found practice never widens rights" -- check: no New lets a `found:` value open a write under a `product` root or outside the roots (P3, P27); P53, P54 say why.
- P13 "Product source read-only", P31, P36, P37, plan section Г -- check: a new file under a `product` root opens only at an approved `test_form` path or in a place she set; every existing product file stays closed, X5 holds it (K9).
- AR-4, AR-9 -- check: every refusal added names "permission row from the person", "ask the person (`ask.py ask --about knowledge:<key>`)" or her yes at G6.P.
- AR-28 -- check: exit-0 row and print marked `summary: unknown: result by exit code`; empty output `not_reached`; story-created not established (no snapshot, no listing, a walk that missed a path) -> existing.
- RULES Refusals and doors, "every ban names its door", "no exemption because a file already exists" -- check: A35's ban names its door (P42); X5's exemption rests on the story's creation, never on a row alone (P5).
- RULES Text shown to a person, "everything a person decides at a gate has an executor" -- check: her G6.P yes stored by `knowledge.py set --source answer:<qid>` (A10), read by later stories (P3).
- RULES Universality, "the place a result lands", "two questions" -- check: changed answers carry new text (A2, A22, C3-5, C3-6, C4-4, C3-1, A25, A35); unchanged and still true: A27, A10, A32, C2-3; C3-7, C4-8 changed (P62-P64).
- RULES One action, one reader -- check: places through `knowledge.load`; story-created through C3-4's first snapshot; probe paths through A2's matcher (C4-5).
- `python -B forge/tools/refs.py check` green after apply (it reads `### <id> ` only; F6 titles keep it green).

Checks added or altered (owner, class):
- hook: in a place she set under a `product` root, a new or story-created file -- data (code), safety (P13).
- X5 exempts a story-created file a live row names; a row on an existing file exempts nothing -- data (code), safety.
- a found place under a `product` root opens nothing, becomes a G6.P entry -- data (code), safety; her answer -- intent.
- facts item "Project places" -- data, presence; the critic's read of each row's path against its place -- judgment (gate critic, accepted by the person at the stop), judgment (P27).
- probe path by A2's matcher, inline-test file `impossible` -- data, safety.
- C4-4 exit 0 by exit code, empty output `not_reached` -- data, shape; the raw read -- judgment (G4.C critic), judgment.
- A35 branch ban -- judgment (`report` performer, G6 critic), judgment; its door -- intent (her word at G6.P).
- levels question (F5) -- intent; the performer judges a level missing -- judgment (P27).

Direction of error and adversarial inputs (a knowledge value now opens writes; the exit code now decides a result):
- F1 errs toward closed; adversarial inputs and residual in P9, plus: `evidence_place ../x` from `found:` -> refused at `set`; a link out of a place -> judged after resolving; comparison -> the default place.
- F2 toward closed: a probe at `a.xyz` -> refused; an approved `**` glob is her word (A2's residual).
- F3 toward green on exit 0, guarded by the raw read: failures in unparsed output -> the G4.C critic's finding row; `--key test` off the re-run list -> read raw; at G2.1 and `reds` (no G4 critic) shown with mark and command: residual. F9 toward unknown: exit 0, 0 bytes -> `not_reached`.

Readers (no brief readers list; searched by hand):
- spec parts changed (frame, part2b, part3, part3b, part4, part4-2, part5, part7, part10): Grep `forge2-light-factory-spec` less `forge/specs/` -> `forge/board/plan.json` 97, `forge/refs.json` 14, `README.md` 1 (outside READER_ROOTS), owner-words and two journals (RECORDS). plan.json -- unchanged (titles; A2's is finding 8, the Lead's); refs.json -- unchanged (ids, files); `refs.py` -- unchanged (reads `### <id> `).
- future factory files: `knowledge-keys.yaml` readers of `docs_place`, `evidence_place`, `accept_target` gain `outward_write.py`, X5 -- changes in the C4-5, C3-3 builds; `outward_write.py` and X5 read story-created through one `world.py` function over the place listing (C3-4 changes, P3, P65) -- C3-4, C4-5 builds; `run_tests.py` -- C4-4 build (P38, P55); `critic.py` probe path -- C4-2 build (P31); `person-docs.yaml` facts -- C3-5 build (P15); `ask.py` at G6.P reads "Project places" -- with L14-6 (section 3). `factory/` holds only `RULES.md`, `data/secret-patterns.yaml` (Glob): no code reader yet.
- blind spots: transitive -- `dispatch.py context`, `check_coverage.py` read plan.json ids only; built path -- none; pinned values -- `Delivery targets (only`, `export of cases and bugs`: 9 hits, all spec parts, drafts, the walk (records); `Product root read-only`: 3 over `forge/` (records); short stem -- n/a; prose -- drafts and reviews are history; stale base -- the base line.

Project differs / free agent changed: A2 (P10, P11), A22 (P34), C3-5 (P56), C3-6 (P20), C4-4 (P40), C3-1 (P46), A25 (P59), A35 (P43, P44), C3-7 (P62, P63), C4-8 (P64). A free agent writes reports where the project keeps them, probes tests where they are, takes an exit code, asks before switching her checkout; the factory asks once, at G6.P, before new files in a product folder it only found: never worse at the result.

## 2. Passages by finding

### F1 -- one meaning of "granted roots": A2 reads the project places (F7)

**P1** part4, A2 `amends:` (frame 2e quote). Old: «"a write anywhere but under a `tests` root, under `work_root`, or at a path inside a `product` root that matches that root's test-file form (A2), plus any publication"» New: «"a write anywhere but under a `tests` root, under `work_root`, at a path inside a `product` root that matches that root's test-file form, or a new file of the story in a project place A2 opens (A2), plus any publication"»

**P2** part4, A2 Delivers. Old: «by its longest matching root (`work_root` > `tests` > `product`)» New: «by its longest matching root (`work_root` > `tests` > `product`; a project place adds rights only where the longest root would refuse (under a `product` root); it never narrows `work_root` or a `tests` root)»

**P3** part4, A2 Delivers. Old: «AR-1), else outward; under no root -> outward. Refused: door "permission row from the person".» New: «AR-1), or in a project place whose value is person-sourced (her answer, A10) when the path is new or the story created it, else outward; under no root -> outward. Refused: door "permission row from the person". A project place is the live value of `docs_place`, `evidence_place` or a folder of `accept_target` (`md:<path>`) inside the granted roots (C3-6), read through `knowledge.load`; a path is judged after resolving `..` and links. A `found:` place under a `product` root opens nothing: the default place meanwhile, and `ask.py` adds the place to the G6.P batch from the facts item "Project places" as one `ask.py ask --about knowledge:<key>` entry (C4-3) whose text names what a yes opens: new files of the story anywhere under `<path>`; her yes or her own place is stored with that answer (A10); later stories start with the place set; this story's results stay in the default place, named in the report, never copied. The facts item "Project places" (C3-5) lists each place with its source, opened or not, and every file written there; each gate's critic reads it; `context.py`'s write-scope line names the places. Her later word on the key supersedes the place (C3-6). Story-created is established by a listing, never by absence from the VCS lists: before the first launch after a place under a `product` root becomes person-sourced for the story (the story's start included), `run_stage.py` has `world.py` list every path present under that place by a directory walk (paths only, ignored files included) into the story's first snapshot of that place (C3-4); a path is story-created when it is absent from that listing and from that snapshot's tracked and untracked lists; a place with no listing, or whose walk cannot read a path under it, -> every existing path there is existing (AR-28); a non-UTF-8 name is kept as escaped bytes, never dropped (C3-4). The hook and X5 read it through one `world.py` function (C3-4); residual, named: an ignored file a shell command changes is invisible to `world.py diff`; the hook's refusal covers the write tools.»

**P4** part4, A2 edges. Old: «(ruling Г; invariant: no product file opens without the person's word)» New: «(ruling Г; invariant: no product file opens without the person's word; a new file opens only at an approved test-form path or in a project place she set)»

**P5** part4, A2 edges. Old: «invariant: a tracked or unignored product file changed without permission is always an X5 debt)» New: «invariant: a tracked or unignored product file changed without permission is always an X5 debt; X5 exempts a file in a project place only when the story created it AND a live `delivery` or `evidence` row of the story names it -- an existing tracked file a row names stays a debt, and a story-created file no row names is a debt the stage clears with a row or by removing it)»

**P6** part4, A2 edges. Old: «(no autotests planned) -> only `work_root` writable» New: «(no autotests planned) -> only `work_root` writable, plus new files in a project place she set»

**P7** part4, A2 edges. Old: «-> writable only as a registered `tests` root (A7).» New: «-> writable only as a registered `tests` root (A7); a project place under a `product` root (the project's report or evidence folder, W-305) -> new files once she set it, X3 lists them, the stage's critic reads them; found -> asked at G6.P, the default place meanwhile; comparison and night -> no project place opens: the default place under the clone's `work_root`, the place named in the report.»

**P8** part4, A2 keys. Old: «on a fixture it equals the hook's allow set.» New: «on a fixture it equals the hook's allow set; K9 `docs_place` `qa/reports` under a `product` root set by her answer: a new `qa/reports/u.md` allowed, edited again allowed, an X5 debt until a `delivery` row names it; an existing tracked `qa/reports/old.md` refused with its door, and named by a `delivery` row of the story, changed by `exec` -> an X5 debt; an ignored existing `qa/reports/local-notes.md` (in the place listing) refused; a walk that cannot read `qa/reports/x` -> no listing, `qa/reports/x/a.md` refused; the place set `found:<how>` -> `u.md` refused, written to the default place, the place a G6.P entry; a found `docs_place` `src` -> `src/conftest.py` refused; `evidence_place` the same for `evidence.py`; comparison -> the default place.»

**P9** part4, A2 error direction. Old: «a waived G3.P or an answer naming no `where_tests` row (writes nothing).» New: «a waived G3.P or an answer naming no `where_tests` row (writes nothing). A project place (a knowledge value that opens new files): toward closed -- a found one opens nothing under a `product` root, existing files stay closed, X5 exempts only story-created files a live row names; a found "reports go in src/" (outside text, A10) -> asked at G6.P, nothing written there; a performer's row naming an existing tracked file -> still an X5 debt; residual: a place she sets over source opens new files there by her word, X3 lists them, the critic reads each row's path against the place.»

**P10** part4, A2 project differs. Old: «no tests planned -> only `work_root` until a write needs a root.» New: «no tests planned -> only `work_root` until a write needs a root; the project's document, evidence and result folders -> project places: inside `work_root` or a `tests` root no question, under a `product` root new files once she set it (found: asked at G6.P), listed with their source in the facts (W-305).»

**P11** part4, A2 free agent. Old: «a free agent writes tests where the project keeps them; so does the factory, after the approval it already asks at G3.P» New: «a free agent writes tests, reports and evidence where the project keeps them; so does the factory, tests after the approval it already asks at G3.P, reports and evidence in a product folder after her yes at G6.P (one entry of the stop's batch)»

**P12** part4, A2 test. Old: «glob of a runner with no `runner-forms.yaml` row}» New: «glob of a runner with no `runner-forms.yaml` row, project place {her place: new file, story's file with and without a row, existing file with and without a row; found place under a product root; comparison}}»

**P14** part3, C3-5 Where. Old: «is the project's way, followed without a question and recorded `found:<how>`;» New: «is the project's way, recorded `found:<how>`: inside `work_root` or a `tests` root followed without a question; under a `product` root a project place (A2): the default place until her yes at G6.P, then new files there;»

**P15** part3, C3-5 facts list. Old: «Goes outward (per result kind, C3-7); Cost (A30);» New: «Goes outward (per result kind, C3-7); Project places (each place of `docs_place`, `evidence_place` and `accept_target` with its source, opened or not (A2), and every file the factory wrote there); Cost (A30);»

**P56** part3, C3-5 project differs. Old: «a folder found inside the granted roots followed without a question, a place outside them only by the person's word,» New: «a folder found inside the granted roots a project place (A2: under a `product` root it waits for her yes at G6.P), a place outside them only by the person's word,»

**P57** part3, C3-5 edges. Old: «a found folder inside the granted roots -> used, no question;» New: «a found folder inside the granted roots -> a project place (A2: under a `product` root the default place until her yes at G6.P);»

**P16** part3, C3-6 key row `docs_place`. Old: «| person_outside_roots (S2, decision 8) | 1 | context.py, docs_build.py facts |» New: «| person_outside_roots (S2, decision 8) | 1 | context.py, docs_build.py facts, `outward_write.py` and `exit_check.py` X5 (A2) |»

**P17** part3, C3-6 key row `evidence_place`. Old: «| person_outside_roots (S2, decision 8) | 1 | evidence.py, context.py |» New: «| person_outside_roots (S2, decision 8) | 1 | evidence.py, context.py, `outward_write.py` and `exit_check.py` X5 (A2) |»

**P18** part3, C3-6 key row `accept_target`. Old: «| any (an outward write still needs X5's permission row) | 1 | docs_build.py, exit_check.py, context.py |» New: «| any; a folder in it (`md:<path>`): person_outside_roots (an outward write still needs X5's permission row) | 1 | docs_build.py, exit_check.py, context.py, `outward_write.py` (A2) |»

**P19** part3, C3-6 Delivers (the amending rows paragraph). Old: «one outside them is proposed through `ask.py ask --about knowledge:<key>`, never set from `found:` (S2).» New: «one outside them is proposed through `ask.py ask --about knowledge:<key>`, never set from `found:` (S2). `accept_target` may name a folder for a result kind as `md:<path>` (the project's report or case folder), under the same rule. A place so set is a project place, read by A2's hook and X5.»

**P20** part3, C3-6 project differs. Old: «a project folder found inside the granted roots -> followed without a question (S2);» New: «a project folder found inside the granted roots -> set with no question, a project place (A2: under a `product` root it waits for her yes at G6.P) (S2);»

**P21** part3, C3-6 keys K11. Old: «the same outside every granted root -> refused, door "ask the person (`ask.py ask --about knowledge:docs_place`)";» New: «the same outside every granted root -> refused, door "ask the person (`ask.py ask --about knowledge:docs_place`)"; `set accept_target --value md:qa/cases --source found:<how>` -> stored;»

**P22** part3, C3-6 edges. Old: «a found place inside the granted roots -> stored with `found:`, outside -> refused with the door to ask the person (S2).» New: «a found place inside the granted roots -> stored with `found:`, a project place (A2); outside -> refused with the door to ask the person (S2).»

**P53** part3, C3-6 ADOPTION (F8). Old: «`stand.py`, `run_tests.py` read only permission rows, `repositories` and person-sourced `stand` fields).» New: «`stand.py`, `run_tests.py` read only permission rows, `repositories`, person-sourced `stand` fields and the project places under A2's limits: inside the granted roots, new story-created files only, under a `product` root only when person-sourced; a found place adds no right: inside `work_root` or a `tests` root all is writable already, under a `product` root it opens nothing until her word).»

**P23** part3, C3-7 Delivers. Old: «a project folder inside the granted roots is recorded as target `md` with its found `path` (not outward);» New: «a project folder inside the granted roots is set as `accept_target` `md:<path>` with `found:<how>` (C3-6), a project place (A2), and each item's `delivery` row names target `md` with that `path` (not outward);»

**P24** part3, C3-7 edges. Old: «A project place under the write roots -> used, not outward, paths relative (AR-4); outside them or any publication -> the 2e road and X5.» New: «A project place inside the granted roots -> used by A2's rule (under a `product` root new files after her word, a found one asked at G6.P), not outward, paths relative (AR-4); outside them or any publication -> the 2e road and X5.»

**P25** part3b, C4-8 edges. Old: «`md` and a project folder inside the granted roots are not outward (C3-7): no permission, X5 untouched;» New: «`md` and a project folder inside the granted roots (a project place, A2) are not outward (C3-7): no outward permission; what opens there is A2's (an existing project file -> a permission row, X5);»

**P26** part3b, C4-4 project differs. Old: «evidence place -> `evidence_place` (inside the granted roots no question; outside, the person's word);» New: «evidence place -> `evidence_place` (inside the granted roots a project place, A2; outside, the person's word);»

**P27** part4-2, A10 Delivers (3). Old: «(S2: `found:<how>` stands for a place inside `repositories` or `work_root`; for a place outside them the rule below holds)» New: «(S2: `found:<how>` stands for a place inside `repositories` or `work_root`; it records the project's way and opens no write by itself (a project place opens what A2 says); for a place outside them the rule below holds)»

**P54** part4-2, A10 edges (F8). Old: «`stand.py`, `run_tests.py` read only permission rows, `repositories` and person-sourced fields).» New: «`stand.py`, `run_tests.py` read only permission rows, `repositories`, person-sourced fields and the project places under A2's limits (inside the granted roots; new story-created files only; under a `product` root only when person-sourced): no right widened by practice -- a found place opens nothing `work_root` and the `tests` roots do not open already; under a `product` root only her word opens it).»

**P58** part5, A25 Delivers. Old: «a project evidence folder inside the granted roots is followed without a question)» New: «a project evidence folder inside the granted roots is a project place, A2: under a `product` root the default place until her yes at G6.P)»

**P59** part5, A25 project differs. Old: «a project evidence folder inside the granted roots followed without a question,» New: «a project evidence folder inside the granted roots a project place (A2: under a `product` root after her yes at G6.P),»

**P60** part5, A25 keys K9. Old: «K9 `evidence_place` naming a project folder inside the roots -> the copy lands there» New: «K9 `evidence_place` naming a project folder she set inside the roots -> the copy lands there (a found one under a `product` root -> the default place, A2)»

**P29** frame, section 1 variety walk, axis 6. Old: «a place outside the write roots or any publication -> the 2e road and X5» New: «a place outside the granted roots or any publication -> the 2e road and X5 (a project folder inside them is a project place, A2)»

**P61** frame, Places. Old: «a found project folder there followed without a question;» New: «a found project folder there a project place (A2: under a `product` root it waits for her yes at G6.P);»

**P30** part7, A27 C4-5 node line. Old: «(A2's reading: no write under a `product` root outside its test-file globs, A2 `test_form`;» New: «(A2's reading: no write under a `product` root outside its test-file globs (`test_form`) and the new files of a project place she set, A2;»

Class walk ("a found value becomes a write right"), verdict per neighbour: limited by F7 -- A2 (P1-P12), C3-5 (P14, P15, P56, P57), C3-6 (P19-P22, P53), A10 (P27, P54), C3-7 (P23, P24), C4-8 (P25), C4-4 (P26), A25 (P58-P60), frame axis 6 and Places (P29, P61), part7 (P30, P36, P37); holds -- C3-6 key rows (P16-P18, readers only), C3-6 Delivers "set with `found:<how>`, no question" (setting records; A2 decides what opens), frame 2g (P53, P54 say why), C4-5 K2 (hook rows in A2 K9), A22 probe (never a project place, P31). Search: section 5.

### F2 -- the probe writes where the tests may be written

**P31** part4-2, A22 Delivers. Old: «Written: test and mock files under a `tests` root only, byte copy and hash as C4-2;» New: «Written: test and mock files only, under a `tests` root or at a `test_form` path of a `product` root -- the same paths the tests may be written to, judged by A2's matcher (one function, C4-5); never product source, never by a project place's rights (the new files a place opens under a `product` root); a test inside a product source file (A2's permission row) -> `impossible`, the owner's word (A22); byte copy and hash as C4-2;»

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

**P62** part3, C3-7 project differs. Old: «destination per result kind -> `accept_target` (word or found way), else `md`» New: «destination per result kind -> `accept_target` (her word, or a found way; a found folder under a `product` root -> the default place until her yes at G6.P, A2), else `md`»

**P63** part3, C3-7 free agent. Old: «the factory does the same, keeps a local preview, and adds only the permission gate for outward writes (X5, safety)» New: «the factory does the same, keeps a local preview, and adds only the permission gate for outward writes (X5, safety) and the G6.P question before new files in a product folder it only found (A2)»

**P64** part3b, C4-8 project differs and free agent. Old: «destination -> `accept_target` (word or found way), else `md`; which results go» New: «destination -> `accept_target` (her word, or a found way; a found folder under a `product` root -> the default place until her yes at G6.P, A2), else `md`; which results go»
Old: «a free agent writes cases and bugs where the project keeps them and, after a hung publication, looks before posting again; the factory does the same» New: «a free agent writes cases and bugs where the project keeps them and, after a hung publication, looks before posting again; the factory does the same, asking once at G6.P before new files in a product folder it only found (A2),»

**P65** part4, A2 `amends:` (C3-4). Old: «C4-5 K2 text; frame axis 1 (section 1 here); F71 carrier.» New: «C4-5 K2 text; frame axis 1 (section 1 here); F71 carrier; C3-4 `world.py snapshot` (the place listing of P3, ignored files included) and one `world.py` function "story-created" the hook and X5 import.»

## 3. Siblings (shared passages named)

- L-14 draft r5 (`forge/specs/20261208-spec-walk-l14-draft.md`; F1-d moved to `forge/specs/20261208-spec-walk-stop-closed-draft.md`, D-41): no shared Old; the D-41 draft adds "awaiting your word" to the C3-5 facts list beside P15's Old, disjoint and additive. L14-6 rewrites C4-3's G6.P message: whichever lands second adds "Project places" (each found place one `ask.py ask --about knowledge:<key>` entry of the G6.P batch) and the branch question (P42) to the G6.P read.
- The reference draft is applied (76273cb) and L-14 part 1 (3188d47): no overlap left.
- Pre-start gaps part 1b (`forge/specs/20261208-spec-walk-prestart-gaps-part1b-draft.md`) keys PG20 to A25 whole (R12), PG21 and PG22 withdrawn: P38, P39, P41 apply unchanged.

## 4. Small choices closed

1. `md:<path>` is the value form of a folder in `accept_target` (the scalar `md` stays the default).
2. A place path is judged after resolving `..` and links, as every root is.
3. "Story-created" = absent from the place listing `world.py` takes before the first launch after the place is set (ignored files included) and from that snapshot's tracked and untracked lists; no listing -> existing (AR-28). The hook opens new or story-created files in a place she set; X5 exempts one only once a live row of the running story names it; never across stories.
4. No whole-root refusal at `knowledge.py set`: under F7 a found root opens nothing under a `product` root and adds nothing inside `work_root` or a `tests` root; her word may set any place (P13).
5. The exit-0 mark reads `summary: unknown: result by exit code`; empty output keeps its own edge (P55).
6. A2's title follows F6's class (P13).
7. Her G6.P yes rides the stop's batch as `ask.py ask --about knowledge:<key>` (the existing place road, A10); later stories write there; this story's files stay in the default place, named in the report, no copy step.

## 5. Trail

Read (r1, r2; the full list at 77a5a4b): the walk, the light plan, the seams file, RULES whole, factory-design.md up to "Что проверить до реализации", the frame (axes, 2e, 2g, index) and every card a passage targets. Read (r3, the Lead): verdict t-9691 whole, the Architect's L-153 section, C3-4, C3-7, C4-8.

Measured in r2 (Grep, as written, `-o` content; controls are the hits unless named):
- Olds once on the working tree, one Grep per file, Olds as escaped alternatives: part4 13/13; part3 17/17 (P14-P24, P45, P46, P49, P53, P56, P57); part3b 8/8 (with P55); part4-2 7/7 (P27, P31-P35, P54); part5 3/3; part7 3/3; frame 4/4 (with P61). P42-P44, P47, P48 untouched (critic t-9677: 52/52 once at `ef430066`).
- `read only permission rows` over the spec parts: part3 1, part4-2 1.
- place neighbours, case-insensitive, over the spec parts: `(inside|under) the (granted|write) roots|roots the person (already )?granted` 14 hits (part3 9, part3b 2, part5 2, frame 1), each passaged or held in the class walk; `without a question|no question` 39 hits, the non-place ones practices or other cards (part4-3 F71: a closed fork record).
- `output 0 bytes -> summary`: 1 (part3b); `not_reached|empty output` in part3b: 2.
- `forge2-light-factory-spec` less `forge/specs/`: plan.json 97, refs.json 14, README.md 1, owner-words.yaml 14, journals 6 and 14.
- Glob `factory/**` (r1): `factory/RULES.md`, `factory/data/secret-patterns.yaml`.
- size: the Lead's `wc -c`.

## 6. Forks (each with a recommendation; all ruled in section 7, the full text at 77a5a4b)

- **F1** (a) A2's judge reads the project places, bounded by F7; (b) a product-root folder confirmed at the first stop (W-305 softened, not removed). Rec (a).
- **F3** (a) exit 0 -> green by exit code, marked, raw read by the G4.C critic; (b) `not_reached` until read (unknown runners unproven). Rec (a).
- **F4** (a) her word at G6.P, the switch or a worktree root; (b) a worktree under `work_root` (every product file of the copy unguarded). Rec (a).
- **F5** (a) one question for the union, once per missing level and project; (b) W-314 only; (c) narrowed trigger (against her unscoped words). Rec (a).
- **F6** (a) title text after the id; (b) keep titles (they contradict bodies). Rec (a). Board titles are the Lead's.
- Brief note: "a project folder inside the roots is the project's own way" stands in the plan's Решила сама item 1; the draft follows it.

## 7. Lead rulings (08.12.2026; decided by the Lead, the owner may cancel)

- F1 (a), F3 (a), F4 (a), F5 (a), F6 (a) as recommended. The board title of C4-8 in `forge/board/plan.json` is the Lead's, changed with this ruling.
- F7 (findings 1, 2; one rule): X5 exempts a file only when the story created it (by the place listing, P3, the Architect on L-153) AND a live delivery or evidence row of the story names it; an existing tracked file named by a row the performer wrote stays an X5 debt. A project place under a product root opens new files only when its value is person-sourced; a `found:` place under a product root opens nothing and goes to G6.P as a shown fact (the person says yes or sets the place). Keeps P13, P31, P36, P37 and plan section Г true. Applied: P1-P12, P14, P15, P19-P27, P29, P30, P56-P61, choices 3, 4, 7.
- F8 (finding 3): the reader sentences of C3-6 ADOPTION and A10 edges gain the project places under F7's limits and why a place widens no right (A10's "never a right" stays true). Applied: P53, P54.
- F9 (finding 5): exit 0 with empty output -> every obligation's result `not_reached`, summary `unknown: empty output`; never green. Applied: P55, P39, P41.
- Findings 4 and 6 take the verdict's wording (P2, P31); finding 7 closes in section 3 and the base line; finding 8 is the Lead's.
