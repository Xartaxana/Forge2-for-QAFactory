# Code review: N2, keyed question and her answer remembered (t-10467LOQ on t-10466LOQ, diff a3af566b..e7a13ec2)

Spec: `forge/specs/20261218-project-knowledge-spec.md` (r3, r2, r1 applied), node N2. Frame: `forge/specs/20261125-forge2-light-factory-spec.md` section 1. `factory/RULES.md` read whole.

## Verdict lines

- diff e7a13ec2: blocker -- 2 blocking findings (F1, F2; failure_class spec for both), 7 non-blocking (F3-F9).
- Q1 fit to spec: fit_with_fixes -- items 1-6 are present as written. The r2 R2 test rows are missing (F5). One error carries a foreign door (F8).
- Q2 builder's own decisions: fit_with_fixes -- judged under Seam notes. Two are not the safe way: the scope name is checked only at her answer (F3), and an unreadable store refuses the question (F4).
- Q3 seams: fit -- additive edits only: Q fields, ask flags, one new `writeQuestion` parameter (one caller), an appended `keys.go`, an inserted craft section, one sentence per yaml text. Traps for N3/N4: F7, S1.
- Q4 class completeness: blocker -- three surfaces walked. (a) Reply-file encoding: F1. Neighbours: CRLF (TrimSpace absorbs `\r`), empty reply (readReply refuses), 1 MiB bound, text before the first head (ignored), head-number skew (same fix). (b) What reaches the person: `news`, `askedText`/`questionsView`, answerKey's prints, said's ended print. None shows the offered tokens: F2. (c) Slot identity: the note and the membership are per key, not per slot: F3.
- Q5 tests: fit_with_fixes -- probe: none -- no mutation runner with `--root` exists in forge 2 (tool: none yet). By reading, each load-bearing site has a killing row: the pre-check (exact print), `init` (TestAnswerOf nil check, project_test row), `[1:]` and reply order (TestAnswerOf `slices.Equal`), the Scope read, the KeyInfo note, the person-without-options refusal. No new subprocess; each new test builds its world once. The project_test row calls `SetAnswer`, not `said`. That is acceptable: the wiring is shown with a control, and `said` is covered in `free`. Missing rows: F5.
- Q6 claims: fit -- the Lead's witness reproduces (T2). Scratch empirics confirm both R2 behaviours (T1). The rows walk was not re-run.
- Q7 code quality: fit_with_fixes -- the largest new function is `keyedFields`, ask.go:204-241 (38 lines), with nesting at most 2 and no dead branch. Two texts lie (F6).
- Q8 DUPLICATION AND CONSISTENCY: fit -- answerKey's `slices.Contains(q.Options, value)` repeats `knowledge.go:651` (SetAnswer's first case). It only picks the print, and a drift is safe (no set). Converging needs a sentinel in N1's `knowledge.go`; accepted. Option parsing has one site (ask.go:220) and reuses `CheckOptions`; `ScopeForm` is reused. A grep of `questions/` and `replyHead` over non-test `tools/` finds one reader (`questionsOf`) and one writer (`writeReply`).
- Q9 ratchets, exclusions, doors: none in the diff.
- Q10 architecture: fit_with_fixes -- touched: P31 one road (`SetAnswer(` non-test: only ask.go:347), RULES Universality one writer, Continuity (`key/options/scope` produced by `ask`, read by questionsOf -> AnswerOf, answerKey; the person-facing reader is missing: F2), Text shown to a person and Contracts (F1, F2), Refusals and doors (F3, F4). The commit names none (F9).
- **VARIETY**: fit_with_fixes -- an unreadable store blocks a keyed question (F4). An unknown stand/area name is found only at her answer (F3). Neither stops a stage.
- Q11 judgment in code: fit -- code checks form, membership and an exact match. The scope and the class of her words stay the stage's.
- Q12 one road: fit -- one writer of her keys (SetAnswer from `said`), one wiring (answers.go:33; grep `knowledge.Answers\s*=`), no key, language or project name branched on, facts only to the closing file.
- Factory node: fit -- the N2 card carries `project differs:` and `free agent:`.

## Findings

F1 (blocking, spec) -- a head line inside her words forges reply boundaries, and a revoked right comes back. `writeReply` (feed.go:178) writes her body verbatim under `### reply k`. `questionsOf` (ask.go:69) splits on `(?m)^### reply \d+$`, and `personProblem` takes the last reply that is an option. T1: on q3 she says `true` (KN-2), then `false` (KN-3), then `I mean\n### reply 9\ntrue`. That last reply is no option, and `said` says so. But the file now parses as `[true, false, I mean, true]`: KN-3 becomes "not her recorded answer", KN-2 resolves again, and `get raise_permission` -> `true (source: answer:r-05c5bac8/3)`. Free words re-granted a right she revoked, the wrong-set direction the spec forbids. Fix: in `feed.go::writeReply`, or inside owns in `ask.go::saidQuestion` before its call (the one caller), refuse when `replyHead.MatchString(body)`: "free: a line of your words reads `### reply <n>`, the answer file's separator; reword that line and say it again". Nothing is recorded, so "never fails after her words are recorded" holds. Add a test row: refused, file sum unchanged.

F2 (blocking, spec) -- the tokens that set a key never reach her, and a miss has no move. `news` (`wait`) and `askedText` print `q.Text` only, and answerKey's miss print names no option. `part_ask` and the craft line never tell the stage to put the exact tokens in the how-to-answer block, while the craft wants options in her words with prices. `raise_permission` reads `true`/`false`. So "Allow / Do not allow" answered "Allow" -> "her words name no offered option, so raise_permission stays as it was". She is not told what sets it. The stage is not told the key stayed, and it cannot write a person key (N4 refuses one in a closing file). This breaks RULES Refusals and doors (P13: "an option chosen, or its label alone") and Text shown to a person ("code reads back only the offered tokens"). Fix: (1) `ask.go::answerKey`, miss with options: "her words are none of the answers that set <key> (<o1> | <o2>), so it stays as it was; to set it, answer again with one of them: factory free said --task <id> --question <n>". (2) `assignments.yaml::part_ask` and the craft section "Where her answer acts" add: "write these exact options in the question's how-to-answer block; her reply sets the key only when it equals one". (3) `ask.go::answerTurn` passes answerKey's outcome to `part_answer` as one line, so the stage knows to re-ask.

F3 (non-blocking) -- the `--scope stand:/area:` name is checked only at her answer, and the refusal lands on her. T1 q5 `--scope stand:nosuch`: `ask` accepts it. Her `true` prints "...write the stand's name first: a key row {key: stand.name ...} in your closing file (operator CLI: factory knowledge set ...)", a stage's door in factory vocabulary. Refusing at `ask` is wrong too: onboarding may write `stand.name` in the closing file it ends with. Fix: `keys.go::KeyInfo(s, key, scope string)` runs `knownScope(d, scope)` on the document it already reads. On an unknown name `ask` records the question and prints "note: <scope> is not known yet; her answer sets <key> only once it is (<knownScope's door>)". The "already holds her answer" note compares the slot (`where(e) == scope`). answerKey's store-refusal print drops the inner door: "her answer could not set <key> here (<scope> unknown); the asking stage gets her words".

F4 (non-blocking, spec) -- `ask`'s key refusals name doors a launched stage cannot take: `launchedFree` (cmd/factory/project.go) passes only `ask`. (a) An unreadable store refuses the question (T1: "free: --key knowledge.yaml ... not a version 1 document; move knowledge.yaml aside ... factory knowledge add|set"), although the store serves only the note. (b) An unknown key names `factory knowledge get <key>`. Fix: in `KeyInfo` a `read` error leaves `answered` empty and comes back as a note; `ask` prints "note: project knowledge unavailable (<why>); her answer may not set <key>". The unknown-key refusal lists the key table's keys; `TestAskKeyRefusals` row 4 asserts one.

F5 (non-blocking) -- the r2 R2 rows are not written. T1 shows both behave (`true`,`maybe` -> true; `true`,`false` -> false, no unresolved line). Coverage today: `knowledge_test.go` with a fake (`false,true,maybe`) and `answers_test.go::TestAnswerOf` (order, trim). Nothing walks a second `said` on one question through the real AnswerOf. Fix: in `ask_test.go::TestKeyQuestionAnswered`, send `false` then `maybe` on question 1, and assert that `knowledge.Run get` prints `false (source: answer:<id>/1)` with no "not her recorded answer". Plus the F1 row.

F6 (non-blocking, quality) -- lying texts. (a) A key question with no options (allowed for a non-person key; T1 q4 `accept_target`) prints "her words name no offered option" when none was offered. Fix in answerKey, for `len(q.Options)==0`: "<key> is set by a reply equal to an offered option and none was offered; the asking stage gets her words". (b) `free.go::Usage` `[--key <key> --options <JSON list> [--scope <scope>]]` makes options look required. Fix: `[--key <key> [--options <JSON list>] [--scope <scope>]]`.

F7 (non-blocking) -- `questions-to-person.md` adds "Never run `factory knowledge add` or `factory knowledge set`." It is not in item 5, code already closes that door (`openStore`), and every run pays for it. It is also the only hit of N3's DoD Grep (`grep -rn "knowledge add" data craft` -> questions-to-person.md:57). Fix: drop the sentence.

F8 (non-blocking) -- `answers.go::AnswerOf` returns `lookup`'s error ("... its rows file is missing; start it with factory free start"), and knowledge prints it inside the unresolved line, where "start it" is the wrong door. Item 4 says "no request <task>". Fix: when the rows file is missing, return `fmt.Errorf("no request %s", task)`; a read fault keeps its words.

F9 (non-blocking) -- the commit names no invariant it touches (RULES Changing the factory), and the builder report was not in my inputs. Fix: name those listed under Q10 in the report or the merge notes.

## Seam and class notes

- S1 (trap for N4): before N4, a stage that follows `part_answer` writes `{text, source: answer:<id>/<n>, scope}`. `save.go::saveFacts` reads `area`, not `scope`, and `writeFact` prefixes `found:`. The fact is stored at project scope as `found:answer:...`. Part2 N4 item 4 changes both. Serial merge with no live run between keeps this harmless; N4's DoD should hold such a row.
- Builder choices: the pre-check fits (Q8). `questionsOf(s, rec, nil)` without `readRows` fits: `rs` feeds only `Carried`, which AnswerOf does not return. A non-person key without options fits item 1 (text: F6a). The scope check at answer time is F3; the R2 rows are F5. A launched stage cannot answer its own key question: `launchedFree` passes only `ask`, and forging the answer file is the tamper class the spec accepts. Unattended and comparison modes: no code sets a key there. `said` on a carried question is not refused, so a key set then is her own answer. `said` never fails after the write: answerKey returns a string, and only an `out` write error sets `err`.
- Siblings: all `questions/` readers go through `questionsOf`; `part_answer` and the craft page say "closing file"; other knowledge texts are N4 item 6.

## Spot-checks

- One writer: `grep -rn "SetAnswer(" --include=*.go` non-test -> knowledge.go:640 (def, positive control), ask.go:347.
- One wiring: `grep -rn "knowledge.Answers\s*=" --include=*.go` -> answers.go:33 only.
- Hygiene: CR count 0 in all 9 files, at base and new. Cyrillic in the diff: 0 (python `[\u0400-\u04ff]`, positive control 3).
- Golden: `grep -c "stays in your file"` on briefs/golden.json -> 0, consistent with the unchanged rows walk.

## Trail

- Read: the spec (r1-r3, section 1, N1, N2), part2 N4 item 4, RULES.md, the diff, and the functions cited above.
- `git status --porcelain` in the tree printed nothing before and after.
- T1, on the scratch copy `/tmp/claude-0/s/381213511738/scratchpad/t-10467LOQ-1/factory` (`tools/free/zz_empirics_test.go`): `go test -count=1 -run TestZZEmpirics -v ./tools/free/` -> PASS. Excerpts:
  - `said q1 true -> "her answer sets raise_permission = true (project) as KN-1"`
  - `after q1 true,maybe: get -> "true (source: answer:r-05c5bac8/1)"`
  - `after q3 true,false: get -> "false (source: answer:r-05c5bac8/3)"`
  - `said q4 md -> "her words name no offered option, so accept_target stays as it was..."`
  - `said q5 true -> "her answer could not set raise_permission (stand:nosuch is not known (known: none); write the stand's name first: ... in your closing file ...)"`
  - `after q3 head-line reply: get -> "true (source: answer:r-05c5bac8/3)\nKN-3 raise_permission is not her recorded answer ..."`
  - broken store: `ask ... err=free: --key knowledge.yaml in the work root is not a version 1 document; move knowledge.yaml aside ...`
- T2 (tree e7a13ec2): `go test -count=1 ./tools/free/ ./tools/knowledge/ ./cmd/factory/ ./tools/rows/` -> `ok factory/tools/free 41.408s`, `ok factory/tools/knowledge 0.260s`, `ok factory/cmd/factory 0.786s`, `ok factory/tools/rows 0.522s`.
