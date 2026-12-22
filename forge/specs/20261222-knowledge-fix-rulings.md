# Rulings on the draft forge/specs/20261222-knowledge-fix-draft.md (the Architect, 22.12.2026)

The draft of designer t-10775IMT (nodes K1 and K2) returned six forks. Three are the owner's and wait for her word (work-list record L-568IMT); three are technical and are decided here, until the owner's word.

The owner's forks, as the cards are written and as they are put to her:
- F1, how a permission she gives always reaches a stage: the cards are written on (a) in the designer's cheaper form, with no stored mark: every row that cites the person's answer is handed to every stage. On the measured store that is 13 of 64 project rows. The six rights keys and their clause leave. A stored mark set by the writing stage costs about 25 lines more and a new stored field.
- F4, marking knowledge outdated: the cards are written on (a), a `stale` row in the closing file.
- F6, keys with no reader or producer: the cards are written on (a), the rows leave with their code, the ticket prefix and the documentation language included.
A builder of K1 starts only when F1 and F4 are answered; a builder of K2 only when F6 is answered.

The Architect's forks:
- F5s, the `since` column: (a) it stays; factory/RULES.md requires it, and its check moves to the package's Go test.
- F3t, a stored row of a removed or narrowed key: (b) read as a text note "<key>: <value>", the same as the write treats an unknown key. This replaces the direction the Architect gave in the brief (skipped and named): one input has one meaning on read and on write, the row's content keeps reaching the stages, and about 10 lines leave (the skipped map, its note and the context line). K1 step 3 and the expected texts of K1 rows 2 and 7 and K2 row 6 follow (b).
- Fs, the order against the merge draft: (a) K1 and K2 land before node M1 of forge/specs/20261222-duplicates-merge-draft.md; node M2 has disjoint owns and may run beside them.

K2 step 0, measured by the Architect on main at 68564e17 (output kept in the plan critic's given): `git log --oneline -S` finds the first commit of `"area,omitempty"` (d536c9f5) and of `personRow` (1f52d40a) in factory/tools/knowledge/knowledge.go; `git tag` prints 0 tags, `git tag --contains` of either commit prints nothing, and `gh release list` prints no release. No release ever carried either name: `Area` and `personRow` leave whole, as the card says for this result.

The order of all nodes on shared files: R1, R2, N3, G, S, K1, K2, M1; M2 beside them after R1.

## Rulings on the plan review (forge/specs/reviews/20261222-t-10775IMT-knowledge-plan-review.md, critic t-10778IMT)

The review's verdict is blocker on K1 and K2 with failure class spec; every fix is a sentence in a card and the architecture holds, so no repeat review of the plan follows. The builders build the draft with the lines below; findings are cited by the review's numbers.

Node K1:
- 1, taken: a row whose key is the secret patterns key (keys.go::secretPatternKey) never reads as text under F3t (b); it stays keyed and its gate stays event.validate, so a dotted or narrowed secret patterns row refuses the read loudly as today. Test row: the store of the review's finding 1 is refused; a plain row still gives its pattern.
- 2, taken: the text reading is a view: a per-sequence mark that the live list and the observation read; the stored events are never rewritten. Test row: a store with a narrowed row and one added row keeps the old event byte-equal.
- 3, taken: free/save.go::factReason reads `why` for a stale row and free/gates.go::rowWhereProblems asks no scope for it. Test row 3 gains: a `why` over the text limit is refused; a row holding both `stale` and `key` is refused.
- 4, taken: the node also owns factory/cmd/factory/project_test.go (the rows on the removed rights key) and factory/tools/rows/testdata/briefs/golden.json.
- 5, taken, and narrowed by the Architect, until the owner's word: a stale row, and by the same rule a replacing row, ends a row that cites the person's answer only when its own source is an answer of the current request, never an older recorded answer; the builder says in its hand-back whether the replacing road shared the gap. The end print for such a row uses the form that tells the person her answer's row was ended and asks her to say so if that is not what she meant (W-646LOQ).
- 6, taken: the final stage's sentence says it carries the stale rows of the earlier stages; the planner and the checkers are left out on purpose (they judge the plan and the result; a measured case brings them in).
- 7, taken: the estimate reads about 55 to 70 code lines added.

Node K2 is split in two, serial (both touch knowledge.go), finding 13:
- K2a, the table and the keys: findings 5, 6, 7 and 11 of the code review (the draft's steps for the columns, the keys with no reader or producer, the one store reader, the table checks moved to the Go test).
- K2b, one printer and one way: findings 8, 9, 10 and 12 of the code review, with measure/tools/arm.py, forge/tests/test_score.py, the renamed golden and the exit_check test.
- dropped: the move of the outside-text fence into the local package -- no line leaves by it and it collides with the free files of node M1.
- 8, taken: the two pending marks (`docs_build`, `grounding`) are a map in rows/walk_check_test.go, where node S puts the walk; factory/data/record-schema.yaml and rows/schema.go stay unchanged; the owns follow.
- 9, taken: the DoD Grep reads `knowledge applicable|"applicable"`.
- 10, taken: K2b owns factory/tools/exit_check/check_test.go; K2a owns the tests that set the store's Prefix field (dashboard/capture_test.go, host_adapter/adapter_test.go) when the ticket prefix leaves; the cards name cmd/factory/exit_cli.go as a reader that goes on over a broken store.
- 11, taken: the refusal of a value that is not UTF-8 names no removed flag: "give UTF-8 text, or cite the file as source found:<path>"; one test row with a non-UTF-8 byte.
- 12, taken: the tests of the install-time check are re-pointed to the one store reader, never deleted: the 1 MiB refusal, the unreadable file, the secret patterns rows.
- 14, taken: keys.go::Value, knowledge.go::sessionKeyRefusal, and cli.go::notTaken, fieldList and notTakenErr leave; with the ticket prefix its row check leaves too. The verb `knowledge get` with its two helpers (about 35 lines) leaves in K2b: no instruction names it, and `knowledge list` prints the same rows.
- 15, taken: the card texts that still say "skipped and named" read as the text-note form.
- 16, taken: a write of a dotted secret patterns key keeps its refusal and its door.
- 17, measured by the critic: `find` under the owner's work folder to depth 7 shows one knowledge.yaml, the measured copy, with no `area` and no `by: person`; no release was ever published (K2 step 0). No other store is known.

The owner's forks, what the review adds for her: F1 (a) holds -- a stage gets 13 rows (about 1.5 KB) instead of one, inside the request's scopes only, and a row recorded as found never counts; F4 (a) holds with rulings 3 and 5; F6 (a) holds.

Battery: forge/batteries.json gains the record-file row "a row valid under the old table that a new release no longer permits" and a git-child row for the person's git config (the exit check plan review, F3).

## The owner's answer (W-693IMT, 22.12.2026)

She said yes to the three options as put to her: F1 (a), F4 (a), F6 (a). The builders of K1, K2a and K2b start on them. Decided by the Architect within her yes, and told to her: the rights of F1 are carried without a stored mark (every row that cites her answer is handed), the form the plan review measured; a row that cites her answer is ended or replaced only by an answer of the current request.

## After the code review of K1 (t-10794IMT, 22.12.2026), by the Lead until the owner's word

- Findings 1 to 10 are taken as the review gives them; its diff is the starting point, and the fix round may write it better.
- The price of finding 2 is taken: at the command line no command changes a row that cites the person's answer, their own secret pattern included. The door says so: say it in a request. This is the safe side: a stage can call the command line, and nothing it does there is shown to the person.
- Finding 6 binds K2b too: when `strict` leaves, the refusal of a dotted secret pattern stays.
