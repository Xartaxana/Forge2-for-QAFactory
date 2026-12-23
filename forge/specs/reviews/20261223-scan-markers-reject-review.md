# Review t-10849IMT: scan readers, conflict markers, the reject mark (t-10843IMT, commit 3bcb90cd)

## Verdicts

- blob reader (`secret_scan.py::blobs`): fit_with_fixes -- reads what the old one read; a short read is refused but untested (F3), nesting (F6)
- commit reader (`secret_scan.py::walk`, `parse_raw`): fit_with_fixes -- same entries on every probe; `--stdin` skips an unreadable commit with exit 0 (F2)
- markers (`landing.py::markers`): fit_with_fixes -- catches the original case; narrow edges and the door text (F5)
- the reject mark (`journal.py::vet_reject`): fit_with_fixes -- "not converging" passes as a mark (F1); the rule text and the refusal differ (F4)
- the /c/ hint (`journal.py::witness`): fit -- one wording note (F7)
- mechanisms.json rows: fit_with_fixes -- stale detector, origin and cost (F8)
- tests: fit_with_fixes -- 1 of 3 mutants killed (F3)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- a second `cat-file --batch` parser, a second marker pattern (F9)
- CODE QUALITY: fit_with_fixes -- F6
- one road / VARIETY: fit -- no language or project name enters; an unknown is exit 2, never green, except F2
- class completeness: axes walked are merge, octopus, root, shallow, delete, submodule both ways, empty, 24 MB, missing blob/tree/commit, odd paths, config, killed git, early close; for markers CRLF, rename, attribute, UTF-16, label; for the mark negation, void, third reject

**fit_with_fixes** -- 0 blocking; F1, F2, F4 before the merge, the rest in the same round.

## Findings

F1 (fix before merge) `journal.py::vet_reject`: the mark is a substring anywhere in the note. `attempt: 2; adds a branch, not converging` is written, so the opposite of the mark opens the gate. Replay of the real journals: 206 repeated non-tooling rejects, 132 with no mark, 61 beginning with one, 13 holding one later; 5 of the 13 say "not converging" (t-10297PGG, t-10304PGG, t-10384LOQ, t-10386LOQ, t-10621LOQ). `converging void: ...` passes too, though COORDINATOR counts it as an ordinary reject. COORDINATOR says the note begins with `converging`. Fix: the note begins with a mark, `converging void` is no mark, the refusal says "begin the note with"; rows for both.

F2 (fix before merge) `secret_scan.py::walk`: `git diff-tree --stdin` given an absent commit prints nothing and exits 0; the old call with the commit as argument exits 128 (both run). I did not reach it end to end: with a missing or corrupt commit `rev-list` refused, or both versions read the commit through the commit-graph and found the secret. In this gate silence must not mean clean. Fix: add `--always` and raise Cannot unless the ids in the output equal `commits`. Measured: with `--always` all 9 commits of the merge probe are named, empty and delete-only ones included.

F3 (fix in the round) tests: two mutants survive.
- `blobs`: `if size < 0 or len(data) != size + 1` cut to `if size < 0`. A git that dies inside a blob would then pass a cut text as clean. Add a row with a short answer.
- `markers`: `returncode not in (0, 1)` made `False`. A failing `git grep` would read green. Add a row expecting exit 2.

F4 (fix before merge; the Lead's file, outside the builder's owns) `forge/COORDINATOR.md`, Escalation and delegation, against `MARK_DOOR`:
- `escalating:` stands in no rule text, only in the refusal. The rule knows the `escalated` event.
- "the third forces it whatever its marks", but the code writes a third or fourth reject marked `converging` (5 such in the journals). Proposed: from the third on only `escalating:` passes. The Lead decides.
- "the mark is read by the Lead: none yet" is now untrue.
- `last round` belongs to the Lead's tier in the rule; the refusal does not say so.
- `forge/calibration.md` row 3 does not know `escalating:`.

F5 (fix in the round) `landing.py::MARKER`:
- a marker with no label (seven signs, then the line end) is green; `( |\r?$)` closes it.
- a file left with only the diff3 base line (seven `|`) is green; the docstring names only `=`.
- a legal quote at column 0 is red as soon as anyone edits or renames the file, and the door says only "resolve the merge". Add: indent a quoted marker.
- L-583NRG asks for the pre-commit gate; the check stands in landing (pre-push through ci.py, and CI). Enough to keep main clean; the closing note should say so.

F6 (fix in the round) `secret_scan.py::blobs`: five nesting levels (with, try, with, for, if), the limit is 3. Move one request and its answer into a helper.

F7 (optional) `journal.py::witness`: the hint states a cause for any red run holding `/c/`, such as `bash -c "cd /c/x && pytest"` with a failing test. Say "if a path is the cause".

F8 (fix in the round) `forge/mechanisms.json`:
- journal.py: the detector reads "none", but calibration check 3 counts exactly these rejects; origin lacks L-584NRG; "528 nonblank lines" is 774.
- landing.py: origin lacks L-583NRG; cost omits the `git diff` and the whole-tree `git grep`.
- secret_scan.py: untouched, still "128 nonblank lines", now 183; its new shape is not named.

F9 (fix in the round, or a node owned by the Lead) duplicates:
- `rule_cuts.py::batch` already parses `cat-file --batch`. It holds everything in memory and turns a missing object into empty bytes, so the gate rightly does not reuse it. Name that reason in `blobs`, or let `rule_cuts` read through `blobs`.
- `worklist.py::parse_store` has its own marker pattern, wider than `MARKER` (no space needed).

## Seam and class notes

- Early stop: `scan` takes the last blob and leaves the generator suspended; on close git exits 0, no process stays.
- A git killed between blobs gives Cannot, but the text is `[Errno 22] Invalid argument` and git's own message is lost. Direction safe.
- `foreign_write.py` and `pre-push` use `ss.git`, `walk`, `scan` with unchanged signatures.

## Spot-checks

- Old (3a32b366) against new on `3bcb90cd~25..3bcb90cd`: 175 commits, 43 merges, 3268 entries. Commits, entries (order too) and findings are identical; 631.9 s against 16.3 s on a loaded machine. Findings were 0 on both sides, so the planted probe below is the positive control.
- A fake key planted only in a merge commit and deleted later: both versions find it, same line. Octopus, submodule to file, a key in the last blob without a newline, a key after 24 MB, a path shaped like a raw diff line: same in both.
- Missing blob, missing tree: both Cannot. Nine hostile config keys: same.
- The original defect replayed: landing on 325cdd65 against its first parent is red, naming `forge/calibration.md` lines 80 and 85.

## Trail

- Read: the diff whole; `secret_scan.py`, `landing.py` whole; `journal.py` load, states, witness, vet_*, judge, write; pre-commit, pre-push in part; `rule_cuts.py::batch`; `worklist.py::parse_store`; COORDINATOR Escalation and delegation; L-583NRG, L-584NRG; calibration 3 by search.
- Tests: the three files of the DoD by `-k`: 106 passed, 279 deselected.
- Probe (`mutate_once.py --root` on a scratch clone at 3bcb90cd, control green each time): `-m` dropped from diff-tree -- killed by `test_scan_range`; short-read check dropped -- survived; grep exit check dropped -- survived. The clone was clean after.
- CI: `gh pr list` shows no PR for w/t-10843IMT, so no ratchet run exists to read; a draft PR is needed.
- Probes and scripts: scratchpad/t-10849IMT-1.
