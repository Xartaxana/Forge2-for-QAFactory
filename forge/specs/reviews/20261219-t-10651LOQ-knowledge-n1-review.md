# Review t-10651LOQ: N1 "one writing list per row" (w/t-10649LOQ, 65bcd618..9d6c661d)

Spec: `forge/specs/20261219-knowledge-answer-rows-draft.md` N1. Builder dispatch `scratchpad/pk-1/kn1.brief.md`, hand-back `kn1.handback.md` (it names commit af7f4e4f; the branch head is 9d6c661d, one commit over 65bcd618).

## Verdict lines

- N1 diff: blocker -- F1 (a part_answer clause the spec keeps and N3 replaces was cut), F2-F4 (lying comments, a read on routes that save nothing), F5 (new branches without a row), F6 (commit names 2 of the invariants). failure_class: capability.
- tests (Q5): fit_with_fixes -- 2 of 3 mutants killed; the asker-pass survivor is equivalent in N1 (why below); the other-request branch and the `knowledge: null` read have no row (F5).
- golden.json: fit -- `rows/brief_test.go::TestGoldenBriefs` renders the free_final row from assignments.yaml and compares it byte for byte with golden `want`; green in my DoD run. So `go test ./tools/rows/` checks it without `factory rows` (which exits 3 "W1 not built", reproduced).
- size audit: fit_with_fixes -- 81 added and 14 removed code lines in save.go, 12 and 8 in knowledge.go, comments excluded. It re-implements no helper. About 8 lines can be cut (F4). The rest of the overrun comes from spec items 2-3 themselves (`ran()` returning stages, `owners`), so the estimate was low.
- DUPLICATION AND CONSISTENCY: none found: `answerRe|"answer:|answer:\[` over factory/*.go non-test. `Cited` is the one parser (knowledge.go:179). The `HasPrefix(.., "answer:")` hits at knowledge.go:461 and :688 and save.go:343 are yes/no tests, not parsers. A `TrimPrefix(.."answer` grep found 0, and the same grep with "found" also found 0, so that shape is unused.
- CODE QUALITY: blocker -- F2, F3, F4.
- one road (Q12): fit -- lists come from the exit predicates of free-stages.yaml rows (`ran()`). `"free_` appears 0 times in save.go; the same grep finds 1 in save_test.go. No exclusion and no `remains:`.
- factory node: fit -- `project differs: n/a -- package-internal; free agent: as section 1` is in the spec's N1.
- judgment into code (Q11): fit -- "the last list keeps what lasts" is the spec's row, class judgment, ruled by the Lead (P27).
- VARIETY: fit_with_fixes -- a question with no `stage`, or an unasked n, falls to the first citing list with no block. One new stop: an unreadable `questions/<n>.json` now stops the saver on routes that write no row (F4).
- architecture/invariants: blocker -- F6.
- class completeness: the stale-comment class walked over factory/ (`r4 F1|both closing files|duplicate check across|both lists`, 6 hits). save.go:75, save_test.go:165-167 and run_test.go:100 belong to F3. brief.go:282-283 stays true only if F1 is fixed. gates_test.go:263 is unrelated. Siblings: `saveOnboard` has one list, so it has no owner conflict (spec: unchanged), and `closeAnswer` writes no row.

## Findings

1. **part_answer drops a clause the spec keeps** (factory/data/assignments.yaml:294; blocks). The spec's N1 item 4 quotes the replaced span ending at "if you are the final stage;" and says "The rest stays". N3 item 4 then replaces exactly "any other stage names the answer and its meaning in its reply, and the final stage writes the row", and N3's DoD greps it to 0. The builder removed it in N1 ("I read that as replacing it"). Effect on N1: a planner (edge r2 finding 1) or a checker that is answered gets a list naming only the executor, the final and onboarding. Nothing tells it what to do with a lasting answer. brief.go:282-283 ("the final writes the rows of the answers the other stages named") loses its referent. Fix: put the clause back after "...getting to know the project;" and before "The stage this list names ...". The part_answer text is not in golden (0 hits), so golden does not change.
2. **`Cited`'s comment is false** (factory/tools/knowledge/knowledge.go:183; blocks). The comment says "a number too big to parse is n 0, which Answers refuses". Measured: `strconv.Atoi("99999999999999999999999")` returns `9223372036854775807 ... value out of range`. The old code set n = 0 explicitly, and the diff removed that. The row is still refused (`AnswerOf`: n > len(qs)), but the refusal now reads "no question 9223372036854775807", and the discarded error is justified by a claim that is untrue. Fix: `if err != nil { return "", 0, false }`, or keep `n = 0` and keep the comment.
3. **Comments still describe the both-lists saver** (blocks; one class):
   - save.go:71-75 says "The knowledge rows are one list: work.json ... then save.json ...".
   - save_test.go:165-167 says save.json repeating the row is "refused as a live row" (the duplicate check), but the row asserts "already has its rows from".
   - run_test.go:99-100 says "the executor's learned row and the final's knowledge row (r4 F1: both closing files)" beside the count that is now 1. This comment sits next to the owned pin.
   Fix: reword all three.
4. **Unneeded work in the saver** (factory/tools/free/save.go; blocks, fix before merge):
   - (a) save.go:106 runs `owners` on every route, including route `answer` and zero facts. It reads stages.jsonl and every `questions/<n>.json`. Before the diff, `knowledge(nil)` returned at once and `closeAnswer` ran. Scenario: route answer with `questions/1.json` = `{`. Now save() returns "questions/1.json is not a JSON object", writes no `saved` row and leaves no path end. Fix: return from `owners` when no fact cites this request.
   - (b) save.go:101 `read && has`: `read &&` is dead, because saveFile returns has = false whenever read = false (save.go:139).
   - (c) save.go:29-31: the `seen` guard keeps the first stage of a form, but only the Work, Save and Onboard forms are read, and each has one stage. Cut it.
   - (d) save.go:172 and :179 call `Cited` twice per fact. Compute it once.
   - (e) save.go:69: `factOf`'s positional zero values; write a keyed literal.
5. **New branches without a row** (save_test.go; blocks):
   - (a) Another request's answer, save.go:180 `task == r.rec.ID` (new code). Traced: with that condition dropped, a save.json row citing `answer:<other>/1` resolves to this request's owner of answer 1. It is refused as "answer 1 already has its rows from doing the work", and no test catches it. The mutant was not run (probe cap). Add one save.json row citing another request to TestOneWriterPerRow; it should be written.
   - (b) Battery "a key null": save.go:141 `_, has = doc["knowledge"]` reads `knowledge: null` as carrying, and T4 passes null (gates.go:617, `v != nil`). Then last = save, and every work.json found row is dropped with no note. The spec ("carries `knowledge`") and the report leave null undecided. The report's battery n/a ("reads no new file") is wrong for a new key read through an existing reader. Add a row, with the decision as the Lead's.
   - Row to add to forge/batteries.json: `record-file: a new key read through an existing reader -- the rows above apply to that key`.
6. **Commit names 2 of the invariants N1 touches** (9d6c661d message; blocks: DoD "the commit names section 1's invariants"). It names One artifact one writer and A change finds its twins. Missing:
   - FACTORY 7, extended to every answer row;
   - "A fact with a reader function is read only through it" (`questionsOf`, `knowledge.Cited`);
   - Contracts "A detector never reads wording";
   - Universality "Closed variety lives in data" / AR-1 (S2);
   - "Every fix goes to the root cause" (red-before).
   Fix: amend the message, or have the merge message carry them.

## Seam and class notes

- N3 extends `owners`' lists and `last`. It must keep the two-pass rule (asker first, then first citing), and its edge "an executor in rework cites a checker's answer" is the first row that pins the asker pass. N3's item 4 needs the clause from F1 to exist.
- NH reads `has` and the `last` choice. Keep the `has` meaning (key present) or change it in F5b first.
- The run_test.go key literal (an AWS-style fake access key id, split in two) is the session's own form and not a finding, per the dispatch.

## Edges judged (spec N1 'edges:')

- **R1 answer pair**: A kept, A' refused with the executor's label "doing the work". TestOneWriterPerRow asserts the label, and labels differ from ids (free-stages.yaml). Correct.
- **Found pair**: F2 written, F no row. Correct.
- **Planner asked q1**: TestAnsweredFactSaved. Correct.
- **Two rules from one answer**: A and B. Correct.
- **Asker wrote no row**: D. Correct.
- **Checker-asked answer**: C. Correct.
- **Unasked n**: q9. Correct.
- **No `stage`**: `asked[n]` is "", which never equals a stamped id, so it is the same input as an unasked n. The n/a is accepted.
- **Another request's answer**: decided correctly, but no row (F5a).
- **Route work**: unchanged test, green.
- **Route answer**: correct, but it now reads questions (F4a).
- **save.json unreadable or without knowledge**: both give has = false. The without-knowledge row (TestAbsoluteSourceStoredRelative's found rows) pins it, so the unreadable n/a is accepted.
- **Onboarding**: returns before `owners`. Correct.
- **Takeover**: `saveOnce` is unchanged. Correct.

Battery, the rest:
- Absent file: save.json absent gives has = false; questions absent are the q9 case.
- Empty file: F4a.
- Key absent: tested.
- Key null: F5b.
- Wrong type: n/a, T4 refuses (gates.go:616-619).
- Very large: n/a, readObject's bound leads to read = false.
- Duplicate key and extra key: n/a, existing reader.
- Value out of range: F2.

## Spot-checks

- The builder's `similar:` claim (1 parser) holds; my own grep is above, with its control.
- Red-before is not re-run (it needs a base tree). Consistency check: all 8 base texts are distinct and the cited answers exist, so "base writes 8" is consistent. TestStartRunsStages' 2 -> 1 is consistent: the fixture's executor row is a found candidate.
- Cyrillic: 0 in the commit message and 0 in the added lines. Control: the same regex finds 314 in the spec. CRLF: 0 in the base and 0 in the head for save.go, knowledge.go and assignments.yaml.
- CI: the branch is not pushed, so there is no CI run to read. The Lead runs the four Go jobs (spec DoD).

## Probe

Control: `git status --porcelain` printed nothing; DoD green (below).
- M1 knowledge.go `n, _ = strconv.Atoi(m[2])` -> `strconv.Atoi("1")`, TestOneWriterPerRow: **killed** (an assertion FAIL listing KN rows, not a compile error).
- M2 save.go `facts[i].silent = true` -> `false`, TestOneWriterPerRow: **killed**.
- M3 save.go `range []bool{true, false}` -> `range []bool{false}` (asker pass dropped), TestOneWriterPerRow: **survived**. It is equivalent in N1. The asker pass differs only when an earlier list cites an answer that a later list's stage asked. N1 has two lists, work then save. The executor's T2 precedes any question the final asks, and the planner and checkers hold no list until N3. N3's rework edge pins it (seam note).
Afterwards `git status --porcelain` printed nothing; HEAD is 9d6c661d.

## Trail

- Read: crkn1.brief.md, kn1.brief.md, kn1.handback.md; spec N1, N3 and sections 1 and 3-5; the full diff.
- Read in the worktree: save.go (functions at 20-320), ask.go:20-95, state.go:75-100 and :524-554, answers.go, gates.go:608-630, run.go:217-232, brief.go:280-286, rows/brief_test.go:25-70, free-stages.yaml labels.
- `cd factory && go test -count=1 ./tools/free/ ./tools/knowledge/ ./tools/rows/ | tail -4 && go run ./cmd/factory pages_check` ->
  - `ok factory/tools/free 48.288s`
  - `ok factory/tools/knowledge 1.142s`
  - `ok factory/tools/rows 1.264s`
  - `pages check: ok`
- `go run ./cmd/factory rows walk` -> `W1 not built: knowledge-keys.yaml: world (C3-4)`, `exit status 3`.
- Scratch `scratchpad/t-10651LOQ-1/main.go`: Atoi overflow -> `9223372036854775807 strconv.Atoi: parsing "99999999999999999999999": value out of range`.
- `python -B forge/tools/mutate_once.py --root /home/user/wt/t-10649LOQ ... --package tools/free --test TestOneWriterPerRow` x3 -> `outcome: killed`, `outcome: killed`, `outcome: survived`.
