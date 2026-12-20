# Re-review t-10657LOQ: N1 fix round (w/t-10649LOQ, 9d6c661d..e1fbab8f)

Spec: `forge/specs/20261219-knowledge-answer-rows-draft.md` N1. Prior review: `forge/specs/reviews/20261219-t-10651LOQ-knowledge-n1-review.md` (findings 1-6). Hand-backs: `scratchpad/pk-1/kn1b.handback.md` (two commits, cbf2a0ee and e1fbab8f).

## Verdict lines

- N1 fix diff: blocker -- findings 1-6 are fixed. Two new fixes block the merge, both small: R1, a stale comment at save.go:101 that the e1fbab8f change made false (F3's class), and R3, four nesting levels in `owners` at save.go:163-183, added by the F4a fix. failure_class: capability.
- F1 (part_answer clause): fit -- fixed.
- F2 (Cited overflow): fit -- fixed. The refusal text is judged below. R2 is a non-blocking consistency fix.
- F3 (stale comments): fit_with_fixes -- the three named comments are fixed. R1 is a fourth one, made stale by e1fbab8f (blocks).
- F4 (a)-(e): fit -- all five are fixed.
- F5 (a) and (b): fit -- both have rows, and probes M1 and M2 kill them.
- F6 (invariants in the commit): fit -- cbf2a0ee names all 7.
- Lead ruling F5b (null read as absent): fit. No note is owed (reason below).
- tests (Q5): fit -- 3 of 3 mutants killed, and each expected value has a source. No duplicate row.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- R2: after F2, `fromAnswer` (knowledge.go:175) and `Cited` (knowledge.go:178) give different answers on an overflowed number. Search: `grep -rn "fromAnswer\|answerCited\|Cited(\|HasPrefix(.*\"answer"` over tools/knowledge and tools/free, non-test. The new `.([]any)` read matches onboard.go:34 (`doc["knowledge"].([]any)`) and `list()` (gates.go:100). It is not a re-implementation.
- CODE QUALITY: blocker -- R1 (a comment that is now false) and R3 (4 nesting levels, save.go:163-183). `owners` is 46 lines (save.go:154-199), under the line cap. The rest is clean.
- one road (Q12): fit -- the fix adds no name branch. `"free_` appears 0 times in the save.go diff.
- factory node: fit -- unchanged from the prior review (N1's `project differs:` / `free agent:` lines).
- judgment into code (Q11): fit -- null-as-absent is a data-shape read (a list or not), and the Lead ruled it.
- VARIETY: fit -- a null `knowledge` no longer silently drops work.json's found rows. An overflowed n is refused, not passed. An unreadable question file no longer stops a route that cites no answer.
- architecture/invariants: fit -- see F6. e1fbab8f names only "One artifact one writer". That is the invariant it touches; its red-before covers "Every fix goes to the root cause". If the Lead squashes, the merge message should carry the union of both fix commits. That is a note, not a finding.
- class completeness: I walked F3's stale-comment class over the fix diff's hunks and their neighbours in save.go: `existingNotes|both lists|both closing|r4 F1` found 1 live pointer, save.go:101 (R1). Sibling readers of `knowledge` in save.json: gates.go:626 and save.go:202 use `list()` (null gives none), onboard.go:34 uses `.([]any)`, and all agree with the new `has`. Siblings of `Cited`'s error direction: every write path reaches `answerCited` (see Spot-checks). `fromAnswer` is the one place that disagrees (R2).
- probe: 3 mutants, 3 killed. Control green, tree clean before and after.

## Findings

R1. **save.go:101's pointer "(existingNotes's rule)" is now false on null** (factory/tools/free/save.go:101; blocks, fix before merge). The comment says save.json is the last list when read "with its `knowledge`", else work.json, "(existingNotes's rule)". existingNotes (state.go:524-537) keeps save.json as the source when `existing` is present, even when it is null (`_, ok := save["existing"]`), and then prints "`existing` of save.json is not a list". Since e1fbab8f, the saver does the opposite for `knowledge: null`: work.json stays the last list. Input `save.json {"knowledge": null}`: the comment points a reader to a rule that would pick save.json, but the code picks work.json. Fix: say "save.json whose `knowledge` is a list (null reads as absent, Lead F5b) is the last list; else work.json's rows stay the last", and drop the existingNotes pointer. This is F3's class, from the same fix round.

R2. **`fromAnswer` and `Cited` disagree on an overflowed number** (factory/tools/knowledge/knowledge.go:175; does not block, fix in this round if the Lead takes it). Input: a T4 row with source `answer:<id>/99999999999999999999999`. The gate (gates.go:675, then SourceForm, then `fromAnswer` at knowledge.go:449) passes it as her answer's form. The writer (validateNew, then sessionSource, then answerCited, then `Cited` with ok false) refuses it with "an answer source is answer:<task>/<n>". So the gate says the form is right, and the writer says it is wrong. The doc comment calls `fromAnswer` "the one test". Before F2 the two agreed. Fix: `func fromAnswer(source string) bool { _, _, ok := Cited(source); return ok }`. Then the gate refuses at the gate with its form text, and the doc comments of both stay true.

R3. **`owners` now nests 4 levels** (factory/tools/free/save.go:163-183; blocks, fix before merge). The F4a fix wrapped the two-pass loop in `if cites`. The levels are `if cites`, then `for byAsker`, then `for i, f`, then `if _, got := ...`, and the assignment `owner[mine[i]] = f.st` sits five tabs deep (save.go:179, read with `cat -A`). Before the fix it was 3 levels, and the cap is 3. The CI cognitive job (go-cognitive) is the Lead's to read. Fix: move the `cites` block into a helper, for example `answerOwners(facts, mine) (map[int]rows.FreeStage, error)`, that reads the questions and runs the two passes, and call it only when `cites`. The final loop is unchanged, because it reads `owner` only when `mine[i] > 0`, which needs `cites`.

## The two rulings judged

- **Overflowed n is no answer source.** Error direction: safe. I traced every write: Add, then validateNew, then sessionSource, then answerCited (knowledge.go:504, 463-465). Set goes through keyRefusal and then add, so the same path. stale calls answerCited itself (knowledge.go:691-692). Every one refuses. `keyRefusal`'s `fromAnswer` permit (knowledge.go:540) cannot let it through, because add's validateNew runs after it. The refusal text "an answer source is answer:<task>/<n>" is the text the n 0 source already got (the regex `[1-9][0-9]*`, knowledge.go:172). It is less precise than the old "question N ... has no answer to cite", because it does not name the cause. The input is unrealistic, and the text no longer prints a number the agent never wrote. I accept it. R2 is the one change I propose, and it moves the same text to the gate.
- **`knowledge: null` reads as absent.** Fit. It matches every other reader of the key (`list()` gives nil for null at gates.go:626 and save.go:202, and onboard.go:34). The T4 gate admits null (gates.go:617, `v != nil`), so null is a legal "none". Reading it as "the final kept no list" is the no-loss direction: work.json's found rows are written and shown in the last print as written. **No note is owed.** `note` is for "a saver that kept nothing says what and why" (save.go:35). With null nothing is refused or dropped, and save.json carries no row to report. existingNotes' "not a list" line would be false here, because the gate allows null. Seam for NH and N3: `knowledge: []` still makes save.json the last list and silently drops work.json's found rows. That is the spec's rule ("an earlier list's unowned row is a candidate, and no row"), and the fix diff does not change it.

## Per finding of the prior review

1. Fixed. The head text reads "...getting to know the project; any other stage names the answer and its meaning in its reply, and the final stage writes the row. The stage this list names ...". This matches spec N1 item 4 ("The rest stays"). The base 65bcd618 and the head each have 1 hit of the clause, which N3's DoD grep needs.
2. Fixed. knowledge.go:183-186 returns ok false on Atoi's error, and the comment is true. M1 kills the change.
3. Fixed for save.go:71-75, save_test.go:165-167 and run_test.go:100. The new texts match the code: TestAnsweredFactSaved asserts "already has its rows from", and the run_test count is 1. R1 is new.
4. Fixed. (a) `owners` reads stages.jsonl and the questions only under `cites` (save.go:163-175). TestAnswerRouteIgnoresQuestions is red-before on 9d6c661d (hand-back), and M3 kills the gate's other side. (b) `read &&` is gone. (c) The `seen` guard is gone (last write wins, and each read form has one stage, per the prior review). (d) `mine[]` calls Cited once. (e) factOf uses a keyed literal.
5. Fixed. (a) TestOtherRequestAndOverflowSources: "O theirs" is written. The builder killed it with mutant `task != ""`. (b) TestNullKnowledgeReadAsAbsent, after the ruling: M2 kills it. The battery row "a new key read through an existing reader" is already in forge/batteries.json (record-file, cases `t-10651LOQ F5`).
6. Fixed. The cbf2a0ee message names One artifact one writer; A change finds its twins; FACTORY 7; reader function (questionsOf, knowledge.Cited); A detector never reads wording; Closed variety lives in data (AR-1, S2); Every fix goes to the root cause.

## Tests (Q5)

- Rows per behaviour: other-request (F5a), overflow (F2), answer route with an unreadable question (F4a), and null (F5b). F5a and F2 share one function and one world. Each has its own assertion term, so it is not a duplicate. Expected values: the review's findings and the Lead's ruling, as each row's `Expected from:` line says.
- TestAnswerRouteIgnoresQuestions asserts only `err == nil`. That is enough for its claim (the saver does not stop).
- All new rows use the file's one `saver` world. No subprocess per check: the run takes 0.02-0.05 s per row (mutant runs).
- Rewritten: TestNullKnowledgeIsCarried became TestNullKnowledgeReadAsAbsent. The spec does not keep the old behaviour, because the Lead's ruling replaced it.

## Spot-checks

- Write paths of an answer source, traced above: knowledge.go:487-505 and 630-653.
- Cyrillic: 0 in the added lines of the diff and 0 in both commit messages (Python `[\u0400-\u04ff]`). Control: the same count on the spec gives 314.
- CRLF: 0 in base and head for save.go, save_test.go, run_test.go, knowledge.go and assignments.yaml.
- CI: the branch is not pushed, so there is no run to read. The Lead runs the CI-only Go jobs.

## Probe

`git status --porcelain` was empty, and the DoD was green first (Trail). Runner: `python -B forge/tools/mutate_once.py --root /home/user/wt/t-10649LOQ --package tools/free`. Each run printed its control PASS before the mutant.
- M1 knowledge.go `n, err := strconv.Atoi(m[2])` -> `...; err = nil`, TestOtherRequestAndOverflowSources: **killed**. The assertion failed with reason "question 9223372036854775807 of request ... has no answer to cite".
- M2 save.go `_, has = doc["knowledge"].([]any)` -> `_, has = doc["knowledge"]`, TestNullKnowledgeReadAsAbsent: **killed** ("save_test.go:227: store" empty).
- M3 save.go `mine[i], cites = n, true` -> `n, false` (the questions are never read), TestOneWriterPerRow: **killed** (an assertion FAIL listing the KN rows).
Afterwards `git status --porcelain` printed nothing, and HEAD is e1fbab8f.

## Trail

- Read: crkn1b.brief.md, kn1b.handback.md, the prior review, spec N1 item 4 and N3 item 4, and the full diff 9d6c661d..e1fbab8f with both messages.
- `sed -n 163,183p tools/free/save.go | cat -A`: the line `owner[mine[i]] = f.st` starts with five tabs.
- Read in the worktree: save.go:15-40, 74-206, 340-360; knowledge.go:165-195, 400-470, 487-560, 600-700; keys.go:175-195; gates.go:100, 605-630; state.go:524-549; save_test.go:116-125, 168-230.
- `cd factory && go test -count=1 ./tools/free/ ./tools/knowledge/ ./tools/rows/ 2>&1 | tail -4 && go run ./cmd/factory pages_check` (control) ->
  - `ok factory/tools/free 49.032s`
  - `ok factory/tools/knowledge 0.549s`
  - `ok factory/tools/rows 0.621s`
  - `pages check: ok`
- mutate_once x3 -> `outcome: killed`, `outcome: killed`, `outcome: killed`.
