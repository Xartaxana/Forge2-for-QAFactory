other-vendor review | model: gpt-6-luna | reviewed: f59d0afac35b15801d2c27189b7debbe79bf498e | sessions: 1 | parts not read: none
spec: forge/specs/20261227-other-vendor-command-spec.md

## Part whole

blocker — failure class: spec. The core paths and their fixture behavior match the current spec, but exit 5 can lose the answer when its preservation write fails.

Findings

- `forge/tools/other_vendor.py`, `session`: if writing the verdict fails and the filesystem is full or the scratch path becomes unwritable, `kept.write_bytes(block)` also fails. The command exits by an uncaught `OSError`; the answer is lost and no exit-5 report identifies it. Input: adapter returns a valid result, then both verdict write and scratch answer write fail. Smallest fix: preserve the answer through a write path that can report failure without claiming it was kept; ensure the failure is surfaced with the answer available somewhere durable. The existing write-failure test only forces `os.replace` to fail, leaving the scratch write successful.
- Refusal coverage: every listed refusal has a parameterized row in `REFUSALS`, including the later-added root, home, blank value, case-insensitive top-level name, and unlistable top-level cases only partially. **Missing row:** `--scratch` inside `--home` (spec exit 2, line 117); code refuses it in `check_places`, but the test table covers only `--out` inside home. Also missing an explicit row for `--unread` blank (the test covers a bar, while `blank part` covers only `--part`). Exit 3 has rows for dirty and build failure. Exit 4 has adapter failure, invalid JSON, missing result, timeout, and spent-count behavior. Exit 5 has collision and failed atomic replacement cases, subject to the answer-loss finding above.
- `forge/tools/other_vendor.py`, `write_part`: a failed initial write can leave an empty verdict file if the exclusive create succeeds and the later `replace` fails. This matches the latest spec’s explicit rule: next use refuses that malformed first line. No overwrite of an earlier answer occurs in this case.
- No other material spec/code mismatch found. A later-part replacement reads the file after the session and atomically replaces it; this preserves earlier bytes/marks under the specified path.

Trail: read `input/spec-now.md`, `input/diff.txt`, `forge/specs/20261227-other-vendor-command-spec.md`, `forge/tools/other_vendor.py`, and `forge/tests/test_other_vendor.py`. No commands run.

## Marks (the Lead, 27.12.2026; each reread at its source at f59d0afa)

This file is the smoke of the command, not a planned review of one of the three places: it was written by the tool as
`forge/specs/reviews/20261227-other-vendor-command-smoke-other-vendor-review.md` and moved here by hand, so that
calibration row K22 does not count it.

- Finding 1 (the kept answer's write on the exit 5 road is unguarded): `false` as written, `real` in its smaller form.
  `forge/tools/other_vendor.py::session` prints the price line, with `session_files` naming the adapter's session
  file, before `kept.write_bytes(block)`; so the answer is named, not lost. What stays is a traceback in place of
  exit 5 when the scratch folder cannot be written. Known before the smoke: the re-review t-11143VTL, N3, decided it
  this way (no guard, the price line first) and gave the sentence for the skill page on where the answer is looked for.
- Finding 2 (no refusal row for `--scratch` inside `--home`, none for a blank `--unread`): `real`, test rows only.
  `REFUSALS` of `forge/tests/test_other_vendor.py` holds `out in the home`, `blank part` and `unread with a bar`;
  each missing row shares its loop with one of them (`check_places`, `check_words`), so only the flag's own entry in
  the loop's tuple is unguarded. Dropped knowingly in the accept note of t-11134VTL: it came after the last round.
- Finding 3 (an empty verdict file after a first write cut short): `taste`; the review itself says it matches the spec.

