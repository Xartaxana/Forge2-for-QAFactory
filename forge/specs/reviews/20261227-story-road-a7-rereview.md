# Re-review: the fixes of node A7 (t-11253JHC)

Under review: 9f7b34ecd. "Run": on a clone, a script writing what the texts say, no live agent.

node A7: blocker -- N1
F1: not closed -- a word in an answer ends the row; one in the request's text does not (N1)
F2: closed -- run: the look parks, once
F3: closed
F4: closed
F5: closed -- but story.md's way back, N1
F6: closed
F7: closed
otherwise: blocker -- N1, N2; nobody asked: fits
one road: fit -- data rows only
duplication, code quality: none found -- no code changed
class completeness: answer, request, both words in one story, one stop of two, nobody asked; part C
failure_class: spec
replacement texts: N1, N2 re-read; not re-read: none
probe: none -- excluded by the dispatch

## Findings

**N1. Blocks. `assignments.yaml:414` (387, 392), `docs/story.md:59`: a stop asked back in the request's text stays lifted.**
Run: both lifted; request "From now on stop after the plan again, in every story". The plan step asks "go on, or change it?"; reply "go on". The report acts only "when an answer wants" it; no step is told to ask. Still lifted, nobody told.

**N2. Fix before merge. `assignments.yaml:414`: lifted and taken back in one story.**
Run: answer 1 "never stop", answer 3 "keep stopping". "When any answer ... write a row" writes `lifted`; no row stands above to end, and `stale` is refused: "no live entry". Both lifted.

## Replacement texts

Part C (95, 119, 234): the same.

| where | new |
|---|---|
| 387, 392, after "or to change it." | `When the stop is wanted back in every story, ask in the same question whether to end the row that lifts it: only their answer ends one.` |
| 414, for "When an answer wants ... <n>"}." | `Their last word on a stop holds: when it wants the stop back in every story, in the request or in an answer, write no such row, and when a row above lifts that stop, end it: {"stale": "<the KN-<n> of that row above>", "why": "<what they said>", "source": "answer:%(task_id)s/<n>"}, <n> the answer that says so or agrees to it. With the request's text alone and no such answer, put it into `questions_open`: whether to end the row.` |
| story.md:59, for "To get the stop back ... stops again." | `To get the stop back, say so in an answer, or in a request and agree when you are asked: on that answer the row ends, and the next story stops again.` |

Run: agreed in the look, or in the final list, the row ends; `pages_check`, `rows`, `host_adapter`, `TestShippedStoryWalk`, `TestStop*` ok. N2's case, story.md: read only.

## The way back, run

Answer "give me back the stop after the plan"; the report's brief shows the row KN-3; `stale` KN-3: the next story stops there, the other lift stays.

## Trail

The diff, 4c0645410, both docs, `stop.go`, parts of `ask.go`, `save.go`, `knowledge.go`.
