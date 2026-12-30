# Plan review: draft H, a repeated prepare holds its newest owns (L-658BVJ)

Critic t-11084RIL, plan gate. Judged on the Lead's rulings (F1 A, F2 A, F3 A).
**Verdict: blocker** (1 blocking: B1). failure_class: spec. The rule itself is right; one premise about the pinned test is false.

## Findings

**B1 (blocks; draft sections 1, 5, 6). "`test_token_tools.py` ... must pass UNCHANGED" cannot hold.** The test's "critic" header is a
builder's. `test_token_tools.py:776` calls `new(tmp_path, ["r.md"], extra=["--task", t9])`, and `new` takes `BASE`, line 218:
`["new", "--role", "builder", ...]`; only the comment says critic. Input builder `a`, then "critic" `r.md` -> under the draft `a` is
dropped, and line 778 fails: `assert (0 == 1)` (run on a prototype).
F1 A stays right: with the step's real role the test passes on the old and the new code, and fails when the role is ignored.
- Section 5, `owns:` -> `forge/tools/dispatch.py`, `forge/tests/test_dispatch_paths.py`, `forge/tests/test_token_tools.py (one call)`.
- Section 5, seams, the other-role case -> `the other-role case is guarded by test_token_tools.py::test_prepare_never_demotes_a_live_task_and_reject_frees_the_area once its critic step says its role: extra=["--task", t9, "--role", "critic"]. No other line of the test changes.`
- Sections 1 and 6, where they name that test -> `pins heads of held: and the not-judged text; one call gains --role critic.`

**N1 (not blocking; fix before the build; sections 2, 3, 4). Two prepares with no role supersede each other.** Input: no-role `a`, no-role
`r` -> `a` is dropped: an unknown reads as free. `journal.py::extra_fields` omits an absent role, so such a line can be written; 0 of
2821 prepare lines lack it today. The drafted rows carry no role either, so they would test only this unknown case.
- Section 2, add -> `A prepare whose role is absent or empty supersedes nothing and is superseded by nothing: its owns are held until the close.`
- Section 2, Shape -> `one dict {task: {key: newest non-empty owns}}, key = the role as text, or a key of its own for a line with no role; the task is entered for every prepare, one with no owns or unreadable owns included (the close clears bad only for an entered task).`
- Section 3, adversarial inputs, "a missing or non-string `role` (`str()`, no crash)" -> `a missing role (supersedes nothing), a non-string role (str(), no crash)`.
- Section 4, first row -> `absent: supersedes nothing, held until a close. A word outside ROLES: its own role.`
- Section 5: `PREP` and `NARROW`, and every other prepare of rows 1 to 5, carry `"role": "builder"`.

**N2 (not blocking; section 2). The note's wording.** After builder `a,b`, builder `b`, critic `r`, the task's newest header is the
critic's, which dropped nothing. The note also names no step. Text ->
`note: <path> was in an earlier header of <t> (open), a newer header of the same role dropped it: w/<t> or its worktree may hold newer bytes than main; look there before you edit it`

**N3 (not blocking; section 1, guard (b)). "both branches keep their bytes in git" is false for uncommitted work**, which the bullet
above it names. -> `(b) committed bytes stay on both branches and the second to land meets the first as a merge; uncommitted bytes stay in the worktree of <t>, which the note names;`

**N4 (not blocking; section 2). Order of `dropped`.** The note names the last match in dict order. A task that drops a path again
must move to the end, as `closed` does. Add -> `dropped[t] is re-inserted last at each drop, so the note names the latest dropper.`

**N5 (not blocking; section 2, F2 clause).** A newest header with no owns narrows nothing, so the clause is false there. ->
`an open task holds the owns of the newest header of each role that names any`

**N6 (not blocking; section 5, rows).** Row 5 misses a mutant: `dropped[t]` overwritten instead of extended loses the first of three
headers silently (run: exit 0, no note). Row 6 repeats the closed trace of rows `V`; row 7 repeats row 3's guard.
- Row 5 -> `[PREP, NARROW, ("t-2", "prepare", {"role": "builder", "owns": ["w.md"]}), REJ]`, ours `forge/tools/x.py (new)`, branch ahead: exit 0, `NOTE`. Guards three headers in a row and `dropped` joining `closed`.
- Row 6 -> `[("t-2", "prepare", {"owns": ["forge/tools"]}), ("t-2", "prepare", {"owns": ["v.md"]})]`, ours `forge/tools/x.py (new)`, no git: exit 1, `held: forge/tools/x.py by t-2 (open)`. Guards N1.
- Row 7: cut (first to go), then row 3.

**N7 (not blocking; the record, not the rule). The "40 minutes" is about 11 in the journal.** The 4 cases last 7 s, 17 s, 20 s and
10 min 40 s from the narrower prepare to the close. The last is real: `run.go` and `next.go`, which t-11058EEQ needed, are held today
from 04:13:53 to 04:24:33 and dropped under the draft. Close L-658BVJ with that number.

replacement texts: B1, N1 to N6 re-read; not re-read: none. Prototyped: B1, N1, rows 1 to 7 and the new row 5.

## Verdict lines

- Section 1, findings: blocker -- B1; N3. `prepared_owns` reading every prepare reproduces (`journal.py:541`, no close filter).
- Section 2, statement: fit_with_fixes -- N1, N2, N4, N5.
- Section 3, edges: fit_with_fixes -- N1; every other row plays as written.
- Section 4, `otherwise:`: fit_with_fixes -- N1. Tried: role absent twice (`a` freed: N1), role absent after builder (both held), owns not a list first or second (refused), then closed (blocks nobody).
- Section 5, node and tests: blocker -- B1; N6. Right file; only row 2 is red today, as the draft says.
- Section 6, readers: fit_with_fixes -- B1's line; the list is complete.
- F1 ruling: right. F2: right, text N5. F3: right; a dropped path passes accept silently, so the note is the only print.
- Guard of a file already written: fit_with_fixes -- the note is enough for a fact line (it reaches the one who would collide, with no git condition, and the closed trace follows); N2, N3.
- Q4 class: fit. Q6 duplication and consistency: fit -- none found: grepped `"owns"` readers in forge/tools, forge/hooks, forge/board, measure; `prepared_owns` answers another question (F3).
- Q10 VARIETY: fit_with_fixes -- N1; no new refusal, no hand-off to a person.
- Q11, Q12: fit -- journal fields only; no language, project or case named. Factory node: n/a.
- Volume: branch not cut, adds 0/0; the plan needs about 14 test lines against about 18 code lines (estimate). It fits with row 7 cut.
- Stale base: `base b5327136 is origin/main: no` (origin/main is 2cb78365); `dispatch.py`, `journal.py` and both test files are identical in the two.

class completeness: walked the holder states (open, closed, dropped), role (same, other, absent), owns (list, empty, not a list), and 1, 2 and 3 headers. Readers of `collect`'s groups: `held_by` alone, then `judge_held`, reached by `clash_of`; none in forge/hooks (positive control: the same grep finds the definitions).

## Inputs played (prototype of `collect`, path `a` unless named)

| Input | Result |
|---|---|
| builder `a,b`; builder `b` | `a` dropped (note), `b` held |
| builder `a`; critic `r` | both held |
| builder `a`; reject; builder `b` | `a` closed (today's note), `b` held |
| owns `"a"`; builder `b` | refused, not judged |
| `a`; `b`; `c` | `a`, `b` dropped, `c` held |
| t-11034EEQ (lines 97, 113), t-11044EEQ (165), t-11046EEQ (236) | every dropped path free with the note; every path of the newest header held |

Nothing came out free that a newest header of its role names. Over all journals: 23 same-role narrowings of an open task, 10 with no
`return` line since the dispatch. Whether those workers
still ran is not established; the draft's residual (section 3) is rightly stated.

probe: none -- a plan gate. The mutants above ran only on scratch copies.

## Trail

Read: the draft; brief H; rulings, line H; `dispatch.py` 1-75, 345-435, 554-562, 1063-1085; `journal.py` 101-129, 539-542, 635-650, 818-823;
`test_dispatch_paths.py` 25-120, 600-634; `test_token_tools.py` 218, 732-780; `logs/retro/01ef0c08-*.md` line 47; `forge/TESTING.md` item 5.
Run in scratchpad/t-11084RIL-1 (`proto.py`, `real.py`, `rows.py`, `t58.py`, `patch.py`):
- pinned test, repository: `2 passed` (with its neighbour); prototype: `FAILED ...never_demotes...`, `E assert (0 == 1)`, line 778.
- with `--role critic`: prototype `1 passed`, base `1 passed`; role ignored: `1 failed`.
- `test_dispatch_paths.py -k held`, prototype, `PREP` with a role: `32 passed`.
- journals: `entries 11636 bad 0`; `prepare 2821`; roles builder 1128, critic 1082, designer 434, scout 177.
Not checked: the complexity of the changed `collect` against `crap_limit` 20; the builder reports it.
