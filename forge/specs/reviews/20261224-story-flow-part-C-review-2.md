# Re-review of part C, revision r3 (t-11010CWD)

Fix round 4b37c084..e3787575. Code read on `origin/w/story-flow` at 70f772a5. "Seams" is the seams file v5.

## Verdict

- part C r3: fit_with_fixes -- all fifteen findings are answered and F2 holds when run; five text fixes, none blocks a builder
- C1 as the source of build step 1: fit_with_fixes -- names, types and `from_stage` equal S1-6; differences: `known`, the readers of a renamed field (X1, X2)
- C2 as the source of build step 4: fit_with_fixes -- the ratchet stays green with the markers and seven allow rows; the raise lines and the owner of the file are misstated (X3)
- one road: fit -- no project, language or tool name reaches code; the markers name `entry:team_rules`, a topic of `craft/onboarding.md`
- factory node, the three answers: fit -- C1 and C2 each carry `project differs`, `free agent`, `harness`
- otherwise: fit -- tried: scale `lab`, form `gherkin`, a severity with no step, an old case with no id, nobody to ask, the project's own case corrected in place (kept; its way round reaches no performer, X4)
- VARIETY: fit -- no unknown word is refused any more
- tests planned: fit_with_fixes -- C1's rows for an own scale, mode `pairing` and form `gherkin` repeat S1-6's and S1-2's in the same file (X1)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- X1, X2
- CODE QUALITY: none found: the part has no code
- the later file: fit -- nothing a thin node needs went with it
- class completeness: axes walked: known words in schema, brief and ratchet; ref fields after a revise; allow rows against raise lines; names shared with S1, S2, P, D
- probe: none -- a plan gate, no new behaviour

## The first verdict, finding by finding

- F1: fixed -- in every place listed; `craft/levels.md` keeps `e2e_ui`
- F2: fixed -- run again, below
- F3: fixed -- S1-2 says the same
- F4: fixed -- C2 names all six fields D-2 reads
- F5: fixed -- D-1 reads `original` and `lost` so
- F6: fixed -- S1-1's row `reds` has `tests` and `links` (Q19); one gap, X5
- N1: fixed -- as Q20; X2 for a renamed field
- N2: fixed -- with `docs_build` (Q20)
- N3: fixed -- in the later file
- N4: fixed
- N5: fixed
- N6: fixed otherwise: holds -- Q28's sentence word for word, no level word, no marker on `tests`
- N7: fixed
- N8: fixed -- as an edge only, X4
- N9: fixed -- 31,059 bytes

## F2, run

The ratchet stays green with the two markers and the allow rows; without them six words are red (output in the trail). S1-6's known words of `bugs.scale` need their marker too.

- **Is `ratchet-raise:` owed?** Yes, at step 4; step 1 owes none. **No number rises**: no ceiling of `forge/budgets.json` is touched, so nothing waits for the owner. `ratchets.raised`, run on the seven added rows, asks a line for each and accepts a `word` or a `decision` (control, no row added: none asked).
- `smoke` in the story golden: not a new decision. S1-5 puts the word into `product`; the golden pins it, as `golden.json::smoke` does.
- the `change` words in `reds`: not a new decision. They stand in C2 `tests` since r2, and the analyst does not see that text.

Exclusions that stay: markers on `plan`, `reds`, `levels`, `bugs.scale` (door `entry:team_rules`); allow rows of the story golden for `unit`, `integration`, `e2e`, `exploratory`, `critical`, `major`, `smoke`.

## Fixes

**X1 (part C, C1, request 3 and the sentence "No field here has an `enum`"; `step 1`; does not block: S1-6 is right).** C1 names neither `known` nor `known_from` (Q30), and says the words of `mode` and of a bug's `scale` "are not printed twice"; S1-6 enters both and S1-5's test expects `mode` in the brief. Request 3 becomes:

> 3. Step 1, the known words (Q30), as S1-6 enters them: `checks.scale` `"known_from": "levels"`; `checks.mode` `"known": ["auto", "manual", "person", "none"]`; `bugs.scale` `"known": ["critical", "major", "medium", "low"]`, with `"default_of": "entry:team_rules"` on its line. Step 2, `rows.SectionForm` prints them, followed by "or your own word". The known words of `kind`, `answers_from`, `change` and `confirmed` stand in C2's texts alone.

After C1's `test:` add: "A row S1-6 or S1-2 already names (an own scale, mode `pairing`, form `gherkin`, a deleted file) is written once."

**X2 (part C, C1, first bullet; `step 1`; does not block).** "A renamed field keeps its old `readers`, by the same rule, and `from_stage`" leaves `docs_build` on `checks.scale`, `tests.what` and `bugs.title` until step 2; S1-6 gives `["record"]` and says it wins. It becomes: "A renamed field gets `readers` `["record"]` at step 1 (S1-6) and keeps its `from_stage`".

Nothing else differs at step 1: fields and types of the eight sections, `levels` with its marker, `about_tags` + `file`, the end of `rung` and `validForm`, `cases.path` required, the two `record_test.go` fixtures.

**X3 (part C, C2, second paragraph; and S1-5 `owns:`; step 4; does not block step 1).** "that file is in S1's `owns` at step 4" is not so: S1-5's `owns:` lacks it. One line is not enough for seven rows. The end of the paragraph, from "that file is", becomes:

> S1-5 owns that file at step 4. Seven rows are added (`unit`, `integration`, `e2e`, `exploratory`, `critical`, `major`, `smoke`), and the commit carries one line for each: `ratchet-raise: universality-names.json <path of the golden>::<token> -- <W-n | D-n>`. The id is a live word or decision in `forge/owner-words.yaml` of the branch; a decision is enough, no ceiling rises.

S1-5 `owns:` add "`forge/universality-names.json` (the allow rows of the story golden)". The Lead writes the decision record before step 4: `D-92CWD` does not resolve on the branch today, and `W-750IMT`, which the rows of `golden.json` cite, is about the order of bugs.

**X4 (part C, C1, request to S1; `step 1`; does not block).** The edge on a case file corrected in place reaches nobody: no brief tells it, and the refusal of `record/edit.go::revision` still says "save the rework at a new path", which would put a second case file into the project. Add:

> 5. Step 1, `record/edit.go::revision`: the refusal becomes "keep the previous case file: save the rework at a new path; if the project's own file was corrected in place, end the old row with factory record stale and add the case as a new row".

**X5 (part C, C2 `reds`; step 4; does not block).** `exit_check/trace.go::executionGap` names every `tests` row of the stage that no live `links` row names. After a new or revised row at `reds` the old link points to the replaced id, so `exit check` finds a gap the text did not foretell (a diagnostic, not a return). After "`action`, `how`, `lost`" add ", and a `links` row that names it".

In D-2 (part D, Edges; owner: D's designer, this round) "`scale` holds the step it stands for, or null" contradicts C1: `fields.go::field` refuses an empty value, so a `null` in a record row is refused. It becomes: "`scale` holds the step it stands for; with none it is absent in the record and null in `save.json`".

## Notes

- New decisions of the round: the "not printed twice" of request 3 (X1) and the ownership claim (X3); no other.

## Spot-checks

- "Moved word for word": compared line by line with r2. Only C3's line 4 is gone and the sentence of Q10 is new.
- C2's test: every word in backticks in the three texts is a field, a section, an empty word or in the test's list.

## Trail

- Read whole: part C r3, its later file, the first review, the seams file, part S1 r3; from the branch `record-schema.yaml`, `stages.yaml`, `record/{fields,files,edit,trace}.go`, `exit_check/trace.go`, `rows/schema.go`, `universality.py`, `universality-names.json`. In part: D, P, S2, `history.go`, `assignments.go`, `ratchets.py`.
- `python -B probe.py` (scratch copies of the branch's files; main's scanner equals the branch's; lists are: not allowed, allowed, red, `default:` lines):

```
control shipped ([], ['smoke'], [], 5)
r3 text, no markers (['critical', 'e2e', 'exploratory', 'integration', 'major', 'unit'], ['smoke'], [], 5)
r3 text, markers on plan, reds ([], ['smoke'], [], 11)
only plan marked (['critical', 'major'], ['smoke'], [], 9)
story golden needs (['critical', 'e2e', 'exploratory', 'integration', 'major', 'smoke', 'unit'], [], [], 0)
schema + bugs.scale known, no marker (['critical', 'major'], [], [], 4)
schema + bugs.scale known, marker ([], [], [], 6)
```
- Not checked: no Go test was run; the full scan of a tree with the real golden, which does not exist yet; the later nodes as design.

Verdict word: fit_with_fixes
