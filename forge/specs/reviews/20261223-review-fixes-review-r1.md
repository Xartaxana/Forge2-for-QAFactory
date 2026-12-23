# Re-review of the fix diff 7a5bcb00..856e7069 (critic, t-10847IMT, 23.12.2026)

Verdict: fit_with_fixes. No blocker; two fixes before merge (N1, N2), two small ones for the same round (N3, N4).

## F1 to F6

- F1: fixed for `done` -- `gates.go` `rowName`, row "T2 a numeric action id"; the same defect now appears in `not_done` and `path` (N1).
- F2: fixed -- `part_ask_led`, `START.md`, `saidCommand`, and the four other refusals and prints in `ask.go`, `entry.go`, `free.go`, `state.go`. Side effect: N2.
- F3: fixed -- `wayOut` in `gates.go`, the cut in `runner.debt`; `problem` stays whole.
- F4: fixed -- the `route_doubt` list row and the "both empty" assertion; both mutants that survived last time are now killed. "T2 evidence empty" is gone. The optional row (a defect that is no object) was not added: acceptable.
- F5: fixed -- `defectDoor` and the `free_final` form line in `assignments.yaml`; the golden follows.
- F6: fixed -- `ask_test.go` (`words`, the comment), `collect_test.go` ("0 main targets").

## Findings on the fix diff

**N1. `rowName` now gives a wrong row number in `not_done` and `path`** (`gates.go:573`, `gates.go:754`; fix before merge).
Both callers pass the word "row", so a numeric label reads as a row number. Probe output:
- `not_done: [{"what":2,"why":"y"}, ...]` (the first row is bad) -> "`not_done` row 2 of `work.json` needs `what`". Before this diff it said row 1.
- `path: [{"action":2,"pages":"x"}, ...]` (the first row is bad) -> "`pages` of `path` row 2 ... must be a list". Before: row 1.

This is F1's own class; rare, because both fields are normally text.
Fix: for `path` pass the word "action"; for `not_done` name the row by its label only when `what` is non-blank text, else by its number. One test row: a numeric `what`, expecting "row 1".

**N2. One fixed file for several open questions** (`assignments.yaml:222`, `part_ask_led`; fix before merge).
A stage can leave several questions open: `ask.go` `park` joins them all into one print. The text says "Write each reply ... to `.light-factory/reply.md` ... and pass it". An agent that writes both replies first and then runs both commands records the second reply for both questions, and nothing refuses it. The old "a file" left room for two names. Found by reading.
Fix: say "One question at a time: write the reply ..., pass it with ..., then the next one." The checkers' road is safe: one page is in flight at a time.

**N3. A way-out mark in the project's own data cuts the line early** (`changes.go:216`; same round, does not block).
Probe: evidence named `x; way out: y.png` -> the person's line ends at "evidence 'x". `problem` is whole, so only the display suffers.
Fix: cut at the last mark (`strings.LastIndex`). The door is always the tail, and its only variable part is the record path.

**N4. The reply file's name has two homes in code** (`next.go:254`, `adapter.go:412`; same round, does not block).
The adapter builds the name with `paths.WorkRel`; `replyFile` spells it whole. No test ties them, so a rename in one makes the command text and the prints disagree.
Fix: one constant in `paths`, beside `Marker`, read by both.

## The dispatch's edges

- A problem with no way out: `strings.Cut` returns it whole. Right.
- Comparison with an earlier debt: `changes.go:198` compares `problem`, and `left` counts rows. Neither reads `line`. Right.
- The other debt writer, `run.go:438` (`planLeft`), does not cut. Its problems come from the plan's `learned` rows and carry no door. Right.
- Work folder: the fixed name is always right. `openStore` takes `Work` from `paths.Find`, which returns only `<project>/.light-factory`; `paths.WorkRel` refuses a folder outside the project. The path is read from the current folder, so a run from a subfolder gets "cannot be read"; the command text says to run from the project root.

## Standing lines

- Tests: fit -- 3 of 3 mutants killed; each new row guards its own behaviour; N1 needs one row.
- One road: fit -- no language, project or harness name in the diff.
- Factory node: fit -- the fix changes no answer of the spec's node; nothing depends on a harness profile.
- Duplication and consistency: N4. Otherwise none found: grep of `reply.md|replyFile|<reply file>|way out` over `factory`.
- Code quality: fit -- no long or nested function.
- VARIETY: fit -- no new stop, no silent default.
- class completeness: walked all 3 `rowName` callers, both debt writers, the one reader of `line` (`state.go` `endNotes`), and every text naming the reply file; leftovers are N1 to N4.

## Trail

- Read: the diff; the earlier review; the code named above, in part; `START.md`; `gate-rules.yaml` T2 to T4. The spec and `RULES.md` only in part (the spec's opening; one line of `RULES.md`).
- All runs in my own clone at 856e7069 (`scratchpad/t-10847IMT-1`, now deleted).
- Control: `go test ./tools/free/ -run 'Gates|Debt|Evidence'` ok, 29.6 s; `collect` and `rows` ok; `host_adapter` fails only in `TestProfileNotRegular` (symlink privilege).
- `mutate_once.py`, package `tools/free`:
  1. `changes.go`, the cut made to miss, `TestDebtLineEndsBeforeTheWayOut`: `outcome: killed`
  2. `gates.go`, "both empty" condition dropped, `TestGates`: `outcome: killed`
  3. `gates.go`, `readDoubt` refuses strings only, `TestGates`: `outcome: killed`
- N1 and N3 outputs: a throwaway test in the clone calling `notDoneProblems`, `pathProblems`, `evidenceProblems`.
- CI: `gh pr list` and `gh run list` for `w/t-10841IMT` print nothing (control: the same command with no branch lists runs). The branch needs a pull request before the merge.
