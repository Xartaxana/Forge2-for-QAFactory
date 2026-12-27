# Node M3, card L-694CWD: re-review of the fix round (t-11229JHC, 27.12.2026)

node M3 (17271b03b..10d6d9e02): fit_with_fixes -- F1 to F8 are closed as asked; five fixes, N1 to N5, none blocks; put them in before run 1 of the fourth pass
failure_class: none (no blocker)

Patch Q holds all five: `C:/Users/i_mas/AppData/Local/Temp/claude/s/236103067267/scratchpad/t-11229JHC-1/m3-refixes.patch` (sha256 f16744fd). `git apply --check` passes on the local main.

## F1 to F8

- F1: closed. All 16 prefixes of the schema on `w/story-road` are in IDS, BUG stays. A renamed file and the text that names it agree, also for two prefixes with one number. The end check reads names, lists uncut files, exits 1. `R<n>` was left out: N1.
- F2: closed. The runbook asks for eight columns with `factory <n>`; such a line, or one with a `factory-*` file, stays out of the judged questions. The question sentence beside it was missed: N4.
- F3: closed for every form the first review listed; written content and `cwd` are read. Neighbouring forms are left: N2.
- F4: closed. Row 11 speaks of (c), (d) and (e), and gives the count: one to the tests the sign applies to, none to those that hold it.
- F5: closed. Reading is no break; the test that changes shared data breaks (d). A list-reading test gets one answer.
- F6: closed. The row's label, else the heading; the worst of several rows; "partly" is broken; "from the fourth pass".
- F7: closed. The generator does what the loop did (below). Four nested loops and conditions are left: N5.
- F8: closed. No variable set or all three: the guard passes; each of the six sets of one or two is refused, before the deleting line. The first letter of the map serves `framework/`.

## The split into `calls` and `main` (F7)

Against the loop version (17271b03b with the first patch), output and exit code are equal in 20 of 20 made-up cases: a torn line between two calls, blank lines, JSON that is no object, no message or no list, one id twice (in one file, over two transcripts, transcript against harness), no id, an empty id, no `cwd`, a `cwd` outside, two calls in one message, no name, no input, a torn harness line, an empty transcript, no transcript. A list as `input` or as `id` crashes both alike.
Equal too on four real runs (thin3-story-2, thin3-free-1, thin3-request-1, thin3-story-1b): 46, 7, 5 and 57 finds to read.
`unread` is printed after the generator is used up, so no torn line is lost.

## Findings of this round

**N1, does not block, fix before run 1** (`thin_outcomes3.py`, NAME, ID, NUMBER; surface: where a record number stands). The runbook, line 187, says `R<n>` in a file name becomes `item<k>-<n>` and that the script names every file still holding a number. Neither is true in three cases, each with exit 0:
- file `R3-after.png` keeps its name, the text naming it becomes `-after.png`: the evidence is lost to the judge;
- `"x\nREQ-4 fails"` in a raw `.json` stays whole: the `n` of the escape counts as a letter, for the cut and for the check;
- file `r-12ab34cd.png` keeps its name, its text says `r-xxxxxxxx.png`.

Why it does not block: 0 such names or strings in the `out/` folders of the four real runs (621 files, no `.json` among them); the same search finds 116 names with the schema's prefixes.
Q: `R` is renamed as the others; an escape is no letter; the end check also lists a name the cuts would change.

**N2, does not block, fix before run 1** (`outside_writes.py`, WINPATH, INSTALL, CD; surface: how a call names the place). Printed as nothing: `Out-File $HOME\a`, `md ${HOME}\a`, `md ${env:TEMP}\a`, `md $env:PUBLIC\a`, `md $env:ProgramData\a`, `git config --global`, `os.homedir()`, `cd && touch a`, `Set-Location ..` three times in one call. The docstring says a call that names a place outside is printed.
Why it does not block: with Q the four real runs give the same finds, none more, none lost.
Q prints all nine. Left: `sl C:\ ; md a`, the bare root of a drive; the next call's `cwd` shows it when the shell keeps its folder.

**N3, does not block, fix before run 1** (`forge/tests/test_thin_pass.py:202`). No row holds `cwd`, though the generator now carries it: with `calls` made to lose it, all 34 tests stay green. The first review named the missing case; its patch did not add it. Q adds a row for `cwd` and one for `$HOME\`, in the present table; with `cwd` lost the first goes red (1 failed, 35 passed).

**N4, does not block, fix before run 1** (`runbook.md:173`). "Each question is a line" lists seven fields, without the number `n`. A line written so gives the judge the heading `1. operator`; the question itself is lost. Q adds "its number `n`". The third pass's file has the column, so an operator who copies its head is safe.

**N5, minor** (`outside_writes.py:45-58`). `calls` nests four deep, one over the norm. Q joins the two outer loops; the 20 cases and the four runs stay equal.

## Seam and class notes

- `arm.py` is untouched. `tool_inputs` passes over a torn line in silence, so the leak search does too; step 11 of the runbook reads the same transcripts with `outside_writes.py`, whose exit 2 names the line. `transcript_calls` and `stage_logs` answer `unmeasured` on a torn line.
- Rows 5, 7 and 11: part D's table, the runbook (row 11's sample, the owner's target table, the judge's part) and part M agree. Part M's line "run, step, the reply, both times" is older than the runbook's eight columns; part M itself says the runbook stands where they differ.
- A line of five columns still crashes the questions part, after the judge's folder was made anew. The runbook now asks for eight and the crash is loud: no finding.

## Verdict lines

- fit to the spec: fit_with_fixes -- N1, N2
- tests: fit_with_fixes -- N3; the rows stand at the door, none doubled, two new quiet and found forms have their source in the card
- DUPLICATION AND CONSISTENCY: none found: `tool_use` grepped over `measure/` and `forge/`; `arm.py::tool_inputs` has the same walk but gives no name, `cwd` or torn line
- CODE QUALITY: fit_with_fixes -- N5
- one road, factory node, VARIETY: fit -- measuring files, not the package
- otherwise: fit_with_fixes -- unknown tool: printed; unknown extension: listed; one or two variables: refused; unknown form of a number or a place: N1, N2
- siblings: fit_with_fixes -- N4
- class completeness: prefixes, `R<n>`, request id, escapes, spaces, brackets, case, extensions; Bash and PowerShell forms of home, temp and folder change
- replacement texts: Q re-read and run, N1 to N5; inputs: 31 file names, 28 strings, 39 commands, the 20 cases, the four runs. The first two lists change only where N1 says
- probe: none -- `mutate_once.py` takes no target under `measure/mybooks` (its PY_DIRS); N3 was shown by a pytest plugin of mine, with no edit of the tree

## Trail

- Clean clones `fix` (10d6d9e02) and `pat` in the scratch folder. The merged diff against the first patch differs only in `outside_writes.py`, the split.
- `python -B -m pytest forge/tests/test_thin_pass.py -q` on 10d6d9e02: 34 passed; with Q: 36 passed.
- Scripts beside the patch: `differ.py` (20 cases), `real.py` (four runs, read-only), `scrubtest.py` and `parts.py` (parts of the copy script, cut before the deleting line, on made-up folders), `finds.py`, `nocwd.py`. The first run of `differ.py` was void (both sides failed on import) and was repeated.
- `thin_outcomes3.py` was never started whole. thin3-story-1 and the closed folders were not opened. In the real runs' `out/` only names and counts were read.
- Not checked: the copy script from end to end on a whole made-up run.
