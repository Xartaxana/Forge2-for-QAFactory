# Code review: A39 N1, the person's lasting no and yes (t-11814ZAK)

Diff 4c15e4f5..41152325, branch w/t-11814ZAK. First review of the topic.

- N1: fit_with_fixes -- the guard, the print, the block and the refusal work as the spec says on every order run; 5 fixes, none blocks the merge (one untested safety branch, one misplaced comment, 8 code lines that can go, one dead condition, one overlong comment line)

Standing questions:

- Q1 fit to the spec: fit -- 1a to 1h are in as written; unknown errs to "not open" and "not known in full"
- Q2 silent points: fit -- rows file missing: the end is refused ("no request"); only a start row: open, and the request is indeed running
- Q3 seams: fit_with_fixes -- F2 (a neighbour test lost its comment); product files touched locally
- Q4 class completeness: fit -- see the line below
- Q5 tests: fit_with_fixes -- F1; see Tests
- Q6 duplication and consistency: fit_with_fixes -- F3: `seen` repeats what `rowText` does. No other found: grepped `Cited(`, `answerRule(`, `writtenNotes(`, `rowText(`, `wholeRows(`, `opened.Read(`, `StateClosed(`; each search found its known site
- Q7 code quality: fit_with_fixes -- F4, F5; no added function is over 60 lines or 3 nesting levels
- Q8 hygiene: fit -- no CR in the diff, `git diff --check` silent
- Q9 ratchets: no row added or raised in the diff; the CI ratchets are not judged, see "Not judged"
- Q10 architecture: fit -- P13, AR-2, AR-16, FR-6..10, AR-29, P27, P8 and D-87IMT are named in the report. Producer and reader walked both ways: `Open` (`AnswerOf` -> `Stale`), `Changes` (store -> `status`, end print, last brief)
- VARIETY: fit -- an unknown stand or scope form, a damaged store, a request state that cannot be read: each is kept or said; none stops a stage
- Q11 judgment in code: fit -- code reads key, id, source and the row's own label, never the reply. New role text is the spec's (Lead's fact; the rows were read rendered)
- Q12 one road: fit -- one render site for a free request and a story, one home of the four commands; no language, project or case in code; `universality.py` exits 0, its `default:` lines are older rows the diff does not add
- factory node: fit -- `project differs:`, `free agent:` and the harness answer stand in N1 of the spec; plain text and a shell command, so no harness row is needed
- otherwise: fit -- cases tried: a scope form nobody knows (`env:prod`: kept as text, shown in the block); a key family neither `denied` nor `allowed` (`stops`, text: as today); an end on a source that is no answer (printed as it stands); a name taken (refused, another name goes through); a store that cannot be read; an answer of another request
- volume: fit_with_fixes -- F3 takes 8 of the 204 code lines; the rest stays, reasons below

class completeness: axis 1 (one road for one action) walked: `part_answer` and `part_said_midwork` both carry `part_lasting`; the four callers of `answerRule` (only `Stale` opens; `moved`, `keyedRow`, `canSupersede` keep the rule); the five callers of `knowledgeRowProblems` (all gain the refusal through `rowFormProblems`); gate and saver. Neighbours: the two pages that now say something false have their executor, N3 (note 1).

## Findings

**F1. Fix before merge, not blocking. The first half of `actRow` has no test.** `knowledge.go:1200`, test `brief_test.go:326` ff. Surface: a no kept as text because its place has an unknown form. `set denied.x --scope env:prod` is stored as `env prod: denied.x: v`; only the alternative `(?:^|: )(?:denied|allowed)\.\S.*?: ` finds it. With that alternative removed the test stays green (probe 3), so a later edit could drop such a no from every brief unseen. The test writes `stand:unknown` as a scope into the file; the command never stores that form. Fix, no line added, in `TestActsInEveryBrief`:

- old `row(2, "denied.look", "v1", a, "stand:unknown")`
- new `row(2, "", "env prod: denied.look: v1", a, "project")`

Run on a copy: green on the code, red (`lacks "v1 -- ..."`) without the alternative. A key at an unknown stand stays covered by row 5 of the same test.

**F2. Fix before merge, not blocking. A test's source line now stands over another test.** `brief_test.go:328`. `TestActsInEveryBrief` was put between `// Expected from: the spec of 24.12.2026 (factory blocks), sections 6 and 8 test 9.` and its function `TestFactoryPartInEveryBrief`. The new test now names two sources, one false, and the old one names none. Move that one line to directly above `func TestFactoryPartInEveryBrief`.

**F3. Fix before merge, not blocking (volume). `document.seen` is not needed.** `knowledge.go:380, 385-392, 413`. The spec takes it out of `live` so that `Changes` prints an ended row as `live` shows it. `rowText` already does: it prints a row with a key as `<key>: <value>`, the very text `seen` builds, and views the joined string either way. Cut:

- in `live`, put back the base's lines in place of `entries = append(entries, d.seen(*v))`:

```go
		row := *v
		if d.asText[e.Seq] {
			row.Key, row.Text = "", row.Key+": "+row.Text
		}
		entries = append(entries, row)
```

- delete `seen` and its comment; in `Changes`, `rows[v.ID] = d.seen(*v)` becomes `rows[v.ID] = *v`.

Run on a copy: `Changes` over a row of a key the table does not know, at a stand, gives the same output before and after; `./tools/free ./tools/knowledge ./tools/rows` green, vet and gofmt clean. `knowledge.go` goes from 84 added nonblank lines to 76, the node from 204 to 196; its 195 test lines still fit.

**F4. Fix before merge, not blocking. A condition that cannot be true.** `knowledge.go:577`, `answerOpen`: `|| Answers == nil`. Its only caller, `Stale`, has passed `sessionSource` first, and for an answer source `answerCited` refuses when `Answers` is nil. New: `if !ok {`. In the same copy run, green.

**F5. Fix before merge, not blocking. One comment line was not wrapped.** `state.go:570`: the first comment line of `writtenNotes` grew to about 170 characters and the next begins mid-sentence. New:

```go
// writtenNotes are the lines of a `knowledge_written` row, or of one answerNotes reads from the store: what their answer was taken
// to mean, so they can say it is wrong (W-646LOQ), and a key kept as text, which no factory tool reads (r4 F3 of the N4 code review
// t-10477LOQ).
```

replacement texts: F1, F3, F4, F5 re-read; not re-read: none. F1, F3 and F4 were run; inputs for F3: a keyed row, a row kept as text at a stand, a stale row, and the need rows of the suite.

## Volume audit

Estimate of the card 77, N1 added 204 (25 of them comment lines). By invariant:

| Part | Serves | Judgment |
|---|---|---|
| `AnsweredQuestion.Open`, `AnswerOf`, `answerOpen`, `Stale` | B, D | stays; F4 takes one condition. Without `e.ID == id` a name ends a row (probe 1) |
| `Change`, `Changes` | D | stays; every field is read by `answerNotes` or `endedBy` |
| `seen` | none | cut, F3 |
| `answerNotes`, its two maps | D | stays; without `kept` a row of the saver is printed twice (probe 2). `ended` does the same for ends |
| `endedBy` | D | stays, see below |
| `ActKey`, `Act`, `Acts`, `actRow` | A, F | stays; tried: one alternative of `actRow` alone. The first is needed for `env prod: denied.x:`, the second for `denied: v` and `denied. stage: v` |
| `acts` | A | stays; the `!r.live` part is fork F4 of the spec: without `part_ask` nobody names denied places |
| `lastActs` | E | stays; the `r.plan == nil` guard also keeps `lastOnRoute` from loading a plan during the planner's own brief |
| gate rows, `writeFact`, `ending` | F | both stay: the gate returns it while the stage can act, the saver alone sees an end by id and a mixed row |

**The builder's candidate, `endedBy` for a source that is no answer: keep.** The reader accepts such a store: a row of theirs ended on `found:README.md` loads, and the print says `no longer kept (found:README.md: gone)`. Without the branch it would say "your answer 0 in request ", a false statement to the person. Folding the two `if`s saves one line and nests deeper.

Tests: no row to cut. `TestCommandEndsHerRowOnAnOpenAnswer` is near `TestOnlyTheCurrentRequestEndsHerRow` (`knowledge_test.go:1007`), but that one runs on answers that are not open; the `set`, `--supersedes` and other-request cases on an open answer are new.

## Tests

- Would the builder's check have shown the claimed effect failing? For the command's end of a row, yes: the red-before line is a real refusal by the old code, not an import error. For the double print, yes (probe 2). For the block, yes for keyed rows and labels at the head of a text, no for a label behind an unknown place (F1). For the other rows the report gives no red-before; they are new behaviour, so none is owed.
- Expected values come from the spec's invariants and walks, named at each test. 195 test lines against 204 code lines.
- Two stages ending one row at once, which the report leaves unproven: run on a copy with eight writers under `-race`; one succeeds, seven get `no live entry`.

## Notes, no fix asked in N1

1. `docs/knowledge.md` (the `stops` item) and `docs/safety.md` (the patterns part) say that the command line cannot end such a row. False since N1. N3 (3c, 3d) holds the new texts, as it does for `craft/onboarding.md`. N1 must therefore not reach main without N3.
2. A found row that an answer replaces is now printed too: `no longer kept (your answer 1: a new value took its place)`. New in the print, and what D asks ("every row ended on its answers").
3. A text row of theirs such as `Access rule: denied.php: the page a guest sees` is taken into the block. It errs to the safe side: for an allow the reply decides, and the command ends it.

## Not judged

The branch is not on the remote, so no CI run exists for it: go-dead, go-crap, go-cognitive, go-errcheck, go-clone and the size row are unread. The Lead reads that run before the accept. A model's behaviour over the texts is out of scope.

## Probes

By `mutate_once.py --root /home/user/wt/t-11814ZAK`, tree clean before and after, each control green:

1. `knowledge.go`, `!(open && e.ID == id)` -> `!open`; `TestCommandEndsHerRowOnAnOpenAnswer`: `outcome: killed`
2. `state.go`, `c.Kept != "" && !kept[c.ID]` -> `c.Kept != ""`; `TestLastingWordsWalk`: `outcome: killed`
3. `knowledge.go`, first alternative of `actRow` removed; `TestActsInEveryBrief`: `outcome: survived` (F1; not equivalent, shown by the `env:prod` run)

## Spot-checks

- J1, a no and its named lift in one turn: the no is ended, the yes stored, both shown under their answers.
- J2, a yes said beside an old one, then taken back: the taken name is refused, a second name stored, both rows ended; the status then shows one line for answer 1, so a second hearing stores nothing.
- Request ended: an end is refused, a new no is stored (`TestLastingWordsWalk`). A request that ends between check and write: read, not run; the answer was real and the end is printed.
- A torn question file fails the last stage's brief; the briefs of the other stages fail on it too, through the question reader they already used.
- Report claims: test counts, `gofmt`, `vet` and the callers agree with the diff. Its "no unneeded spec lines" does not hold (F3, F4).

## Trail

- Read: `factory/RULES.md` (long lines cut at 900 characters), the spec and its readers file, the Architect's answer, plan review 4, `forge/project/ROLES.md`, `forge/siblings.md`, `forge/TESTING.md`, the report; the whole diff, `assignments.yaml` by a script that prints changed rows; around it `knowledge.go`, `state.go`, `save.go`, `run.go`, `gates.go`, `ask.go`, `changes.go`, `opened.go` in part.
- Control: `go test -count=1 ./knowledge -run 'TestCommandEndsHerRowOnAnOpenAnswer|TestOnlyTheCurrentRequestEndsHerRow'`: `ok factory/tools/knowledge 0.013s`; the five N1 tests of `./free`: `ok factory/tools/free 1.428s`.
- Experiments: `/tmp/claude-0/-home-user-Forge2-for-QAFactory/156fb299-eba8-5b54-95c2-a0c94936233f/scratchpad/t-11814ZAK-1`, `factory` (as built, with `zz_test.go`, `zy_test.go`) and `cut` (with F1, F3, F4). Last run, on `cut` with all three: `ok factory/tools/free 30.907s`, `ok factory/tools/knowledge 15.052s`; `ok factory/tools/rows 0.176s` before F1.
