# Spec walk phase 5 fix draft: five unlike projects (designer t-9674, 08.12.2026)

Fixes the blocking F1-F3 and non-blocking F4-F6 of `forge/specs/reviews/20261208-spec-walk-five-projects-walk.md` (critic t-9670). Passage form: target file and card, Old, New. Old and New are quoted in guillemets (the Old texts hold double quotes); every Old was matched once in its file on the working tree (trail). No new gate row, no new card, no code. Each New lands in the spec part as written; it holds no seam, draft or line pointer.

- designer: this file (t-9674). manifest-skip: builder manifest -- a spec-text fix draft, no builder card; the Lead applies the passages.
- base: the critic read HEAD `5b7fa9bc`; this worktree's branch ref reads `b857ae62` (read from `.git/refs/heads/`, no shell). Whether the spec parts differ between the two: environment check is outside this role's tools -- a tier with Bash is needed (`git diff --stat 5b7fa9bc b857ae62 -- forge/specs/2026112*-spec*.md`). The Olds were matched on the working tree as it is.

## 1. Scope, the one rule, invariants, checks, variety

**The F1 rule** stands once, in A2 Delivers (P3): a *project place* (`docs_place`, `evidence_place`, an `accept_target` folder `md:<path>`, set inside the granted roots) is recorded as a knowledge value (C3-6) and each file there as a `delivery`/`evidence` row; A2 and X5 allow there a new file or the story's own, never another existing file (a tracked product file stays an X5 debt); the person sees it in the facts item "Project places" at the first stop whose document lies there and at G6.P; comparison and night open none; outside the roots nothing changes.

**F2.** The probe writes test and mock files on the same paths the tests may be written to (a `tests` root or an approved `test_form` path), judged by A2's matcher; never product source, never a project place.

**F3.** One C4-4 edge: exit 0 with `summary: unknown` -> results by the exit code, marked; the G4.C critic reads the raw output of every such run.

Variety walk (frame section 1 axes):
- axis 1: touched by F1 only through the roots of `repositories`; no language read; an unknown layout -> the place is judged by the roots as any path.
- axis 2: variety: none -- no surface kind is read.
- axis 3: touched (F2, F3): a runner with no `runner-forms.yaml` row gets its tests beside the code probed at their `test_form` paths, and its exit-0 run gets a result by the exit code, marked; unknown output stays raw for the critic.
- axis 4: variety: none -- readiness untouched.
- axis 5: variety: none -- source routes untouched.
- axis 6: touched (F1, F6): a result folder the project keeps inside the roots is written with no question; outside, or any publication, as before.
- axis 7: touched (F1): write rights grow to project places inside the granted roots only; no new root, no outward write; rights outside stay the person's.
- axis 8: variety: none -- the hook reads places through `knowledge.load` in any host profile.
- axis 9: touched (F4, F5): the branch question rides G6.P; the levels question is one question per point and project.
- axis 10: variety: none.
- axis 11: variety: none.
- axis 12: variety: none.
- axis 13: held -- the default places work on a first story; a place found on it works at once.
- narrows: none (F5 (a) keeps W-314 unscoped; F2 widens the probe).

Invariants touched and their change checks (DoD):
- frame 2e OUTWARD (through A2's `amends:` quote) and frame axis 6 -- check: the outward test is still one test (A2's judge); every write outside the granted roots or any publication still takes the 2e road and X5 (P1, P29).
- frame 2g ADOPTION "result places outside the granted roots ... stay the person's word" -- unchanged; check: no New lets `found:` set a place outside the roots or a whole root (P19, P21, P22, P27).
- AR-4 (paths relative), AR-9 (a refusal names a usable door) -- check: every refusal added names "permission row from the person" or "ask the person (`ask.py ask --about knowledge:<key>`)".
- AR-28 (the unknown never shown as passed) -- check: the exit-0 result carries `summary: unknown: result by exit code` on the row and in the print, and the critic reads the raw output (P38).
- factory/RULES.md Refusals and doors, "every ban names its door" -- check: A35's branch ban names its door (P42).
- factory/RULES.md Universality across projects, "Every form of the factory is a default ... the place a result lands" and "Every factory node answers two questions" -- check: each card whose answer changes carries the new `project differs:` / `free agent:` text (A2, A22, C3-6, C4-4, C3-1, A35); unchanged answers: A27, C3-5, C3-7, C4-8, A10, A32, C2-3 (their lines still hold after the passages).
- factory/RULES.md One action, one way, "A fact with a reader function is read only through it" -- check: places read through `knowledge.load`; the probe path through A2's matcher (one function, C4-5).
- `python -B forge/tools/refs.py check` green after apply (refs.py reads only `### <id> `, so the title text changes of F6 keep it green).

Checks added or altered (owner, class):
- hook and X5 allow a project place (new file or the story's own) -- data (code), safety (P13).
- `knowledge.py set` refuses a whole root as a place from `found:` -- data (code), safety.
- facts item "Project places" -- data (code), presence; the critic's read of a place against its `found:<how>` -- judgment (the gate critic, accepted at the stop by the person), judgment (P27).
- the probe path by A2's matcher -- data (code), safety.
- C4-4 exit-0 result by the exit code and its mark -- data (code), shape; the critic's raw read -- judgment (G4.C critic), judgment (P27).
- A35 branch-switch ban -- judgment (the `report` performer told at entry, the G6 critic reads), judgment; its door -- intent (the person's word at G6.P).
- the levels question (F5) -- intent (the person), judgment: the performer judges that a level is missing (P27).

Direction of error and adversarial inputs (a found knowledge value now opens writes; the exit code now decides a result):
- F1 errs toward closed for every existing file; its adversarial inputs and residual stand in A2's error direction (P9); plus `evidence_place ../x` from `found:` -> refused, a link out of a place -> judged after resolving it, a comparison launch -> the default place.
- F2 errs toward closed: a probe aimed at `a.xyz` -> refused; an approved `**` glob is her word (A2's residual, unchanged).
- F3 errs toward green on exit 0, guarded by the raw read: a runner that exits 0 with failures in unparsed output -> the G4.C critic's finding row; empty output with exit 0 -> its own edge (`unknown: empty output`, never passed); a `--key test` run off the re-run list -> still read raw; at G2.1 and `reds` (no G4 critic) the run stands shown with its mark and command: residual named.

Readers (no brief readers list attached; searched by hand):
- the spec parts changed (frame, part2b, part3, part3b, part4, part4-2, part7, part10): Grep `forge2-light-factory-spec` over the repository less `forge/specs/`, `forge/owner-words.yaml`, `forge/worklist.yaml`, `logs/journal/` -> `forge/board/plan.json` 97, `forge/refs.json` 14, `README.md` 1 (outside READER_ROOTS). plan.json -- unchanged: it holds its own titles and the source file, no card text; refs.json -- unchanged: ids and files only. `forge/tools/refs.py` -- unchanged: reads `### <id> ` (its `Forms.heading` pattern), not the title text.
- future factory files whose rows these passages change: `knowledge-keys.yaml` (readers column of `docs_place`, `evidence_place`, `accept_target` gain `outward_write.py`, `exit_check.py` X5) -- changes in the C4-5 and C3-3 builds; `outward_write.py` -- changes in the C4-5 build (A2's reading); `run_tests.py` -- changes in the C4-4 build (P38); `critic.py` probe path -- changes in the C4-2 build (P31); `person-docs.yaml` facts list -- changes in the C3-5 build (P15). `factory/` holds only `RULES.md` and `data/secret-patterns.yaml` today (Glob): no code reader exists yet.
- blind spots: transitive -- `forge/tools/dispatch.py context` and `forge/board/check_coverage.py` read plan.json ids only (unchanged); built path -- none; pinned values changed -- `Delivery targets (only` and `export of cases and bugs`: 9 hits over the repository, all in spec parts, the p1a and p2b drafts and the walk review (records); `Product root read-only`: 3 hits over `forge/` (part4, the p2d draft, a recon file: records); short stem -- n/a; prose out of scope -- drafts and reviews are history, left; stale base -- `base b857ae62 is origin/main: unknown` (no shell).

Project differs / free agent where the answer changes: A2 (P10, P11), A22 (P34), C3-6 (P20), C4-4 (P40), C3-1 (P46), A35 (P43, P44). A free agent writes reports where the project keeps them, probes the tests where they are, takes an exit code as a result and does not switch the person's checkout unasked: no passage makes the factory worse.

## 2. Passages by finding

### F1 -- one meaning of "granted roots": A2 reads the project places

**P1** part4, A2 `amends:` (frame 2e quote). Old: «"a write anywhere but under a `tests` root, under `work_root`, or at a path inside a `product` root that matches that root's test-file form (A2), plus any publication"» New: «"a write anywhere but under a `tests` root, under `work_root`, at a path inside a `product` root that matches that root's test-file form, or in a project place (A2: a new file or the factory's own, never another existing file), plus any publication"»

**P2** part4, A2 Delivers. Old: «by its longest matching root (`work_root` > `tests` > `product`)» New: «by its longest matching root (`work_root` > `tests` > project place > `product`)»

**P3** part4, A2 Delivers. Old: «AR-1), else outward; under no root -> outward. Refused: door "permission row from the person".» New: «AR-1), else outward; in a project place -> allowed for a path that does not exist yet, one created in the running story (C3-4's diff shows it added) or one a live `delivery` or `evidence` row of the story names; any other existing file there stays a product file: refused, an X5 debt if changed another way; under no root -> outward. Refused: door "permission row from the person". A project place is the live value of `docs_place`, `evidence_place` or a folder of `accept_target` (`md:<path>`), set inside the granted roots (the roots of `repositories` and `work_root`) by the person's answer or with `found:<how>` (C3-6: the project's own way, no question); a whole root (the project root, a `repositories` root) is never a place from `found:`. The hook and X5 read the places through `knowledge.load`, the one reader, and judge a path after resolving `..` and links, as for every root; `context.py`'s write-scope line names them at entry. The facts item "Project places" (C3-5) lists each place with its source and every file written there; each gate's critic reads it, and the person sees it with the document of the first stop whose document lies there and again at G6.P (never waived), so a waived earlier stop still shows it. A later word of the person on the key supersedes the place (C3-6); files already written stay, named in the report.»

**P4** part4, A2 edges. Old: «(ruling Г; invariant: no product file opens without the person's word)» New: «(ruling Г; invariant: no existing product file opens without the person's word; a new file opens only at an approved test-form path or in a project place)»

**P5** part4, A2 edges. Old: «invariant: a tracked or unignored product file changed without permission is always an X5 debt)» New: «invariant: a tracked or unignored product file changed without permission is always an X5 debt; in a project place a file added in the story or named by a live `delivery` or `evidence` row of the story is not)»

**P6** part4, A2 edges. Old: «(no autotests planned) -> only `work_root` writable» New: «(no autotests planned) -> only `work_root` and the project places writable»

**P7** part4, A2 edges. Old: «-> writable only as a registered `tests` root (A7).» New: «-> writable only as a registered `tests` root (A7); a project place under a `product` root (the project's report or evidence folder, W-305) -> written with no question as Delivers says, X3 lists every write there and the stage's critic reads them; comparison and night -> no project place opens (no new write place there): the default place under the clone's `work_root`, the project place named in the report.»

**P8** part4, A2 keys. Old: «on a fixture it equals the hook's allow set.» New: «on a fixture it equals the hook's allow set; K9 `docs_place` `qa/reports` set with `found:<how>` under a `product` root: a new `qa/reports/u.md` allowed and no X5 debt, the same file edited again before and after its `delivery` row allowed, an existing tracked `qa/reports/old.md` no row of the story names refused with its door and an X5 debt when changed by `exec`; `evidence_place` `qa/evidence` the same for `evidence.py`; in comparison the same write goes to the default place.»

**P9** part4, A2 error direction. Old: «a waived G3.P or an answer naming no `where_tests` row (writes nothing).» New: «a waived G3.P or an answer naming no `where_tests` row (writes nothing). A found place (a knowledge value that opens new files): toward closed for every existing file; residual: a found place over product source (`docs_place` `src`) opens new files there without her word -- the facts item lists each one, the stage's critic reads the place against its `found:<how>` (judgment, P27), X3 lists the writes, G6.P shows them; `docs_place` `.` or a `repositories` root from `found:` -> refused at `set` (C3-6).»

**P10** part4, A2 project differs. Old: «no tests planned -> only `work_root` until a write needs a root.» New: «no tests planned -> only `work_root` and the project places until a write needs a root; the project's document, evidence and result folders inside the granted roots -> project places, written with no question (new files and the factory's own), recorded `found:<how>`, shown in the facts at the stops (W-305).»

**P11** part4, A2 free agent. Old: «a free agent writes tests where the project keeps them; so does the factory, after the approval it already asks at G3.P» New: «a free agent writes tests, reports and evidence where the project keeps them; so does the factory, reports and evidence with no question, tests after the approval it already asks at G3.P»

**P12** part4, A2 test. Old: «glob of a runner with no `runner-forms.yaml` row}» New: «glob of a runner with no `runner-forms.yaml` row, project place {new file, the story's own file, other existing file}, comparison with a found place}»

**P14** part3, C3-5 Where. Old: «is the project's way, followed without a question and recorded `found:<how>`;» New: «is the project's way, followed without a question and recorded `found:<how>`; it is a project place, written by A2's rule (a new file or the story's own; any other existing file there needs a permission row) and listed in the facts item Project places;»

**P15** part3, C3-5 facts list. Old: «Goes outward (per result kind, C3-7); Cost (A30);» New: «Goes outward (per result kind, C3-7); Project places (each place of `docs_place`, `evidence_place` and `accept_target` with its source, and every file the factory wrote there, A2); Cost (A30);»

**P16** part3, C3-6 key row `docs_place`. Old: «| person_outside_roots (S2, decision 8) | 1 | context.py, docs_build.py facts |» New: «| person_outside_roots (S2, decision 8) | 1 | context.py, docs_build.py facts, `outward_write.py` and `exit_check.py` X5 (A2) |»

**P17** part3, C3-6 key row `evidence_place`. Old: «| person_outside_roots (S2, decision 8) | 1 | evidence.py, context.py |» New: «| person_outside_roots (S2, decision 8) | 1 | evidence.py, context.py, `outward_write.py` and `exit_check.py` X5 (A2) |»

**P18** part3, C3-6 key row `accept_target`. Old: «| any (an outward write still needs X5's permission row) | 1 | docs_build.py, exit_check.py, context.py |» New: «| any; a folder in it (`md:<path>`): person_outside_roots (an outward write still needs X5's permission row) | 1 | docs_build.py, exit_check.py, context.py, `outward_write.py` (A2) |»

**P19** part3, C3-6 Delivers (the amending rows paragraph). Old: «one outside them is proposed through `ask.py ask --about knowledge:<key>`, never set from `found:` (S2).» New: «one outside them is proposed through `ask.py ask --about knowledge:<key>`, never set from `found:` (S2), and so is a whole root (the project root, a `repositories` root: it would open every new file of the root). `accept_target` may name a folder for a result kind as `md:<path>` (the project's report or case folder), under the same rule. A place so set is a project place: A2's hook and X5 let the factory write new files and its own there, never another existing file.»

**P20** part3, C3-6 project differs. Old: «a project folder found inside the granted roots -> followed without a question (S2);» New: «a project folder found inside the granted roots -> followed without a question and written as a project place (A2), never a whole root (S2);»

**P21** part3, C3-6 keys K11. Old: «the same outside every granted root -> refused, door "ask the person (`ask.py ask --about knowledge:docs_place`)";» New: «the same outside every granted root, or `--value .` (the project root) -> refused, door "ask the person (`ask.py ask --about knowledge:docs_place`)"; `set accept_target --value md:qa/cases --source found:<how>` -> stored;»

**P22** part3, C3-6 edges. Old: «a found place inside the granted roots -> stored with `found:`, outside -> refused with the door to ask the person (S2).» New: «a found place inside the granted roots -> stored with `found:`, a project place (A2); outside, or a whole root -> refused with the door to ask the person (S2).»

**P23** part3, C3-7 Delivers. Old: «a project folder inside the granted roots is recorded as target `md` with its found `path` (not outward);» New: «a project folder inside the granted roots is set as `accept_target` `md:<path>` with `found:<how>` (C3-6), a project place (A2), and each item's `delivery` row names target `md` with that `path` (not outward);»

**P24** part3, C3-7 edges. Old: «A project place under the write roots -> used, not outward, paths relative (AR-4); outside them or any publication -> the 2e road and X5.» New: «A project place inside the granted roots -> used with no question, written by A2's rule (new files and the factory's own; another existing file there needs a permission row), not outward, paths relative (AR-4); outside them or any publication -> the 2e road and X5.»

**P25** part3b, C4-8 edges. Old: «`md` and a project folder inside the granted roots are not outward (C3-7): no permission, X5 untouched;» New: «`md` and a project folder inside the granted roots (a project place, A2) are not outward (C3-7): no permission, X5 untouched; an existing project file there the story did not write -> a permission row (X5);»

**P26** part3b, C4-4 project differs. Old: «evidence place -> `evidence_place` (inside the granted roots no question; outside, the person's word);» New: «evidence place -> `evidence_place` (inside the granted roots no question, a project place, A2; outside, the person's word);»

**P27** part4-2, A10 Delivers (3). Old: «(S2: `found:<how>` stands for a place inside `repositories` or `work_root`; for a place outside them the rule below holds)» New: «(S2: `found:<how>` stands for a place inside `repositories` or `work_root`, never a whole root; a place so set is a project place, A2: new files and the factory's own there, no question; for a place outside them the rule below holds)»

**P28** part4-2, A10 error direction. Old: «`set docs_place --value ../outside --source found:x`;» New: «`set docs_place --value ../outside --source found:x`; `set docs_place --value . --source found:x` (a whole root);»

**P29** frame, section 1 variety walk, axis 6. Old: «a place outside the write roots or any publication -> the 2e road and X5» New: «a place outside the granted roots or any publication -> the 2e road and X5 (a project folder inside them is a project place, written with no question, A2)»

**P30** part7, A27 C4-5 node line. Old: «(A2's reading: no write under a `product` root outside its test-file globs, A2 `test_form`;» New: «(A2's reading: no write under a `product` root outside its test-file globs (`test_form`) and the project places, A2;»

Rides, no passage: A25's three `evidence_place` lines (part5) already say "inside the granted roots followed without a question" and now hold through A2; frame 2g ADOPTION (outside the roots stays the person's word) holds; C4-5 K2 stays the text A2's `amends:` line names ("C4-5 K2 text"), its hook rows carried by A2 K9 (P8).

### F2 -- the probe writes where the tests may be written

**P31** part4-2, A22 Delivers. Old: «Written: test and mock files under a `tests` root only, byte copy and hash as C4-2;» New: «Written: test and mock files only, under a `tests` root or at a `test_form` path of a `product` root -- the same paths the tests may be written to, judged by A2's matcher (one function, C4-5); never product source, never a project place; byte copy and hash as C4-2;»

**P32** part4-2, A22 edges. Old: «(invariant: no probe writes under a `product` root, in the project or a copy)» New: «(invariant: no probe writes product source -- under a `product` root only an approved `test_form` path, in the project or a copy)»

**P33** part4-2, A22 keys. Old: «C4-2 K-new a probe path under a `product` root refused;» New: «C4-2 K-new a probe path under a `product` root outside its `test_form` refused, and with `test_form` `*_check.xyz` the probe of `a_check.xyz` beside `a.xyz` allowed, `a.xyz` refused;»

**P34** part4-2, A22 project differs. Old: «test and mock places -> the `tests` roots found and approved (ruling Г);» New: «test and mock places -> the `tests` roots and `test_form` paths found and approved (ruling Г, A2), tests beside the product code included;»

**P35** part4-2, A22 test. Old: «rows probe path {tests, product}» New: «rows probe path {tests root, `test_form` path in a product root, product source}»

**P36** part7, section 1 (A27's invariants). Old: «A22 (no factory launch writes under a `product` root;» New: «A22 (no factory launch writes product source, by A2's reading;»

**P37** part7, A27 edges. Old: «Invariant: no factory launch writes under a `product` root --» New: «Invariant: no factory launch writes product source (A2's reading) --»

### F3 -- C4-4 exit 0 with summary unknown

**P38** part3b, C4-4 edges. Old: «exit non-zero with no parse -> `red: unknown cause`, never green (AR-28);» New: «exit non-zero with no parse -> `red: unknown cause`, never green (AR-28); exit 0 with `summary: unknown` (output not empty) -> each linked obligation's result follows the exit code (`green`), the row and the print marked `summary: unknown: result by exit code`; the G4.C critic reads the raw output of every such run, on the re-run list or not (`--key test` included), and a failure it finds there is a `critic_findings` row (rounds spent -> "not proven" in the report) (ruling Е);»

**P39** part3b, C4-4 keys K1. Old: «K1 unmatched output -> `unknown`, raw kept byte-equal, the run counted;» New: «K1 unmatched output -> `unknown`, raw kept byte-equal, the run counted; with exit 0 the results `green` marked `summary: unknown: result by exit code`, with exit non-zero `red: unknown cause`;»

**P40** part3b, C4-4 project differs. Old: «none -> `summary: unknown`, run counted, the critic judges (axis 3);» New: «none -> `summary: unknown`, results by the exit code and marked so, run counted, the critic judges the raw output (axis 3);»

**P41** part3b, C4-4 test. Old: «a runner in no row -> `unknown`, counted | axis 3, Е;» New: «a runner in no row -> `unknown`, counted, exit 0 green marked, non-zero `red: unknown cause` | axis 3, Е;»

A25's "else exit code, said on the run row" now agrees: no passage.

### F4 -- A35 branch-switch ban gets its home and door

**P42** part10, A35 Delivers. Old: «the dearest stage and its cut are one view line (F219 (a)).» New: «the dearest stage and its cut are one view line (F219 (a)). Branches, commits and the MR follow the project's rules (an entry with its link, C3-6), told at entry to `report` (`report`): the factory never switches the branch of a working tree the person or another group works in (their checkout and uncommitted work would change under them) -- door: the branch question goes with the report stop G6.P, where the MR is asked anyway: the person's word names the switch (a scoped permission row, C4-3) or a linked worktree as a new root (the 2e road); meanwhile nothing is committed and the other work goes on.»

**P43** part10, A35 project differs. Old: «branches and commits -> the project's rules (an entry with its link), never a branch switch in a shared tree;» New: «branches, commits and MR -> the project's rules (an entry with its link); a branch switch of a tree the person or another group works in -> her word at G6.P (Delivers);»

**P44** part10, A35 free agent. Old: «and the facts the critic checks the report against.» New: «and the facts the critic checks the report against; before switching the branch of the person's own checkout it asks, as a careful free agent would.»

### F5 -- one wording of the levels question (lands with fork F5 (a), the Lead's call)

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

- t-9671 (questions to the person: C4-3, C2-2, C4-1, C3-1, C4-6, A29): shared card C3-1 -- my P46 edits the C3-1 `project differs:` line; its C3-1 passage is the Delivers question-row fields: disjoint anchors. C4-3 is cited by P42 and P48, its text not edited. No other shared passage (Grep of its draft for `no e2e|level a check needs|granted roots|test_form|exit 0|shared tree`: 0 hits).
- t-9673 (reference rewording: A15, C3-8, C3-1, C2-3): shared cards C3-1 (P46: its Old holds the reference "(C2-3)", which P46 replaces with "(C3-6)") and C2-3 (P47: the K5 line, whose earlier clause holds "(slices:D1)", outside my Old). Its draft is not in the repository yet, so overlap is `estimate, not verified`; whichever lands second re-reads its Old.
- No sibling touches part3b C4-4/C4-8, part4 A2, part4-2 A10/A22, part7, part10 A35, or the frame lines above.

## 4. Small choices closed

1. `md:<path>` is the value form of a folder in `accept_target` (the scalar `md` stays the default).
2. A place path is judged after resolving `..` and links, as every root is.
3. "The factory's own file" = created in the running story (C3-4's diff) or named by a live `delivery`/`evidence` row of the running story; never across stories.
4. The whole-root refusal sits at `knowledge.py set`, the place's one writer, not in the hook.
5. The exit-0 mark reads `summary: unknown: result by exit code`; empty output keeps its own edge.
6. A2's title follows F6's class (P13).
7. A25, frame 2g and C4-5 K2 ride their existing text (section 2 notes).

## 5. Trail

Read: the walk review; the light plan (classes A-L, kept-hard table, Решила сама, phases); the seams file; factory/RULES.md (Refusals and doors, Universality across projects, One action one way); the frame (variety walk, 2e, 2g, card index); part2b C2-3; part3 C3-1 project differs, C3-5 rows to edges, C3-6 whole, C3-7 whole; part3b C4-4, C4-8; part4 A2; part4-2 A10, A22; part5 A25 project differs; part7 section 1 and A27 C4-5 line and edges; part10 A32 row, A35; owner words W-305, W-314; `forge/tools/refs.py` (patterns, `card_index`); `forge/tools/dispatch.py` READER_ROOTS and RECORDS; `.claude/agents/critic.md` readers lines; the t-9671 draft (its C3-1 and other anchors). forge/specs/reports/factory-design.md up to "Как работает лёгкая обвязка" (code checks bans and permission before a protected action; a change of destination or format never cancels useful work; tests follow the project's conventions): F1 (a), F2 and F3 (a) agree with it.

Measured (Grep, case as written, `-o` content mode; positive controls are the hits themselves):
- Old uniqueness, one Grep per file with the Olds as escaped alternatives: part4 12/12 found once each; part3 15/15; part3b 7/7; part4-2 7/7; part7 3/3; part10 4/4; frame 3/3; part2b 1/1.
- `under a \`product\` root` over the spec parts: 6 hits (part4-2 2, part4 1, part7 3).
- `probe.{0,80}\`tests\` root` and reverse, case-insensitive, over the spec parts: 2 hits, both A22.
- `shared tree` in part10: 1 (A35). `else exit code` over the spec parts: 1 (A25). `no e2e` case-insensitive over RULES and the spec parts: 5 (RULES 1, part2b 1, part3 2, part10 1).
- `forge2-light-factory-spec` over the repository less the records: plan.json 97, refs.json 14, README.md 1.
- `Delivery targets|export of cases and bugs` over the repository: 9 hits in 6 files; `Product root read-only` over forge/: 3; `C3-7|C4-8` in refs.json and the board: plan.json 2.
- Glob `factory/**`: `factory/RULES.md`, `factory/data/secret-patterns.yaml`.

## 6. Forks (each with a recommendation)

- **F1** (blocking; plan ruling Г: widening a write place is the Lead's decision). (a) A2's judge reads the project places (drafted, P1-P30): what W-305 asks; cost: new files open under a found place without her word, bounded and shown (section 1). (b) The cards say "inside the write roots (A2)" and a folder under a `product` root is confirmed at the first stop like a tests root, the default place meanwhile; cost: P1 still writes to the default place until she answers, the W-305 failure softened, not removed. Recommended: (a).
- **F3** (blocking for the C4-4 build). (a) exit 0 -> green by the exit code, marked, raw read by the G4.C critic (drafted; A25 already says "else exit code"). (b) the result stays unknown (`not_reached`) until the critic reads; cost: every autotest of an unknown runner is unproven where no G4 critic follows, worse than a free agent. Recommended: (a).
- **F4** (non-blocking; a contradiction with the critic's smallest fix). (a) the door is the person's word at G6.P, the switch or a worktree root (drafted). (b) the critic's door, a linked worktree under `work_root` with no question; cost: A2 opens `work_root` whole, so every product file of the worktree copy would be writable with no guard, and closing that needs a path mapping in the hook (new machinery). Recommended: (a).
- **F5** (the Lead's call). (a) one question for the union, once per missing level and project (drafted, P45-P48): keeps W-314 unscoped; P3 is asked once. (b) W-314 only ("no e2e level at all"), dropping "a level a planned check needs"; cost: a project lacking another level a check needs is not asked. (c) the narrowed trigger only; cost: contradicts the owner's unscoped words, needs her word. Recommended: (a).
- **F6** (contradiction with the plan: "the walk changes no card ids or headings"). (a) change the title text after the id (drafted, P13, P49-P52): refs.py reads only `### <id> `, so refs stays green. (b) keep the titles and say "default" in the bodies only; cost: titles keep contradicting the bodies. Recommended: (a). Another pile: `forge/board/plan.json` keeps the C4-8 title "Экспортировать кейсы и баги в Markdown" -- a finding for the board's owner (the Lead), offered, not drafted.
- **Brief note**: the brief's "a project folder inside the roots is the project's own way" is written in the plan's Решила сама item 1 ("куда класть результат внутри проекта"), not in the kept-hard table; the draft follows both.

## 7. Lead rulings (08.12.2026; decided by the Lead, the owner may cancel)

- F1 (a), F3 (a), F4 (a), F5 (a), F6 (a) as recommended. The board title of C4-8 in `forge/board/plan.json` is the Lead's, changed with this ruling.
