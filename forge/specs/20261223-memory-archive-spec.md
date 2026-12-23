# The transcript archiver as a forge tool (L-76)

card: L-76. Basis: W-265, W-272 (filter A1), W-277 (a check that the archive holds everything; the code goes under tests), the owner's word of 23.12.2026 in session 5666bce8 (do it now and close the topic).
Input: the working script `C:/QAFactory/memory-archive/tools/archive.py`, its `common.py` and `tests/test_archive.py` (outside git, reviewed on 01.12.2026). They are moved, not redesigned.

## What is built

- R1. `forge/tools/archive.py`: the script of today with the same behaviour and the same manifest format and keys, so the archive of 10,078 files goes on without a re-pack. A run archives what is new or changed; `--check` re-verifies and writes
  nothing; `--check --coverage` also fails while a source is not archived. Exit codes as today.
- R2. The archive folder is found as `memory.py` finds it (`--memory`, `FORGE_MEMORY`, the default beside the main checkout, refused inside a git work tree): call its function, no copy. The same for `lp` and other helpers that already exist.
  The Claude config folder comes from `band.config_base`. The desktop app's records are found by a pattern over `AppData/Local/Claude-Data/*/claude-code-sessions`, not by a fixed app id; with several matches all are read, and the manifest keys of today's
  files stay as they are. No machine name, user name or app id stands in the code.
- R3. One run at a time (`journal.take_lock`, no wait): a second run says so and exits 0.
- R4. `--auto`: does nothing when the last finished automatic run is younger than 20 hours or the archive folder does not exist; else archives, then writes `last-run.json` in the archive folder (time, archived, failed, unreadable). Writes it on a failure too,
  with the reason. Prints nothing to a console nobody reads.
- R5. `forge/hooks/session_start.py` starts `archive.py --auto` detached, with low priority, no window, and never waits for it: the start of a session gets no slower (over 0.1 s is a defect) and never fails because of it. A machine with no archive
  folder (a cloud session, CI) starts nothing and prints nothing. The hook runs it only in the main checkout's session, not in tests with a made-up root.
- R6. The start print shows one line only when something is wrong: the last run failed on a file, or no run has finished for 3 days: `archive: ...` with the command to run. All well: no line.
- R7. The check of W-277: a row in `forge/calibration.md` in the weekly reading: `python -B forge/tools/archive.py --check --coverage` after a run; and in `.claude/skills/session-handoff/SKILL.md` one line in point 5 or 7: a plain run before the
  close, so the last session is in the archive.
- R8. A row in `forge/mechanisms.json`, tests in `forge/tests/test_archive.py` taken over from the old tests (no real home is read), and rows for R2 to R6.

## Edges

- E1. A source still being written by its host: archived as it is now, the next run takes the longer one; no failure.
- E2. A run killed in the middle: the next run goes on (today's behaviour, its tests are kept).
- E3. A source file or folder another program holds: named, the run goes on, exit 1, `last-run.json` says it.
- E4. A run of `memory.py` at the same time reads the manifest: a half-written last line does not break it (it is so today: check).
- E5. Two sessions start at the same moment: one archiver runs.
- E6. The hook's process must outlive the session on Windows and must not hold the hook's stdout (a held pipe makes the host wait).

## Not built

Vectors, the index, `ask.py`, `recall.py`, a scheduler of the operating system, a copy anywhere outside this machine. The old scripts in the archive folder are not touched by the builder.

## Corrections after the review (F2 to F5)

- R4: every finished archiving run, by hand or `--auto`, writes `last-run.json`; the 20 hours count from it.
- R6: with no record the line is printed only when a run was ever started (`archive.lock` exists). A store the archive holds whose folder is missing is a problem too, named in the record, in the line and red under `--coverage`.
- A key that stands in two app folders: the newer file is archived, the other is named and red under `--coverage`.
