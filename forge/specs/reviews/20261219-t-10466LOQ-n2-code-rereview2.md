# Code re-review 2: N2 fix round 2 (t-10470LOQ on t-10466LOQ, diff b35350e4..2e96831c)

Against: `forge/specs/reviews/20261219-t-10466LOQ-n2-code-rereview.md` (N1-N4) and the Lead's rulings. Scope: the fix diff only (5 files, +169/-69). Tree `/home/user/wt/t-10466LOQ` at 2e96831c; `git status --porcelain` printed nothing.

## Verdict lines

- verdict: blocker -- 1 blocking finding (R1); failure_class capability.
- N1: fixed as ruled. keyOutcome has one line per case, and partAnswer renders it. TestKeyOutcomeLines has a row per case plus the broken-store row. Without the fix, the old keyOutcome prints "Her words did not set" for q1, q4, q5 and q6, so the row goes red. Residual: R1, the re-ask line on a key her answer can never set.
- N1(b): fixed as ruled. KeyInfo returns `StoreError{Why}` and never a Problem. keyOutcome prints "Whether her answer set raise_permission is not known (knowledge.yaml in the work root is not a version 1 document)". keyedFields maps StoreError to the note it printed before, still with Person filled, so a person key without options is still refused. KeyInfo has only these two callers (grep below).
- N2: partly fixed. `--key stand` is refused and is not listed, and `stand.name` is listed. TestKeyOutcomeLines would be red on the old `maps.Keys` list. However, the list still names `work_root`, which no question can set (R1).
- N3: fixed. lookup wraps errNoRequest, and its printed text is byte-identical (`%w` of "its rows file is missing"). AnswerOf maps `errors.Is` to "no request <task>". The place error and the read error (named) reach AnswerOf as before. TestAnswerOf's "no request" row also asserts that "free start" is absent, so dropping the `errors.Is` mapping turns it red.
- N4: fixed. The store text is cut at its first "; ". All three store-error builders put startOver after "; ": fileDoor, wholeFile and unreadable (knowledge.go). Both rows assert that "aside" is absent.
- Atoi (keys.go::personProblem): correct and no new path. answerRe allows only `[1-9][0-9]*`, so Atoi can fail only on overflow. Before the round, Atoi returned MaxInt on ErrRange, so AnswerOf answered "no question N", which also marked the row unresolved. The round changes only the reason text and the order of the checks. A non-empty return keeps the row out of live() (knowledge.go::live), and underHer still protects the slot head. A forged or broken reply head therefore cannot grant anything. "Unresolved" is the right meaning: a person row that is not her recorded answer.
- Splits: pure. checkSet keeps the order of checkKeys: a stray key is noted, a person row goes through personProblem, a session row that is not permitted gets fileDoor. The `err` in `if rs, err = loadRules(s)` assigns the outer rs. readQuestion and optionsOf return the same errors with the same wrapping. keyedFields drops its notes on any later refusal, as before. partAnswer is the same render call.
- Deviations: `*` shown as `<name>` is fit (the same form as fieldList). Sentence case is fit.
- class completeness: I walked every state of KeyInfo and keyOutcome: no key, no options, a loadRules error, an unknown key, StoreError, Source equal to this question, a Problem with or without a Source, another question's Source, a plain miss, a SetAnswer refusal beyond Problem (validate, write error), and a slot ended by a session write. herAnswer and underHer refuse that last write, so it cannot happen. Only the SetAnswer validate refusal gives a false line (R1). Neighbours: every caller of lookup (next.go x2, run.go, ask.go, free.go x4, answers.go) keeps the same text. The other key-list printer, cli.go::fieldList, was checked too.
- Tests (Q5): fit. probe: none -- no mutation runner with `--root` exists in forge 2 (tool: none yet). From reading, each new keyOutcome branch has its own `want` row, and dropping or reordering a branch makes some row red. The Atoi branch has no row, which is fine: the outcome (unresolved) is unchanged and only an int64 overflow reaches it.
- DUPLICATION AND CONSISTENCY: R1 -- settable() is a second statement of "what her answer can set", next to SetAnswer's permits + validate. Its `*` -> `<name>` replacement repeats cli.go::fieldList. Otherwise none found: I grepped `keys are|maps.Keys(rs)|fieldList(` and `lookup(` over tools.
- CODE QUALITY: R1 (a lying list and a door that does not work). No new function is over 60 lines or nested more than 3 levels: settable has 13 lines, checkSet 15, readQuestion 22.
- VARIETY: fit. An unreadable store or an unknown key becomes "not known" with its reason, never a block and never a silent default.
- One road: fit. SetAnswer stays the one writer, and keyOutcome and KeyInfo only read.
- Factory node: fit. The `project differs:`/`free agent:` answers stand in the spec's node N2. The round changes no form.
- Hygiene: CR 0 in ask.go. Cyrillic 0 in the diff and the messages (control `тест` -> 4). The commit names the RULES sections it walks.

## Findings

R1 (blocking) -- `knowledge/keys.go::settable` and `KeyInfo`, with `free/ask.go::keyOutcome`. N2 ruled that the list names "settable names only". KeyInfo's gate is `row.Key != "" && row.permits(key, "", true)`, but SetAnswer also runs `ev.validate()`, and that refuses every `work_root` set with errWorkRoot "work_root cannot be set: the store lives in it". So `work_root` passes KeyInfo, is listed as a key, and can never be set by her answer. T1 (scratch copy, see Trail):
- `ask --key nosuch` gives "...the keys are: accept_target, ..., who_answers, work_root".
- `ask --key work_root --options '[".light-factory","other"]'` gives "question 1 recorded".
- She says `other`. answerKey prints "her answer could not set work_root at project".
- keyOutcome then prints "Her words did not set work_root (it stays as it was); to set it, ask again with the options [.light-factory | other] written out for her, or leave it."

The keyOutcome line names a door that cannot work, which RULES (Refusals and doors) forbids. This is the same false re-ask that N1(a) found for an unknown scope, and the same lying list as N2.

Fix: make one predicate, "her answer can set <name>", in knowledge. It checks that the row exists and that `permits(name, "", true)` holds, and it runs the person set event's `validate()`. KeyInfo, settable and SetAnswer all use it, so `--key work_root` is refused with the errWorkRoot reason and is not listed. In the same edit, give settable and cli.go::fieldList one shared helper for the `<name>` form.

Rows to add to TestKeyOutcomeLines: `--key work_root` is refused, and the list does not contain `work_root`. Blocks the merge.

## Seam and class notes

- The unknown-key line "Whether her answer set no_such_key is not known (...the keys are: <about 40 names>)" is true. A key that was later removed from the table may have been set under the old table, so "not known" is the honest word. It is long but not false. No finding.
- The Problem line wins over another question's Source. That is true because knownScope fails for the slot as it is now. A Source equal to this question wins over a Problem, which is also true: her row is live.
- The other free readers of the store (brief.go, run.go, save.go, state.go, record.go) are not KeyInfo callers and keep their prints, as N1(b) ruled.

## Spot-checks

- Who calls KeyInfo: `grep -rn "KeyInfo\|StoreError" --include=*.go .` finds only ask.go:227 and ask.go:395 (positive control: the definition at keys.go:376 is in the same output).
- How Atoi overflows: by the strconv documentation, ParseInt returns the maximum value with ErrRange. answerRe is `^answer:([^/\s]+)/([1-9][0-9]*)$` (knowledge.go:178).
- Whether a session can end her row: knowledge.go::herAnswer refuses a session write over her answer. stale runs herAnswer and underHer.

## Trail

- Read: the fix diff, ask.go questionsOf/readQuestion/keyedFields/optionsOf/saidQuestion/answerKey/keyOutcome, keys.go personProblem/checkKeys/checkSet/settable/KeyInfo/permits/lookup, knowledge.go read/fileDoor/wholeFile/unreadable/validate/live/ended/SetAnswer/herAnswer/underHer, answers.go, state.go place/lookup, answers_test.go TestAnswerOf, data/knowledge-keys.yaml, factory/RULES.md (whole), the prior verdict, and the commit messages of f1131135 and 2e96831c.
- T1: scratch copy `git archive 2e96831c` at `/tmp/claude-0/s/381213511738/scratchpad/t-10470LOQ-1/factory`, test zz_scratch_test.go. `go test -count=1 -run TestZZWorkRoot -v ./tools/free/` gave PASS. Its output is quoted in R1.
- Run, tree 2e96831c: `cd /home/user/wt/t-10466LOQ/factory && go test -count=1 ./tools/free/ ./tools/knowledge/`:
  ```
  ok  	factory/tools/free	41.308s
  ok  	factory/tools/knowledge	0.228s
  ```
