verdict: fit_with_fixes

Task t-10893VHO, reviewed head 0f953b62 (base 84f303d6). Six fixes, none blocks; all belong to this round. Together they are one tested patch of 15 added and 9 removed lines: `C:/Users/i_mas/AppData/Local/Temp/claude/s/998340379155/scratchpad/t-10893VHO-1/fixes.patch` (`git apply` in the worktree).

- fit to the spec: fit_with_fixes -- F1, F2, F3, F5
- accept and return unchanged (exit code, journal line, time): fit_with_fixes -- both calls are guarded, accept prints before the lock, return after the line is written; time only F4
- false accusation on an honest trail: fit -- 5 of 310 local dispatches flagged, the same 7 names the plan review knew; none new
- tests: fit_with_fixes -- F6, three mutants survived
- DUPLICATION AND CONSISTENCY: none found: grepped `def (base|strings|basename|section|names)(` over forge/tools and forge/hooks, only trail.py answers; the transcript reader, path finder and patterns are reused
- CODE QUALITY: fit -- no function over 60 lines or 3 nesting levels, no dead branch
- one road: fit -- no language, project or case branch; the extensions are one list from the spec
- factory node: n/a, forge tool only; nothing under factory/
- VARIETY: fit -- an unknown prints `trail_unchecked` and stops nothing
- architecture: AR-13 (one transcript road) is kept through `band.transcripts` and `retro.transcript_rows`; trail.py names it, the commit message does not
- ratchets: no ceiling raised, `size_ratchet.py` exits 0
- class completeness: axes walked: line start against name start, emphasis over one name or several, newline and space runs, cut bytes, other transcript readers, roles, repeated rounds

## Findings

**F1. fix before merge. forge/tools/trail.py:14, HEAD: a trail item that begins with `trail.py` is taken for the section's start.** `trail\b` matches `- trail.py lines 1-163`, and the last match wins. Input `## Trail / - ghost.py read / - trail.py lines 1-163 / - x.md`: the section starts at the third line and the invented `ghost.py` is never judged. Every review of this module is exposed.
Fix: `HEAD = re.compile(MARKS + r"trail\b(?![./\\-]\w)", re.I)`.

**F2. fix before merge. forge/tools/trail.py:102, names: bold over more than one name lets the first one through.** `**ghost.py, x.md**` and `**ghost.py:12**` keep the leading `**`, so `ghost.py` is skipped as a pattern. No real trail here has the form yet.
Fix: `if stars and (part.startswith("*" * stars, m.end()) or stars == 2 and token[2:3] not in ("/", "\\", ".")):`. `**/x.py`, `*.py` and `*_t.py` stay patterns.

**F3. fix before merge. forge/tools/trail.py:16, REPORT: `\s` crosses the line end.** A final message with `report:` alone on a line, then `Trail: read a.md`, gives the path `Trail: read a.md` and the answer `report file not readable`; its real trail is not judged. The spec says "the `.md` path of the `report: <path>` line".
Fix: `r"^[ \t#*>`-]*report:[ \t*`\"'<]*([^\s*`\"'<][^\n]*?\.md)(?![\w/\\]|\.\w)"`.

**F4. fix before merge. forge/tools/trail.py:16-17: two patterns take quadratic time.** 20,000 newlines in a final message cost REPORT 1.5 s, 20,000 spaces after `report:` 1.3 s, a run of 20,000 dashes in a Trail costs NAME 0.35 s (5,000: 0.02 s). A guard catches exceptions, not time. Real cost today is small: the slowest of the local dispatches took 0.23 s.
Fix: F3's pattern, and `(?<![\w./\\*-])` in front of NAME. With both, 20,000 newlines plus 20,000 spaces plus 200,000 dashes take under 0.01 s.

**F5. fix before merge. forge/tools/retro.py:185: the builder's snag is right.** A line cut inside a multibyte character followed by a good line raises UnicodeDecodeError out of `transcript_rows`; the docstring and the spec say it is skipped.
Fix: `open(path, encoding="utf-8", errors="replace")`. Right for all readers of the function (`bash_results`, `store_refusals`, `evidence_reads`, `role_messages`, `session_counts_tx`, trail.py): the cut line then fails `json.loads` and is skipped, a whole line with a bad byte keeps its counts, and a retro no longer dies on it. On the cut sample: raises now, 2 good rows after the fix.
`band.py` has no such defect: `scan` reads bytes, and `read_line` catches the decode error as a ValueError and counts the line in `bad` (measured: bad 1, no raise). `forge/hooks/budget.py` opens in bytes or with `errors="replace"`.
The test's `agent-bad.jsonl` holds `b"\xff\n"` and stops raising after this fix; make it a directory (`.mkdir()`), and end the good transcript with a cut `\xd0` line.

**F6. fix before merge. forge/tests/test_journal_dispatch.py:206-224: three parts of item 1 can break with the table green.** Survived: `ROLES` without `scout`; the window not reset at an `accept`; the last assistant text ignored when there is no `SubagentHandback`. No row has a scout, though the scout digest is the spec's first case.
Fix, two rows: `scout again` (a scout, an older dispatch and its accept before it, a transcript with no hand-back call) covers all three; `own name` (`Trail / - **ghost.py, x.md** / - trail.py`, both unbacked) covers F1 and F2. The code is in the patch.

## The builder's choices

- a. emphasis: right, but too narrow (F2).
- b. `report:` at a line start, path to `.md` with spaces: right; the newline is F3.
- c. one handle in two journals, first transcript wins: right; a handle names one agent file.
- d. last `Write` by base name: right; a draft of the same name is the same report, and the disk file comes first.
- e. opening the file before the reader: right; without it an unreadable file would read `no Trail section`, an accusation. Keep it after F5, since the reader still swallows OSError.
- f. a result whose call was lost counts as met: right; it errs to a miss, as the spec asks.

## Seam and class notes

- `journal.py::write` gets one call on accept and one on return; the return branch still loads the journal once.
- COORDINATOR.md, calibration.md (K4, K11) and the mechanisms.json row match spec items 4 and 5.
- Dispatches with an empty final message read `no Trail section`: as the spec says.

## Spot-checks

- Live witness reproduced: fifteen lines for t-10873VHO..t-10887VHO, each "met", 8 to 28 names.
- All local transcripts, 310 dispatches: 294 `trail check`, 5 `trail_unbacked`, the rest `trail_unchecked`. I read the text ends of the unchecked ones: none hides a trail heading the code missed.
- F1-F4 applied: 0 of the 310 answers change.
- Patch in a scratch clone: 53 passed; the retro rows of test_start_tools.py 48 passed.
- Probe, `mutate_once.py --root <scratch clone>`, clean tree, control 51 passed in the reviewed tree at the same commit: (1) `ROLES = ("critic",)`: survived; (2) `window = []` at accept to `pass`: survived; (3) `text if handback is None else handback` to `handback or ""`: survived. The new rows were not run against these mutants (the cap is three runs).
- CI: `gh run list --branch w/t-10891VHO` printed nothing; the ratchets still owe a run through a pull request.

## Trail

Read whole: forge/specs/20261223-trail-check-spec.md, forge/specs/reviews/20261223-trail-check-plan-review.md, forge/tools/trail.py, and the diff of forge/tools/journal.py, forge/tests/test_journal_dispatch.py, forge/COORDINATOR.md, forge/calibration.md, forge/mechanisms.json. In part: forge/tools/journal.py (write and its helpers), forge/tools/retro.py (transcript_rows and its readers), forge/tools/band.py (read_line, scan, transcripts), measure/runs/20261223-trail-check/probe.py; by grep forge/hooks/budget.py.

Ran:
- `python -B -m pytest forge/tests/test_journal_dispatch.py -q` in the reviewed worktree: `51 passed in 56.55s`; the new table alone: `19 passed, 32 deselected in 11.62s`
- `python -B forge/tools/size_ratchet.py`: exit 0
- `python -B forge/tools/mutate_once.py`, three runs: `outcome: survived` each
- scratch scripts in the session scratchpad, folder t-10893VHO-1: live.py, look.py (all local dispatches), perf.py (pattern times), fixed.py (old against fixed answers), cut.py (the cut byte in both readers), w.py (the live witness), apply.py (the patch in the clone)

Not done: no CI run read, no full test set, nothing edited in the reviewed worktree.
