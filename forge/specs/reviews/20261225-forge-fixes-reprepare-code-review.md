# Code review: a repeated prepare holds its newest owns per role (t-11089RIL, L-658BVJ)

Commit bad92ac6 against cc1a8328, code gate. Spec: draft H as amended (B1, N1 to N7, go-staticcheck).
**Verdict: fit_with_fixes** (0 blocking, 4 fixes). failure_class: F1 capability (an edge of the dispatch with no row), F2 and F3 spec, F4 capability.

On the real journals no path of a newest header comes out free, and every freed path was dropped by a newer header of the same role.

## Findings

**F1 (not blocking; fix this round; `forge/tests/test_dispatch_paths.py:109`). The order half of E7 has no row, and its mutant survives.**
With `dropped.pop` turned into `dropped.get` at `dispatch.py:392` (no re-insertion), `test_held_owns` stays green: 30 passed. Two tasks
drop the same path, the first takes it back and drops it again: the mutant names the wrong task. Row, to paste after line 109:

```python
    ([BPREP, NARROW, ("t-3", "prepare", {"role": "builder", "owns": ["forge/tools"]}), ("t-3", "prepare", {"role": "builder", "owns": ["z.md"]}), BPREP, NARROW],
     "forge/tools/x.py (new)", [], None, 0, DROPNOTE),  # E7: t-2 dropped it last, so the note names t-2
```

Run in a scratch clone: green on the commit, and the same mutant is killed by this row alone (1 failed, 30 passed).
The other half, `dropped` joining `closed`, is guarded already: line 108 kills that mutant. The branch's added test lines go from 58 to 60, against 72 of code.

**F2 (not blocking; `forge/tools/dispatch.py:392`). The comment claims more than the code does.** It says "the note names the latest dropper".
Input: t2 `x`, t2 `v`, t3 `x`, t3 `z`, t2 `w` (one role). t3 dropped `x` last, yet the note names t2, because t2's later drop of `v` moved
its whole list to the end. The sentence comes from my tier's N4, so the fault is in the spec. The code can stay: the printed note is still
true of t2, and `closed` orders the same way. Comment ->
`# re-inserted: of the tasks that dropped the path, the note names the one whose header was superseded last`

**F3 (not blocking; the Lead's landing commit, not the builder's; `forge/specs/20261126-forge2-light-factory-spec-part9.md:59`, B18 (e)).**
Draft section 6 gives the Lead one clause there about the note. The same line also quotes the old door, which is now false. Two edits:
- `an open task holds the owns of every header since its last accept or reject` -> `an open task holds the owns of the newest header of each role that names any`
- add after the AMENDED (W-282, L-92) text -> `AMENDED (L-658BVJ): a path that a newer header of the same role dropped, while its task is open, never refuses: new prints one line "note: <path> was in an earlier header of <task> (open), ..." without asking for a branch, and goes on with exit 0; this note is printed in place of a closed task's note. A header with no role supersedes nothing and is superseded by nothing.`

**F4 (not blocking; commit message of bad92ac6). The touched invariants are not named.** The diff touches AR-27 and AR-28 (an unknown never
passes: a header with no role, an owns field that is not a list). Both hold. Name them in the accept note or the landing commit; no history rewrite.

## The questions

**(a) Replay.** A copy of the journals: 11692 entries, 0 bad, 2011 tasks with a prepare or a close, 5591 states (one after each such event).

| Check | Result |
|---|---|
| every path of the newest header of each role, asked through the new `held_by` | 7127 asked, 0 not held |
| paths held before and free now | 67 unique (task, path) in 22 tasks |
| of those, not dropped by a same-role newer header, or absent from `dropped` | 0 |
| the new head holds something the old did not | 0 |
| the set of `closed` differs between heads; order of `closed` at the end | 0; equal |
| today's open tasks | 5 on both heads, nothing freed |

Examples: t-11034EEQ `factory/tools/record/fields.go`, t-10498LOQ `factory/tools/free/record.go`, t-9118 `forge/tools/journal.py` (all builder after builder).

**(b)** F1.

**(c) E3.** No role, `""` or `null`, twice: both held, nothing dropped. No role before or after a builder: both held. Non-string: `5` twice
supersedes, `5` and `"5"` count as one role, a list does not crash. An integer role never meets the private key of a role-less line (one is
text, the other an int). A blank `" "` is its own role and supersedes itself; `new` takes `--role` from a closed list, so such a line is not
written by the tool. All 2833 real prepares carry a non-empty text role. No row covers `""`; I do not ask for one, since no door writes it.

**(d) Texts.** Read with the Read tool: the note (`dispatch.py:426-427`) equals N2, and the door clause (`:420`) equals N5, character by
character. `DROPNOTE` and `HELD` in the tests pin both.

**(e) E11.** Not a weakening. The old `JOBS` repeated the same four names that `IDS` held. `IDS` is still a literal in the test, separate from
`CI_ONLY`: a job lost from `CI_ONLY` fails the first assertion, and a job added only there prints `absent from forge/ci-jobs.json` and fails
`"ci-only:" not in out`. The real `ci-jobs.json` has `go-staticcheck` with `local: false`.

**(f) Beyond the spec.** Nothing. The docstring edits are those the draft lists, and one call of `test_token_tools.py` changed, as B1 says.

## Verdict lines

- collect: fit_with_fixes -- F2 (comment); E1 to E5, E7, E8 behave as specified.
- judge_held and held_by: fit -- E6: the note needs no branch; a refusal still wins over any note.
- door text: fit -- E9.
- CI_ONLY: fit -- E11.
- Tests (Q5): fit_with_fixes -- F1. The red-before line is an assertion (`1 == 0`), not an import error. No duplicate row.
- E10, the pinned test: fit -- one call gained `--role critic`; 1 passed.
- Spec fit (Q1): fit -- the error direction holds. Silent points (Q2): fit -- `null` owns is refused as not judged.
- Seams (Q3): fit -- the `closed` note and the head of `held:` are unchanged.
- Q4 class: fit_with_fixes -- F3. `journal.py::prepared_owns` keeps the union by ruling F3 (the spec's fork).
- DUPLICATION AND CONSISTENCY (Q6): fit -- none found: grepped `"owns"` over forge/tools, forge/hooks, forge/board, measure; the only other journal reader in the tools is `prepared_owns`, which answers another question.
- CODE QUALITY (Q7): fit -- `collect` is 28 lines, complexity 16 of 20 (builder's figure); no dead branch, no unread result.
- Hygiene (Q8): fit -- no CR in `dispatch.py`. Ratchet raises (Q9): none in the diff.
- Architecture (Q10): fit_with_fixes -- F4; `collect` has one caller, `held_by`, and it unpacks all three groups.
- VARIETY: fit -- the refusal only narrows; an unknown role is held, never freed, and no person is asked.
- Q11: fit -- the code compares journal data only. One road (Q12): fit -- no language or project reaches the rule; the Go job names in `CI_ONLY` extend an existing table.
- Factory node: n/a -- `factory/` is untouched.
- otherwise: fit -- tried: role absent, null, blank, a number, a list; owns absent, empty, null, text; a dropped path with no branch; a path dropped, retaken and dropped again; a close after a narrowing.

class completeness: walked holder state (open, closed, dropped), role (same, other, absent, non-text), owns (list, empty, not a list), one to three headers, one and two tasks; neighbours: `closed` ordering, the B18 (e) text (F3).

replacement texts: F1, F2, F3 re-read; F1 also run (green on the commit, red on the mutant). not re-read: none.

## Probes (`mutate_once.py`, test `test_held_owns`, control green each time)

1. Named tree, `dropped.pop` -> `dropped.get` at line 392: `outcome: survived` (F1).
2. Named tree, `dropped` left out of the `closed` sum at line 381: `outcome: killed` (rows26, line 108).
3. Scratch clone with the F1 row, mutant 1 again: `outcome: killed` (rows28, the new row).

The named tree was clean before and after, HEAD bad92ac6.

## Trail

Read: the diff whole; the draft and plan review whole; `dispatch.py` 330-450, 555-577, 667-680, 852-881; `test_dispatch_paths.py` 38-127;
`test_dispatch_checks.py` 145-190; part 9 line 59.
Run (scratch `/tmp/claude-0/s/850366463201/scratchpad/t-11089RIL-2/`: `replay.py`, `cmp.py`, `e3.py`, `row.py`):
- `test_held_owns`: 30 passed; `test_dispatch_checks.py -k ci_only`: 2 passed; the pinned token-tools test: 1 passed.
- added lines over origin/main: 72 code, 58 tests, as the builder says.
- `gh api .../actions/runs?head_sha=bad92ac6...`: `total_count` 0. **CI has not run on this commit**, so the ratchets are not judged here; the branch needs a pull request (a draft will do) before the accept.

Not checked: the complexity figures and the `ci.py --local` run, taken from the builder's report.
