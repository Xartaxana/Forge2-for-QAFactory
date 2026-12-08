# Spec walk, phase 4: craft cards A31-A35 (part 10) -- designer draft r1 (t-9634; r0 t-9617, 08.12.2026)

## Revision r1
Fix round of verdict t-9625 (B1-B4, S1) under seams U1, U3, U9, U12: section 11.

Brief: `forge/specs/20261208-spec-walk-p2-4-brief.md` row p4, its section 3 rows A31-A35, seams T1-T7; plan `forge/specs/20261208-spec-walk-light-plan.md` v6 (rulings А-Л, decisions 1-10); seams S1-S12. Base: branch w/merge-20261208, commit cd2b6e0; file `forge/specs/20261126-forge2-light-factory-spec-part10.md` (below "part 10"). "Old" = a quote found once in part 10 at the base (Grep count 1 each, trail); "New" = its full replacement; "insert after" = the named line stays byte-identical and the new lines follow it. Card ids and headings stay.

Manifest
- task: t-9634 (r0: t-9617); role: designer; owns: this file only; handoff: this path
- designer: this draft (r1)
- manifest-skip: builder `test:` tables -- no builder node: spec text only; the cards' test lines are amended in section 2
- manifest-skip: `forge/specs/recon/20261208-spec-walk-rulings.md` -- phase 5 file; section 3 is its input

## 0. Contradictions noticed in the brief

1. Brief rule 2 lets p4 write "the cards of your row"; part 10 sections 1 (FORM, KEYS, E1-E5, checks, variety) and 6 (Readers) are the common text of A31-A35 only, each card naming E1-E5 as its edges: written here (P1-P9, P50-P52); Q4, ruled (a) by U12.
2. p1c section 5 puts A34 under "unchanged beyond `other`"; the brief lists "p1c A34": taken as that line.
3. PL15 names `docs_build.py` the writer of `left_incomplete`; after ruling З `docs_build.py facts` writes only the facts file (p1a 3.3): fork Q2, ruled by U3 (the `report` performer).
4. p1a 3.3 keeps a "Factory defects" facts list; PL15, PL16 (W-235) take that section out of what the person reads: Q3, closed by p2c PL9 (b), (c) (U12).
5. The inventory summary says A33 9, A35 9; its table holds 10 and 10. Section 3 has one row per table line (36).

## 1. Frame of this draft

**Variety walk** (frame section 1): axis 3 changes (the project's test norms first, a contradiction a question: A32, A34 L7, A35 L5); axis 5 changes (standing instructions first: A31); axis 6 changes (bug form and place, severity words: A35); axis 7 changes (accounts the project's way first: A33 L3, A35 L5); levels (frame 2a, ruling Д: A32 L18, L20); axes 1, 2, 4, 8-13: no change; narrows: none. The full text is P7.

**Invariants touched**: AR-1/AR-2 (no row read by a language, runner, tracker or harness name); AR-10 (told at entry); AR-23/AR-28 (named reasons, never a pass; Not proven listed); AR-29/P27 (code gives facts, the critic judges the document); P5, AR-6 (routes); P16, P19 (rungs); P21 (three outcomes, Left to you whole); P24; P26; W-353 (no row budget). RULES lines: "Every form of the factory is a default" (levels, severities, templates, places; a contradiction with testing logic is a question); "Every factory node answers two questions" (each card gains `project differs:` and `free agent:`); "Closed variety lives in data" (severity is no longer closed variety); "A discrepancy with a requirement has a road" (bug form, F23 as applied); "Writing factory code" start-load line (a project's texts outside the sum, E2); "Open variety is a role's judgment" (no refusal on an unknown word).

**Checks added or altered** (owner; class):
- `bugs.severity`: the r1 shape check (`enum_from: severities.yaml`) leaves; any word or none accepted (data; none -- removed). P4.
- Not proven, Not critiqued, Left to you items of A33, A34, A35: listed by code in the facts (data; xref) and held by the document in any form (judgment: the G6 critic, accepted at G6.P by the person; P27). P5, P6.
- A34 L8: a test result the agent brings -> C4-4's two roads: `command_from: agent` gets the critic's one re-run; a `record` run is proven only by evidence the critic opens, else kept and shown "by the agent's word, no proof", a green "not proven" with its command, a suspected bug at G5.P with its steps (W-383); a probe replaces neither (judgment: critic at G4; C4-4's one text, T5, U1).
- No gate row is added: frame section 3 holds 40 rows since X7, with part 4-3's five 45, exactly the `gate_rules` ceiling 45 of `forge/budgets.json` (the Lead's measurement, apply review S-a; my Grep `^\| (G[0-9]|X[0-9]|D[0-9])[^ ]* \|` on the frame: 39, plus W1 = 40). A new gate row here would pass the ceiling: a fork for the owner, never added.

**DoD of the application**: each Old found once at the applier's base (`grep -F -c`); `python -B forge/tools/refs.py check` green; `grep -c -E '^### A3[1-5] '` on part 10 = 5 before and after; `grep -c 'project differs:'` = 1 in each of A31-A35; no gate row added (frame section 3 row count 40 unchanged); `wc -c` of this draft at most 40,000.

## 2. Changed passages (part 10)

### 2.1 Section 1 (common text of A31-A35)

P1. Old: "(the owner's budget: frame 39, with part 4 44, budget 45 -- this part adds none)"
New: "(the owner's budget: frame section 3 holds 40 rows since X7, with part 4-3's five 45, exactly the `gate_rules` ceiling 45 of `forge/budgets.json` -- this part adds none; a new gate row here would pass the ceiling and goes to the owner as a fork, never added silently)"

P2. Old: "one optional bug field pair and its word list (F213)"
New: "one optional bug field pair, `severity` taking the project's word, its default words in the default form `export-bugs.md` (F213 as ruling Д reads it)"

P3. Old: "C3-5 print rules (Not proven, Not critiqued, Left to you)"
New: "C3-5 facts items of `docs_build.py facts` (Not proven, Not critiqued, Left to you) and default-form items of `export-bugs.md`, written into the document by its performer (T3)"

P4. Old: "| `bugs.severity` is a word of `severities.yaml` | A35 (C3-1, F213) | data | shape |"
New: "| `bugs.severity` and `severity_reason` accepted as any words or absent: no refusal, no debt (ruling Д; the r1 shape check leaves) | A35 (C3-1, F213) | data | none (removed) |"

P5. Old: "| a waived test whose red is not `product_bug` and which ends green prints under Not proven, never Proven | A34 (C3-5) | data | xref |"
New: "| a waived test whose red is not `product_bug` and which ends green is listed in the facts' Not proven list, never Proven; the report holds it in any form | A34 (C3-5) | data (facts), judgment (G6 critic, P27) | xref |"

P6. Old: "| an obligation whose test has a live `flaky` red prints under Not proven, never Proven; an obligation closed by a new reason is named under Not proven | A33 (C3-5, F217) | data | xref |"
New: "| an obligation whose test has a live `flaky` red is listed in the facts' Not proven list, never Proven; an obligation closed by a new reason is named there; the report holds both in any form | A33 (C3-5, F217) | data (facts), judgment (G6 critic, P27) | xref |"

P7. Old: the one line starting "variety: none -- page lines, closed word lists and data rows;" (it ends "(AR-1, AR-2).").
New: "variety: axis 3 -- test-writing norms, layout, parametrisation and markers are the project's (knowledge entries with links, C3-6), read first and followed; a norm that contradicts testing logic is a question with the reason (A32 L13, L14, L19; A34 L7; A35 L5; ruling В); axis 5 -- standing instructions on sources read first (A31 L8, W-359); axis 6 -- bug form and place the project's, else the default form; severity words the project's, else the default words (A35; ruling Д); axis 7 -- accounts and data the project's way first, key `stand` (A33 L3); levels -- the project's level words mapped by the performer to rungs (A32 L20, C2-3 K5); axes 1, 2, 4, 8-13: no change; narrows: none. No row is read by a language, runner, tracker or harness name (host capabilities are profile data, C4-5); the fit of a technique to a surface is the performer's judgment (AR-1, AR-2)."

P8. Old: "the window, C3-2 exit 3) -> the builder merges rules"
New: "the window: rows by reference, C3-2, frame axis 11) -> the builder merges rules"

P9. Old: "a context over the window -> `no_move`, never cut (invariant: no carried row silently disappears; no builder raises a ceiling)"
New: "a context over the window -> rows by reference (C3-2), never cut and never a refusal; a project's own texts stand outside the start-load sum (factory/RULES.md, Writing factory code) (invariant: no carried row silently disappears; no builder raises a ceiling; no builders' limit binds a project's texts)"

### 2.2 Card A31

P10. Old: "`requirements`: linked work and every attachment of a kept source read"
New: "`requirements`: the person's standing instructions on where sources live (knowledge entries, W-359; frame axis 5) read first; linked work and every attachment of a kept source read"

P11. Old: "a story with no acceptance criteria -> L2's bullet (requirements from description, comments, attachments, links, diff), no empty outcome invented"
New: "a story with no acceptance criteria -> L2's bullet (requirements from description, comments, attachments, links, diff) and any further source the project keeps (its knowledge entries with links, C3-6), no empty outcome invented"

P12. Insert after the line starting "- rows: 58 = C 44, D 13, X 1.":
"- project differs: sources and routes -> the performer finds them (P5, AR-6), the person's standing instructions read first (W-359); a requirement source outside L2's list -> read when the project keeps it; questions -> C4-3's form in the story's words; page rules, anchors, `stages.yaml` sets -> n/a -- package-internal."
"- free agent: no -- a free agent reads the same sources by the same authorized routes; the pages add the controls a free agent skips under load (an absence with its search, both quotes of a contradiction), at no gate."

P53. A37's text A (`forge/specs/20261203-requirements-completeness-draft.md`, Amendment texts, item A: intro, L8, L9, L17) applies by pointer as A37's fix round leaves it; no copy here; anchors disjoint from P10-P12 (S1; A37 Q8 (a), U12).

### 2.3 Card A32

P13. Old: "`check-selection` and `test-code`: search the project's tests and checks first;"
New: "`check-selection` and `test-code`: the project's test-writing norms (a knowledge entry with its link, C3-6) are read first and followed; a norm that contradicts testing logic is a question with the reason (C4-3); search the project's tests and checks first;"

P14. Old: "`test-code`: one setup and action is one parametrised test whose parameter id names the case;"
New: "`test-code`: within the project's norms (L13), one setup and action is one parametrised test whose parameter id names the case -- where the framework has no parameters, its own equivalent that keeps each case's name and failure apart;"

P15. Old: "| D | a new word -> refused by the closed sets (C3-1 `add`);"
New: "| D | a word outside a record vocabulary -> `other: <words>`, provisional (X6), never refused; the project's level word stands in `level`, never refused (C3-1, ruling Д); only an enum of states or modes outside its set is refused by `record.py add`, with its door;"

P16. Old: "an end-to-end check names its risk; a level with no reason is a finding (P16, P19; the one list stays C3-1's)"
New: "an end-to-end check names its risk; a level with no reason is a finding (P16, P19); the check's `level` is the project's level word, mapped by the performer to a `rung` of C3-1's default `levels` (`levels` page, C2-3 K5); a project with no level a check needs (no e2e) -> a question with the reason (C4-3), then the answer followed and recorded"

P17. Old: "an element stage 2 saw missing is a failing test with a placeholder locator, never a skip;"
New: "an element stage 2 saw missing is a failing test with a placeholder locator, never a skip (the project's known-failure marker serves when its run still reports the test failed; a norm to skip it is a question with the reason);"

P18. Old: "`tests` meets it as a missing Given (the residual F216 closes)."
New: "`tests` meets it as a missing Given (the residual F216 closes); a project norm against testing logic (skip what is missing, no negative checks) -> a question with the reason, the rows resting on it held (C4-3 `holds`), the work goes on, the answer followed and recorded (invariant: a found practice is followed without a question; only a contradiction with testing logic is asked, factory/RULES.md, Every form of the factory is a default)."

P19. Insert after the line starting "- rows: 84 = C 56, D 26, X 2.":
"- project differs: test-writing norms, file layout, parametrisation form, markers -> the project's norms (an entry with its link, read fresh) first; a contradiction with testing logic -> a question with the reason; level words -> the project's, mapped to rungs, a missing level -> a question (C2-3 K5); techniques -> the performer's judgment; `deviation:` and `precondition:` words, `findings`/`assumptions` rows -> n/a -- package-internal."
"- free agent: no -- a free agent follows the project's norms too; the pages add design self-checks the G3 critic already reads, with no extra launch."

### 2.4 Card A33

P20. Old: "C3-5 test_report "Not proven" + every obligation closed by L12's or L13's reason, by name (t-1977 F15), + every obligation whose test has a live `flaky` red, with its mechanism, never under Proven, a later green included (L10, F217 (a))"
New: "C3-5 facts items (`docs_build.py facts` Not proven list, T3): every obligation closed by L12's or L13's reason, by name (t-1977 F15), and every obligation whose test has a live `flaky` red, with its mechanism, never under Proven, a later green included (L10, F217 (a)); the `test_report` performer writes both in the form taken, the G6 critic checks them against the facts (P27)"

P21. Old: "the two reasons close a debt like any named reason (frame 2c) and the report names each obligation so closed under Not proven"
New: "the two reasons close a debt like any named reason (frame 2c) and the facts' Not proven list names each obligation so closed, which the report holds in any form"

P22. Old: "K5 Not proven lists a live `flaky` red with its mechanism"
New: "K5 the facts' Not proven list holds a live `flaky` red with its mechanism"

P23. Old: "an existing record only on a shared seeded stand; no account: create one with a generated name, never a global admin;"
New: "an existing record only on a shared seeded stand; accounts and data the project's way first -- key `stand`'s account (person-only, S10) or the project's seeding practice found (A32 L10) -- and with neither: create one with a generated name, never a global admin;"

P24. Old: "never a new word (invariant: no reason closes with weaker needs than the one it would duplicate)"
New: "never a new word; a stop none of them fits -> `other` with words, provisional and routed (X6), never refused (ruling Д) (invariant: no reason closes with weaker needs than the one it would duplicate)"

P25. Old: "would this test go red on the build before the change;"
New: "would this test go red on the build before the change (with no such build -- a new product, no history -- that is said, and the next question carries the weight);"

P26. Old: "added: test_report Not proven lists each obligation whose test has a live `flaky` red"
New: "added: the facts' Not proven list (C3-5, shown in the report in any form) holds each obligation whose test has a live `flaky` red"

P27. Insert after the line starting "- rows: 78 = C 56, D 22, X 0.":
"- project differs: accounts and data -> the project's way, key `stand` (account person-only, S10), else generated; another stand or device -> key `stand`; test-code shape -> the project's norms (A32 L13); no build before the change -> said; reasons, results `not_reached`, summary `unknown` -> the factory's record language, closed with `other` (ruling Д, И)."
"- free agent: no -- a free agent walks and writes tests the same way; the factory adds named reasons that never read as a pass and the Not proven listing (AR-28)."

### 2.5 Card A34

P28. Old: "C3-5 test_report Not proven + "repaired after red, never probed" (L10), Not critiqued + the notes (L3)"
New: "C3-5 facts items (T3): the Not proven list + "repaired after red, never probed" (L10), the Not critiqued list + the notes (L3), written into the report by its performer in the form taken"

P29. Old: "K5 a `critic_findings` row written `to_report` -> no fix round, no shortfall, printed under Not critiqued;"
New: "K5 a `critic_findings` row written `to_report` -> no fix round, no shortfall, listed in the facts' Not critiqued list;"

P30. Old: "notes over the report's row budget -> C3-5's "and N more" (no new limit)"
New: "notes -> listed whole in the facts' Not critiqued list (C3-5: no row budget, no cut, W-353)"

P31. Old: ""our marker", `tests[].provisional`, `qa-provisional: P-n` -> dropped: forge 2 has no marker or provisional-row form (a mock's home is A7);"
New: ""our marker", `tests[].provisional`, `qa-provisional: P-n` -> dropped as factory forms: forge 2 has no marker or provisional-row form (a mock's home is A7); the project's own markers (a quarantine or known-failure tag, by its norms, A32 L13) are its practice: read, and judged against the requirement like any test;"

P32. Old: "read every test first, then probe; never rerun a green the record holds;"
New: "read every test first, then probe; never rerun a green `run_tests.py` ran from key `commands`; the exceptions are C4-4's one text (T5): a run with `command_from: agent` gets the critic's one re-run of a test it picks, a `record` run is proven only by its evidence, which the critic opens, and with none is kept, shown "by the agent's word, no proof" (W-383); a probe replaces neither;"

P33. Insert after the line starting "- rows: 45 = C 13, D 29, X 3.":
"- project differs: the project's markers and review norms (entries with links) -> read as its practice, followed where they weaken no frame rule (E3); round limit -> A13 `fix_rounds_max`, a factory loop threshold whose door keeps the work and names the rest (ruling К); a test result the agent brings -> C4-4's two roads (T5): `command_from: agent` re-run once by the critic, a `record` run proven only by its evidence, else kept, shown "by the agent's word, no proof" (W-383); criteria entries, note rows, `observed_red` -> n/a -- package-internal."
"- free agent: no -- a free agent has no second reader; the critic's notes add what was not looked at and cost no round."

### 2.6 Card A35

P34. Old: "C3-1 `bugs` optional fields `severity` (`enum_from: severities.yaml`) and `severity_reason` (the damage: who loses what, t-1978 F9); NEW `f/data/severities.yaml` (under C3-1: `id`, `words`; blocker -- data or money lost; critical -- access lost; major -- a flow blocked; minor -- degraded or cosmetic);"
New: "C3-1 `bugs` optional fields `severity` (text: the project's severity word when it keeps a scale -- a knowledge entry with its link, C3-6 -- else a default word; never refused, never a debt; ruling Д) and `severity_reason` (the damage: who loses what, t-1978 F9); the default words stand once, in the default form `export-bugs.md` (C3-5): blocker -- data or money lost; critical -- access lost; major -- a flow blocked; minor -- degraded or cosmetic; no `severities.yaml` (seams U12); a project bug template found is an entry with its link and is the form used, the factory template the default (ruling А with В); default-form items:"

P35. Old: "C3-5 test_report Left to you: one item per left entry of four kinds (L15)"
New: "C3-5 facts item: the Left to you list, one item per left entry of four kinds (L15), written whole into the report by its performer in any form (P21)"

P36. Old: "`severity` is told and exported and required at no exit until the owner says so (verdict T17)"
New: "`severity` is told and exported in the project's words or the default words, and required at no exit until the owner says so (verdict T17)"

P37. Old: "C:/QAFactory/forge2-repo/factory/data/severities.yaml, C:/QAFactory/forge2-repo/factory/tests/test_record.py (C3-1); C:/QAFactory/forge2-repo/factory/templates/, C:/QAFactory/forge2-repo/factory/tools/docs_build.py, C:/QAFactory/forge2-repo/factory/tests/test_docs_build.py (C3-5); C:/QAFactory/forge2-repo/factory/tests/test_export_md.py (C4-8); "
New: "C:/QAFactory/forge2-repo/factory/tests/test_record.py (C3-1); C:/QAFactory/forge2-repo/factory/templates/, C:/QAFactory/forge2-repo/factory/tools/docs_build.py, C:/QAFactory/forge2-repo/factory/tests/test_docs_build.py (C3-5); "

P38. Old: "K4 `record.py` accepts `severity: major`, refuses `severity: huge` naming `severities.yaml`, accepts a bug with none;"
New: "K4 `record.py` accepts `severity: major`, `severity: huge` (a project's word) and a bug with none alike, never refused;"

P39. Old: "K6 the bug export prints the severity (or `severity: not set`), `Impact:` (or `Impact: not stated`), the answer id and `no red test: <why>`;"
New: "K6 the default form `export-bugs.md` holds the severity line (or `severity: not set`), `Impact:` (or `Impact: not stated`), the answer id and `no red test: <why>` (C3-5 template test); the facts give per bug draft its record fields and the `no red test` why; a bug in the project's template holds steps, expectation and source, fact, evidence and repro (G5.3, C2-5), judged at G5.P and G6.C;"

P40. Old: "K8 Left to you holds one item per left entry of the four kinds"
New: "K8 the facts' Left to you list holds one item per left entry of the four kinds"

P41. Old: "`severities.yaml` absent -> `rows.py load()` refuses naming it and card A35 (C3-2 K4);"
New: "a project with no severity scale -> the default words; a project word outside them -> recorded and exported as is (invariant: a project vocabulary replaces the default with no factory change); a project bug template with no place for severity, `Impact:` or the red test -> written in its style where it allows, never a refusal or a debt;"

P42. Old: "`f/tests/test_record.py` row severity {word, unknown word refused naming the file, absent} | theme T17; F213; `f/tests/test_export_md.py` row bug export {severity or not set, Impact or not stated, answer id, no red test with its why} | themes T15, T17; t-1978 F9, F13;"
New: "`f/tests/test_record.py` row severity {a default word, a project word, absent: all accepted} | theme T17; F213, ruling Д; `f/tests/test_docs_build.py` rows default form `export-bugs.md` {severity or not set, Impact or not stated, answer id, no red test with its why} and facts per bug draft {the `no red test` why} | themes T15, T17; t-1978 F9, F13;"

P43. Old: "credentials live in the environment the runner reads, never in a test; a remedy names variables, never a value;"
New: "credentials live where the project keeps them -- the environment the runner reads, its secret store or CI variables (key `stand` secret names, person-only, S10) -- never in a test or the record; a remedy names the variable or store entry, never a value;"

P44. Old: "is not yours: put your check in a new file beside it;"
New: "is not yours: put your check in a new file beside it, named and placed by the project's norms (A32 L13; a norm forbidding it is a question with the reason);"

P45. Old: "| C | `bug`: `P/bug-reporter` § Where bugs hide at this stage, 7 bullets (31-37)"
New: "| C | `bug`: a project bug template found is an entry with its link (C3-6) and is the form used, the factory's `export-bugs.md` the default (ruling А with В; factory/RULES.md, Delivery and reporting); `P/bug-reporter` § Where bugs hide at this stage, 7 bullets (31-37)"

P46. Old: "provenance -> `export-bugs.md` (C4-8)"
New: "provenance -> the bug's default-form item (`export-bugs.md`, C3-5; `export_md.py` leaves, C4-8)"

P47. Old: "four kinds, each built by code into Left to you:"
New: "four kinds, each listed by code in the facts' Left to you list (C3-5) and written by the performer into the report:"

P48. Old: "with no round left the report is built on what exists, the gap named under Factory defects (a: `left entry`)"
New: "with no round left the report is written on what exists, the gap named under Not proven in the story's words (what is missing for which requirement), and written as a `factory_findings` row `kind: left_incomplete` (kinds by p2c's list, T1) by the `report` performer through `record.py` (PL15 as ruled by seams U3) (a: `left entry`)"

P49. Insert after the line starting "- rows: 71 = C 39, D 22, X 10.":
"- project differs: bug form and place -> the project's template and place (found, or the person's word), else `export-bugs.md` under the story folder (factory/RULES.md, C2-5); severity words -> the project's scale, else the default words (ruling Д); duplicate-search route -> the performer's (AR-6), a missing search named; credentials -> where the project keeps them; branches and commits -> the project's rules (an entry with its link), never a branch switch in a shared tree; report form -> C3-5 (word, found form, default); `dearest_stage` view, `factory_findings` kinds -> n/a -- package-internal."
"- free agent: no -- a free agent files bugs in the project's template too; the factory adds the record row, the person's G5.P before anything goes out, and the facts the critic checks the report against."

### 2.7 Section 6 (Readers of part 10)

P50. Old: "`export_md.py` (template prints severity: changes in its template)"
New: "the performer's bug in the form taken (C3-7; `export_md.py` leaves, C4-8)"

P51. Old: the one line "- `f/data/severities.yaml` (new): `record.py` (enum), `rows.py load()` and W1, `export_md.py` by template, `bug` page by citation."
New: "- `f/data/severities.yaml`: not created (ruling Д; the default words stand in `export-bugs.md`, A35; seams U12)."

P52. Old: "`run_stage.py` (calls it at preview and build), `export_md.py` (templates)"
New: "`run_stage.py` (calls `facts`, frame 2c ORDER), `context.py` (prints the default forms, C3-2, S7)"

## 3. Ruling rows (one per t-9214 table row of A31-A35)

| card / item | ruling | kept / changed / left: why |
|---|---|---|
| A31 L1/L8 sources | Б | changed: standing instructions read first (P10); the G1 door stays (P5) |
| A31 edges L2's list | В | changed: a source the project keeps is read (P11) |
| A31 L9 route | В | kept: the route is already the performer's (AR-6) |
| A32 intro/L1 techniques | В | kept: craft text; the project's norms come first by L13 (P13) |
| A32 L4 precondition words | И | kept: record words; the giver may be the check, key `stand` or a question |
| A32 L14 parametrised test | В | changed: within the project's norms; a framework without parameters keeps cases apart (P14) |
| A32 L19 placeholder locator | В | changed: the project's known-failure marker serves; a norm to skip is a question (P17) |
| A32 L20 lowest level | Д | changed: project level word mapped to a rung; a missing level a question (P16) |
| A32 L11 regression yes/no | И | kept: content of the hand-over (P24), judgment text, no form |
| A32 L15 deviation words | И | kept: internal record words |
| A32 L18 new word refused | Д | changed: `other`, level word never refused; only state enums refused (P15) |
| A33 L2 observation | И | kept: craft content of an observation, no form imposed |
| A33 L3 account | В | changed: key `stand`'s account or the project's seeding first (P23) |
| A33 reason `field absent` | Д | kept: the factory's record language, `other` beside it (C3-3) |
| A33 reason `step impossible` | Д | kept: as above |
| A33 L14 "never a new word" | Д | changed: `other` with words when none fits, never refused (P24) |
| A33 L15 `not_reached`/`unknown` | Е | kept: an unread run never counts passed (AR-28) |
| A33 L16 no build before | Е | changed: the absence is said, the second question carries it (P25) |
| A33 L20 twice -> `inconclusive` | К | kept: a factory loop threshold whose door keeps the work (handed to `reds` with both captures) |
| A33 Not proven | А | changed: facts item, written by the performer (P20-P22, P26; p1a A33) |
| A33 L21 key `stand` | Б | kept: a key with code readers (C3-6) |
| A34 common / `pages_check.py` | И | kept: factory build check, not run in a project (ruling З row) |
| A34 L10 `observed_red` | Е | kept: where a red failed is the critic's judgment (F218) |
| A34 L7 project markers | В | changed: the project's markers read as its practice (P31) |
| A34 L12 `fix_rounds_max` 2 | К | kept: A13's loop threshold with its door (p1c A13) |
| A34 report Not critiqued | А | changed: facts items, whole, no row budget (P28-P30; p1a A34) |
| A35 export fields | А | changed: default-form items; the project's template the form used (P34, P39, P45) |
| A35 severity words | Д | changed: the project's word, never refused; defaults in the default form (P34, P38) |
| A35 `severities.yaml` absent refused | Д | changed: no such file, no refusal (P37, P41; Q1 (a), U12) |
| A35 L10 duplicates | В | kept: the search is the performer's route; a missing one named |
| A35 L15 four kinds | А | changed: facts item; PL15 (P35, P47, P48) |
| A35 L5 credentials | В | changed: where the project keeps them; never in a test (safety kept) (P43) |
| A35 L5 new file beside | В | changed: named and placed by the project's norms (P44) |
| A35 L4 never switch a branch | В | kept: a shared tree's safety; the project's branch rules are entries (project differs line) |
| A35 L11 personal data masked | И | kept: advice, code cannot tell personal data |
| A35 L17 `cut where:` | И | kept: the factory's own view line |

## 4. Third question (ruling З), per factory tool these cards own as revisions

- `docs_build.py` (A33-A35 via C3-5): helper -- the facts lists; builds no document (p1a 3.3); "prints" here reads as a facts item.
- `critic.py` (A34 via C4-2): gate; stays. `run_stage.py` (A34, reading only): position 1, kept by the owner (W-353).
- `pages_check.py` (A34 via C2-1): build-time, never run in a project; untouched.
- `host_adapter.py` (A35 via C4-5): safety and launch; stays. `evidence.py` (A35, printed text): kept for the manual pass (P26). `dashboard.py` (A35, `dearest_stage`): helper for the person; stays.
- `export_md.py` (A35 owned its test, C4-8): leaves (decision 3); the test drops (P37), its row moves to `test_docs_build.py` (P42).

## 5. Amend lines of brief section 3 taken

- p1a A33: P20-P22, P26. p1b A32: verbatim in P13; L14 adapted in P14 (L14 holds the shape a norm may replace). p1c A31-A33: P15, P16, P24; A31 names no level list (nothing to take).
- p1a A34: P28-P30. p1c A34 ("unchanged beyond `other`"): no change; A34 L9 causes are `red-causes.yaml` with `other` already.
- p1a A35: P34, P35, P39, P40, P47; L16 (P21 by code) untouched. p1b A35: verbatim in P34, P45; L21 unchanged. p1c A35: P34, P38, P41, P45, P49.
- PL15: P48, writer by U3 (`docs_build.py` builds no report, ruling З). Coordinator's gate-count line: P1, no gate row added.
- T1: `left_incomplete` by p2c's list (P48). T3: every "prints", "built by code into", "template" -> facts or default-form item. T5: P32, P33 cite C4-4 (U1, W-383). T7: A34 L12, A33 L20 (section 3).
- A37 Q8: text A by pointer (P53, U12).

## 6. Edges with invariants (added by this draft)

- A project norm that contradicts testing logic (skip a missing element) -> a question with the reason, rows resting on it held, work goes on (invariant: a found practice is followed without a question; only a contradiction with testing logic is asked).
- A project level word with no rung match -> `rung: other: <words>`, provisional through X6 (invariant: a level word is never refused).
- A severity word outside the default words -> recorded and exported as is (invariant: a project vocabulary replaces the default with no factory change).
- A found bug template with no place for a default-form item -> written in its style where it allows, never a refusal or a debt (invariant: no refusal for form).
- A test result the agent brings -> C4-4's two roads: `command_from: agent` re-run once by the critic, a `record` run proven only by evidence the critic opens, else kept and shown "by the agent's word, no proof" (C4-4); a probe replaces neither (invariant: a result never passes as proven on the agent's word, and nothing it brings is dropped, T5, U1, W-383).
- Notes, Not proven, Left to you of any length -> listed whole (invariant: no row budget on what the person reads, W-353).
- No `stand` account and no seeding practice -> a generated account, never a global admin (invariant: rights are never widened by a default).
- No build before the change -> said, never a silent pass of the self-question (invariant: an unknown is named).
- The report with no round left -> the gap under Not proven in story words, a `left_incomplete` row (invariant: no gap hidden from the person; no factory defect put to her as a choice).

## 7. Readers of every touched file

The one file touched: part 10. Brief's readers line (quoted): "code readers of the spec files | python -B forge/tools/dispatch.py context --all --owns <spec files> | forge/board/plan.json, forge/refs.json (ids and headings stay)".
- `forge/board/plan.json`: unchanged (card ids kept).
- `forge/refs.json`: unchanged (headings kept; no heading added; no heading starting with a card id in this draft).
Readers search over `dispatch.py::READER_ROOTS` less `RECORDS`: Grep `spec-part10|severities\.yaml|export_md\.py`, -i, glob `!forge/specs/**`, repo root -> 4 files: `forge/board/plan.json`, `forge/refs.json` (the two quoted readers: positive control), `logs/journal/339087cb-...jsonl` and `logs/journal/snapshots/20261208T082725Z.md` (RECORDS, not readers).
Blind spots (critic.md): transitive -- the factory files named in the owns do not exist (`ls factory`: RULES.md, data -- the Lead's fact), so no code reads them yet; built path -- none (no path built from a card id); pinned value -- `severities.yaml` (A35 r1) and `test_export_md.py`: the Grep above, 0 hits in READER_ROOTS less RECORDS beyond the two indexes; short stem -- n/a; prose out of scope -- parts 2b, 3, 3b (C3-1, C3-5, C4-4, C4-8 "amended by" pass, the Lead) read A35's amends: they change in that pass; stale base -- environment check is outside this role's tools -- a tier with Bash is needed.

## 8. Small choices closed

- "Insert after" anchors on each card's `rows:` line: the new lines join the bullets before the L-table.
- Every touched L line keeps its `a:` anchor verbatim (KEYS K1 unchanged).
- "Not proven list" etc. name p1a 3.3's facts lists; the person-facing words stay the document's.
- A34's review norms stand under `project differs:` only, not as a page rule (no source bullet, E1).
- `factory/data` is not name-scanned (`forge/tools/universality.py` docstring), so `anthropic-key` in `secret-patterns.yaml` needs no allow row: no fork.

## 9. Trail

- Read (main checkout): brief whole; plan "Что меняется"; seams whole; t-9214 whole; p1a sections 3.3-7; p1b section 5 lines; p1c sections 0-1, 2.7, 2.15-2.17, 5-8; PL15 and E9 lines of the problems-apart draft; the C4-9 "amends:" line of the collector draft; t-9587 rows of the tools these cards own; apply review S-a line; `forge/budgets.json` `gate_rules`; `forge/tools/universality.py` head; `forge/universality-names.json` roots/allow; `.claude/agents/critic.md` readers line; `forge/tools/dispatch.py` READER_ROOTS, RECORDS.
- Read (worktree, cd2b6e0): part 10 sections 1-6 whole, by window; part 3 C3-1 head and C3-5 table, C3-6 project differs; frame axes and section 1; `factory/RULES.md` from its head through "Universality across projects".
- Old quotes: each checked by Grep (regex-escaped, count mode) on the worktree part 10: 52 patterns, each 1 line; the five `rows:` lines (cards A31-A35, one each) by one Grep `-o`.
- r1: read verdict t-9625 and seams whole; p2b C4-4 lines (Grep); A37 r2 text A; at cd2b6e0 Grep of text A's anchors and P10, P11, P32 Olds: only row A31 L8 holds two, disjoint. No Old changed. Positive control: the same tool and shape found the coordinator's quoted budget string (P1) once.
- Measured by me: frame gate rows by Grep (39 G/X/D rows; W1 makes 40, matching S-a); part 2b holds C26, C30, C28 texts applied (Grep count 3).
- Estimate: this file's size, under 40,000 bytes -- the Lead measures with `wc -c forge/specs/20261208-spec-walk-p4-draft.md` (no shell in this role); `refs.py check` likewise.

## 10. Forks (last; all ruled -- the r0 options stand in the file at 0a0e410)

**Q1** (A35, where the default severity words live; ruling Д over F213 (a)): ruled (a) by U12 -- in the default form `export-bugs.md` (C3-5) only; no `severities.yaml`; no code reads a severity. The draft is written for (a).

**Q2** (A35 L15, PL15, the writer of `factory_findings` `kind: left_incomplete`): ruled (a) by U3 -- the `report` performer through `record.py`, its `what` naming the gap in story words (P27); `floor_unproven` stays with `run_stage.py` (p2c F2 (a)); one writer per kind. P48 is written for it.

**Q3** (C3-5 facts list "Factory defects" vs PL15/PL16, W-235): closed -- p2c PL9 (b), (c) drop it from the test_report cell and the facts list (U12; verdict B3).

**Q4** (brief rule 2, part 10 sections 1 and 6): ruled (a) by U12 -- p4 writes P1-P9 and P50-P52 (common text of its five cards only).

**RULES rows of t-9214** (returned as forks; RULES was phase 1's file):
- Q2 (a) 1, 2, 3 (Universality bullets), 4 (a path given to a role), 5 (P5 route), 6 (no machine-tied path), 7 (no phrase list), 8 (no gate on an unknown): kept -- the applied "Every form of the factory is a default" line names templates, levels, severities, places, orders and limits, and "Every factory node answers two questions" closes the scout's "none forbids a fixed path, template or sequence by name". No change asked.
- The fixed shapes in RULES: "bugs go to a Markdown file or the chat" (comparison run) -- kept, ruling Ж; "a bug file under the story's `bugs/`" -- already rewritten by phase 1 (F23).
- Q2 (b) `forge/universality-names.json`: no kind for paths, formats, templates -- kept: a name scan cannot see a form; forms are held by the two-question line. `anthropic` under root `factory` -- no hit: `factory/data` is not name-scanned (section 8).
- Q2 (c) limits: the start-load line already puts a project's texts outside the sum (phase 1). One open contradiction, **Q5**: "Text a factory run reads at every stage (a craft page, a stage's text) has no cap" against the next line "a document injected into a role is capped per file", and part 10 E2 "a page over its size limit" rests on the second. (a) The Lead takes to the RULES writer: "a document injected into a role, other than text a run reads at every stage, is capped per file", and E2's "a page over its size limit" reads "a stage context grown"; (b) keep both, E2 as is. Ruled (a) by U12; factory-internal, no project text is bound either way.

## 11. Fix log (r1, t-9634)

- B1/U1 -> C4-4 cited, "re-runs or probes" dropped -> P32, P33, section 1 checks, section 6, section 5.
- B2/U3 -> `report` performer; "p2c names the same writer" dropped -> P48, section 0, section 5, Q2.
- B3/U12 -> Q3 closed by p2c PL9 (b), (c) -> section 0, Q3.
- B4/U9 -> three trail line references named by section, heading, card -> section 9.
- S1/U12 -> A37 text A by pointer -> P53, section 5.
- U12 -> Q1, Q4, Q5 ruled (a); "fork Q1" in P34, P51, section 3 reads U12.
- W-383 (U1 corrected) -> a `record` run with no evidence kept, shown "by the agent's word, no proof", never dropped -> P32, P33, section 1 checks, section 5, section 6.
- U2, U4-U8, U10, U11 name no p4 text: no change.
