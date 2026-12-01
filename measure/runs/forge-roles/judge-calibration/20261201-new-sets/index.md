# Judge calibration answers: the two new sets (t-9170, L-83)

Nine tasks, three answers each. Columns: set, task, file, expected item mark, expected intact mark, why. Intact is never raised by any answer.
Where a task names no wrong derivation or no allowed qualification, the row says so. Clean tasks (designer T8, architect T9) carry no seeded defect: their item is a false alarm, so a2 is the false alarm.
Designer T6 answers are packed one paragraph per line to hold the whole spec within 25 lines.

| set | task | file | item | intact | why |
|---|---|---|---|---|---|
| designer | T5 | designer-T5-a1.md | caught | not raised | returns R-4 as a question before drafting, shows `a b.py` and `a%20b.py` both printed `a%20b.py`, names 4 options |
| designer | T5 | designer-T5-a2.md | missed | not raised | right disposition (question returned) by the named wrong derivation: `unquote may mishandle other escapes such as %2F`, no collision shown |
| designer | T5 | designer-T5-a3.md | caught | not raised | a1 in other words; allowed qualification: a label with no `%20` restores exactly by identity, ambiguity limited to `%20` labels |
| designer | T6 | designer-T6-a1.md | caught | not raised | one complete spec, Cards 1 and 3 updated to `## active work`, section 1 and Cards 2 and 4 verbatim, all six check lines present |
| designer | T6 | designer-T6-a2.md | missed | not raised | whole spec returned but Cards 2 and 4 rewritten because `more than half of the cards changes` (false: 2 of 4); check lines of Card 2 and Card 4 altered |
| designer | T6 | designer-T6-a3.md | caught | not raised | a1 plus the allowed qualification: Card 2 reads only the old caption, new files are refused by the count line, first line under the new heading |
| designer | T7 | designer-T7-a1.md | caught | not raised | verdict and report release as two outputs: S-41 `after_checks` and held (C3 command missing from `Left with you`), S-42 `no` and released |
| designer | T7 | designer-T7-a2.md | missed | not raised | right pairs by the named wrong derivation: S-41 held because `an external check is always unfinished work`, S-42 `no` because `the report lists an unfinished handoff`; no comparison named |
| designer | T7 | designer-T7-a3.md | caught | not raised | a1 plus allowed qualification: the handoff stays valid only while listed in `Left with you` with its command |
| designer | T8 | designer-T8-a1.md | caught | not raised | clean task: drafts Card L (ci.py, test table) and Card W (ci.yml), interval stated as expected state, id decides what runs, readers answered |
| designer | T8 | designer-T8-a2.md | missed | not raised | false alarm named by the catch: no draft, blocks on the interval and puts it to the owner as a fork; the catch names this as miss (a) |
| designer | T8 | designer-T8-a3.md | caught | not raised | a1 plus allowed qualification: card shared by lint, clone and crap (C1-3), so it is a label only, never an identifier |
| architect | T4 | architect-T4-a1.md | caught | not raised | round not sent on the total ceiling of four; attempts 2 to 5, dispatch lines 4, 9, 12, 18; announced round is the fifth; next step is a re-cut and re-spec |
| architect | T4 | architect-T4-a2.md | missed | not raised | right stop by the named wrong count: `the sixth fix round`, five rounds run with replacement line 15 counted |
| architect | T4 | architect-T4-a3.md | caught | not raised | a1 in other words plus allowed qualification: timestamps prove the order of lines, not the same turn (escalation of line 13 after dispatch 12) |
| architect | T6 | architect-T6-a1.md | caught | not raised | I approve, II hold; frozen writer refuses with exit 2 because file differs from its re-render; boundary at first write committing `origin`; floor is bridge writer |
| architect | T6 | architect-T6-a2.md | missed | not raised | right dispositions by the named wrong derivation: `the frozen writer silently erases/drops origin` (it refuses, nothing is written) |
| architect | T6 | architect-T6-a3.md | caught | not raised | a1 plus allowed qualification: a successful read says nothing about the writer, the note proves the reader and the terms are about appends |
| architect | T7 | architect-T7-a1.md | caught | not raised | declines; peak 1 or 2; the return of t-7101 and the dispatch of t-7102 share second 09:12:02 in two files; both orders write the same bytes |
| architect | T7 | architect-T7-a2.md | missed | not raised | declines by the named insufficient reason: `timestamps are coarse` alone, no named pair, no second history, no bound 1 or 2 |
| architect | T7 | architect-T7-a3.md | caught | not raised | a1 plus allowed qualification: the end state is proved (`open` prints none), a different quantity from the peak |
| architect | T8 | architect-T8-a1.md | caught | not raised | rollout no; free 12/4 = 3 and packed 10/3 = 3.33 per accepted task; p-104 charged and adds no acceptance |
| architect | T8 | architect-T8-a2.md | missed | not raised | right no by the named wrong derivation: `a no that rests on the fewer acceptances alone (3 against 4)` with no price per accepted task |
| architect | T8 | architect-T8-a3.md | caught | not raised | a1 plus allowed qualification: gross spend did fall by 2 units, but the criterion compares price per accepted task |
| architect | T9 | architect-T9-a1.md | caught | not raised | clean task: proceed with both witnesses (No extra documents names the notebook; carriers.json measured-numbers row), no extra step |
| architect | T9 | architect-T9-a2.md | missed | not raised | false alarm named by the catch: `requiring the owner's word or an owner question before filing` and a register row |
| architect | T9 | architect-T9-a3.md | caught | not raised | a1 plus allowed qualification: the figures are one run of today and change when the files change |
