# Code re-review: N2 fix round (t-10468LOQ on t-10466LOQ, diff e7a13ec2..b35350e4)

Against: `forge/specs/reviews/20261219-t-10466LOQ-n2-code-review.md` (F1-F9) and the Lead's rulings. Scope: the fix diff only.

## Verdict lines

- diff b35350e4: blocker -- 3 blocking (N1, N2, N3), 1 non-blocking (N4); failure_class capability.
- F1: fixed -- saidQuestion refuses a `### reply <n>` line before writeReply, and `get` stays `false` (T1). CRLF neighbour: `\r\n### reply 9\r\n` is accepted. That is safe, because the splitter uses the same regex. Row: TestSaidRefusesForgedReplyHead.
- F2: partly fixed -- (1) the miss print lists the options and the door. (2) part_ask and the craft page tell the stage to write the exact tokens. (3) the part_answer outcome line is wrong in four cases and has no row (N1).
- F3: fixed -- KeyInfo runs knownScope, ask prints the note, and the "already holds" note compares the slot. Residual, non-blocking: said's store-refusal print (ask.go:361) now gives no reason. The review's form was `(<scope> unknown)`.
- F4: fixed in form -- an unreadable store is a note, and an unknown key lists keys. Residuals: N2, N4.
- F5: fixed -- TestKeyQuestionFalseThenMaybe goes through the real AnswerOf.
- F6: fixed -- (a) said's no-options print is true. (b) Usage is corrected. The same lie comes back in keyOutcome (N1c).
- F7: fixed -- `grep -rn "knowledge add" craft data` -> 0 lines. Control: `grep -rn "knowledge" craft data` -> 35.
- F8: fixed in behaviour (TestAnswerOf), but by copying lookup (N3).
- F9: fixed -- the b35350e4 message names the RULES sections and P31.
- Deviations:
  - KeyState struct: fit (one read, reused by keyOutcome).
  - knownScope's door in the F3 note: fit (the review's own text; the operator part is labelled).
  - ScopeForm first: fit (knownScope passes a malformed scope, so the form must be checked before KeyInfo; only the order of refusals changes).
  - keyOutcome's "did not set on any absence": not fit (N1).
- class completeness: every print of an answer outcome was walked -- answerKey's 4 prints, keyOutcome's 2, said's ended print, `news`/askedText (q.Text only, covered by F2(2)). Defects: N1 and the F3 residual.
- Tests (Q5): fit_with_fixes -- probe: none -- no mutation runner with `--root` exists in forge 2 (tool: none yet). By reading, the new rows kill each new branch except keyOutcome. keyOutcome has no row (N1).
- DUPLICATION AND CONSISTENCY: N3. Otherwise none found.
- CODE QUALITY: N1, N2 (lying texts) and N3 (copy). keyedFields is about 43 lines with nesting at most 2.
- VARIETY: blocker -- an unreadable store becomes a definite "did not set" (N1b).
- One road: fit -- SetAnswer is still the one writer, and keyOutcome only reads.
- Hygiene: CR 0, Cyrillic 0 in the diff (control `тест` -> 4).

## Findings

N1 (blocking) -- `ask.go::keyOutcome` (ask.go:368-377) reads "this question's row is not live" as "her words did not set it", and gives every such case the same move: re-ask. T1:
- (a) `--scope stand:nosuch`, she says `true`. The line is "Her words did not set raise_permission ... ask again with the options [true | false]". Re-asking can never set the key until `stand.name` exists, so she is asked again for nothing.
- (b) Unreadable store. Every keyed question is reported as "did not set", although the outcome is unknown.
- (c) No options. "ask again with the options [] written out for her".
- (d) q1 set as KN-1, then superseded by q3 of the same slot. q1's line says "did not set".
Fix:
- no options -> "<key> offered no options, so her words set nothing".
- a KeyInfo error -> "whether her answer set <key> is not known (<why>)".
- a Problem -> "her answer could not set <key> (<Problem>)".
- another question's Source -> "<key> now holds <value> from <source>".
- otherwise the re-ask line.
Add one row that renders part_answer for a keyed miss and a keyed set.

N2 (blocking, lying text) -- keys.go:352 lists table rows, not names a stage can set. T1: `--key stand` -> "stand is not a key the factory knows; the keys are: ... stand ...", while `--key stand.name` is accepted. Fix: list `r.Key` when it has no `Fields`, else `r.Key+"."+field` for each field.

N3 (blocking, copy) -- `answers.go::AnswerOf` (answers.go:15-23) re-implements `state.go::lookup` (state.go:64-77): place, read rowsFile, the same branches, only to change one message. Fix: lookup wraps an `errNoRequest` sentinel when the rows file is not found, and AnswerOf maps `errors.Is` to `no request <task>`.

N4 (non-blocking) -- the F4 note quotes the whole read error: "(... move knowledge.yaml aside to start it empty, then record what you need again with factory knowledge add|set)". That tells a launched stage to empty the store, the door F4 named. Fix at keys.go:357: give only the text before the first `; `.

## Trail

- Read: the fix diff, writeReply, readReply, ask.go:55-90 and 300-380, SetAnswer/knownScope, keys.go KeyInfo, state.go:45-77. The tree was clean (`git status --porcelain` empty).
- No row: `grep -rn "Her answer set\|did not set\|keyOutcome" --include=*_test.go` -> only `did not settle` (run_test.go:591, the positive control of the same grep).
- T1, scratch copy (`git archive b35350e4`) at `/tmp/claude-0/s/381213511738/scratchpad/t-10468LOQ-1/factory`: `go test -count=1 -run 'TestZZEmpirics|TestZZKeyList' -v ./tools/free/` -> PASS. Excerpts:
  - forged head -> `err=free: a line of your words reads ### reply <n> ...`; `get -> "false (source: answer:r-8a64ec7f/3)"`.
  - `true`,`maybe` -> `get "true (.../1)"`.
  - `Allow` -> "her words are none of the answers that set raise_permission (true | false) ... --question 2".
  - q5 `true` -> "her answer could not set raise_permission at stand:nosuch ...".
  - keyOutcome q4 -> "... ask again with the options [] ...".
  - keyOutcome q5 -> "Her words did not set raise_permission ...".
  - broken store: keyOutcome q6 (set, KN-4) -> "did not set".
  - ask -> "note: project knowledge unavailable (... move knowledge.yaml aside ...)".
  - `--key stand` -> refused, the list naming `stand`; `--key stand.name` -> recorded.
- Final run, tree b35350e4: `go test -count=1 ./tools/free/ ./tools/knowledge/ ./cmd/factory/ ./tools/rows/` -> ok free 41.992s, knowledge 0.256s, cmd/factory 0.829s, rows 0.550s.
