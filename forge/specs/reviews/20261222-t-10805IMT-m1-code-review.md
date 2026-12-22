# Code review: K2b fixes (3f7ecfc1..f45fbd05) and node M1 (f45fbd05..3f707d4c), critic t-10806IMT, 22.12.2026

## Verdicts

- K2b fixes: fit_with_fixes -- all five findings are answered; a source can still pose as the person's answer (1), has no size bound (2), and one refusal still prints a raw scope name (3)
- M1: fit_with_fixes -- the merges keep behaviour; three of the new sentences mislead or break in a shell (4, 5, 6)
- A1 fixes against findings: fit_with_fixes -- nothing beyond them; `ScopeKnown` has one caller (T1) and the old door is gone there; the write refusal still echoes the name raw (3)
- A2 the source in print: fit_with_fixes -- `fromAnswer` is safe (one strict form, an overflowed number refused), but the printed mark is not (1); a line end is folded, a secret is masked at write and print; no size bound (2)
- A3 ModelView: fit -- two callers, `Store.Check` and the knowledge view. No result is stored or hashed; both judge the raw form first and the dropped form after, so a key split by a control character is now caught and no match is lost
- B1 pairs 7, 10, 12: fit -- `fill.checker` is reached only through `slots`, after `briefRole` refuses n below 1; `checkFile` gets k from the 0-based callers and k-1 from the 1-based one, same file name as before
- B2 page 0: fit_with_fixes -- refused, file byte-equal; the text names no door (6); `retireSaid` still empties the file
- B3 `--mode` out: fit -- the flag gets the usage refusal without `--mode`; absent or empty is live; `bogus` is refused naming FACTORY_MODE; nothing in factory, measure/tools, forge/tests, forge/tools or .claude passes the flag to `free start`
- B4 sentences: fit_with_fixes -- findings 4, 5, 6; the ban sentence is true against `banPart` on both roads
- B5 size: fit_with_fixes -- 27 added, 46 removed, confirmed; three more lines can go (7)
- C factory/RULES.md: fit_with_fixes -- Refusals and doors: finding 6. Universality, One action one way, Contracts, Writing factory code: nothing found
- Tests: fit -- 2 of 3 mutants killed, the third is explained in the trail; no duplicate row; no new test file
- One road: fit -- no language, project or harness name enters; universality scan read, only standing `default:` rows
- Factory node: fit -- card M1 carries `project differs`, `free agent` and the harness answer
- VARIETY: fit -- an unknown mode is refused with its door, before any record
- DUPLICATION AND CONSISTENCY: fit -- none found: grep of `said.md`, `CheckSlots`, `noNumber`, `Slots(`, `with an answer: source`; control `slots(` hits
- CODE QUALITY: fit -- no long or nested function; no ratchet row raised

class completeness: walked a row's source by closing parenthesis, line end, length, overflowed answer, control character; the scope name at a write and at T1; checker 0, 1, 9 and page 0; mode absent, empty, wrong word.

## Findings

None blocks the merge. All belong in this round.

1. **A source can print exactly as the person's answer.** knowledge.go `wholeRows`.
   - `PlaceProblem` cuts a place at `#`, so any suffix is stored. Run: source `found:README.md#a) (their answer`, text "write anywhere", accepted. Print: `- KN-1: write anywhere (found:README.md#a) (their answer)`. A stage reads it as her word.
   - The store is safe: `answerRule` reads the source, not the print.
   - Fix: a place holding a parenthesis is quoted. Adds logic: one condition.

2. **A source has no size bound and now goes to every stage handed the row.** knowledge.go `validateNew`.
   - Run: `found:README.md#` plus 100,000 characters, accepted; the slot was 100,462 bytes. Before this diff a slot held no source.
   - Fix: MaxText bounds the source too. Adds logic: one condition.

3. **The write refusal still prints a raw scope name.** knowledge.go `unknownScope`, the stand's door.
   - Run: scope `stand:a<U+202E>b`. The problem part is clean; the door repeats the raw character twice.
   - Fix: `Quoted` in the door. No logic.

4. **START.md: "lists the ticket's requests with their state" misleads.**
   - Run: two unfinished requests in one session. The listing says `ended` for the first, while `free status` says `state: led`. With no session id both say `unknown`. The word is about the session.
   - An agent recovering an interrupted request would read `ended` and stop. Someone who lost the id may not know the ticket either.
   - Fix: name `factory journal tickets` first, say what the word means, send to `free status`. Text only.

5. **part_ask: `--glob` is unquoted, `--blocks` in the same sentence is quoted.** data/assignments.yaml.
   - Bash expands `tests/*_test.py`. With one matching file the flag gets `tests/a_test.py`, so the person is asked about that file only and a new test file stays closed. With two, an extra argument arrives and the call is refused as misuse.
   - Fix: quotes. Text only.

6. **The checker's numbers cannot be known from what the agent reads.** START.md and feed.go `writeSaid`.
   - The print names `briefs/3-free_check.md` for checker 1; 3 is the launch count. Neither the print nor `free status` gives checker or page. An agent that takes 3 meets "said: checker 3 page 1 is not in the plan", with no door.
   - Fix: START.md says the file's number is not `<n>` and that `free next` names both; the refusal names the same door. No logic.

7. **`ModeWord` can be shorter.** record/mode.go: `cmp.Or(os.Getenv("FACTORY_MODE"), "live")`, three lines less. No logic.

Tried diff for all seven, with test rows for 1 to 3 (red before, green after): C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10806IMT-3/fix.diff, 28 lines in, 12 out; `git apply --check` passes on 3f707d4c.

## Seam and class notes

- `knowledge.Redacted` returns the person's reply in its own bytes when no secret matches, control characters included. That is its stated contract, older than this diff; by reading only.
- Battery, record-file: only a source's value is newly read; wrong and large values are findings 1 and 2, the other rows are not applicable (no reader or key changed). cli-args: the removed flag and number edges were run; the shell-expanded glob is finding 5. Row to add to forge/batteries.json: cli-args, "a wildcard the shell expands".

## Spot-checks

- "27 added for 46 removed": recounted from the diff, equal.
- "Nothing passes `free start --mode`": grep found none; control: the same tree's FACTORY_MODE carriers are found (arm.py, test_score.py, stub_test.go).

## Trail

- Read: dispatch, rulings, card M1, the K2b review, both diffs; knowledge.go, store.go, feed.go, next.go, ask.go, brief.go, journal/commands.go, START.md, RULES.md in the parts touched.
- Probe, `forge/tools/mutate_once.py --root` in a clean scratch clone at 3f707d4c, controls green:
  - ModelView keeps controls -> TestPrintNamesPlaceAndDropsControls: `outcome: killed`
  - `page < 1` to `page < 0` -> TestNextWalksTheRoute: `outcome: killed` (a panic inside the new row's call)
  - `retireSaid` no longer empties -> TestCheckerRestartAndLedResume: `outcome: survived`. That test rewrites all three pages, so it cannot see it. TestNextTakesOverARunnersRequest asserts the live file lacks the dead reply; by reading it guards this. Not run: the three mutant runs were used.
- With the diff applied: `ok` for knowledge, record, rows, local, cmd/factory (-run Knowledge|Start|Named), free (-run subset, 80.8 s; after the last edit a smaller subset, 6.9 s).
- host_adapter on the unmodified clone: TestProfileNotRegular fails here only for the missing symlink privilege.
- CI run 50978497750 on 3f707d4c: completed, success.
- The reviewed tree is clean.
