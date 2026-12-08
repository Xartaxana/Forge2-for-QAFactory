# Spec walk phase 5: five unlike projects through the applied factory spec (critic t-9670, 08.12.2026)

Spec state: HEAD `5b7fa9bc9c978d41edfd1fd53e54b645d8b26187`. Plan `forge/specs/20261208-spec-walk-light-plan.md` (Phases row 5 and the five projects after the table); map of changes `forge/specs/recon/20261208-spec-walk-rulings.md`; factory design `forge/specs/reports/factory-design.md` read first (BOOT). One ordinary story per project through the six stages (1 sources, 2 product, 3 plan, 4 tests, 5 reds, 6 report). `kept` marks a row of the plan's kept-hard table: expected, not a finding. Amended-by lines are out of scope (t-9669).

## Verdict lines

- P1 reports and evidence in the project's own folder (W-305): blocker -- F1: a found folder inside the repository is "followed without a question" by C3-5, C3-6, C3-7, C4-8 and refused by A2's hook and X5.
- P2 own bug and case template, case store outside the repository: fit -- every stage has a road; writes to the store wait for the person's permission (kept).
- P3 own levels and severities, no e2e level: fit_with_fixes -- F5 (two triggers of the no-e2e question), F6 (titles), both non-blocking.
- P4 tests beside product code, runner not in the table: blocker -- F2 (the critic's probe refused on the `test_form` path the performer may write) and F3 (exit 0 with `summary: unknown` has no result rule).
- P5 rules file for agents, own branch and MR rules: fit_with_fixes -- F4 (the branch-switch ban has no door and no home but a `project differs:` line), non-blocking.
- class completeness: F1 surface = write places set from a found practice: `docs_place`, `evidence_place`, a found `md` folder of `accept_target`, the A25 replay at `evidence_place` (rides `evidence_place`); `work_root` (person only) and tests roots (G3.P approval) walked, no clash. F2 surface = the invariant "no write under a `product` root": A2 (scoped, correct), A22 (four places unscoped), A27 (two places unscoped), C4-2 (old text amended by A22, fine). Exams and memory not walked (non-goal).
- one road: fit -- no project, runner or language reaches a shared mechanism outside its exits in the walked text; F1 and F2 are two cards contradicting each other on one mechanism, not exclusions.
- factory node: fit_with_fixes -- every walked card carries `project differs:` and `free agent:`; A22's answer ("test and mock places -> the `tests` roots found and approved") is wrong for P4 (F2); C3-5's and C3-7's answers are contradicted by A2 for P1 (F1).
- VARIETY: fit_with_fixes -- an unknown runner keeps raw output, `summary: unknown`, the run counted, the critic judges (frame axis 3), except the silent result on exit 0 (F3).
- tests: n/a -- no diff; the cards' `test:` lines would pin F1 and F2 both ways (C3-6 K11 vs A2 K-rows; A22 K-new) and are fixed with the text.
- DUPLICATION AND CONSISTENCY: F1 (two meanings of "granted roots"), F5 (two wordings of one question), F6 (titles vs bodies).
- CODE QUALITY: n/a -- no code.
- probe: none -- a manual spec walk, no behaviour to mutate.
- failure_class (blockers): recon -- rulings Г and S2 were applied card by card and their twins (A2 vs C3-5 to C4-8; A2 vs A22, A27) were not walked together.

## Tables

P1: reports in `qa/reports/`, screenshots in `qa/evidence/`, both inside the repository; `repositories` at its default (project root, `product`).

| stage | project does | spec words (card: quote) | verdict |
|---|---|---|---|
| 1 | understanding to `qa/reports/` | C3-5: "a documents folder the performer finds inside the roots the person already granted" | refusal (F1) |
| 2 | smoke screenshots to `qa/evidence/` | C3-6 K11 "`qa/` under a `repositories` root -> stored"; A2 "under a `product` root -> allowed only when ... `test_form`" | refusal (F1) |
| 3 | test plan to `qa/reports/` | as stage 1; G3.P stop | refusal (F1); stop kept |
| 4 | manual-pass report and evidence there | C4-4 "stores it under key `evidence_place`"; A2 "unignored product file changed without permission is always an X5 debt" | refusal (F1) |
| 5 | bug in the project's place | C2-5 "the project's bug form and place when it keeps one" | path-exists (place under product root: F1) |
| 6 | report there, nothing outward | C3-7 "a project folder inside the granted roots ... (not outward)" vs frame axis 6 "a place outside the write roots" | refusal (F1) |

P2: bug template `docs/bug-template.md`; cases with their own template in a case manager outside the repository.

| stage | project does | spec words | verdict |
|---|---|---|---|
| 1 | templates and store found | frame 2g ADOPTION: "case store, branch/commit/MR rules, bug and case templates) is an entry with `link`" | path-exists |
| 2 | ordinary smoke | C3-6 `commands`, `stand` | path-exists |
| 3 | searches the store before adding | RULES Refusals and doors: "read through a sufficient authorized route (P5)"; C2-3 "case store -> the project's" | path-exists; account and secret names person-only (kept) |
| 4 | cases in its template | C3-5: "a form the project keeps, found by the performer ... followed without a question" | path-exists |
| 5 | bug in its template | C2-5; G5.3 "steps, expectation + source, fact, evidence, repro present" | path-exists; content kept |
| 6 | cases and bugs to the store | C3-7 "case manager, tracker ...; an outward one still needs X5's permission"; C4-8 a row per item | path-exists; permission, G6.P kept |

P3: levels component / contract / system; severities S1-S4; no e2e level.

| stage | project does | spec words | verdict |
|---|---|---|---|
| 1 | QA norms document found | C3-6 ADOPTION "records each project rule document it finds as an entry" | path-exists |
| 2 | ordinary smoke | G2.1 | path-exists |
| 3 | checks at its levels; a UI flow wants e2e | C3-1 "`level` takes the project's own level word, never refused"; "no e2e -> a question with the reason" | path-exists; question expected (RULES, W-314); F5 |
| 4 | tests at its levels | G3.3 "`rung` (a `levels` row or `other:`" | path-exists |
| 5 | bug with S2 | A35 "a project word outside them -> recorded and exported as is" | path-exists |
| 6 | coverage in its words | C3-5 "Severity words -> the project's"; levels in `level` | path-exists |

P4: tests `a_check.xyz` beside `a.xyz`; runner `xyzrun` with no `runner-forms.yaml` row.

| stage | project does | spec words | verdict |
|---|---|---|---|
| 1 | test norms found | A10 "a found practice about how to work (branch names, commit form, test style) -> followed" | path-exists |
| 2 | smoke by its command | C3-6 `commands` "performer finds, records `found:<how>`" | path-exists |
| 3 | proposes `*_check.xyz` | A2 "the globs the project's own tests show, found by the `plan` performer and approved" (K6) | path-exists; G3.P kept |
| 4 | writes and runs | A2 hook allows; C4-4 "none -> `summary: unknown`, run counted, the critic judges" | path-exists; F3 silent |
| 4 G4.C | probe of `a_check.xyz` | A22 "Written: test and mock files under a `tests` root only" | refusal (F2) |
| 5 | red, exit 1 | C4-4 "exit non-zero with no parse -> `red: unknown cause`" | path-exists |
| 6 | report | G4.5 "`impossible` ... = 'not proven'" | forced (F2: every autotest not proven) |

P5: `AGENTS.md`; branches `qa/<ticket>`, a commit form, an MR template.

| stage | project does | spec words | verdict |
|---|---|---|---|
| 1 | rules file found | C3-6 "a document the host loads itself (CLAUDE.md, AGENTS.md) is linked, not repeated" | path-exists |
| 2-5 | its rules applied | frame 2g ORDER "the person's word > a found practice > the factory default"; X7 outcome row | path-exists |
| any | file says "push to main" or a doc language | C3-6 "a found entry naming a right ... never a permission"; 2g language "the person's word" | kept |
| 6 | commit on `qa/<ticket>`, MR by template | A35 "branches and commits -> the project's rules ..., never a branch switch in a shared tree"; C4-5 `publish_commands`; G6.P | path-exists for the MR (G6.P kept); F4 |

## Findings

F1 -- blocking for code start. C3-5 Where: "a documents folder the performer finds inside the roots the person already granted (`repositories`, `work_root`) is the project's way, followed without a question"; C3-6 K11 and the S2 line of A10 ("`found:<how>` stands for a place inside `repositories` or `work_root`"); C3-7 "a project folder inside the granted roots is recorded as target `md` ... (not outward)"; C4-8 edges the same. Against them: A2 "under a `product` root -> allowed only when the path matches a glob of that root's `test_form` ... else outward", its invariant "a tracked or unignored product file changed without permission is always an X5 debt", and frame axis 6 "a place outside the write roots ... the 2e road and X5". Case P1: `knowledge.py set docs_place --value qa/reports --source found:...` is stored (K11); the understanding written to `qa/reports/` is refused by `outward_write.py` (door "permission row from the person"), or, written through Bash, is an X5 debt at exit; `evidence.py` into `qa/evidence/` the same. The performer was told "no question"; the hook asks. This is the W-305 failure itself. Smallest fix, one meaning of "granted roots": (a) A2's judge reads the live `docs_place`, `evidence_place` and a found `md` folder as write places beside `work_root` (S2's no-question road kept), or (b) the four cards say "inside the write roots (A2)" and a folder under a `product` root is confirmed at the first stop like a tests root, the default place meanwhile. (a) is what W-305 asks; widening a write place is the Lead's decision (plan Г).

F2 -- blocking for code start. A22 Delivers "Written: test and mock files under a `tests` root only"; edges "invariant: no probe writes under a `product` root, in the project or a copy"; keys "a probe path under a `product` root refused"; `project differs:` "the `tests` roots found and approved". A2 (ruling Г) opened `test_form` paths for the tests; A22 was not carried. Case P4: the performer writes `a_check.xyz` (A2 K6); the G4.C step-1 substitution inside it is refused, the ladder ends `impossible`, G4.5 reports every autotest "not proven". The factory's kept gate (P30) is lost for this project shape only. Siblings: A27 says "no factory launch writes under a `product` root" twice; its C4-5 line already carries A2's scoped reading. Smallest fix: A22's four places and A27's two read "under a `tests` root or at a `test_form` path (A2); never product source".

F3 -- blocking for the C4-4 build. C4-4 edges name "exit 0 with failed tests in the summary" and "exit non-zero with no parse -> `red: unknown cause`"; exit 0 with `summary: unknown` has no result rule, while A25 says "else exit code". Case P4: `xyzrun` through `--key test` (off the critic's re-run list, C4-4 two roads), exit 0, output unparsed: the builder chooses green or nothing. Smallest fix, one C4-4 edge: "exit 0, summary unknown -> results by exit code, marked `summary: unknown`; the G4.C critic reads the raw output".

F4 -- non-blocking. A35 `project differs:` "never a branch switch in a shared tree" is the ban's only home and names no door (RULES: every ban names its door). Case P5: the project's rule is "work on `qa/<ticket>`"; the agent cannot switch and does not know whether a linked worktree (outside the project root is outward, A2) is its road. Fix: the ban in A35 Delivers with its door (a linked worktree under `work_root`, or the person's word for a switch).

F5 -- non-blocking. The no-e2e question has two triggers: C3-1 and C2-3 K5 "a project with no level a check needs (no e2e)"; C3-6 ADOPTION and RULES "no e2e level", the owner's W-314 unscoped. P3 is asked under both; a project with no UI only under C3-6. Fix: one wording, the narrowing cited or removed (the Lead's call).

F6 -- non-blocking. Titles against bodies: C3-7 heading and the frame card index "Delivery targets (only `md`...)", C4-8 "`.md` export of cases and bugs"; the bodies make `md` a default and drop the tool. Fix: "default `md`", "delivery contract of cases and bugs".

## Seam and class notes

- C4-2 still holds "(product code or stub)": amended by A22's `amends:` line; not a finding.
- The MR of the test code is not a result kind of frame axis 6 or C3-7 (`writes: [cases, bugs, report]`); the agent still has "any authorized project tool" plus G6.P and A35's branch words: silent, the agent knows, not a finding.
- The rulings' own residue (C3-5 "Small choices closed", C3-6 `p1b` pointer) belongs to the apply fix round, not repeated here.

## Spot-checks (negative claims with their positive controls)

- `docs_place|evidence_place` in A2 and C4-5: 0 and 0; control `work_root` in the same ranges: 5 and 2.
- critic probe scoped to `test_form`: the only hit of `probe.{0,200}test_form` is the host-adapter `probe` in A27; control `test_form.{0,200}glob`: 2 files.
- `shared tree` over all spec parts and RULES: 1 hit (A35); a first grep with a fixed `.{200}` window returned nothing and was rerun with `.{0,200}` (miscalled tool, not absence).
- `worktree` in part 10: 0; control `branch` in part 10: 5.
- C4-4 exit edges: "exit 0 with failed tests" and "exit non-zero with no parse" found; no "exit 0" with "unknown".

## Trail

Read: `forge/BOOT.md`; the plan (Что меняется, kept-hard table, Фазы); the rulings map; factory design (sections up to Что проверить); `factory/RULES.md` (Refusals and doors, Delivery and reporting, Universality, Continuity); frame 1 axes, 2e, 2g, 3; C2-3 to C2-5; C3-1 project differs, stage rows of C3-2, C3-5, C3-6, C3-7; C4-2 probe; C4-4; C4-8; A2; A10 S2 line; A22; A35; A25 project differs; A27 C4-5 line; owner words W-305, W-314, W-353. Commands: `git rev-parse HEAD` -> `5b7fa9bc...`; `grep -c -i` and `grep -o -E` over `forge/specs/2026112*-spec*.md` as in Spot-checks; `python -B forge/tools/refs.py check` (hand-back).
