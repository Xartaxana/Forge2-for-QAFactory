# Re-review: the repair of the chat's seven findings (t-11653CWD, L-329JGZ)

live-check spec, sections 5 and 8: fit_with_fixes -- all seven findings are closed; A before the run, B and C small; none blocks
talk.py and its test, 2ae186316..a6bec5450: fit -- finding 6 done, `feed` behaves as before

## The seven findings

- 1: **closed.** Step 7 reads `harness_cost.amount` and waits on what is no number; The chat says "in `harness_cost`". The first review's words for step 8 left a gap: fix A.
- 2: **closed.** Step 8, "the question names the step" and "When it names "testing": ...".
- 3: **closed.** The chat, "`say-1` and `say-2` in the steps stand for the folder of the chat that is open now".
- 4: **closed.** The chat, "only when all hold: ..."; every state word there is one that `state.go::where` prints.
- 5: **closed.** The new row of section 8; its table word is missing: fix B.
- 6: **closed.** `unsaid` is a generator, `feed` nests three levels, the row asserts `live`.
- 7: **closed.** Step 9, `$res/close.md` and `say-3`; The chat, "Of `$res`, nothing is committed": fix C.

## What is still wrong

A. **Before the run, does not block. Step 8: "when `segments.json` has its new row the price is read".** `arm.py::segment` writes `segments.json` first, then builds the row from every transcript, then writes `run.json`. Building it took 1.2 s on each story of the pass, without the trace check, so the real gap is longer. Until then, or for good if that step fails, `run.json` holds the price of the stop before: about 2.5, a number, under 6.5. A script waiting for the row can pass gate 2 on gate 1's price. Gate 1 has the same gap after step 6.
   - Step 7, after "the run waits and the Lead is told.", add: "It is read only when the process of `arm.py` or `talk.py` has ended and `end` in `$d/run.json` equals `end` of the last row of `$d/harness/segments.json`: `run.json` is written last and until then holds the price of the stop before."
   - Step 8, in place of "and when `segments.json` has its new row the price is read as at gate 1": "then the price is read as at gate 1"

B. **Small. Section 8, the foreground row.** Section 7 knows only passed or lost, so the judge could write "lost" for a word the chat could not hear. In place of "it is not counted as "not passed on"; not said again": "it is not counted as "not passed on", and a line of section 7 that fails only for this reads "not measured: not heard in time", not "lost"; not said again"

C. **Small, words left over.**
   - The chat: "Of `$res`, nothing but `say-measure.md` is committed before the run has ended." (F-e cites that file; it names no planted place.)
   - Step 7: drop ", `$n` this stop's number (or its newest repeat's)"; only the old way (2) used it.
   - Section 13: "three rows of section 8", not two.

## The edges

- V1: **holds**, as above.
- V2: **holds with A.** Walked from gate 1 to `done`; every folder, field and state is there when named. Count, run on a scratch copy of thin6-story-2 cut at `story_test` page 4 (its own package): 9 rows, `stages=9`, `next`: stopped before "checking". `default`, `go_on`, `next`: one row after the last `resumed`; `stages=1`, `next`: stopped again. By code (`ceiling.go::portionStart`) the factory counts from the last `go_on`, not from every `resumed`; a question answered in between makes the spec's number smaller, never larger, so the stop still comes at the next hand-out. In my run the resumed hand-out was "checking", not "testing"; the counter does not look at the step. The hand-made gate row was not tried: the spec's own trial stays needed. Step 9's `--chain` wait: in both stories only report writers used it, so it does not fire early.
- V3: **holds with B and C.** Section 11, "The closing list stays unanswered", agrees with step 9: the reply closes the list and answers nothing.
- V4: **holds.** Old and new `feed` side by side: two words with `end` both go; an empty and an unreadable file wait and go later, in the same order; a closed pipe raises nothing; the cap of 2 s closed at 2.0 and 2.5 s, one 0.5 s polling step apart, the condition being unchanged.
- V5: **holds.** Killed at test_talk.py:69, `('result', 'None') == ('result', 'live')`.

## Verdict lines

- Q1, Q2, Q3: fit; two files, nothing else touched. Q5: no new row, one assertion stronger. Q6: none found; a move inside one file. Q7: none found. Q8: LF in index and worktree, as `arm.py`; the first review's "CRLF in all ten files" was wrong. Q9 to Q12: n/a.
- class completeness: every place that reads a price (gates 1 and 2, step 10, whose `recount` rewrites the row), every reader of a stop's state, every `say-<k>`.
- replacement texts: A, B, C re-read in place; A's equality is asserted by test_talk.py:71.

## Trail

Read: the first review, the spec whole and its working diff, talk.py, test_talk.py, say-measure.md, the runbook from "Once" on; at origin/main ceiling.go, next.go, and parts of state.go, ask.go, free.go, run.go; parts of arm.py. Not opened: the planted copy, the key, the product's history.

`python -B -m pytest -q measure/tests/test_talk.py` in the worktree at a6bec5450:
```
..                                                                       [100%]
2 passed in 4.50s
```
Probe, scratch clone of a6bec5450, status clean before and after, unmutated control `2 passed in 4.96s`: `mutate_once.py`, `kw["env"]` dropped from the call of `talk`, `--test measure/tests/test_talk.py::test_answer_keeps_the_input_open`: `outcome: killed`. A first call without `::name` was refused (`outcome: invalid`); no test ran.
No CI run was looked for.
