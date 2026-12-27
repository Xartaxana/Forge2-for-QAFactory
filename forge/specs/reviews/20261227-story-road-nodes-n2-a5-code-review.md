# Code review: story road, nodes N2 and A5 (t-11190JHC, of t-11188JHC and t-11189JHC)

Diffs `15bf3df75..135749d5e` (N2) and `15bf3df75..bb17bb8f2` (A5), read against part B sections 2 to 7 and 11, part A sections 4, 5, 10, part C section 2, seams S1 to S13. Nothing blocks the merge into the story's branch; one fix round. F1 must be in before N3 is built. Files without a folder are in `factory/tools/record/`.

Patches, in `C:/Users/i_mas/AppData/Local/Temp/claude/s/236103067267/scratchpad/t-11190JHC-1/`:

- `fix-n2.diff` (sha256 c7d22bc5...), over 135749d5e: F1 to F8 and cuts 1 to 5. On a fresh clone `go test ./tools/record ./tools/rows` is ok.
- `fix-a5.diff` (sha256 365b885b...), over bb17bb8f2: F10. `go test ./tools/dashboard` is ok (16 s).

`vet`, `cognitive`, `errcheck`, `staticcheck` of `go_checks.py` give 0 findings on both.

## Verdict

node N2 (the record): fit_with_fixes -- all or nothing, the lock, the digest, the chain of replacements and the cascade work as written; an empty file still proves a pass (F1), three refusals point a wrong way (F2 to F4)
node A5 (the numbers pages): fit_with_fixes -- route, return and the Testing line are as the spec says; "not a hand-in" has no test (F10)
ruling 1 (`none` in `Live`): fit_with_fixes -- right for a checker's `none`, wrong for the rest: two readers are misled (F5)
ruling 2 (empty files): fit_with_fixes -- agreed and in the patch, with one more exception, `findings.files` (F1)
fit to the spec (Q1): fit_with_fixes -- F1, F5
silent points (Q2): fit_with_fixes -- a copied record is taken as this request's own (F6)
seams (Q3): fit_with_fixes -- additive, no other node's file touched; the ask `refs` of N3 would hold a step nobody can put right (F9)
class completeness: walked every refusal text against who can act on it, every reference type under replacement, every path field, every text for a secret, every dashboard read of `plan.json` and of the start row
tests (Q5): fit_with_fixes -- 4 mutants, 1 killed, 3 survived (F8, F10); volume 264 test lines to 695
duplication and consistency (Q6): fit_with_fixes -- `Line` holds a second, shorter list of line ends beside `local.lineEnds` (F7); grep for `u2028`, `OneLine`, `fold`, `flat` over `factory`
code quality (Q7): fit -- longest function 32 lines, nesting 3; by eye none is over 20 for go-crap (`one` about 13; coverage 93.4%)
one road (Q12): fit -- no route, language or runner in Go; the dashboard asks whether a row has a flow, never which
factory node: fit -- `project differs:` paths, level, severity and cause stay the project's words; `free agent:` a free request opens neither piece; no harness is read
otherwise: fit_with_fixes -- tried `ended` "finished, 3 failed" (F3), a path to a sister repository (F2), a flow the table lacks (`other`), an unknown section and field (refused with the known names), a `result` of its own (sent to `unknown` with why)
architecture (Q10): fit -- one writer, one reader, an unread record is an error; VARIETY: no unknown value stops a step once F2 and F3 are in
ratchets (Q9): none raised; line ends LF (Q8). Neither branch has a pull request, so no CI run has judged ratchets or go-crap yet
replacement texts: F5, F9 and the spec lines below re-read; not re-read: none

## Findings

None blocks the merge; all belong to this round.

**F1. `fields.go:186`: an empty file proves a pass.** Run: RUN-1 with an empty output, then evidence `files: empty.log, run: RUN-1`, then `passed` on that evidence. Accepted. The proof rule refuses the empty run, and the same file comes in by the other door. The patch refuses a file with no bytes, but for `runs.output` and for `findings.files`: a finding may be about an empty file. For a bug "the export is empty" the text names a way, a listing with the size. failure_class: spec.

**F2. `fields.go:180`: a path to a sister repository is sent the wrong way.** `tests.files` or `delivery.path` = `../autotests/x`: "copy the file into the project". These fields are meant to reach another repository, and a delivery place may not exist yet, so there is nothing to copy. `paths.Place` already resolves the path; the patch drops the demand for an absolute one. `runs.output` and evidence stay inside. failure_class: spec.

**F3. `fields.go:277`: a run that finished is told to run again.** The brief offers "finished, timed out, cut, or your own word". With `ended: "finished, 3 failed"` a pass is refused and nothing says that the word is the cause. The patch adds "if it ran to its end, revise its ended to finished", and reads the word without case. failure_class: capability.

**F4. `edit.go:154`: a door that only the tester can open.** The critic, the second tester and the report step are told "answer it in a row with answers", and `answers` is refused to them: "written at story_test only". One text now serves all: `FND-1 is a finding of story_check; say yours in a findings row of your own (story_test: with answers)`. failure_class: spec.

**F5. `story.go:120`: `none` beside data misleads two readers (ruling 1).**

- The second stop shows `assumptions`. The first step wrote `none`, "every requirement is answered by a source"; the planner then adds an assumption. The person reads both in one message.
- `flowPlan` and the ask `targets` read `name` and `weight` from live rows. A `none` row gives a target with no name.

The old sentence was wrong too: the tester always has `findings` rows, so the critic's "nothing found" would never reach the report, and `filled` would ask him again. The rule in the patch: a data row takes away a `none` of its section, a checker's `none` only a data row of the same checker. failure_class: spec.

**F6. `storage.go:74`: a record copied from another request loads as this one's.** Its digest is right; `request` is written and never read. The patch compares it in the same condition. failure_class: capability.

**F7. `story.go:145`: `Line` keeps its own list of characters to fold.** It passes U+202E, so a ticket's text can turn round what the person agrees to (run). `local.ModelView` is the one home. Six lines become one. failure_class: capability.

**F8. `record_test.go`: two behaviours have no row.** Dropping `other.ID != row.Replaces` survives: correcting a run whose output was saved again would be refused by its own old row. Making the cascade one pass survives: a result stays passed when its evidence was replaced after it and then fell. Rows for both are in the patch. failure_class: capability.

**F9. Part B section 7, the ask `refs` (N3, not built): a step held by what it may not change.** The critic's FND-1 names RUN-6 and sends it back; the tester ends RUN-6, as asked. Now `refs` says of FND-1 "revise it, or end it too", and `own` refuses both. This is the ordinary course of a return: it would spend the one return for form and leave the person a false debt. Fix in the table, column "a problem when": "a live row that the step in flight may change names a row that was ended and not replaced". `own` already answers who may. Owner: the Lead, before N3. failure_class: spec.

**F10. `factory.go:195`: "a return, not a hand-in" is not tested.** Counting `check_return` as a hand-in too survives. The patch puts one row into `TestFactoryRecords`, where hand-ins are read, and drops the weaker assertion of `numbers_test.go`. failure_class: capability.

**A turn saved, in the patch (not a defect).** `one` refuses an id that was replaced. Part C tells the tester to add expected results at the end of `then`; that is a revise, so CHK-3 becomes CHK-70, and every later row with `CHK-3.1` fails its whole batch. A stored reference follows the replacement, so a new one may too; a reworded result is still refused.

Spec lines to change with the patch, part B:

- section 2, in place of "a data row of the section beats it": "a data row of the section takes it out of `Live`, a checker's only a data row of the same checker; a reader of values (targets, accounts, added pages, places) passes a `none` row by".
- section 3, types: "may also be an absolute path outside it" becomes "may also be a path outside it"; add "An id that was replaced stands for the row in its place. A file with no bytes is refused, but for `runs.output` and `findings.files`."
- section 5, `ErrSaved`: "cut to a line `saved; do not write it again`". Section 8, the finding edge: the text of F4.

## Size

695 nonblank: 644 of code, 51 of comments. With the patch 675: 621 and 54, fixes included. The estimate was low, not the code fat: section 4 orders about twenty refusals and three ways a row can end. No bigger piece is without a use. Least useful first:

| piece | lines | what it gives | without it | word |
|---|---|---|---|---|
| 1. ids beside a failed lock (`saved`, `done`, three resets) | 13 | the ids when the file is saved and the lock then fails | "saved; do not write it again" and `load` say the same | cut to 2 |
| 2. `checkID` | 6 | other words round `ValidTicket` | nothing; `StepOf` refuses first | cut |
| 3. character fold in `Line` | 6 | one line | `ModelView` does more | shorten to 1 |
| 4. own walk of the chain in `namedBy` | 7 | rows naming an old id | `Current` walks it | shorten to 3 |
| 5. second text in `own` | 2 | F4 | one text serves | cut |
| 6. `sha256` in `measure` | 4 | two runs may share one CI log | such a log must be copied | keep |
| 7. 8 MiB bound at the write | 3 | a record that still loads | a pasted log locks the story out | keep |
| 8. `count`, tool fields, field `steps` | 11 | sizes nobody can state | a false account | keep |
| 9. `namedBy`, `cited`, `Moved` | 34 | who else names the row | found at the gate; `refs` needs `cited` | keep, 30 after 4 |
| 10. `mayWrite`, `own` | 27 | the checker's finding stays his | the tester edits the verdict on himself | keep |
| 11. field and path checks (`judge` to `atPlace`) | 131 | every wrong field of a batch at once | found a step later, for a whole return | keep, F1 adds 4 |
| 12. `measure` | 20 | one output a run | a second run writes over the first's proof | keep |
| 13. storage | 75 | no lost row, no unseen edit | two writers lose rows | keep |
| 14. `Add`, `Revise`, `replace`, `Stale`, ids, chain | 128 | corrections that keep their neighbours | 180 results judged again for one word | keep |

Pieces overlap, so the column does not add up. The proof rule, `resolve` and the cascade are not candidates.

## Edges

By run, unless a line is named.

| edge | result |
|---|---|
| bad rows between good, later ids | nothing written, every bad row named, no false line for a row that names one |
| two writers; a cut before the rename | both land, ids differ; the old file is read |
| a cut after the rename | the rows stand; the next write names the lock and how to remove it |
| changed byte; broken file; copy | refused; refused; loaded, F6 |
| pass on an empty, cut, ended, missing run | refused each time; on the cut one its own evidence or a look by hand opens it, another run's does not |
| run corrected to cut under a pass | refused, `RES-3` named |
| `CHK-1.0`, `.01`, `CHK-1` | refused |
| `then` item reworded, moved or dropped; added at the end; `what` reworded | its place freed; nothing freed; all freed |
| three replacements; an ended end | followed to `CHK-4.1`; refused (`own`, `resolve`) |
| stale: one id twice, again, named by many | once; a silent nothing; all named |
| finding changed by the tester, by the other checker | refused, F4 |
| path: backslash, folder, outside, link | a path; no file; F2; followed (`os.Stat`, by reading: this machine makes no links) |
| secret in none, why, field, list | refused, never printed |
| 8 MiB | refused by name, old file kept |
| flow the table lacks; `check_return` beside `gate_return` | `other`; two returns |
| onboarding on the numbers page | unchanged, its row passes: no `flow`, so the old road (`numbers.go:94`) |

## Spot-checks and probes

- Control: both packages green in clean clones before the mutants; `git status --porcelain` empty before and after. Runner: `mutate_once.py`.
- `other.ID != row.Replaces` dropped: survived (no row revises a run's output). Evidence of another run accepted on a cut one (`!ran` to `ran`): killed at `record_test.go:160`. Cascade in one pass: survived. A5, `check_return` as a hand-in: survived (`TestRequestNumbers`).
- `plan.json` in the dashboard: one read, `testing.go:111`; `tested`, `route` and `factoryTab` go through `plan`. The start row: `onboarding` and `flowOf` only. Control: the same grep finds `gate_return`.
- For N4: `load` on a request with no record says "restore it"; for a free request the verb should say that it has none.
- Not given, so not checked: the builders' `similar:` and `friction:` lines.

## Trail

Read whole: part B, seams, forge/TESTING.md, both diffs, `rows/schema.go`, the schema. In part: part A 1 to 235 and 281 to 332; part C 1 to 140; factory/RULES.md 5 to 34 and 79 to 103; `paths.Place`, `local/store.go`, `free/gates.go`, the dashboard files round the change. Not opened: the frame spec; the variety walks of parts A and B stand for it. Run: about 50 probe calls over the record in a scratch copy, again over the patch.
