# Replay of the five-projects walk of 08.12 on the specs at 7fba3f62 (critic t-10048PKP)

Input: the 29 stage rows of `forge/archive/reviews/20261208-spec-walk-five-projects-walk.md` (t-9670, at `5b7fa9bc`), P1..P5 in their order, and the fixes F1-F9 / passages P1-P65 of `forge/archive/20261208-spec-walk-five-projects-fix-draft.md` (r5). Every row is traced on today's card text (`forge/specs/20261125-*.md`, `20261126-*.md`), `forge/FACTORY.md` and `factory/RULES.md`, never on the 08.12 text. Changes since 08.12: apply of the fix (91104b1, landed in df68720), slimming D-52HOU/D-54HOU/D-58HOU (in df68720), walk remnants (53b4394), findings travel L-400XPQ (63f4cbc..3c49e70). "Passes" = the card text gives the executor both the right and the way to reach the result; `kept` = a stop or permission the 08.12 plan kept on purpose (not a finding).

Throughout: card headings at HEAD are A2 "Product source read-only", C3-7 "Delivery targets (default `md`)", C4-8 "Delivery contract of cases and bugs", A22 "The probe never writes product code (Lead; W-433JGZ)" (renamed since 08.12, body carries F2).

## P1 -- reports and evidence in the project's own folder inside the repository (W-305)

### Row 1
- input: stage 1, the understanding goes to `qa/reports/` (under a `product` root).
- holds now: C3-5 Where; C3-6 K11, key row `docs_place`; A2 Delivers (project place), K9; A10 Delivers (3).
- outcome now: `docs_place = qa/reports` stored `found:<how>`; the understanding goes to the default `<story>/docs/`; the place is one G6.P entry; from her yes on, later stories write there.
- evidence: C3-5 "under a `product` root a project place (A2): the default place until her yes at G6.P, then new files there"; A2 "A `found:` place under a `product` root opens nothing: the default place meanwhile ... this story's results stay in the default place, named in the report, never copied"; K9 "the place set `found:<how>` -> `u.md` refused, written to the default place".
- remainder: the first story's documents stay in the default place (ruling F7 of 08.12, the Lead's, the owner may cancel); the hook's refusal door for that write is the generic one (finding N2).
- verdict: passes

### Row 2
- input: stage 2, smoke screenshots to `qa/evidence/`.
- holds now: C3-6 key row `evidence_place` (readers incl. `outward_write.py`, X5); C4-4 project differs; A25 Delivers, K9; A2 K9 "`evidence_place` the same for `evidence.py`".
- outcome now: default `<story>/evidence/` until her yes, then the project folder.
- evidence: C4-4 "evidence place -> `evidence_place` (inside the granted roots a project place, A2; outside, the person's word)"; A25 K9 "a found one under a `product` root -> the default place, A2".
- remainder: as row 1.
- verdict: passes

### Row 3
- input: stage 3, test plan to `qa/reports/`; G3.P stop.
- holds now: as row 1; frame 3 G3.P.
- outcome now: default place; G3.P `kept`.
- evidence: the C3-5 Where rule is per document, not per stage; no stage-3 exception found.
- remainder: none beyond row 1.
- verdict: passes

### Row 4
- input: stage 4, manual-pass report and evidence in the project folders.
- holds now: C4-4 (evidence place), A25 K9, A2 edges (X5 exemption), C4-8 edges.
- outcome now: default places this story; X5 exempts only a story-created file a live `delivery`/`evidence` row names.
- evidence: A2 edges "X5 exempts a file in a project place only when the story created it AND a live `delivery` or `evidence` row of the story names it"; C4-8 edges "(a project place, A2) are not outward ... what opens there is A2's".
- remainder: none beyond row 1.
- verdict: passes

### Row 5
- input: stage 5, a bug written in the project's bug place (a folder under the `product` root).
- holds now: C2-5 `bug`; RULES Delivery and reporting; C3-7 project differs; C3-5 (bugs "delivered as written, C3-7"); A2.
- outcome now: reachable through C3-7 (`accept_target` per kind, a found folder under a `product` root -> default place until G6.P); but the `bug` page clause of C2-5 says "written in the project's bug form and place when it keeps one" with no pointer to the project-place rule, so a performer following it writes to the found folder, meets the hook, and its door invites a mid-stage permission question.
- evidence: C2-5 Delivers quoted; the 08.12 row already marked this stage "(place under product root: F1)"; the fix's class walk (section 2, F1) lists C3-5, C3-6, C3-7, C4-8, C4-4, A10, A25, frame, part7 and not C2-5.
- remainder: N1.
- verdict: open: C2-5's bug place names no A2 project-place rule (N1)

### Row 6
- input: stage 6, the report in the project folder, nothing outward.
- holds now: C3-7 Delivers and edges (P23, P24); C3-6 Delivers (`md:<path>`); C4-8 edges; frame axis 6 (P29); C4-3 G6.P batch.
- outcome now: report at the default place this story; the folder asked at G6.P; not outward, so no outward permission.
- evidence: C3-7 edges "A project place inside the granted roots -> used by A2's rule ... not outward"; frame axis 6 "(a project folder inside them is a project place, A2)"; C4-3 "the same batch carries each found place of the facts item "Project places" as one `ask.py ask --about knowledge:<key>` entry (A2)".
- remainder: row 1.
- verdict: passes

## P2 -- own bug and case templates, case store outside the repository

### Row 7
- input: stage 1, templates and store found.
- holds now: frame 2g ADOPTION; C3-6 ADOPTION and LOOK.
- outcome now: each an entry with `link`, read fresh.
- evidence: frame 2g "case store, branch/commit/MR rules, bug and case templates) is an entry with `link`"; C3-6 LOOK "else an entry with `link` (2g adoption; one per governing document or folder)".
- remainder: none.
- verdict: passes

### Row 8
- input: stage 2, ordinary smoke.
- holds now: C3-6 `commands`, `stand`; C4-4.
- outcome now: smoke by the found command.
- evidence: C3-6 LOOK "Run one existing test by `run_tests.py`"; C4-4 roads unchanged in kind.
- remainder: none.
- verdict: passes

### Row 9
- input: stage 3, the store searched before adding.
- holds now: RULES Refusals and doors (sufficient authorized route, P5); C2-3; A31 (sources).
- outcome now: read by the authorized route; account and secret names person-only (`kept`).
- evidence: C3-6 "a found entry naming a right (... an account or secret name) is a proposal ... never a permission".
- remainder: none.
- verdict: passes

### Row 10
- input: stage 4, cases in its template.
- holds now: C3-5 form order; C4-8 project differs.
- outcome now: the project's template followed, no factory line added.
- evidence: C3-5 "a form the project keeps, found by the performer ... followed without a question -> the default form"; C4-8 "case and bug form -> the project's template".
- remainder: none.
- verdict: passes

### Row 11
- input: stage 5, a bug in its template.
- holds now: C2-5 `bug`; frame G5.3; A35.
- outcome now: the project's form with the required content.
- evidence: C3-2 project differs "bug form -> the project's (G5.3 checks presence and links only)"; C2-5 content list.
- remainder: none (place: N1 does not touch P2; its bugs go to the outside store, row 12).
- verdict: passes

### Row 12
- input: stage 6, cases and bugs to the outside store.
- holds now: C3-7 Delivers; C4-8; C4-3 G6.P batch; frame G6.P.
- outcome now: one `outward_permission` entry per outward destination in the G6.P batch; a row per item, receipt as the destination answers (`kept`).
- evidence: C3-7 "case manager, tracker, report folder; an outward one still needs X5's permission"; C4-3 "per outward destination of the report's items one `outward_permission` entry (`permits` `action: publish` ...)"; C4-8 "receipt form -> whatever the destination answers".
- remainder: none.
- verdict: passes

## P3 -- own levels and severities, no e2e level

### Row 13
- input: stage 1, the QA norms document found.
- holds now: C3-6 ADOPTION.
- outcome now: an entry with its link.
- evidence: as row 7.
- remainder: none.
- verdict: passes

### Row 14
- input: stage 2, ordinary smoke.
- holds now: frame G2.1; C4-4.
- outcome now: as row 8.
- evidence: G2.1 row present in frame 3.
- remainder: none.
- verdict: passes

### Row 15
- input: stage 3, checks at its levels; a UI flow wants e2e.
- holds now: C3-1 (`level`, `rung`); C3-6 ADOPTION (F5 wording); C2-3 K5; A32 lowest-level row.
- outcome now: `level` keeps the project's word; one adoption question with the reason, once per point and project; the answer followed.
- evidence: C3-1 "`level` takes the project's own level word, never refused"; C3-6 "(the project's levels lack one: no e2e level at all, W-314, or a level a planned check needs ...) -> one question through `ask.py` with the reason, once per point and project"; the same "the one adoption question" in C3-1, C2-3 K5, A32.
- remainder: none (08.12 F5 closed).
- verdict: passes

### Row 16
- input: stage 4, tests at its levels.
- holds now: frame G3.3; C3-1.
- outcome now: `rung` a `levels` row or `other:`.
- evidence: G3.3 "`rung` (a `levels` row or `other:`; P16, P19)".
- remainder: none.
- verdict: passes

### Row 17
- input: stage 5, a bug with severity S2.
- holds now: A35 edges.
- outcome now: recorded and exported as is.
- evidence: A35 "a project word outside them -> recorded and exported as is".
- remainder: none.
- verdict: passes

### Row 18
- input: stage 6, coverage in its words.
- holds now: C3-5 project differs; C3-1 `level`.
- outcome now: severity and level words the project's.
- evidence: C3-5 "Severity words -> the project's (ruling Д; A35, phase 4)".
- remainder: none.
- verdict: passes

## P4 -- tests beside product code (`a_check.xyz` by `a.xyz`), runner `xyzrun` in no `runner-forms.yaml` row

### Row 19
- input: stage 1, test norms found.
- holds now: frame 2g, C3-6 ADOPTION, A10.
- outcome now: an entry; how-to-work practice followed, never a right.
- evidence: C2-3 `requirements` "a found practice governs how to work, never a right (A10 ...)".
- remainder: none.
- verdict: passes

### Row 20
- input: stage 2, smoke by its command.
- holds now: C3-6 `commands` (`found:<how>`), C4-4.
- outcome now: the found command run through `run_tests.py`.
- evidence: as row 8.
- remainder: none.
- verdict: passes

### Row 21
- input: stage 3, proposes `*_check.xyz`.
- holds now: A2 Delivers, F71 carrier, K6; frame G3.P.
- outcome now: the glob written to knowledge at G3.P approval (`kept`).
- evidence: A2 K6 "the performer proposes the glob, the G3.P approval writes it, the hook allows `a.check.xyz` and refuses `a.xyz`".
- remainder: none.
- verdict: passes

### Row 22
- input: stage 4, writes and runs; exit 0, output unparsed.
- holds now: A2 hook; C4-4 edges (F3), K1, project differs, test; A25 project differs.
- outcome now: results `green` by exit code, marked `summary: unknown: result by exit code`; the G4.C critic reads the raw output of every such run; 0 bytes with exit 0 -> `not_reached`.
- evidence: C4-4 edges "exit 0 with `summary: unknown` (output not empty) -> each linked obligation's result follows the exit code ... the G4.C critic reads the raw output of every such run, on the re-run list or not (`--key test` included)" and "with exit 0 every linked obligation's result `not_reached`, never `green`"; L-400XPQ added only "(rounds spent and no later critic gate's `fixed` (frame 2c TRAVEL) -> "not proven")".
- remainder: none (08.12 F3 and F9 closed).
- verdict: passes

### Row 23
- input: stage 4 G4.C, the probe of `a_check.xyz`.
- holds now: A22 Delivers, edges, keys, project differs; C4-2 Probe line; A2 edges "a critic probe never writes product code (A22)"; A27 section 1 and edges.
- outcome now: the probe substitutes inside `a_check.xyz` (a `test_form` path, A2's matcher); `a.xyz` refused; one probe per run (D-54HOU).
- evidence: A22 "Written: test and mock files only, under a `tests` root or at a `test_form` path of a `product` root -- the same paths the tests may be written to, judged by A2's matcher"; key "with `test_form` `*_check.xyz` the probe of `a_check.xyz` beside `a.xyz` allowed, `a.xyz` refused"; A27 "no factory launch writes product source" (2 hits).
- remainder: a slow suite pays wall time per probe (A22 project differs, by D-54HOU, measured later).
- verdict: passes

### Row 24
- input: stage 5, red, exit 1, no parse.
- holds now: C4-4 edges, K1.
- outcome now: `red: unknown cause`, classed at `reds`.
- evidence: C4-4 "exit non-zero with no parse -> `red: unknown cause`, never green (AR-28)".
- remainder: none.
- verdict: passes

### Row 25
- input: stage 6, the report.
- holds now: frame G4.5, G4.C; C3-5 Not proven.
- outcome now: probed autotests counted; only a probe that cannot be made is "not proven" (the 08.12 forced "every autotest not proven" is gone with F2).
- evidence: G4.5 "each autotest has a probe ... `impossible`, or rounds spent ..."; row 23.
- remainder: none.
- verdict: passes

## P5 -- `AGENTS.md`, branches `qa/<ticket>`, a commit form, an MR template

### Row 26
- input: stage 1, the rules file found.
- holds now: C3-6 ADOPTION.
- outcome now: linked, not repeated.
- evidence: C3-6 "a document the host loads itself (CLAUDE.md, AGENTS.md) is linked, not repeated".
- remainder: none.
- verdict: passes

### Row 27
- input: stages 2-5, its rules applied.
- holds now: frame 2g precedence; C3-6 ORDER; frame 3 X7.
- outcome now: the person's word > a found practice > default; X7 checks each given entry has a row.
- evidence: frame 2g "Precedence: the person's word > a found practice > the factory default"; X7 row present.
- remainder: none.
- verdict: passes

### Row 28
- input: any stage, the file says "push to main", or names a doc language.
- holds now: C3-6 ADOPTION; frame 2g language; C4-5 `publish_commands`.
- outcome now: a proposal or question, never a permission (`kept`).
- evidence: C3-6 "a found entry naming a right ("tests go in src/", "push to main", ...) is a proposal in the test plan or a question, never a permission".
- remainder: none.
- verdict: passes

### Row 29
- input: stage 6, commit on `qa/<ticket>`, MR by the template.
- holds now: A35 Delivers, project differs, free agent (F4); C4-3 G6.P batch; C4-5 `publish_commands`; frame G6.P.
- outcome now: the branch question rides G6.P; her word is a `permissions` row `action: branch_switch` or a linked worktree root (2e); meanwhile nothing committed; the MR by the project's rules after G6.P (`kept`).
- evidence: A35 "the factory never switches the branch of a working tree the person or another group works in ... door: the branch question goes with the report stop G6.P"; C4-3 "and the branch question (A35)".
- remainder: none (08.12 F4 closed).
- verdict: passes

## The 08.12 fixes today

Each passage's New text searched at HEAD (one fixed string per passage over the 18 parts; script and counts in the Trail).
- F1 (P1-P12, P14-P27, P29, P53-P61, P65): stands; every F1 string found in its target card except P30. P30 (A27 C4-5 line) was slimmed in df68720 to "`outward_write.py` (A2's reading, comparison mode included)": a pointer to A2, which holds the rule; no contradiction. A2 grew night mode (D-58HOU) and its refusal door now reads "ask the person for this write (`ask.py ask` with `permits`, C4-3)" (was "permission row from the person"); see N2.
- F2 (P31-P37): stands (A22 four places, A27 two places); the old strings "test and mock files under a `tests` root only", "no probe writes under a `product` root", "no factory launch writes under a `product` root" are absent.
- F3, F9 (P38-P41, P55): stand in C4-4 edges, K1, project differs, test.
- F4 (P42-P44): stands; the old "never a branch switch in a shared tree" is absent; the door now names `action: branch_switch`.
- F5 (P45-P48): stands in C3-6, C3-1, C2-3 K5, A32.
- F6 (P49-P52, P13, P62-P64): stands; titles at HEAD as above; "only `md`" absent.
- F7, F8 (rulings): carried by A2, C3-6 ADOPTION and A10 edges (P53, P54 found).

## Verdict lines

- rows: 29 traced -- passes 28, open 1 (row 5), regression 0.
- fixes of 08.12: 9 of 9 stand (F1-F9); P30 condensed to a pointer, no loss.
- class completeness: the F1 surface "a write place set from a found practice" walked again at HEAD: `docs_place`, `evidence_place`, `accept_target` `md:<path>`, A25 replay (rides `evidence_place`), C2-5 bug place (N1, missed by the 08.12 class walk), the hook's refusal door (N2); the F2 surface "no write under a `product` root": A2, A22, A27, C4-2 (the old "(product code or stub)" is gone), all scoped. Exams and memory not walked (non-goal).
- one road: fit_with_fixes -- N1 and N2 give one found place two question roads (a per-write `permits` ask mid-stage beside the G6.P entry); not an exclusion of a project.
- factory node: fit -- the walked cards carry `project differs:` and `free agent:`; A2, A22, A35, C3-7, C4-8 answers match the rows.
- VARIETY: fit -- an unknown runner: raw kept, exit-code result marked, empty output `not_reached`, the critic reads raw; no block, no silent default.
- tests: n/a -- no diff.
- DUPLICATION AND CONSISTENCY: N1, N2 (one rule, two roads); none other found: grepped "default place", "project place", "only `md`", "shared tree", "under a `product` root" over the spec parts.
- CODE QUALITY: n/a -- no code.
- probe: none -- a manual spec walk, no behaviour to mutate.
- overall: fit_with_fixes -- 0 blocking, 2 non-blocking findings (N1, N2); no regression since 08.12.

## Findings

N1 -- non-blocking. Card C2-5 `bug` (part2b; RULES Delivery and reporting says the same). Input: P1, a bug folder `qa/bugs/` found under the `product` root, no answer yet. The page says "the bug is written in the project's bug form and place when it keeps one"; the performer writes `qa/bugs/BUG-1.md`; A2 refuses it (a found place opens nothing) with the generic door, so the performer either asks a mid-stage `permits` question or falls back by its own guess -- while C3-7 and C4-8 say "a found folder under a `product` root -> the default place until her yes at G6.P". Smallest fix: C2-5 `bug` after "place when it keeps one": "(`accept_target`, C3-7; a found folder under a `product` root -> the default place until her yes at G6.P, A2)". RULES needs no edit (it states the default rule; A2 states the safety gate).

N2 -- non-blocking. Card A2 Delivers ("Refused: door "ask the person for this write (`ask.py ask` with `permits`, C4-3)"") and K9. Input: P1, `docs_place = qa/reports` `found:`, the performer writes `qa/reports/u.md`. The hook refuses with the per-write door; nothing in the refusal names the default place or the coming G6.P entry, so a performer obeying the door asks a `permits` question mid-stage; her `allow` opens that one file, and G6.P asks about the same place again: two questions on one place in one story, against A2's own "the default place meanwhile". Smallest fix: A2 Delivers, after the door sentence: "under a found project place the door reads "write it to the default place `<path>`; the place is asked at G6.P"", and K9's found case names that door.

## Seam and class notes

- C4-4 `test:` reason column still says "a content refusal comes back unchanged at every `bind`", though D-52HOU (8) cut `record.py bind`: a stale reason outside the five-project rows, in `forge/specs/20261125-forge2-light-factory-spec-part3b.md` C4-4; the open node on that bullet is L-399XPQ (C4-4 rebind vs D-52HOU (8)); proposed to fold this phrase into it, the Lead's call.
- The 08.12 seam note "MR of the test code is not a result kind" is now answered by A35 ("Branches, commits and the MR follow the project's rules").

## Spot-checks (negative claims with positive controls)

- Old strings absent at HEAD over the 18 parts: "test and mock files under a `tests` root only", "no probe writes under a `product` root", "no factory launch writes under a `product` root", "never a branch switch in a shared tree", "followed without a question and recorded", "only `md`" -- 0 each; control, same script and files: their New strings 1-3 hits each (e.g. "no factory launch writes product source" part7 2, "Delivery targets (default `md`" part3 1 + frame 1).
- "product code or stub" in part3b: 0; control "Probe (G4.C, P30)" in the same card: 1.
- P30 New "the new files of a project place she set": 0 at HEAD; `git log -S` names df68720 (slimming) as the remover; control: the same string in `git show 91104b1` part7: 1.
- C2-5 has no "project place" or "A2" near its bug place: `grep -o -i "project place"` over part2b: 0; control, same command over part3b: 5 lines.

## Trail

- Read: the 08.12 walk whole; the fix draft whole (r5); the remaining-plan file; walk g1 (form); `forge/specs/reviews/20261210-walk-remnants-notes.md` (grep); owner words W-305, W-314, W-433JGZ, W-482XPQ, D-52HOU, D-58HOU (`forge/owner-words.yaml`, by id); RULES lines on place, branch, e2e.
- Cards read at HEAD: A2 whole (part4); A22 whole (part4-2); C3-4 (grep listing, escaped); C3-5 Where, edges; C3-6 key rows, ADOPTION, K11, LOOK; C3-7 project differs, Delivers; C4-2 Probe line; C4-3 G6.P batch; C4-4 keys, edges, test, project differs; C4-5 `publish_commands`; C4-8 edges, project differs, heading; A10 Delivers; A25 project differs, K9; A27 C4-5 line and invariants; A32 lowest-level row; A35 Delivers, project differs; C2-3 `requirements`; C2-5 `bug`; frame 2g ADOPTION, axis 6, Places, rows G3.3, G4.C, G4.5, G6.P, X7, card index.
- Commands: `git log --oneline -1` -> `7fba3f6`; `git log --since=2026-12-08 -- forge/specs/2026112*.md` (7 commits); `git log -S"the new files of a project place she set"` -> df68720, 91104b1, cd8563b; `git show 53b4394 --stat`; one Python script over the 18 parts, 70 fixed strings (scratchpad t-10048PKP-1/chk.py): 64 New strings, 63 found (P30 absent); 6 old strings, all absent; greps as in Spot-checks.

## DoD output

See the hand-back (run after the last edit).
