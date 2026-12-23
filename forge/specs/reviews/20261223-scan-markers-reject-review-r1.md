# Re-review t-10851IMT: fix round of t-10849IMT (1e0c93cb..c3ca4348)

## F1-F9

- F1: fixed: `journal.py::vet_reject` -- the note must begin with the mark; `converging void` is no mark; rows for both.
- F2: fixed: `secret_scan.py::walk` -- `--always`, then Cannot unless the named ids equal the asked ones.
- F3: fixed: `test_hooks.py::test_scan_one_process_for_odd_blobs`, `test_landing.py::test_conflict_marker_in_a_changed_file_is_red`.
- F4: fixed in part: `escalating:` stands in the rule, the third-reject ruling is in code and door, the tool line is true, the door names the Lead's tier. Not fixed: `forge/calibration.md` row 3, no reason given (N2); the rule's wording is unclear (N1).
- F5: fixed: `landing.py::MARKER`, docstring and door.
- F6: fixed: `secret_scan.py::blob_answer`; `blobs` nests three levels.
- F7: fixed: `journal.py::witness`, "if a path is the cause".
- F8: fixed: three rows of `forge/mechanisms.json`; 192 and 781 nonblank lines recounted and equal.
- F9: fixed in part: `blobs` says why `rule_cuts.py::batch` is not used. Not fixed: `worklist.py::parse_store`, no reason given (N3).

## Findings on the fix diff (none blocks; fix in this round)

N1 `forge/COORDINATOR.md:59`: "the third forces it whatever its marks (`escalating:`)" reads as if `escalating:` were one of the marks that do not help. In the code it is the only one that passes. Proposed: "the third forces it, and its note begins with `escalating:`".

N2 `forge/calibration.md:9`: row 3 does not say that an `escalating:` reject with no later `escalated` line is a violation. The tool takes any number of them, so this reading is the only catcher. This branch's copy still holds the conflict markers (lines 80, 85); origin/main's does not. Merge main first.

N3 `forge/tools/landing.py:29`: name in the docstring why `worklist.py::parse_store` keeps its own pattern (in a JSON store a `=` line is never legal).

## Edges

- Third and later rejects: `converging` and `last round` refused, `escalating:` passes; `accept` or `escalated` resets the count. Replay of the real journals: 5 third-or-later rejects began with a closed mark (t-2122, t-9121, t-10321PGG, t-10322PGG, t-10444LOQ) and would now be refused, as ruled.
- Direction of error: a missing, extra or cut id gives Cannot (exit 2); an empty range starts no diff-tree and equals the old answer; a short blob gives Cannot. No new branch turns an unknown green.
- Seven `|` at column 0: none in the tracked text files, none in history (`git log --all -G`). Controls: the same grep finds calibration.md's `<` and `>` lines and three planted `|` lines; `-G` with `<` finds commits. Only a table row of six empty cells without spaces would be a false red; the door says to indent.

## Other verdict lines

- Tests: fit -- 3 of 3 mutants killed; a row per new behaviour; no new file.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N3.
- CODE QUALITY: fit -- none found: every changed function read.
- One road / VARIETY: fit -- no language or project name enters.
- class completeness: merge, empty, root, delete, replace refs, notes, nine config keys; mark case, space, negation, void, third, fourth.

## Trail

- Old against new `walk` on `3a32b366~4..c3ca4348`: 19 commits, 4 merges, 222 entries; commits, entries, order and findings identical (3.7 s against 0.5 s). A scratch repository with those config keys: identical.
- Tests: hooks `-k scan` 9 passed; landing 7 passed; journal `-k "second_reject or cmd_path"` 18 passed.
- Probe: `mutate_once.py --root` on a scratch clone at c3ca4348, clean after: short-read check, named-ids check, grep exit check -- killed, killed, killed.
- CI: `gh pr list` shows no PR for this branch; the ratchets need a draft PR.

**fit_with_fixes** -- 0 blocking; N1, N2, N3 in this round.
