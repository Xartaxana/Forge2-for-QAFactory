# TC-1b draft: the G4.C judgment of the group's cases and autotests -- conformance to the approved checklist and the quality of both -- designer t-9831JGZ (08.12.2026), r0

Lead rulings and measurement (08.12.2026): F-TCB1-F-TCB4 (a), seams S1-S6 taken by TC-1a (seams brief R6, R7). Measured by the Lead: 30242 B by wc -c; 17 Olds, each found once in `forge/specs/2026112*-spec*.md`; refs green.

## Revision r2: verdict t-9836JGZ N4, N5

- N4 -> J4's K10 and J5's test line add "a file changed after its row -> the line `case <id> changed after its row`" -> section 2.
- N5 -> J6's tail, J10 and J13's L23 point to frame 2a case `form` and C3-2 instead of draft labels; section 6's substitution line says so -> sections 2, 6. Olds unchanged (17); other sections byte-identical.

## Revision r1 -- Fix round r1 (designer t-9831JGZ, verdict forge/specs/reviews/20261208-tc1-review.md, seams R11, R13)

- G1 -> the document branch no producer makes dropped: J3 adds only "each case file read at its `path` (AR-8)"; J4's K10 and J5's test name the case file the same way; section 3's K10 test row loses "or a document ... `doc_sha256`"; E10 and E13 removed (ids not reused); S2 loses "if a document leave, D1 at G4 applies"; section 6's substitution lists the passages that hold each placeholder (J3, J5 hold none) -> sections 2, 3, 5, 6.
- G2 -> L23 reads "each requirement its checks link observed by a Then" -> section 2 (J13).
- R11 -> J3, J4, J5 and the K10 test row: the case file's bytes compared by code to its `cases` row's `sha256` at G4.C's context (data, equality; owner: code, `critic.py`); producer and mismatch outcome named as seam S7 -> sections 2, 3, 5.
- Olds: unchanged (17, none edited); Lead rulings line, section 1, sections 4, 7, 8 byte-identical.

## Head

Node TC-1 (L-184JGZ, P1), part b, zone of the seams brief forge/specs/20261208-tc1-seams.md (Ownership, TC-1b). Owner words: W-412JGZ (autotest quality at the critic: the framework's methods and structures used correctly, merge or parametrise, assert choice and type; who checks that every requirement is covered and every step reachable), W-413JGZ (option (a): G4.C, no new gate), W-415JGZ (the flow: the critic checks cases and autotests against the approved test plan and the quality of both). Lead rulings R1-R5 followed. Supersedes the judgment half of forge/specs/20261208-tq1-test-quality-draft.md (TQ-1); its flow half is TC-1a's.

- designer: this file. manifest-skip: readers list -- none attached to the brief; own Grep, section 4. manifest-skip: builder `test:` table -- spec text; tests per passage in section 3.
- owns: this file. Apply: the Lead edits frame, part3b, part10. Factory streams, each with owns: A32's (`factory/craft/test-code.md`: L22; `factory/data/craft-pages.yaml`: L16's criteria text); A33's (`test-code.md`: A33 L22); A34's (`craft-pages.yaml`: L5's line in the `common` entry, L8; `factory/tools/critic.py`, `factory/tests/test_critic.py`: K10; `factory/data/gate-rules.yaml` row G4.C, C3-3's file, owns widened); TC-1a's stream (the case author's page file carries A32 L23 as its SELF-CHECK lines: seam S1).
- Base: parts at HEAD; each Old found exactly once in `forge/specs/2026112*-spec*.md` (Grep, section 7). Accepted unapplied drafts holding these Olds: none (Grep over `forge/specs/*draft*.md`: hits only in TQ-1, superseded, and in drafts whose New text already stands in the parts: rewalk RF8d, p2a2, p4, prestart part1b).
- Size: the Lead measures (no shell); written to stay under 36,000 characters.
- Placeholders: "the group's cases (TC-1a)" (the brief's wording for the carrier TC-1a names) and "the case author's page (TC-1a)" (the page TC-1a names); the Lead substitutes both names at apply (section 6).

## 1. Scope, contradictions, invariants, variety, checks

**What is judged (every verb below has this subject).** The APPROVED CHECKLIST of a group = the live `checks` rows whose requirement's live expectation names the group in `check_group` (none -> the one group, frame 2a), approved at G3.P (`seq <= approved_plan_seq`), with their `assumptions` rows `precondition:` (A32 L4). The GROUP'S CASES = the full cases the case author writes at stage 4 (W-415JGZ step 2), in TC-1a's carrier. The AUTOTESTS = the group's `tests` rows and files. G4.C = `critic.py --gate G4` for that group, one launch (R4).

**Contradictions noticed in the brief.**
1. "A33's assert line (kind fits the Then; failure message)": no such line at HEAD; A33 L18 is "a test that cannot fail". Drafted as a new A33 L22 pointing to L18 (fork F-TCB3).
2. The case-quality criteria are TC-1b's, the page they live on is TC-1a's (the case author's craft page). One home: the line is written here as A32 L23, homed on that page, a SELF-CHECK (author first, critic by the same text); the page file is TC-1a's (seam S1; fork F-TCB1).
3. W-415JGZ "conform to the approved test plan" against P17 ("cases and autotests relate many-to-many ... never requires the code to match the plan's hint"): read per obligation -- each approved obligation carried, or its departure declared (R3) -- never one test per case (J1, J12).
4. R3 "listed in the report": `deviation:` words are free words in a `findings` row (F210 (a)), so code cannot list them apart; the report performer lists them, the G6 critic checks; C3-5 is TC-1a's (seam S4).
5. The G4.C row's `fails ->` cell "not proven" fits a test claim; a case or conformance finding follows frame 2a `in_critic` (`fix_round`, rounds spent -> `to_report`). The cell is kept; which performer the round relaunches is TC-1a's move (seam S3).
6. A waived G3.P, or a direct `tests` entry with `plan` unentered, leaves `approved_plan_seq` `null`: there is no approved checklist to conform to (fork F-TCB2).
7. W-412JGZ's `open` line names A34 L8 as holding part of the structures criterion; its helper clause is homed in A32 L22 (J17), one home.
8. Sibling "G3.C criteria": walked, no change -- the checklist's preconditions are `plan` leaves the G3 critic already holds (C3-2 `plan` row), A32's edges already name the G3 finding on a precondition with no giver; cases and their conformance are written at stage 4, so G4's.

**Cards touched.** Frame 1 (invariant line), 3 (G4.C); C4-2 (Delivers, keys, test, project differs, free agent); A32 (amends, Delivers, project differs, free agent, L16, new L22, L23); A33 (project differs, new L22); A34 (L5, L8).

**Invariants touched, each with its change check (DoD).**
- AR-10 (every check in the stage's page before work) and one home per rule (the page the performer reads is the text the critic judges by). Check: L22 and A33 L22 are SELF-CHECK lines on `test-code`, L23 on the case author's page (in the `tests` set, seam S1); A34 L5's line makes them G4 criteria (J16); the frame row and L16 only point (Grep J1, J2, J12: no clause restated).
- AR-29, P27, FR-12 (code judges shape, joins, presence; meaning by the critic). Check: the only code added is K10's join and the presence line `no approved checklist`; no passage has code read `deviation:` words, case steps or assert text.
- AR-21 (context by code, rows whole). Check: K10 byte-equal row.
- AR-8 (rows past the window by reference, never cut). Check: edge E9.
- P16, P17 (merge; many-to-many; the code never forced to match the plan's hint). Check: J1, J12 say "per obligation, never one test per case"; no passage asks a test per case.
- P30 (the probe). Check: the G4.C row keeps "test checks its claim (probe, P30, rows via `record.py`)" byte-equal (J2).
- Gate rows 47 of 50 (R4, the Lead's count) and no new critic launch (R4). Check: no new row id in any passage; C4-2 "One call per gate, per group at G4 (F8 (a))" untouched.
- factory/RULES.md, Universality across projects: `project differs:` and `free agent:` answered (below). One action, one way: L8's helper clause moved, L16 points (J12, J17). Continuity between stages: every section K10 reads has a producer -- `checks`, `assumptions` (`plan`), `requirements` (any stage, A3), the group's cases (TC-1a's case author: seam S2). Contracts between code and roles: as AR-29. Refusals and doors: none added. Text shown to a person: none added. Changing the factory: this walk.
- `python -B forge/tools/refs.py check`.

**Variety walk (frame section 1).** Axis 3 WIDENS by a role read: the framework's structures and assertion forms are the ones the performer's search finds (L22, A33 L22); an unknown framework -> the search named, a structure written new, judged; never a block. Axis 6: the case form is TC-1a's (the project's case form found or her word, else the default); L23 is judged in the form taken, a part the form does not keep owing nothing. Axis 11: the critic's context is per group by the `check_group` join; none -> the one group. Axes 1, 2, 4, 5, 7, 8, 9, 10, 12, 13: none -- no command, surface, readiness, source, stand, host profile, stop, language, risk craft or onboarding value is read or changed.

**Checks (owner; class).** G4.C criteria widened to cases and conformance (judgment: the critic, accepted by the person at G6.P through the report's `to_report` findings; P27). Self-check lines L22, L23, A33 L22 (judgment: the performer first, the critic by the same text; P27). C4-2 context join and the `no approved checklist` line (data: code, `critic.py`; xref for the join, presence for the line). K10 equality (data; shape).

**Direction of error, adversarial inputs** (G4.C, an existing judgment, takes a more consequential role: its findings now open stage-4 rounds on cases and on conformance). Toward finding and rework, bounded: F8's two rounds, then `to_report`, never a block or a stop (R3). Adversarial inputs kept on the safe side: a sound case in a lean project form with no per-step result -> L23's form clause, no finding; one test serving three obligations (P16 merge) -> per obligation, no departure; a level changed at `tests` with its `deviation:` row -> judged, accepted when the reason holds (L16); a waived G3.P's checks treated as approved -> the `no approved checklist` line, conformance not judged (F-TCB2 (a)); an obligation dropped by a case, declared or not -> G4.2 (code) still owes its result or a reason, so a declared drop is never silent; a case returned twice and kept (R2) -> judged by L23 over both sides' `findings` rows: no finding -> the test as written stands; a finding -> a round (TC-1a's move), spent -> `to_report`.

**Universality answers.** A32, A33, C4-2: in their lines (J6, J7, J10, J11, J14). A33 free agent: unchanged -- L22 adds a check judged in the existing launch, the answer "no" stands. A34: project differs unchanged ("criteria entries, note rows, `observed_red` -> n/a -- package-internal" covers the widened line); free agent unchanged ("a free agent has no second reader"). Frame G4.C row: gates one for all (P31; C4-2 project differs "gates G3/G4/G6 and fix rounds -> one for all").

## 2. Passages

**J1** frame, section 1, invariants. Old: «- P16, P17, P19, P28, P29: pyramid, WHAT in cases, many-to-many links, automate what reruns -> G3.C finding.» New: «- P16, P17, P19, P28, P29: pyramid, WHAT in cases, many-to-many links, automate what reruns -> G3.C finding on the checklist, G4.C finding on the group's cases and autotests (W-415JGZ); conformance to the approved checklist is per obligation, never one test per case (P17).»

**J2** frame, section 3, row G4.C. Old: «| G4.C | test checks its claim (probe, P30, rows via `record.py`); evidence shows it | tests, evidence | judgment (critic) | - | not proven |» New: «| G4.C | test checks its claim (probe, P30, rows via `record.py`); evidence shows it; the group's cases and autotests against the approved checklist, per obligation (P17), and by their pages' quality lines (A32 L16; A34 L5) | tests, evidence, checks, requirements, assumptions, findings, the group's cases (TC-1a) | judgment (critic) | - | not proven |»

**J3** part3b, C4-2 Delivers. Old: «the live rows of the stage's `leaves`, late rows by name» New: «the live rows of the stage's `leaves`, at G4 also the group's approved checklist (W-415JGZ): the live `checks` rows whose requirement's live expectation names the group in `check_group` (none -> the one group, frame 2a), each read by its `seq` beside `approved_plan_seq` (a row written after approval comes with the row it supersedes; `approved_plan_seq` `null` -> the line `no approved checklist`), the `assumptions` rows `about` them, the `requirements` rows they link, and each case file read at its `path` (AR-8), its bytes compared by code to its row's `sha256` (R11; data, equality; not equal -> the context line `case <id> changed after its row`, judged by the critic as a finding to the case author, R15), late rows by name»

**J4** part3b, C4-2 keys. Old: «K9 a probe row's `from` names its `tests` row; that row revised -> the probe stale, G4.5 unmet for the new row.» New: «K9 a probe row's `from` names its `tests` row; that row revised -> the probe stale, G4.5 unmet for the new row. K10 a G4 critic context holds the group's live `checks` rows (their requirement's live expectation naming the group in `check_group`; none -> the one group), the `assumptions` rows `about` them and the `requirements` rows they link, byte-equal to the record, and each case file of the group's cases (TC-1a) read at its `path`, its bytes compared to its row's `sha256` (R11); a file changed after its row -> the line `case <id> changed after its row`; another group's checks are absent; a check row written after approval stands beside the row it supersedes; `approved_plan_seq` `null` -> the line `no approved checklist`.»

**J5** part3b, C4-2 test. Old: «a `pending` result judged {green, red, cannot tell} from a capture and from a CLI run's kept output |» New: «a `pending` result judged {green, red, cannot tell} from a capture and from a CLI run's kept output, the G4 context of K10 {the group's checks with their `assumptions` and linked `requirements`, byte-equal; another group's check absent; a check written after approval beside the row it supersedes; `approved_plan_seq` `null` -> `no approved checklist`; each case file read at its `path`, its bytes against its row's `sha256` (R11); a file changed after its row -> the line `case <id> changed after its row`} (W-415JGZ) |»

**J6** part3b, C4-2 project differs (TQ-1 review 12). Old: «the document's form and place -> the project's (read at its `delivery` path, S3);» New: «the document's form and place -> the project's (read at its `delivery` path, S3); the group's cases (TC-1a) -> read in the form and place their rows name (frame 2a case: `form`, `path`, `place`; taken by the case author, C3-2), judged by A32 L23 in the form taken; the approved checklist -> record rows, one for all (P31);»

**J7** part3b, C4-2 free agent (TQ-1 review 12). Old: «the product is touched only by a probe restored and compared by hash.» New: «the product is touched only by a probe restored and compared by hash; a free agent judges the cases it automates by its own reading, while this critic reads the group's cases against the approved checklist in the launch it already has (W-415JGZ).»

**J8** part10, A32 amends. Old: «L19); C2-1 critic criteria (L16, L21; home F212)» New: «L19, L22); C2-1 critic criteria (L16, L21; home F212); the case author's page (TC-1a) (L23)»

**J9** part10, A32 Delivers. Old: «so the self-check of L17 is also what it judges (A34 L5): no design-time launch is added (verdict T12).» New: «so the self-check of L17 is also what it judges (A34 L5): no design-time launch is added (verdict T12). The G4 critic (`tests` critic `craft`) reads `test-code` and the case author's page (TC-1a) the same way: their self-check lines (L22, L23, A33 L22) are G4 criteria (A34 L5), judged in the launch G4 already has (W-412JGZ, W-415JGZ).»

**J10** part10, A32 project differs. Old: «techniques -> the performer's judgment;» New: «techniques -> the performer's judgment; the framework's structures (page objects, clients, fixtures, waits, builders) and their intended use -> the project's and its framework's own, found by the performer's search (L22), none found -> written new with the search named; a re-implementation's reason -> where the project's norms put such a note, else a `deviation:` line (L22); a case's form and parts (L23) -> the form taken (the project's case form found or her word, else the default; frame 2a case `form`, C3-2), judged in that form, a part the form does not keep owing nothing; cases grouped by the project's practice -> conformance judged per obligation (L16);»

**J11** part10, A32 free agent. Old: «- free agent: no -- a free agent follows the project's norms too; the pages add design self-checks the G3 critic already reads, with no extra launch.» New: «- free agent: no -- a free agent follows the project's norms too; the pages add design self-checks the G3 critic already reads, with no extra launch; a free agent tends to write its own helper beside the framework's and to automate a case it cannot follow by guessing the missing step (`estimate, not verified`; a C2-6 seeded set would measure it), while L22 and L23 ask the search with its reason and the case defect named, read by the G4 critic in the launch it already has.»

**J12** part10, A32 L16 (TQ-1 TQ11, widened). Old: «critic criteria (F212): judge the author's choice -- level, reuse, extend versus new, the declared deviations» New: «critic criteria (F212): judge the author's choice -- level, reuse and the framework's structures used as intended (L22), extend versus new, merge or parametrise (L14), the declared deviations (L15); at G4 also the group's cases and tests against the approved checklist, per obligation, never one test per case (P17): each obligation carried or its departure declared (L15, L23), and a case returned and kept judged by L23 over both sides' `findings` rows (L6)» (the line's rest, "; read the red line as its future reader; ...", stays)

**J13** part10, A32 table, after L21. Old: «(a: `placeholder locator`) |» New: «(a: `placeholder locator`) |
| L22 | W-412JGZ | C | `test-code` SELF-CHECK, a G4 criterion (A34 L5): L14's "extend the existing one" reaches every structure the framework and the project already give -- page objects, API clients, base classes, fixtures, waits, utilities, data builders: search for one that serves before writing (L13's search), use or extend it, and use it as the framework intends -- its API, lifecycle and scope (never a fixture of the wrong scope, a page object bypassed through its internals, a fixed sleep beside the framework's wait); a re-implementation names the existing one and why it does not serve, where the project's norms put such a note (L13), else in a `deviation:` line (L15); a search that found none is named (a: `as the framework intends`) |
| L23 | W-412JGZ, W-415JGZ | C | SELF-CHECK on the case author's page (TC-1a), a G4 criterion (A34 L5): a case someone who did not write it can follow, in the form taken (frame 2a case `form`, C3-2): its start state stated (build, account, data, screen); each precondition named with its giver (L4); each step reachable from the state the step before leaves; each step with its expected result, and each obligation's Then observed by one of them (a project case form keeping fewer parts is followed: factory/RULES.md, Every form of the factory is a default); each requirement its checks link observed by a Then, not only linked (G4.1 counts the link, the critic judges the observation); the case carries its approved check's obligations, requirement, level and mode, a departure being a declared deviation (L15: an obligation added or dropped, a requirement relinked, a level or mode changed); an expected result no source gives -> A33 L14's reason, never filled in; a case failing a clause is a case defect, returned by L6 (a: `can be followed`) |»

**J14** part10, A33 project differs. Old: «test-code shape -> the project's norms (A32 L13);» New: «test-code shape -> the project's norms (A32 L13); assert kinds and failure messages (L22) -> the framework's assertion forms and the project's norms (A32 L13), judged by the role, no list code reads;»

**J15** part10, A33 table, after L21. Old: «02:43) |» New: «02:43) |
| L22 | W-412JGZ | C | `test-code` SELF-CHECK, a G4 criterion (A34 L5): each assert observes its obligation's Then (an assert that cannot fail: L18); its kind fits what the Then states, in the framework's own assertion forms (A32 L13): equality for an exact value, containment for a part, a schema or shape check for a structure, a tolerance for a measured or computed number, an order check only where the requirement orders; hard or soft as this card's head paragraph says; each failure message names the obligation, the expected and the actual (its reader: A32 L16) (a: `kind fits`) |»

**J16** part10, A34 L5. Old: «"on `check-selection`, each self-check line is a criterion for the G3 critic" (t-1978 F5)» New: «"on `check-selection`, each self-check line is a criterion for the G3 critic; on `test-code` and on the case author's page (TC-1a), each self-check line is a criterion for the G4 critic" (t-1978 F5; W-412JGZ, W-415JGZ)»

**J17** part10, A34 L8 (TQ-1 TQ18). Old: «a helper names an analogue or the search that found none» New: «a helper or another structure the test adds is judged by A32 L22, its one home (a self-check line, L5)» (L8 keeps its rows; part10 section 4 counts a line homed elsewhere)

Applies after: none. TC-1a's passages on A32 amends, project differs, free agent and L6 take Olds other than J8, J10, J11 or apply after them (seam S5).

## 3. Keys, tests, edges

- Tests per passage, strongest first:
  - J3, J4, J5 -> `f/tests/test_critic.py` row G4 context {the group's checks with their `assumptions` and linked `requirements`, byte-equal; another group's check absent; a check written after approval beside the row it supersedes; `approved_plan_seq` `null` -> `no approved checklist`; each case file read at its `path`, its bytes against its row's `sha256`: equal -> read; a file changed after its row -> not equal, the line `case <id> changed after its row` (R15)} | W-415JGZ; TQ-1 review 3, 10.
  - J16 -> none new: C2-1 K4's equality row (`f/tests/test_pages_check.py`, common criteria printed in every How checked) reds a page lacking the widened line (TQ-1 review 13).
  - J2 -> none new: `forge/tests/test_budgets.py` already counts gate rows and their fields; no row added.
  - J1, J6-J15, J17 -> none: judgment text and Universality answers; witness the G4 critic verdict and F-TCB4's seeded set.
- Edges (invariant in brackets):
  - E1 a project case form with no per-step expected result -> L23 judged in that form, no finding [every form is a default].
  - E2 the project groups several checks in one case -> conformance per obligation [one case per check is a default, W-415JGZ step 2].
  - E3 one test for several obligations, or several tests for one -> no departure [P17 many-to-many].
  - E4 a level or mode changed at stage 4 with a `deviation:` row -> judged, accepted when the reason holds; with none -> a finding [R3; A32 L15].
  - E5 an obligation dropped by a case -> G4.2 owes its result or a reason; declared -> judged; undeclared -> a finding [no silent drop].
  - E6 `approved_plan_seq` `null` (waived G3.P, or `plan` unentered on a direct entry) -> the line `no approved checklist`; the critic judges quality only and writes a note (A34 L3) [a waiver confirms nothing; no debt on an unentered stage].
  - E7 a case returned twice and kept (R2) -> judged by L23 over both sides' `findings` rows; no finding -> the test as written stands [a disagreement is a finding, never a refusal].
  - E8 an expected result no source gives -> A33 L14's `no reliable expectation source`, never a case defect [one road per condition].
  - E9 the group's cases over the window -> by reference (AR-8) [never cut, no launch refused for size].
  - E11 an approved check itself wrong (a requirement left without a check) -> a finding `about` the `plan` row -> shortfall to `plan` (C4-2 edge, as A34 amends it) [frame 2a moves].
  - E12 a weak re-implementation reason, or a project norm forbidding code comments -> a finding, never a refusal; the reason in a `deviation:` line [no code reads the reason].
## 4. Readers of every touched file

- Spec texts (frame, part3b, part10): Grep `light-factory-spec(-part3b|-part10)?\.md`, -i, repo: 56 files (positive control: the part files themselves, under RECORDS); inside READER_ROOTS less RECORDS: `forge/board/plan.json`, `forge/refs.json` (2) -- unchanged: no path renamed, no key added. `README.md` is outside READER_ROOTS.
- `factory/craft/test-code.md` (A32 L22, A33 L22): readers `context.py` (pages whole), `critic.py` (same bytes, C4-2 K1), `pages_check.py` (C2-1) -- code unchanged; content changes in the A32 and A33 streams.
- The case author's page (A32 L23): TC-1a's file; same readers -- content in TC-1a's stream (S1).
- `factory/data/craft-pages.yaml` (A34 L5's line in `common`; A32 L16's text): readers `pages_check.py --write-how-checked` (prints the widened line in every How checked -- A34 stream), `context.py`, `critic.py`, `forge/tools/carry.py` (`CRAFT`: page ids) and `forge/tests/test_carry.py` -- unchanged: TC-1b adds no page id.
- `factory/data/gate-rules.yaml` row G4.C (words, `over`): readers `exit_check.py` (judgment row, not run by it -- unchanged), `pages_check.py` How checked (prints the row words -- A34 stream), `critic.py`, `dashboard.py` (row id unchanged); forge readers `forge/budgets.json` (`gate_rules` ceiling 50), `forge/tools/size_ratchet.py` (`GATES` row count), `forge/tests/test_budgets.py` (row counts and needed fields) -- unchanged: no row added, each row keeps its fields.
- `factory/tools/critic.py`, `factory/tests/test_critic.py` (K10): reader `run_stage.py` (the launch) -- unchanged; `context.py` changes in the A34 stream only if `critic.py` cannot hand the sections through its existing call.
- Blind spots (critic readers-search line): Grep `craft-pages|critic\.py|test-code\.md|gate-rules`, -i, repo less `forge/specs/`: 15 files; inside READER_ROOTS less RECORDS: `forge/budgets.json`, `forge/tools/carry.py`, `forge/tests/test_carry.py`, `forge/tools/size_ratchet.py`, `forge/tests/test_budgets.py` (5), answered above; the rest are `logs/journal/` (RECORDS) and `measure/seeded/`, `measure/runs/` (outside `measure/tools/`). `factory/` at HEAD holds `RULES.md` and `data/secret-patterns.yaml` only (Glob `factory/**`): nothing built reads anything yet.

## 5. Seams (needs in TC-1a's zone; no edit here)

- S1 the case author's page is in the `tests` craft set (C3-2), so the automator and the G4 critic read it by F12 with no new read, and its file carries A32 L23 as its SELF-CHECK lines -> TC-1a.
- S2 the carrier of the group's cases named, with its producer (the case author) owning it -> TC-1a.
- S3 a G4.C finding `about` a case relaunches the case author in the fix round, one `about` a test the automator; both in one round -> each to its own (C4-1 `fix_round`) -> TC-1a.
- S4 R3 "listed in the report": `deviation:` rows are free words (F210 (a)); the report performer lists them in the form taken, the G6 critic checks against the record (C3-5) -> TC-1a.
- S5 A32 amends, project differs, free agent: J8, J10, J11 take narrow Olds; TC-1a's passages on those lines take other Olds or apply after TC-1b -> TC-1a.
- S6 A32 L6 (the return words) names "a case failing A32 L23" as what is returned, so the defect has one definition -> TC-1a.
- S7 R11: the `cases` row's `sha256` is written by `record.py` at add and revise (its producer, TC-1a's stream); J3, J4, J5 only compare at G4.C's context. What a mismatch does (a context line and a finding, or a refused context) is ruled by the Lead (seams R15): a context line and a finding at G4.C; J3 and its test row carry it; at delivery TC-1a's R11 passage refuses the case.

## 6. Small choices closed

- New lines A32 L22, L23, A33 L22 carry W- rows in the rows cell; the cards' `rows:` counts are unchanged (PA rows only).
- A34 L8 keeps its PA rows; its helper clause is homed in A32 L22.
- The group join reuses `check_group` through the requirement's live expectation (frame 2a); no group field on `checks`.
- `no approved checklist` is a context line printed by `critic.py`, not a record row.
- `factory/data/gate-rules.yaml` row G4.C is edited by A34's stream (critic criteria), owns widened, as TQ-1 r1 had it.
- At apply the Lead replaces "the case author's page (TC-1a)" by the page id TC-1a names, in J8, J9, J13, J16, and "the group's cases (TC-1a)" by its record section (TC-1a: `cases`), in J2, J4, J6; J3 and J5 name only "each case file read at its `path`", no placeholder; the form taken is pointed to by card keys, never a draft label (J6, J10, J13's L23: frame 2a case `form`, C3-2), so no other substitution; then `refs.py check`.
- TQ-1 reused: TQ1 -> J1, TQ2 -> J2, TQ3/TQ5/TQ6 -> J3-J5, TQ23/TQ24 -> J6/J7, TQ7 -> J8, TQ8 -> J9, TQ13/TQ14 -> J10/J11, TQ11 -> J12, TQ12 -> J13, TQ16 -> J14, TQ15 -> J15, TQ17 -> J16, TQ18 -> J17. Its review findings applied here: 3 (join named), 7 (L23 a SELF-CHECK, L5 widened), 8, 9, 10, 11, 12, 13, 14, 15, 17, 19. Not in this zone: 1, 2, 4, 5, 6, 16 (TC-1a's flow and carriers); 18 (stale size).

## 7. Reading trail

- Read: the seams brief whole; W-412JGZ, W-413JGZ, W-415JGZ verbatim (`forge/owner-words.yaml`); `factory/RULES.md` whole; frame section 1 and 2a, 2b, section 3 rows G1.1-W1; part3 C3-2 stage rows and `context.py`; part3b C4-1, C4-2, C4-3; part10 A32, A33, A34 whole; P16, P17, P19, P20 (`forge/PRINCIPLES.md`); `forge/specs/reports/factory-design.md` head and section "Что получает агент"; the TQ-1 draft r1 whole and its review whole; `forge/board/plan.json` (L-180JGZ..L-184JGZ); `forge/tools/dispatch.py` READER_ROOTS, RECORDS; `forge/tools/refs.py` token forms.
- Measured (Grep, count mode, over `forge/specs/2026112*-spec*.md`, regex-escaped; count mode counts lines, each Old a single-line string): J1, J2 -> frame 1 each; J3, J4, J5, J6, J7 -> part3b 1 each; J8-J17 -> part10 1 each. Positive control: the combined pattern of the six J1/J2/J3/J12/J16/J17 Olds -> 6 lines in the three named files. Over `forge/specs/*draft*.md`: TQ-1 and applied texts only (Head).
- Not measured (no shell): the file size, `refs.py check`, git state -- environment check is outside this role's tools -- a tier with Bash is needed; the Lead runs `wc -c` and `python -B forge/tools/refs.py check`.

## 8. Forks (each with options; recommendation last)

**F-TCB1** home of the case-quality lines (start state, preconditions, steps reachable, an expected result per step, the requirement observed, conformance). (a) A32 L23, a SELF-CHECK on the case author's page (TC-1a), a G4 criterion by A34 L5's line: the author told before work (AR-10), the automator and the critic read the same text; cost: one seam (S1). (b) On `automate` (in the `plan` and `tests` sets): the G3 critic would read a case rule for a thing `plan` no longer writes. (c) A G4 critic-criteria entry in `craft-pages.yaml` only: the author meets it only through How checked, not as its own page's self-check. Under (b) or (c) J8, J9, J13 (L23's home) and J16 change. Rec (a).

**F-TCB2** conformance with no approved checklist (`approved_plan_seq` `null`: a waived G3.P, or `plan` unentered on a direct entry). (a) The context prints `no approved checklist`; the critic judges quality only and writes a note (A34 L3), no round; the report shows the checks "awaiting your word" (frame 2a). (b) Judge against the live checks as if approved: a waiver would confirm what it never confirmed. (c) A finding per group: a round no performer can satisfy. Rec (a).

**F-TCB3** the assert line. (a) A new A33 L22, a `test-code` SELF-CHECK pointing to L18 and A32 L16 (J15). (b) Widen A33 L18 ("critic criteria: a test that cannot fail") with the kind and the message: one line, but a W- clause inside a PA-carried line and a critic-only phrasing for a rule the author needs before writing. Rec (a).

**F-TCB4** a seeded witness for the new criteria (`measure/seeded/`, C2-6). (a) A C2-6 node after TC-1, executor the Lead's builder: `test-code` variants (a re-implemented wait or client, a fixture of the wrong scope, an equality assert on a computed number, a message with no expected value, a clean control) and a case set (no start state, a step unreachable, a Then no step observes, an undeclared level change, a clean control); this is TQ-1's F-TQ6 (a), ruled by the Lead, carried to TC-1. (b) None: the critic's verdict is the only witness. Rec (a).
