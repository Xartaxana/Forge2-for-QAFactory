# N4 edit of 01.01.2027: build report (t-11834RDB)

Commit ba58e1e90, branch `w/t-11834RDB`. 16 replacements, taken from the n4 spec by a script; each Old counted exactly once before any write.

## Items
- DONE 4a `part_safety`, one paragraph (`factory/data/assignments.yaml`).
- DONE 4d `factory/craft/onboarding.md`: both bullets, the "Recording" clause. "How checked" line was already there.
- DONE 4f: `no-environment.md`, `privacy.md`, `security.md`, `bug.md` (two).
- DONE 4g: `docs/knowledge.md` (paragraph, `allowed` item), `docs/safety.md`.
- DONE 4i `part_acts`, DONE 4j `part_lasting` (same data file).

Only rows `part_safety`, `part_acts`, `part_lasting` differ (90 rows before and after; 3 lines changed). No Cyrillic in `factory/` (python scan, control true). No spec mark in `factory/`.

Words, `str.split()` on the decoded row, script reading the file before and after: `part_safety` 750 -> 750; production paragraph 191 -> 191.

## Witness
`cd factory && go vet ./... && go test -count=1 ./tools/rows ./tools/free ./tools/pages_check ./cmd/factory`:

    ok  factory/tools/rows 0.306s
    ok  factory/tools/free 21.527s
    ok  factory/tools/pages_check 0.231s
    ok  factory/cmd/factory 0.765s

`ci.py --local --head HEAD` on ba58e1e90: exit 0, 17 `ok` lines, no FAIL; jobs with `local: false` did not run.

## RULES.md walk
- Minimal code: text only.
- Refusals and doors: looking on production has a door (the person's word); a change has none, a safety limit.
- Text shown to a person: Q1/Q2 options word for word from 2.1.
- Contracts between code and roles: no code reads the wording.
- Identity and evidence: no new state; rows end by the existing commands.
- Delivery and reporting: undone work stays named.
- Measurement and money: word counts unchanged for `part_safety`; other rows and pages grew, not measured.
- Writing factory code: terse; no escapes by heredoc in `factory/`.
- Universality: the stage judges signs; no list in code.
- One action, one way: one home in `part_safety`; pages ask, docs describe.
- Continuity: producers and readers in one commit.
- Changing the factory: this walk.

## Still contradicts, read beside neighbours (not fixed)
1. `part_acts`, `denied`: "for good, then each no it named is ended" against the new "On production a yes opens looking alone" and `part_lasting` (a `denied` row ends only if it forbids looking on their word).
2. `part_acts`: "do not ask about it ... Only when the request itself asks for this act" against `part_safety` "needs a look without that word ... ask once", for a look needed but not asked, with an "it is production" row. Spec 2.3 gives precedence for a change only; no brief text gives it.
3. `docs/safety.md`, "What you forbade for good ... not to ask again, unless a request itself asks for it": same case as 2.
4. `part_safety`, later paragraph: "put it into `questions_open`" and "ask first when the request cannot be finished without it" against "ask for no change"; only "whatever ... this brief says" settles it.
5. `onboarding.md`: "Production is closed without asking" and "I stay away from production without asking" omit the look by word (true, unqualified).

Siblings "a second ask after answer b" or "closed to looking whatever the word": none found in `factory/` (`I still ask`: 0 files now, 1 hit in HEAD~1 onboarding.md as control).

## dispatch check: clean
(1) Old texts on the branch, once each: holds. (2) Fit; no test or `golden.json` pins a replaced phrase (control `You are the planner`: 3). (3) Outside owns: none. (4) `factory/data/assignments.yaml (MECH)`; others: none.

similar: n/a -- no code
friction: n/a -- no tool a role calls
Card lines: 0 added, 0 removed; estimate 0. No Go changed, staticcheck not run. carry: skipped by dispatch. No new choice beyond the spec's; no new config key.

## Needed beyond given
The eight owned files, `golden.json`, `dispatch.py::mechanism_paths`.

## Fix round (F1 to F3 of the code review)

Commit 449ba417a. Six replacements, taken from the verdict file by a script; each Old counted once (in its row and its file) before any write.

- DONE F1 `part_acts` and `part_lasting` (`factory/data/assignments.yaml`).
- DONE F2 `part_safety`, two places (same file).
- DONE F3 `factory/docs/safety.md`, two places.
- F4 (`forge/FACTORY.md`) and the spec: the Lead's, not touched.

Rows 90 before and after; only `part_safety`, `part_lasting`, `part_acts` differ. Words, `str.split()` on the decoded row, before -> after: `part_safety` 750 -> 750; production paragraph 191 -> 191.
Against the spec, unescaped: the 4a paragraph, both 4i places, the 4j option clause and line, both 4g `docs/safety.md` passages: equal (control, a line with one extra character: not found).

Witness, after the last edit: `go vet ./... && go test -count=1 ./tools/rows ./tools/free ./tools/pages_check ./cmd/factory`:

    ok  factory/tools/rows 0.178s
    ok  factory/tools/free 22.241s
    ok  factory/tools/pages_check 0.263s
    ok  factory/cmd/factory 0.838s

`ci.py --local --head HEAD` on 449ba417a: exit 0, no FAIL; the log ends `ok   run-sums`, `not built: 0`; jobs with `local: false` did not run.

RULES.md walk: Minimal code: text only. Refusals and doors: the look's door (the person's word) is no longer shut by `part_acts`; a change has none, a safety limit. Text shown to a person: one ask, as `part_safety` gives it. Contracts between code and roles: no code reads the wording. Identity and evidence: rows end by the existing commands. Delivery and reporting: undone work stays named. Measurement and money: `part_safety` unchanged in words; `part_acts` and `part_lasting` grew. Writing factory code: no escapes added, no reformatting. Universality: signs and words are judged by the stage. One action, one way: `part_acts` points at the one ask ("as above"). Continuity: rows and docs in one commit. Changing the factory: this walk.

dispatch check: clean. (1) each Old once: holds; the spec holds the new texts: holds. (2) fit; `golden.json` pins none of the replaced phrases (0 lines; control `You are the planner`: found). (3) none. (4) `factory/data/assignments.yaml (MECH)`; others: none.

Effect claimed: a brief no longer shuts a look the person's word opens, and counts a stand the person calls production. Least refuting check: a measuring run on rows 16, 20, 23, 25. Unproven: how a model behaves over these texts.

similar: n/a -- no code
friction: n/a -- no tool a role calls
Needed beyond given: the owned files, the spec's passages 4a, 4g, 4i, 4j.

## Round 3, the re-spec

Section 2 of `forge/specs/20270101-access-denials-n4-4i-respec.md`, four replacements in `factory/data/assignments.yaml`.
Old and New were taken from its code fences by a script, raw text; each Old counted once (data file and all of `factory/`) before any write.

- DONE 2.1 `part_safety`, the production paragraph: "keep off" holds, answers of this request are read first, no second ask for what is settled.
- DONE 2.2 `part_acts`: the `denied` line ends at "it stays undone."; a new Production line after the `allowed` line.
- DONE 2.3 `part_acts_last`: a yes to look beside a no to change, or to look without their word, both hold.

Words, `str.split()` on the decoded row, the count command of the re-spec's section 7, before -> after:
`part_safety` 750 -> 750; `part_acts` 478 -> 464; `part_acts_last` 245 -> 269. Production paragraph after: 191.
Rows 90 and 90; only those three differ (3 lines changed). Cyrillic in the new texts: 0 (control: 1).

factory/RULES.md, headings this diff touches:
- Refusals and doors: looking has a door (the person's word), and "keep off" closes it; a change on production has none, a safety limit.
- Text shown to a person: the three options of the one question are unchanged.
- Delivery and reporting: what stays undone is named with why.
- Measurement and money: `part_safety` +0 words, `part_acts` -14, `part_acts_last` +24; effect on a model not measured.
- Writing factory code: JSON escapes kept as the spec writes them, nothing reformatted.
- Universality across projects: the stage reads signs and words; no list in code.
- One action, one way, everywhere: when to look and ask stands in `part_safety`; `part_acts` points at it.
- Changing the factory: this walk.

Nonblank code lines: 0 added, 0 removed. `estimate: none`.

Witness, after the edit: `go vet ./...` exit 0; `go test -count=1 ./tools/rows ./tools/free ./tools/pages_check ./cmd/factory`:

    ok  factory/tools/rows 0.223s
    ok  factory/tools/free 24.010s
    ok  factory/tools/pages_check 0.273s
    ok  factory/cmd/factory 0.840s

`ci.py --local --head HEAD` runs after the commit that holds this section: its tail is in the hand-back.

dispatch check: clean. (1) each Old once: holds; `golden.json` pins none of the replaced phrases (control `You are the planner`: found);
`part_safety` is rendered before `part_acts` (`factory/tools/free/run.go`). (2) fit. (3) none; the spec and `forge/FACTORY.md` are the Lead's.
(4) `mechanism:` not printed; `factory/data/assignments.yaml (MECH)`.

similar: n/a -- no code
friction: n/a -- no tool a role calls
Needed beyond given: the owned files, `run.go`, `golden.json`, `dispatch.py::mechanism_paths`.

## Round 4, the third review's swaps

Eight Old/New pairs of `forge/specs/reviews/20270101-access-denials-n4-edit-code-review-3.md` (F7 to F14) in `factory/data/assignments.yaml`.
Taken from the verdict file by a script, raw text; each Old counted once just before its replacement.

- DONE F9, F10, F11, F13: four swaps in `part_safety`.
- DONE F7, F12, F13: two swaps in `part_acts`.
- DONE F8: one swap in `part_lasting`.
- DONE F14: one swap in `part_acts_last`.

Words, `str.split()` on the decoded row, before -> after:
`part_safety` 750 -> 750; `part_acts` 464 -> 555; `part_lasting` 657 -> 681; `part_acts_last` 269 -> 269. Production paragraph 191 -> 191.
Rows 90 and 90; only those four differ. Cyrillic in the added text: 0 (control: 1).

factory/RULES.md, headings this diff touches:
- Refusals and doors: a look has a door (the person's word, also a later reply over "keep off"); a change on production has none, a safety limit.
- Text shown to a person: the one question now names the `denied` row in words; one new ask, before a change on a stand the request calls something else.
- Contracts between code and roles: the stage reads `at` in the question's `<n>.json`, as the verdict gives it; no code reads the wording.
- Delivery and reporting: what stays undone is named with why.
- Measurement and money: `part_acts` +91 words, `part_lasting` +24, the other two +0; effect on a model not measured.
- Writing factory code: JSON escapes kept as the verdict writes them, nothing reformatted.
- Universality across projects: the stage reads signs and words; no list in code.
- One action, one way, everywhere: the general ask stays in `part_safety`; `part_acts` adds the one case of an older `denied` row.
- Changing the factory: this walk.

Nonblank code lines: 0 added, 0 removed. `estimate: none`.

Witness, after the edit: `go vet ./...` exit 0; `go test -count=1 ./tools/rows ./tools/free ./tools/pages_check ./cmd/factory`:

    ok  factory/tools/rows 0.208s
    ok  factory/tools/free 21.861s
    ok  factory/tools/pages_check 0.249s
    ok  factory/cmd/factory 0.827s

`ci.py --local --head HEAD` runs after the commit that holds this section: its tail is in the hand-back.

dispatch check: clean. (1) each Old once: holds; `golden.json` pins none of the replaced phrases (control `You are the planner`: found).
(2) fit. (3) none; the spec and `forge/FACTORY.md` are the Lead's. (4) `mechanism:` not printed; `factory/data/assignments.yaml (MECH)`.

similar: n/a -- no code
friction: n/a -- no tool a role calls
Needed beyond given: the owned files, `golden.json`.

## Round 5, by the Lead: F15 and F16 of the last review

Two swaps in `part_acts`, in the critic's words, applied by script, each Old counted once: 555 words to 564. No other row moved; nonblank code lines 0/0. factory/RULES.md: the walk of round 4 holds, the same row and the same kind of text.
