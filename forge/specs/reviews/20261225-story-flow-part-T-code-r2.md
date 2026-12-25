# Re-review: story flow, part T, fix round (task t-11088JOR, 25.12.2026)

Reviewed: `0f768585..0a674219` on `w/t-11082JOR`, against fixes 1 and 3 of `20261225-story-flow-part-T-code.md`. Paths are under `factory/`.

Verdict: **fit_with_fixes**, 0 blocking, 1 fix.

## Per fix

- fix 1, `tools/free/story_gate.go::storyBlock`, `storyPlan`: fit_with_fixes -- fixed as written, code, callers and test row alike; the ordered text leaves one narrow silent pass, fix A below
- fix 3, `tools/free/story_gate_test.go::TestStoryTargets`: fit -- fixed as written: "no JSON" is gone; its case stands in `tools/journal/account_test.go::TestNamedBlock` "no JSON", its gate branch in "a broken last block"
- added beyond the two: none -- three files, only the ordered lines
- siblings: fit -- `storyScope` and `targetGate` both pass the stage, and there is no third caller; the free route is untouched
- tests (Q5): fit -- green; the new row asks for the account and for the block in the brief. By reading, dropping the fallback turns it red, and dropping `st.ID != first` turns `sources` "withdrawn" red
- otherwise: fit_with_fixes -- case tried at the live/stale choice: a withdrawn block that does not parse, fix A

## The dispatch's edges

- Held: withdrawn by a later stage (list stands, account owed); withdrawn at the first stage (its gate asks for the list); revised at `product` (green).
- The builder's doubt: true, and it has two halves.
  - The newer withdrawn list parses: harmless. A wrong list may be read, but the brief shows it, the account is still asked for, a target can be answered with `not_looked`, and a miss becomes a debt. The record does not say who withdrew a row (`tools/record/edit.go::Stale` takes no stage), so code cannot do better. No fix.
  - The newer withdrawn block does not parse: silent pass, fix A.

## Finding

**A. Does not block; this round. `tools/free/story_gate.go::storyBlock`.** The gap is in the first review's text, not in the builder's work. Surface: the last stale row wins, even when its block is broken.
Input: `sources` leaves a good list, adds a second row with a broken block, is returned by its gate and withdraws that row; its gate passes. At `product` the good list is withdrawn. The last stale row gives nil, `TargetsSet` is false: "nothing is missing", and the brief has no block. This was run, see the trail. It does not block: it needs the stage to break "Leave the list's row as it is" after an earlier slip at `sources`.

In `storyBlock`, replace the `if b, found` line with:

```go
		if b, found := journal.NamedBlock([]byte(row.Text("text")), "targets"); found && (b != nil || state == "live") {
```

and add to its comment: `Among withdrawn rows a block that does not parse is passed over.`

No new test row. In `targetsAt`, first lines of `case "stale":`

```go
		if stage != "sources" { // a broken newer row the first stage withdrew itself
			list = append(list, add("sources", targetsRow(fence("[")))...)
		}
```

replacement texts: A re-read; not re-read: none. Traced: live good; live broken last at `sources` and at `product` (still named); withdrawn at `sources` (still asked for); one good list withdrawn at `product` (kept); good then broken, both withdrawn (now kept).

class completeness: walked -- the withdrawn newer block: good (harmless), `[]` or nameless (named by `accountProblems`), broken (fix A); an older live list under a withdrawn newer one (the older is read, account owed: harmless); a row made stale by `cascade` (read like a withdrawn one). Leftover: none beyond A.

probe: none -- the dispatch allows no write in the worktree, and the runner writes its mutant there.

## Trail

- `go test ./tools/free`, once, at `0a674219`:
  ```
  ok  	factory/tools/free	61.175s
  ```
- Fix A, by `go test -overlay` with files in the scratchpad only, `-run TestStoryTargets`. Fixture change alone:
  ```
  --- FAIL: TestStoryTargets/product_the_list_withdrawn_here (0.31s)
      story_gate_test.go:454: want "has no ```targets block" with its door: "nothing is missing; end your step\n" <nil>
      story_gate_test.go:460: the block of targets in the brief
  ```
  With the code line too: `ok  	factory/tools/free	2.111s`.
- `gofmt -l tools/free` prints nothing; `git status --porcelain` in the worktree prints nothing, before and after.
- Read: the diff, the first verdict, the changed functions with their readers, `NamedBlock` and its test, `record/edit.go`, `cascade`. Callers by grep over `factory/`. CI not read.
