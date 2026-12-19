# Code review t-10477LOQ: node N4 (project knowledge, part B r3), head 93d98d89

verdict: blocker -- 5 findings block the merge (F1 failure_class spec; F3, F4, F5, F6 the work); F2, F7, F8 do not block
N4 items 1-5, 8: fit_with_fixes -- the code does what the items say; F3, F4, F5 are fixes
N4 item 6 (texts): blocker -- F1: every stage that asks is told to write in its closing file, but the saver reads one file per route; F2, F7 on the wording
tests (Q5): fit_with_fixes -- 3/3 probes killed; F1 (a spec row moved to another file), F6
one road: blocker -- F1: on the main route, an answer's meaning reaches the store only from the final stage
factory node: fit -- part B N4 carries `project differs:` and `free agent:`; F1 weakens the free-agent answer ("a refused fact stays in its answer" does not hold for a row that is dropped without a word)
VARIETY: fit -- an unknown scope comes back at T1 with the known names; an unknown key is stored as text; a source that is not a file is refused with its reason and work goes on; a store that cannot be read at T1 skips the membership check, as the existing F8 rule says
DUPLICATION AND CONSISTENCY: fit_with_fixes -- F5. Grepped: `"::"`, `"#", 2`, `Cut(.*"#")` over tools and cmd: the only hit is paths.Place. `answerRe|^answer:`: one form. `knowledge_written`: 3 sites. Set's own keyRefusal runs a second time inside add (sessionKeyRefusal). runSet already did this, and spec item 4 orders it, so it is not this diff's finding
CODE QUALITY: fit_with_fixes -- F3 (a field nothing reads); every new function is under 60 lines and 3 levels
class completeness: the source surface was walked for case (F4), `..`, absolute paths, a folder, `#`/`::`/`:n`, a sibling repo and URLs. The answer-row road was walked over all four stages, both routes and both closing files (F1). The key-row road was walked for known keys, unknown keys and rights keys (F2, F3, F5)
probe: 3 runs with mutate_once.py, `--root` a scratch git copy of 93d98d89 (`scratchpad/t-10477LOQ-critic-1`, per the dispatch: the worktree was never mutated). Each run had a control pass, then the mutant was killed, then the file was restored by sha (below)

## Findings

F1 (blocks; failure_class spec; one road). An answer's meaning is written by the stage that asked, but the saver keeps rows from one closing file per route.
- `save.go::save` is a `switch { case saved: save.json; case worked: work.json }`. On route `work_checked` both are true, so the executor's `learned` is never read.
- The planner's plan.json and the checkers' files have no row field.
- Yet `part_answer` (assignments.yaml) tells every stage that asks (live mode: every brief ends with part_ask, the planner's too) to "write what it means ... in your closing file". The craft line says "the runner stores it after your gate, and she sees it at the end".
- Input: route work_checked; the executor asks question 1; she answers "you may reset the local stand"; the executor writes learned `{text, source: answer:<id>/1, scope: stand:local}`. T2 checks the row (`gateWork` calls `knowledgeRowProblems`) and passes it. Wrong output: nothing is written, and there is no `knowledge_not_written` row and no end line. The same happens to any answer given to the planner or a checker.
- The spec's own test row `TestAnsweredFactSaved` ("work.json learned ... -> knowledge_written") would fail on the `checked` fixture. The builder wrote it over save.json `knowledge` instead (save_test.go `TestAnsweredFactSaved`), without declaring it as a deviation, and it hides this.
- Fix (the Lead's ruling): (a) the saver also reads `learned` on every route where T2 ran (worked rows, then save.json rows; the duplicate check holds). `part_answer` names the two fields. `free_final` gains one sentence: each question in "Questions asked through ask" whose reply settles something lasting and has no row yet becomes a row citing `answer:<task>/<n>` (check that the final's brief gives the task id). (b) Or the text differs per stage.
- The row then runs as the spec wrote it: work.json learned on the launched road.

F2 (does not block; failure_class spec; Continuity "every field read has a producer"). `free_execute`, `free_final` and `part_answer` say "a key the knowledge index lists" and "a key the index marks as hers only".
- `knowledge.index` lists live project rows only and marks no key.
- No brief shows the key table: a grep of free/*.go for `loadTable|keys(` finds nothing; `knowledge-keys.yaml` `guidance` names no key.
- Input: an empty store, and she answers "tests may raise permissions to read logs". The stage cannot learn the name `raise_permission`. It writes a fact, which is stored and shown (a safe direction), or it guesses a key name, which is stored as text with an unread note (F3).
- Proposed node N4-keys (owner: the Lead): one guidance line built from the `source_must_be: person` rows of knowledge-keys.yaml (data, one reader). Or the three texts drop "the index lists/marks".

F3 (blocks; code quality, a result nothing reads). `save.go::writeFact` sets `row["note"] = "no factory tool reads " + f.key`, and nothing reads it.
- `knowledge_written` is read only at state.go `endNotes` (id, answer, line) and at state.go `handed`.
- Item 4 says the row "notes" it for her. No test reaches the saver's unknown-key branch: a grep of the tests for "no factory tool reads" finds nothing; the CLI test has "stored as entry".
- Fix: `endNotes` prints the note, plus a row in `TestKeyRowsFirst`. Or drop the field.

F4 (blocks; source rule, wrong acceptance). `knowledge.go::PlaceProblem` compares path segments to `paths.Marker` with exact case. `paths.rel` folds case on windows/darwin (`strings.EqualFold` when `fold`).
- Input on Windows or macOS: `found:.LIGHT-FACTORY/<id>/work.json`. Stat finds the file on a case-insensitive disk, so the result is "" and the agent's own report is accepted. That is the ASI06 case the spec's direction of error refuses.
- Neighbours walked: `x/../.light-factory` is cleaned by Join and caught; absolute paths and `../MyBooks/.light-factory` are caught. A Windows trailing dot (`.light-factory.`) is not caught (same fix). A symlink into the records is outside the spec's text.
- Fix: one segment test with the fold paths.Rel uses (a paths helper), and a row in `TestPlaceProblem`.

F5 (blocks; the duplicate check item 4 keeps). `factReason` checks duplicates only when `f.key == ""`, and `writeFact` appends `cmp.Or(f.text, f.value)`. But `Set` stores an unknown key as the text "<key>: <value>".
- Input: the store holds KN-5 "deploy.cmd: make deploy" (the index shows it as a row). The final writes `{key: deploy.cmd, value: make deploy, ...}`. Wrong output: a second, identical live row. The same happens with two such rows in one file.
- Known keys supersede through `keyedRow`, so they make no duplicate.
- Fix: for a key row, compare and append `f.key + ": " + f.value`. A known key's live text is its bare value, so nothing is refused by mistake.

F6 (blocks; Q5).
- (a) Duplicate row. knowledge_test.go `TestScopeRowsByStand` repeats the index other-scope line (knowledge_test.go, the changed `index` rows on lines[1] and lines[3]) and brief_test.go `TestScopeReachesStages` (index, knowledge.md, Selected by scope). Cut it: it is the weakest.
- (b) gates_test.go row "T4 source is the agent's own report" asserts only "a source is a place". That is also the text for a missing place, so the row does not prove the records refusal. Assert "factory's records".
- (c) `TestUnknownScopes` tests an unexported function. The spec edge (a stand renamed, then T1 returns with the known names) has no row at its door, the runner's T1 return. Move it there.

F7 (does not block; Q3). craft/questions-to-person.md: the new line under "Where her answer acts" tells the stage to keep "a permission" from her answer. Under the classing table, the line "Her free words never become a permission" stands. FACTORY 8 (W-647LOQ/W-648LOQ) reconciles the two ("записанное в знания разрешение служит агенту, но запрет само не снимает"); the page does not. Fix in this round (an owned file): the new line gains "a permission kept this way informs later stages; it never passes a ban: a ban opens only by her option at the ban".

F8 (does not block; failure_class spec; RULES Delivery "a stored ... path is relative to the project root ... through the one resolver"). A `found:` source is stored as the stage spelled it, so an absolute path stays absolute (items 1 and 4 say this). Proposed node N4-src-rel (owner: the Lead): at the write, a source inside the root is stored as paths.Rel gives it.

## Seam and class notes
- N3 calls `knowledgeRowProblems(root, rows, name, "knowledge")` and `r.knowledge(facts)`. Both signatures are kept, and N4's edits to gates.go, save.go and brief.go are additive. N3 must keep the order inside `r.knowledge`: key rows first, then facts.
- Declared deviations:
  - `SourceForm` is exported: needed. It is the one home of the source rule for the gate (no store) and the writer.
  - `Line` is exported: needed, because the index no longer shows rows outside the project.
  - The "not handed" line sits outside the fence: right, because it is the factory's text with a checked scope form.
  - Scopes is dropped from the saver: right, because membership is `add`'s `knownScope`.
  - `PlaceProblem` has no caller outside its package; its exported name comes from the spec.
- The commits name no section-1 invariant or RULES line (RULES "Changing the factory"). The builder's report, with `similar:` and `friction:`, was not attached, so I could not check them. If that report names the invariants, the point is closed.

## Spot-checks
- Item 1: Place matches its text. `under` and gateWork use it. One resolver: the grep above.
- Item 2: `validateNew` calls `sessionSource` (session rows only). `stale` keeps any source: it reads only `answerCited`.
- Item 3: each form check maps to a gate row. `ScopeForm("")` errors, so scope is required.
- Item 4: `TestKeyRowsFirst`: the key row is written first, the found source is refused with "factory free ask", and the store is unchanged.
- Item 5:
  - `handedTo` gives listed scopes all their rows, rights rows of the project and of listed scopes, and named rows of the project or a listed scope.
  - `selected` puts the notes after the fence, and `fenced` ends with "\n".
  - T1 membership is checked against `Scopes` (stand.name live values, areas).
  - Edge "stand renamed": the old name is not live, so it is refused with the known names. The index still invites it ("name it in plan.json scope"); that is a spec choice and costs one T1 return.
- Lead edge "a stand row never named reaching a stage": none of the roads I traced hands it. Index gives only counts, Rows gives project rows, Selected filters, and `Context` runs only on an empty store. The CLI `applicable` is operator-only (project.go `operatorProject`; code read only, I did not run it).
- Lead edge "a secret in an answer row": `factReason` `s.Check` refuses before the write, and `Line` and the record row are redacted.
- Lead edge "Line of a row superseded later in the same request": Line is read when the row is written. Two answer rows for one key both print, so the first is called "kept" although it was superseded. Item 8 asks for one line per row, so this is not a finding.
- Hygiene: Cyrillic in added lines 0 (control: the é line, 1 hit). CRLF counts are unchanged on all 22 files. The golden changes only in text.

## Trail
- Read: part B r1-r3 and N4; part A r7 item 3 and the section 1 rows for N4; FACTORY.md 7-8; RULES.md, every heading; the full 22-file diff; knowledge.go (ScopeForm, where, answerCited, validateNew, stale, add, keyedRow, stands/areas/knownScope, Scopes, ContextWithIDs, fenced, rowText, Selected); free save.go (ran, save), state.go endNotes, brief.go knowledge, run.go problems, ask.go askedText/answerTurn; knowledge-keys.yaml guidance and person rows; free-stages.yaml.
- Probes (`python -B forge/tools/mutate_once.py --root <scratch> ...`):
  1. save.go `[]bool{true, false}` to `{false, true}`, `TestKeyRowsFirst`: control PASS; mutant `save_test.go:145: key row first: [... id:KN-1 ...]` FAIL; `outcome: killed`.
  2. knowledge.go `handedTo`: `here` gains `|| named`, `TestScopeReachesStages`: control PASS; `brief_test.go:194: executor:` FAIL; `outcome: killed`.
  3. knowledge.go the marker case becomes `false && ...`, `TestOwnReportRefused`: control PASS; `save_test.go:186: own report stored: []` FAIL; `outcome: killed`.
  After the runs, the scratch `git status --porcelain` prints 0 lines.
- DoD run, in the worktree: `go test ./tools/paths/ ./tools/knowledge/ ./tools/free/ ./tools/rows/ ./cmd/factory/` printed ok for paths, knowledge, free, rows and cmd/factory (cached).
- Not run: universality.py (the diff adds no language, runner or project name) and the clone ratchet (CI's).
