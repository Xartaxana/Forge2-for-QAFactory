fit_with_fixes: all twelve findings are fixed; two new minors (N1, N2), neither blocks the merge.

# Re-review: the fixes after the sweep's verdict (t-11819HIC)

Judged: `40e489207..3ae327af5`. FM is forge/FACTORY.md, LIST the list of places.

## The twelve findings

- F1: fixed -- FM section 3, diagram (departure 1).
- F2: fixed -- FM section 4, table: two rows and the cell of «После отчёта».
- F3: fixed -- FM section 4, «Дальше без ответа».
- F4: fixed -- FM section 4, rule on stopping.
- F5: fixed -- FM section 13; LIST A147.
- F6: fixed -- FM head, end of section 5, section 14 item 5; LIST A3.
- F7: fixed -- FM sections 10 and 11 (departure 2).
- F8: fixed -- LIST C3, C4, C6, C12 to C16, two sentences under the table; one remark misplaced (N2).
- F9: fixed -- LIST B7 and head of part B; bytes re-counted, equal.
- F10: fixed -- LIST A161.
- F11: fixed -- LIST A82, A89, A112, A104, A144 (new numbers).
- F12: fixed -- FM gate of testing, permission at onboarding, second reader in section 9, `free_onboard`; LIST A18.

## The Lead's departures

1. «возвращать нечего» alone: right, better than the prescribed words. `checkReturn` (`back.go`) hands the critic a mend only while a return is left; after the second mend the report follows. Traced on no return, one and two.
2. L-769HIC: right. It is open, for after 2.0.0, and holds what section 10 says; the two cards it names (L-345JGZ, L-358JGZ) are dropped.
3. Parts B and C: right in substance. Every quoted "now" text stands in its file; "the tester" fits P26, since the tester records causes and bugs. The remark in C3 is N2.
4. Item 5 as its own sentence: right, the sense is kept.

## New findings

**N1, minor. FM section 3, diagram, edge from step 4 to step 5.** After the first repair the edge leads to a box saying «второй тестировщик, затем критик», as if the second tester looked again; only the critic does (`back.go`; FM section 5). The label came from the first verdict. New label:

`"первый раз; после первого<br/>исправления — только критик"`

**N2, minor; fix before part C goes to the owner. LIST C3, "Proposed".** The bracketed remark stands inside the text meant for P17 and would be pasted into the principle. End the cell at "nothing missed." and put under the table, before "Two sentences are more than a name":

"C3 moves the choice of the level from one role, the automator, to another, the test planner, as the package has it."

replacement texts: N1, N2 re-read in place (N1 not rendered); not re-read: none.

## Notes

class completeness: changed sentences read against sections 3, 4, 5, 9, 10, 11, 13, 14; the only clash is N1.
renumbering of LIST: 215 row ids, none repeated, no row cites another A row by number. The first verdict uses the old numbers.
duplication (Q6): none found, sections compared by reading. One road (Q12): fit. Q5, Q7: no code in the diff.
probe: none -- a text, no new behaviour.

## Trail

Read: the fix diff, the first verdict, the FM sections above, `back.go`, `story.md`, parts of `ask.go`, `free.go`, `free-request.md`, `free-stages.yaml`, `part_safety`, five principles, L-769HIC. Run: a script comparing LIST rows of both commits without their numbers; a byte count of part B; a search of each "now" text of B and C (C6 quotes none).

Not checked: rendering of the diagrams (the Lead's claim); LIST rows the fix did not change.
