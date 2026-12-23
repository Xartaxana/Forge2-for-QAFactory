# Trail check at an accept (L-437PKP, FO-1121)

Owner: W-551PKP ("better build it than hope to notice by sampling"), W-553PKP (build), 23.12.2026 "do it now". It no longer waits for L-30: that record joins the readers of token usage; this check reads tool calls, whose reader exists (`forge/tools/retro.py::transcript_rows`).

## Goal

When the Lead takes a scout's or a critic's report, code says which files its Trail names that its transcript never shows. A warning: the Lead judges, nothing is refused.

## Measured premise

`measure/runs/20261223-trail-check/probe.py` (output: `result.txt` there), every critic and scout dispatch of this machine with a readable transcript, 23.12.2026: 304 trails, 2794 file names, 8 names flagged in 6 critic trails, none in 43 scout trails. A planted name that does not exist: caught 304 of 304. A planted `retro.py`: 189 of 304, `RULES.md`: 110 of 304: a file the worker did meet is not caught, so the check proves "met", never "read well". 750 of 1074 dispatches have no transcript here (cloud sessions, other machines): they read `trail_unchecked`.
The critic read the source of 5 of the flagged names: none was a fabrication (names listed as not opened, a name taken from the dispatch). A flag is a name to look up, never a finding by itself. Whole-name matching instead of a substring raises the catch of a planted `test.go` from 211 to 293 of 299 trails (plan review F2).
Since the probe of 12.12 the final report travels as a `SubagentHandback` call. Counted as a call, it would back itself, so it is left out, and so is every call that names the worker's own report file.

## What to build

1. New module `forge/tools/trail.py` (first line `# card: L-437PKP`), one public function `lines(root, task, entries)`: the output lines for a task, `[]` when no dispatch of its open window is a critic's or a scout's.
   - Window: the task's `dispatch` lines after its last `accept` in `entries` (the tuples of `journal.load`), role by `journal.ROLE_NOTE`, handle by the pattern retro reads (`retro.HANDLE`). One output line per critic or scout dispatch, in journal order; two dispatch lines with one handle give one.
   - Transcript: the path of `band.transcripts(<session of that dispatch line's journal file>)` whose file name is `agent-<handle>.jsonl`.
   - Blob: the inputs of its tool calls and the contents of their results, through `retro.transcript_rows`, lower case. It is built from the raw string values, not from `json.dumps` (there `\n` puts a letter before a name). Left out, with their results: `SubagentHandback` calls; calls whose input names the report file (by base name). Of a `Write`, `Edit` or `NotebookEdit` call only its `file_path` counts, its text and its result do not.
   - Report file: the `.md` path of the last `report: <path>` line in the final message. Final message: the last `SubagentHandback` message, else the last non-empty assistant text.
   - Text judged: the report file when it can be read, else the `content` of the last `Write` to it in the transcript, else `trail_unchecked`, why `report file not readable`. A relative report path is read against `root`. With no `report:` line, the final message.
   - Trail: from the last line whose first word, after `#`, `*`, digits, dots, dashes, brackets and spaces, is `trail` (any case), to the next markdown heading, a line whose first words are `not done` after the same marks, or the end.
   - Names: base names of file names with the extensions py md json jsonl yaml yml txt go sh toml html, any case, `/` or `\`; a name with `*` or `..` in its path is a pattern or an elision and is skipped; a name that begins with `.` or `-` is skipped; the report's own name is skipped; each once. A name is met when it stands in the blob with no letter, digit or `_` directly before or after it.
   - Each dispatch is guarded by itself: one unreadable transcript gives its own `not judged` line and hides no other.
2. Output, one line per dispatch, ASCII (names and the exception go through `ascii()`, names without its quotes):
   - `trail check <task> <role>: <n> file names, each met in its transcript`
   - `trail_unbacked <task> <role>: <a>, <b> -- named in the trail, met in no call or result of its transcript; look each up before the report is used` (8 names at most, then `+<k> more`)
   - `trail_unchecked <task> <role>: <why>; check one trail line by hand`, why being one of: `no handle in its dispatch line`, `no transcript on this host`, `no Trail section`, `report file not readable`, `no file name in the Trail`, or `not judged: <repr of the exception>`.
3. `forge/tools/journal.py::write`: on `accept` print these lines before the lock, beside the owns line, from the journal it already loaded; on `return` print them after the journal line, from the journal that branch already loads. A wrapper of the shape of `owns_line` guards the import and the window and prints `-` for the role. `trail` is imported late, as `dispatch` is. The journal line, its fields and the exit code do not change. The header text of `journal.py` names the new lines beside the owns check.
4. `forge/COORDINATOR.md`, Acceptance. Scout-digest line: "checks one trail line against the worker's transcript (a fabricated trail)" becomes "acts on the `trail` lines of `journal.py --event return`, run first". Verdict line (missing or no trail): `(tool: none yet)` becomes `(tool: trail.py)`. No ceiling is raised: `python -B forge/tools/size_ratchet.py` stays green (one byte is free today).
5. `forge/mechanisms.json`: a row for `forge/tools/trail.py`, its detector check K11 of `forge/calibration.md`. K11's last column names `trail.py` as the first catcher (its second column is the caught case, still `none yet`: corrected at the landing, 5b10ab78); K4 gets `trail_unchecked ... no Trail section` as a catcher too.

## Edges

- A search result that lists a file backs it: a trail may name a file from a list without opening it. Error direction: the check misses, it does not accuse.
- A report rewritten or deleted after the hand-back: the disk file wins; gone, the transcript's `Write`.
- A worker resumed under the same handle: one transcript, the last final message.
- A transcript line cut mid-write is skipped by the reader; an empty transcript gives `no Trail section`.
- `accept` of a builder task, a designer, an architect: no line, no transcript read.
- A task with a refused accept (a red witness): refused as today, no trail line needed.
- Names with Cyrillic or spaces: matched by their last word part; not a reason to fail.

- Still open, accepted: a draft typed in a shell command and copied, a search that prints the report's text, a failed read of the name itself. The check misses, it does not accuse.

## Not built

No refusal, no store of the result in the journal line, no reading of shell output shape, no judgement of what the report says, no builder or designer trail.

## Tests

One table in `forge/tests/test_journal_dispatch.py` (or the file the existing accept tests stand in) over a fixture transcript in a temporary `CLAUDE_CONFIG_DIR`, through the command line of `journal.py`:
K1 all names met; K2 one invented name, named; K3 the invented name stands only in the hand-back call and in the `Write` of the report or of a draft under another name -> still unbacked; K4 no transcript; K5 no Trail; K6 a `*` and a `..` name are not judged; K7 a name after `Not done` is not judged; K8 a `return` prints it too; K9 a builder's accept prints none; K10 more than 8 unbacked names are cut with `+k more`; K11 the import raising -> one `trail_unchecked <task> - ... not judged` line, exit 0 and the journal line written; one dispatch raising -> its own line, the other dispatch judged; K12 a `report:` file gone with no `Write` -> `report file not readable`; K13 an invented `check.py` with `size_check.py` in the blob -> unbacked. Expected values come from this spec.
Live witness: `trail.lines` over this session's t-10873VHO..t-10887VHO dispatches with the `accept` lines of these tasks removed from `entries` gives fifteen lines. The totals over all local transcripts differ from the probe's by design (one line per handle); the review's prototype gave 7 flagged names in 5 trails.

## Mechanism answers

Protects: a report whose trail names files its worker never met is not used unseen. Hurt: dev1.jsonl:252 and :274; 23.12.2026, fifteen digests accepted, none compared. Cost: one transcript read per critic or scout accept and return, measured in the hand-back, paid by the Lead. Skipped when: it runs inside `journal.py accept`, the only road to an acceptance.
