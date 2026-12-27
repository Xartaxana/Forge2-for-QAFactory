# Node M3, card L-694CWD: review (t-11222JHC, 27.12.2026)

node M3 (f32fcfbc8..17271b03b): blocker -- F1 to F5
failure_class: capability

Patch P: `C:/Users/i_mas/AppData/Local/Temp/claude/s/236103067267/scratchpad/t-11222JHC-1/patches/m3-fixes.patch` (sha256 49b8797f), over 17271b03b. Holds every fix but F7.

## Findings

**F1, blocks. Question 1: yes** (`thin_outcomes3.py`, SUBS, NAME, end check). Made-up story run:
- 14 prefixes stay in texts and file names (all but CHK, REQ; BUG is every arm's); the end check prints 0.
- `CHK-3-after.png` becomes `item3-after.png`, the text naming it `-after.png`: evidence lost.
- The harness's folder name leaves `run-free-tool` against `run-free-test`.
- `.jsonl` and extensionless files are copied uncut.

P: all prefixes; one renaming for both; the end check reads names, lists uncut files, exits 1.

**F2, blocks.** Runbook, "Each stop is a line": five columns crash the script (IndexError, after the judge's folder is deleted); eight columns put the stop into the story's judged questions. P: `factory <n>` under `n`; `factory-*` reply files skipped.

**F3, blocks** (`outside_writes.py`, WRITES). "A doubtful find is printed" is false. Dropped: `os.makedirs`, `shutil.copy`, `dd of=`, `rsync`, `cd /tmp && python make.py`, PowerShell `copy`, `md`; a script written inside; a write after an earlier call's `cd`.

**F4, blocks.** The owner's point (7) speaks of row 11; the diff applies it to (c) alone. A helper's wait used by five tests is still five breaks of (e). "Neither hold nor break" gives no denominator.

**F5, blocks.** Row 11 (d): "shared data that a file ... also uses breaks it" contradicts "reading the catalogue is no break": a list-reading test gets both answers.

**F6, fix before merge.** Row 5 leaves open: label against heading, two rows, "partly", from which pass.

**F7, fix before merge.** `outside_writes.py` `main`: five nested levels; read the calls in a generator.

**F8, fix before merge.** No letter `b`: KeyError, no `framework/`, no end check. `THIN_JUDGE` forgotten: the third pass's folder is deleted. P: first letter; all three or none (guard read, not run).

## Question 2

Finds on free-1 / story-1b: 5 / 35. Each piece's effect:

| piece | effect |
|---|---|
| WRITES | hides 2 / 23 calls: harmful |
| VARIABLE | 0 / 0; a test row needs it |
| CD | saves 0 / 3 lines |
| IMPORTED | saves 1 / 4; no test row |
| NOWHERE | saves 1 / 7; needless without WRITES |
| WINPATH | finds 1 / 1 |
| INSTALL | finds 4 / 2 |
| ROOTED | saves 14 / 75 |
| QUIET | saves 5 / 114 |

I stand behind P: no WRITES, no NOWHERE; written content and `cwd` are read. 71 nonblank lines, not 45; to read 7 / 57, one more in harness temp.

## Question 3

- Row 7: result line unchanged; by roots 9 and 8 against the free run's 6, the request's 9. P: "any other" confirmed bug, not only a table bug.
- Row 5: re-read, story-1b falls from 30 to 18, under the free run's 25, and turns `worse`. Hence "From the fourth pass".
- Fair? As "not right", yes: a person acts on the label. As "wrong", no: P counts it apart when the judge quotes the words; same bar number. The Lead chooses.

## Question 4

(b) "names it": P asks for words. (c) helper, denominator: F4. (d) overlap: F5. (a), (e), (f): one reading. (b) broken with (f) `product`: no contradiction.

## Verdict lines

- tests: fit_with_fixes -- rows at the door; F3's forms had none, P adds three; the `cwd` case has none
- DUPLICATION AND CONSISTENCY: none found: `arm.py::tool_inputs` gives no tool name
- CODE QUALITY: fit_with_fixes -- F7
- one road, factory node, VARIETY: fit -- not the package
- otherwise: blocker -- unknown tool printed; unknown command dropped (F3)
- siblings: part M and the runbook agree; `arm.py::own_space` misses the harness's hashed temp folder (printed, safe)
- class completeness: prefixes, names, extensions, suffixes, `cd`, scripts
- replacement texts: P re-read
- probe: none -- `mutate_once.py` refuses targets under `measure/mybooks` (3 invalid)

## Trail

Clean clone: 31 passed; with P 34, one quiet row changed. Copy script: made-up runs only. My one call with `THIN_JUDGE` unset was refused before it ran.
