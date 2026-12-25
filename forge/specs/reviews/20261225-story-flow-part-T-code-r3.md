# Re-review: story flow, part T, fix A (task t-11089JOR, 25.12.2026)

Reviewed: `0a674219..42d3ddea` on `w/t-11082JOR`, against fix A of `20261225-story-flow-part-T-code-r2.md`. Paths are under `factory/`.

Verdict: **fit**, 0 blocking, 0 fixes.

- fix A, `tools/free/story_gate.go::storyBlock`, `tools/free/story_gate_test.go::targetsAt`: fit -- fixed as written: the condition, the comment sentence and the fixture lines match the ordered text
- added beyond it: none -- two files, only the ordered lines
- siblings: fit -- `storyPlan` and its two callers (`story_brief.go`, `targetGate`) are unchanged

## Edges

- Withdrawn broken block: passed over, the older withdrawn list is read. Row "product the list withdrawn here" now builds this case and passes; r2 showed it red without the code line.
- Live broken block: still named; rows "sources a broken last block" and "product a broken last block" pass.
- Builder's note, a broken block withdrawn alone with no good list: the same as no list, no test needed. By reading, `storyBlock` returns nil both before and after the fix, as it does with no row at all. Row "plan no list" covers that result.

class completeness: walked in r2; the fix opens no new axis.

probe: none -- the dispatch allows no write in the worktree, where the runner writes its mutant.

## Trail

- Read: the diff whole, r2, `storyBlock`, `storyPlan`, `targetGate`, `NamedBlock`, the `TestStoryTargets` table and `targetsAt`; `storyPlan(` grepped over `factory/`.
- `go test ./tools/free -run TestStoryTargets -v`, once, at `42d3ddea`, tail:
  ```
      --- PASS: TestStoryTargets/sources_unclosed (0.17s)
  PASS
  ok  	factory/tools/free	1.292s
  ```
- `git status --porcelain` in the worktree prints nothing, before and after. CI not read.
