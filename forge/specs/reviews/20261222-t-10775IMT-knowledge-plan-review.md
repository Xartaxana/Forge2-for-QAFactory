# Plan review t-10778IMT: knowledge fix draft (K1, K2) with the Architect's rulings

Critic, plan gate. Base: main f72b3696; R1 read in C:/QAFactory/forge2-wt/t-10774IMT (ae9c9514). Read as two builder cards with the rulings applied (F3t = b).

## Verdicts
- K1: blocker -- failure_class: spec. Under F3t (b), a dotted secret_patterns row stops masking and nothing reports it (finding 1). Done by editing events, the text reading rewrites history (2). Every stale row is refused "no text" (3).
- K2: blocker -- failure_class: spec. The walk files collide with node S (8), one DoD grep can never reach 0 (9), readers are missing from owns (10), and too much is put on one builder (13).
- overall: blocker -- every fix is a sentence in a card, and the architecture holds. Each of the twelve review findings is closed: 1-4 by K1 steps 1-4, 5-12 by K2 steps 1-8 (5 with `since` kept by F5s, the walk kept by C2). None is lost.
- tests: fit_with_fixes -- the rows are strong and red-before. Missing rows: the secret_patterns read (1), byte-equal history after a write (2), stale `why` over MaxText and stale+key in one row (3), the `area` store refusal from K2's awkward inputs, which has no row, and the moved CheckWork rows (12).
- one road: fit -- F3t (b) gives one input one meaning on read and write; every stage takes the stale road through one closing-file form.
- factory node: fit -- both cards carry `project differs:`, `free agent:` and the harness answer.
- VARIETY: fit -- the axis walk is present. Axis 10 narrows only on F6 doc_language (a), and the draft says so.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- three duplicates are not named: sessionKeyRefusal repeats set's keyRefusal; Value dies with the dashboard reader; notTaken's text dies with `strict` (14). Grep: `knowledge\.[A-Z]\w*` over non-test Go, with Value, keyRefusal and notTaken traced.
- CODE QUALITY: fit -- no new function nears 60 lines or 3 levels of nesting in the plan.
- class completeness: the masking key was walked on read (1) and write (16); the stale road on producer, gate, saver, owners and print (3, 5, 6); readers of every removed name over factory/, forge/tools, forge/tests, measure/tools and .github (4, 10, 11, 12).
- probe: none -- plan gate, no code.

## Findings
1. **Masking weakens silently (K1 step 3, blocks).** The shipped table gives `secret_patterns` no observed_fields, so `permits("secret_patterns.a", ...)` is false (keys.go::permits). Input: event `{"kind":"set","seq":1,"key":"secret_patterns.a","value":"aa[0-9]+","source":"answer:T1/1","by":"session"}`. Today SecretPatterns errs, every knowledge read refuses loudly, and patterns_test.go:39-41 pins it. After (b) the row reads as the note "secret_patterns.a: aa[0-9]+", SecretPatterns returns nil with no error, and `aa123` goes unmasked with no signal. A later release that narrows the row does the same. Fix: in K1 step 3, rows where `secretPatternKey` is true never become text. They stay keyed for SecretPatterns, whose gate is event.validate. Add a row: that store gives SecretPatterns ["aa[0-9]+"].
2. **The text reading must be a view (K1 step 3, blocks).** save() marshals the read document back (knowledge.go::save). Suppose step 3 edits d.Events, for example a `set` with Key "". Then the next Add writes that event, validateValue refuses it, and the whole file is refused with startOver, in K1 and in today's code alike. Fix: keep a per-seq mark that live()/observation reads (the skipped map, renamed). Add a row: a store with a narrowed row, plus one Add, leaves the old event byte-equal. The rulings' "about 10 lines leave" becomes about 4.
3. **Every stale row is refused (K1 step 4, blocks).** writeFact runs factReason first (save.go::factReason), and `cmp.Or(f.text, f.value)` is empty for `{stale, why, source}`, so the result is "no text". rowWhereProblems calls ScopeForm("") (gates.go::rowWhereProblems), which is also a form problem. Fix: the card says that factReason reads `why` for a stale row and rowWhereProblems skips the scope for it. Add these cases to row 3: `why` over MaxText, and stale together with `key`.
4. **K1 owns miss two readers (fix before merge).** factory/cmd/factory/project_test.go:411-413 runs `knowledge set|get raise_permission` and expects a key; after step 1, `get` refuses "unknown key". factory/tools/rows/testdata/briefs/golden.json pins the four "a permission included" sentences at lines 336, 387, 440 and 705, and step 4 changes them. Fix: add both to K1 owns.
5. **Stale of her answer (fix, print; narrowing is F4).** answerRule accepts any answer source, including the one the target cites. So a final writing `{stale: KN-70, why, source: answer:r-9e706850/1}` removes "must never push" from every stage. The planned print says only "knowledge marked stale: KN-70 (why)". Fix in state.go: when the target cites her answer, print the W-646LOQ form ("staled your answer's row ... say so if this is not what you meant") with the row's line.
6. **Producer gaps of the stale road (fix).** The clause reaches assignments rows 84, 89, 99 and 294 and craft Recording. The planner and the checkers write rows through the same rowFormProblems, but outside an answer turn nothing tells them about stale rows. An executor's stale row that cites no answer is owned by the last list (save.go::owners), so the final must re-list it. Fix: the final's sentence (row 99) says it carries earlier stages' stale rows, and the card names the planner and checkers as told or as left out on purpose.
7. **K1 estimate low (non-blocking, fix the line).** The added code misses the view mark, the factReason/scope branch and the answer print. Expect about 55-70 lines added.
8. **Collision with node S (K2 step 1, blocks).** S deletes rows/walk.go and moves walkReaders and walkPending into walk_check_test.go. S ruling S4 says no name stays in a non-test file when only tests read it. K2 adds `Schema.Pending` to rows/schema.go, which the program's strict ReadSchema decodes (record/contract.go, record/mode.go), yet only the test walk would read it. Fix: K2 holds `{"docs_build":"C3-5","grounding":"A8"}` as a map in walk_check_test.go, record-schema.yaml stays unchanged, and owns are re-pointed to walk_check_test.go and package.go::loadOtherData.
9. **A DoD check cannot pass (fix).** The K2 Grep requires bare `applicable` to give 0 hits in non-test Go and data. Today it has 18 hits in 14 files (not_applicable in free/onboard.go and ask.go, assignments.yaml, gate-rules.yaml, record-schema.yaml). Fix: grep `knowledge applicable|"applicable"`.
10. **K2 readers outside owns (fix before merge).**
    - exit_check/check_test.go:65 asserts that `on_unknown` contains "applicable", so it goes red after the gate-rules edit.
    - dashboard/capture_test.go:114 and 290, and host_adapter/adapter_test.go:73 and 141, set `Store{Prefix:}`. They stop compiling on ticket_prefix (a).
    - cmd/factory/exit_cli.go:31 calls prepare: after step 3 it proceeds over a broken store (acceptable, but unnamed).
    - Fix: add these to owns and readers.
11. **A door names a removed flag (fix).** For a non-UTF-8 value, valid() says "knowledge add --link <path>" (knowledge.go::valid), and K2 removes `--link`. Fix: give a door with no `--link`, e.g. "give UTF-8 text, or cite the file as source found:<path>". Battery cli-args non-ASCII: add the row `set commands.x --value <0xff byte>`, whose door names no removed flag.
12. **Deleted tests keep their behaviour (fix).** TestCheckWorkBound is the only test of the 1 MiB read refusal. TestCheckWorkUnreadable, and the secret_patterns found/answer rows run through CheckWork (knowledge_test.go::TestCheckWork... rows 194-209), are the other ones. Fix: re-point them to read() (Index), not delete them. Battery "a very large file" keeps its row.
13. **K2 is too big for one builder and one review (fix).** It has eight findings, about 30 files in 10 packages plus two Python files, about 280 lines removed, 90 moved and 300 test lines out. Split it, serially, since both parts touch knowledge.go:
    - K2a, table and keys: findings 5, 6, 7 and 11.
    - K2b, one printer and one way: findings 8, 9, 10 and 12, with arm.py, test_score.py, the golden and the exit_check test.
    - The fence move to local removes no line and collides with M1's free files: drop it, or make it a node after M1.
14. **Less code missed (fix).**
    - keys.go::Value, about 18 lines with its comment: its only non-test caller is dashboard/page.go::language, which F6 doc_language (a) removes, so go-dead goes red.
    - knowledge.go::sessionKeyRefusal, 14 lines: add gets a Key only from set, which already ran keyRefusal, so this check and a second table load per keyed write leave.
    - cli.go::notTaken, fieldList and notTakenErr, about 22 lines: once the CLI is not strict, errNotTaken alone is read.
    - On ticket_prefix (a), the ticket_prefix row check leaves; it does not move to TestKeyTable.
    - Candidate for the Lead: the `get` verb with renderValue and lookupKey, about 35 lines. No instruction names it; the loss is the operator's default print.
15. **The card text lags the rulings (non-blocking, fix).** K2 step 4 ("then the skipped lines"), the K2 edges and the awkward input "skipped and named" still describe F3t (a). Fix: rewrite them to the text-note form.
16. **Write side of finding 1 (K2 step 6, fix before merge).** Today `knowledge set secret_patterns.aws --value 'AKIA[0-9A-Z]{16}' --source answer:T/1` refuses with the door "set secret_patterns --value". After K2 it exits 0 with "stored as entry KN-n", and the operator believes a pattern was recorded. Fix: rows where secretPatternKey is true keep the refusal.
17. **Stores outside the repo (non-blocking).** Step 0 measured tags and releases, not stores. A find under C:/QAFactory to depth 7 found one knowledge.yaml (the measured one, with no `area` and no `by: person`). The owner's live project store is estimate, not verified. After K2, a store holding either is refused whole. Fix: the Lead greps that store once before K2 merges.

## Owner's forks
- F1 (a) holds, measured on the store. Every stage now gets 13 of the 64 project rows always: KN-3, 9, 57, 59, 60 and 65-72, about 1.5 KB of the 12.1 KB of project rows (about 400 tokens). Today that is one row (KN-9 `areas: none`), and the planner gets the 13 twice (whole and in the index). What she needs to know:
  - "Always" stays inside the request's scopes: KN-61 ("tests may create and delete their own data") and KN-63 (accounts) are stand:local and reach only a request that names stand:local.
  - A permission recorded with `found:` never counts.
  - A withdrawn permission keeps reaching every stage until a stale row ends it, so (a) leans on F4 (a).
  - Every answer-cited fact rides along (KN-57 is the product description). The load grows with her answers, with no cap.
- F4 (a) holds after fixes 3 and 5. She needs to know that FACTORY section 7 counts "a row citing any of your recorded answers" as a new answer, so a stage can stale her ban by citing the very answer the ban came from. The narrower rule, only an answer of the current request, costs about 3 lines in save.go.
- F6 (a) holds. ticket_prefix's stored value is never read (keys.go::DefaultPrefix), and doc_language is never asked and never set. She needs to know:
  - "Write docs in Russian" becomes a text row that reaches stages only if it cites her answer, and no code checks the document language.
  - The eleven keys with no reader come back only with their reader's card.

## Battery
- record-file:
  - absent: existing row (patterns_test absent).
  - empty: add as a case of K2 row 2.
  - key absent, key null, wrong type, duplicate key, unknown extra key: existing parse rows (knowledge_test.go invalid-document table). K2 adds `area` as an unknown key: add that row.
  - very large: finding 12.
  - out of range: the stale `why` (3); a stored text is not checked on read (review).
  - new key through an old reader: K1 rows 2 and 7 plus finding 1. Add the review's row to forge/batteries.json, record-file: "a row valid under the old table that a new release no longer permits". It is absent there; my Grep `narrow|no longer permits` found 0 hits, with the record-file line as the control.
- cli-args: quotes, spaces and a command-shaped value are cases of K2 row 3 (stored as inert text); non-ASCII is finding 11. An empty argument and a flag given twice are unchanged (pairs), so not applicable. A removed flag is K2 row 4.

## Spot-checks
- 13 of 64 answer-cited project rows, 74 live, 10 stand:local, no stale and no supersede: my script over the measured store, the draft's count reproduced.
- R1 removed the hook keys (knowledge-keys.yaml in the R1 tree has 25 rows, with no hook_registration).
- The six rights keys: Grep over factory, forge/tools, forge/tests, measure/tools and .github found project_test.go, ask_test.go, save_test.go and knowledge_test.go. Control: knowledge-keys.yaml rows.
- `knowledge applicable`: arm.py, test_score.py, project_test.go, state.go, cli.go, gate-rules.yaml and exit_check/check_test.go. Control: arm.py:66.
- record-schema readers with no package: docs_build and grounding only, by a script over the yaml with tools/ dirs as the control.

## Trail
- Read: the draft, the rulings, the code review, step0.txt, FACTORY section 7, and the S node of the digest draft with its rulings.
- R1 tree read: keys.go (whole), knowledge.go (lines 20-440, 476-895, 995-1178), patterns.go and its test, cli.go, save.go (fact, owners, knowledge, writeFact), gates.go (droppedKnowledge, row checks), run.go::problems, brief.go::knowledge, state.go (end print, handed), project.go (prepare, openStore), main.go, rows walk.go, walk_data.go and package.go, journal/tickets.go::nextTicket, local/store.go::access, and the knowledge_test CheckWork rows.
- Traced: handedTo against the measured rows; a stale row through gates, factReason and owners; a dotted secret_patterns row through checkSet, live and SecretPatterns; save() writing the read document back.
- Ran: `python -B scratchpad/t-10778IMT-1/m.py` on the measured store (`live 74 project 64`, `answer-cited live 22 project 13`, `bytes cited project 1514`, `bytes all project 12073`); Grep calls as listed; `find -maxdepth 7 -name knowledge.yaml` gave 1 file; `wc -c` on the store gave 32185.
