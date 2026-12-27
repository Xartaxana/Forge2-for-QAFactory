# Re-review 2: product docs pages C (knowledge.md), t-11177ERL

Head af89005a. Read: the fix diff (identical to `git diff 4d22e686~1 HEAD -- factory/docs/knowledge.md`) against verdict 20261227-product-docs-pages-c-rereview.md. Only the added sentences were judged.

## Verdict lines

- factory/docs/knowledge.md: blocker -- one added sentence is false in two cells (F1, blocks); one is too wide for two stages (F2, does not block); failure_class: capability
- the builder's own sentence (N4 sweep, under `set`): fit -- no cell makes it false
- R4, nothing outside N1 to N6 and the sweep: fit -- five changed lines, one file; the reworded `areas`/`secret_patterns` sentence stands inside the N4 passage and is true
- R5: fit -- 0 non-ASCII characters and 0 carriage returns on the page, no secret-like string; command spans match the usage output
- tests (Q5): fit -- docs only, none owed
- duplication (Q6) and contradiction with neighbours: none found: the whole page was read for sentences that repeat or contradict the added ones
- one road (Q12), judgment in code (Q11), architecture and VARIETY (Q10), code quality (Q7), factory node: fit -- page text only, no mechanism touched
- otherwise: tried a stand that becomes known in the same closing file (F1), the same value at another scope (F1), a stage that asked nothing (F2), a stray file in an onboarding and in an `answer` request (N3 holds)
- class completeness: walked: scope left unsaid (F1), a key row kept as text (F1), an instruction told of every stage (F2)
- replacement texts: F1, F2 re-read; not re-read: none
- probe: none -- docs only, no new behaviour

## Findings N1 to N6

- fixed: N1
- fixed: N2
- fixed: N3
- fixed: N4
- not fixed: N5 -- the new text is false for a table key kept as text from an answer, and for another scope (F1)
- fixed: N6

## New findings

**F1, blocks (factory/docs/knowledge.md:114, the last sentence; N5).** "The same value given again under a key of the table can be saved as a new row; it is not saved when it would only repeat a live text row, or when the live value is the same and came from your answer."

The last clause is false in two cells. Both were run in one closing file (`plan.json`, route `answer`), with the source `found:README.md`:

- Table key kept as text, from an answer, whose stand becomes known. Live: KN-5 `stand ghost: commands.run: run it (their answer)`. The file held `stand.variants.ghost.address` and `commands.run: run it` at `stand:ghost`. Result: written as KN-12 `(stand:ghost) commands.run: run it`; KN-5 stays live. The live value was the same and came from the answer. Code: `knowledge.go::Holds` skips the text once the stand is known, `moved` leaves a row from an answer alone, and `save.go::ending` looks only at the key row of that scope.
- Another scope. Live: KN-1 `commands.test: go test (their answer)` at `project`. The same key and value at the known `stand:st1` was written as KN-11. The sentence names no scope.

Replace the sentence with: "The same value given again under a key of the table can be saved as a new row."

The refusals need no list: the sentence before it already names `knowledge not written` with the reason.

**F2, does not block (factory/docs/knowledge.md:114, second sentence; the text came from the earlier verdict's N3).** "The stages are told to write what they learned into their own files: facts, key values, ends of rows, and *needs*."

This is not so for two stages. The brief of checking (`5-free_check.md` in the builder's grid) has no `learned` list and no word on writing such rows; a checker is told only in the answer turn, if it asked something. The brief of planning asks in `learned` for rows from the answers to its own questions and for needs, not for other facts. Same class as the earlier N6, which did not block; fix it in the same edit.

Replace with: "A stage can write what it learned into its own file: facts, key values, ends of rows, and *needs*."

## The other added sentences, one line each

- N1, "With no mark the project counts as not onboarded ...": holds. With no mark the start was refused; with an unreadable `knowledge.yaml` it started, as the next paragraph says.
- N2, "The text tells the agent to write `onboard.json` ...": holds; step 3 of the onboarding brief.
- Sweep, "At `project`, and at a stand or area that is known ...": holds. Runs: project (KN-3 to KN-13), known stand (KN-11 to KN-14, KN-29 to KN-30), known area (KN-23 to KN-25), only the last live; over a row from an answer, refused at project and at a known stand. `areas` and `secret_patterns` always come from an answer, so the exception covers them.
- N3, "... those of one answer from one file": holds (`save.go::owners`; the builder's four-file run).
- N3, "an end of a row that cites such an answer is saved from whichever file holds it": holds; ends from the plan, work and both checkers' files were applied.
- N3, "Of the others it saves only the rows of one closing file, which is ...": holds. The two routes the builder had not run: in an onboarding only `onboard.json` was saved and a stray `plan.json` was not; in an `answer` request only `plan.json` was saved and a stray `work.json` was not.
- N3, "one of them that stands only in another file is left out without a message": holds; no line in either run.
- N4, "`factory knowledge set <key>` never replaces such a row ...": holds. Refused: KN-1, KN-15, KN-21, KN-22. Beside it: KN-16 (key outside the table), KN-20 (unknown stand), KN-27 (stand ended).
- N4, "`factory knowledge add` with `--supersedes` ... is refused too ...": holds. Tried a key row, a text row, a known other scope, an unknown stand and a source that is itself an old answer: always refused, with one of the two messages.
- N4, "For `areas` and `secret_patterns` a `set` whose source is not an answer is refused first, ...": holds, also over a live `areas` row from an answer.
- N6, "Only an answer you give in that request can replace it, so a stage has to ask you": holds. `set`, `add --supersedes` and `stale` citing an answer of an earlier request were all refused (`answerRule`).
- N6, "the program saves the row the stage writes from that answer when the request finishes": holds; the stage that asked owns the answer's rows (`answerOwners`).

## Trail

Read in full: the diff, the page, the earlier re-review, `tools/free/save.go`, `tools/knowledge/cli.go`, `keys.go`, `data/knowledge-keys.yaml`. In part: `tools/knowledge/knowledge.go`, `tools/free/onboard.go`, `data/assignments.yaml`, `data/free-stages.yaml`, the builder's briefs. `factory/RULES.md` was not opened: no mechanism is touched.

Runs, folder t-11177ERL-1, installed from pkg3 (its `data` equals the repository's):

- `proj`: an onboarding with a stray `plan.json`, to `done`.
- `proj2`: an onboarding with one answered question and seven rows, to `done`; one `answer` request with six `learned` rows and a stray `work.json`, to `done`; then about 30 `set`, `add` and `stale` commands over the grid.
- `proj3`: `free start` with no mark, then with an unreadable `knowledge.yaml`.
- `builder`: a copy of the builder's folder, read only.

Taken from the builder's runs, not run again: a request with checkers, a closing file with and without a `knowledge` list, a replacement by an answer of the same request. No emergency stop was set; no folder was deleted.
