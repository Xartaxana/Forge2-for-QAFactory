# Plan review: project knowledge spec r7 (part A) with part B r3 and the plan's 19.12.2026 bullets (t-10474LOQ, critic)

Gate: plan (a spec revision). Code read as the base: worktree `/home/user/wt/t-10466LOQ`, `w/t-10466LOQ` at 567ebf98, read only.

verdict: blocker -- failure_class: spec (3 blocking findings, 8 fixes before merge)

spec r7 (part A): blocker -- section 1 still says the keyed road; part_ask keeps `--key`; the closing-file key row has no writer until N4
part B r3: fit_with_fixes -- N3 item 9, N3 DoD and N4 item 4 keep second statements (F8)
plan bullets 19.12.2026: fit -- the same rule as D-73LOQ: the stage writes the meaning, code checks that the answer exists
one road: blocker -- two statements of who writes a rights key (F1); one predicate for "from her answer" is stated three ways (F4)
factory node: fit -- r7 has `project differs:` and `free agent:` lines, and both have content
VARIETY: fit -- an unknown key still becomes a text row (runSet) and an unknown scope is refused with known names. The value forms that code parses (`areas`) are an open edge (F9)
tests (Q5): fit_with_fixes -- 7 tests that touch removed symbols are not named; the strongest pin (write and read agree) is missing (F6)
duplication and consistency: fit_with_fixes -- N4 item 4 restates the inside of `keyRefusal` for `Set` (F8); `event.validate` keeps its own `secret_patterns` rule (F4)
code quality: none found: plan gate, no code
class completeness: I walked the axes write/read/stale/supersede, the CLI, saver and old-store writers, the texts part_answer, part_ask, craft page, N3 item 9 and FACTORY 7, and the tests in knowledge, free and cmd/factory. Leftovers are F1, F2, F8 and F10, each with the node named
probe: none -- plan gate, no new behaviour to mutate

## Findings

**F1 (blocking): section 1 of part A keeps the keyed road as the frame's statement.** r7 voids r4-r6 "where r7 differs". The r1 frame in section 1 still says the following:
- "Invariants touched": the P31 row says "her keys one way, `free said` -> `knowledge.SetAnswer`" and gives the N3 DoD grep "`SetAnswer` only in `tools/free/ask.go`". The RULES Universality row says "person keys get exactly one writer (`knowledge.SetAnswer` ...) and a person row is live only while it resolves". The Continuity row says question `key/options/scope` come from the `ask` flags. The FACTORY 7 row says "a session write cannot replace a person value". The RULES Contracts row says "`said` sets a key only when her reply equals one offered option". That quote is not in factory/RULES.md at this head: Grep -i `offered` gave 0 hits, and the same Grep found `token` on line 74.
- "Owners and classes": the rows "person key only by answer, value = offered option", "person row on read resolves ...", "session write cannot supersede or stale a person value" and "closing-file key row names no person key".
- "Direction of error": the "Person rows on read (F3)" bullet, "`said` setting a key", and "a person key in a closing file is refused whatever its source".

These are a second statement of question 1, and they contradict r7 item 3 and part B N4 item 4. They are also the change checks that a node's DoD must answer. Fix: r7 rewrites each of these rows in place, or one line in r7 names each row as replaced by items 3-4.

**F2 (blocking): `part_ask` still tells the stage to use the removed flags.** The `assignments.yaml` row of kind `part_ask` (at 567ebf98) says: "When the answer sets one of the project's keys, add --key <key> --options '<JSON list ...>' [--scope ...]". r7 item 1 removes `--key`, `--options` and `--scope`. r7 owns only the row `part_answer`, and item 5 does not mention `part_ask`. After r7, every stage that follows this text gets an unknown-flag refusal. The DoD Grep covers Go files only, so it cannot catch this. Fix: owns add the row `part_answer` and `part_ask`; item 5 rewrites the sentence; the DoD adds Grep `--key` over `factory/data` and `factory/craft` = 0, with the control `--blocks` (which gets hits in assignments.yaml).

**F3 (blocking): no code stores what the stage is told to write before N4.** Item 5 tells a launched stage to write `{key, value, source, scope}` or `{text, source: answer:..., scope}` in its closing file. At 567ebf98:
- `gates.go::knowledgeRowProblems` (T4) requires `text` on every row, so a key row is a gate problem.
- `save.go::saveFacts` reads `area`, not `scope`, and `writeFact` stores `Source: "found:" + f.source`. The fact "users may be created on stand X" with `scope: stand:X` is therefore stored as a project row, with source `found:answer:T/1`. That source is not checked by `answerCited`, and `answerRule` does not protect it.
- In the `free_execute` text, `learned` is a list of strings.
- The CLI door is closed to the stage: `cmd/factory/main.go` wraps `knowledge` in `project(..., false)`, and `openStore` refuses when any launch field is set (`project.go`).

So between N2r's merge and N4, `keyRefusal`'s ask door is reachable only from the operator CLI. The stage's rows are either refused at T4 or stored with the wrong scope and source. Fix (the Lead decides): move item 5's closing-file sentence and the matching craft-page line into N4 (part B N4 owns `part_answer` and `questions-to-person.md`), and keep N2r's `part_answer` to her words plus `answer:<task>/<n>`. The alternative is to land N4 items 3-4 (rows, saver `Set`) with or before N2r.

**F4 (fix before merge): one predicate for "from her answer".** Item 3 uses `answerRe` for `permits` (write and read) and for `event.validate` (`secret_patterns`). `answerRule` and `validateNew` use `strings.HasPrefix(source, "answer:")`. Item 4's `stale` says "for an answer-form source" and does not say which predicate. Failure: `knowledge stale KN-1 --why x --source answer:T1`. If `stale` tests the form with `answerRe`, `answerCited` is not called. `answerRule(old, "answer:T1")` passes on the prefix, and her row is staled by a citation nobody checked. Fix: one helper, `fromAnswer(source) = answerRe.MatchString`, used by `permits`' callers, `answerRule` and `event.validate`. `stale` calls `answerCited` on every `answer:` prefix, exactly as `validateNew` does, so a malformed one is refused. Also say why `event.validate` keeps its own `secret_patterns` rule when the table row already says `source_must_be: person`: it still holds when the table row is missing, because `checkSet` skips a stray key.

**F5 (fix before merge): old person row that fails the field rule.** Under item 3's read rule, `checkSet` gives `permits(..., true)` false and returns `fileDoor`, so the whole store is refused. Item 6 keeps `TestHerRowReadsAlone` "(r6 item 3)", and its second case expects a hand-written person row on `stand` to be "skipped and printed". The two contradict each other. Fix: state one. I recommend the file door, which is the same statement as the write and as a session row, and rewriting that test case. The decision is the Lead's.

**F6 (fix before merge): the test list.**
(a) Not named, but they call removed symbols or pin removed texts:
- `knowledge_test.go::TestPrecedence`: `SetAnswer`, "is her answer KN-1"
- `TestScopeFormAndMembership`: `SetAnswer` on `areas`, door "--key areas" from `knownScope`
- `TestDoorTexts`: "asked with its key"
- `ask_test.go::TestKeyQuestionAnswered`, `TestKeyQuestionFalseThenMaybe`, `TestSaidRefusesForgedReplyHead`: `--key`
- `cmd/factory/project_test.go::TestHerAnswerReadsThroughTheBinary`

Name what happens to each, and which rows survive (for example, TestPrecedence's "session add on a person key refused" row).
(b) Missing strongest test, which replaces `TestAskMeansStored`: one table over every row of `knowledge-keys.yaml`, crossed with {answer source, found source} and {name, place value}. In each case the write verdict (`keyRefusal` nil) must equal the read verdict (`checkSet` returns no error on the same row written by hand). This is the pin for question 1.
(c) Also missing:
- `stale` with `answer:T1` (malformed) and with `answer:T1/9` (no answer) is refused.
- An old `by: person` row is superseded by a session row that cites an answer, and not by a found row.
- `secret_patterns` from an answer is stored; from a found source it is refused.
- `ask --options` and `ask --scope` get the usage refusal, not only `--key`.

**F7 (fix before merge): the DoD Grep cannot pass.** "`unresolved` over `factory/` Go files that are not tests = 0" fails because `factory/tools/rows/walk.go` has 3 hits ("unresolved exit", "unresolved stop"). Fix: scope the Grep to `tools/knowledge` and `tools/free`, or use the pattern `unresolvedLines|d\.unresolved`.

**F8 (fix before merge): part B r3 keeps second statements.**
- N3 item 9 still says "her keys with `--key`/`--options`; ... one `--key areas` question ...; a key she answered with `--key` is set by her answer already". The r3 header line only says that N3's dispatch restates it.
- The N3 DoD still requires "`SetAnswer` only in `tools/free/ask.go`".
- N4 item 4 writes `Set` as "lookup, `permits`, `placeValue`, person -> `personOnly`, `notTaken`, `add`". That restates the inside of `keyRefusal`, which is the exact class of fault behind the five rounds.
- Section 3: `ask.go` "`Q` gains fields" and `install` "skips unresolved person rows" are stale.

Fix: rewrite these in place. `Set` = lookup, `keyRefusal(row, key, value, source)`, `add`.

**F9 (non-blocking): a value that code parses.** `knowledge.go::areas` splits the `areas` value on commas and drops `none`. With the options gone, the stage writes the value. If it writes "the web part and the admin panel", that becomes one area name. No text changed by r7 gives the form. Fix: the `areas` row of `knowledge-keys.yaml` (data) names the form "comma-separated area names; none for one area", and r7 adds this as an edge.

**F10 (non-blocking): FACTORY.md section 7.** Two lines need an honest rewrite: "ключи ... меняет только собственный ответ человека" and "Устаревшее ... только ваш новый ответ". Under r7, a row that cites any of her existing answers (an older one too) sets or supersedes a key. The meaning is the stage's reading, and she sees it in the last print. The plan's non-goals under W-642LOQ owe this honest description. Proposed owner: N4, which owns item 8. Add `forge/FACTORY.md` section 7 to N4's owns.

**F11 (non-blocking): item 3's premise on order.** Item 3 says "`validateNew`'s `answerCited` has already refused". In `cli.go::runSet`, `keyRefusal` runs before `add` -> `validateNew`. The outcome is the same (the request is refused, and the text "no answer to cite" comes from `add`), but the wording should say "then".

## Seam and class notes
- Edges, against W-646LOQ:
  - Found source on a rights key: refused (item 3).
  - Cited answer that does not exist or has no reply: refused by `answerCited` (add, set; stale per item 4, see F4).
  - An answered question about something else: stored. This is the accepted direction ("never that the meaning is right"), but it is not written as an edge. Add it.
  - Her answer for this request only: the stage stores nothing (item 5 text).
  - Old store with `by: person` rows: reads, can be superseded through `answerRule`, and `herAnswer` goes (F5 aside).
  - Copied store without request records: reads. A write citing an answer there is refused (N4 item 7, r6 edge).
  - `secret_patterns`: F4.
  - `work_root`: never settable (validate, `keyRefusal`).
  - Stale of an answer-cited row: item 4, F4.
- Window: F3.

## Spot-checks (claims and premises re-run)
- Every symbol r7 removes exists at 567ebf98: `keyedFields`, `optionsOf`, `storedOrRefused`, `nextQuestion`, `answerKey`, `writeReason`, `keyOutcome` (ask.go); `SetAnswer`, `Answer`, `herSet`, `herAppend`, `fits`, `AnswerProblem`, `CheckOptions`, `ScopeUnknown` (knowledge.go); `answerSets`, `answerSet`, `settable`, `nameForm`, `KeyInfo`, `KeyState`, `StoreError`, `storeError`, `errNotAnswerKey`, `personProblem`, `checkKeys`' cache (keys.go); `unresolvedLines`, `underHer`, `herAnswer`, the `pass` chain of `ended`, `bad` in `live`; `Q.Key/Scope/Options`.
- Kept symbols exist with the shape r7 assumes: `keyRefusal(row, key, text)` (3 arguments, r7 adds `source`), `permits(name, value, byPerson)`, `checkSet`, `answerCited`, `answerRe`, `personRow`, `validateNew`, `stale(s, id, why, source, by, scope)`, `answerRule`, `personOnly`, `askDoor` (callers include `knownScope`'s area door), `cli.go::fieldList`, `saidWrite`, `replyProblem`, `writeReply`, `AnswerOf`, `state.go::errNoRequest`.
- Callers of the removed symbols are all inside r7's owns, apart from the tests in F6, which are in owned files. The rows package's `unresolved` is a different word (F7). Control: the same Grep shape found `answerRule` (4) and `keyRefusal` (4).
- Premise of the CLI closed under launch: reproduced (`openStore`, `LaunchField`; `launchedFree` lets only `free` through).
- `secret_patterns`, `raise_permission`, `areas` and `work_root` are `source_must_be: person` in the key table. There are 28 rows with `source_must_be`; the exact phrase `source_must_be: person` gets 0 hits because the file is JSON lines.
- `base 567ebf98 is origin/main: no`. origin/main is 6037c68a, and 567ebf98 is not an ancestor of HEAD ea204623, as r7 says (merge first).

## Trail
Read:
- spec part A r7, r6 and section 1 (Invariants, Owners, Direction of error); part B r3 header, N4, N3 and section 3
- the plan's bullets "Хранилище", "Вопрос и ответ" and the non-goal on W-646LOQ
- owner-words W-640, W-641, W-642, W-645, W-646 and D-73LOQ (printed with python yaml)
- FACTORY.md section 7; RULES.md Contracts and Universality lines
- at 567ebf98: keys.go 100-250 and 340-431; knowledge.go 160-812; cli.go; save.go 70-204; gates.go 585-630; ask.go 380-440 and 560-598; answers.go; project.go 40-80 and 149-166; main.go 35-48; assignments.yaml `part_answer` and `part_ask`; knowledge-keys.yaml; knowledge_test.go TestPrecedence and TestAnswerSource

Ran:
- Grep for symbols and callers (counts above)
- Grep `--key` across the tree, with the control `--blocks`
- the awk scan of tests
- `git rev-parse origin/main`, giving 6037c68a; `merge-base --is-ancestor 567ebf98 HEAD`, giving notanc
