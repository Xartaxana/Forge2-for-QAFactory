# Plan review: fixes after the outside review of 1.0.0 (t-10831NRG)

Verdict: blocker
failure_class: spec (seven blocking findings, each closed by an edit of the spec text; the four nodes themselves are right)

Reviewed: `forge/specs/20261223-review-fixes-spec.md`, code at 359cc682 (no difference in `factory/` from origin/main db6253ae).

- G1: blocker -- a door that asks for a false record, a defect field no brief defines, `learned` left open against the node's own siblings line (1, 2, 3)
- G2: blocker -- the look-share rule gives a main target fewer looks than an ordinary one (4)
- S1: blocker -- the AT-the-bound row cannot hold; `collect words` cannot use the named reader (5, 6)
- S2: fit -- `path_line` is the only name in START.md I found missing
- Factory node: blocker -- the harness answer is not said, and one `project differs:` sentence is untrue (1, 7)
- Tests: fit_with_fixes -- existing rows break or repeat unnamed (8)
- One road: fit -- no language, project or harness branch enters code
- Variety: fit_with_fixes -- G1 leaves debt and goes on, never a stop; the outside-project case needs its door (1)
- Duplication and consistency: fit_with_fixes -- a second file reader is likely unless its home is named (6)
- Code quality: no code yet; none found in the plan
- class completeness: walked path judging and wrong type read as empty in `gates.go`, `onboard.go` and their readers; standard-input readers in all of `factory/`; weight readers in all of `factory/`. Leftovers: findings 3, 9, 10.

## The four questions

1. **Trap or refused brief record?** No request is trapped: `run.go::gate` returns once, then `left` writes debt and the request goes on. But a stage can be left with no honest door (1), and the final brief never says what a defect's `file` is (2).
2. **Standard input removal.** Prints the spec does not list: `state.go` ("open: ... answer: factory free said"), `entry.go` (the waiting door), `free.go::offeredAt` (9). No forge or measure script calls either command. The register golden is covered: `cmd/factory` checks it and is in the witness.
3. **A reader that assumes one main target?** None in code beyond `targetProblems`. In texts, the planner row and `part_scope`, both listed. The new share rule itself is wrong for several mains (4).
4. **Inventions.** The share formula for several mains is the Architect's, not her word: W-701NRG approves several mains with every target accounted. `collect words` and the refusal of `--option` with `--file` are the Architect's extensions, reasonable as class and one-road fixes. The rest reproduces.

## Findings

1. **[blocks] G1: the T2 door asks for a false record.** Spec, behaviour 2: "name the file that shows it, or move the action to `not_done` with why"; the same goes into the `door` of T2.
   - Input: route `work`, "rename X"; it was done and no file was kept. The second door makes the stage record a done action as not done, and `state.go::leftNotes` then prints "not done: rename X -- ..." to the person. The present door ("say in the record why it is missing") is honest and is being removed.
   - Second input: the request says evidence goes to a folder outside the project. The executor's brief says "Keep evidence ... as the request says", and the gate refuses that path with no door. Until now leaving `evidence` out was the way through. So the `project differs:` line ("A project that keeps evidence elsewhere names it in the request, and the evidence path in the record is any file of the project") contradicts itself.
   - Fix: the door is "write what you did and saw to a file under the task's `evidence/` folder and name it; copy there a file kept outside the project; `not_done` only for what was not done". Correct the `project differs:` line. Add to the executor's row in `assignments.yaml` that each done row names at least one file.

2. **[blocks] G1: a defect's `file` is required but defined nowhere.** Spec, behaviour 6: "a non-empty `file` that is a file of the project". The final stage's brief shows `"file": "<...>"`, and the spec neither changes that row nor gives the refusal a door.
   - Input: the request wants defects in a tracker, so the stage writes the ticket's address, or nothing. Both are refused, with no word on what to write.
   - Fix: define it in the `free_final` row and in the refusal: the file that describes the defect, or, when it stands only in the answer or a tracker, the answer file or its evidence file. List `assignments.yaml` and the brief goldens under G1's "Where".

3. **[blocks] G1: `learned` of a wrong type at T2 still reads as empty.** Spec, behaviour 5: "the `learned` rows ... are judged as today"; the siblings line fixes only "a place inside T1, T3 and T5".
   - Input: `"learned": {"text": ...}` in `work.json`. `gateWork` calls `list(doc["learned"])`, gets nothing and accepts; `save.go::workFacts` reads it the same way, so the lesson is lost silently. T1 and T3 already name this case.
   - Fix: add `learned` to behaviour 1 with an edge row, and make the siblings line cover T1 to T5.

4. **[blocks] G2: main targets can get fewer looks than ordinary ones.** Spec, behaviour 4: "the main targets together get about half of the looks, shared equally among them; the others share the rest equally".
   - Input: three main, one ordinary. Each main gets a sixth, the ordinary one gets half. Two main and one ordinary: a quarter each against half. This happens whenever mains outnumber the others, against the purpose of W-631LOQ. The edge table misses it.
   - Fix: add "a main target never gets a smaller share than an ordinary one: when the main targets are as many as the others or more, all share equally", and an edge row.

5. **[blocks] S1: "a file of exactly the record bound | recorded" is false.** `feed.go::writeReply` adds a `### reply <n>` head and bounds the whole answer file; `writeSaid` does the same for a checker.
   - Measured through `free said`: 1,048,576 bytes refused ("the replies to question 1 would pass 1048576 bytes in all"); 1,048,563 bytes recorded as a first reply.
   - A builder would fail the row or loosen a bound every reader relies on.
   - Fix: the file reader passes a file AT the bound; the answer file with its head keeps its own bound and refusal, unchanged. Test the recorded side below it.

6. **[blocks] S1: `collect words` cannot take the file "the same way" as written.** `readRequestFile` is private to `free`, and `free` imports `collect` (`run.go`, `save.go`), so the reverse import is a cycle. The rules differ too: `collect.go::readInput` refuses bytes that are not UTF-8 or hold NUL, while the edge row says "whatever the request file's reader does ... one reader, no second rule". An empty input is accepted by `collect words` today and refused by the other reader.
   - Fix: name the shared home (for example `factory/tools/local`), say that `collect` keeps its UTF-8 and NUL check after the read, and say what an empty words file does.

7. **[blocks, by form] The harness answer is missing.** The Shared section gives `project differs:` and `free agent:` but not that the nodes work on a harness no package file names (W-662LOQ). The answer looks easy: no node reads a profile key, and the reply is written with any file tool. Add the line.

8. **[fix before build] Tests: name the rows that change and the rows that exist.** Spec: "one row per input class of the table above".
   - These accepted rows of `gates_test.go` will turn red: "T2 not_done only" (its row has no `what`) and "T2 plan before the update" (no `why`). "26 two main" flips under G2. Unnamed, a weaker builder may bend the code to them.
   - Already present, not to be written twice: evidence missing, evidence outside the project, defect file missing, and the valid T2 and T4 controls.

9. **[fix before build] S1: three printed commands are incomplete after the change.** `state.go` and `entry.go` print `factory free said --task <id> --question <n>` as the way to answer; `free.go::offeredAt` does too. Run as printed, each now ends in a usage refusal. Add them to behaviour 5 with `--file <reply file>`.

10. **[fix before build] S1: another standard-input reader is not named.** `factory/tools/knowledge/cli.go::runAdd` reads it for `knowledge add --text -`. No instruction names that form (searched for `--text -` over `factory/`: only the code and a test comment). List it beside `record_cli.go` with a verdict.

11. **[fix before build] S1: a folder gives a trace on Windows.** The edge asks for "a door, not a trace", but `readRequestFile` on a folder returns `read C:\...\005: Incorrect function.` Say that the reader wraps a read error with the noun and the path. Its other refusals also advise about a request ("put the long text in a file of the project and name it"), so the noun alone is not enough: the advice must fit a reply.

12. **[fix before build] G1: edges missing from the table.** State each:
    - `done`, `not_done` or `defects` is null: absent, as `gateSave` reads null now; `evidence: null`: refused.
    - an evidence item of spaces: refused.
    - one good and one bad item in a row: only the bad one is named.
    - a `not_done` row that is no object: refused (behaviour 4 says it, the table does not).
    - `out/a.png#x`, `a_test.go::TestX` and `file:12` stay accepted, since `paths.Place` cuts those tails.

## Edges judged

- G1: every listed row is decided correctly. Refusal is the right direction of error, because its cost is one return and then a debt line, provided the door is honest (1). "Regular file" overstates `isFile`, which only excludes a folder; harmless.
- G2: all seven listed rows are correct; the missing one is finding 4.
- S1: the bound row is wrong (5) and the folder row is unmet by the named reader (11). "Byte for byte" holds for inner bytes, CRLF included; line ends at the end of the reply are trimmed today, so the row should say so. The others are correct.

## Spot-checks

- Premise numbers: reproduced. Rebuilt the list with the command of `notes.md`, ran `count.py`: 6 `work.json`, 40 done rows, 71 evidence items all files, 8 skipped rows, 6 `save.json`, 14 defects, no refusable row. The list needs `C:/` paths: with `/c/` paths the script reports all 12 files unreadable.
- `count.py` does not check that a defect's file exists, only that it is named; the spec's "none would be refused" is unproven for that part (the gate already refuses it today).
- The gap: reproduced through a Go overlay, 4 controls pass, 7 cases wrongly accepted.
- `path_line`: in `factory/` only START.md holds it; the same search finds `read_when` in the data file (control).
- Debt after one return: read in `run.go::gate` and `::left`.
- Weight readers: searched "main target", `weightMain`, `.Weight`, "exactly one", "half of" over `factory/`; the known lines of `gates.go` and `assignments.yaml` were found (control).

## Outside the scope, reported only

- `state.go` reads `questions_open` with `list(`, so a wrong type prints no open question.
- A `route_doubt` that is no object reads as absent at T1. Do not simply refuse it: the planner's brief shows its null form inside quotes, so a string there is likely.
- With the executable missing, START.md still sends the reader to the `free` row, whose text names commands of that executable. The outside review said this too; S2 does not answer it.

## Trail

- Read whole: the spec, its readers file, `notes.md`, `count.py`, the outside review and its test, `gates.go`, `next.go`, `free.go`, `collect.go`, `onboard.go`, `feed.go`, `gate-rules.yaml`, `assignments.yaml`, `START.md`, the 1.1.0 release notes.
- Read in part: `ask.go` 14-40 and 270-581, `run.go` 280-440, `state.go` 300-512, `entry.go` 55-71, `gates_test.go` 200-387, `ask_test.go`, `verbs_test.go` 1-200, `paths.go::Place`, `knowledge/cli.go`, `craft-pages.yaml` 1-60, `RULES.md` (searched lines), the owner's words W-701NRG, W-631LOQ and their neighbours.
- Run: `go test -overlay <scratch>/overlay.json -count=1 -run TestAudit -v ./tools/free` from `factory/`: `TestAuditBound` PASS (the byte counts and the folder text above), `TestAuditEvidence` FAIL with the 7 expected cases. `git status --porcelain factory` printed nothing afterwards.
- probe: none -- plan gate, no new behaviour to break yet.

## Not looked at

- `forge/specs/20261125-forge2-light-factory-spec.md` beyond one search; `RULES.md` beyond its lines on universality.
- The full test suite, CI and the bodies of the brief goldens.
- PowerShell's refusal of `<` was not re-run; both carriers agree on it.
- The cost page, onboarding, the story flow and the points the owner declined.
