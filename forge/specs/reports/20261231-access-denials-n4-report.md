# A39 N4: builder report (t-11816ZAK, L-370JGZ)

Branch `w/t-11816ZAK` on a02eabf3, not pushed: f1ea4e56 (`assignments.yaml`, the two docs pages), 86fa7f78 (six craft pages), then this report.

## dispatch check
1. Claims. "The critic's script leaves the two How checked lines undone": half false, `apply.py` applies 4e's (`e` section, `Old: ... New:`), only 4d's line was undone. "golden.json stays untouched", old texts of 4a to 4c and 4h absent from it: holds (0 hits each; control `You are the planner`, 3). `handedTo` hands a `project` answer row to every stage: holds.
2. fit. Silent edge met in 4h: see snag 1; the text is written as ordered.
3. none outside owns.
4. mechanism: not printed; `factory/data/assignments.yaml (MECH)`, commit f1ea4e56.

## Items
4a, 4b, 4c, 4d (Q1 and Q2 filled from 2.1; bullets and the How checked line), 4e, 4f, 4g (docs paragraphs), 4h: DONE. 23 edits, each old text counted once before its edit. `forge/FACTORY.md`: not mine.

Words (whitespace count, a02eabf3 to now): `part_safety` 479 to 670, **191 added**, nothing removed in return (RULES, Writing factory code; its threshold `stage_start_load` is not set). `part_ask` +8, `part_ask_led` +64, `part_ask_list` +5, `part_lasting` +26.

## Witness
After the last text edit, in `factory/`: `go vet ./...` exit 0.

    ok  factory/tools/rows 0.347s
    ok  factory/tools/free 23.981s
    ok  factory/tools/pages_check 0.298s
    ok  factory/cmd/factory 0.978s

Cyrillic under `factory/`: none in 257 files (control: the spec has it). `universality.py text` on both commit messages: 0 Cyrillic. `ci.py --local --head HEAD`: tail in the hand-back.

Go code lines +0 / -0, estimate 0; no test added; staticcheck not run (no Go changed).

## factory/RULES.md, by heading (read before the edit; walked against that read)
- Minimal code: without the text a request naming production is tested there.
- Refusals and doors: one new ban. A stand that is not production passes by "it is not". A stand that IS production has no door, against "every ban names its door" and P13: fork F11 (a), taken by the Lead until the owner's word.
- Text shown to a person: Q1, Q2 and every closed question keep a free answer.
- Contracts between code and roles: the stage judges signs and words; no code reads them.
- Identity and evidence: n/a. Delivery and reporting: what stays undone is named. Measurement and money: n/a, the cost of the words is not measured.
- Writing factory code: see the word count above.
- Universality: stand names, language and signs are the project's; free agent: would test on production when asked, held by the owner's word; else no worse.
- One action, one way: the default stands in `part_safety`; pages and docs describe it.
- Continuity: the rows written by the stage are read by `handedTo`.
- Changing the factory: invariants of spec section 3; section 4 names each choice and its otherwise, none added here.

## Read after the edit (reported, not fixed)
Changed pages and the changed and neighbouring rows were read whole; docs pages also.
- `onboarding.md`, "Recording": "a fact about one stand is scoped to it" is unqualified; 4d's "not production" row is scope `project` (says "not of the stand").
- `questions-to-person.md`, "Try the factory's own ways first": "offer only pass ... or stop"; reconciled only by the new bullet's "beside whatever options this page allows".
- Siblings: grep `production|\bprod\b` over `craft`, `docs`, `data`: no page outside section 6 of the spec opens production by a word. No new find.

## Lines
similar: n/a -- no code
friction: n/a -- no tool a role calls
carry: skipped -- the old card A39 is replaced by the spec of 31.12.2026.

## Claims
- Effect: every brief carrying `part_safety` closes production, and closed questions offer "something else, in your words".
- Least check: render a free brief and read `part_safety`; run row 16 of spec section 8.
- Unproven: no run shows how a model tells production by these words, or acts on own words.

## snag
1. 4h: "store the rest of it by the first command" points to the bullet that says to skip when "a live `denied` row holds it already"; the row about to be ended holds the rest, so a literal stage skips it and loses the no -> the case of row 22 -> in `part_lasting`: "store the rest of it by the first command, though the old row still holds it".

## Needed beyond given
The nine owned files, `assignments.yaml` neighbour rows, `knowledge.go::handedTo`, `dispatch.py::mechanism_paths`, the N2/N3 report for the form.
