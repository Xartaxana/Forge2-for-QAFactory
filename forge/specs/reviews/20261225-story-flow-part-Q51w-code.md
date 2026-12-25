# Code review: story flow, node 5, ruling Q51 as a warning (t-11092JOR, 25.12.2026)

Reviewed: `d3b43d3e..abbaa92e` on `w/t-11091JOR` against `forge/specs/20261225-story-flow-part-Q51w.md` (revision r1) and the code blocks of its plan review. Paths without a root are under `factory/tools/free/`.

Verdict: **fit_with_fixes**, 0 blocking, 3 fixes, all in `story_end_test.go`. The product code needs no change.

## Verdict lines

- fit to the spec and to W-818CWD / D-129CWD (Q1): fit -- one return, then taken, in live and comparison; the blocks of plan fixes 1 to 3 are in the diff as written, and the constant `way` is fix 4's text
- the builder's own choices (Q2): fit -- weighed below
- seams (Q3): fit -- `know` is appended to, form comes first in `left`, the story condition of `overGate` stays; seams R1 unchanged (N5-6)
- class completeness (Q4): fit -- line below
- tests (Q5): fit_with_fixes -- fixes 1 to 3
- DUPLICATION AND CONSISTENCY (Q6): fit -- none found in the code: grep of `"kind": "debt"`, `leftover{`, `went_on` over `factory/tools`; one story debt writer, one reader of `went_on` for the debts. In the tests: fix 2
- CODE QUALITY (Q7): fit -- `exitProblems` 50 lines, `gate` 38, all others under 35; nesting 2; `gofmt -l` and `go vet` print nothing
- hygiene (Q8): fit -- no CR in the diff; the package's files keep their endings
- ratchet raises (Q9): none -- no baseline file in the diff
- architecture and VARIETY (Q10): fit -- the commit names AR-9, AR-25, AR-27 and the overridden invariant of Q51; producer `gateRow`, readers `wentOn` and `story_rows.go::exit`, both walked; an unknown rule result at the report is a debt, no block
- judgment moved into code (Q11): fit -- nothing reads the report's text
- one road (Q12): fit -- no language, project or case is named; both stages with debts (`product`/`plan`, `report`) use one road
- factory node: fit -- `project differs:`, `free agent:` and the harness answer stand in the spec's section 6; checked below
- otherwise: fit -- tried: a line new after an answer (returned once more, then taken); a damaged `gate_return` (one more return, then taken); `went_on` with unread `problems` (judged again, `done`); a return at a full ceiling (question or `stopped`, never the line); a form problem first and a line second (taken, debt named)
- exclusions that stay: none added

## Findings, as numbered fixes

**1. Does not block. `story_end_test.go::TestStoryEndReadsEveryGroup`: "a line that is new since is given back once" (N5-a2) has no test.** Mutant: in `story_gate.go::owesReturn`, the last line became `return len(know) > 0 && len(said) == 0, err`, so any earlier return silences every later line. Outcome: survived. The code is right: my walk (group `a` stale, list asked and answered, group `b` made stale in the answer's turn) gave two returns, `done`, two debts. Add a row:

```go
		{"stale, a new line after the answer", "live", "tests/b", "a", []string{"findings"}, nil, true, false},
```

after `said, reports, gone := ...`:

```go
			fresh := c.name == "stale, a new line after the answer" // given back once more, as no brief said it
```

before `if c.mend && reports == 2 {`:

```go
					if fresh && reports == 3 { // the answer's turn
						withdraw(t, r, rec, "b", "findings")
					}
```

and in the state check `count(rs, "gate_return") != 1+btoi(fresh)`, its message "want one return per line, then the report taken: %v %v".

**2. Does not block. `story_end_test.go::TestStoryEndAfterAChangeAtReds`, row "D: a group never led": a duplicate.** Its world is that of the row "never led" in `TestStoryEndReadsEveryGroup`: checks `a` and `b`, `checkOf("c")` added at `reds`. That row asserts the same (`done`, one return, the debt naming `tests c: `) and more. The dropped `retry` tail was the only difference, and "never led, then withdrawn" now holds that door. Delete the row; it pays for fix 1. The spec's N5-4 names it, and also lists it among the first to go. The field `checks` is then `{"a"}` in all three rows and can become the literal.

**3. Does not block. Same test, `!strings.Contains(status, "debt: ")`: cannot fail.** Every story of this fixture holds a debt of stage `sources` (no version control), so `status` prints `debt: ` with no line of the report. Input: drop the report's debt from the print; the assertion stays green. Replace it by:

```go
!strings.Contains(status, "debt: "+r.led[len(r.led)-1].Label+": "+want[0])
```

## Edges of the dispatch

"Played" is my own test in a scratch copy; "test" is a test of the diff.

| edge | result |
|---|---|
| a line at the first end only | test "never led, then withdrawn": one return, no debt of `report`, `exits` says `met` |
| a line at both ends, live and comparison | tests "stale", "stale, comparison": one return, one debt, `done` |
| a form problem beside a line, twice, then retry | test N5-6: `dead_end` naming the form problem alone; after `retry` `done`, `gate_return` still 1 |
| an answered list after the return | test "stale, an answered list": no second return |
| a cut before the debts, words changed | test N5-7: the debt in the row's own words; the mutant turns it into `dead_end` |
| `went_on` with unreadable `problems` | played: judged again, `done`, one debt, no return. `overGate` has no road to `giveBack`, so no loop |
| `gate_return` with unreadable `problems` | played, damaged before the answer: `returns 2`, `done`, one debt. No loop: the hand-out after a return has `returned` true, and the new row is readable |
| a return at a full ceiling | played with `stages=7`. Live: the question "it reached its ceiling (steps handed out)", then `go_on` hands the report once and it is taken, `gate_return` 1. Comparison: `stopped` |
| the account missed at `product` and again at `plan` | played: steps `sources product product plan plan tests/all reds report`; one return and one debt at each. These are two accounts, each stage's own; `owesReturn` compares within one stage and group |
| `exits` says `went_on` | test at the report and at `product`; played at `plan` too |
| a free request, rows byte-equal | read: `owesReturn` returns the old condition, `gateRow` adds the key only with `st.Story`, `know` is nil at `SaveForm`, `wentOn` is nil. The golden tests are green |
| words changed between the two ends | bounded. Within one hand-out `r.returned` forbids a second return; after an answer or a `retry` it is one more, and each of these needs an act of the person |

A form problem at the first end and a line that arises only at the second: played, taken with the debt named and no return for the line. That is right by "one return" and by the spec's "today's" for a returned step.

## The builder's notes, weighed

- **73 lines against 45.** Counted again: 73 nonblank added, 13 of them comment lines. They are the plan review's blocks, the calls and the changed comments; none is unneeded.
- **An unreadable `gate_return` counts as not said.** The safe side: at most one more return.
- **`went_on` with unreadable `problems` runs the gate again.** Right: a form problem would still be found.
- **`story_rows.go::exit` writes `went_on` without asking whether `problems` were read.** No fix: the mark is code's own, a readable row is written with it, and "met" is still never given to an unread row.
- **Exact text.** Right; a looser match would need a second parser of the line.
- **Placement of `groupDebts` after `targetGate`.** Right; at the report `targetGate` returns nothing.

## Seam and class notes

- `exitProblems`, branch `PlanForm`, still assigns `know` anew. No story stage has that form today, so nothing is lost; whoever gives one that form must append.
- class completeness: walked -- both producers of story debts (`targetGate`, `groupDebts`); every reader of `problems` in a gate row (`overGate`, `exit`, `judgedAgain`); `foundNow` with its callers `ExitCheck` and `waitingGate`; every way to a second hand-out (return, answer, `retry`, ceiling, cut); the free route's final debt (unchanged). Leftover: none.
- One-road residual: none.

## The BOOT questions and the pass through RULES.md

- **A project that does it otherwise:** groups, labels and rules come from the story's rows; any group word is kept as written.
- **Not worse than a free agent:** better than before; the stop a step could not leave is gone. Cost: one more hand of the report, only when a line stands.
- **Outside a flow, and on an unknown harness:** the free route is unchanged; `factory exit check` prints the same lines to any agent; nothing reads a harness.

By heading. Minimal code: fit. Refusals and doors: fit; the line names what the step can do, and the withdrawal it names was walked by a test through the store. Text shown to a person: fit; `debtLine` cuts the way out, so the person reads `test report: tests a: ... findings (withdrawn: FND-4)`. Contracts: fit; a field triggers, no phrase. Identity and evidence: fit; `went_on` is not `met`. Delivery: fit; the debt has its name. Measurement: open until the repeated pass, as the spec's section 7 says. Writing factory code: fit after fix 1. Universality: fit. One action, one way: fit. Continuity: fit; cut, retry and answer walked. Changing the factory: fit; invariants named.

## Probe and trail

replacement texts: 1, 2, 3 re-read; not re-read: none. All three were put into the scratch copy together and `TestStoryEnd` ran green, the new row included. Not run: the mutant of fix 1 against the new row (the limit of three runs was used); by reading it gives one return where the row wants two. The literal in place of `checks` was not run.

Probes, by `forge/tools/mutate_once.py --root` on a byte copy with its own git, control green each time, target restored:

1. `owesReturn`, last line, any earlier return silences: **survived** (fix 1).
2. `overGate`, `know := wentOn(Row{})`, `TestStoryEndDebtsAfterACut`: **killed**, `... gate_return stage_start gate dead_end`.
3. `owesReturn`, first condition `if true {`, `TestStoryEndReadsEveryGroup`: **killed** by "stale, an answered list" with a second `gate_return`.

The narrow set, once in the worktree, `go test ./tools/free -run 'TestStoryEnd|TestStoryAccountDebt|TestStoryTargets' -v`, tail:

```
    --- PASS: TestStoryTargets/sources_unclosed (0.24s)
PASS
ok  	factory/tools/free	7.837s
```

Also in the worktree: `-run 'Golden|TestStoryStopAtACeiling|TestStoryRoute|TestStopAtEveryState'`: `ok  factory/tools/free  2.502s`.

- Volume over `origin/main`, net: tests 4465, code 4658; it fits, and fixes 1 and 2 add about two lines.
- Read whole: the diff, the spec, both reviews, `story_gate.go`. In part: `RULES.md`, `run.go`, `next.go`, `ask.go`, `state.go`, `story_rows.go`, `changes.go`, `ceiling.go`, `story_test.go`, `story_gate_test.go`. W-818CWD and D-129CWD were read on `origin/main` by search, the decision's text in part.
- Not judged: `universality.py` refuses Python 3.13 here ("CI judges it on the pull request"); CI was not read; the `words` red is the coordinator's merge.
- `git status --porcelain` in the worktree prints nothing after the review. Scratch: `/tmp/claude-0/s/533862811576/scratchpad/t-11092JOR-1`; the played edges are in `t-11092JOR-1-probe.go.txt` and the three fixes in `t-11092JOR-1-fixes.diff` beside it.
