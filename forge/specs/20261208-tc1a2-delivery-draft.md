# TC-1a2 draft: stage-4 delivery forms -- the cases form and its writer (C3-5), cases delivered as written (C3-7, C4-8), the case pages (A32), frame axis 6 -- designer t-9830JGZ (08.12.2026), r3 (split of TC-1a r1)

Revision r3: D-51HOU, verdict t-9836JGZ N1-N7

## Revision r2 (split)

- R17 -> split from forge/specs/20261208-tc1a-stage4-flow-draft.md (TC-1a r1, 48137 B): TA17-TA26, TA28 moved verbatim with the head sentences, contradictions, edges, tests, readers rows, small choice, seam line, Revision r1 lines and fork F-TA6 that concern them alone; a line that concerns both stays in TC-1a and is pointed to here by section key -> all sections.
- R16 -> F-TA6 ruled (b): TA21 and TA22 name the door reached by code (the case author relaunched for that case, one G4.C round, one delivery `retry`), K row C4-1 K15 (TC-1a TA12) and C4-8 K3 (TA22) -> TA21, TA22, s7.

## Revision r1 (lines moved from TC-1a; the rest of that block: TC-1a r2 in git, R18 took it out)

- F5/R13 -> L24 keeps the flow clauses; the parts are L23's in the form taken -> TA24.
- F8/R10 -> TA18's Old narrowed to SF9b-free text, no apply order -> TA18, Head.

## Head

- Shared head lines (rulings and the Lead's measurement, Base, owns and its streams, owns widened, TC-1b seams taken, size): TC-1a Head; they hold for this file too.
- designer: this file, one part of the TC-1a spec beside TC-1a (R17); one critic re-review reads TC-1a, TC-1a2 and TC-1b together (R17).
- Applies after (sentences moved from TC-1a Head): TA18's Old lies outside SF9b's (forge/specs/20261208-stops-free-words-draft.md): no order (R10). TA24 appends after A32 L21: apply after TC-1b's A32 table lines (seam).
- Size: under 40,000 B; the Lead measures (no shell).

## 1. The carrier, the subject, the walk

- Shared section-1 lines (carrier, roles, contradictions 1 and 4-7, TQ-1 findings, invariants with their DoD checks, the variety walk whose axis 6 names TA20 and TA28, checks added or altered, direction of error, project differs / free agent, RULES headings): TC-1a s1.
- Contradictions noticed in the brief (moved from TC-1a s1, numbers kept):
  2. C3-5's cases form holds "per obligation the linked tests; reverse index", which cannot exist before automation, and delivery writes no case content (W-415JGZ item 5): moved to the report's traceability (TA17, TA22).
  3. C3-7 and C4-8 say the delivering performer "writes" cases; W-415JGZ: delivery uploads them. Fixed (TA20, TA21).

## 2. Passages

**TA17** part3, C3-5 table, row `cases`. Old: «| cases (`export-cases.md`) | checks, links, tests | per check: requirement, level, mode, obligations with their Then; per obligation the linked tests; reverse index: per test the obligations it serves |» New: «| cases (`export-cases.md`) | cases, checks, assumptions | per case, written at stage 4 by the case author (C3-2) and delivered as written (C3-7): the check or checks it expands and the requirement it covers; start state (build, account, data, screen); preconditions, each with its giver (the `assumptions` rows `about` its checks); data; steps in order, each with its expected result, each obligation's Then among them; a case left to a person written for a person (the linked tests per obligation stay in the report's traceability) |»

**TA18** part3, C3-5 Who writes. Old: «the delivering performer cases and bugs (C3-7)» New: «the case author the cases at stage 4 (C3-2; delivered as written, C3-7), the delivering performer bugs (C3-7)»

**TA19** part3, C3-5 table, row `test_report`. Old: «Tests the critic did not accept;» New: «Departures from the approved plan (each declared `deviation:` of a case or test, A32 L15: what departs, why, the critic's word on it; written by the report performer from those `findings` rows, checked at G6.C; W-415JGZ); Tests the critic did not accept;»

**TA20** part3, C3-7 Delivers. Old: «The performer writes each result itself in the form taken (no export tool: plan spec-walk ruling З)» New: «The performer writes each result itself in the form taken (no export tool: plan spec-walk ruling З), but cases: written at stage 4 by the case author in the form taken there (C3-2, the live `cases` rows and their files), they are delivered as written -- the delivering performer uploads or copies each case file, or each case at its `place`, and writes none of its content (W-415JGZ); mapping a case's parts onto the destination's fields, or re-laying them in a form word given after stage 4, is not writing content: the parts verbatim, a part the form lacks named in the report, never a new step or expected result (R12); a case whose file changed after its row is refused before upload (C4-1 `at_stop`)»

**TA21** part3b, C4-8 Delivers. Old: «writes cases and bugs in the form taken (C3-5: the person's word, else the project's template found, else the default forms `export-cases.md`, `export-bugs.md`, keeping the many-to-many view both ways)» New: «uploads the cases as the case author wrote them at stage 4 (the live `cases` rows' files in the form taken there, C3-2, C3-5; mapped or re-laid as C3-7 says, none of their content written here, W-415JGZ; a file whose bytes differ from its row's `sha256` refused before upload, its door reached by code: the case author relaunched for that case, one G4.C round, one delivery `retry` for that item (C4-1 `at_stop`, R16), no `delivery` row for it meanwhile; changed again at the retry -> its `delivery` row `not_sent`, R15) and writes bugs in the form taken (C3-5: the person's word, else the project's template found, else the default form `export-bugs.md`); the many-to-many view both ways stays in the report's traceability (C3-5)»

**TA22** part3b, C4-8 keys. Old: «K3 a test linked to two obligations appears under both in the default cases form, once in its reverse index (C3-5 test);» New: «K3 a case revised at stage 4 -> only its live row's file delivered; in an `md` delivery the delivered file equals that case file; a case file changed after its row -> its upload refused, the case author relaunched for it, one G4.C round, one delivery `retry` (C4-1 K15, R16); changed again at the retry -> `not_sent`, named in the report;»

**TA23** part10, A32 L6. Old: «| L6 | PA-184, 176 | D | `check-selection` and `test-code`: a field of a check you disagree with is kept and the disagreement said -- a `findings` row `about` the check (C3-1 `findings.about`) -- never a silent change (a: `never a silent change`); no role script: `record.py`, `exit_check.py`, `ask.py` |» New: «| L6 | PA-184, 176; W-413JGZ, W-415JGZ, W-417JGZ | D | `check-selection`, `test-code` and `test-case`: a field of a check you disagree with is kept and the disagreement said -- a `findings` row `about` the check (C3-1 `findings.about`) -- never a silent change (a: `never a silent change`); so is a case: the automator meeting a case failing L23 (it cannot be followed, or departs from its check undeclared), or a check of its group with no case, returns it -- a `findings` row `about` the case (or the check) with field `returns: case`, words `case defect: <what> -- <the part: start, precondition, data, step, expected, requirement>` -- never guesses it into a test, automates and walks what is clear while the case author fixes, and finishes the returned cases on its next launch (so in a G4 fix round: the tests from a case under revision wait for it, the rest fixed at once, C4-1); the case author answers each return by a revised case or a `findings` row `about` the return, words `case kept: <why>`; a kept case is automated as written, the disagreement a row for the G4 critic, never returned again; after `case_returns_max` author launches for a case (C4-1; its block names the case spent) a defect met is not returned: automated as written, both sides' `findings` rows for the G4 critic; a supplied case's defect -> one question to its supplier (C4-3, `holds` its obligations), its words kept verbatim; an expected result no source gives -> A33 L14's `no reliable expectation source`, never a case defect; no role script: `record.py`, `exit_check.py`, `ask.py` |»

**TA24** part10, A32 table, after L21 (applies after TC-1b's J13: once J13 has landed L22, L23, the Lead appends this line after L23's tail «(a: `can be followed`) |», a pure append; before it, the Old below). Old: «(a: `placeholder locator`) |» New: «(a: `placeholder locator`) |
| L24 | W-415JGZ, W-417JGZ | C | `test-case`: after G3.P, per group at stage 4: first land each supplied case (`record.py add`, `obtained_by` its supplier, its original id and words verbatim, `path` its saved copy); then write one full case per check of the group with `mode` auto, manual or person that no live case names (the project's practice may group checks; `none` gets none; none at all -> `record.py empty --kind no_cases`), each meeting L23 in the form taken (found, C3-6, or her word; else C3-5 `export-cases.md`, whose parts are the default); a check superseding one a live case names -> revise that case; record each as a `cases` row (`checks`, `path`, `form`, `place`), a change by `revise`; write, never run (the automator walks); a case that must depart from its approved check says so as a `deviation:` (L15), no stop, no question; a requirement found -> A3; on direct entry with `plan` unentered, the checks first (A3's line); answer each return (L6), also while the automator runs (a: `one full case per check`) |»

**TA25** part10, A32 owns. Old: «C:/QAFactory/forge2-repo/factory/craft/test-code.md (C2-4);» New: «C:/QAFactory/forge2-repo/factory/craft/test-code.md (C2-4); C:/QAFactory/forge2-repo/factory/craft/test-case.md (new, its `craft-pages.yaml` row; TC-1a);»

**TA26** part10, A32 project differs (its tail; TC-1b's J10 edits the line's head, either lands first). Old: «`deviation:` and `precondition:` words, `findings`/`assumptions` rows -> n/a -- package-internal.» New: «a case's grouping and file (L24) -> the project's case practice (found, C3-6, or her word), else one case per check, its file under `<story>/cases/` in the form taken, named in its row; `case defect:` and `case kept:` words, `returns`, `deviation:` and `precondition:` words, `findings`/`assumptions` rows -> n/a -- package-internal.»

**TA28** frame, variety walk, axis 6. Old: «the run names, per result kind, which it took.» New: «the run names, per result kind, which it took. Cases (W-415JGZ, R12): the form is taken at stage 4 by the case author (C3-2, each `cases` row's `form`), the destination at delivery; mapping a case's parts onto the destination's fields, or re-laying them in a form word given after stage 4, writes no content (C3-7).»

## 3. Keys

- C4-8 K3 rewritten (TA22): the keys line stays in TC-1a s3 (it names both files' keys).

## 4. Edges (invariant in brackets)

- Edges that concern TC-1a's passages too (the hash edge "a case file edited after its row", the deviation, supplied-case, kept-case, superseding-check and `mode: person` edges): TC-1a s4.
- a form word given after stage 4, or a case manager's fields -> parts mapped or re-laid verbatim, a missing part named in the report [R12; no content at delivery].
- an expected result no source gives -> A33 L14's reason, no return [one road per condition].
- direct entry with `plan` unentered -> the author writes the checks it needs (A3's line), then their cases [no debt on an unentered stage].

## 5. Tests per passage (strongest first)

- TA17-TA19 -> none new: C3-5's default-form test (every table item in its form) reds a template missing an item.
- TA23-TA26 -> none: judgment text; witness the pages check (C2-1 K4) and the G4 critic.
- TA20-TA22, TA28 (with TA27): the line stays in TC-1a s5 (it names both files' passages).

## 6. Readers of every touched file

- Spec texts (frame, part3, part3b, part10) and the blind-spot Grep with its positive control: TC-1a s6.
- `factory/craft/test-case.md` (new), `test-code.md`, `craft-pages.yaml` (A32 stream): readers `context.py` (pages whole), `critic.py` (same bytes, C4-2 K1), `pages_check.py` (C2-1), `forge/tools/carry.py` (`CRAFT`: file presence, rows) -- unchanged code.
- `templates/export-cases.md`, `templates/test_report.md` (C3-5 stream): readers the case author and the delivering performer, the report performer, `context.py` (prints the default form path), C3-5's template test -- change in that stream.

## 7. Forks (options; recommendation)

**F-TA6** who can use the door of a refused case upload (R15). The delivering performer is not the case's writer (R8), so "revise the case through `record.py`" is not its door (RULES Refusals and doors). (a) As R15 (drafted): refused, `not_sent`, named in the report and the delivery notice with its door; the case author is reached only when stage 4 is reopened (her `fixes` or a later run); the case stays undelivered meanwhile. (b) `run_stage.py` relaunches the case author for that case (kind `cases`, its block naming the hash), G4.C re-reads it in one F8 round, then one delivery `retry` for that item: the door reached by code; cost: a stage-4 launch and a critic round after G6.P. (c) Upload the file as it stands, the mismatch named in the report: unjudged bytes go out, against W-415JGZ item 5. Rec (b) if the Lead reads the door rule as binding the delivery launch; else (a). Ruled (b) by the Lead, R16 (08.12.2026; the owner may cancel): drafted r2 in TA29, TA12 K15, TA15 (TC-1a) and TA21, TA22 (here); changed again at the retry -> `not_sent`.

## 8. Small choices closed

- The reverse index leaves the cases form for the report's traceability (C3-5 facts, many-to-many kept).
- The rest: TC-1a s8.

## 9. Seams, analogs, trail

- seam: TA24 applies after J13, appended after L23's tail -> Lead.
- Other seams, analogs, the reading trail and the Old counts (TA18's and TA28's included): TC-1a s9.
- Verification: no shell -- `python -B forge/tools/refs.py check` and `wc -c` not run (environment check is outside this role's tools -- a tier with Bash is needed); the Lead runs both.
