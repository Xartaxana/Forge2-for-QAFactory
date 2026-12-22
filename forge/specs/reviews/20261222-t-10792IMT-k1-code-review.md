# Code review t-10794IMT: card K1, ef0fbea7..c020ea4e

- K1: blocker -- failure_class: spec. A stale row and the new row of one answer can cancel each other (finding 1); the command line ends her answer's row with any recorded answer (finding 2). Everything else is sound. All fixes together make the code 15 lines shorter.
- Q1 rows read as text: fit_with_fixes -- the read side is right on every road; one write road still turns a secret pattern into plain text (finding 6).
- Q2 her answer ends only by her answer now: blocker -- the closing file holds; the command line does not (finding 2).
- Q3 the builder's open points: blocker -- the first is a defect (finding 1); the second is right but badly said (finding 3); the third is right, its door misleads (finding 8).
- Q4 what she reads: fit_with_fixes -- an ended found row is a bare id, a confirmed value is called ended (findings 3, 4).
- Q5 step 1 as built: fit -- 1 row before, 13 after; 418 bytes before, 2007 after.
- Q6 tests: fit_with_fixes -- two of three mutants survive (finding 5). The removed assertions lost nothing.
- Q7 size: fit_with_fixes -- foldable code (finding 9).
- Q8 instruction sentences: fit_with_fixes -- a stage cannot see which rows cite her answer (finding 7).
- one road: fit -- one form for every stage and project; no language, project or harness name in the diff.
- factory node: fit -- the card carries its three answers; nothing reads a profile.
- VARIETY: fit -- an unknown key becomes text, never a stop. The one loud refusal is the secret patterns row, as ruled.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the answer rule stands in two places, save.go::herRow and knowledge.go::answerRule; the source check runs twice for one stale row (findings 2, 9).
- CODE QUALITY: fit_with_fixes -- save.go::writeFact writes an empty refusal (finding 10).
- class completeness: walked every writer of a row (key, text, stale, supersedes), each closing-file list, both lists' order, the command line, the read views, the secret key on read and write.

## Findings

The exact fix of findings 1 to 4, 6, 7, 9 and 10, built and tested in a copy, is one diff: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10794IMT-fix.diff` (+65/-80 nonblank non-test lines). It is a proposal; the builder applies or rewrites it.

1. **One answer, two lists: a row is lost (save.go::owners, answerOwners). Blocks.** The rule "one answer's rows come from one list" also counts stale rows. KN-2 is "never push" from an earlier answer; she now answers "yes, push". Run output:
   - The executor writes the text row, the final the stale row: live `"never push" "may push"`. Both reach every later stage. She reads "answer 1 already has its rows from doing the work", which does not say the old one stayed.
   - The executor writes the text row, a checker the stale row: the same store, and no line at all.
   - The executor writes the stale row, the final the text row: "never push" is ended, "may push" is refused. Her new answer is stored nowhere.
   - Fix: owners does not count a stale row as an answer's row (`&& !f.ends()` where `mine` is set), and writes a stale row that cites an answer from whichever list holds it (`case f.list == own || f.ends() && strings.HasPrefix(f.source, "answer:")`). All three then end with "never push" gone and "may push" live. A repeated stale row is refused by the store: "no live entry". Adds two conditions. Needs a test row for each order.

2. **The command line ends her row with any recorded answer (knowledge.go::answerRule). Blocks.** `knowledge stale KN-2 --why w --source answer:<id>/1` and `knowledge set commands.test --value go --source answer:<id>/1` both print `ok`, even when the cited answer is the one the row came from. `add --supersedes` passes through the same answerRule. A stage can call these, and nothing is printed to her at the end. She was told otherwise (W-693IMT), so this is a hole.
   - Fix: put the rule in its one home. `local.Store` gains `Request`, set in run.go::newRunner, empty at the command line; answerRule refuses unless the source cites an answer of `s.Request`. The refusal in herRow leaves. This covers stale, set and add in the closing file, the agent-led road and the command line. Adds one field and one condition, removes one.
   - Price: the command line can no longer change a row from her answer, her own secret pattern included; that goes through a request. No factory instruction names these commands (grep over factory/data and factory/craft: 0; control: `free ask` in craft/onboarding.md). TestAnswerOutranksFound and TestSecretPatterns need `s.Request` set.

3. **A confirmed value is called ended (save.go::herRow). Fix before merge.** She confirms `commands.test: make`. The print says "kept from your answer 1: commands.test: make" and then "your answer's row was ended: commands.test: make". With an older answer as source, as in a repeat onboarding, she reads "KN-3 cites the person's answer: only their answer of this request ends or replaces it; ask them again". Her value stays, so the refusal is right, but the text sounds like a loss. Fix: when the live row is hers and holds the same value, refuse it as "the same value is a live row from the person's answer". Adds one condition.

4. **The end print names an id, not the fact (state.go::endNotes). Fix before merge.** "knowledge marked stale: KN-1 (moved)" tells her nothing. Fix, one printer for both cases, state.go::endedNote: "no longer kept (<why>):" with the row's text below; for her row, "no longer kept (<why>), it was from your earlier answer -- say so in any request if this is not what you meant:". No logic added.

5. **Two load-bearing branches have no test. Fix before merge.**
   - gates.go::rowWhereProblems, `!stale`: with it dropped, every valid stale row is refused for a missing scope, and TestGates passes. Add a passing gate row `{stale, why, source}`.
   - save.go::herRow for key rows: with key rows skipped, TestStaleRows passes. Its key row cites `r-old`, a request that does not exist, so it is refused for "no answer to cite". Add a key row over her row citing (a) an existing answer of another request, refused, and (b) this request's answer, written with the ended line.

6. **A dotted secret pattern becomes plain text from a closing file (knowledge.go::set). Fix in this round.** `{key: secret_patterns.aws, value, source: answer}` is stored as a note and masks nothing; the print says only "kept as text: no factory tool reads secret_patterns.aws". The command line refuses the same row. This is older than K1, but it is the write side of ruling 1. Fix: `strict || secretPatternKey(key) || ...`. One condition. K2b must keep it when `strict` leaves (ruling 16).

7. **A stage cannot follow the sentence it is given (knowledge.go::wholeRows). Fix before merge.** The sentence says "a row that cites their answer is ended only by ...", but the rows a stage gets show no source: `- KN-70: The factory may commit ...`. Only the onboarding stage sees sources. A stage that saw the ban lifted in the project writes `found:` and is refused. Fix: wholeRows adds " (their answer)" to such a row: 3 lines, +195 bytes on the measured store. The sentence then reads: "A row that is no longer true is ended by {"stale": "KN-<n>", "why": "<what changed>", "source": "<as above>"}; what is true now is a row of its own. A row marked (their answer) is ended or replaced only with their answer of this request as the source."
   - It also says what is missing today: replacing a text row takes two rows. A `supersedes` field in a text row is ignored without a word (run).
   - Said twice: the onboarding stage gets the sentence in craft/onboarding.md and in its assignment. Drop it from the craft page; the card's count becomes 4. No logic.

8. **A door that misleads (knowledge.go::canSupersede). Non-blocking, one text.** The guard is right: a note over a keyed event would make the file unreadable. But it says "factory knowledge list names the live entries", and the list shows KN-4 as live. The next write is possible: stale KN-4, then add (both ran `ok`). Fix the text: "... or its key is no longer taken: end it with a stale row, then add the new one". No logic.

9. **Folds that lose nothing. Fix before merge.**
   - gates.go::staleFormProblems into rowFormProblems: the "two forms" and "over the bound" checks are already there. About 9 lines fewer.
   - knowledge.go::Stale and staleIn into one function that calls sessionSource. Today an answer source is checked twice, and the command line accepts a `found:` place that does not exist, which set and add refuse. About 8 lines fewer.
   - knowledge.go::Ending returns the row and its line, so the second read through Line leaves, and with finding 2 herRow loses its refusal. About 6 lines fewer.

10. **An empty refusal is written (save.go::writeFact). Fix before merge.** `cmp.Or(err, r.reject(i, reason, f.place))` runs reject even when err is set. With a store that breaks during the save, run output: `row: ""`, and the save stops. The base wrote the store's own words with the door and went on. Fix: Ending gives no row on a read error and the writer refuses in its own words. Removes a branch.

## Answers by question

**Q1.** keys.go::checkSet marks the event; knowledge.go::live shows a copy. Checked on a store with `raise_permission`: context and `list` show `raise_permission: true`; Selected hands it; a repeat is refused as "the same text is a live row" (free/save.go::factReason); stale by id works; `get raise_permission` says "unknown key", the same as for any note. TestNarrowedRowReadsAsText holds the old events equal after a write. The secret key never reads as text: the mutant that lets it is killed.

**Q2, by road.** Key row: save.go::herRow, holds. Stale row: herRow, holds. Text row: has no way to end a row. The final's carried rows: same writeFact, hold. Agent-led: next.go builds the same runner through newRunner, holds. Command line: open, finding 2.

**Q5.** Store read whole by both programs. Project-only request: KN-9 before; KN-3, 9, 57, 59, 60, 65 to 72 after; 418 -> 2007 bytes. With `stand:local`: 11 -> 23 rows, 1985 -> 3574 bytes. The card's test row 6 (this store) is not written; I ran it, and it guards nothing new.

**Q6, removed assertions.** The five forged rows no longer refuse by the ruling; whether each reads as keyed or as text is held for every key, source and place form by TestWriteEqualsRead. The "protected key" half moved to the secret key: TestFileDoors, TestHerRowReadsAlone, TestSecretPatterns. TestStartRefusesATestPageOutsideTheIndex left by a ruling of the self-check node; walk_test.go "test page outside the index" holds it.

**Q7, each new function.**
- ids: needed; without it a plan naming a key row is told the row does not exist.
- herRow: needed for the line she reads; its refusal moves (finding 2).
- Ending: needed, smaller.
- Stale: keep one of the two.
- staleFormProblems: leaves.
- fact.ends: needed, one line.
- endedNote: needed, becomes the one printer.
- The overrun of the estimate is mostly the "current request" rule in a second place and these doubles.

## Spot-checks
- CI: run 50958793209 on c020ea4e, success.
- Removed keys: grep over factory, measure and forge/tests finds tests and old measured prompts only; control: `secret_patterns` in the key table.
- Ratchet: no raised row in the diff. forge/mechanisms.json: one sentence, true. Line ends: LF, unchanged.
- Invariants named in the commit match the diff; the store's event format is unchanged.
- Battery: quotes, spaces, `$`, `|`, braces and non-ASCII in `why` print as given; a number for `stale` and a null `why` are refused by the gate and again by the writer. Broken file: finding 10. A row the new table no longer permits: Q1. Absent, empty and very large file, duplicate and unknown key: existing rows, green. Empty argument and repeated flag: cli.go::pairs, unchanged.

## Trail
- Read: the header; card K1; the rulings; the plan review; the whole diff; knowledge.go, keys.go, cli.go, save.go whole; patterns.go, answers.go, onboard.go, brief.go::knowledge, gates.go row checks, state.go end print, run.go::newRunner; card K2 steps.
- Not read: factory/RULES.md and the frame spec whole; the builder's hand-back was not attached, so I could not tell which branches the builder had mutated.
- Copies in the scratchpad: t-10794IMT-1 (head, probes), -2 (base), -3 (fixes), -4 (its own scratch git repository, needed by the probe runner). The worktree was not written; its status is clean at c020ea4e.
- Control on the head: `go test ./tools/knowledge/` ok; `go test ./tools/free/ -run 'TestStaleRows|TestKeyRowsFirst|TestKeyRowIDIsLive|TestGates$|TestOwn'` ok.
- Mutants, runner mutate_once.py, control green before each: gates.go `!stale` dropped, TestGates: `outcome: survived`. save.go key rows skipped, TestStaleRows: `outcome: survived`. keys.go secret branch dropped, TestSecretPatterns: `outcome: killed`. The role's cap is three runs, so the other branches were not mutated.
- Fixes in copy 3: knowledge, local, rows, `cmd/factory -run 'Answer|Knowledge'` ok; free `-run` over the save, gate, brief, onboarding and end-print tests ok (149 s). After findings 6 and 7 were added: knowledge ok, free `-run 'Brief|Knowledge|Pointer|Handed|EndPrint'` ok.
- The new instruction text of finding 7, the new door of finding 8 and the tests of finding 5 are not in the diff and were not run.
