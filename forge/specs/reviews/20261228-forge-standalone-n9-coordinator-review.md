# Plan review of N9, the coordinator's rules (L-705ZSB, t-11297ZSB)

critic. "Spec" and "texts" are the two drafts, at c3cbce355. Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11297ZSB-1`.

- Base `n8-base` = 679df698d in `r`: main at b311ea815 plus the N8 critic's commits (stand-ins of N2, N3, N5; N8's split).
- `r` bb9ab18be: the draft with only main's Go line put in (without it the script stops).
- `f` **f8dd41aac**: all fixes below. The builder may start there once N8 has landed.
- **`texts-fixed.md`: the texts file with every fix of 1 to 6 in it.** The Lead can copy it over the draft.

verdict: blocker -- on today's main the script stops, and after the obvious cure `refs` is red and one ties row stays; each has a ready cure, and with them every DoD command is green
failure_class: spec

## Findings

**1. Main has moved under the texts (blocks; texts, `MOVES` and page `PAGES.md`).** The merge b311ea815 changed two of the four pages.
- `CLOUD.md`, the container's Go, gained a parenthesis. The script: `stop, nothing written: ... the block of forge/project/PAGES.md holds another text than this line`. The spec foresees this case.
- `TESTING.md` item 7 gained a line on `go test` that names "the factory's `free` package". No pair knows it: `ties.py --home --update` removes 12 rows, not 13, and `forge/TESTING.md::factory` stays. The spec sends its class to the Lead. Proposed: R1 (a Go check), moved whole.

In the Go line of the block, after "in a worker's dispatch too", add `` (`dispatch.py new` prints it on a cloud host when the owns hold Go)``. In `MOVES`, before `score.cell`:

```python
    (T, "   A local `go test` takes", PAGES, [("   A local", "- A local")]),
```

In the block, first under "Testing rules of the forge":

> forge/TESTING.md, item 7:
> - A local `go test` takes `-count=1`: without it the go command stats every file a test opened, for the key of its result cache; on the owner's Windows machine two runs of the factory's `free` package passed 30 minutes, with it they took 180 to 270 seconds (local Lead, 28.12.2026).

Spec 1: "five to a second page" becomes "six". Spec 2, table of the other pages, add: `| TESTING 32 (new in main) | R1 | the local go test; moved whole |`.

**2. `refs.py check` is red (blocks; texts, pair "The session reads its role").** `forge/rule-origins.md:239: path does not name a tracked file: claude/tender-brown-izhd57`. `CLOUD.md` is not in `path_scan`; `rule-origins.md` is. Write the branch without backticks: `on branch claude/tender-brown-izhd57)`.

**3. The general page stops sending to four lines it lost (fix before merge; spec 3, 4; texts, headings).** Spec 4 says a moved line's notes stay under a general heading "which stands and sends on". Only Measuring runs and Package changes send. "Cost of a mechanism and carry verdicts" holds nothing on carry verdicts, Release nothing on the copy and the frozen repository, though notes and ledger rows (FR-254 among them) lead there. The head names no project page either; the only pointer is the hook's line, and `CLAUDE.md` sends a session without the hook to `BOOT.md` and `COORDINATOR.md` alone. Pairs:

```python
    (C, "(by hand: `dispatch.py form`). Worker", "(by hand: `dispatch.py form`); the project's page: `forge/project/COORDINATOR.md`. Worker"),
    (C, "## Measuring runs\n", "## Measuring runs\n- See the project's page.\n"),
    (C, "## Package changes\n", "## Package changes\n- See the project's page.\n"),
    (C, "\n\n## Package changes\n", "\n- Carry verdicts: the project's page.\n\n## Package changes\n"),
    (C, "## Release\n", "## Release\n- Publication only on the owner's word. See the project's page.\n"),
```

The fourth stands after the third. To pay for the bytes, the page's second line becomes "Read whole with forge/COORDINATOR.md." and line 4 ends "(`product_design` in `forge/project/project.json`, if set)". Spec 3: "lines 1-149"; the four headings hold a pointer.

**4. Two pairs change what the line says (fix before merge).**
- `TESTING.md` item 1. The rows `rule-code` also hold `forge/board`, which the old list lacks. After "`forge/project/project.json`" add ", those under `forge/` aside": exactly `factory/tools`, `factory/cmd`, `measure/tools` are left.
- "On a trigger". With `measure_root: null`, "when set" leaves measured numbers with no home; spec 6 promises one the text does not give. Write: ``measured numbers to the runs folder of the project's `measure_root` (none: the spec) with``.

**5. Words a reader alone cannot follow, and one sibling (fix before merge).**
- "or its twin" stands in Owner's words, before anything explains a twin: ``of `forge/budgets.json` or its twin in `forge/project/` waits``.
- "(an older task holds none)" reads as any earlier task: "(a task before this check holds none)".
- The third store joined `CLOUD.md` only. Parallel writers (4) lists the stores written only through their tools. Pair: ``(C, "(`forge/worklist.yaml`, `forge/owner-words.yaml`, journals)", "(`forge/worklist.yaml`, both word registries, journals)")``.
- `TESTING.md` and `siblings.md` send to `PAGES.md`, which no starter makes. Add ", where it exists" after the path in both, as `CLOUD.md` has it.

**6. The script runs before N8 (fix before merge).** On b311ea815 without N8 it wrote all files, and the texts then named twins that do not exist. Before the loop over `MOVES`:

```python
if not os.path.isfile(os.path.join(ROOT, "forge/project/budgets.json")):
    stop("forge/project/budgets.json is absent: N8 has not landed")
```

**7. Expected numbers (spec 4, 6, 7; fix before merge).**
- `rule_cuts.py` gives `cuts: 23 fragments, 0 ids gone, 23 covered` and one `unused:` line, "Tool code only" (share 0.62 against 0.60). Keep all 24 lines: another line of main may tip it. The DoD becomes "exit 0, every fragment covered (23 or 24), at most this one `unused:`".
- Byte row: "63,150 with the fixes; with `BOOT.md` at its own ceiling 63,186 of 63,187". The draft alone: 63,077.
- `words.py`: records cited by general files go from 103 to 100, not six fewer: three are still cited by other general files.
- N12: "the script gives the same in both orders" holds. But a branch of N12 cut before N9's landing conflicts in `ties.json`, `product-docs.json` and `rule-origins.md`. Add: "N12 first costs nothing; after N9, N12's commit 2 is made anew on main."

replacement texts: 1 to 6 built, run and re-read in place; 7 re-read; not re-read: none. Script inputs traced: main with N8, main without it, a second run, a pair main changed, N12 landed first.

## Every edge of the dispatch

- Duty kept per pair: word diff of all four pages read side by side; every pair keeps it but those of 3 and 4.
- Moved lines whole, one home: fit -- the script compares them. The three named changes are right. The two Dispatch form lines are unchanged.
- Pointers in `rule-origins.md`: fit -- a script compared the ids of each section before and after: none lost. Each note's first words open exactly one line, in the section or on the project's page.
- General page alone in a new project: fit_with_fixes (3, 5) -- built from the general files: all nine keys exist; the only absent path is `forge/worklist.yaml`, which the starter makes and my stand-in lacked.
- Names left: fit with 1 -- only "the old forge" in three events and one form of `ts`, "Russian" tied to its key, the label `Память:`. All stand in section 2.
- `rule_cuts.py`: fit with 7. No other cut.
- `carry`, `refs`, `words`, `ties`, `size`, `ci.py --only size,product-docs,project`: exit 0 on f8dd41aac. On the draft `refs` is 1.
- Ceiling: fit.
- Order: N8 before: fit with 6. N12 before: green with the same bytes. N12 after: 7.
- Readers: fit -- `git grep` of the four names over the whole tree but history: 49 files outside `measure/seeded`, plus quoted names built in parts. Three beyond the spec's list, none reads a changed text: `measure/tools/collect_rank.py` (tests that the file exists), `test_words.py`, `test_start_cloud.py`. Control: the call finds the known `session_start.py`.
- Start print: draft "lines 1-148", as the spec says; fixed 1-149. That the line ends with the project's page needs N4, not in my clone.
- Form print: the two lines joined it; 8,501 to 8,774 bytes; no cap in its reader.
- Main changed a line: fit -- it happened (1); a changed pair and a second run stop, nothing written.

## Seam and class notes

- Q1 requirements and edges: fit_with_fixes -- 1, 2, 4.
- Q2 silent points: fit.
- Q3 seams: fit -- only its own files.
- Q4 class completeness: walked: all four pages for each class, four emptied headings, third store, twins, null of each nullable key. Leftover: "the rows of forge/mechanisms.json" in two `tool:` notes of Cost of a mechanism say no twin; the line above them does, so they stand.
- Q6: none found: no second pointer or list; grepped the moved lines' first words over rule files, skills, tools.
- Q9: no raise. Two settings change without a ceiling: the `allow` row, 13 ties rows.
- Q10: I3, I5 hold with the fixes. VARIETY: fit -- a null key has a named way.
- Q11: fit -- no judgment moves into code.
- Q12: fit -- the project's part is reached by a key or by its own page.
- Node answers: fit -- `project differs:`, `free agent:` given; any harness.
- otherwise: fit_with_fixes. Tried: a line of main with no class (stays, ties red, to the Lead); `measure_root: null` (4); no hook (3); no `PAGES.md` (5); N8 not landed (6). `calibration_tool: null`: the line names the Architect.
- Forks: F1 to F5 break nothing. F1 (a): `PAGES.md` is seen by `ties`, `refs` (scan) and `rule_cuts`, by no byte ceiling, as ruled.
- Exclusions that stay: connectors and usage limits, F4, the Lead's ruling until the owner's word; `CLOUD.md` outside `rule-cuts.json`, F5.
- Volume: no `test:` table, no code; 0 and 0.
- `base b311ea815 is origin/main: no` (55f23c563); it was local main. 0def8740e, main at the end of the review, changes none of the pages.

probe: none -- rule texts and a one-off script, no new behaviour in code.

## Not run, and one red

- N4's hook change; Actions; a new project with a card (there `refs` said "not judged", so I checked paths by a script).
- `test_dispatch_paths`, `test_rule_cuts`, `test_carry` whole: 492 passed, 3 failed, the same three at `n8-base`. `test_rule_cuts.py` reads the real `not_confirming`, which N8 moves; N3's draft gives it an invented table, my stand-in did not. Not from N9.

## Trail

Whole: both drafts, both frame parts, N8's two files and its review, the four pages, `rule-origins.md`, `project.json`, `rule_cuts.py`. In part: the facts file, `carry.py`, `dispatch.py`, `session_start.py`, `budget.py`, N7, N12, N4, N3 (Grep). `factory/RULES.md` not read: no line of it changes.
Commands on f8dd41aac, base 679df698d: spec 7's DoD, all exit 0 (`spec_quotes or retry`: 20 passed; `form`: 25 passed). Runner: `dod.sh`; outputs `o1` (draft), `o2` (fixed), `n12_*.txt`.
