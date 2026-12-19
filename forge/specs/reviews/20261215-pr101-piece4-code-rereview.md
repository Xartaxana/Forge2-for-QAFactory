# Re-review: PR 101 piece 4 fix round (t-10343PGG, critic)

Fix diff `09a43b6c..3937ca17` in /home/user/wt/piece4-int (status clean, read only). The diff has 2 commits: cab9b4e9 (F4, F6a, F8) and 3937ca17 (F1, F2, F3, F5, F6b, F6c). It is checked against verdict forge/specs/reviews/20261215-pr101-piece4-code-review.md and the Lead's rulings in the fix notes. This is a proposal; the Lead decides.

overall: blocker -- 1 blocking finding (R1, the nesting half of F5); failure_class: spec (the F5 fix text in the first verdict offered an option that leaves the nesting)

## Verdict lines
- F1: fit -- stateCases has two new rows. With env QA-1, `--free` gives `ticket: QA-1 (named)`. With env unset, `--request r-00000000` is refused with empty output. The refusal comes from journal.ReadRequest through `ticket`'s `return err`, as the builder says. Probe 1, the old survivor, is now killed.
- F2: fit -- the `refused bool` column replaces the name prefixes. The `below a page` row is refused. Probe 2, the old survivor, is now killed.
- F3a: fit -- the row `{free, null, HostUnproven:"a\nb"}` has no lines, so only the ContainsAny clause refuses it (by reading validatedAssignment: a null stage with no lines is otherwise accepted).
- F3b: fit -- the row `free row with host_unproven and no lines` is present. Probe 3 is killed.
- F3c: fit -- TestWorkRootOutsideProject asserts the refusal text and empty output. Its Work is a separate TempDir. A mutant that drops `!inside` would reach finish and print, so it is killed (by reading).
- F4: fit as ruled -- context.CheckArgs and collect.CheckArgs are built on their own parseArgs. Run calls CheckArgs first. commands() names both. ValidArgs, checkContextArgs, checkCollectArgs and the cmd text are gone (grep 0; control: `CheckArgs` 25 non-test hits). Collect keeps its own text. The re-parse after the gate is the repo's form (exit_cli.go::checkExit, rows.go, pagesArgs).
- F5: blocker -- fixed as ruled for length (now 30 lines, table in `stateCases`). The nesting is unchanged: R1.
- F6a: fit -- TestShapeRefusalsComeFirst is deleted. Its one unique row is now in TestCommands (exit 2, `use factory context`, stdout empty). That row kills `len(args) == 3` -> `>= 3` (by reading: 4 args would pass the gate and open the project).
- F6b: fit -- the duplicate `blank line in lines` row is replaced by the F3b row. Its behaviour is still checked at assignments_test.go::TestAssignmentValueValidation `Lines: {"x"," "}`.
- F6c: fit as ruled -- TestGuidanceFromTable drops the Context wrapper. TestFreeShippedData reads `guidance` from data/knowledge-keys.yaml instead of literals.
- F8: fit_with_fixes -- local/store.go::RedactText is the survivor. It is used by context (3 calls), knowledge.go::ContextWithIDs and cli.go (2 calls). TestRedactText kills the dropped nil check (Store{} would panic). One sibling is left in the same file: N1.
- inputRoot change: fit -- this is a real repair. rows.ReadAssignments reads the `stages` table after compileAssignments. Without stages.yaml, every row that passed the table check failed there: missing free row, free row without host_unproven, and all six index rows. Probe 3 proves the rows now reach their own check. The comment's scope is wrong: N2.
- edge no logic beyond the findings: fit -- production changes only move gates (F4) and the nil-safe helper (F8).
- edge each new row kills a mutant of its refusal: fit -- 3 probes killed, F3a, F3c and F6a by reading.
- edge no stage, route or rule-ID literal added: fit -- added lines: `C[0-9]` 0 hits; `stage` hits are the existing `"stage":null` fixture key and the stages.yaml file name only.
- Q5 tests: fit -- no new duplicate row. TestRedactText is the door row of an exported helper.
- Q6 DUPLICATION AND CONSISTENCY: fit_with_fixes -- N1. none other found: grepped `ValidArgs|checkContextArgs|checkCollectArgs|choose words or path` (0) and `Redact != nil|Redact == nil|\.Redact\(` over factory Go.
- Q7 CODE QUALITY: blocker -- R1. No production function grew.
- class completeness: other cmd gates (version, pages_check, rows, record, exit_check) each hold a single parser in cmd with one text, so they are not F4 twins. Remaining unguarded `s.Redact(` calls are cmd/factory/project.go (approvedStore sets Redact; project_test asserts it), collect.go after its `Redact == nil` refusal, and context/local_stage.go::briefText. These are fail-closed sites, not the nil-safe class. Other test roots lacking a shipped file: inputRoot was the one found (exit_check and walk tests mutate full copies).
- Hygiene: no CRLF or non-ASCII in the added lines; commit messages have 0 Cyrillic.
- probe: 3 runs, all killed; control green beside them.

## Findings
R1. **Blocks (code quality, F5 residual): TestProjectStateNeverWithholds still nests 4 levels.** Location: context_test.go::TestProjectStateNeverWithholds, 387-416 at 3937ca17. The chain is `for tc` > t.Run closure > `for want` > `if`, which is the depth F5 counted. Moving the table cut the lines but not the depth. Smallest fix (about -2 lines): collect the misses with `slices.DeleteFunc(slices.Clone(tc.want), func(w string) bool { return strings.Contains(out.String(), w) })` and use one `if len(missing) != 0`. The other way is to move the case body to a helper.

N1. **Non-blocking, fix in this round (F8 sibling, same file): local/store.go::Store.Check** still has the inline `s.Redact != nil && s.Redact(value) != value`. Fix: `s.RedactText(value) != value` (same truth table).

N2. **Non-blocking: context_test.go::inputRoot comment.** "every assignment row failed there" is wrong in both directions. The table-refused rows never reached stages, and the index rows did. Fix: "without it every row that passed the table check failed there".

N3. **Non-blocking: context_test.go::startBoth** calls t.Fatal without `t.Helper()`. Fix: add it.

## Spot-checks
- Builder claim "the F1 request row is refused by journal.ReadRequest": reproduced by reading context.go::ticket (`o.request != ""` -> ReadRequest -> `return err`).
- Builder claim "inputRoot vacuous": reproduced by reading ReadAssignments. Narrowed in N2.
- The CI run on 3937ca17 (49558969246) is still in_progress. This verdict does not rest on it; the Lead's witness is in notes.md.

## Trail
- Read: the first verdict, notes.md, the whole fix diff, and at head context.go (parse, Run, ticket), collect.go::path, rows/assignments.go (ReadAssignments, compileAssignments, validatedAssignment), local/store.go, cmd main.go::commands and the gates of exit_cli/record_cli/rows/version, TestCommands, TestFreeRejectsUnavailableInputs, inputRoot, TestProjectStateNeverWithholds.
- Copy: `cp -a` to scratchpad/t-10343PGG-1. `diff -rq --exclude=.git` against the tree printed `identical` before and after the probes. `git status --porcelain` on the tree: 0 lines.
- Control: `go test -count=1 ./tools/context ./tools/collect ./tools/rows ./tools/knowledge ./tools/local ./cmd/factory` -> all `ok`.
- Probe: runner scratchpad/t-10343PGG-2/mutate.py (the t-10342PGG-2 runner with its backup folder moved to this task's folder) `--root` the copy. It takes a byte backup, applies the mutant, runs the test, restores, and compares sha256.
  1. context.go::ticket `journal.Start(s, story)` -> `Start(s, o.story)`, ./tools/context,./cmd/factory: `--- FAIL .../session_ticket_reaches_the_start` -> `outcome: killed`.
  2. collect.go::resolvePage `same && rel == "."` -> `same && rel != ""`, ./tools/collect,./cmd/factory: `--- FAIL TestPageResolution/below_a_page` -> `outcome: killed`.
  3. context.go::readAssignment drop `|| len(assignment.Lines) == 0`, ./tools/context: `--- FAIL .../free_row_with_host_unproven_and_no_lines` -> `outcome: killed`.
