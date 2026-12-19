# Re-review 4 of N2 fix round 4 (t-10466LOQ), critic t-10472LOQ, 19.12.2026

Scope: `git -C /home/user/wt/t-10466LOQ diff 748e5f3d..af9f43ed` (6 files, +161/-65), head af9f43ed, against spec `forge/specs/20261218-project-knowledge-spec.md` "Revision r4" and re-review 3.

verdict: blocker
failure_class: spec -- r4 item 1 lists the checks inside `SetAnswer` only. Two refusals on the same road sit outside that list: the 1 MiB bound in `save` and the separator check in `said`. The builder carried out the list as written. The invariant is right; the list of checks it covers is incomplete.

- invariant (Q1): blocker -- two inputs pass `ask --key`, and on a store that has not changed her answer is then not stored (F1, F2)
- herSet / AnswerProblem / SetAnswer: fit_with_fixes -- one predicate, and the write runs no check of its own (verified); F1 adds the size bound to it
- keyedFields / storedOrRefused: fit_with_fixes -- the unknown-scope door works; one refusal text is false and has no door (F3)
- tests (Q2, Q5): fit_with_fixes -- the r4 item 5 table is complete; the "every option" quantifier has no row (F5); the two rewritten tests still prove what they proved before
- refusal texts (Q3): fit -- no caller prints SetAnswer's error (`ask.go::answerKey`, its only caller, drops it), so neither deviation changes a visible line; the spec's "said prints the reason" edge is not met (F4)
- one road: fit -- `herSet` is the only place that decides "stored", and ask and write both reach it; `KeyInfo` and `settable` share `answerSets`
- factory node: fit -- `project differs:` / `free agent:` come from the frame spec's whole-spec lines; this round adds no form a project could hold another way
- VARIETY: fit -- an unknown stand or area is refused with knownScope's door plus a working alternative (ask without --key); an unreadable store gives a note, never a block
- DUPLICATION AND CONSISTENCY: fit -- `storeError` merges the two StoreError builders (keys.go). The size check of F1 must not become a second copy of `save`'s bound (see the fix). none found otherwise: grepped `StoreError{`, `CheckOptions(`, `valid(s, "--key"`, `answerSets(` over factory/tools
- CODE QUALITY: fit -- new functions are under 30 lines with at most 2 levels of nesting; no dead branch. herSet's `answerRe` case cannot be reached from either road (request ids are checked by `record.Open`, the stand-in is `ask/1`); it is a guard, not a lie
- hygiene: fit -- LF in all 6 files, as at base (grep -c CR = 0)
- class completeness: every check on the write road walked: said (lookup, questionsOf, n range, readReply empty/size/separator, writeReply total cap), answerKey (no options, trimmed membership), herSet (all 10), save (Locked, read, marshal, 1 MiB bound, Write), next read (validateHistory/validateEntry, checkKeys/personProblem). Gaps: the separator (F2) and the 1 MiB bound (F1). writeReply's total cap depends on her own earlier replies (the record changed), so it counts as the third outcome.
- probe: none -- forge 2 has no mutation runner with `--root` (tool: none yet). Instead I built the scenarios as scratch tests in a copy (`/tmp/claude-0/s/381213511738/scratchpad/t-10472LOQ-1/factory`); the worktree was not touched.

## Findings

F1 (blocks merge). `knowledge/knowledge.go::AnswerProblem` does not run `save`'s 1 MiB bound.
Surface: the save step after `change`. Scenario (scratch test `TestScratchSizeBound`, run): fill the store until 250 bytes remain under 1 MiB. `AnswerProblem(s, "raise_permission", "project", ["a"×200])` returns `<nil>`, so ask records the question. `SetAnswer` with that option then returns `knowledge.yaml would pass 1 MiB with this record, so nothing was written; move knowledge.yaml aside ...`. The store is byte-identical between the two calls, so this is not the named third outcome "at that moment". Next, `said` prints "could not set ... stays as it was". `keyOutcome` (store readable, slot empty) tells the stage "to set it, ask again with the options [...]". That re-ask passes ask and fails again: a dead door.
Fix: one step for the append and its bound. Split `save`'s marshal+bound into `fits(d document) ([]byte, error)`, called by `save`. Then add `herAppend(s, a, d *document) (string, error)` = herSet + Seq/Supersedes/append. SetAnswer runs `herAppend` inside `save`. AnswerProblem runs `herAppend` on a copy of `d` (events cloned) and then `fits`, once per option. Each check then has one home, and the bound's text ("move knowledge.yaml aside") becomes ask's refusal with a working door.

F2 (blocks merge). An offered option that contains the reply separator passes ask, and `said` refuses her words verbatim.
Surface: checks `said` runs before SetAnswer (`ask.go::saidWrite`, `replyHead`). Scenario (scratch test `TestScratchSeparatorOption`, run): `ask --key raise_permission --options '["yes\n### reply 1","false"]'` -> `question 1 recorded`. `said --question 1` with stdin `yes\n### reply 1` -> `free: a line of your words reads ### reply <n>, the answer file's separator; reword that line and say it again`. Her words are an offered option, yet they are neither stored nor even kept, which is none of the three outcomes.
Fix (also closes F3, in the one home of the option rule): `knowledge.go::CheckOptions` refuses an option that has a line break or leading/trailing space: "an option is one line of her exact words, with no leading or trailing space". ask (optionsOf) and the write (herSet) both read it, and it holds even when the store is unreadable at ask, where AnswerProblem returns before herSet runs.

F3 (blocks merge, RULES Refusals and doors). A padded option is refused at ask with a false line and no door.
Scenario (scratch, run): `ask --key raise_permission --options '["true"," x"]'` -> `free: her words name no offered option`. She has said nothing at ask, and the line names no move. Cause: `storedOrRefused` passes herSet's membership text through as `free: %w`. This is the only herSet text that ask can reach and that no earlier ask check covers (scope is covered by ScopeForm, options by optionsOf, the key by KeyInfo). The CheckOptions fix of F2 removes it. Otherwise, map it to "an option is her exact words; remove the leading or trailing space of <option>".

F4 (fix before merge, spec fit). The r4 edge "the scope becomes unknown between ask and reply -> the write refuses, `said` prints the reason" is not met.
`ask.go::answerKey` drops SetAnswer's error. Scenario (scratch, run, hand-written question 2 at `stand:nosuch`, reply `true`): `her answer could not set raise_permission at stand:nosuch, so it stays as it was; the asking stage gets her words` gives no reason. The same line follows F1's bound refusal.
Fix: append the reason, `... at %s (%s), so ...` with `s.RedactText(err.Error())`. Or have the spec say the reason is printed only by keyOutcome's Problem line. That decision is the Lead's.

F5 (fix before merge, tests Q5). `knowledge/keys_test.go::TestAskMeansStored` holds the r4 item 5 table whole, but every row is homogeneous: all of a row's options store, or none do.
A mutant `replies := options[:1]` in AnswerProblem survives every row. This is reasoned, not run (no runner). With options `["true"," x"]` it would let ask accept a question whose second option is never stored. The assertion `(problem == nil) != (err == nil)` cannot hold a mixed row.
Fix: assert per row `problem == nil` iff every option stores, and add a mixed row. After the F2 fix that row is `["true","sk-live-1"]` caught by optionsOf, and a herSet-level mixed row is `["true"," x"]` if CheckOptions does not change. Checks no row of this test catches when removed: membership (held by `knowledge_test.go::TestPersonAnswerSetsKey`, "yes please"), rules-load error (no broken-table row; the earlier KeyInfo refusal covers it on ask), source form (equivalent: both roads always meet it).

## Seam and class notes
- Q3 deviations. (a) SetAnswer reads the store before its checks: on an unreadable store a non-option reply would now get the store error. answerKey checks membership first, though, so the line she sees is unchanged. (b) The Join order (value before key) cannot be reached together: a key name that fails `valid` is refused earlier through answerSets/KeyInfo, and in SetAnswer the `can` error comes last. No visible line changes.
- Q4. `a question that names a key offers her the answers: --options ...` works as a door. The unknown-stand refusal keeps knownScope's closing-file door, which the asking stage can use only after its end, and adds the ask-without-key door, which it can use now: together they leave a move. The store note `her answer may not set` is true in every state. KeyInfo still runs before the --options check, so `--key stand` (no options) still gets the "the keys are" list (TestKeyOutcomeLines).
- Q5. TestAskKeyNotes still proves the pre-r4 file's "none was offered" line and the store note; the scope note was removed by r4. TestKeyOutcomeLines still proves all six keyOutcome lines. Its hand-written q4 exercises the Problem line for an unknown stand, which is what a stand staled after ask reads as.
- Residual: none outside this node; F1-F5 are fixes for this round.

## Spot-checks
- Builder's claim "SetAnswer holds no check of its own": confirmed. Its closure is herSet + Seq/Supersedes/append; the only other check is `save`'s, which is F1.
- Builder's claim "keyedFields refuses on AnswerProblem's error": confirmed, StoreError excepted (the note).
- Re-review 3 F1 (masked / non-UTF-8 key name): `answerSets` now runs `valid(s, "--key")`, rows `closed_points.sk-live` and `closed_points.\xff` pass.
- Redaction does not depend on the store (`cmd/factory/project.go`: `secretrows.Load(s.Package)`, package table only), so `s.Check` gives the same answer at ask and at reply. Positive control: grep `Redact` found the setter at project.go:87.
- The task id and number differ (`ask/1` vs `<rec.ID>/<n>`): `answerRe` is met by both, since request ids are checked in `record.Open` (record_test.go "is not a request id"). Reply trimming: herSet and answerKey both use `strings.TrimSpace`, and personProblem trims each reply too.

## Trail
- Read: the diff (whole); spec r4 and N1/N2 frame (`sed 1,140p`); knowledge.go 60-360, 640-700, 765-790; keys.go 135-260, 345-420; ask.go 60-100, 280-470; feed.go 173-193; next.go 260-271; local/store.go 15-60; secret_rows.go Load; cmd/factory/project.go 75-100; RULES.md sections Refusals and doors, Text shown to a person, Contracts, Universality.
- `git status --porcelain` in the worktree: empty. CR count of the 6 files and of the base knowledge.go: 0.
- Control run: `cd /home/user/wt/t-10466LOQ/factory && go test -count=1 ./tools/free/ ./tools/knowledge/`:
  `ok  	factory/tools/free	44.029s` / `ok  	factory/tools/knowledge	0.660s`
- Scratch runs (copy only): `go test -count=1 -run TestScratch -v ./tools/knowledge/ ./tools/free/`:
  `remaining bytes: 250` / `AnswerProblem: <nil>` / `SetAnswer: knowledge.yaml would pass 1 MiB with this record, so nothing was written; ...` / `MISMATCH`;
  `ask: "question 1 recorded; ..." <nil>` / `said: "" free: a line of your words reads ### reply <n>, the answer file's separator; ...`;
  `said stand gone: "her answer could not set raise_permission at stand:nosuch, so it stays as it was; the asking stage gets her words\n..."`;
  `ask padded option: "" free: her words name no offered option`.
