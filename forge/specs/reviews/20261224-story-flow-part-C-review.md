# Review of part C, revision r2 (t-11000CWD)

Plan gate at a3bc204a. Code read on `origin/w/story-flow` at 70f772a5. "Seams" is the seams file v4.

## Verdict

- part C r2: blocker -- six text fixes (F1 to F6) before S1's builder copies C1 and C2; the design stands. `failure_class: spec` (F1 comes from section 9, written after the draft; F2 to F6 are gaps found on the merged branch)
- C1 as a copy source: blocker -- field names and types agree with S1-6; the type of `scale`, `cases.form` and the old case's id do not hold (F1, F3, F5)
- C2 as a copy source: blocker -- entered as written it turns CI red (F2) and leaves known words unsaid (F4)
- C3 to C8 against the rulings: fit_with_fixes -- one contradiction, C3 line 4 (F1)
- one road: fit -- no project, language or tool name reaches code; words are data
- universality, the three answers: fit_with_fixes -- C1, C2 and C3 to C8 each carry `project differs`, `free agent` and `harness` (C4 to C8 take `harness` from section 6); two forms a project cannot fill (F1, F3)
- otherwise: fit_with_fixes -- cases tried: scale `lab` (refused, F1); case form `gherkin` (refused, F3); mode `pairing`, kind "team memory", cause "power cut" (kept); severity with no step on the scale (N5); no version control but a patch (`done`); a deleted old test (kept)
- VARIETY: fit_with_fixes -- a refused word stops a write, not a stage; F1 and F3 remove both
- tests planned: fit_with_fixes -- the C1 table holds one expectation Q9 reverses and one token that turns CI red (F1, F2)
- DUPLICATION AND CONSISTENCY: fit -- C1 and S1-6 state the same fields twice by design; compared by script, no difference in names
- CODE QUALITY: none found: C has no code in the thin pass
- class completeness: axes walked: closed word lists in the schema and in code behind it (`rung`, `mode`, `form`, `outcome`), required fields in code, stage leaves against brief texts, the ratchet on data texts.
- probe: none -- a plan gate, no new behaviour

## 1. The four items

1. done as ruled -- C3 later, `project_base` without a key, no `severity_why` debt, `bugs.red_test` by R9.
2. done as ruled -- the `cases` sentence waits for S1-8; paths by R10. The texts themselves need F2, F4 to F6.
3. done as ruled -- the basis is the seams' own (410 s and [private] USD; 460 s and [private] USD); the rate is P's section 8 (3,000 to 5,000 tokens at 60 to 120 s, 0.2 to 0.5 USD). Recomputed: 6,000 to 12,000 tokens give 120 to 288 s and 0.4 to 1.2 USD; the sum 3020 to 3340 s and its price hold. Marked `estimate, not verified` twice.
4. done as ruled -- C-F1 to C-F4, the placements of R8 and the one signature match.

## Findings

**F1. Level words are still a closed list (Q9). Blocking.** `record/fields.go::scalar`, case `rung`, refuses any word outside `levels` that has no `other: ` before it, so scale `lab` is refused and the batch writes nothing. The draft keeps that in five places:
- C1, second bullet under "How a table row becomes a schema row", add: "They are the known words of `checks.scale`, printed in the brief by `SectionForm`; a word outside them is kept. In `record/fields.go::scalar` the case `rung` joins `text` and `list` (S1's builder, step 1)."
- C1, row `scale`: "a word of `levels`, or the project's own word when none fits; `level` stays the project's word".
- C1 `test:`: "scale `other: lab` kept, scale `lab` refused" becomes "scale `lab` kept as written".
- C1 `fixtures`, add: "`TestRefusedStages` expects `rung: outside` to be refused; that row becomes `{"requirement": "REQ-99"}`."
- Section 6, row `checks.scale`: "kept as written; shown under its own name". C2 `plan`: "manual, exploratory or `other: <word>`" becomes "manual, exploratory, or your own word when none fits".

C3 line 4 goes whole (`craft/levels.md` keeps `e2e_ui`), with "4 craft lines" -> "3" in section 2 and "`craft/levels.md` with `e2e_ui` (C3, line 4)" in section 4 -> "`craft/levels.md` keeps `e2e_ui` (Q9)". S1-6 has the same closed form ("another is `other: <words>`, as today"; "its type word stays"): S1's fix, same words.

**F2. C2's texts turn the universality ratchet red. Blocking.** I put the three texts into the branch's `assignments.yaml` in memory and ran `forge/tools/universality.py::file_scan`: new sites `unit`, `integration`, `e2e`, `exploratory` (row `plan`) and `critical`, `major` (row `reds`). Control: the shipped file gives none. With `"default_of": "entry:team_rules"` on the two lines the scan is clean. Add to C2, after "directly before `Why:`":

> The `performer` rows of `plan` and `reds` get `"default_of": "entry:team_rules"` on the line of their `text`, as `free_final` has it: the level and severity words are defaults the project's rules replace. The story golden gets allow rows in `forge/universality-names.json` for the same words, as `golden.json` has them.

These two markers and the golden's allow rows are exclusions that stay; the door `team_rules` exists as a topic in `craft/onboarding.md`. The schema's own marker names `entry:project-test-levels`, which I found nowhere else in `factory/` (control: `team_rules` found): C1 should say `entry:team_rules` there too.
C1's test has the same fault: `e2e` beside the `unit` already in `record_test.go` makes a pair, and the scan reports both. Write scale `unit` in that row.

**F3. `cases.form` is closed in code, and `cases.path` is required. Blocking.** C1 says "No field here has an `enum`. `text` means free text". But `record/files.go::fileShape` refuses a `cases` row with no `path`, and `validForm` takes only `default` or `project:<place>`: a case with form `gherkin` is refused. S1-2 keeps both ("`cases` stays"). Replace the row `checks`, `path`, `place`, `form`, `sha256`:

> `path` is required: a file the factory opens, anywhere under the project's root (R10); a case kept in another system, or given in words, is saved as text under the request's folder and `place` says where it lives. `form` is free text; S1's builder removes `validForm` from `record/files.go` at step 1, and its row `word:Q-1` in `TestLocalFiles` goes.

And state for the whole table: "The record requires no field but `cases.path`; what a row needs beyond it is asked by the brief, later by the predicates."

**F4. Known words and fields nobody tells the performer. Blocking.** S1's slot `leaves` prints field names, types and closed words only. C1 opens `mode`, so its words now stand in no brief; the branch's `plan` text says "automated, by hand, by a person". D-6 later reads `mode: manual`. D-2 needs `title`, `found_by`, `confirmed` from the stage that writes the bug; C2 names none of them.
- `plan`, last clause: "`mode` is auto, manual, person (only a person can do it), none, or your own word; every one but auto and manual has its `why`."
- `reds`, second sentence: "Write one `bugs` row per root cause, by the bug page: `title` (the symptom and where it shows), `steps`, `expectation` with its `source`, `fact`, `repro`, the description in `file`, `found_by` (the stage that first saw it), `confirmed` (repeated, by evidence only, not confirmed), `severity` in the project's word, `scale` critical, major, medium or low, left out when that word stands for none of them, `severity_why` ...", the rest as it is; then "What else the page asks goes into `impact`, `origin`, `build`, `duplicates`, `looked_around`."

**F5. A changed old case has no id or title for the report. Blocking.** D-1 fills `existing[].what` with "the case's id and title". C1 keeps them only in `original`, meant for a supplied case, and C2 asks an old case for `origin`, `where`, `action`, `how`, `lost`. C1 row: "`supplied_by`: who gave a ready case; `original`: the id and title an old or supplied case has of its own, and a supplied one's words". C2 `tests`, after "(a check still needed that nothing makes any more)": "; an old case also keeps its own id and title in `original`".

**F6. A test changed first at `reds` cannot be recorded as changed. Blocking.** C2 `reds` speaks of "a test you changed" and S1-5 has the analyst repair tests, but the stage `reds` leaves no `tests` section, on the branch or in S1-1, and `record/fields.go::body` refuses a section the stage does not leave. An old project test repaired there never gets `origin: existing`, so it is missing from `save.json::existing` (W-649LOQ), which D-1 fills from `tests` and `cases` rows alone. Add to C2 `reds`, after "for a test you changed also `change`, `ground` and `how`": "; an old test you changed also gets its `tests` row, new or revised: `what`, `test`, `origin` `existing`, `where`, `action`, `how`, `lost`". S1-1, row `reds`: optional + `tests`, `links`. Seams section 6 lists that row without them, so the Architect adds the two words there.

Not blocking, same round:

- N1. `readers`: C1 says `["docs_build"]`, S1-6 and P1 say `record`. Take S1's: "`readers` `["record"]`, and `["exit_check", "record"]` for a `ref` or `refs` type". Both pass `walkReaders`, so no test will tell the builder.
- N2. Q11: C1's "every field not named here: the branch's row unchanged" keeps `grounding`. Add "but the reader `grounding` on `checks.requirement` and `checks.then`, dropped at build step 2 (Q11)".
- N3. Q10: section 4, sentence on the answered question, add "S2 writes this with the first later predicate that needs it (Q10); S2's thin `Input.Answered` takes a `questions` id alone".
- N4. Place of the texts: S1's edits, C2 and S1's "before `Why:` add ..." claim the same spot. C2: "after S1-5's own edits, directly before `Why:`". The sentence that S1-5's "Read the developer's change ..." goes is out of date: S1 r2 no longer has it.
- N5. C1, row `severity`, `scale`: add "`scale` is absent when the project's word stands for no step", as D-2 says.
- N6. C2 `tests`, sides: a manual pass is told nowhere to name its sides (neither C2 nor P3 says it), though R9 puts them on `evidence`. Add "A check walked by hand says the same on its `evidence` row." Also "outside sides" needs C6's edge, or a unit test's own collaborator asks for a source: add "A double for the product's own part inside a unit test is no outside side."
- N7. C2 `tests`, "ask the person and leave that check open": in comparison nobody answers. "ask the person where one answers; the check stays open either way".
- N8. `record/edit.go::revision` refuses a later stage's revise of a `cases` row at the same `path`. With R10 the path may be the project's own case file, corrected in place at `reds`. The way round exists (stale, then add). C1's edges should name it, or S1-2 limits the rule to files under the request's folder.
- N9. The draft is 39,887 bytes against a cap of 40,000: the fixes fit only if text goes. First candidate: the first draft's reading trail.

## Seam and class notes

- **S1-6 against C1**: `expectations`, `diff_hunks`, `cases`, `tests`, `links`, `reds`, `bugs`, `checks`: the same field names and types; `levels` and `about_tags` equal. Differences: `readers` (N1) and nothing else; the closed `scale` is in both (F1).
- **P1**: the four side fields are equal; who asks for them on `evidence`: N6.
- **D-2**: names of the severity fields equal; words and `null` step: F4, N5.
- **D-1 `existing`**: `where`, `action`, `how` agree. D-1 says that what was lost is told inside `how`; the merged `free_final` form has a field `lost` of its own, and C1 has it too. C is right; D-1's list needs "`lost`" and loses "with what was `lost` said in `how`". For D's fix round, owner D's designer.
- **S2 N3**: `change_unreadable` comes at step 2, C2 at step 4: order holds.
- **Proposed to the Architect**: the pending reader `docs_build` (C3-5) is in Q11's case: D-2 does not build that tool. Drop it with `grounding` at step 2. `assumptions.kind` in S1-6 stays an enum, with `other`; Q9 reads against it.
- Later nodes: C4 to C8 follow R8, R9 and A2. Names checked present on the merged branch: `exitChanges` (two callers outside tests), `changes.Since`, `changes.hash`, `paths.Place`, `paths.Same`, `opened.Match`, `knowledge.Answers`, `AnswerOf`, `Provisional`.

## 6. Left to the builder's guess

Required or optional (F3); the marker or an allow row (F2); `readers` (N1); the order at `Why:` (N4); what replaces the refused `rung` fixture (F1). Nothing else found.

## Spot-checks

- "none of the non-test code names a renamed or removed field": true for `record` and `exit_check` apart from `resultGap`'s `status`, which S1 changes. Search `Text("`, `List("`; positive control: it finds `requirement` and `then`.
- The branch moved little since 779925c7: in the directories this part touches, only `assignments.yaml` and `golden.json` differ (18 lines each). C's reading of the older copy holds.

## Trail

- Read whole: part C, the seams file, part S1, `factory/RULES.md`; from the branch `record-schema.yaml`, `stages.yaml`, `empty-outcomes.yaml`, `record/{fields,files,trace}.go`, `rows/schema.go`, `exit_check/{check,trace}.go`, `universality-names.json`.
- In part: P (sections 1 to 3, 8), D (sections 1 to 5, the rest by search), S2 (N1 to N4, the rest by search), the frame and both seams reviews by search, FACTORY.md sections 3 and 4, `record/{edit,history}.go`, `record_test.go`, `check_test.go`, `walk_check_test.go`, `universality.py`, the pages test-doubles, bug, levels, red-analysis, onboarding.
- Run in a scratch folder: `python -B probe.py` ->

```
control, shipped file sites not allowed: [] red []
with C2 sites not allowed: ['critical', 'e2e', 'exploratory', 'integration', 'major', 'unit'] red []
fixed sites not allowed: [] red []
record_test + scale e2e ['e2e', 'unit']
```

- Not checked: no Go test was run; the text of the owner's words; the later nodes beyond their agreement with the rulings.
