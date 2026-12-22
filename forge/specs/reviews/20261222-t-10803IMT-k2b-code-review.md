# Code review of node K2b (t-10803IMT), diff d357c3a0..3f7ecfc1, critic t-10804IMT, 22.12.2026

## Verdicts

- K2b: blocker -- the plan's scope refusal now names a door that ends in a dead end (finding 1), and the print lost the place a row is verified at (finding 2); a tried diff fixes both. failure_class: spec (card K2 steps 4 and 5 ask for exactly this)
- Q1 what a reader loses: blocker -- finding 2
- Q2 an existing store: fit -- `area` refuses the file as "not a version 1 document", `by: person` as "event 1: invalid knowledge entry", both with the startOver door; 65 stores on this machine hold neither
- Q3 `set` with an untaken field: fit -- both roads say "no factory tool reads <key>"; a dotted secret pattern is refused on both
- Q4 views and masking: fit_with_fixes -- the order in `view` is unchanged and masking holds; control characters now reach a terminal raw (finding 3)
- Q5 ScopeKnown: blocker -- right for a write, wrong for the planner (finding 1)
- Q6 readers of the old print: fit -- arm.py cuts by the fence and the guidance line, both kept; nothing under measure/tools or forge/tests reads rank lines or `knowledge_given`; CI run 50975529840 is green
- Q7 tests that left: fit_with_fixes -- no rule that stays lost its test; leftovers in finding 4
- Q8 factory/RULES.md: blocker -- "the door a refusal names is one the refused party can use" (finding 1)
- Tests: fit_with_fixes -- 2 mutants killed; the T1 row pins the wrong door's text (finding 1)
- One road: fit -- no language, project or harness name enters a mechanism
- Factory node: fit -- nothing reads a harness name; `project differs` and `free agent` stand in card K2
- VARIETY: fit -- an unknown field becomes a note, said aloud, never a block
- DUPLICATION AND CONSISTENCY: fit -- one printer, one finder, one scope check; none found: grep of every removed name over the tree outside specs, logs and docs
- CODE QUALITY: fit -- no long or nested function added

class completeness: walked the prints (list, `list --all`, slot, copy) by field; row text with ESC, BEL, TAB, U+202E, a split key, a fence, a forged row line and mark; scope refusals at a write and at T1.

## Findings

1. **The planner is sent to a door that does not open. BLOCKS.** knowledge.go:727 `ScopeKnown`, called from free/run.go:721.
   - Run: known stand `new`, plan scope `stand:old`. The return says "write the stand's name first: a key row {key: stand.name, ...} in your closing file (operator CLI: ...)".
   - The planner follows it: a `stand.name` row in plan.json `learned`. Those rows are stored only at the end, so the gate still finds `stand:old` unknown. Result: `dead_end` after the one return.
   - The person is then asked to choose, and the question carries the key row and the CLI line. An area name has the same shape: her answer also waits in `learned` (read, not run).
   - Fix (tried): the write keeps its door; ScopeKnown says "`scope`: stand:old is not known (known: new); name a known one or leave this one out of the plan". The name goes through `Quoted`. Splits one function, no new rule.

2. **The place a row came from is gone from the list. BLOCKS.** knowledge.go:943 `wholeRows`.
   - Who had it: the repeat onboarding and every caller of `applicable`/`list` (old print: `"source":"found:README.md"`). The planner's index, the slot and knowledge.md never had it.
   - What breaks: the end print says "judge each: factory knowledge list" (state.go:536), and the guidance under the list says to verify against sources; neither can be done from it. Only `list --all` still holds the place: raw history, 24,120 bytes, named by no instruction.
   - Also: a found row whose text ends in "(their answer)" now looks exactly like her answer. The old list showed its source.
   - Fix (tried): each row ends with its source, `(found:README.md)`, or `(their answer)`. The source closes the row, so a text cannot pose as hers.
   - Price on measure/free-path/onboard/knowledge.yaml, 74 live rows: list 14,267 -> 15,835 bytes (old print 23,209); knowledge.md 12,340 -> 13,884; about 30 bytes per found row handed to a stage; the index unchanged. R1's store: 17,059 -> 18,786 (old 27,876).

3. **A row's control characters reach the terminal. Does not block; fix in this round.** local/store.go:135 `ModelView`.
   - Run: a stored text with ESC `[2J`. Old list: escaped as `\u001b` or `\x1b`. New list: the raw byte, which a terminal obeys.
   - Fix (tried): ModelView, the one home, drops control characters except line end and TAB. One condition.

4. **Leftovers. Do not block.**
   - assignments.yaml, four texts, and rows/testdata/briefs/golden.json: "marked (their answer), or with an answer: source" -> "marked (their answer)". No print a stage is handed shows an `answer:` source any more. Not tried.
   - knowledge_test.go:1149: the comment still speaks of `get` and of a quoted value.
   - knowledge_test.go: 15 lines still pass `Applies: "all"` (most with `By`), which `Add` now sets itself.
   - Keep `by`, `applies`, `link`: an old store holding them must read, and the previous release needs them (S1).

5. **A key echoed without the view. Does not block; older than this diff, by reading only.** cli.go:179 prints `inline(key)` and state.go:556 the raw key, so U+202E in a key reaches the terminal. This diff sends more keys down that line. Fix: `Quoted(s, key)` and `knowledge.Quoted(s, k)`.

The tried diff (findings 1, 2, 3, with their tests and the golden): C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10804IMT-4/fix.diff, 38 lines in, 15 out; `git apply --check` passes on 3f7ecfc1.

## Seam and class notes

- A typo such as `commands.tets` exits 0 with "stored as entry KN-1: no factory tool reads commands.tets"; the end print says "kept as text: ...". The accepted fields are no longer named, and the mistyped row stays live beside a corrected one until it is ended. The card accepts this.
- No writer of `by: person` ever stood in non-test code (grep over every commit since d536c9f5; control: `By: "session"` is found). `--area` stood in merged code from d536c9f5 (15.12) to 1f52d40a (19.12); no tag exists.

## Spot-checks

- Removed names: grep finds them only in tests that refuse them, archives and old runs; positive control: the same grep finds those.
- Battery: unknown extra key, wrong writer, wrong type, over 1 MiB, retired rows: rows in TestFileDoors and TestStoreUnreadable. cli-args: empty, doubled flag, braces with `$` and `|`: run, right.

## Trail

- Read: dispatch, rulings, card K2, the diff, the knowledge package; in part free/run.go, brief.go, state.go, arm.py, RULES.md.
- Probe, by forge/tools/mutate_once.py in a scratch clone, control green: secret pattern branch off -> TestDoorTexts, `outcome: killed`; Context printing the index -> TestContextPrintsRows, `outcome: killed`. One earlier run `outcome: invalid` (the copy was no git tree).
- With the diff applied: `ok` for knowledge, local, exit_check, rows, cmd/factory (-run Knowledge|HerAnswer), free (-run subset, 93.9 s).
- `gh run view 50975529840`: completed success.
- The hook refused two of my commands, `git add -A` and a detached checkout, both aimed at scratch copies; I used a plain clone instead. The reviewed tree is clean.
