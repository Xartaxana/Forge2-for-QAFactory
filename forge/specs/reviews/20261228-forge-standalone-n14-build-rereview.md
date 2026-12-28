# Re-review of N14's fixes (t-11358ZSB, critic)

Reviewed: c1de4af6b..feacfa319, 9 files.

n14-fixes (ade393ef3): fit_with_fixes -- each fix does what its finding asked; R1, R2
general-tests (feacfa319): fit_with_fixes -- no row lost; R3, R4, R5
failure_class: none (no blocker)

## Findings

Blocking: none. The patch, run, holds R1 to R4: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11358ZSB-1/fixes.patch` (on feacfa319).

**R1. `forge/tools/words.py::cited_ids`: `promote --cited` still ships the dead record.** A skill cites `W-1`, superseded by `W-2`, both the project's. `check` now says `cite the newer record W-2`; `promote --cited` answers `promoted 1: W-1`, and `check` is then green with the dead citation (F3's harm). Latent: of 183 citations at the head none is superseded. The patch names such a record and does not move it. Left: `closure` moves the old record with a promoted newer one, so a page citing both ends green.

**R2. `forge/tools/words.py::held_back`: no test row for the new door.** The mutant that always gives the old door survives. The patch widens `test_a_general_file_citing_a_project_record`; red on the head.

**R3. `forge/tests/test_token_tools.py`, comment above `test_dispatch_new_carry`:** it still describes the rows that left (`by calling carry.py rows`).

**R4. `forge/tests/fixtures/codex_stand.py` ships, and only the project's tests use it** (`test_home.py`, `test_codex_arm.py`); it runs the project's `codex_arm`. The patch adds it to `project_files`.

**R5. Volume, TESTING item 5.** The branch adds 94 test lines against 67 of code. 48 are the rows moved into `test_carry.py`; without them 46. Weakest row: `test_new_names_the_card_refusal_beside_the_others`; its cut does not close the gap. Proposed: no cut; Lead decides.

## Edges, each run

- **Note instead of red**: a release tree with one card. `B97 L-9 plan 9.9` in `COORDINATOR.md`: one note, no red. An own skill not in `project_files`: a note naming the page and the door, its line reference still red; named there, `B99` and `L-9` are red. `B98` in `forge/project/ROLES.md`: red.
- **Relative path**: `forge/COORDINATOR.md`, `./forge/`, `../forge/`, `\`, `//`: read. Bare `COORDINATOR.md`, `forge/./`: one spare reminder, harmless. `project//`, `n9-coordinator.md`: not read, right.
- **Superseded chain** 1, 2, 3, all the project's: the door leads to 2, then 3. 2 shipped, 1 left behind: red already.
- **Rows moved**: 4 + 2 + 1, same input and expectation. `typed by hand` stayed without its ledger; the form is judged first.
- **Import**: 227 tests collected from `test_carry.py`, all its own; no duplicate id with `test_token_tools.py`.
- **`--tree` on older checkouts** (f8809cc86, 60961c0cf, d04c1fa78, 0b96e2720, de46f0c55), two traces: same verdicts as before the fix. A later schema with a new required key: `not judged`, exit 2.
- **Release tree**: carry, refusal and writers rows, 62 passed.

## Verdict lines

- Q1 fit. Q2 fit. Q3 seams: fit.
- Q4 class completeness: fit_with_fixes -- R1, R4. Axis 1 walked by a syntax-tree search: no general test imports a project module; `dispatch.py` alone calls one (`carry`), behind `carry_ledgers`.
- Q5 tests: fit_with_fixes -- R2, R3, R5.
- Q6 DUPLICATION AND CONSISTENCY: none found: `start_project.py::ROWS_FILE` is near `replay.py::ROWS`, but `--tree` drives older trees that lack it.
- Q7 CODE QUALITY: none found; `size`, `vulture` 0 with the patch.
- Q8 n/a. Q9: no raise. Q10: AR-20, AR-27 named; VARIETY: no stage stops. Q11 fit. Q12 one road: fit.
- Factory: n/a.
- otherwise: an unnamed page, a chain, a later schema (above).

replacement texts: R1 to R4 re-read and run; not re-read: none. Inputs: live, superseded, chained, absent record.

## Probes

`mutate_once.py`, clean clone, control 211 passed:
- `words.py::held_back`, newer door never given: `outcome: survived` (R2)
- `refs.py::scan_findings`, only card ids dropped: `outcome: killed` (test_refs_states)

## Trail

With the patch: `test_words`, `test_project_tools` 211 passed; `project`, `words`, `refs`, `ties --home`, `ci check` 0.
Not run: the full set, the Actions run.
