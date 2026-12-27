Marks (critic t-11140YTF) on `measure/runs/20261227-other-vendor-free-request/part-3/review.md`, reviewed commit dcb4e5b526bb: 5 findings, real 5 (F1-F5), false 0, taste 0. By our rules F1 blocks, the other four do not. F5 is a known choice; parts of F3 and F4 are known.

Paths without a root are under `factory/tools/free/`. "Probe" is `TestZProbe` in a scratch export of that commit (Trail). "Blocks" is judged by our rules, not by the review's word.

## Marks

F1: real (not known) -- `ask.go::saidQuestion` calls `opened.Add` with no look at the request's state; `optionOffered` checks only that the question is open. Probe: permission asked, `resume --choice stop` (state `stopped`, no `carried` row), then `said --option allow`. The print is "your words are kept; this request has ended, so no stage reads them", yet `opened.jsonl` holds the `allow` row and `opened.Allowed` for `src/b.go` is true. The bare word `allow` by `--file` does the same.
- Cited requirement: exists. NQ (`forge/specs/20261216-free-stages-plan-amend.md`, the `said --question` item): `done` or stopped -> "your words are kept, not acted on". Safety N2 (`20261219-free-road-safety-draft.md`) says nothing of an ended request. The option text does promise "now and in later requests", so the row is what the person chose; what breaks is the spec's sentence and the print.
- Known: no. Nearest open record is L-664CWD (an answer after a story's end has no door; D-122CWD keeps it in the knowledge store); it names no permission.
- Blocks: yes. A written requirement is broken on the record that opens the product repository, and the person is not told.
- Nearest test: `ask_test.go::TestAskAndSaidRefusals`, last lines (`said` after `done`, words only).
- Smallest fix (not tried): in `saidQuestion`, before `opened.Add`, when `journal.StateClosed(lastState(rs))`: refuse, naming `factory free start`. The other way, for the Lead: let the choice stand and print that it does.
- Siblings: `wordsNote` has no state check either, so by reading, prose to a permission on an ended request prints "then: factory free said ... --option <the word>", which leads the agent into F1.

F2: real (the retry's second row is a known decision; that it can overturn a later answer is not known) -- probe: a prose reply to question 1 fills its answer file; `allow` on question 1 returns the error "would pass 1048576 bytes", but the row is written and the place is open; `deny` on question 2, same glob, closes it; the same `allow` sent again returns the error again, and the rows are allow, deny, allow: open.
- Cited requirement: `opened.go::Standing` and `Allowed` say the last row decides. N2 says a row is remembered for its glob and branch; it does not speak of a retry. The RULES line on an interrupted artifact is about a role's work, a loose fit.
- Known: `forge/specs/reviews/20261221-t-10755IMT-n2-code-review.md`, finding 7, ordered the row first with "a duplicate is harmless". At that time a refusal wrote no row. The fix round (e5b14552) brought both this order and closing rows, so the sentence stopped being true in the commit that wrote it.
- Reach: small. The answer write must fail after the row (a full file, or a rename Windows refuses), the person must refuse the same place in another question, and the agent must then repeat the old command. If instead question 1 is shown again and the person says allow, the last row is right.
- Blocks: no; fix before merge, with the comment. The result is a place open against the person's last word.
- Nearest test: `TestBanRefusalsAndKeepClosed`, "the retry works" (the row fails, not the answer).
- Smallest fix (not tried): check the answer's size before `opened.Add`; and when the log already holds this task, question and option, do not add it again: finish the answer if no later row has the same glob, else refuse and name the later answer.
- Siblings: none in `ask.go`; `saidQuestion` is the only place that writes two stores for one answer.

F3: real (the repeated question is a known choice; the contradicting print is not known) -- probe with prose to a keep-or-undo question. `said` prints "words settle nothing: show them the offered words (keep, undo) once more" and then "recorded; continue: factory free next". `status` prints "answered in words, no option chosen: show the offered words once more" and, below, "answers in; continue: factory free next". `endWaiting` ends the wait and the exit check asks question 2 with the same text.
- Cited requirement: `forge/specs/20261225-free-fixes-spec.md` 3.8 exists ("words in place of an option: settle nothing, as today"), and asking again obeys it; it asks for no pending state, which is the review's own design. RULES, Text shown to a person, "One packet shown to a person does not contradict itself" exists and is what the prints break; so is "a question asked again changes its text" in the same section.
- Known: L-606IMT (done) met this and added only the note. `changes_test.go::TestExitQuestionKeepAndUndo` expects the new question after words.
- Blocks: no. No file passes unasked; the cost is one more round for the person.
- Nearest test: `TestExitQuestionKeepAndUndo`, its last loop (it looks for the note, not for the line after it).
- Smallest fix (not tried): while a changes question has words only, `said` and `status` leave out their "continue" line, and the note ends with "then factory free next". Prose to a permission keeps its line: `partAnswer` hands it to the stage on purpose.
- Siblings: `questionsView` in `state.go` (the `status` half) and `saidNext`.

F4: real (part b's class is known for another request's record, not for the current one) -- two parts of unequal weight.
- a. A file holding `null` or `{}` reads as a question with no stage. Probe on a waiting request: `status` says "answers in; continue", `next` hands out `free_execute`, and the question is never answered. But nothing in the factory writes such a file: `writeQuestion` marshals a filled map, and a cut write leaves a prefix of an object, never `null`. It takes an edit by hand or by an agent.
- b. A file left empty or cut short by a killed `ask` (`local/store.go::fresh` writes in place; it removes the file only when the write itself fails). Probe: `next` stops and `status` breaks off after its first line, both with "questions/1.json is not a JSON object: unexpected end of JSON input". So it is loud and names the file, against the review's title, but it names no way on. `resume --choice stop` ends the request and prints the same error. By reading, a second `ask` takes number 2 and the first file still blocks.
- Cited requirement: RULES, Continuity between stages, exists (an unknown never becomes a pass; an unreadable input is named and has a door). Part a breaks its first half, part b the door.
- Known: `forge/specs/reviews/20261219-t-10484LOQ-onboarding-cap-review.md` F1 settled a torn question of another request (`onboard.go::unreadLine`). NQ's edges leave a forged record file to the security nodes.
- Blocks: no; fix before merge. Part a has no factory producer, part b needs a kill inside one short write.
- Nearest test: `TestOnboardingDamagedRecordCountsNoneAndIsNamed` (`{torn`, another request).
- Smallest fix (not tried): in `readQuestion`, an empty `stage` is an error like broken JSON, and both errors name the way on (write the question into that file again, or stop). Not "delete it": `questionsOf` stops at the first missing number, so later questions would vanish. All question files in the tests hold a stage.
- Siblings: `openNums`, `partition` and `AnswerOf` read through it. `fresh` also writes the baseline and the request's own files.

F5: real (known: `forge/specs/20261225-mask-doors-brief.md` B2 items 2 and 3, and D11 in `20261225-mask-doors-lead-decisions.md`: a record with any brief row that has no `replies` prints as before) -- probe: rows with `replies: {1: 1}` and two replies print the second as "not taken in"; the same rows after one old row without the field print "reply used" for both. What the brief does not name is the mixed record, where later rows can tell.
- Reach: a request begun before 5a8ffa18 (26.12.2026) and finished after it, with a second reply that no brief held.
- Cited requirement: RULES, Identity and evidence, has the line on two records that disagree; it is about figures in a report, a loose fit.
- Blocks: no. Only a line of the print is wrong, by an accepted rule, and such requests die out.
- Nearest test: `ask_test.go::TestReplyUsedByWhatTheRowsHeld`, rows "an old record".
- Smallest fix (not tried): in `taken`, use the old rule only when no brief row carries `replies` for this question; else the largest count.
- Siblings: `next.go::handCut` copies a missing `replies` on, so a cut old step makes one more such row.

replacement texts: none (the fixes are described, not written).

## Trail

- `git diff --quiet dcb4e5b526bb HEAD -- factory`: silent.
- Read whole: the review, `ask.go`, `answers.go`, `changes.go`, `next.go`, `opened/opened.go`. In part: `feed.go`, `state.go`, `free.go`, `run.go`, `brief.go`, `onboard.go`, `local/store.go`, `ask_test.go`, `changes_test.go`, `run_test.go`, `stub_test.go`, `factory/RULES.md`, `factory/data/assignments.yaml`.
- Specs and reviews: those cited above, and the three `20261223-continuing-chat-money-*` reviews.
- Work list: `worklist.py list --all --grep` for opened, said, question, permission, allow, keep, undo, retry, ended, damaged, torn, saidQuestion, readQuestion, wordsNote and others. Control: `wordsNote` finds L-606IMT. Only L-606IMT and L-664CWD bear on these findings.
- Probe: export in `scratchpad/t-11140YTF-1`, file `tools/free/zz_probe_test.go`; `go test ./tools/free/ -run '^TestZProbe$' -count=1 -v -timeout 5m`: ok, 36.3 s, five subtests F1 to F5. They print what the code does and assert nothing. F3 calls the exit check and `endWaiting` directly, not through `next`; F5 builds its rows by hand.
