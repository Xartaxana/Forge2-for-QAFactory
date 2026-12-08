# Review t-9589: plan of the spec walk (L-114, L-113), plan gate

Plan: `forge/specs/20261208-spec-walk-light-plan.md` at 803642b. HEAD is now 674a650 with no diff under `forge/specs`, `factory`. origin/main 4b12a8e is an ancestor and has no diff in the spec parts, RULES or PRINCIPLES.

## Verdict lines
- plan: blocker -- 6 blocking findings (F1-F6). failure_class: capability (F5: recon)
- ruling А (forms): blocker -- F2; F7
- ruling Б (knowledge): fit_with_fixes -- F11
- ruling В (adoption): fit -- matches RULES "Every form ... is a default" and P31; the never-extends-rights clause keeps L-120's boundary
- ruling Г (test place, person-only keys): blocker -- F3 (language)
- ruling Д (vocabularies): fit_with_fixes -- F12
- ruling Е (runs, evidence): blocker -- F1
- ruling Ж (no-human modes): blocker -- F4
- ruling З and tools table: blocker on the evidence.py row (F1); the other 21 rows fit (t-9587; big plan 1в rule 4)
- ruling И (internal): blocker -- F6
- kept-fixed "six stages and order": fit_with_fixes -- F10
- kept-fixed "stops for the person": fit -- P13 still passes. Removing a stop is Q3, left to the owner
- kept-fixed "gates; the person never sees a document the critic has not seen": fit -- frame 2c ORDER invariant, AR-19
- kept-fixed "nothing outward / outside roots without permission; secrets": fit -- 2e OUTWARD, AR-15, P5, P8
- kept-fixed "story record and its sections": fit -- AR-13, AR-14, P27
- kept-fixed "time, token and turn ceilings per launch": fit -- matches RULES "Writing factory code" (ceilings protect each launch, a project's own texts stand outside the start-load sum)
- kept-fixed table as a whole: fit_with_fixes -- F2 (content invariants P21, P18, P9 are missing from it)
- phases: fit_with_fixes -- F8, F13
- facts table: fit_with_fixes -- F9 (rows 1, 2, 3, 6, 8, 9 reproduce; row 7 miscounts; two claims elsewhere have no carrier)
- skill self-check: fit_with_fixes -- items "invariants named" (F7) and "every phase gives something" (F8) fail; the other 11 items pass
- class completeness: F5 names two classes no ruling covers. Walked: the four inventories sampled (16 rows below) and the amended-by map for C3-1 and C3-5
- one road (Q12): fit -- one document, one knowledge writer, one adoption road for every project. No language or project is excluded. Following the project's form is P31's "not a second path"
- factory node (project differs / free agent): fit_with_fixes -- F14
- VARIETY (Q10): blocker -- F2 (code reads a project-form document: on an unknown form it either blocks or passes). Axis 10 is F3
- architecture (AR-n): fit_with_fixes -- F7
- duplication and consistency: none found. Ruling Б's code-read table should be the existing `knowledge-keys.yaml` (frame 2g), not a second one; the plan's wording allows that
- tests (Q5): n/a -- plan gate, no test rows
- probe: none -- plan gate, no new behaviour

## Findings

**F1 (blocks). Е and the evidence.py row contradict P26, AR-7 and C4-5.** The plan (lines 71 and 93) counts "evidence the agent got itself" if it opens and is bound. Line 71 also has the performer write a run's outcome while code only checks that the evidence opens. Three carriers say otherwise:
- P26: "each step is executed by a factory tool that itself records the evidence".
- Frame AR-7: "manual 'passed' evidence is tool-recorded (P26), else reason 'executed by agent, no evidence'"; the broken sign is "agent-written proof".
- t-9212 C4-5: "agent-supplied evidence is not counted as evidence".

Scenario: a manual pass on a screenshot made outside the recorder opens, is bound, and passes. Fix: limit Е to a project tool's run (AR-7 `obtained_by` already allows that). Keep manual-pass evidence tool-recorded, else the named reason. The outcome of a run is checked against its evidence by the critic (G4.C), not by an open-and-bound check. Otherwise put it to the owner as a mismatch with P26.

**F2 (blocks). А's third gate check has no subject and breaks on an unknown form.** Line 61: "the gate checks ... the numbers and links agree with the record". For a document in the project's form, code can do this only by parsing that form, which is a parser per form (RULES "Closed variety lives in data"). Otherwise, on an unknown form it blocks or passes (RULES "Open variety ...", AR-27). Scenario: the project's report is a table with its own column names. Code finds no numbers and refuses, which is worse than a free agent. Or it passes on silence. P21 also needs code to match "Left with you" against the ledger, and this becomes impossible when the section has the project's name or no name. Fix: say who checks. Code supplies the numbers, links and unverified list, and the critic judges agreement (P27, AR-29). Add to the kept-fixed table the CONTENT that holds whatever the form: the three outcomes and the "left with you" items (P21), no money in files (P18), no internal names (P9), before/now highlighted (P20).

**F3 (blocks). Г and axis 10 take document language "also from what is found".** That contradicts the owner's word of 25.11 (big plan section 1в, rule 4): "язык репозитория меняется только прямым словом человека". The C3-6 `doc_language` row with `source_must_be: person` (A6) carries it. Skill hard rule 5: a practice that contradicts her word is a mismatch question, not adopted. Fix: drop the language clause from Г (line 67) and axis 10 (line 143), or move it to the questions.

**F4 (blocks). Ж and decided-myself 4 have no limits and no carrier for night.** The frame forbids in `mode: comparison|night`: `passes` and outward permission rows (2a `record.py`), root additions "whoever answers" (2e), and "a pass in a comparison run" (P13 broken sign). Ж (line 73) makes the operator file "the door" with no such limit. A designer applying it can let an operator answer pass a gate. The claim that the measuring-run rule already has an operator answers file (line 54) has no carrier. C0-5 (part 2) says the operator "answers stop questions only, from `answers/`", for comparison only. Nothing is shown for night. Fix: Ж states that the operator file answers stop questions only and never carries passes, permissions or roots. For night, name a carrier or move it to the questions.

**F5 (blocks; recon). Two row classes have no ruling.**
- (a) Process thresholds that hit a project or a person: t-9214 A28 (a) `follow_up_max` 2 (the third question is refused); t-9213 A26 OLD LIMITS (three reruns before `flaky`, value 3, "e"); t-9214 A34 L12 `fix_rounds_max` 2 (refused into `to_report`). C3-2 `parallel_max` 2 and A25 `replay_rewrites_max` are the same kind. The kept-fixed table covers only per-launch ceilings. A project with its own flaky-retry policy gets no answer.
- (b) Limits and encodings on the project's own content: t-9214 A28 (c) non-UTF-8 person words are refused; t-9213 A25 K8 (262144 bytes, non-UTF-8 script refused); t-9213 summary item 5 ("size limits on the project's content"). RULES lists "a limit on the project's content" as a default. Ruling А removes only the document caps.

Fix: a ruling for each class.

**F6 (blocks). И closes rows that a test project of phase 5 needs open.** The script counts a row as internal on its first token, so t-9211 "Frame 2a record path ... | I (the evidence folder is O/I) | (c)" becomes "оставлено: внутреннее". The `work_root` `.light-factory` row (I, e) does the same. Phase 5 project 1 is "reports and evidence in the project's own folder (W-305)". Fix (line 102): И excludes rows whose class cell names O or R, and every row about a place where a person looks. Those go to А.

**F7. Touched invariants are not named.** The skill self-check item and step 6 require it. Line 148 names only P2, P31 and the Universality section. The rulings touch:
- AR-7 and P26 (Е)
- AR-8 (context with "may fetch more", З)
- AR-27, AR-28 and P21 (А)
- AR-29 and P27 (А, Е)
- AR-1 and AR-3 (Б, Д)
- P8 and P13 (Ж, Q3)
- 2d (the closed five documents and budgets)

Fix: one line each, with how it is kept or that it changes.

**F8. Phase 3 gives nothing on its own.** Line 124 has "—", which fails the skill self-check "every phase gives something on its own".

**F9. Facts.**
- Row 7 says "10 files" but lists 12, and the dispatch names 12. The grep gives 11 part files with factory cards plus the frame.
- Row 2's split sums to 258 of 259. One visible row in t-9213 has a differs of "?", and success count 1 ("153 -> 0") never counts it.
- Line 75 says "already decided by the owner: the document builder shrinks to А". The owner's helper list (big plan section 1в, rule 4) has no document builder, and no W- record is cited.
- Row 1 concludes the inventory is not stale. But 5635ba7 (12:37Z, inside the window) changed RULES "Writing factory code", so t-9214's start-load row ("the project's CLAUDE.md IS counted") is now false. Mark t-9214's RULES rows as superseded.

**F10.** The kept-fixed "six stages" row cites only position 1. RULES lists "an order of steps" among the defaults. Contradiction 3 says the unclear part goes to "question 3", but question 3 asks about stops. Fix: cite P31 ("the factory's stages describe it"), and either ask the owner about the RULES clause or record the reading as the Lead's.

**F11.** Б's list of code-read keys (line 63) leaves out keys of 2g that code reads today: who answers (axis 9), raise permission (hooks), accept target (C3-7). Fix: derive the table from each key's readers (RULES "Every field read has a producer"), not from a list.

**F12.** Д (line 69) lets the project's level vocabulary replace the default and says nothing about P16/P19 or testing logic. Fix: the role maps the project's levels onto the pyramid rungs. A vocabulary that lacks a level is asked, as В says. Point Д at В.

**F13.** C3-5 is amended by A2-A35 (amended-by map), and those entries live in the files of phases 2-4. Phases are cut by file (decided-myself 7), yet line 150 says "change together". Fix: name the owner of each amends entry (the phase of its file), and have phase 1 hand that list to phases 2-4.

**F14.** Success 3 asks for the two answers only "in each touched card". RULES "Every factory node answers two questions" covers every card, untouched ones too (A18, A23 then carry `n/a`). The RULES "Delivery and reporting" line on "a bug file under the story's `bugs/`" fixes a place, and no phase covers it.

**F15.** Decided-myself 6 writes a column into the four recon files, whose headers say "Scout's final message, verbatim", in two table formats. Fix: a sibling file keyed by row, or a header naming the added column.

## Seam and class notes
Readers: `forge/board/plan.json` and `forge/refs.json`. The answer is "names unchanged: ids and headings kept, refs check green", which is accepted. Base 803642b is origin/main: no, but origin/main is an ancestor with no diff in the touched files. Open questions 1-3 are left to the owner.

## Spot-checks: 16 rows mapped
- t-9211 2d templates (O, e): А
- t-9211 2f journal (I): И
- t-9211 G5.1 red cause (P, b): Д, internal with a free word
- t-9211 axis 6 `md` (O, d): А
- t-9211 C2-3 levels (P, e): Д
- t-9211 C3-1 paths (R, a): Г, AR-4
- t-9211 C3-2 context over window: З, context row
- t-9211 C3-4 world.py, no VCS: З, world row
- t-9211 C3-5 budgets (O, b): А
- t-9211 C3-6 closed list: Б
- t-9211 record path, evidence O/I: И, wrongly (F6)
- t-9212 C4-5 agent evidence: Е, which contradicts it (F1)
- t-9212 C4-4 `--obtained-by` (R, d): Е, fit
- t-9213 A26 flaky 3: none (F5)
- t-9214 A28 (b) comparison, no passes: Ж, fit
- t-9214 A28 (c) UTF-8: none (F5)

## Trail
- Read whole: the plan, the idea-goal SKILL, PRINCIPLES. Read: RULES lines 40-103 and 71-72; frame section 1 and 2a-2g; big plan section 1в (rules 1-5).
- `python -B measure/runs/20261208-spec-walk/inventory_count.py` -> `total {'rows': 332, 'non_I': 259, 'non_I_a': 47, 'non_I_c': 9, 'non_I_e': 97, 'non_I_b': 55, 'non_I_d': 50}`; t-9213 non-I `'?': 1`.
- `git log --since=2026-12-02T12:00Z --numstat` over the parts, RULES and PRINCIPLES -> parts 0; RULES +10 -6; PRINCIPLES +6 -6. `git log -L71,71:factory/RULES.md` -> 5635ba7.
- `grep -il "project differs:"` over the 18 parts -> 0 (control `Delivers:` -> 17). `grep -ic Delivers part3` -> 9.
- `ls factory factory/data` -> `RULES.md`, `data/secret-patterns.yaml`.
- Heading grep `^### (C|A)` -> 12 files, with part 2 holding C0/C1.
- Tool path grep -> 19 names, x.py being a fixture (t-9587) -> 18.
- Report head line read.
- `dispatch.py context --owns` on the frame and part 3 -> readers plan.json, refs.json.
- Greps of the inventories for UTF, `_max`, A36; amended-by map for C3-1 and C3-5; part 2 C0-5 operator line.
