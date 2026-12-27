# Review t-11145NVY: the fourth fix round of the writers-protocol ties (L-677NVY)

Reviewed: commit ca685659 on `w/t-11140NVY`, diff 1a9fbfc4..ca685659 (3 files), against J1 to J3 of review t-11144NVY and section 12 of `forge/specs/20261226-writers-protocol-spec-ties.md`. Mechanical layer: `mech-B5.txt`.

## Verdict

- `forge/tools/replay.py`: fit -- J1 is closed; the place of an add names its session
- `forge/tests/test_writers_model.py`: fit -- the row `add-of-one-id` now has one text in both adds and fails when the session check is taken out
- `forge/mechanisms.json`: fit -- one row changed; 835 is right
- section 12 of the spec: fit -- it says what the code does; the residual is worded as J2 asked
- overall: fit -- 0 blocking, 0 fixes

**Can a lost write still be `ok`, other than the named residual? I found no road, and the premise that closes them holds.** It is shown by reading every writer of a place and by an audit of 120 random plays on the real tools.

| finding | state | command and output |
|---|---|---|
| J1 | fixed: `Play.places`, the `add` branch | `replay.py [--off tag] <trace>` on the five traces of the last verdict's table: RED at steps 3, 4, 3, 3, 3, each `root a lost: add ...` |
| J2 | fixed: section 12, "The identity of a write" | read: "two entries of one session that fit the same write (the same text, or take-overs whose words begin alike)" |
| J3 | fixed: the `cost` of the row | `grep -c . forge/tools/replay.py`: `835`; the seconds are not judged (non-goal) |

**premise of section 12: holds.** Every place names the session that made it, and a session writes in one root:

| place | who can make it | why nobody else |
|---|---|---|
| a history entry with no `field` | a take, release, note or take-over of that session | `worklist.py::hist` writes the caller's session. Its other callers with no `field` are `cmd_repeat` and a condition, and no call of a trace reaches them. One call writes one such entry |
| a record, for an add | an add of that session | `number by <session>` comes from `set_number`, called by `give_number` (only `cmd_add`) and by `place` (`--before`, `--after`, which no call passes). A renumbered neighbour gets `number renumber by`; a note with the same words has no `field` |
| a journal line | a prepare, dispatch or reject of that session | the file is named by the session, and the whole line is compared. The template's `seed.jsonl` holds two lines of 25.11.2026, which no call can print |

- the template: its record is made by `s0`, a session refused at load
- the merge driver: it writes no entry of its own. In `merge_appended` the count of an entry is the larger side's (200,000 random merges, 0 others), so a real merge does not double an entry to hide a loss
- a call that wrote and is not counted: only a call that exits 0 is logged. I found no non-zero exit after a completed write in `cmd_add`, `cmd_set`, `journal.py::write` or `dispatch.py new`. A save that fails with the lock out ends in a traceback, which is red
- one root per session: `place_problems` checks it for each call, those inside `together` too, and refuses a session by reference

Other lines:

- `nowait`, `nosession`, `nomark` on the tools of 9721dfb3: RED at steps 3, 4, 7; `ids-nolock` and `notag` `ok` there. `adds-notes`, `crisscross`, `hold-nolock`, `take-note` are RED at `kept` there, as section 12 says
- ten shipped traces on ca685659: `ok`, exit 0; `--joint` exit 0
- beyond the fixes: nothing; the code and test changes equal the last verdict's block (mechanical layer: `equal`), and the third file is the one row
- class completeness: the axis is "who made this place"; all three kinds of place and all eight writing calls walked
- Q1, Q2 fit and silent points: as the spec says; no silent point in the diff
- Q3 seams: untouched
- Q4 class completeness: no sibling left open
- Q5 tests: fit; one row changed, none added; it kills the probe
- Q6 duplication and consistency: none found: `places` is still the only reader of written entries for `kept`
- Q7 code quality: none found: two lines added to one function, which stays under 20 lines
- Q8 hygiene: no package file
- Q9 ratchet raises: none in the diff
- Q10 architecture, VARIETY: no factory axis and no AR-n touched
- Q11: no role judgment moves into code
- Q12 one road: every trace takes the same check; no language or project name
- factory node: not applicable, a forge tool
- otherwise: the case tried is an add on tools that write no session in an entry (9721dfb3). The note's words name the session there, so the add is still judged: `ids-nolock` `ok`
- probe: `mutate_once.py --root` on a clean clone, the session check of an add removed: `outcome: killed` by `add-of-one-id` (`ok` where RED is asked); the file is restored byte for byte. The unmutated file before it: 47 passed

## Findings

None.

## Seam and class notes

- The residual (F42) stands as section 12 names it. It needs a merge driver that doubles an entry, which the present one does not do.
- What `kept` does not judge, by its definition: the fields of a record beside its entries (`state`, `by`). The steps `record` and `entries` do that. This is no change of this round.

## Spot-checks

- **The premise on the real tools.** `prem.py` plays random calls of all eight writing kinds and real merges in two roots. Three sessions stand in each root, among them `s36` and `s49` with one tag, `seed` and `number`. The texts copy the tools' own words, such as `number by s2` and `take-over: one (s1 -> s2)`. After every step it asks that each entry, record and journal line of a session has its own logged write of that session.

| protection out | plays | entry, record and line places checked | place with no write |
|---|---|---|---|
| none | 45 | 1888, 1300, 1117 | 0 |
| tag | 45 | 2250, 913, 1155 | 0 |
| lock | 30 (10 ended early in a traceback) | 744, 469, 609 | 0 |

- Positive control: with one logged write in ten forgotten, the audit failed in 6 of 6 runs, on all three kinds of place.
- Adds that stand are still `ok`: two of one session at once with the lock on, two sessions with one text merged, a note `number by s2` beside the add, outer spaces, all kinds of write merged.
- The 20 lost-write traces of the earlier rounds: RED, 20 of 20. The 11 merged ones: `ok`, 11 of 11.
- With the lock out, two adds or two notes at once: RED, for one session and for two.

replacement texts: none

## Trail

Read: the fix diff (equal to `git diff 1a9fbfc4 ca685659`); review t-11144NVY; `mech-B5.txt`; section 12 of the spec; F42 and F43; `replay.py` from its constants to `replay_all`; in `worklist.py` the numbering functions, `hist` and all its callers, `cmd_add`, `cmd_repeat`, `cmd_set`, `cmd_owner_set`, `save`, `main` and the merge functions; in `journal.py` the lock, `append_bytes`, the id functions and `write`; in `dispatch.py` the end of `new`.

Run, Python from `/root/.forge-venv312/bin`, scratch folder `t-11145NVY-1`:
- `replay.py` of ca685659 on the hand-made traces of review t-11144NVY (folders `t` and `o`), in part with `--off lock` or `--off tag`, and on the ten shipped ones, also with `--tree` of 9721dfb3 (its three tools compared with `git show`: same)
- `pytest forge/tests/test_writers_model.py` on the clone: `47 passed in 8.27s`
- `prem.py`, its control `prem-ctl.py`, and `dbl.py` (the merge count)
- `mutate_once.py`, one run

Limits: the audit is random and bounded, up to 14 steps a play; the reading of the writers is what makes the claim general. No CI run of ca685659 was read. After the runs `/tmp` had no new name; `git status --porcelain` of the builder's tree prints nothing, its head is ca685659.
