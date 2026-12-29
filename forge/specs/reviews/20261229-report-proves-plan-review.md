# Plan review: a report proves its conclusions (t-11612CWD)

T: blocker -- fixes 1-4; texts below. failure_class: spec
C: fit_with_fixes -- fix 9
quotes of today: fit -- all 12 found once each (script)

## Findings

Blocking:

1. `report.md` sample (every report writer): 2 lines, but its table also calls the second cancel, two tabs, 24:01 and 23:59 clean; it teaches an incomplete list. -> heading "-- 5", "A member or an admin cancels...", and between the two lines:
```
- A second cancel, again or from another tab, changes nothing (requirement 1) -- evidence/cancel-two-tabs.png
- A cancel 24:01 before the slot is accepted (requirement 2) -- api test "cancel at 24:01"
- A cancel 23:59 before the slot is refused (requirement 2) -- api test "cancel at 23:59"
```
2. 90 passes: the story's reporter is not told the requirements file is this list; it can stand twice. -> `story_report`, end of step 2: "The requirements file is the page's list of what was checked and passed: the report names it and does not copy it." Page: "here or, when long, in a file this report names".
3. `free_execute`: "a row names each" allows one row for all and asks no source, which the last stage needs. -> "Where you tested a product, each expected behaviour you checked, passed ones too, has a row of its own, and its `result` names the source that asks for it."
   `free_final`: "write autotests" has `tests_product` false and loses today's few lines. -> "What was checked and passed is listed as that page says; where the request tests no product, a few lines say what was checked and works, each with its source, and a one-line question needs none. What nobody looked at is never among it."
4. Bug example: "no lower limit" does not explain its own manifestation `abc`; "a second stand" has no evidence; `red-analysis.md` calls this cause "no input check on the field". -> "Cause: the guests field has no input check, in the form or in the service: the request holds 0 and is saved (evidence/e-12); -1 and abc are saved too (the red run of the test). Where in the code: not established: the code was not given."

Not blocking, before the build:

5. Cause: red-analysis also has "marked not verified"; without it a guess is passed as shown, or dropped. -> "the cause in words, each statement with what confirms it (a named run, a place in the code) or marked not verified, or `not established: <why>` with the readings tried;"
6. "`1 of 1` is enough" implies an unstated minimum: it can go. A copied count passes. -> "Say how many times you tried this bug from its start, by hand or by its test, and how many showed it, counted from its own kept runs and looks: `3 of 3`, `2 of 20`; with none, `not tried: <why>`."
7. Bug self-check asks more than the page. -> after "how many tries showed it" add "or why none was made"; after "shows the fault" add ", or why there is none".
8. Smaller:
   - "where the work is reported": a story's tester writes no report -> "in your account of the work (on a flow, the story record)".
   - "one with neither is not proven" -> "one with neither, or whose file is missing or empty, is left off and named as not proven".
   - `story_report`, "as only read" -> "not counted as seen".
   - "A later sentence joins it": a note, not page text.
   - Can go: "A picture that cannot be masked..."; `test-data.md` covers pictures.
9. C: a pass whose line is `-` today has no stated print -> only "shown by: <file>". The record checks a file only when written: add the edge "deleted later: the path prints".

## Questions

- Q1, Q2: 1-9. Q6: 2. Q10, VARIETY: no block or silent default. Q12: one road.
- class completeness: pages, briefs, examples, self-checks; left: the Outcome of `bug.md` lacks tries and cause.
- project differs, free agent, harness: answered; "no worse" needs fix 3.
- otherwise: tried an autotest request (3), a strict template (8).
- F1, F2: break nothing. volume: 10 test to 15 code lines, estimates.
- replacement texts: 1-9 re-read; not re-read: none
- probe: none -- plan gate

Trail: given files (FACTORY.md by search), `red-analysis.md`, `trace.go`, `fields.go`, `gates.go`.
