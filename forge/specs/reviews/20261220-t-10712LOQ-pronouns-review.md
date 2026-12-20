# Review t-10714LOQ of t-10712LOQ (diff 69abdf28..59239f74, w/t-10712LOQ): she/her -> the person / they

verdict: blocker -- failure_class: capability; 11 fixes, 10 block (cheap text edits); the replacement is complete, regexes and goldens are right, tests green
pronoun replacement (45 files): fit_with_fixes -- 5 object-position "their" left as broken grammar (her -> their where "them" is needed), 6 places where "they/their" now reads as a checker, the stages, another group or the debts
regexes and patterns: fit -- page_test.go:718 `(?i)\b(her|she|his|he)\b` is the one hit left and is kept (it tests the wait note); knowledge/patterns.go changed only a comment
goldens and pins: fit -- briefs/golden.json, register-claude-code.golden, price_cases.json and the sha256 in rows/assignments_test.go change only where their producer's text changed (word diff read)
owner quotes: fit -- no owner quote touched (owner-words.yaml not in the diff)
tests: fit -- text-only change, no new behaviour; tests changed only to follow the strings; no row added or dropped
DUPLICATION AND CONSISTENCY: none found: no reader, writer or helper added (diff is strings and comments only; `git diff --stat` 223/223)
CODE QUALITY: none found: no function, branch or name changed (non-comment Go `+` lines grepped: string literals only)
one road: fit -- no language, project or case branch added
factory node: n/a -- a wording change by the owner's word W-670LOQ, no new node, mechanism or harness form
VARIETY: n/a -- no value read, no stop added
class completeness: the two defect surfaces (object-position "her" -> "their"; "their/they/them" with no "person" nearby) walked over all 45 files (grep `\btheir\b` + punctuation/function word; every `\b(they|their|them)\b` in assignments.yaml read in 350 chars of context; Go string literals with their/them and no "person"); siblings in RULES.md, START.md, craft/*.md, craft-pages.yaml, assignments.yaml read through word diff
probe: none -- no new behaviour (text-only rename); the pins and goldens are the check and ran green

## Findings (each: file, exact change, blocks?)

Broken grammar (blocks: dispatch edge "grammar right"):
1. factory/data/assignments.yaml part_ask: `write the question for their (questions-to-person form)` -> `write the question for the person (questions-to-person form)`.
2. factory/data/craft-pages.yaml (step "When a print shows a question"), and its golden factory/tools/host_adapter/testdata/register-claude-code.golden: `never choose for their.` -> `never choose for them.`
3. factory/craft/questions-to-person.md: `The factory's own skip is never offered for their to accept.` -> `... offered for them to accept.`
4. factory/craft/questions-to-person.md: `Their own wording stays open to their and is never written down` -> `Their own wording stays open to them and is never written down`.
5. factory/craft/report.md: `cannot decide anything for their.` -> `cannot decide anything for them.`

"they" now ambiguous (blocks: dispatch edge "never ambiguous between the person and an agent or a checker"):
6. factory/data/craft-pages.yaml (step "Their message while no question is open") and the golden: `tell them in one line that the running stages take their words at their next question or at the end, keep them word for word, and give them to their answer then.` -> `tell them in one line that the running stages take their words at the stages' next question or at the end, keep those words word for word, and give them to the person's answer then.` (before the diff "their next question" meant the stages'; now three referents share their/them in one clause).
7. factory/data/assignments.yaml reporter row: `You hand over the report to the report critic and the person at the last stop; a delivery launch sends what they approved.` -> `... sends what the person approved.` ("they" now takes "the report critic and the person").
8. factory/data/assignments.yaml free_final: `besides the rows already written from their answers. The rows of `learned` in plan.json and work.json and of the checkers'...` -> `from the person's answers`; the same class in the stage schemas with no "person" nearby: free_plan `<rows from their answers to your own questions` -> `<rows from the person's answers to your own questions`, and the three `answer:<task>/<n> for their words>` (free_onboard, free_execute, free_final) -> `for the person's words>`. The briefs golden follows.
9. factory/RULES.md (dead_end line): `a stop that neither asks them nor names its debts` -> `a stop that neither asks the person nor names its debts` (nearest plural is "the debts").
10. factory/craft/report.md (branch paragraph): `the person or another group works in, since their checkout ...; their word names the switch` -> `...; the person's word names the switch` (second "their" now takes "another group").
11. Go strings a stage or the go-between reads with no "person" in them -- blocks for the stage-read ones, not for rate_add:
   - factory/tools/free/free.go:27 Usage `(their words, or the reply, on stdin)` -> `(the person's words, or the checker's reply, on stdin)`;
   - factory/tools/free/next.go:258 `(their reply on stdin)` -> `(the checker's reply on stdin)` (next.go:275-276: `--checker --page` records a checker page's reply, so "her reply" was already wrong before this diff and "their" now hides it);
   - factory/tools/free/ask.go:163 `(their words on stdin)` -> `(the person's words on stdin)`;
   - factory/tools/free/save.go:257 `not from their answers` -> `not from the person's answers`; factory/tools/free/onboard.go:108 `when they have said where to look` -> `when the person has said where to look`;
   - factory/tools/knowledge/knowledge.go:75, 164, 425, 450, 504, 533, 773: `their answer` -> `the person's answer`, `ask them` -> `ask the person`; the knowledge_test.go phrases that pin them follow;
   - non-blocking: factory/tools/dashboard/rate_add.go:147, 166 `their rates file` -> `your rates file` (printed to the person who ran the command; "her" was already the wrong person here).

## Seam and class notes
- Sibling outside the owns, named with its file: forge/tools/worklist.py (HER_PRIORITY, BY_DOOR, Refuse texts) and forge/tools/words.py:406 still say her/she about the owner. That is forge, outside W-670LOQ's factory scope. The Lead decides whether the owner's word reaches it; this review takes no decision on it.
- Old phrases left in readers: the 174 distinct old fragments (`her|she|hers|herself` with 25 chars around them, from the diff's `-` lines) were searched in forge/, factory/, .claude/ and the root *.md files. They were found only in forge/archive drafts, so no code compares or searches an old string. Positive control: `their rates file` found in rate_add.go and its test.

## Spot-checks
- The builder says one hit is left: confirmed. `grep -rniwE "her|hers|herself|she" factory --exclude-dir=bin` -> page_test.go:718 only. No `\nHer`/`\nShe` left in JSON strings (grep on the escape).
- Verb agreement: no `they is/has/was/does/says/asks/answers/...` in the `+` lines. Positive control `echo "they has x"` hit. Each `she <verb>s` -> `they <verb>` in the word diff (chooses, changes, says, skims, pastes, owns, names, sees, answers) was read and is right.
- The goldens and the pin move with their producers: the word diff of briefs/golden.json and register-claude-code.golden matches assignments.yaml and craft-pages.yaml one to one. price_cases.json changes only a `source` label in its test data.

## Trail
- `git status --porcelain` empty; HEAD 59239f742fa4.
- `git diff --stat 69abdf28..59239f74` -> 45 files, +223/-223.
- Word diffs (`--word-diff-regex='[A-Za-z]+'`) read whole for assignments.yaml, craft-pages.yaml, RULES.md, START.md, craft/*.md and the three goldens. Every Go `+` line that is not a comment was read.
- Python scan: every `\b(they|their|them|theirs)\b` in assignments.yaml read with 350 characters of context before it.
- Object-position grep -> questions-to-person.md:16, :41, report.md:16, assignments.yaml:284, craft-pages.yaml:20 (+ golden:16).
- Readers of the changed data: cmd/factory, tools/collect, exit_check, free, host_adapter, pages_check, rows. Hash pins: rows/assignments_test.go:100, free_stages_test.go:81 (file not changed), free/brief_test.go:64 (green).
- `gofmt -l ./tools ./cmd` empty; `go vet ./...` clean; `go test ./tools/knowledge ./tools/host_adapter ./tools/rows ./tools/free ./tools/dashboard ./cmd/factory -count=1` -> ok all six (free 49.184s); `go test ./tools/collect ./tools/exit_check ./tools/pages_check -count=1` -> ok all three.
- next.go:252-258 and :275-276 read for the meaning of `said --checker`.
