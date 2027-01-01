# Re-review t-11820MOB: `6d835524d..8b0a4a19f`

- stand rows in a story: blocker -- design sound; its test stops at setup, errcheck goes red: F4, F5
- type pages, free request: fit_with_fixes -- code sound; F6, F8
- old findings: F1 closed at its root; F2 closed; F3 closed
- failure_class: capability

## Findings

**F4, blocks.** `flow_test.go:269`: "rows of a stand" cites `found:README.md`, but `flowWorld` makes no README. `PlaceProblem` answers "is not a file or folder here", so `Ok` ends the test before any brief. First line of that test's body:

```go
			readme(t, s)
```

**F5, blocks.** `flow.go:88` discards an `error` into `_`. CI row `go-errcheck` runs `-blank` with no allowance. Replace lines 86-88:

```go
	// no planner of a flow names a scope before its first step, so every step is handed the rows of each stand and area, each with
	// its scope in front; an unreadable store is told in the brief's own knowledge slot
	if scopes, err := knowledge.Scopes(r.s); err == nil {
		r.plan.Scope = scopes
	}
```

Traced: rows, no stand, unreadable: result as now; complexity under 15 by my count.

**F6, this round, does not block.** Both `docs: none` reasons fail: `knowledge.md` does say which step gets which row.

`factory/docs/craft-pages.md`, row "doing the work":

> | doing the work | the pages the plan sets aside for this step and the page of each non-functional type its actions name, whole; the other pages of its actions by path |

`factory/docs/knowledge.md`, new last row of the table "How knowledge reaches a request":

> | each step of [the story](story.md) | every row of each stand and area, and the `project` rows from your answers |

**F7, this round, does not block.** `part_pointer` ends the knowledge slot of every story step: "These are the rows the planner named ... All project knowledge (40 rows) is in knowledge.md". No planner named them, and the stand rows are not in that file. New text after the two line ends:

> These are the rows picked for this request. Every row of scope `project` (%(rows)d rows) is in `%(task)s/knowledge.md`: read it when something you need is missing here. A row of one stand or area is not in that file.

The two "EXECUTE, chosen mode" cases of `golden.json` change with it.

**F8, trivial.** `type_pages_test.go` lacks its package's card line. First line: `// card: W-1028MOB`

## The choice on F1
Better than scope `project` for one row: it reaches rows already stored and every stand fact.
- Cost: `ao3-story-depth-1` has 5 stand rows, 642 bytes of text and source, in 20 briefs: about 13 KB a story. It grows with the number of stands; only 2,000 bytes a row and the 1 MiB store cap it.
- Several stands: each row carries its stand's name. A free plan names at most one.
- `story_plan` and the onboarding page agree; F7 does not.

## Tests: would each fail without the change?
- "rows of a stand": yes, once F4 is in
- `TestTypePagesReachTheExecutor`: yes, by "action alone" and "two actions"; the other three rows are controls
- "type_pages on a later row", "type page outside the index": yes

## Edges
- no stand: nothing added; unreadable store: brief says "unavailable"
- secret or forged row line: `rowText` redacts, `wholeRows` quotes
- page the index lacks: T1 refuses it first; no `type_pages`: nothing added
- `work`: page handed; `answer`: no executor brief

## Verdict lines
- class completeness: readers of `Scope` (`brief.go`, `next.go`, T1) and `ExecutorPages` (`brief.go`, `save.go`, T1) walked; `planOf`'s three callers use neither
- Tests: F4; no duplicate row
- DUPLICATION AND CONSISTENCY: none found: `Scopes`, `typePages`, page merging grepped; `withPages` takes portions
- CODE QUALITY: F5; one road: sound
- otherwise, VARIETY: a project's own type gets no page; nothing blocks
- factory node: three answers present
- compile, by reading: imports, names clean; `gofmt -l` clean; no pinned hash touched
- probe: none -- runs forbidden
- CI: request go test, errcheck, staticcheck, crap, cognitive tails
- replacement texts: F4 to F8 re-read; not re-read: none

## Trail
Given files, the diff, other `free` files and tests, `go_checks.py`, budgets, `assignments.yaml`, docs pages, `onboarding.md`; briefs and store of `ao3-story-depth-1`.
