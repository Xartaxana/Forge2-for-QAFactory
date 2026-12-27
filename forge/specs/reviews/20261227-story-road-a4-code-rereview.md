# Re-review: story road, node A4, the fix round (t-11238JHC)

Under review: `git diff af7628ca9 fd606705a`, branch w/t-11227JHC, against the first verdict `20261227-story-road-a4-code-review.md`. Line numbers are of fd606705a. Not a second review of the node.

node A4: fit_with_fixes -- the code is fit, F1 to F5 are closed; the one fix is a sentence of the spec (N1), it does not block
F1: closed -- `run.go:295-301` asks `reopened` before the `check_return` branch; the test row "a reply to the open list" has a row between check and report and ends `gate tale_build`, then `tale_report`
F2: closed -- `next.go:203`; the row "a cut before the hand-out, a step of one part" reads the door (`back_test.go:47`); the probe is killed there
F3: closed, no code -- `rows/free_stages.go:136` (back only on a row with checkers, naming an earlier row) and `:168` (one row with checkers a flow) refuse both cases; `checkReturn`'s comment now says so
F4: closed -- `load()`, `openReturn`, `afterCheck` and the matching by `from` are gone; `returnOpen` is one line (`back.go:51`); an error of `r.at` is now returned (`run.go:299`)
F5: closed -- the commit names AR-21 and AR-25, each with its reason
the Lead's change (`back` key): fit -- the first patch applied to af7628ca9 differs from fd606705a by those 3 lines of `startRow` alone; no reader of a row's `"back"` in `factory/`; section 6 says so
fit to the spec (Q1): fit_with_fixes -- N1
silent points (Q2): fit -- the diff picks no new value
seams (Q3): fit -- `reopened` and `inFlight` unchanged; the free request's list tests are green
class completeness: axes walked: rows between `check_return` and the hand-out, rows between the hand-out and the gate, list reply before and after, second gate, answer turn while open; neighbours: `inFlight`, `reopened`, `lead`, `pastCeilings`, `takerOf`, `handCut`, `openList`; nothing left over but N1 (Q4)
tests (Q5): fit -- one probe, killed by an assertion; each `want` comes from section 6 and C-F3; no lost edge: the removed `back` assertion went with its spec line
duplication and consistency (Q6): fit -- none found: `check_return`, `returnOpen`, `inFlight`, `reopened` grepped over `factory/`; `returnOpen` and `inFlight` compare different rows with the last gate, neither can replace the other
code quality (Q7): fit -- none found: no leftover import, helper or parameter (vet, gofmt clean); `hand` keeps its complexity of 15
hygiene (Q8): fit -- LF as before, no Cyrillic, `docs: none` is true: docs/story.md, "The check and the one return", still holds
ratchets (Q9): fit -- no baseline or budget row in the diff
architecture (Q10): fit -- AR-21, AR-25 named; producer `check_return` and its readers (`back.go`, `afterGate`, `dashboard/factory.go`) agree
VARIETY: fit -- a stage the table does not name is an error with its name, no longer a silent second check
judgment in code (Q11): fit -- none moved
one road (Q12): fit -- everything still hangs on the row key `back`; `st.Flow` left `takerOf`
factory node: fit -- answers `project differs:` and `free agent:` unchanged; a fresh subagent still gets the findings in the brief
otherwise: fit -- cases tried: a flow with no `back` (`takerOf` finds no work form and keeps the step), a list reply with no return before it, a ceiling at the hand-out
failure_class: none -- no blocking finding
replacement texts: N1 re-read; not re-read: none

## Findings

**N1. Does not block. `forge/specs/20261227-story-road-part-A.md:162`: the sentence on `afterGate` now contradicts the code and the next paragraph.** It says that after a gate of the returned step the walk goes on after row `from`, with no exception. Input: rows build, check (`back` build), sum, report; a reply to the final list. By the sentence `sum` is handed again (this was F1); by C-F3 at line 164 and by the code the last step follows. Replace the first sentence:

> `afterGate`: after a reply to the final list the last step follows at once (below). Else, when the last gate row is of the stage of a `check_return` row that stands before it, the walk goes on after row `from`; else as today.

## Edges

| edge | result |
|---|---|
| cut between `check_return` and the hand-out | run (test): no `stage_start` after the row, so it is handed again, one row, one collect file |
| cut after `stage_start` | traced: the step is in flight, `handCut` gives the old brief, which holds the findings once; the same door |
| ceiling between them | traced: `pastCeilings` drops the stop and its `go_on`; no `stage_start` was written, so the step is handed again |
| `gate_return` after the hand-out | run (test): no gate row yet, so the findings stand in the second brief too |
| list reply before the return | cannot be: `openList` asks only at the last row of the walk, which stands after the check |
| list reply after the return | run (test): build, gate, report; the brief has no findings |
| the returned step's second gate | run (test): `check_return` stands before the first gate, so `returnOpen` is false; `reopened` sends the walk to the last step |
| answer turn while the return is open | traced: only the returned step's own questions can be pending; the brief holds the findings and the answer, the door is the same subagent |
| `startRow` with no `back` key | nobody reads it; an old row that has it is harmless |
| both rows absent | `returnOpen` compares -1 with -1: false |

"No other step is handed meanwhile" (`back.go:50`) holds: until the gate `lead` goes only through `gateHanded` of the step in flight, and a list, the one thing that changes the taker, is not open then.

## Probe

`mutate_once.py` on a clean clone of fd606705a: `factory/tools/free/next.go`, `r.cut || returnOpen(rs)` -> `r.cut`, test `TestCheckReturn`. Control: PASS, four rows. Mutant: `back_test.go:47: lacks "goes on from work of the stage \"gathering\""`, FAIL in "a cut before the hand-out, a step of one part" alone. `outcome: killed`. The clone's status is empty after it; next.go has the sha256 of the worktree's.

## Trail

- Read: the diff whole; the first verdict; part A section 6 and lines 41, 211, 227-228, 274-277; back.go; run.go (stages to `reopened`, `keepReturn`); next.go (`lead` to `startRow`, `saidStep`); ask.go (`openList`, `asked`, `partition`, `answerTurn`, `takerOf`); state.go (`inFlight`); ceiling.go (`pastCeilings`); save.go (`ran`); rows/free_stages.go:124-184; record/trace.go (`SendBacks`).
- The first critic's patch taken from the verdict file, applied to a clone of af7628ca9, then `git diff fd606705a --stat`: `factory/tools/free/next.go | 3 +++`, nothing else.
- Search for readers of `"back"` in the Go files of `factory/`: the control hits are the table's field `rows/free_stages.go:45` and its tests; no row reader.
- On the clone: gofmt and vet print nothing; `go test ./tools/free -run 'TestEdge$|TestCheckReturn$|TestFlow|TestStop|List'`: `ok factory/tools/free 38.355s`.
- The worktree: `git status --porcelain` empty before and after.
- Not run: whole suites, cognitive, errcheck, staticcheck, clone (the Lead's layer, taken from the dispatch; its output was not attached), CRAP.
