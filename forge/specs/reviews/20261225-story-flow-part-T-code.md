# Code review: story flow, part T (task t-11086JOR, 25.12.2026)

Reviewed: `97c9e6b5..0f768585` on `w/t-11082JOR` (builder t-11082JOR) against `forge/specs/20261225-story-flow-part-T.md`, revision r1 first, and the twelve fixes of the plan review. Paths without a root are under `factory/`.

Verdict: **fit_with_fixes**, 0 blocking, 4 fixes. failure_class: none blocking; fix 1 is `spec` (a state its table lacks), fix 2 is a seam that node 5 closes.

## Verdict lines

- N1, build fields: fit -- four row texts are word for word the spec's; text only, no gate
- N2, list and account: fit_with_fixes -- the free route's checks are called, not copied; fixes 1 and 2
- N3, look on the page: fit -- both texts word for word; both page ids come from the free table's first row
- the plan review's twelve fixes: fit -- 1 to 11 are in the diff as revision r1 has them, 12 is spec text
- fit to the spec (Q1): fit_with_fixes -- one unknown becomes a pass (fix 1)
- the builder's own choices (Q2): fit -- the five notes are weighed below
- seams (Q3): fit -- `story_gate.go` grows by one block at its end; `storyExit`, `storyLeft` and the report's exit are unchanged
- class completeness (Q4): fit_with_fixes -- line below
- tests (Q5): fit -- green; one row owed by fix 1
- DUPLICATION AND CONSISTENCY (Q6): fit -- `storyBlock` filters live rows beside `tools/record/story.go::Live`, on purpose: `Live` counts a later stage's revision as a replacement, which plan fix 4 forbids. No second block parser: `NamedBlock` has four call sites, all of the one function
- CODE QUALITY (Q7): fit -- none found: longest new function 26 lines, nesting 2; `gofmt -l tools/free` prints nothing
- hygiene (Q8): fit -- no CR, control byte or Cyrillic in the added lines (the Cyrillic pattern has a positive control)
- ratchet raises (Q9): none -- no baseline file is in the diff
- architecture and VARIETY (Q10): fit_with_fixes -- the commits name AR-9, AR-10, AR-19, AR-25, AR-27; an unknown weight, reason or target is kept and stops nothing; the producer of `exits` says a false word (fix 2)
- judgment moved into code (Q11): fit -- code judges presence and names only
- one road (Q12): fit -- one rule text, one block, one form, one debt writer; no language, project or case name enters code
- factory node: fit -- the answers per node are below
- otherwise: fit_with_fixes -- weight "critical": kept; `looks` "3": named; own target: kept; list revised at `product`: kept; **list withdrawn at `product`: passes in silence (fix 1)**; no list from an older package: no block, no check; an account missed twice: debt; no page or no stand: the text has a road
- exclusions that stay: none added; the `default_of` markers on the edited rows are old

## Findings, as numbered fixes

**1. Does not block; this round. `tools/free/story_gate.go::storyPlan`, `storyBlock`.** Surface: who can end the list's row. Plan fix 4 closed `revise`; its sibling `stale` is open. `tools/record/edit.go::Stale` takes no stage, so the step at `product` may withdraw the first stage's row.
Input: at `product`, `factory record stale --id <list row> --reason "wrong list"`. The row's `State` becomes `stale`, `storyBlock` returns nil, `TargetsSet` is false, `accountProblems` returns nil. Result: "nothing is missing", no debt, and `plan` gets no block. All of N2 is gone and nothing says so, while the comment on `storyBlock` says that a later stage "cannot remove it unseen". Read from the code, not run. It does not block, since the brief orders "Leave the list's row as it is".

`storyBlock` takes the state as a third argument:

```go
func storyBlock(d storyrecord.Story, stage, state string) (v any) {
```

with `row.State != state` in place of `row.State != "live"`. Then:

```go
// storyPlan is the first stage's list in the free plan's form, for the free route's own checks and brief block. A list a later
// stage withdrew still stands for the later stages; the first stage's own gate reads live rows alone.
func (r *runner) storyPlan(d storyrecord.Story, st leadStage) Plan {
	first := r.led[0].ID
	block := storyBlock(d, first, "live")
	if block == nil && st.ID != first {
		block = storyBlock(d, first, "stale")
	}
	p := Plan{Route: "story"}
	p.Targets, p.TargetsSet = readTargets(block)
	return p
}
```

Callers: `r.storyPlan(d, st)` in `storyScope` and `targetGate`; `storyBlock(d, st.ID, "live")` for the account. One row more in `TestStoryTargets`; the fixture's `stale` already withdraws the list there:

`{"the list withdrawn here", "product", "stale", nil, []string{"has no ```targets block"}},`

**2. Does not block, if node 5 lands before the repeated pass. `tools/free/story_rows.go::exit`.** This diff is the first to let a story pass a gate whose `problems` are not empty. `exit` still writes `verdict` `stopped` for every such gate row. Input: `product` misses its account twice, the story goes on to `done`. The record's `exits` row for `product` says `stopped`, and the report stage is told to read all of the record. Node 5 (N5-a3) writes `went_on` there. Its test list asserts that word for the report only. Add to node 5, in `TestStoryAccountDebt`: "the record's `exits` row of `product` says `went_on`". If node 5 is dropped or put off, this fix comes back here and blocks.

**3. Does not block. `tools/free/story_gate_test.go::TestStoryTargets`.** Two rows at `sources` reach one branch: "no JSON" and "a broken last block" both end in a block that does not parse, and `tools/journal/account_test.go::TestNamedBlock` holds the parser's cases. Drop "no JSON"; its place goes to the row of fix 1.

**4. Does not block. The four commit messages.** They end with `Co-Authored-By: Claude Sonnet 5.6`. The Lead's decisions file, "The branch and the pull requests", item 3, says that trailers name no model. `git ls-remote` shows no `w/t-11082JOR` on origin, so the words can still be changed when the commits are carried over.

## The builder's notes, weighed

- **100 lines against 65.** Counted again: 100 nonblank added lines, 10 of them comments. No line is unneeded. `story_gate.go` is the spec's own code block, word for word; the rest is what fix 3 of the plan review and the spec's `scopeBlock` ask for. The estimate was low. Volume over `origin/main`, net without `testdata`: tests 3863, code 4326; it fits.
- **`TestStoryGolden` red at the commits N1 and N2.** The spec orders one rewrite of the golden, so this is as planned. The head is green.
- **Four more fields in the N1-2 row, the cut case, the squashed fixups.** Right: the record asks for those fields of a `runs` row, and the cut case holds the changed condition of `overGate`.
- **A cut between the gate row and its debt.** It can wait for node 5. `split` compares sentences, so a changed sentence would end as a dead end. No command can change the record in that window: `StepOf` refuses `add`, `revise` and `stale` with no step in flight. That leaves a package update or a hand edit of the record. Node 5's `went_on` mark closes both.
- **"looks" at `plan`.** `part_scope` speaks of looks in its first two points before `part_account`/`plan` says "At this stage a look is a check you plan". The words are the spec's and the shared bytes are the free route's. It is read in one block, so no fix. The repeated pass shows whether the planner spreads its checks by it.

## Edges of the dispatch

| edge | covered by |
|---|---|
| `sources`: no targets, no JSON list, empty list | `TestStoryTargets` "no block", "unclosed", "no JSON", "an empty list" (named, then the door). The `storyLeft` end for a list is not walked by its own row; it is the shared branch of `left` |
| no account, a missing target, a target with no look and no reason | `TestStoryTargets` "no block", "one missing", "looks as text"; one return, one debt, `done`: `TestStoryAccountDebt` (`product`; `plan` runs the same code) |
| a stage row without the slot: no record opened | not covered directly; `leadIt` shows that later stages owe nothing. By reading: `targetGate` returns before `storyRecordOf` |
| two blocks of one stage | "a broken last block" (two stages), "a mended last block" |
| a later stage revises the list row | "the list revised here"; withdrawing it: not covered, fix 1 |
| a cut between gate row and debt | `TestStoryAccountDebt`, second half, unchanged words only |
| the free request byte-equal | `TestGoldenBriefs`; only slots changed, no `want`; `shared-free.json` has no diff. Joined again by script, `free_plan` and `part_scope` equal their old texts |
| no stage text says `plan.json`, `work.json`, `checker` | `TestStoryBriefParts`; the six golden briefs searched as well |
| row texts of N1, N2, N3 | all ten quoted blocks and the three short edits found word for word by script |

## BOOT questions and the pass through RULES.md

- **Node 1.** Project differs: its build command or page stands, and a person's answer becomes knowledge. Free agent: not worse. Unknown harness: works, text only.
- **Node 2.** Project differs: its own scope names and weights are kept; a product with no page lists calls, commands, roles. Free agent: not worse; an account never stops the story. Unknown harness: works, rows and record only.
- **Node 3.** Project differs: its own word for a mode or level is kept; no page, no look. Free agent: not worse; it has the same two pages. Unknown harness: works; pages are given by path.

The builder's own pass was not among the files given, so I walked the headings myself. Minimal code: fit. Refusals and doors: fit, `targetDoor` names commands the step has, and each refused row of `TestStoryTargets` walks it. Text shown to a person: fit. Contracts: fit, code reads a fence and field names. Identity and evidence: fit. Delivery: fit. Measurement: spend is open until the repeated pass; brief bytes before and after are in the trail. Writing factory code: fit. Universality: fit. One action, one way: fit. Continuity: fixes 1 and 2. Changing the factory: fit, invariants are named.

## Seam and class notes

What node 5 must keep:

- `exitProblems`: `targetGate` runs after `storyExit`, and its `know` is returned on the last branch. Node 5 appends to `know`, never assigns it.
- The `SaveForm` branch returns nil for `know`. That is harmless today (the report has no `scope` slot); node 5 must change it.
- `left`: a form problem comes first and alone; debts are counted from the rows after the gate row.
- `overGate`: `st.Story != nil` stays in the condition for gate rows without `went_on`, those written before node 5 included.
- The first half of `TestStoryAccountDebt` (one return, one debt, `done`) stays green.

class completeness: walked -- ways to end the list's row (own revise, own withdrawal, later revise: held; later withdrawal: fix 1); readers of a gate row with problems (`overGate`, `left`: held; `exit`: fix 2); every stage text that could send to a deployment folder (`sources`, `product`, `plan`, `tests`, `reds`: held; the old sentence is gone from the package); renderers of the cut slots (both goldens). Leftover: none beyond the fixes.

replacement texts: 1, 2, 3 re-read; not re-read: none. Fix 1 traced by reading, not run, on: a live list; withdrawn at `sources` (still named there); withdrawn there with another left live (the live one counts); withdrawn at `product` (kept, account owed); no list (no block, no check).

probe: none -- the dispatch allows no write in the only tree it names. Killing power by reading: removing the `overGate` condition, the debt loop of `left`, or the own-stage test in `storyBlock` each turns a named case red (the cut half, the first half of `TestStoryAccountDebt`, "the list revised here").

## Trail

- Run once in the worktree, `go test ./tools/free ./tools/rows ./tools/record`:
  ```
  ok  	factory/tools/free	28.543s
  ok  	factory/tools/rows	(cached)
  ok  	factory/tools/record	(cached)
  ```
- By script: row texts against the spec; rows changed: the 13 the spec names, none gone. JSON bytes of each golden brief, before to after: sources 10198 to 11436, product 15715 to 18594, plan 19546 to 22534, tests 24496 to 25113, reds 21686 to 22017, report 20960 to 21516.
- Negative claims sampled: "the commit the stand was started from" is in no file at the head; the same search finds it at the base (two files), and finds the new sentence at the head.
- Also run: `universality.py`, `size_ratchet.py`, `clone_ratchet.py` (tails read; the clone tool judged no raises, its base holds no baseline). CI was not read.
- A scratch clone to run fix 1's input was refused by the `foreign_write` hook at its `git checkout`; I did not go round it. `git status --porcelain` in the worktree prints nothing.
- Read whole: the diff, the spec, the plan review, node 5's spec, the decisions file, `story_gate.go`. In part: `RULES.md`, `run.go`, `next.go`, `gates.go`, `brief.go`, `story_rows.go`, `record/edit.go`, `record/story.go`, `journal/account.go`, `record_cli.go`, `story_test.go`, `stages.yaml`, `record-schema.yaml`; the seams file by search. Not opened: the frame plan.
